# 06 VERIFY the migration: result

**Verdict: pass.** Every criterion of DEP-30 and DEP-24, and DEP-1's "off after install and upgrade", holds for
the work of tasks 01, 04 and 05. I checked each one against the code, the fixture, my own test runs and the
real images. There are 7 findings. None is blocking. Finding 1 (a test that failed once for a reason that is
not the product) should get a small fix before later tasks lean on `./ci.sh`; finding 4 needs the owner's
answer before task 13.

Verified 2026-12-29, 21:10Z to 22:00Z, on branch `feat/deployment-requests` at `0063342` plus the uncommitted
work. I formed this verdict before reading the `RESULT.md` of 01, 04 or 05; afterwards I checked their
"changed assertions" and "Decisions" lists against what I had found (last section).

## Findings

| # | Kind | Finding |
| --- | --- | --- |
| 1 | Test defect, not blocking, fix recommended | The app-level `TestDEP30_FailedMigration0012LeavesTheDatabaseAsItWas` failed once on the unbroken tree: `internal/app/upgrade_v190_test.go:375: database is locked (5) (SQLITE_BUSY)`. It happened in a plain `go test ./internal/... -count=1`. It did not happen again in about 475 further executions (6 full runs, 30 runs of the whole package, 410 isolated runs, 28 Bazel runs of the target, 25 of them with `--runs_per_test=25`). Lines 370 to 375 start the application, stop it at once, and read the file through a read-only handle with no busy timeout. The row-for-row test (line 193) and the `v1.6.1` start test wait for the first poll before stopping; this one does not. The cause appears to be a connection of the interrupted first poll still closing after `Run` returns (inference, not reproduced). `internal/app/app.go` is unchanged from `v1.9.0`, so this is the test, not the feature. Card 05 says these tests "stay green, unedited, through every later task"; a rare red would look like a later task's fault. |
| 2 | Gap in proof, not a failure | The design's Compatibility section says every existing route answers "byte for byte as `v1.9.0` does". No test proves bytes: `responses.json` holds decoded JSON, and `TestDEP24_V190ResponsesAreUnchangedWhileOff` compares decoded values and status codes (`internal/api/upgrade_v190_compat_test.go:180-209`). Key order, whitespace, number formatting and headers are not compared. DEP-24 itself asks only that every route "behaves as in the release before", so the requirement is met and the design claims more than is tested. My image runs add evidence the tests lack: see "Image runs". Still unproven by anyone: bytes for the 270 recorded reads of SSO users and for the writes. |
| 3 | Gap in proof, not a failure | DEP-24 also names events ("every page, route and event behaves as in the release before"). No test compares an event with `v1.9.0`: the fixture recorded none (`event_deliveries` is empty). It holds today for a plain reason: outside `docs/` and `.orchestrator/` the tree's product code is `v1.9.0`'s (`git diff v1.9.0 HEAD` is empty there), and the only additions are new files that nothing calls yet. The design's planned `TestDEP7_HoldWithoutARequestIsUnchanged` compares off with on inside the new binary, not the new binary with `v1.9.0`. A later change to an existing event's payload in both modes would pass it. Verifications 15 and 20 should keep this in view. |
| 4 | Design and requirements disagree, owner's answer needed before task 13 | Design section E removes ended requests after 90 days (`PruneDeployments`, `internal/store/deployments.go:537-564`, not wired yet). DEP-19 releases a hold "once the undeploy has succeeded and the setup is no longer reported", with no time limit. If the provider keeps reporting the setup for more than 90 days after a succeeded undeploy with the option, the row is pruned and the hold is never released (`HoldsToReleaseAfterUndeploy` then finds nothing). Task 04 raised the same point as its decision 1. It is not a defect of the migration. |
| 5 | Design text incomplete, harmless | The design's list of amended tests (Compatibility) and the plan's note omit `internal/store/migrate0009_test.go`. Task 04 moved two assertions there from `+3` to `+4` (lines 274-275 and 437-438). See "The two points allowed during the work", (a). The same list names `latestSchemaVersion` and "the table count" in `store_test.go` as amended; neither needed an edit, because both are derived. |
| 6 | Pre-existing, not from this job | `testdata/upgrade-v1.1.0/hourglass.sqlite3-shm` and `-wal` exist, dated 24 November. The contract says no such file in `testdata/`. They are ignored by `.gitignore` (lines 56-57), so they cannot be committed. I left them alone. `testdata/upgrade-v1.9.0/` has none. |
| 7 | Observation, to record as a decision | The CHECK constraints on `action`, `phase`, `created_mode`, `kind` and `outcome` mean that a later new value needs a table rebuild, as `0009` needed for roles. Nothing the design describes is made impossible. See (b) below. |

