# 14 What a user may do: result

**Status: done.** Everything on the card and its amendment is built and tested; `./ci.sh` passes (43 of 43 targets).
No existing assertion had to move beyond the route count: there was no fifth test. One point where the design may fall short of DEP-16 is
built as the design says and is the first item under "Decisions for the orchestrator".

## What was built

- **The rules**, `internal/deployments/access.go`: `AccessOf` (41) reads what one user may do with a fixed number of queries; `CanAcquireAndDeploy` (85),
  `OpenRequest` (94), `Hold` (103); `Requests` (130) for the admin's list; `holderCanCancel` (146), now also used by `Cancel` in `requests.go`.
- **`GET /api/v1/setups`**: `automation`. Free setup: `can_acquire_and_deploy: true` and nothing else. The caller's own hold: `can_deploy`, `can_undeploy`,
  `form_revision`, `request` (with `can_change`, `can_cancel`; `end_reason` and `confirmed` only where they apply). Absent otherwise, on anyone else's hold always, for admins too.
- **`GET /api/v1/me/holds`**: `automation_available: true` and `open_request`, on active holds only. The answers of acquire and release, which share the shape, never have them.
- **`GET /api/v1/admin/automation/requests`** (`internal/api/handlers_automation.go:476`): every open request, then the last ended one of each setup, in every mode. 74 to 75 routes.
- `api/openapi.yaml`: `SetupAutomation`, `SetupAutomationRequest`, `AutomationRequest`, `AutomationRequestList`; `schema.gen.ts` regenerated.

## Commands

| Command | Outcome |
| --- | --- |
| `./ci.sh` | exit 0; 43 of 43 targets pass |
| `go test ./... -count=1` | exit 0; **1015 top-level Go tests and 2518 subtests** passed, none failed or skipped |
| `npx vitest run` | **520 UI tests** in 32 files pass; no UI test changed |
| `go test -race` | `internal/deployments`, and the DEP-1, 7, 16, 27 tests of `internal/api`: pass, no race |
| `bazel run //:gazelle`, `tools/check_core_generic.sh` | done; OK |
| `TestDEP30_*`, `TestDEP24_*`, `TestDEP23_UpgradedAccountsHoldNoNewScope` | pass, unedited |

## Tests

In `internal/api/deployment_access_test.go` unless marked (L), `deployment_list_test.go`.

| Test | What it holds |
| --- | --- |
| `TestDEP1_OffAfterInstallAndEveryRequestRouteAnswersNotConfigured` | after an install, with a form saved, and off again after use; four kinds of user and a service account with both scopes; no event |
| `TestDEP1_OpenRequestsRunToAnEndAfterTheModeMovesBack` | back to testing and to off |
| `TestDEP1_ReceiverRemovedMakesTheFeatureUnavailable` | the user routes; the one of task 09 in `internal/deployments` stays |
| `TestDEP1_ManagersAndTheLocalAdminAreOfferedNothing` (extra) | also when they are testers |
| `TestDEP1_FreeSetupIsOfferedOnlyWhenItCouldBeDeployed` (extra) | deployed, disabled, before the first poll, after a failed poll, after a success |
| `TestDEP27_NonTesterGetsExactlyWhatOffGives` | status, headers and body byte for byte: every user-readable GET and the refused writes, six people, with open, failed, cancelled and confirmed requests |
| `TestDEP27_TestingToOnNeedsNothingElse` | |
| `TestDEP7_HoldWithoutARequestIsUnchanged` | acquire, deploy by hand, transfer, pending release, forced release: same answers and events off and on |
| `TestDEP7_MyHoldsSayWhenTheFeatureIsAvailable` | |
| `TestDEP14_SetupsCarryWhatEachRowNeeds` (extra) | 51 cases of R1 to R8: the whole object compared; then every action not offered is refused by its route and every offered one accepted |
| `TestDEP14_SetupsSayWhyARequestEndedAndWhetherItIsConfirmed` | |
| `TestDEP16_AdminSeesOpenRequestsAndTheLastResultPerSetup` (L), `TestDEP16_ListNamesTheHolderTheTimesAndWhyARequestEnded` (L) | |
| `TestDEP23_EveryNewRouteForEveryPrincipalInEveryMode` (L) | 14 routes, 12 principals, 5 states of setting and testers: 840 combinations. The routes are counted against v1.9.0's contract, and the expected access is written out, not read from the route table |

**Seen to fail.** 42 deliberate breaks through `go test -overlay` (no repository file altered); all red in the end. By test:

