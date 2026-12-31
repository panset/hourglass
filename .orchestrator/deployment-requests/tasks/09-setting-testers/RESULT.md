# 09 The setting, testers, availability, the admin status: result

Status: **done**. `./ci.sh` exits 0: "Executed 11 out of 43 tests: 43 tests pass" (Bazel targets; the rest were cached).
`go test ./... -count=1`: 946 top-level Go tests ran, 2468 with subtests; none failed or skipped. UI: 520 tests in 32 files.

## What was built
- **Rules** `internal/deployments/availability.go`: `Available` (line 58), `SetMode` (92), `AddTester` (122), `Status` (198).
- **Routes** `internal/api/handlers_automation.go`, from line 265; the route table goes from 64 to 68:

| Route | Answer |
| --- | --- |
| `GET /api/v1/admin/automation` | 200 in every mode: `mode`, `form`, `receiver`, `service_accounts`, `provider_configured`, `last_test`, `testers`, `tester_requests`, `calls` (20) |
| `PUT /api/v1/admin/automation/mode` | 200 `{"mode"}`; 409 `conflict` that names the missing form, receiver or both when leaving off |
| `POST /api/v1/admin/automation/testers` | 201 with `id`, `name`, `email`; each refusal has its own message, with `field` `email` |
| `DELETE /api/v1/admin/automation/testers/{id}` | 204; 404 when the user is not a tester |

- **Audit**: `automation.mode`, `automation.tester_add`, `automation.tester_remove`, each in the transaction of its change.
- **Receiver removed**: nobody has the feature, the stored setting stays, and the start logs a warning.

## Existing test lines changed
- `internal/api/router_test.go`: route count 64 to 68. The helper `seed` also adds user 1 as a tester, because
  `TestAUTH4_AdminSessionReachesEveryRealHandler` calls every `{id}` route with id 1 and refuses a 404. No assertion changed there.
- `internal/api/permissions_test.go` (`probeOps`, `probe`, `permExtraCover`) and `contract_test.go`: additions only.

The `TestDEP30_*`, `TestDEP24_*` and `TestDEP23_*` tests (10) pass unedited.

## Tests, and how each was seen to fail
The breaks ran through `go test -overlay`, so no repository file was altered.

| Test | Break that turned it red |
| --- | --- |
| `TestDEP1_ModeCannotLeaveOffWithoutFormAndReceiver` (api) | Check dropped; receiver ignored; form ignored; only the form named |
| `TestDEP1_ModeChangeIsAudited` (api) | No row; wrong before; a row for the same mode again |
| `TestDEP1_ReceiverRemovedMakesTheFeatureUnavailable` (deployments) | Available without a receiver; no start warning |
| `TestDEP1_AdminRoutesAnswerAfterTheReceiverIsRemoved` (api) | Check dropped; receiver ignored |
| `TestDEP27_TesterChangesAreAudited` (api) | No row for an add; none for a removal |
| `TestDEP27_TestersAreNamedAndEachRefusalSaysWhy` (api) | Email left out; one message for all; ineligible person accepted; no message of its own for the local admin |
| `TestDEP27_AvailableToTestersWhileTestingAndToEveryAcquirerWhenOn` (deployments) | Testing open to all; manager-only user, inactive user or local admin let in |
| `TestDEP27_OnlyAnAdminReadsOrChangesTheSetup` (api) | The four routes opened to every role |
| `TestDEP29_StatusNamesEachMissingItem` (api) | Form always saved; provider always configured; one scope enough; last call taken for the last test; counts swapped |
| `TestDEP29_DisabledAccountDoesNotCount` (api) | Disabled account listed |

## Decisions for the orchestrator
1. **The start warning is logged by `deployments.New`**, not by `internal/app`, which this task may not write. It runs once per start.
2. The status has no separate list of what is missing. Each item says so itself: `saved` false, `configured` false, an empty list, null.
3. The form and the receiver are checked only when the mode leaves off. With the receiver gone, testing to on is still accepted
   and nobody gets the feature. The design and `UX.md` 9.2 both word it as "leaving off".
4. A refused tester is 400 `validation`; "already a tester" is 409 `conflict`. The design gives the messages but no codes.
5. An email two active people share is refused: "More than one person signs in with this email." `UX.md` 9.4 lacks this case.
   Transfers refuse such an email too.
6. The built-in administrator has no email, so it is recognised by its username.
7. An existing tester who can no longer acquire stays on the list, without the feature, until removed.
8. Setting the mode it already has answers 200 and writes no audit row.
9. `tester_requests` counts every request made while the mode was testing, as the existing store query does.

## For the next tasks
- **10**: `Service.Available(ctx, r, userID)` takes the store or a transaction, so the check can run again inside one. For
  `created_mode`, read `settings.LoadAutomationMode`.
- **11**: the scope names are `deployments.ScopeRequestsRead` and `ScopeRequestsWrite`. `internal/auth` does not know them yet, so
  **no admin can give an account both scopes until task 11 adds them**. Point these constants at the ones in `auth` then.
- **14**: `TestDEP1_ReceiverRemovedMakesTheFeatureUnavailable` exists in `internal/deployments`; the user routes still need theirs in
  `internal/api`. `TestDEP27_TestingToOnNeedsNothingElse` is left to 14, as its card says.
- **16**: the schemas are `AutomationStatus`, `AutomationTester`, `AutomationCall` and `AutomationMode`. A tester's `id` is the user's id.
- **22**: the audit log has three new actions.

## Files changed
- New: `internal/deployments/{availability,availability_test}.go`, `internal/api/automation_test.go`
- Changed: `internal/deployments/{deployments,testrequest}.go`, `internal/api/{admin_common,api,routes,handlers_automation}.go`,
  `internal/api/{router,permissions,contract}_test.go`, `api/openapi.yaml`, `ui/src/api/schema.gen.ts` (regenerated), and the
  `BUILD.bazel` of `internal/api` and `internal/deployments`

## Commands
`npm run gen:api`; `bazel run //:gazelle`; `tools/check_core_generic.sh` (OK); `go test ./... -count=1 -v`; `go test -race` on the
DEP-1, DEP-27 and DEP-29 tests; `npx vitest run`; the breaks; `./ci.sh`. No git writes; ports 8080 and 8081 not used.

## Confidence and gaps
- `Available` has no caller yet; tasks 10 and 14 use it first. That a non-tester is refused on a user route is not shown here.
- The start warning is tested on `deployments.New`, not on a whole server start.
- A saved form in an unknown format makes the status answer 500, as it does the form routes (task 07's gap).
- The status is several reads, not one snapshot, so a change made during the read can show in one part and not another.