## Criteria of DEP-30, DEP-24 and DEP-1

| Criterion | Verdict | Command | Outcome |
| --- | --- | --- | --- |
| DEP-30: a `v1.9.0` database opens with the new binary and the same configuration; the schema is applied at startup with no manual step | pass | Image built from this tree, started on a copy of the fixture and on a database written live by `ghcr.io/panset/hourglass:v1.9.0`; `TestDEP30_V190DatabaseUpgradesAtStartAndKeepsEveryRow` | Both databases went to schema 12 at the start, one row `12\|deployment_requests` added, `/healthz` up, `integrity_check` ok, 0 foreign-key violations. Test passes. |
| DEP-30: a database of each older recorded release also opens, through every migration | pass | Uncached verbose run of `//internal/app:app_test`, `//internal/store:store_test`, `//internal/api:api_test` | `TestUPG1_ReleaseDatabaseUpgradesAtStartAndKeepsEveryNumber` (`d96a950`), `TestWGT19_ApplicationStartUpgradesV110DatabaseAndKeepsEveryNumber` (`v1.1.0`), `TestUPG4_ApplicationStartsOnV161DatabaseMigratesAndRestartsClean` (`v1.6.1`) pass. Fixtures present: `upgrade-d96a950`, `-v1.1.0`, `-v1.6.1`, `-v1.9.0`. Tests only; I did not start the image on the three older fixtures. |
| DEP-30: nothing stored has changed; recorded responses are answered the same apart from added fields | pass | The row-for-row test; `TestDEP24_V190ResponsesAreUnchangedWhileOff`; `sqlite3 .dump` before and after on the image runs | Every fixture row is still there. On a pristine copy the new image added exactly: the migration row, `seed_state`, one collector run. 361 recorded responses (45 writes) reproduced with no allowed difference. |
| DEP-30: the migration is additive | pass | Migration SQL applied by hand with `sqlite3` to a fixture copy, `sqlite_master` diffed; `TestDEP30_Migration0012OnlyAdds`; breaks 3a to 3c | 0 of 306 `sqlite_master` lines removed or changed; 5 tables and 2 indexes added. `internal/store/migrations/0012_deployment_requests.sql` has only `CREATE TABLE` and `CREATE INDEX`. One new migration file. |
| DEP-30: a failed migration leaves the database as it was, the process stops with an error that names the migration, and the earlier release still starts | pass | Clashing index planted in a fixture copy; new image started twice; then the `v1.9.0` image; the two `TestDEP30_FailedMigration0012...` tests | New image exits 1 both times: `hourglassd: store: migration 0012_deployment_requests: SQL logic error: index deployment_requests_phase_run_at already exists (1)`. It never listens. The file's SHA-256, `sqlite_master`, every row and schema 11 are as before. `v1.9.0` then starts on it and answers as it does on the pristine fixture. |
| DEP-30: a second start applies nothing | pass | New image started a second time on both upgraded databases; `TestDEP30_SecondStartAppliesNothing` | `schema_migrations` (with `applied_at`) and `sqlite_master` identical after the second start. |
| DEP-30: a database newer than the binary is refused, as today; `docs/deploying.md` says so with the backup first | pass | `v1.9.0` image on both upgraded databases; `TestMigrateNewerDatabaseIsError`; `docs/deploying.md:659-664` | Exit 1, `store: database schema version 12 is newer than this binary (11)`, database unchanged. The guide's Upgrade section already says "back up, stop, start the new binary", "no down migrations", and names the refusal. `internal/store/store.go` is unchanged from `v1.9.0`. |
| DEP-30: the form's definition and a request's saved answers carry a format version; a test loads both in the first format | pass | `TestDEP30_FormatOneFormAndRequestStillLoad`, `TestDEP30_UnknownFormatIsAnError` | Columns `deployment_form.format_version` and `deployment_requests.format_version` exist. `internal/deployform/format.go` loads through one function per document that switches on the version. The golden files match the design's B1 example and B3. |
| DEP-30: these are tests in `./ci.sh`; existing upgrade tests pass with only their fixed counts moved; the fixture is recorded from the source at the tag and checked against the image | pass | `./ci.sh`; `git diff HEAD` of every existing test file; re-recording in the `v1.9.0` worktree; image check | See "Test counts", "Existing tests" and "The fixture". |
| DEP-24: no route, parameter or response field is removed or renamed; the contract test passes | pass | `TestDEP24_NothingOfTheV190ContractIsRemoved`; extra break 5 | Passes; `api/openapi.yaml` is byte-identical to the fixture's copy of `v1.9.0`'s. Goes red when a field is renamed. |
| DEP-24: after an upgrade the setting is off, and every page, route and event behaves as before | pass, with gaps 2 and 3 | The response test; `checkV190ReadsBack`; image runs; `git diff HEAD -- ui` | Mode reads off, with no settings row, after the upgrade and after the replayed writes. No file under `ui/` changed. Routes: see the response test and the image runs. Events: not compared (finding 3). |
| DEP-24: `./ci.sh` passes, the genericity check included | pass | `./ci.sh` twice (start and end) | Exit 0 both times. `core-genericity: OK (248 core files, 248 Go files checked, no violations)`. |
| DEP-1: off after an install and after an upgrade | pass | `TestDEP1_ModeIsOffWithNoRow`; the two upgrade tests; `.dump` of the upgraded databases | A new database and an upgraded one have no `automated_deployment` row, and no row reads as off. Extra break 3d (the migration writes the row) turns 10 tests red. |

