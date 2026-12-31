# 04b The confirmed-success column in migration 0012: result

Status: **done**. `./ci.sh` exits 0: "Executed 15 out of 42 tests: 42 tests pass" (Bazel targets; the rest were cached).
`go test ./... -count=1`: 891 top-level Go tests ran, 2160 with subtests; all passed, none skipped.

## What was built
- **Column** `internal/store/migrations/0012_deployment_requests.sql:53`: `confirmed_at TEXT`, null, after
  `resolved_json`. The index on `(phase, run_at)` is still the last statement.
- **Field** `DeploymentRequest.ConfirmedAt *time.Time` (`internal/store/deployments.go:174`), in the column list and the
  scan. Inserting, reporting and cancelling do not write it.
- **Query** `DeploymentRequestsToConfirm(ctx, polledAt)` (`deployments.go:453`): succeeded, not confirmed, reported
  earlier than `polledAt`, and the latest request (by `created_at`, then id) of a hold with `released_at` null.
- **Setter** `Tx.ConfirmDeploymentRequests(ctx, ids, polledAt)` (`deployments.go:467`): writes only where the column is
  null and the phase is `succeeded`; `updated_at` does not move.

Nothing calls the query or the setter yet.

## Existing test lines changed
One: `internal/store/store_test.go:162`, `TestSchemaColumnsMatchSpec`: `"confirmed_at"` in the column list of
`deployment_requests`. `deployments_test.go` only gains lines.

## Test added
`TestDEP14_ConfirmedAtIsSetOnceAndNeverCleared` (`internal/store/deployments_test.go:318`): set once and kept; not set
in any of the five other phases; the query's conditions, one case each, plus a hold pending release.

Eleven deliberate breaks each turned it red: each of the query's four conditions dropped (the last one both as "latest"
and as "active hold"), `<` made `<=`, holds pending release left out, the setter overwriting, the setter ignoring the
phase, the setter moving `updated_at`, and a report or a cancel writing the column.
They ran through `go test -overlay`, so no repository file was altered.

## Tests that had to pass unedited
All pass: `TestDEP30_Migration0012OnlyAdds`, both `TestDEP30_FailedMigration0012LeavesTheDatabaseAsItWas` (`internal/store`,
`internal/app`), `TestDEP30_V190DatabaseUpgradesAtStartAndKeepsEveryRow`, `TestDEP24_V190ResponsesAreUnchangedWhileOff`.
I edited none. `internal/app/upgrade_v190_test.go` was tested with the other task's uncommitted fix in it; its
checksum is the same before and after.

## Decisions for the orchestrator
1. The query returns whole requests, not ids: the poll needs each one's setup and action to decide.
2. The setter skips an id it may not set, without an error, and does not say how many it set.
3. The setter does not check "latest", "active hold" or "reported before the poll"; the query does. Task 13 must run
   both in one transaction and pass both the same poll time.

## Files changed
`internal/store/migrations/0012_deployment_requests.sql`, `internal/store/deployments.go`,
`internal/store/deployments_test.go`, `internal/store/store_test.go`, and this task folder.

## Commands
`go test ./internal/store`; `go test ./... -count=1`; the eleven breaks; `./ci.sh`. All as reported above. No git writes.

## Confidence and gaps
- Times are stored to the millisecond, cut off. A report in the same millisecond as the poll's start does not count as
  earlier, so the next poll confirms it.
- A database that already ran the committed `0012` lacks the column and is not migrated again: scratch databases of
  tasks 04 to 06 must be made anew. I did not look for any.
- No caller has used the query or the setter, so task 13 may need to adjust them.
