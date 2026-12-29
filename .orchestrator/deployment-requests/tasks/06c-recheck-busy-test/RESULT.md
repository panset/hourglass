# 06c Re-check of 06b and 04b: result

**Overall verdict: pass.** **06b: pass. 04b: pass.** No blocking finding. Three findings, all non-blocking.

Verified 2026-12-29 on branch `feat/deployment-requests` at `87d66f5` plus the uncommitted work. I formed both
verdicts from the code and my own runs before reading the `RESULT.md` of 06b or 04b; the last section compares.

## Findings

| # | Subject | Kind | Finding |
| --- | --- | --- | --- |
| 1 | 04b | Test gap, not blocking | No test pins that "the latest request of a hold" is decided by `created_at` first and `id` second. Changing the query's `(later.created_at, later.id) > (r.created_at, r.id)` to `later.id > r.id` (`internal/store/deployments.go:457-458`) leaves `TestDEP14_ConfirmedAtIsSetOnceAndNeverCleared` and the other deployment store tests green. The two "not the latest" cases store both requests at the same moment (`internal/store/deployments_test.go:410-414`). The code is right: a scratch test with an id drawn first and stored later passes on the real code and fails on the mutation. An id can be drawn before an earlier-stored request's (card 10 says `CreatedAt` is set when the request is stored), so the order matters. Suggested: one more query case, in task 13 or a small fix task. |
| 2 | 06b | Pre-existing, not from this job | `go test ./internal/app/ -count=N` with N above 1 fails `TestEXT2_UnknownExtensionNameFailsStartupListingRegisteredNames` and `TestEXT3_CheckProviderReport` on every iteration after the first (the process-wide extension registry and call counters). The same two fail with `-count=2` on a `git archive` copy of `v1.9.0`. "The package 20 times" therefore has to be 20 processes. The test under review passed in all 20 iterations of the one-process run too. |
| 3 | 06b | Left as it was, not blocking | The other read-only helpers (`schemaVersion`, `masterSQL`, `dumpTables`, `sqliteSequences`, `checkSound`) still open the file with no busy timeout. In this test they run only after a start that failed in `store.Open`, which closes its connections before it returns (`internal/store/store.go:136-139`, read, not traced); I saw no failure there in 4340 runs. Other start tests read with them after a stop that follows the first poll. I did not measure those. |

## 06b: the failed-migration test

**Step 1, files.** Outside `.orchestrator/`, `git status` shows exactly five modified files and no untracked one:
`internal/app/upgrade_v190_test.go` (06b) and `internal/store/migrations/0012_deployment_requests.sql`,
`deployments.go`, `deployments_test.go`, `store_test.go` (04b). `git diff HEAD --numstat`: 15/5, 1/0, 40/9, 128/0, 1/1.

**Step 2, the diff** (`internal/app/upgrade_v190_test.go:375-393`).
- Everything asserted before is still asserted. The loop over the two failed starts (lines 346-368) is untouched: the
  error names the migration and the planted index, no "http listening", version 11, schema, rows and sequences as
  before, integrity. The two final checks remain: version equals `store.SchemaVersion()` (line 390-392) and the planted
  name is the last object (line 407-409). The version query is the same SQL that `schemaVersion` runs.
- The only change is the handle: one read-only handle with `_pragma=busy_timeout(10000)` for both final reads, in
  place of `schemaVersion`'s handle and a second handle, neither with a timeout.
- The wait is bounded (10 s, SQLite's own) and explained in a six-line comment. No sleep, no retry loop, no skipped
  assertion.
- It cannot hide a lock the product leaves for good: in a scratch copy I held an exclusive lock on the file across
  the reads, and the test failed after 10.2 s with `upgrade_v190_test.go:394: database is locked (5) (SQLITE_BUSY)`.
  A lock shorter than 10 s after a normal stop is now tolerated; that is the point of the fix, and the store's own
  handles wait the same 10 s (`internal/store/store.go:122`).
- The comment's account of the cause (the cancelled first poll's rollback on a `database/sql` goroutine) appears to be
  right and fits what I measured; I did not trace it myself.

**Step 3, loops.** Each ran alone, once, output to a log.