## Test counts

- `./ci.sh` at the start: exit 0, but Bazel reported `Executed 0 out of 42 tests`, all cached. A count from that
  run alone would mean nothing ran, so I ran everything again uncached.
- `bazel test //... --nocache_test_results`: `Executed 42 out of 42 tests: 42 tests pass`.
- The 38 Go targets, uncached, with `--test_arg=-test.v --test_output=all`: **899 top-level Go tests ran, 2152
  with subtests, 0 failed, 0 skipped.**
- UI, uncached (`bazel test //ui:test --nocache_test_results --test_output=all`): **32 test files, 520 tests,
  all passed.** `//ui:typecheck`, `//ui:api_schema_drift_test` and `//cmd/hourglassd:ui_modes_test` pass.
- Each test named in cards 04 and 05 ran once and was not skipped: `TestDEP30_Migration0012OnlyAdds`,
  `TestDEP30_FailedMigration0012LeavesTheDatabaseAsItWas` (twice: store and app), `TestDEP30_SecondStartAppliesNothing`,
  `TestDEP30_FormatOneFormAndRequestStillLoad`, `TestDEP11_OneOpenRequestPerHold`, `TestDEP1_ModeIsOffWithNoRow`,
  `TestDEP30_V190DatabaseUpgradesAtStartAndKeepsEveryRow`, `TestDEP24_V190ResponsesAreUnchangedWhileOff` (it logs
  "compared 361 recorded v1.9.0 responses (45 writes)"), `TestDEP24_NothingOfTheV190ContractIsRemoved`,
  `TestDEP23_UpgradedAccountsHoldNoNewScope`. Extract: `evidence/test-counts.txt`.
- `./ci.sh` at the end, after every restore: exit 0, `Executed 38 out of 42 tests: 42 tests pass`.

## The fixture (task 01)

- Re-recorded twice in the worktree at `v1.9.0` from `recorder_upg_v190_record_test.go.txt` (copied in as
  `internal/api/upg_record_test.go`, removed afterwards; the worktree is clean). Both runs are byte-identical to
  `testdata/upgrade-v1.9.0/`: `cmp` on `hourglass.sqlite3` and on `responses.json`, and `diff -r` between the runs.
- `openapi.yaml` equals `git show v1.9.0:api/openapi.yaml` (`cmp`).
- Schema version 11. Holds: 2 active and never reported deployed, 4 active and reported deployed, 1 pending
  release, 1 offered for transfer, 5 released, 1 successor with `previous_hold_id` and its released predecessor.
  All six states of card 01 are there.
