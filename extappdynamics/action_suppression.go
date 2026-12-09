// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2025 Steadybit GmbH

package extappdynamics

import (
	"context"
	"errors"
	"fmt"
	"github.com/go-resty/resty/v2"
	"github.com/google/uuid"
	"github.com/steadybit/action-kit/go/action_kit_api/v2"
	"github.com/steadybit/action-kit/go/action_kit_sdk"
	"github.com/steadybit/extension-appdynamics/config"
	extension_kit "github.com/steadybit/extension-kit"
	"github.com/steadybit/extension-kit/extbuild"
	"github.com/steadybit/extension-kit/extutil"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

type ActionSuppressionAction struct{}

// Make sure action implements all required interfaces
var (
	_ action_kit_sdk.Action[ActionSuppressionState]         = (*ActionSuppressionAction)(nil)
	_ action_kit_sdk.ActionWithStop[ActionSuppressionState] = (*ActionSuppressionAction)(nil)
)

type ActionSuppressionState struct {
	ApplicationId         string
	End                   time.Time
	DisableAgentReporting bool
	ActionSuppressionId   *string
	ExperimentUri         *string
	ExecutionUri          *string
}

func NewActionSuppressionAction() action_kit_sdk.Action[ActionSuppressionState] {
	return &ActionSuppressionAction{}
}
func (m *ActionSuppressionAction) NewEmptyState() ActionSuppressionState {
	return ActionSuppressionState{}
}

func (m *ActionSuppressionAction) Describe() action_kit_api.ActionDescription {
	return action_kit_api.ActionDescription{
		Id:          fmt.Sprintf("%s.action-suppression", applicationTargetType),
		Label:       "Create action suppression",
		Description: "Temporarily suspend the automatic trigger of actions and alerts by a policy in response to an event.",
		Version:     extbuild.GetSemverVersionStringOrUnknown(),
		Icon:        new(appDynamicsTargetIcon),
		Technology:  new("AppDynamics"),
		TargetSelection: new(action_kit_api.TargetSelection{
			TargetType:          applicationTargetType,
			QuantityRestriction: extutil.Ptr(action_kit_api.QuantityRestrictionAll),
			SelectionTemplates: new([]action_kit_api.TargetSelectionTemplate{
				{
					Label: "By application name",
					Query: "appdynamics.application.name=\"\"",
				},
			}),
		}),
		Kind:        action_kit_api.Other,
		TimeControl: action_kit_api.TimeControlExternal,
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
				Name:         "disableAgentReporting",
				Label:        "Disable agent metric reporting",
				Description:  new("Should the agents defined in the scope report any metric data during the time window?"),
				Type:         action_kit_api.ActionParameterTypeBoolean,
				DefaultValue: new("false"),
				Order:        new(2),
				Required:     new(true),
			},
		},
		Stop: new(action_kit_api.MutatingEndpointReference{}),
	}
}

func (m *ActionSuppressionAction) Prepare(_ context.Context, state *ActionSuppressionState, request action_kit_api.PrepareActionRequestBody) (*action_kit_api.PrepareResult, error) {
	applicationID := request.Target.Attributes["appdynamics.application.id"]
	if len(applicationID) == 0 {
		return nil, extension_kit.ToError("Target is missing the 'appdynamics.application.id' tag", nil)
	}

	duration := request.Config["duration"].(float64)
	end := time.Now().Add(time.Millisecond * time.Duration(duration))

	state.ApplicationId = extutil.ToString(applicationID[0])
	state.End = end
	state.DisableAgentReporting = request.Config["disableAgentReporting"].(bool)

	return nil, nil
}

func (m *ActionSuppressionAction) Start(ctx context.Context, state *ActionSuppressionState) (*action_kit_api.StartResult, error) {
	return ActionSuppressionStart(ctx, state, RestyClient)
}

func (m *ActionSuppressionAction) Stop(ctx context.Context, state *ActionSuppressionState) (*action_kit_api.StopResult, error) {
	return ActionSuppressionStop(ctx, state, RestyClient)
}