| Run | Count | Outcome |
| --- | --- | --- |
| The test, `go test ./internal/app/ -run '...$' -count=1000` | 1000 | 1000 pass, 0 fail, 73 s |
| The same under `-race`, `-count=300` | 300 | 300 pass, 0 fail, no data race, 284 s |
| `./internal/app/`, `-count=20`, one process | 20 x 53 tests | the test 20 of 20; 38 failures, all finding 2 |
| `./internal/app/`, `-count=1`, 20 processes | 20 x 53 = 1060 | 20 exits 0; 1060 pass, 0 fail, 0 skipped |
| Extra: the test before the fix (`git show HEAD:`), scratch copy of the repo, `-count=3000` | 3000 | **9 fail**, all `upgrade_v190_test.go:375: database is locked (5) (SQLITE_BUSY)` |
| Extra: the fixed test, real tree, `-count=3000` | 3000 | 3000 pass, 0 fail |

At the old rate I measured (9 in 3000), 4300 clean runs by luck is about 1 in 400 000.

**Step 9, the start deadline.** I did not see the 10-second "http listening" deadline fail in any loop: none in 4300
plain runs, 300 race runs or 40 package runs. It appeared once, as expected, in break A below (the last start cannot
migrate a database the break had spoiled).

**Step 4, breaks.** Temporary edits to `internal/store/store.go`, one at a time, restored with `cp` from
`scratchpad/06c/orig/` and proved with `cmp`; SHA-256 `74425427…` before and after.

| Break | Red |
| --- | --- |
| (a) The runner commits what the failing migration had done (`COMMIT; BEGIN IMMEDIATE` on the error path of `migrate`) | App test: `:359` "the schema changed" and `:362` "a column or a row changed" on both attempts, `:349` on the second, `:371`. Store test `TestDEP30_FailedMigration0012LeavesTheDatabaseAsItWas` red too (`migrate0012_test.go:181,185,191`). |
| (b) `migrate` swallows the error, so the start carries on at schema 11 | App test: `:347` "Run started on a database whose migration fails". Store test: `migrate0012_test.go:170`. |
| Extra, scratch copy: a statement added after the last index of `0012` | App test: `:408` "is not the last object 0012 creates". |
| Extra, scratch copy: a lock never released | App test: `:394`, after 10 s (above). |

## 04b: `confirmed_at`

**Step 6, the migration.** Still one file, `0012_deployment_requests.sql`, with five `CREATE TABLE` and two
`CREATE INDEX` and nothing else; the `(phase, run_at)` index is still the last statement. The diff is one added line
(line 53): `confirmed_at TEXT`, nullable, no default, after `resolved_json` (column 18 of 26). Applied with `sqlite3`
to a copy of `testdata/upgrade-v1.9.0/hourglass.sqlite3`: all 72 objects of `sqlite_master` are there afterwards with
identical type, name, table and SQL (0 changed or missing); 7 objects added; `integrity_check` ok; 0 foreign-key
violations. The fixture's SHA-256 is the same before and after my work, and `testdata/` has no new file.

Existing tests: `store_test.go` has one changed line (162), the column list of `deployment_requests` in
`TestSchemaColumnsMatchSpec`, with `"confirmed_at"` added and nothing else. `deployments_test.go` gains one function
in one hunk, 128 lines added and none removed. No other test file differs from `HEAD` except 06b's.

**Step 7, against the card.**
- Setter, `Tx.ConfirmDeploymentRequests` (`deployments.go:467-475`): `SET confirmed_at = ?` and nothing else,
  `WHERE id = ? AND confirmed_at IS NULL AND phase = 'succeeded'`. `updated_at` is not written. A method of `Tx` only.
- Never cleared: the insert does not name the column (`deployments.go:250-254`); the report and both cancels do not
  set it (`:363-365`, `:382-384`, `:421`, `:336`), and none of them can match a succeeded row anyway. No other
  statement in `internal/` writes the table; nothing outside the store's tests calls the new functions.
- Query, `DeploymentRequestsToConfirm` (`deployments.go:453-460`), four conditions: `phase = 'succeeded'`;
  `confirmed_at IS NULL`; `status_received_at < ?` (strict; times are fixed-width text, `store.go:41`); the latest
  request of a hold with `released_at IS NULL`, so a hold pending release counts. As design A5 and the card say.
- The added test covers what the card lists: null after an insert, a report and a cancel; set once; a second call
  changes nothing; `updated_at` unchanged (whole-row comparison); not for the five other phases; the query cases.

