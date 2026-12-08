# Result: N1 fixed (status: done)

## Cause (confirmed)
`ExpireTeamTx` (internal/ledger/service.go) wrote the role-removal expiry row only when `left > 0 || !creditsNow`. A manager with nothing left and no monthly row this period got no row, so `liveTransfer` (internal/store/teams.go:359) had no boundary and the senior manager's earlier assignment still counted.

## Change
- internal/ledger/service.go `ExpireTeamTx`: always writes the expiry row (amount -max(left,0), reason RoleRemovedReason). Only role removal calls it (handlers_admin.go:220); month-end rollover is separate code, unchanged, so people who never were managers get no rows.
- Tests: new `TestMGR7_TeamTakeBackAfterRemovalWithNothingLeft` (internal/ledger/team_service_test.go; with and without a monthly amount; assign, pass on, remove, restore, credit 50 -> refused; assign 30 -> max 30, 31 refused, 30 ok) and `TestMGR7_TakeBackAfterRemovalWithNothingLeftAPI` (internal/api/manager_roles_test.go; shown `/team` max equals what the write allows at 0 and at 30). `TestMGR4_FirstCreditAfterRemovalWithNothingLeft` updated: a never-credited manager now gets one 0-token expiry row instead of none.

## Other readers
- `CreditsNow` and grouped `creditsNow` (handlers_team.go:122): compare latest monthly id to latest expiry id; a marker with no later monthly row still gives true (same answer as before for never-credited managers).
- Team ledger views skip 0-amount rows (handlers_team.go:840), so the new row is not shown, as for the existing 0-token expiry case. No UI/API change needed; UI untouched.

## Red/green
Old logic temporarily restored: the two new tests fail (ledger: "Carla took back 50000 of the admin's fresh credit"; API: shown max 50 and POST 201 instead of 409), plus TestMGR4_First... fails on its updated expectation. New code: all pass.

## Commands
`go build ./... && go vet ./... && go test -count=1 ./...`: exit 0, 0 FAIL lines, all packages ok. TestUPG*, v1.6.1 compat and OpenAPI contract tests pass unchanged.

## Confidence and gaps
Did not run ci.sh, Bazel or e2e (per brief). The red run was done by a temporary revert of the logic (restored afterwards; the file matches the fix). BUILD.bazel needed no change (no files added).
