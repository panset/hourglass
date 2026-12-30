# 11 Schedule and status: result

**Status: done.** Everything on the card is built and tested, and `./ci.sh` passes (43 of 43 targets). The orchestrator allowed
two edits to existing tests and added the repair of a flaky test of task 08; all three are below.

## What was built

- **The loop**, `internal/deployments/schedule.go`: `Run` (a pass at once, then every 10 seconds; the wait is injected as
  `Deps.After`) and `RunOnce`. The due event is queued inside the transaction. The setting is not looked at.
- **Start and stop**, `internal/app/app.go`: started beside the collector; stopped after HTTP and before the dispatcher and the store.
- **Read and report**, `internal/deployments/status.go`: `OpenRequests`, `RequireReportable`, `Report`.
- **Routes** (72 to 74), `internal/api/handlers_integration.go`:
  `GET /api/v1/integration/deployment-requests` (`deployment_requests:read`) and
  `POST /api/v1/integration/deployment-requests/{id}/status` (`deployment_requests:write`).
- **Scopes**: `auth.ScopeDeploymentRequestsRead` and `...Write`, last in `auth.Scopes()`; the constants in `internal/deployments` point at them.
- Overdue was already computed on read (task 10). The webhook already passes both event types whatever `types` says (task 08). `confirmed_at` is not set here.

## Commands

| Command | Outcome |
| --- | --- |
| `./ci.sh` | exit 0; 43 of 43 targets pass |
| `go test ./... -count=1 -v` | exit 0; 985 top-level tests, 2533 with subtests; none failed or skipped |
| `npx vitest run` | 520 UI tests in 32 files pass; the UI test that counts scopes is untouched and passes |
| `go test -race` on the DEP-10 to DEP-15, DEP-22, DEP-23 and SVC tests | pass |
| `bazel run //:gazelle`, `tools/check_core_generic.sh` | exit 0, OK |
| `TestDEP30_*`, `TestDEP24_*`, `TestDEP23_UpgradedAccountsHoldNoNewScope` | pass, unedited |

## Tests, and how each was seen to fail

Each break ran through `go test -overlay`; no file in the tree was changed for it.

| Test | Break that turned it red |
| --- | --- |
| `TestDEP13_ScheduledRequestBecomesDueAtItsTime` (deployments) | never due; no event; waits a minute; stops when the mode is off |
| `TestDEP13_DueEventIsQueuedInsideTheTransaction` (deployments, extra) | event queued after the commit |
| `TestDEP13_OverdueTenMinutesAfterDueWithNoStatus` (deployments) | 20 minutes; overdue in any open phase |
| `TestDEP13_DueAtStartWhenTheTimePassedWhileDown` (app) | loop not started by the app; first pass after the wait |
| `TestDEP13_CancelledIsNeverToldBeforeDue` (api, extra, 20 races) | no event. It stayed out of the red list when the event was queued after the commit; the deterministic test above is what pins that |
| `TestDEP14_StatusIsShownToTheHolderAndToNoOtherUser` | message not stored; readable by anyone; the report releases the hold |
| `TestDEP14_ReportForAMissingOrEndedRequestHasItsOwnError` | each refusal given another code; no stale check; no 2-minute limit; body read before the setting |
| `TestDEP15_ResolvedValueAndFailureReasonAreShown` | resolved values dropped; keys not checked |
| `TestDEP22_ServiceThatGetsNoEventStillCarriesOutADueRequest` | never due; read lists only due requests; missing request given another code |
| `TestDEP22_ReadLeavesOutBalancesLedgerSettingsAndAudit` | a member added; refused while off with a request open; never refused while off; one query per request |
| `TestDEP23_EachNewIntegrationRouteHasItsOwnScope`, `TestSVC3_`, `TestSVC8_` | a route given another scope; (DEP-23) the answer to a report shows the request |
| `TestDEP10_LateAcceptStoresNothingAndItsReportIsNotFound` | a late accept stored |
| `TestDEP12_AdminClosesARequestThatIsDueOrInProgress` | service not told; not allowed in progress |

## Changed existing tests

- **REVIEW, allowed by the orchestrator:** `internal/api/weights_report_test.go:708`, `TestWGT11_ScopeAddedLastAndNotGrantedToExistingAccounts`.
  It pinned `auth.Scopes()` to five scopes. The list now ends `"weights:write",` / `"deployment_requests:read", "deployment_requests:write"}`. Nothing else in that file changed.
- **REVIEW, allowed by the orchestrator:** `internal/api/contract_test.go:358`, one line in `callBearer`:
  `req.RemoteAddr = fmt.Sprintf("192.0.2.%d:1234", 1+len(path)%250) // the limit of failed attempts is per address`.
  `TestUI2_ContractResponsesMatchSchemas` sends one refused token to each integration route; with seven routes the sixth got 429 from the
  limit of five. The seven paths there have seven different lengths, so seven addresses. No assertion changed: each route must still answer 401.
  The limit itself (five failed attempts from one address, then 429) is asserted by `TestSVC7_LimiterPerAddress`
  (`internal/auth/service_test.go:199`), in a file this task did not touch, and by
  `TestSVC7_FailedBearerAttemptsAreRateLimitedPerAddress` (`internal/api/service_accounts_test.go`), a test it did not change.
