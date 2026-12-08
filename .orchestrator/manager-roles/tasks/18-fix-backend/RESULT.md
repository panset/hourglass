# 18 Fix backend defects D1, D2 and close Go test gaps (D8) - RESULT

Date 2026-12-07. Status: done. Nothing committed.

## What changed
- D1 (V3): `internal/api/handlers_team.go`. New `teamSight` (viewer, their tree, their chain above). `/team`:
  `actorList` merges every actor outside it into one `{display_name:"Another manager", tokens}` entry with no
  `actor_id`. `/team/ledger` (manager route only): a transfer's counterpart and its `actor_name` become
  "Another manager" with no id when not visible. Admin routes (`/admin/teams/{id}/ledger`) pass nil = full names.
  Admin-written rows (grant, monthly, role removal) keep the admin's name (an admin is not a "manager outside the
  view"; inference of intent). My usage (`/me/ledger`, `/me` latest_takeback) is untouched (V5).
- D2 (B4/B6): `internal/store/teams.go`: `liveTransfer` condition; `TransferNet` (used inside the write transaction
  by `internal/ledger/service.go:766`) and new `TransferLiveSums` (used for the `/team` take-back figures,
  `handlers_team.go`) count only transfers whose row in the member's ledger is newer than the member's latest
  in-period team expiry (kind team) or reset (kind own). `internal/ledger/team.go` `TakeBackMax` unchanged.
- Own tokens: affected, by an in-period admin reset (reset brings the balance to the allowance, removing what was
  assigned; before: Carla assigns 100, reset, Carla could still take back 100 of the allowance). Fixed and tested.
  Month-end expiry/carryover is in the closing period, so not affected. Role removal of the developer role writes
  no ledger row (T7), not affected. Shown "can take back" figures equal the write (same filter), tested via API.
- `api/openapi.yaml`: `ActorTokens.actor_id` optional (required list now display_name, tokens); new schema
  `TeamLedgerCounterpart` (id optional) used by `TeamLedgerEntry.counterpart`. `ui/src/api/schema.gen.ts`
  regenerated with `npm run gen:api` (generated file only).
  NOTE for the UI agent: `ui/src/pages/team/PersonDialog.tsx:81-82` now fails `npm run typecheck` (`you(a.actor_id, ...)`
  takes a number; `actor_id` is `number | undefined`). `ui/src/pages/admin-users/index.tsx:128` also fails typecheck
  (`number | null`), not caused by this task (inference: in-flight UI work). `src/lib/team.ts:113` uses only
  `counterpart?.display_name`, unaffected.

## Tests (new)
- api: `TestMGR10_ManagerDoesNotLearnManagersOutsideTheTree` (verifier scenario; raw-body search for name and id in
  /team, both ledgers; Carla named; admin route and Mei's My usage still name Ben),
  `TestMGR7_TakeBackIgnoresWhatAnExpiryOrResetRemoved` (D2 via API, team and own, figure equals write),
  `TestMGR2_AddPeopleWritesOneAuditRowPerPersonPlaced` (D2 rule: counts `user.manager` rows),
  `TestMGR3_RemovingDeveloperRoleKeepsTeamTokensAndOwnBalance` (T7).
- ledger: `TestMGR7_TeamTakeBackAfterRoleRemovedAndRestored` (verifier test made permanent),
  `TestMGR7_TeamTakeBackIsAssignedOnlyUnderAnythingLeft` (B6 under both modes), `TestMGR7_OwnTakeBackAfterAReset`.

## Before / after
Before (both fixes switched off temporarily): FAIL `TestMGR10_ManagerDoesNotLearnManagersOutsideTheTree` ("Ana's
/team names Ben"), `TestMGR7_TakeBackIgnoresWhatAnExpiryOrResetRemoved` (max 50 shown, write 201),
`TestMGR7_TeamTakeBackAfterRoleRemovedAndRestored` ("Carla took back 50000 of the admin's fresh credit"),
`TestMGR7_OwnTakeBackAfterAReset`. After: all pass. The other three new tests (B6 anything_left, Add people audit,
T7) pass on old and new code: they close gaps, they are not regressions of a bug.

## Commands
`go build ./... && go vet ./...` exit 0. `go test -json ./...` (gotest.json): 36 packages ok, 2092 tests passed, 0
failed, includes TestUPG4_*, the v1.6.1 compat test and the OpenAPI contract tests (TestUI2_ContractResponsesMatchSchemas,
TestContract_*). `gofmt -l internal` lists only `internal/auth/oidc_test.go`, which has no diff in git (pre-existing).

## Files changed
internal/store/teams.go, internal/api/handlers_team.go, internal/api/manager_roles_test.go,
internal/ledger/team_service_test.go, api/openapi.yaml, ui/src/api/schema.gen.ts, this folder.

## Confidence and gaps
- A transfer with no row in the member's ledger counts as standing (only happens in the store-level test fixture).
- After a reset, a take-back refusal reads `never_assigned` (assigned is computed over standing transfers); wording only.
- "Another manager" is also shown for a non-manager counterpart who left the viewer's tree (e.g. a member moved
  away): inference that this is intended ("any other actor").
- Not run: Bazel, ci.sh, e2e, UI tests.
