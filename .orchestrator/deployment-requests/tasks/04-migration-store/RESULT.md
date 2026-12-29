# 04 Migration 0012, store, format versions, the mode setting: result

Status: **done**. `./ci.sh` exits 0: "Executed 17 out of 42 tests: 42 tests pass" (Bazel targets).
`go test ./... -count=1`: 885 top-level Go tests ran, 2138 with subtests; all passed, none skipped.

## What was built
- **Migration** `internal/store/migrations/0012_deployment_requests.sql`: five tables, two indexes, nothing else.
- **Queries** `internal/store/deployments.go`: the form and its revision; testers; request ids; insert, read, make due,
  report, cancel; `CancelOpenDeploymentRequestsForHold`; `HoldsToReleaseAfterUndeploy`; the lists and counts for
  Setups and the admin page; the call log; `PruneDeployments`. Nothing calls them yet.
- **Format versions** `internal/deployform/format.go`: one loader per stored document, each switching on the version.
  Validation and submitted answers are left to task 07.
- **Mode** `internal/settings/automation.go`: key `automated_deployment`; no row reads as off.

## Decisions for the orchestrator
1. **Needs an answer before task 13: the 90-day prune can lose a "release when deleted".** Section E removes ended
   requests after 90 days. If an undeploy succeeded with the option but the provider goes on reporting the setup for
   more than 90 days, its row is pruned and the hold is never released. DEP-19 sets no such limit. I followed the
   design. Recommended: let the prune spare the latest request of an active hold.
2. **Dating the id rows.** Section E prunes id rows "older than 90 days", but the table's only column is `id`. The prune
   removes every id up to the highest one on a call or request from before the cutoff. This needs task 08 and 10 to log
   a call for each attempt; an id with no trace goes when a later one does.
3. CHECK constraints on `action`, `phase`, `created_mode`, `kind` and `outcome`. Adding a value later means rebuilding
   the table, as `0009` did for roles.
4. No foreign key on `replaces` and `deployment_calls.request_id`: the rows they name can be pruned first.
5. `request_id` and `setup_name` are null for a test call.
6. A report without `resolved` keeps the values reported before.
7. "Latest request of a hold" is by `created_at`, then id. Ids are drawn before the call, so id order alone can differ
   from the order of storing. Task 10 must set `CreatedAt` when it stores the request, not when it draws the id.
8. A stored document with a member its format does not have is an error, not ignored. Adding a member therefore needs a
   new format version.
9. An unknown stored mode is an error, as for `manager_take_back`, not off.

## Existing assertions changed
Each only moves a count or list forward by what `0012` adds. The row-for-row comparisons beside them are unedited.

| File | Test | Change |
| --- | --- | --- |
| `internal/store/store_test.go` | `TestSchemaColumnsMatchSpec` | five tables added to the list |
| `internal/store/migrate0009_test.go:274-275` | `TestUPG4_Migration0009FromVersion8KeepsEveryRow` | `+3` to `+4` |
| `internal/store/migrate0009_test.go:437-438` | `TestUPG4_Migration0009OnV161Fixture` | `+3` to `+4` |
| `internal/app/upgrade_v161_test.go` | `TestUPG4_ApplicationStartsOnV161DatabaseMigratesAndRestartsClean` | version 11 to 12; `+3` to `+4` |
| `internal/app/upgrade_v161_test.go` | `TestUPG4_OpenKeepsEveryRowRoleBalanceAndSetting` | `+3` to `+4`; five new tables in `v161NewTables` |
| `internal/app/upgrade_v110_test.go` | `TestWGT19_MigrationRewritesNoRowOfV110Database` | `+4` to `+5` |
| `internal/app/upgrade_v110_test.go` | `checkMigratedShape` (both WGT-19 tests) | five new tables in the list |

The `migrate0009_test.go` lines were allowed by the orchestrator's answer; the brief had not listed them.
`latestSchemaVersion` needed no edit: it reads `SchemaVersion()`.

## The named tests, and how each was seen to fail
| Test | Break | Failure |
| --- | --- | --- |
| `TestDEP30_Migration0012OnlyAdds` | `0012` adds a column to `setups` | SQL of `setups` changed |
| same | `0012` updates `users` | rows of `users` changed |
| `TestDEP30_FailedMigration0012LeavesTheDatabaseAsItWas` | a failed transaction commits | five tables left behind |
| `TestDEP30_SecondStartAppliesNothing` | each start restamps `applied_at` | second start changed the database |
| `TestDEP30_FormatOneFormAndRequestStillLoad` | `any_of` renamed; format 1 dropped for answers | form differs; unknown format 1 |
| `TestDEP11_OneOpenRequestPerHold` | index not unique; index without `in_progress`; ids without `AUTOINCREMENT` | second request accepted; id reused |
| `TestDEP1_ModeIsOffWithNoRow` | default changed to on; `0012` writes a row | mode is on; row found |

Two other breaks also turned a test red, but not for the reason it names, so they are not counted: running the migration
outside its transaction (database locked), and applying the newest migration again (stopped at `0011`).

The schema tests run on a copy of the `v1.9.0` fixture. Further tests cover the other queries and unknown formats.

## Files changed
- New: `internal/store/{deployments.go,deployments_test.go,migrate0012_test.go,migrations/0012_deployment_requests.sql}`,
  `internal/settings/{automation.go,automation_test.go}`, `internal/deployform/` (code, test, BUILD file, two golden files)
- Changed: the four test files above, `internal/store/BUILD.bazel`, `internal/settings/BUILD.bazel`
- `BUILD.bazel` in the root and `testdata/upgrade-v1.9.0/` are task 01's. The fixture database's SHA-256 still matches
  the one in its RESULT.md.

## Commands
`go test ./...`; `bazel run //:gazelle`; `./ci.sh` (failed once on a missing SPDX line in the new BUILD file, then
passed); `tools/check_core_generic.sh` (OK). No git writes.

## Confidence and gaps
- The failed migration is tested through `store.Open` only. `app.Run` is task 05's, the real `v1.9.0` image task 06's.
- The queries follow the design's text; no caller has used them, so later tasks may need to adjust them.
- The Go test count was taken just before the SPDX line was added; no Go file changed after it.
- `testdata/upgrade-v1.1.0/` holds a `-shm` and a `-wal` file dated 24 November. I left them alone.