- `exports_files` in the root `BUILD.bazel` lists all five files. No `-shm` or `-wal` in the folder.
- No sample-form name and no "connector" in the fixture or in any new file under `internal/`.
- Image check repeated on the final fixture at 21:42Z, within 24 hours of the recorded time: `v1.9.0` (digest
  `sha256:a263ff5e…`) starts, applies nothing, and gives the recorded status for all 30 reads that need no SSO.
  24 answers equal the recording; 6 differ only in `csrf_token`, `last_login_at`, `server_time`,
  `last_poll_age_seconds`, and `last_error` with one more run in `/admin/collector`. This is what the README says.
- Confirmed rather than trusted: a first start of `v1.9.0` on the fixture writes `seed_state` =
  `{"state":"existing_database"}` and one `collector_runs` row. The date dependence is as described; I ran
  before the weights report expires and before January.

## Existing tests (tasks 04 and 05)

Tracked files changed outside `.orchestrator/`: four test files and five `BUILD.bazel` files. No product file.
I read the whole diff of each test file.

| File | Change | Allowed by the plan |
| --- | --- | --- |
| `internal/store/store_test.go` | five tables added to the spec of `TestSchemaColumnsMatchSpec` | yes |
| `internal/app/upgrade_v161_test.go` | schema version 11 to 12; `+3` to `+4` twice; five tables added to `v161NewTables`; one comment | yes |
| `internal/app/upgrade_v110_test.go` | `+4` to `+5`; five tables added to the list; two comments | yes |
| `internal/store/migrate0009_test.go` | `+3` to `+4` in two assertions | not listed; see (a) |

Nothing else in an existing test changed, and nothing was weakened: each comparison is still an exact
equality, and the row-for-row checks beside them are untouched. The recorded-response tests of `d96a950`,
`v1.1.0` and `v1.6.1` have no edit and pass.

## The deliberate breaks

Each was a temporary edit in the tree, run with `go test ./internal/... -count=1`, then restored with `cp` from
my copy and proved with `cmp` (identical each time; final SHA-256 of the migration `577ac1d1…`, as at the
start). Details: `evidence/breaks.txt`.

| # | Break | Tests that went red |
| --- | --- | --- |
| 1 | The migration no longer adds `deployment_requests.end_note` | `TestSchemaColumnsMatchSpec` ("missing column end_note", "has 24 columns, spec has 25"). In a full run the store package first panics in `TestDEP11_OneOpenRequestPerHold` ("no such column: end_note"). |
| 2 | Split in two: `deployment_calls` and the two indexes moved to `0013_deployment_calls.sql` | `TestDEP30_Migration0012OnlyAdds`, the app-level `TestDEP30_FailedMigration0012LeavesTheDatabaseAsItWas` (the error names `0013`), `TestUPG4_ApplicationStartsOnV161DatabaseMigratesAndRestartsClean`, `TestUPG4_OpenKeepsEveryRowRoleBalanceAndSetting`, `TestUPG4_Migration0009FromVersion8KeepsEveryRow`, `TestUPG4_Migration0009OnV161Fixture`, `TestWGT19_MigrationRewritesNoRowOfV110Database`. The store-level failed-migration test stays green on a split; the app-level one catches it. |
| 3a | The migration rebuilds `settings` (same columns, same rows) | `TestDEP30_Migration0012OnlyAdds` ("an object of v1.9.0 is gone or its SQL changed"). It is the only test that sees a rebuild that keeps every row. |
| 3b | The migration updates rows of `holds` | 10 tests, among them `TestDEP30_Migration0012OnlyAdds`, `TestDEP30_V190DatabaseUpgradesAtStartAndKeepsEveryRow`, `TestDEP24_V190ResponsesAreUnchangedWhileOff` |
| 3c | The migration adds a column to `holds` | `TestDEP30_Migration0012OnlyAdds`, `TestDEP30_V190DatabaseUpgradesAtStartAndKeepsEveryRow`, `TestSchemaColumnsMatchSpec` and three older upgrade tests |
| 3d (extra) | The migration writes the mode row | `TestDEP1_ModeIsOffWithNoRow`, `TestDEP24_V190ResponsesAreUnchangedWhileOff`, `TestDEP30_V190DatabaseUpgradesAtStartAndKeepsEveryRow` and 7 others |
| 4 | Product: a field `automation` added to `GET /api/v1/me` (`internal/api/handlers_user.go`) | `TestDEP24_V190ResponsesAreUnchangedWhileOff` (15 differences, "added automation = null"); also the `v1.6.1` and `v1.1.0` response tests |
| 5 (extra) | `cannot_acquire_reason` renamed in `api/openapi.yaml` | `TestDEP24_NothingOfTheV190ContractIsRemoved` |

