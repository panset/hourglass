# 13 Hold changes, undeploy with release, the charging pins: result

**Status: done.** Everything on the card and its amendment is built and tested; `./ci.sh` passes (43 of 43 targets).
No existing assertion had to move: there was no fifth test. No contradiction between design and requirements found.

## What was built

- **A request ends with its hold (DEP-20).** `endRequests` (`internal/holds/holds.go:175`) calls
  `CancelOpenDeploymentRequestsForHold` inside the transaction of the holder's or an admin's release (460), a pending release's start (522),
  a service release (583) and a transfer accept (`transfer.go:177`). `completeRelease` does it in the poll (`internal/collector/collector.go:784`).
  Events are queued after the commit, before `hold.released` or `hold.transferred`. A search of non-test code found no other caller that ends a hold.
- **Undeploy with release (DEP-19).** `completeRelease` (`collector.go:765`) has the second condition. The store is asked inside the poll's
  write transaction (581), by the hold's current id. `internal/deployments` is unchanged and releases nothing.
- **A poll confirms a success (DEP-14).** `confirmDeployments` (`collector.go:744`, called at 571) runs query and setter of 04b in the
  poll's write transaction with the same poll time, before any release.
- **The prune.** `PruneDeployments` (`internal/store/deployments.go:575`) keeps the latest request of every hold with `released_at` null,
  and the daily prune calls it (`collector.go:222`). "Latest" is now one constant, `latestOfHold` (57), for the prune, the release and the confirmation.
- "No Deploy or Undeploy between a success and the next successful poll" was already built by task 10 (`Service.Deployed`); I changed nothing there.
- A hold with no request runs the same statements as before plus reads that find nothing, and an update that matches no row.

## Commands

| Command | Outcome |
| --- | --- |
| `./ci.sh` | exit 0; 43 of 43 targets pass (12 executed, the rest cached) |
| `go test ./... -count=1 -v` | exit 0; **1001 top-level Go tests, 2625 with subtests**; none failed or skipped |
| `npx vitest run` | **520 UI tests** in 32 files pass |
| `go test -race` | whole of `internal/store`, `holds`, `collector`, `deployments`, `deployform` before the last small edit; after it, the DEP and HOLD tests of `holds` and `collector` and the DEP-19 and DEP-20 tests of `internal/api`. No race |
| `bazel run //:gazelle`, `tools/check_core_generic.sh` | done; OK |
| `TestDEP30_*`, `TestDEP24_*`, `TestDEP23_*`, `TestDeploymentCallsAndPrune` | pass, unedited |

## Tests, and how each was seen to fail

33 deliberate breaks, each through `go test -overlay`, so no file in the tree was altered. All went red.

| Test | Where | Breaks that turned it red |
| --- | --- | --- |
| `TestDEP20_ARequestEndsWithItsHold` | `internal/holds`, `internal/collector`, `internal/api` | each of the five calls removed; one in progress ended at the start of a pending release; events queued inside the transaction (holds, poll); event never queued; event after `hold.released` |
| `TestDEP20_RacingEndsOfAHoldEndItsRequestOnce` (extra) | `internal/holds` | service release or transfer ends nothing; event after `hold.released` |
| `TestDEP19_ReleaseWhenDeletedReleasesAtThePollThatNoLongerSeesTheSetup` | `internal/collector`, `internal/api` | condition removed; released while reported; any phase counts; any request, not the latest; store asked before the provider |
| `TestDEP19_AFailedUndeployNeverReleases` | `internal/collector` | failed and cancelled count; any phase counts |
| `TestDEP19_OptionOffKeepsTheHoldAndOffersDeployAgain` | `internal/collector`, `internal/api` | option ignored |
| `TestDEP19_PruneKeepsTheLatestRequestOfAnActiveHold` | `internal/store`, `internal/collector` | latest pruned; every request of an active hold kept; latest of an ended hold kept; daily prune not called |
| `TestDEP19_LatestIsByTimeOfStoringThenID` (the ordering pin) | `internal/store` | by id alone, by `created_at` alone, and by id in each of the two other "latest" queries. This closes finding 5 of task 12 |
| `TestDEP14_TheFirstPollThatAgreesConfirmsASuccess` | `internal/collector` | setup not looked at; deploys only; never; poll start ignored; after the releases |
| `TestDEP17_ARequestNeverChangesACharge`, `TestDEP17_RateRuleUntilReportedDeployedThenTheReportedWeight` | `internal/collector` | a success marks the hold deployed; a request changes the weight; a request stops metering |

- **Rollback** is tested with a commit that really fails: a planted trigger breaks a foreign key that is checked at the commit. For the poll, a later statement fails.
- **Races** use real goroutines: five ways of ending one hold with a report and the due loop (20 rounds); poll, service release and report (10);
  poll and holder's release (10); submit against release (20); due against release (20).
- My first submit-against-release test always had the submit first (100 of 100 rounds). It is now staggered: in 100 rounds 9 were stored and then ended, 91 not stored.
- Breaks of the collector's release, confirmation, prune and charging ran before a last edit that only moved the event loop (see below); the ten breaks of the event code were run again after it.

## Changed lines of existing tests

None. `internal/store/deployments_test.go` only gains lines (two tests and a helper).

## Decisions for the orchestrator

1. **No provider configured.** The poll then reports no setup, so a succeeded undeploy with the option releases the hold, as a pending release
   completes today. Only reachable when the provider is taken out of the configuration after the undeploy was asked for.
2. **A report that arrives during a poll** can release in that same poll, if that poll does not see the setup. It does not confirm in it: A5 asks for
   an earlier report, A6 does not. Such a request ends with its hold and stays without `confirmed_at`.
3. **An event that cannot be built** is logged and left out; the change of the hold stands. Same as the due loop of task 11.
4. **Start of a pending release:** `hold.releasing` is still queued inside the transaction (EXT-6), so it comes before the `cancelled` of the request.
5. The few lines that build the events stand in both `internal/holds` and `internal/collector`: `internal/deployform`, where one helper would fit, is not in
   this task's scope. I had put it there at first and took it out; `request.go` is identical to `HEAD`.

## For the next tasks

- **14:** `confirmed_at` is set by the poll; `end_reason` now also takes `hold_released`, `hold_releasing` and `hold_transferred`.
  After an undeploy with release the hold has ended, so its row is Free and carries no request.
- **15:** the two breaks its card names (confirm without looking at the setup; the prune takes the latest request) both go red.
- **17b:** a release while deployed cancels a scheduled or due request at once; one in progress runs on until the hold ends.
- **22:** the daily log line is "pruned deployment requests and calls", with the number of rows.

## Files changed

`internal/holds/holds.go`, `transfer.go`; `internal/collector/collector.go`; `internal/store/deployments.go`, `deployments_test.go`;
new `internal/holds/deployment_test.go`, `internal/collector/deployment_test.go`, `internal/api/deployment_holds_test.go`;
`BUILD.bazel` of `holds`, `collector` and `api` (Gazelle); this task folder. No route, schema, fixture, UI or docs change. No git writes.

## Confidence and gaps

- "Latest" depends on the server's clock. If it is set back between two requests of one hold, the earlier one counts as the latest. That follows the design; not tested.
- As for `hold.released` today, a process that dies between the commit and the queue sends no `cancelled`. The service then finds the request missing from the read.
- Not tried in a running server or with the real webhook hook.
- `testdata/upgrade-v1.1.0/` holds an ignored `-shm` and `-wal` file dated 24 November; not made by this task, left alone.