| Test | Some of the breaks that turned it red |
| --- | --- |
| DEP-1 Off | mode not looked at; form route not gated; body read before the setting; free offer without availability; ended request shown |
| DEP-1 OpenRequests | open request hidden; ended one shown; change offered; `form_revision` sent |
| DEP-1 Receiver | receiver not needed |
| DEP-1 Managers; Free | manager and local admin let in; offered when deployed, not known, or disabled |
| DEP-27 NonTester; TestingToOn | testing open to all; another message for a non-tester; `automation_available` missing |
| DEP-7 Hold; MyHolds | automation on anyone's hold; fields on released holds; `automation_available` always or never |
| DEP-14 (both) | `confirmed` missing or on any success; `end_reason` missing; admin's note in the row; `updated_at` wrong; pending release, open request or unknown state still offers; change offered whatever is deployed |
| DEP-16 (both) | open or ended ones missing; no overdue; no note; no `due_at`; raw name |
| DEP-23 | list open to every role; a service route under the other scope; a stranger reads a request |

Two breaks were green at first and made the tests stronger: the matrix took its expectation from the route table, and no test sent a broken body while off.
Two of my new tests also failed now and then on timing (order of a direct and a queued event; `queue_length` on the collector page). Both now wait for the event queue;
120 repeated runs were green afterwards.

## Changed lines of existing tests

- `router_test.go`: 74 to 75 on two lines (the count and its message).
- `permissions_test.go`: the new route in `probeOps`, `probe` and `permExtraCover`.
- `contract_test.go`, `deploymentRequests`: calls added so that each shape of the three lists is checked against the schema. No assertion changed.

## Decisions for the orchestrator

1. **For the owner or the design: a changed request hides the last result.** DEP-16 asks for "the last result for each setup"; the design says "the last ended request", and I built
   that. When a holder changes a scheduled request, the old one ends as `replaced` and becomes the last ended one. The list then shows the new request and a "Cancelled"
   row, and an earlier "Failed" is gone. `UX.md` 9.5 has no words for `replaced` either. Suggested: leave `replaced` requests out of "last ended" in this list. Not done.
2. **`can_change` follows A2's deployed check too.** When the setup was deployed by hand after a deploy was scheduled, or before the first poll after a start, a change would be refused, so it is not offered. Cancel still is.
3. **`form_revision` is absent when the feature is not available** and only an open request shows. The design is silent.
4. **Someone who became manager-only while holding a setup with an open request** still sees that request (D2, D3: "or the hold has an open request"), with Cancel and nothing else. This follows from the rule and has no test of its own.
5. `SetupAutomation` is one schema with optional members, so that the UI needs no type guard.
6. Order of the admin's list: open ones by id, then ended ones by setup. The page sorts for itself (`UX.md` 9.5). `holder` is the person who made the request.

## For the next tasks

- **15:** `end_note` is only in the request's own route and in the admin's list. The expected access table is in `TestDEP23_EveryNewRouteForEveryPrincipalInEveryMode`.
- **16:** the list is `{"requests": [...]}`; `holder` is `{id, name}`; `release_when_deleted` is left out on purpose. `replaced` needs a wording or decision 1.
- **17:** an own hold always has `automation` when the feature is available, also with nothing to offer: that is what the "Acquired" badge goes by. `request` is null when there is none.
- **17b:** `open_request` has `action`, `phase`, `run_at`; an overdue one has phase `due`.

## Files changed

New: `internal/deployments/access.go`, `internal/api/deployment_access_test.go`, `internal/api/deployment_list_test.go`.
Edited: `internal/deployments/requests.go` (one condition moved into a function); in `internal/api`: `api.go`, `routes.go`, `handlers_user.go`, `handlers_automation.go`,
`handlers_deployments.go`, `user_views.go`, `router_test.go`, `permissions_test.go`, `contract_test.go`; `api/openapi.yaml`; `ui/src/api/schema.gen.ts` (generated);
`BUILD.bazel` of `internal/api` and `internal/deployments` (Gazelle). No migration, fixture, UI page or `docs/` change. No git writes; ports 8080 and 8081 not used.

## Confidence and gaps

- The lists are several reads, not one snapshot. A poll or a report during a request can make one answer a moment out of date; the routes check again.
- R7 with a deploy, pending release and a setup the poll does not report cannot be reached: that poll completes the release. So "either" in the design's column is not tested for a pending hold that is not reported.
- After an undeploy succeeded, whether a free setup is offered to others waits for the next poll, so an attentive user could infer that something ended there. It follows from A2.
- Not tried in a running server or a browser. The full-size scale test (`HOURGLASS_SCALE_TEST=1`) was not run; the reduced one passes with a constant number of statements.