Breaks, temporary edits to `internal/store/deployments.go`, each restored with `cp` and proved with `cmp`; SHA-256
`25d10870…` before and after. All red in `TestDEP14_ConfirmedAtIsSetOnceAndNeverCleared`:

| Break | Red subtest |
| --- | --- |
| The setter overwrites (no `confirmed_at IS NULL`) | `set_once`, `deployments_test.go:358` "confirmed twice" |
| The setter sets any phase (no `phase = 'succeeded'`) | `not_set_when_scheduled`, `_due`, `_in_progress`, `_failed`, `_cancelled` (`:390`) |
| The query does not ask for the latest (no `NOT EXISTS`) | `query/not_the_latest` and `query/not_the_latest,_which_failed` (`:430`) |

Seven more in a scratch copy of the repo: the setter also moves `updated_at`; `<` made `<=`; no hold condition; no
`confirmed_at IS NULL` in the query; no phase in the query; latest by `created_at` only; the insert writes the column.
Each red. An eighth, latest by `id` only, stayed green: finding 1.

**Step 8, by name, uncached, `-v`.** Each ran once and passed: `TestDEP30_Migration0012OnlyAdds`,
`TestDEP30_FailedMigration0012LeavesTheDatabaseAsItWas` (store and app), `TestDEP30_SecondStartAppliesNothing`,
`TestDEP30_V190DatabaseUpgradesAtStartAndKeepsEveryRow`, `TestDEP24_V190ResponsesAreUnchangedWhileOff`,
`TestDEP11_OneOpenRequestPerHold`; also `TestDEP14_ConfirmedAtIsSetOnceAndNeverCleared` and
`TestSchemaColumnsMatchSpec`. 04b edited none of the first seven: `migrate0012_test.go` and
`internal/api/upgrade_v190_compat_test.go` equal `HEAD`, and `TestDEP11` is outside the one added hunk.

## Step 5, `./ci.sh` and the Go test count

- `./ci.sh` once, at the end, after every restore: **exit 0**. `core-genericity: OK (248 core files…)`. Bazel:
  `Executed 0 out of 42 tests: 42 tests pass`, all cached. That every target was a cache hit also says the tree's
  inputs were what an earlier passing run had seen.
- Because nothing ran there, I ran the 38 Go targets uncached (`bazel test <go_test targets> --nocache_test_results
  --test_arg=-test.v --test_output=all`): `Executed 38 out of 38 tests: 38 tests pass`; **900 top-level Go tests ran,
  2169 with subtests, 0 failed, 0 skipped** (899 at verification 06, plus 04b's one). The UI targets were not re-run
  uncached; no UI file changed.

## State at the end

`git status --porcelain` outside `.orchestrator/` is byte-identical to the start (`cmp`), the seven files I recorded
have their starting SHA-256, and I ran no git write. Files I wrote: this folder's `PROGRESS.md` and `RESULT.md`.
Logs, copies and the scratch repo: `/private/tmp/claude-501/s/289471984867/scratchpad/06c/`. I bound no port and
stopped no process I had not started.

## The authors' reports, read afterwards

- 06b: its cause, change and breaks agree with what I found. It adds goroutine dumps of the closing connection, which
  I did not reproduce. Its gap about the other start tests is my finding 3.
- 04b: agrees. It reports 891 top-level tests from `go test ./...`; my 900 is from the Bazel Go targets, as
  verification 06 counted. I did not reconcile the two ways of counting. Its eleven breaks did not include "latest by
  id only" (finding 1). Its three "Decisions for the orchestrator" match the code.

## Confidence and gaps

- High confidence in both verdicts.
- Not verified: the cause stated in 06b's comment, beyond its fit with the measured rates (inference).
- Not verified: whether any long-lived database has already run the committed `0012` of `87d66f5` and so lacks the
  column. I found no database at schema 12 under the scratchpad or `e2e/out` (files named `*.sqlite3` or `*.db`). I
  did not look at the owner's instance on 8080 and 8081. The local server the owner asked for at the end must start
  from a new database or a `v1.9.0` one.
- `confirmed_at` has no caller yet; tasks 13 and 14 are where its behaviour is proved end to end.
- The loops ran on an otherwise quiet machine; I did not test under load.
