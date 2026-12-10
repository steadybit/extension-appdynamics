/*
 * Copyright 2024 steadybit GmbH. All rights reserved.
 */

// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2025 Steadybit GmbH

package extappdynamics

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/go-resty/resty/v2"
	"github.com/steadybit/action-kit/go/action_kit_api/v2"
	"github.com/steadybit/action-kit/go/action_kit_sdk"
	"github.com/steadybit/extension-appdynamics/config"
	extension_kit "github.com/steadybit/extension-kit"
	"github.com/steadybit/extension-kit/extbuild"
	"github.com/steadybit/extension-kit/extutil"
)

type HealthRuleStateCheckAction struct{}

// Make sure action implements all required interfaces
var (
	_ action_kit_sdk.Action[HealthRuleCheckState]           = (*HealthRuleStateCheckAction)(nil)
	_ action_kit_sdk.ActionWithStatus[HealthRuleCheckState] = (*HealthRuleStateCheckAction)(nil)
)

type HealthRuleCheckState struct {
	HealthRuleId          string
	HealthRuleName        string
	HealthRuleApplication string
	End                   time.Time
	IsViolationExpected   bool
	StateCheckMode        string
	StateCheckSuccess     bool
	FailEarly             bool
	// DeviationSeen and DeviationTitle are used in 'fail at end' mode (FailEarly = false) to remember
	// that a deviating state was observed during the step so the failure can be reported once the step ends.
	DeviationSeen  bool
	DeviationTitle string
}

func NewHealthRuleStateCheckAction() action_kit_sdk.Action[HealthRuleCheckState] {
	return &HealthRuleStateCheckAction{}
}

func (m *HealthRuleStateCheckAction) NewEmptyState() HealthRuleCheckState {
	return HealthRuleCheckState{}
}

func (m *HealthRuleStateCheckAction) Describe() action_kit_api.ActionDescription {
	return action_kit_api.ActionDescription{
		Id:          fmt.Sprintf("%s.check", applicationHealthRuleTargetType),
		Label:       "Health rule check",
		Description: "Verify if a health rule is observing violations.",
		Version:     extbuild.GetSemverVersionStringOrUnknown(),
		Icon:        new(appDynamicsTargetIcon),
		TargetSelection: new(action_kit_api.TargetSelection{
			TargetType:          applicationHealthRuleTargetType,
			QuantityRestriction: extutil.Ptr(action_kit_api.QuantityRestrictionAll),
			SelectionTemplates: new([]action_kit_api.TargetSelectionTemplate{
				{
					Label:       "Health rule name",
					Description: new("Find health rule by name"),
					Query:       "appdynamics.health-rule.name=\"\"",
				},
			}),
		}),
		Technology: new("AppDynamics"),

		Kind:        action_kit_api.Check,
		TimeControl: action_kit_api.TimeControlInternal,
		Parameters: []action_kit_api.ActionParameter{
			{
				Name:         "duration",
				Label:        "Duration",
				Description:  new(""),
				Type:         action_kit_api.ActionParameterTypeDuration,
				DefaultValue: new("30s"),
				Order:        new(1),
				Required:     new(true),
			},
			{
				Name:        "violation",
				Label:       "Expected state",
				Description: new("Should the health rule have violations of critical or warning conditions?"),
				Type:        action_kit_api.ActionParameterTypeString,
				Options: new([]action_kit_api.ParameterOption{
					action_kit_api.ExplicitParameterOption{
						Label: "Violations expected",
						Value: violationsExpected,
					},
					action_kit_api.ExplicitParameterOption{
						Label: "No violations expected",
						Value: noViolationsExpected,
					},
				}),
				DefaultValue: new(violationsExpected),
				Required:     new(true),
				Order:        new(2),
			},
			{
				Name:         "stateCheckMode",
				Label:        "Check mode",
				Description:  new("Should the step succeed if the expected state is observed at least once or all the time?"),
				Type:         action_kit_api.ActionParameterTypeString,
				DefaultValue: new(StateCheckModeAllTheTime),
				Options: new([]action_kit_api.ParameterOption{
					action_kit_api.ExplicitParameterOption{
						Label: "All the time",
						Value: StateCheckModeAllTheTime,
					},
					action_kit_api.ExplicitParameterOption{
						Label: "At least once",
						Value: StateCheckModeAtLeastOnce,
					},
				}),
				Required: new(true),
				Order:    new(3),
			},
			{
				Name:         "failEarly",
				Label:        "Fail early",
				Description:  new("If enabled, the check fails as soon as a deviating state is observed. If disabled, the check keeps collecting events for the whole duration and only fails at the end of the step. Only affects the \"All the time\" mode; \"At least once\" can only be evaluated at the end of the step."),
				Type:         action_kit_api.Boolean,
				DefaultValue: new("true"),
				Required:     new(false),
				Order:        new(4),
			},
		},
		Widgets: new([]action_kit_api.Widget{
			action_kit_api.StateOverTimeWidget{
				Type:  action_kit_api.ComSteadybitWidgetStateOverTime,
				Title: "AppDynamics health rule state",
				Identity: action_kit_api.StateOverTimeWidgetIdentityConfig{
					From: HealthRuleAttribute + ".id",
				},
				Label: action_kit_api.StateOverTimeWidgetLabelConfig{
					From: HealthRuleAttribute + ".name",
				},
				State: action_kit_api.StateOverTimeWidgetStateConfig{
					From: "state",
				},
				Tooltip: action_kit_api.StateOverTimeWidgetTooltipConfig{
					From: "tooltip",
				},
				Url: new(action_kit_api.StateOverTimeWidgetUrlConfig{
					From: new("url"),
				}),
				Value: new(action_kit_api.StateOverTimeWidgetValueConfig{
					Hide: new(true),
				}),
			},
		}),
		Status: new(action_kit_api.MutatingEndpointReferenceWithCallInterval{
			CallInterval: new("1s"),
		}),
	}
}