- `internal/app/receiver_test.go`: the flaky test, see the next section. No assertion changed.
- Route count 72 to 74 (`router_test.go`); two rows in `svcDesignRoutes`. `TestSVC3_` compares with `auth.Scopes()`, so it needed no edit.
- Lists a new route is added to: `probeOps`, `probe`, `permExtraCover` (`permissions_test.go`).
- `contract_test.go`: task 10's `deploymentRequests` now reports through the new route instead of the store, in a new helper `deploymentService`. No assertion was removed.

## The flaky test of task 08

`TestDEP28_ShutdownCancelsACallInFlight` failed 5 of 60 runs with this task's loop taken out. **It was the test, not the product.**

- **Cause.** The test used `http.DefaultClient`, which keeps connections. For the test request the client can dial a second connection and
  then send the request on the first, which has just become idle. The second never carries a request. Go's `Server.Shutdown`
  (`net/http/server.go:3339`, Go 1.27.4) waits over 5 seconds before it closes such a connection, and `internal/app/app.go` waits for `Shutdown`.
  The test allows 5 seconds for the whole stop.
- **Evidence.** With connection states logged, 3 of 60 runs failed; all 3 had a connection that never carried a request, and none of the 57
  that passed did. In the failed runs the connection of the waiting request closed in the same millisecond as the shutdown began: the call was cancelled at once.
- **Fix.** The test's client opens one connection per request (`internal/app/receiver_test.go:86`), with a comment that says why. No sleep, no longer limit, no assertion changed.
- **Proof.** 1000 runs, and 300 with `-race`, each loop run alone: no failure and no race. With `deploySvc.Close()` taken out of the shutdown it fails 3 of 3:
  the stop takes 10 seconds, the waiting request gets no answer, and no call row is written.
- **What remains in the product:** a browser that holds an unused connection can delay a stop by about 6 seconds, inside the 10-second bound.
  It delays no call, and it is how Go's server stops; it is older than this feature. I changed nothing there.

## Decisions for the orchestrator

1. The two allowed edits above, both REVIEW.
2. **The answer to a report** is only `id`, `phase`, `observed_at`, `received_at`. The design names none. Returning the request
   would show an account with only the write scope what the read scope guards.
3. `message` is optional, also for `failed`; a report without one clears the message before it. It is trimmed; over 500 characters is 400.
4. `resolved` replaces the values reported earlier; without it they stay. A value is at most 500 characters. An unknown key is refused without being repeated.
5. The body is checked before the request is looked up, so a bad body for a missing request is 400.
6. The read leaves out an open request whose hold has ended. Until task 13 ends requests with their holds, releasing a hold
   leaves such a request open in the database: the read does not list it, but it still counts as open for `not_configured`.
7. The loop takes the write lock only when some request is open.
8. A request whose event cannot be built still becomes due, with an error in the log, so that it does not hold up the others.
9. A year before 1 in `observed_at` is refused: stored, it would make the request unreadable.

## For the next tasks

- **13**: `Report` sets `StatusReceivedAt` (milliseconds), which `DeploymentRequestsToConfirm` compares with the poll. See decision 6.
- **14**: the off, testing and on answers of both routes are in `TestDEP22_ReadLeavesOut...` and `TestDEP14_ReportFor...`.
- **16**: `ServiceScope` in `schema.gen.ts` has seven values; the page's own list (`ui/src/pages/admin-service-accounts/api.ts`) still
  has five, so today an admin can grant the two new scopes through the API only.
- **18, 19**: `serviceSide` in `internal/api/deployment_status_test.go` is a scripted service on the two routes.
- **21**: the refusals and their order are described in `api/openapi.yaml`.

## Files changed

New: `internal/deployments/{schedule,status,schedule_test}.go`, `internal/api/deployment_status_test.go`, `internal/app/schedule_test.go`.
Edited: `internal/auth/service.go`; `internal/deployments/{availability,deployments,requests}.go`; `internal/app/app.go`; in `internal/api`:
`api.go`, `routes.go`, `handlers_integration.go`, `router_test.go`, `service_accounts_test.go`, `permissions_test.go`, `contract_test.go`, `weights_report_test.go`; `internal/app/receiver_test.go`;
`api/openapi.yaml`; `ui/src/api/schema.gen.ts` (generated); `BUILD.bazel` files by Gazelle. `pkg/hourglass` needed no change.

## Confidence and gaps

- The order of the shutdown (loop before dispatcher and store) is in the code but has no test that fails when it is changed.
- "Within 10 seconds" is the wait between two passes; the pass itself adds milliseconds. The real 10-second wait was not run in a test.
- The real webhook hook was not run together with these routes, and nothing was tried in a running server or a browser.
