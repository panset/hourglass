# 10 Requests: result

**Status: done.** Everything on the card and its amendment is built and tested, and `./ci.sh` passes (43 of 43 targets).

## What was done

- **Rules**, `internal/deployments/requests.go`: `Submit` (156), the storing transaction (248), `not_stored` (299), the checks on the hold (323), the deployed state (379, 405), `Get` (428), `Cancel` (457).
- **The request as readers and events see it**, `internal/deployform/request.go`: C3 shape, overdue (computed on read), and the two events' payload.
- **Two event types** in `pkg/hourglass/events.go`, with their rows in the event table test.
- **Four routes** (68 to 72), `internal/api/handlers_deployments.go`; the error codes in `apierr.go`; `api/openapi.yaml`; `schema.gen.ts` regenerated.
- **Changed in task 08's handler:** the test request named an unknown body member in its refusal, so a secret put there by mistake was echoed. Both routes now decode with `decodeSecretJSON` (`handlers_automation.go`), which names none. Covered for the test request by `TestDEP5_SecretValueAppearsNowhere` (`deployment_secret_test.go:197`), seen red with the old decoder.

## Commands

| Command | Outcome |
| --- | --- |
| `./ci.sh` | exit 0; 43 of 43 targets pass |
| `go test ./... -count=1` | exit 0; 972 top-level tests, 2516 with subtests, none failed or skipped |
| `npx vitest run` | 520 UI tests in 32 files pass |
| `go test -race ./internal/api -run DEP -count=2` | pass, no race. An earlier run found one in the secret test's own fake service; it now has a lock. The tests added or changed later passed `-race` in smaller runs |
| `go test -race` on `internal/deployments`, `internal/deployform` | pass |
| `bazel run //:gazelle`, `tools/check_core_generic.sh` | exit 0, OK |
| `TestDEP30_*`, `TestDEP24_*`, `TestDEP23_*` | 10 pass, unedited |

## Tests, and how each was seen to fail

Each break was applied with `go test -overlay`; no file in the tree was changed for it.

| Test | Break that turned it red |
| --- | --- |
| `TestDEP5_SecretValueAppearsNowhere` | secret stored in the answers; logged; redaction off; cut before redaction; unknown member named in the refusal |
| `TestDEP6_OnlyTheHolderCanAsk` | holder check removed; pending release not refused |
| `TestDEP6_OnlyTheHolderAndAdminsSeeARequest` | a stranger can read |
| `TestDEP6_OtherPeopleLearnNothingOfARequest` | a stranger can read; a stranger gets 403, which says the request exists; a manager-only user gets another refusal than the design's |
| `TestDEP6_AHoldThatEndsDuringTheCallStoresNothing` | no re-check in the transaction |
| `TestDEP9_PastTimeIsRefusedAtTheTimeField` | time not compared |
| `TestDEP9_TimeIsStoredInUTC` | offset dropped |
| `TestDEP10_FormIsCheckedBeforeTheReceiverIsCalled` | answers not checked |
| `TestDEP10_RefusalStoresNothingAndCarriesFieldMessages` | refusal taken as accepted; field messages dropped |
| `TestDEP10_SlowOrUnreachableReceiverIsAutomationUnavailable` | wrong code; reason told to a developer |
| `TestDEP10_AnAcceptedRequestIsStoredWhenTheBrowserHasGone` | the browser's context used after the call |
| `TestDEP11_OneOpenRequestPerHold` | one id for every attempt; `created_at` 7 seconds early; open request not looked for before the call; `not_stored` not sent |
| `TestDEP12_HolderChangesAndCancelsOnlyWhileScheduled` | phase of the replaced request not checked; holder cancels anything open |
| `TestDEP12_ChangeIsANewRequestValidatedAgain` | no re-check; old one cancelled before the call; `replaced` sent before the commit; `replaced` never sent |
| `TestDEP12_CancelTellsTheService` | no event |
| `TestDEP12_AdminCancelNeedsAReasonAndIsAudited` | reason not required; no audit row |
| `TestDEP12_HolderCancelsAnOverdueRequest` | overdue not considered |
| `TestDEP12_HolderReadsWhyAnAdminEndedTheRequest` | `end_note` left out |
| `TestDEP14_ReadOfOneRequestHasItsTimes` | `due_at` left out; `created_at` taken from another column |
| `TestDEP2_FormChangedIsItsOwnRefusal` | revision not compared |
| `TestDEP2_RequestKeepsItsLabelsAndAnswersAfterAFormEdit` | labels read from today's form |
| `TestDEP18_UndeployOnlyOnTheCallersDeployedHold` | undeploy of anything; no wait for the first poll; old poll trusted after a success |
| `TestDEP1_NothingIsStoredAfterTheFeatureIsTurnedOff` | feature not checked again |

Not broken on purpose: `TestDEP13_*` (two, `internal/deployform/request_test.go`) and `TestDEP29_RequestKeepsTheModeItWasMadeIn`.

The races use real goroutines held in the receiver together: 2 and 8 submits at once, 2 changes at once (10 rounds), due against change (20 rounds), a report against a cancel (20 rounds).

