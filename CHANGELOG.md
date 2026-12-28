# Changelog

## Unreleased

- feat(chart): optional NetworkPolicy that only admits the Steadybit agent to the extension port (`networkPolicy.create` or `global.networkPolicy.create`, off by default)

## v1.1.33

### Dependency updates

- github.com/steadybit/action-kit/go/action_kit_test v1.4.18 → v1.4.19

## v1.1.32

### Dependency updates

- github.com/steadybit/action-kit/go/action_kit_test v1.4.17 → v1.4.18
- github.com/steadybit/discovery-kit/go/discovery_kit_api v1.8.0 → v1.9.0
- golang.org/x/net v0.63.0 → v0.64.0
- k8s.io/api v0.37.2 → v0.37.3
- k8s.io/apimachinery v0.37.3 → v0.37.4
- k8s.io/client-go v0.37.2 → v0.37.3
- k8s.io/streaming v0.37.3 → v0.37.4

## v1.1.31

- fix: texts quote values and labels with double quotes instead of single quotes
- fix: prefill query labels name what the query is filled with, without a leading "By" (e.g. "Prefill query with: Application name")
- fix: the check mode parameter is called "Check mode", like in the other checks
- fix: wording of the health rule check's expected-violations description
- fix: sentence case for all user-visible labels, following the [wording guide](https://github.com/steadybit/extension-kit/blob/main/docs/wording.md)

### Dependency updates

- github.com/cenkalti/backoff/v7 v7.0.3 (added)
- github.com/ebitengine/purego v0.11.2 (added)
- github.com/elastic/go-sysinfo v1.15.5 → v1.16.0
- github.com/getkin/kin-openapi v0.153.0 → v0.154.0
- github.com/grpc-ecosystem/grpc-gateway/v2 v2.31.0 → v2.34.0
- github.com/steadybit/action-kit/go/action_kit_sdk v1.4.3 → v1.4.4
- github.com/steadybit/discovery-kit/go/discovery_kit_sdk v1.6.0 → v1.6.1
- github.com/steadybit/extension-kit v1.13.2 → v1.13.4
- go.opentelemetry.io/auto/sdk v1.2.1 → v1.2.2
- go.opentelemetry.io/otel/* v1.47.0 → v1.48.0 (7 modules)
- go.yaml.in/yaml/v3 v3.0.5 → v3.0.6
- golang.org/x/exp v0.0.0-20260908205506-85c1c2202aba → v0.0.0-20261113113407-e3970619a1a4
- golang.org/x/net v0.62.0 → v0.63.0
- golang.org/x/term v0.47.0 → v0.48.0
- google.golang.org/genproto/* v0.0.0-20260928230214-8a89bd6388cc → v0.0.0-20261202194610-22e8acf14972 (2 modules)
- google.golang.org/grpc v1.84.0 → v1.85.0

## v1.1.30

- chore(deps): bump alpine from 3.24 to 3.25
- chore(deps): bump extension-kit to v1.13.1 and discovery-kit SDK to v1.5.1
- chore(deps): bump k8s.io/apimachinery from 0.37.2 to 0.37.3
- chore(deps): update action_kit_sdk to v1.4.3 and discovery_kit_sdk to v1.5.2
- chore(deps): update discovery_kit_sdk to v1.5.3
- chore(deps): update discovery_kit_sdk to v1.6.0
- chore: fail the action suppression stop when the delete fails
- chore: log failed AppDynamics API calls at error level
- chore: stop passing the unused token to ghcr-cleanup (#104)
- chore: treat an already deleted action suppression as stopped
- fix: stopping a health rule suppression reports an error if the suppression can't be deleted; an already deleted one counts as stopped
- fix: targets no longer disappear while the extension runs its first discovery after a restart. Until that discovery has finished, the extension tells the agent that it is not ready yet instead of reporting no targets, and the agent keeps the targets it already had. Needs [agent 2.5.1](https://changelog.steadybit.com/#agent-2.5.1) or later.

## v1.1.29

- chore(deps): bump github.com/KimMachineGun/automemlimit
- chore(deps): bump github.com/steadybit/extension-kit
- chore(deps): bump the steadybit group with 2 updates
- chore: fix helm chart description
- chore: remove invalid artifacthub.io/images annotation
- ci: restart test environments without the deployer token (#101)
- ci: stop passing unused secrets to the shared workflow (#100)

## v1.1.28

- chore(deps): bump github.com/steadybit/discovery-kit/go/discovery_kit_sdk
- chore(deps): bump golang.org/x/oauth2 from 0.37.0 to 0.38.0

## v1.1.27

- chore(deps): bump golang.org/x/net to v0.62.0
- feat: show Fail early with the other check settings
- feat: the Health Rule check shows Fail early with the other check settings

## v1.1.26

- chore(deps): bump k8s.io/apimachinery from 0.37.1 to 0.37.2

## v1.1.25

- chore(deps): bump action_kit_test to v1.4.13 (#90)
- chore(deps): bump github.com/KimMachineGun/automemlimit
- feat: support AppDynamics with self-signed certificates (#89)

## v1.1.24

- chore(deps): bump golang.org/x/net to v0.61.0

## v1.1.23

- chore(deps): bump github.com/steadybit/action-kit/go/action_kit_test
- chore(deps): bump k8s.io/apimachinery from 0.37.0 to 0.37.1

## v1.1.22

- Add OpenTelemetry tracing support
- Refuse to start when a required parameter is set but empty
- Update dependencies

## v1.1.21

- chore(deps): bump github.com/KimMachineGun/automemlimit from 0.7.5 to 1.0.0
- chore(deps): bump github.com/steadybit/action-kit/go/action_kit_test from 1.4.9 to 1.4.10
- chore(deps): bump golang.org/x/oauth2 from 0.36.0 to 0.37.0

## v1.1.20

- chore(deps): bump k8s.io/apimachinery from 0.36.4 to 0.37.0

## v1.1.19

- chore(deps): bump github.com/steadybit/action-kit/go/action_kit_test
- chore(deps): bump github.com/steadybit/discovery-kit/go/discovery_kit_test
- chore(deps): bump github.com/stretchr/testify from 1.11.1 to 1.12.1
- chore(deps): bump golang from 1.26-alpine to 1.27-alpine
- chore(deps): bump k8s.io/apimachinery from 0.36.3 to 0.36.4

## v1.1.18

- chore(deps): bump steadybit kits and drop Go patch pin (#76)

## v1.1.17

- feat: support filtering targets out of discovery
- fix: emit the health rule state metric immediately on Start (#75)
- fix: remove 'monitoring' category from suppression action for consistent grouping
- fix: remove the "monitoring" category from the "Create Action Suppression" action so both actions are grouped consistently in the experiment editor

## v1.1.16

- chore(deps): update dependencies

## v1.1.15

- chore(deps): bump k8s.io/apimachinery from 0.36.2 to 0.36.3

## v1.1.14

- Add a "Fail early" option to the health rule check. When enabled (the default, matching the previous behavior), the check fails as soon as a deviating state is observed. When disabled, the check keeps collecting events for the whole duration and only fails at the end of the step (with a past-tense message, since the state may have recovered by then).
- chore(deps): bump github.com/steadybit/action-kit/go/action_kit_sdk
- chore(deps): bump github.com/steadybit/discovery-kit/go/discovery_kit_sdk
- chore(deps): bump github.com/steadybit/event-kit/go/event_kit_api
- chore(deps): bump github.com/steadybit/extension-kit
- chore(deps): bump go to 1.26.5 (#71)
- chore: add Claude Code workflows (#63)
- chore: normalize dependabot-auto-merge workflow to the standard version (#66)
- chore: silence SonarQube finding on secrets: inherit in Claude workflows
- ci: skip build on .trivyignore.yml-only changes [skip ci]
- feat(health rule check): add fail early option (#65)
- fix: actually apply and lift AppDynamics action suppression (#64)
- fix: guard the health-rule check against missing target attributes instead of panicking, and avoid a possible nil-dereference when an AppDynamics API request fails before a response is received
- fix: the "Create Action Suppression" action now captures the created suppression id, so it is actually deleted again on stop instead of leaving AppDynamics alerting suppressed indefinitely
- refactor: register extension index via exthttp.RegisterRevisionedHandler (#72)

## v1.1.13

- chore(deps): bump github.com/steadybit/extension-kit

## v1.1.12

- chore(deps): bump golang.org/x/net to v0.55.0 (CVE-2026-39821) (#59)

## v1.1.11

- chore(deps): bump alpine from 3.23 to 3.24
- chore(deps): bump k8s.io/apimachinery from 0.36.1 to 0.36.2

## v1.1.10

- chore: update to go 1.26.4
- feat: add weekly auto patch-release workflow

## v1.1.9

- Support discovery group attribute via `STEADYBIT_EXTENSION_DISCOVERY_GROUP` env var (or `discovery.group` Helm value) — when set, the extension adds `steadybit.group=<value>` to every discovered target
- chart: use shared `extensionlib.deployment.env` helper so standard env vars (logging, TLS, discovery group) flow through consistently
- Update dependencies

## v1.1.8

- Bump Go to 1.26.3
- Update dependencies

## v1.1.7

- Support if-none-match for the extension list endpoint

## v1.1.6

- feat(chart): split image.name into image.registry + image.name
- Support global.priorityClassName
- Update alpine packages in Docker image to address CVEs
- Update dependencies

## v1.1.5

- Update dependencies

## v1.1.4

- Update dependencies

## v1.1.3

- Update dependencies

## v1.1.2

- Update dependencies

## v1.1.1

- Added an option to filter the discovery by a list of application ids.

## v1.1.0

- Breaking change - The access token is a short-lived token - Authentication is now done via OAUTH2.0 client credentials flow
  - Removed support for setting an access token via `STEADYBIT_EXTENSION_ACCESS_TOKEN` or `appdynamics.accessToken`
  - Added parameters client name, client secret and account name to the configuration.

## v1.0.0

 - Initial release