func ActionSuppressionStart(ctx context.Context, state *ActionSuppressionState, client *resty.Client) (*action_kit_api.StartResult, error) {
	// Get configured Time Zone if none is defined
	var timezone string
	if config.Config.ActionSuppressionTimezone == "" {
		tz, err := GetLocalTimezone()
		if err != nil {
			return nil, new(extension_kit.ToError("Failed to get current timezone", err))
		}
		timezone = tz
	} else {
		timezone = config.Config.ActionSuppressionTimezone
	}

	actionSuppressionRequest := ActionSuppressionRequest{
		Name:                    "Steadybit-" + state.ApplicationId + "-" + uuid.New().String(),
		Affects:                 Affects{AffectedInfoType: "APPLICATION"},
		DisableAgentReporting:   state.DisableAgentReporting,
		StartTime:               time.Now().Format(time.RFC3339),
		EndTime:                 state.End.Format(time.RFC3339),
		SuppressionScheduleType: "ONE_TIME",
		Timezone:                timezone,
	}

	var actionSuppressionResponse ActionSuppressionResponse
	res, err := client.R().
		SetContext(ctx).
		SetBody(actionSuppressionRequest).
		SetResult(&actionSuppressionResponse).
		Post("/controller/alerting/rest/v1/applications/" + state.ApplicationId + "/action-suppressions")

	// resty returns a nil/empty response when err != nil, so res.String() is only safe to
	// read on the !IsSuccess() path below where err is nil and res is guaranteed non-nil.
	if err != nil {
		return nil, new(extension_kit.ToError(fmt.Sprintf("Failed to create action suppression in AppDynamics for application ID %s", state.ApplicationId), err))
	}

	if !res.IsSuccess() {
		return nil, new(extension_kit.ExtensionError{Title: fmt.Sprintf("AppDynamics API responded with unexpected status code %d while creating action suppression for application ID %s", res.StatusCode(), state.ApplicationId), Detail: new(fmt.Sprintf("Full response: %v", res.String()))})
	}

	state.ActionSuppressionId = new(strconv.Itoa(actionSuppressionResponse.ID))

	return &action_kit_api.StartResult{
		Messages: &action_kit_api.Messages{
			action_kit_api.Message{Level: extutil.Ptr(action_kit_api.Info), Message: fmt.Sprintf("Action suppression started. (Application ID %s, action suppression ID %d)", state.ApplicationId, actionSuppressionResponse.ID)},
		},
	}, nil
}

func ActionSuppressionStop(ctx context.Context, state *ActionSuppressionState, client *resty.Client) (*action_kit_api.StopResult, error) {
	if state.ActionSuppressionId == nil {
		return nil, nil
	}

	res, err := client.R().
		SetContext(ctx).
		Delete("/controller/alerting/rest/v1/applications/" + state.ApplicationId + "/action-suppressions/" + *state.ActionSuppressionId)

	if err != nil {
		return nil, new(extension_kit.ToError(fmt.Sprintf("Failed to delete action suppression in AppDynamics for application ID %s", state.ApplicationId), err))
	}

	if res.StatusCode() == http.StatusNotFound {
		// Already gone (expired, removed by hand, or a retried stop): nothing left to undo.
		return &action_kit_api.StopResult{
			Messages: &action_kit_api.Messages{
				action_kit_api.Message{Level: extutil.Ptr(action_kit_api.Warn), Message: fmt.Sprintf("Action suppression was already deleted. (Application ID %s, action suppression ID %s)", state.ApplicationId, *state.ActionSuppressionId)},
			},
		}, nil
	}

	if !res.IsSuccess() {
		return nil, new(extension_kit.ExtensionError{Title: fmt.Sprintf("AppDynamics API responded with unexpected status code %d while deleting action suppression %s for application ID %s", res.StatusCode(), *state.ActionSuppressionId, state.ApplicationId), Detail: new(fmt.Sprintf("Full response: %v", strings.TrimSpace(res.String())))})
	}

	return &action_kit_api.StopResult{
		Messages: &action_kit_api.Messages{
			action_kit_api.Message{Level: extutil.Ptr(action_kit_api.Info), Message: fmt.Sprintf("Action suppression deleted. (Application ID %s, action suppression ID %s)", state.ApplicationId, *state.ActionSuppressionId)},
		},
	}, nil
}

func GetLocalTimezone() (string, error) {
	if tz := os.Getenv("TZ"); tz != "" && strings.Contains(tz, "/") {
		return tz, nil
	}

	if data, err := os.ReadFile("/etc/timezone"); err == nil {
		tz := strings.TrimSpace(string(data))
		if strings.Contains(tz, "/") {
			return tz, nil
		}
	}

	const localtime = "/etc/localtime"
	if link, err := os.Readlink(localtime); err == nil {
		parts := strings.Split(link, string(os.PathSeparator))
		for i, p := range parts {
			if p == "zoneinfo" && i+1 < len(parts) {
				return strings.Join(parts[i+1:], "/"), nil
			}
		}
	}

	name := time.Now().Location().String()
	if name == "Local" || name == "" {
		return "", errors.New("could not determine local timezone")
	}
	return name, nil
}