## Who else can reach the two `{id}` routes

The MGR10 guard no longer covers `GET /deployment-requests/{id}` and `POST /deployment-requests/{id}/cancel`. `TestDEP6_OtherPeopleLearnNothingOfARequest` (`deployment_requests_test.go:360`) does, for an open and for an ended request:

| Caller | Line | Answer on both routes |
| --- | --- | --- |
| Another developer | 379 | 404 `not_found` |
| The holder's own manager, also a developer | 380 | 404 `not_found` |
| A manager-only user, above that manager | 381 | 409 `not_configured`: the feature is never available to someone who cannot hold a setup |

Each cancel is sent with no body, with a reason and with a broken body. Every answer is byte for byte the one for a request that does not exist, and the request is unchanged. Another developer was already asserted in `TestDEP6_OnlyTheHolderAndAdminsSeeARequest` (326); the two manager cases were missing from the named tests and are new. `TestDEP6_OnlyTheHolderCanAsk` is about submitting only.

## Changed existing tests

- **MGR10** (`internal/api/manager_roles_test.go:223`): `&& !strings.Contains(r.Pattern, "/deployment-requests/")` added to the route loop's condition; nothing else in that file. Allowed by the orchestrator, a REVIEW decision.
- **Route count** (`router_test.go`): 68 to 72. Its `seed` also stores request 1, because every route is called with id 1.
- **Event table** (`pkg/hourglass/hourglass_test.go`): two rows, `deployment_request.due` and `deployment_request.cancelled`.
- **`perf_scale_test.go`**: it walks every GET route and wants 200. Added: the `requestID` field (gofmt realigned the struct); in `seedScale`, the setting on, the sample form and one due request on the caller's hold; in `scaleRoutes`, the case that puts that id in the path; one import. No assertion changed.
- **Lists a new route is added to:** `probeOps`, `probe`, `permExtraCover` and `ruleRefusal` with two helpers (`permissions_test.go`), and the contract test's requests (`contract_test.go`). `ruleRefusal` gained one case: who gets `not_configured`.

## Decisions for the orchestrator

1. The MGR10 line: decided, see "Changed existing tests".
2. **Feature turned off during the call:** the storing transaction checks availability again, so nothing is stored, and the service gets `not_stored`. The design lists only the hold and the open request.
3. **`details.reason`** on `automation_unavailable` is given only to an admin. The design names the key and also says the reason is for admins.
4. **After a success, "not known yet" applies to the setup**, not the hold, so a new holder waits for the next poll too.
5. **`hold_id` that is not the caller's hold here** is 400 on `hold_id`, with one message whether or not that hold exists.
6. **An admin who holds the setup** and gives no reason cancels as its holder; a holder who is no admin and gives a reason is refused.
7. **`Service.Connect`** hands the events and the poll view to the service from `api.New`, because `internal/app` is out of scope.
8. **A failed commit:** `not_stored` is sent only once the row is confirmed absent. If the database cannot be read, nothing is sent and an error is logged; the service then finds the request missing from the read.

## For the next tasks

- **11:** `deployform.DueEvent`, `ServiceRequestOf` (the C3 item), `OverdueAfter`, `Overdue`. `Connect` can move into `deployments.Deps`. `Cancel` already lets an admin end a due or in-progress request. The tests `TestDEP10_LateAccept...` and `TestDEP12_AdminClosesARequestThatIsDueOrInProgress` are still 11's.
- **13:** `deployform.CancelledEvent`; set `EndReason` on the row and queue it after the commit.
- **14:** `Service.Deployed(setupName, lastEnded)` for the deploy and undeploy flags; pass the setup's row from `LastEndedDeploymentRequests`.
- Until 11, nothing makes a scheduled request due.

## Files changed

New: `internal/deployments/requests.go`; `internal/deployform/request.go`, `request_test.go`; `internal/api/handlers_deployments.go`, `deployment_requests_test.go`, `deployment_change_test.go`, `deployment_secret_test.go`.
Edited: `internal/deployments/deployments.go`; `internal/deployform/format.go` (comment); `pkg/hourglass/events.go`, `hourglass_test.go`; in `internal/api`: `api.go`, `routes.go`, `helpers.go`, `handlers_automation.go`, `apierr/apierr.go`, `router_test.go`, `permissions_test.go`, `contract_test.go`, `perf_scale_test.go`, `manager_roles_test.go`; `api/openapi.yaml`; `ui/src/api/schema.gen.ts` (generated); `BUILD.bazel` files by Gazelle.

## Confidence and gaps

- The secret test's receiver is a small HTTP client in the test: core may not import `hooks/webhook`, also not in a test. The real webhook has its own tests from task 08. The two have not been run together here.
- The secret search looks for every run of six letters and digits of the secret, so it finds escaped and cut copies, but not an encoded one such as base64.
- `not_stored` after a commit whose outcome is unknown is reasoned, not tested; a transaction that fails and rolls back is tested.
- Not tried in a running server or a browser.
