# 05 Upgrade tests on the v1.9.0 fixture: result

Status: **done**. The upgrade from `v1.9.0` behaved as the design expects. No product code, fixture or existing
assertion was changed, and no allow-list entry was needed.

`./ci.sh` exits 0: "Executed 2 out of 42 tests: 42 tests pass" (Bazel targets; the two that ran are the changed ones,
the rest were cached). `go test ./... -count=1`: **890 top-level Go tests ran, 2143 with subtests; all passed, none
skipped** (885 before this task).

## The tests
| Test | Where | What it proves |
| --- | --- | --- |
| `TestDEP30_V190DatabaseUpgradesAtStartAndKeepsEveryRow` | `internal/app/upgrade_v190_test.go:170` | `app.Run` migrates a copy, then restarts. After each start every table is compared row for row, with columns, id sequences, integrity, and the recorded balances, period sums and hold charges. The mode reads off and the five new tables are empty. It first checks that the fixture has holds in all states. |
| `TestDEP30_FailedMigration0012LeavesTheDatabaseAsItWas` | `internal/app/upgrade_v190_test.go:329` | Two starts fail, name the migration and never serve. Schema, rows, sequences and version 11 are as before. With the planted index gone, the same database starts. |
| `TestDEP24_V190ResponsesAreUnchangedWhileOff` | `internal/api/upgrade_v190_compat_test.go:180` | All 361 recorded requests (45 writes) replayed in order: same status, same fields, same values. The mode is off, with no row, before and after. |
| `TestDEP24_NothingOfTheV190ContractIsRemoved` | `internal/api/upgrade_v190_compat_test.go:221` | Nothing in the 61 routes of `v1.9.0` is gone, and no existing request needs more than it did. |
| `TestDEP23_UpgradedAccountsHoldNoNewScope` | `internal/api/upgrade_v190_compat_test.go:262` | Stored scopes are unchanged, and each token passes the check of exactly those scopes, for every scope in `auth.Scopes()`. |

**The allow-list of differences is empty.** The test has no allow-list mechanism, so any difference fails it. The
recorder masked two values (a random issued token, one wall-clock `last_used_at`); the test masks the same two in today's
answer, only when they have the expected shape (`v190Mask`). The CSRF tokens are compared, not ignored.

The `d96a950`, `v1.1.0` and `v1.6.1` tests pass, and this task edited none of them. The edits `git diff` shows in
`upgrade_v110_test.go` and `upgrade_v161_test.go` are task 04's; the recorded-response tests in `internal/api` have none.

## Added rows the start test allows, and why
| Table | Allowed | Why |
| --- | --- | --- |
| `schema_migrations` | one row per migration after 11 | the upgrade itself |
| `settings` | exactly `seed_state` = `{"state":"existing_database"}` | the first start on a database without the marker writes it (SET-7) |
| `collector_runs` | exactly one successful run per start, at the fixture's time | the poll every start makes |

Every other table must be identical. The `usage_samples` id sequence may rise with no row added: the poll offers each
metered hold's sample again at the same moment, and SQLite counts the refused insert.

I checked that these are the release's own rows: the same test, without its two references to the new feature, passes on
the source of `v1.9.0` (`git archive v1.9.0` into scratch).

## How each test was seen to fail
All breaks were made in a scratch copy of the tree, not in the repository. Unbroken, the copy passes.

| Test | Break | What went red |
| --- | --- | --- |
| `..KeepsEveryRow` | `0012` cancels the offer of hold 12 | row of `holds` gone or changed |
| same | `0012` deletes an audit row | row of `audit_log` gone |
| same | `0012` adds a column to `setups` | columns of `setups` |
| same | `0012` writes the mode `testing` | added row in `settings`; mode not off |
| same | each start restamps `applied_at` | the restart applied a migration |
| `..FailedMigration0012..` | the failed transaction commits | schema and rows changed |
| same | the error drops the migration's name | error does not name it |
| same | a user is changed before migrating | a row changed |
| `..ResponsesAreUnchanged..` | `/me/holds` gains a field | `added holds[0].deployment` |
| same | `deployed_at` renamed in `/me/holds` | `removed holds[0].deployed_at` |
| same | `0012` writes the mode `testing` | mode not off; settings row found |
| `..ContractIsRemoved` | `offer_version` removed from a request | 1 item missing |
| same | a query parameter becomes required | 1 item newly required |
| `..HoldNoNewScope` | new scope, granted to `viewer` by `0012` | stored scopes differ; 204, want 403 |
| same | new scope implied by `state:read` | both tokens: 204, want 403 |

A new scope that nobody is granted leaves `TestDEP23_...` green, so the later task that adds the two scopes should not
have to edit it.

## Decisions for the orchestrator
None needs an answer. Choices made:
1. The start test uses the fixture's own configuration (types `reported` and `default`) with stand-ins, because
   `internal/app` may not import the bundled extensions. They read the reports stored in the database, so the pending
   release stays pending instead of being completed by the first poll, as it is in the older upgrade tests.
2. The clock stands at the fixture's end, so no charge, rollover, compaction or prune is due and rows can be compared
   exactly.
3. The contract test also refuses a newly required request item, as the `v1.1.0` test does.

## Files changed
- New: `internal/app/upgrade_v190_test.go`, `internal/api/upgrade_v190_compat_test.go`
- Changed: `internal/app/BUILD.bazel`, `internal/api/BUILD.bazel` (Gazelle added the sources; the fixture files in
  `data` were added by hand)
- This folder: `PROGRESS.md`, `RESULT.md`, `ci.log`
- `internal/store` needed nothing: its `0012` tests are task 04's.

## Confidence and gaps
- "Byte for byte" (design, Compatibility) is not proven: the fixture holds decoded JSON, so key order, whitespace and
  headers are not compared. Fields, values and statuses are.
- Events are not compared (DEP-24 also names them): the fixture recorded none.
- DEP-23 and the contract test guard later tasks. Today no new scope exists and `api/openapi.yaml` lists the same 61
  operations as `v1.9.0`.
- The real `v1.9.0` image on the database after a failed migration is task 06's.
- The policy stand-in follows the bundled default's rules; it is not that code.