func (m *HealthRuleStateCheckAction) Prepare(_ context.Context, state *HealthRuleCheckState, request action_kit_api.PrepareActionRequestBody) (*action_kit_api.PrepareResult, error) {
	now := time.Now()
	HealthRuleId := request.Target.Attributes[HealthRuleAttribute+".id"]
	if len(HealthRuleId) == 0 {
		return nil, new(extension_kit.ToError("Target is missing the \"appdynamics.health-rule.id\" attribute", nil))
	}
	state.HealthRuleId = HealthRuleId[0]

	duration := request.Config["duration"].(float64)
	end := now.Add(time.Millisecond * time.Duration(duration))

	var expectedViolation bool
	if request.Config["violation"] != nil {
		expectedViolation = extutil.ToBool(request.Config["violation"])
	}

	var stateCheckMode string
	if request.Config["stateCheckMode"] != nil {
		stateCheckMode = fmt.Sprintf("%v", request.Config["stateCheckMode"])
	}

	healthRuleName := request.Target.Attributes["appdynamics.health-rule.name"]
	if len(healthRuleName) == 0 {
		return nil, new(extension_kit.ToError("Target is missing the \"appdynamics.health-rule.name\" attribute", nil))
	}
	healthRuleApplication := request.Target.Attributes["appdynamics.health-rule.application.id"]
	if len(healthRuleApplication) == 0 {
		return nil, new(extension_kit.ToError("Target is missing the \"appdynamics.health-rule.application.id\" attribute", nil))
	}

	// Default to failing early to preserve the previous behavior for experiments that don't set this parameter.
	state.FailEarly = true
	if request.Config["failEarly"] != nil {
		state.FailEarly = extutil.ToBool(request.Config["failEarly"])
	}

	state.HealthRuleName = healthRuleName[0]
	state.HealthRuleApplication = healthRuleApplication[0]
	state.End = end
	state.IsViolationExpected = expectedViolation
	state.StateCheckMode = stateCheckMode

	return nil, nil
}

func (m *HealthRuleStateCheckAction) Start(ctx context.Context, state *HealthRuleCheckState) (*action_kit_api.StartResult, error) {
	statusResult, err := HealthRuleCheckStatus(ctx, state, RestyClient)
	if statusResult == nil {
		return nil, err
	}
	return &action_kit_api.StartResult{
		Artifacts: statusResult.Artifacts,
		Error:     statusResult.Error,
		Messages:  statusResult.Messages,
		Metrics:   statusResult.Metrics,
	}, err
}

func (m *HealthRuleStateCheckAction) Status(ctx context.Context, state *HealthRuleCheckState) (*action_kit_api.StatusResult, error) {
	return HealthRuleCheckStatus(ctx, state, RestyClient)
}