## Image runs

New image: `bazel build //deploy/images:load_hourglass --output_groups=+tarball`, loaded under the private
tag `hourglass-v06:verify` from a scratch copy of the tarball, so the existing `hourglass:dev` was never
moved. Host ports 18190 to 18193. Configuration as in the fixture's README. Every `v06-*` container and my
image are removed; nothing was pushed. Extract: `evidence/image-runs.txt`.

| Run | What | Outcome |
| --- | --- | --- |
| A1 | `v1.9.0` on a fixture copy | Starts, no migration. Adds `seed_state`, one collector run, and the rows of my own sign-in and token use. |
| A2 | New image on that same file | Schema 12, one new `schema_migrations` row, `sqlite_master` loses nothing. 23 of 30 reads are byte-identical to A1's, in body, status, content type and cache-control. The other 7 differ only in clock, session and poll values. No field added or removed. |
| A3 | New image again | `schema_migrations` and `sqlite_master` identical. 24 of 30 reads byte-identical to A2's. |
| A4 | New image on a pristine fixture copy | Rows added: the migration row, `seed_state`, one collector run. No row removed or changed. No `automated_deployment` row. |
| B'1, B'2 | `v1.9.0` on an empty directory; password changed, settings, rules, three setups, a pre-approval, a service account and token, and three reports created through its API; restarted | Live database at schema 11 |
| B'3, B'4 | New image on it, twice | Schema 12 once. 16 of 22 reads byte-identical to `v1.9.0`'s, the rest clock and poll values. Second start applies nothing. |
| C1, C2 | New image on a fixture copy with the clashing index | Exit 1 twice, the error names `0012_deployment_requests`, never listens, file SHA-256 unchanged |
| C3 | `v1.9.0` on that file | Starts. 24 of 30 reads byte-identical to A1's, the rest clock values. |
| D, B4 | `v1.9.0` on each upgraded database | Exit 1, `database schema version 12 is newer than this binary (11)`, database unchanged |

The live database has no holds: only SSO users can hold, and the image has no SSO provider here. The forced
failure was run on the fixture copy only, not on the live database.

## The two points allowed during the work

**(a) `internal/store/migrate0009_test.go`.** `git diff HEAD` shows two hunks and nothing else: 4 lines
removed, 4 added, at lines 274-275 and 437-438. Each is one assertion (its condition and its message) on the
number of `schema_migrations` rows after `Open` migrates from version 8, moved from `+3` to `+4`. This is the
same kind of count the plan lets task 04 move in the two app files, and it fails the moment `0012` exists.
The equality is still exact, so it weakens nothing. Break 2 shows it still bites: both assertions went red
when the migration was split. The plan's list was incomplete (finding 5).

**(b) What the migration adds where the design is silent.**

- CHECK on `action`, `phase`, `created_mode`, `kind`, `outcome`: each list equals the design's (A1, E, C1).
  `created_mode` never needs `off`, because nobody can create or change a request while it is off (DEP-1).
  A test call fits (`kind` `test`, `action` `deploy`). `end_reason` and `reason` are free text, so new reasons
  need no schema change. No later task's behaviour is made impossible. A later new value needs a table
  rebuild. DEP-30's additivity is about this work's migration, and the future-proofing it asks for is the
  format versions, which are there; so this is a trade-off to record, not a breach.
- No foreign key on `replaces` or `deployment_calls.request_id`: required by the design's own pruning. A
  replaced request is pruned 90 days after it ended while its successor may be scheduled further ahead, and a
  refused submit has an id and a call row but no request row.
- Null `request_id` and `setup_name` for a test call: consistent with C1 (a test has no setup and no hold; id
  0 on the wire). The prune's `MAX` ignores nulls.
- The foreign keys that do exist (to `users`, `holds`, `setups`) change no existing route. Nothing deletes a
  user or a hold. `DeleteSetup` already answers `ErrConflict` for a setup with holds
  (`internal/store/setups.go:144-155`), and a request always has a hold on its setup.
- Also from task 04: a stored document with a member its format does not have is an error
  (`internal/deployform/format.go:135-145`). A member added later therefore needs format 2. Task 07 should know.

