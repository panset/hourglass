# 33 API: team burn per member (done)

## What
`GET /api/v1/team` members now carry `team_burn` (object, or null when nobody is placed under them).
Definition: the sum of the hourly metering cost (same as `cards.burn_per_hour_tokens`, summed in milli-tokens then converted once) of everyone below the member at every level, the member not counted.

Fields (all tokens, via `Tokens`):
- `team_burn.burn_per_hour_tokens`: team burn per hour.
- `team_burn.people_burning`: integer, people below with a metering hold (burn > 0).
- `team_burn.total_burn_per_hour_tokens`: member's own `burn_per_hour_tokens` + team burn; the number to sort manager rows by.

Example row fragment: `"burn_per_hour_tokens": 2, "team_burn": {"burn_per_hour_tokens": 4, "people_burning": 2, "total_burn_per_hour_tokens": 6}`; a leaf has `"team_burn": null`.

## Evidence
- internal/api/handlers_team.go: `memberBurnView`, per-member `burnMT` map, post-loop pass after `view.Cards.BurnPerHour` (same source as cardBurn).
- api/openapi.yaml TeamMember.team_burn (also in `required`, nullable); ui/src/api/schema.gen.ts regenerated.
- Test: internal/api/manager_roles_test.go `TestMGR10_TeamBurnPerMember` covers: two-level burner counted in the middle manager and in viewer card; zero team; manager+developer burning with team 0; row equals that manager's own card; nobody outside the tree counted; leaf null.

## Commands
`go build ./... && go vet ./... && go test ./...`: exit 0, 36 packages ok (gotest.log). TestUPG4_/compat/contract tests pass unchanged. Not run: ci.sh, Bazel, e2e, UI tests.

## Files changed
internal/api/handlers_team.go, internal/api/manager_roles_test.go, api/openapi.yaml, ui/src/api/schema.gen.ts (regenerated; it also showed prior uncommitted diffs from the feature).

## Confidence and gaps
Only the `/team` endpoint changed; v1.6.1 responses are untouched (appears so: compat tests pass). The "team burn" for the viewer's own row is the existing `cards.burn_per_hour_tokens`. BUILD.bazel needed no change.