func HealthRuleCheckStatus(ctx context.Context, state *HealthRuleCheckState, client *resty.Client) (*action_kit_api.StatusResult, error) {
	now := time.Now()
	nowStr := strconv.FormatInt(now.UnixMilli(), 10) // base 10
	endStr := strconv.FormatInt(state.End.UnixMilli(), 10)
	completed := time.Now().After(state.End)
	if completed {
		nowStr = strconv.FormatInt(state.End.UnixMilli(), 10)
	}
	var violations []Violation
	uri := "/controller/rest/applications/" + state.HealthRuleApplication + "/problems/healthrule-violations?output=JSON&time-range-type=BETWEEN_TIMES&start-time=" + nowStr + "&end-time=" + endStr
	res, err := client.R().
		SetContext(ctx).
		SetResult(&violations).
		Get(uri)

	if err != nil {
		return nil, new(extension_kit.ToError(fmt.Sprintf("Failed to retrieve health rules from AppDynamics for application ID %s", state.HealthRuleApplication), err))
	}

	if !res.IsSuccess() {
		return nil, new(extension_kit.ExtensionError{Title: fmt.Sprintf("AppDynamics API responded with unexpected status code %d while retrieving health rule violations for application ID %s", res.StatusCode(), state.HealthRuleApplication), Detail: new(fmt.Sprintf("Full response: %v", res.String()))})
	}

	var checkError *action_kit_api.ActionKitError
	healthRuleHasViolations, currentViolation := hasViolations(violations, state.HealthRuleName)

	if state.StateCheckMode == StateCheckModeAllTheTime {
		if !state.IsViolationExpected == healthRuleHasViolations {
			if state.FailEarly {
				// Fail as soon as a deviating state is observed (present tense - it is deviating now).
				checkError = new(action_kit_api.ActionKitError{
					Title: fmt.Sprintf("Health rule \"%s\" has violations \"%t\" whereas \"Violations expected: %t\"",
						state.HealthRuleName,
						healthRuleHasViolations,
						state.IsViolationExpected),
					Status: extutil.Ptr(action_kit_api.Failed),
				})
			} else {
				// Keep collecting events and remember the deviation to report it at the end of the
				// step (past tense - the state may have recovered by the time this is reported).
				state.DeviationSeen = true
				state.DeviationTitle = fmt.Sprintf("Health rule \"%s\" had violations \"%t\" whereas \"Violations expected: %t\"",
					state.HealthRuleName,
					healthRuleHasViolations,
					state.IsViolationExpected)
			}
		}
		if !state.FailEarly && completed && state.DeviationSeen {
			checkError = new(action_kit_api.ActionKitError{
				Title:  state.DeviationTitle,
				Status: extutil.Ptr(action_kit_api.Failed),
			})
		}
	} else if state.StateCheckMode == StateCheckModeAtLeastOnce {
		if state.IsViolationExpected == healthRuleHasViolations {
			state.StateCheckSuccess = true
		}
		if completed && !state.StateCheckSuccess {
			checkError = new(action_kit_api.ActionKitError{
				Title: fmt.Sprintf("Health rule \"%s\" has violations \"%t\" whereas \"Violations expected: %t\" was expected once",
					state.HealthRuleName,
					healthRuleHasViolations,
					state.IsViolationExpected),
				Status: extutil.Ptr(action_kit_api.Failed),
			})
		}
	}

	metrics := []action_kit_api.Metric{
		*toMetric(state.HealthRuleId, state.HealthRuleName, state.HealthRuleApplication, currentViolation, healthRuleHasViolations, now),
	}

	return &action_kit_api.StatusResult{
		Completed: completed,
		Error:     checkError,
		Metrics:   new(metrics),
	}, nil
}

func toMetric(healthRuleID string, healthRuleName string, appID string, violation *Violation, hasViolations bool, now time.Time) *action_kit_api.Metric {
	var tooltip string
	var state string

	tooltip = fmt.Sprintf("Health rule has violations: %t", hasViolations)
	if !hasViolations {
		state = "success"
	} else {
		state = "danger"
	}

	url := fmt.Sprintf("%s/controller/#/location=APP_DASHBOARD&timeRange=last_1_hour.BEFORE_NOW.-1.-1.60&application=%s&dashboardMode=force", strings.TrimRight(config.Config.ApiBaseUrl, "/"), appID)
	if violation != nil {
		url = fmt.Sprintf("%s/controller/#/location=APP_INCIDENT_DETAIL_MODAL&timeRange=last_1_hour.BEFORE_NOW.-1.-1.60&application=%s&incident=%d&incidentTime=%s", strings.TrimRight(config.Config.ApiBaseUrl, "/"), appID, violation.ID, strconv.FormatInt(now.UnixMilli(), 10))
	}

	return new(action_kit_api.Metric{
		Name: new("appdynamics_health_rule_state"),
		Metric: map[string]string{
			HealthRuleAttribute + ".id":   healthRuleID,
			HealthRuleAttribute + ".name": healthRuleName,
			"state":                       state,
			"tooltip":                     tooltip,
			"url":                         url,
		},
		Timestamp: now,
		Value:     0,
	})
}

func hasViolations(violations []Violation, healthRuleName string) (bool, *Violation) {
	for _, violation := range violations {
		if violation.Name == healthRuleName {
			return true, &violation
		}
	}
	return false, nil
}