## The two points about task 05's tests

**(a) The added rows the row-for-row test allows.**

- The migration's row: allowed by count (`after.version - before.version`,
  `internal/app/upgrade_v190_test.go:213-217`). The store-level test checks its name.
- `seed_state`: the exact row, with the fixture's time and a null `updated_by` (lines 218-219). The `v1.9.0` image
  writes this same row (A1).
- One collector run per start: the exact row (id, both times, `ok` 1, empty error; lines 220-223). The
  `v1.9.0` image adds one run per start (A1, B'2).
- A fourth relaxation is in the code and not in the brief: the id sequence of `usage_samples` may rise with no
  row added (lines 237-243). I did not confirm this with the image, which has no movable clock. It appears to
  be `v1.9.0`'s own behaviour because `internal/collector` and `internal/store/usage.go` are unchanged from
  the tag (inference from the diff).

A lost or altered row cannot hide: `addedRows` (lines 139-160) fails on every fixture row that is missing,
counting equal rows, in every table, whatever is allowed to be added. Columns must be equal, new tables must
be empty, and every other table must have no added row. Breaks 3b, 3c and 3d confirm it. The allowance is
as narrow as it can be, short of also checking the migration row's name here.

**(b) Decoded JSON, and no events.** DEP-24 does not ask for "byte for byte"; the design's Compatibility
section does. What is unproven is in findings 2 and 3. Both are gaps, not failures.

## Where the design and the requirements disagree

1. Design E's 90-day prune of ended requests against DEP-19 (finding 4). Needs the owner.
2. Design Compatibility claims "byte for byte"; DEP-24 asks for the same behaviour. The design promises more
   than is tested (finding 2). Not a contradiction.
3. DEP-24 names events; the design's tests for DEP-24 compare none with `v1.9.0` (finding 3).
4. Design Compatibility's list of amended tests omits `internal/store/migrate0009_test.go` (finding 5).

Within section E itself (tables, columns, indexes, one file, failure, second start, format versions) I found
no disagreement with DEP-30, and the migration matches the design column for column.

## Checked against the authors' reports (after my verdict)

- Task 04's list of changed assertions has the same seven entries I found in the diff. Its decisions 3, 4 and
  5 are the three points of (b). Its decision 1 is finding 4.
- Task 05's allowed rows are the ones I found in the code. Its two stated gaps are findings 2 and 3. It does
  not mention finding 1.
- Task 01 says three write bodies were corrected after its image check and the check was not repeated. I
  repeated it on the final fixture: same outcome.

## Files changed

Only in this task folder: `PROGRESS.md`, `RESULT.md`, `git-status-start.txt`, `git-status-end.txt`,
`evidence/` (three text extracts). No git write. Temporary edits to
`internal/store/migrations/0012_deployment_requests.sql`, `internal/api/handlers_user.go` and
`api/openapi.yaml` are restored and byte-identical to my copies (`cmp`); the temporary
`0013_deployment_calls.sql` is deleted.

`git status` at the end equals the start in every line that is mine. It has 8 more untracked entries, all
written by the UX tasks and the orchestrator while I worked, under
`.orchestrator/deployment-requests/tasks/` (`02-ux-design/`, `03-ux-review/`, `03c-owner-answers/`,
`03d-verify-answers/`, `OWNER-ANSWERS-UX.md`). `HEAD` is unchanged at `0063342`.

## Confidence and gaps

- Finding 1 was seen once. The cause is an inference; I could not reproduce it on demand.
- Byte equality with `v1.9.0` is shown only for the reads the image can answer without SSO (30 on the fixture,
  22 on the live database), and only for body, status, content type and cache-control.
- Events were not compared with `v1.9.0` by anyone.
- The live database written by the image has no holds. Holds in every state were upgraded with the real image
  only through the fixture.
- The three older fixtures were upgraded in tests, not with the image.
- The `usage_samples` sequence relaxation was not confirmed against the release.
- The image check depends on the date; a re-run after 2026-12-30T15:50Z or in January will differ more, as the
  fixture's README says.
- Scratch evidence (full logs, dumps, saved answers) is under
  `/private/tmp/claude-501/s/289471984867/scratchpad/v06/` and may be cleared; the extracts in `evidence/` are
  what is kept.
