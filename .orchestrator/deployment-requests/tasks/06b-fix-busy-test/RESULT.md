# 06b Result: the rare SQLITE_BUSY failure of the app-level failed-migration test

Status: done

## Cause

The verifier's judgement holds: a test defect, not a product defect.

- The failing read comes after the *successful* start at the end of the test, not after a failed migration. The
  test starts the application, stops it at once (`internal/app/upgrade_v190_test.go:371-374`) and then read
  the file through `schemaVersion`, a handle with no busy timeout (`internal/app/upgrade_v161_test.go:99-112`).
- The stop cancels the collector's first poll (`internal/app/app.go:334`). If that lands inside a transaction
  (`internal/store/store.go:188`), `database/sql` rolls it back and releases its connection on its own goroutine
  (`database/sql/sql.go:2214`, `Tx.awaitDone`, Go 1.27.4). `DB.Close` closes only idle connections, so
  `closeStore()` (`app.go:343`) and `Run` can return first. That last connection then closes, and SQLite holds an
  exclusive lock while it folds the write-ahead log into the file. A read with no busy timeout fails at once.
- Observed, not inferred: goroutine dumps taken at 7 failures. In the 6 where the process was caught closing (see
  gaps), the stack is `Tx.awaitDone` -> `Tx.rollback` -> `finalClose` -> `sqlite3WalClose` -> `walCheckpoint`.

### Can the product leave the database locked or changed after a failed migration?

I found no way. `store.Open` migrates with `context.Background()` (`store.go:136`), which is never cancelled, so
the rollback (`store.go:200`) is done by the caller, before `Open` closes the database and returns. The test reads
the file with no-timeout handles right after both failed attempts; none of those reads ever failed in the loops.
After a normal stop, the late close is short, and the store's own handles wait 10 s for it.

## Change

`internal/app/upgrade_v190_test.go` only: the two final reads (schema version, names of the created objects) share
one read-only handle with `busy_timeout(10000)`, the value `store.Open` uses. SQLite does the waiting, bounded at
10 s; the comment gives the reason. Every assertion is kept, and the reads after the failed attempts still have no
timeout, so a lock left behind by a failed migration would still show. Waiting for the first poll, as other tests
do, was rejected: the collector still uses the database after the poll, so it only narrows the window.

## Evidence

| Run | Outcome |
| --- | --- |
| Before: 12 processes x 170 | 2039 pass, 1 fail (line 375, SQLITE_BUSY) |
| Before, with goroutine dump: 12 x 500 | 8 SQLITE_BUSY (7 at old line 375, 1 at old line 386, the second read) |
| After: 12 x 500 | 6000 pass, 0 fail |
| After, `-race`, 8 x 125 | 997 pass, 3 fail, no SQLITE_BUSY, no data race; see below |
| After, `-race`, 4 x 250, nothing else running | 1000 pass, 0 fail, no data race; slowest run 2.08 s |
| `./ci.sh` | exit 0, 42 of 42 tests; `//internal/app:app_test` ran uncached |

The 3 failures of the first race loop are `log line "http listening" not seen` (line 371): the 10 s start deadline
of `logLine` (`internal/app/app_test.go`). All three are in their process's first iteration, when by my mistake the
6000-run loop, this loop and `./ci.sh` overlapped on 8 cores. Overload appears to be the reason; I did not trace it.

Loops ran a compiled test binary (`go test -c`), `-test.run TestDEP30_FailedMigration0012 -test.count=N`.

### Deliberate breaks

Made with `go test -overlay` on scratch copies of `internal/store/store.go`, so the repository's product code was
never edited and nothing had to be restored.

| Break | Red |
| --- | --- |
| Failed migration is committed, not rolled back | schema changed, rows changed (lines 359, 362), and more |
| Error does not name the migration | line 349, both attempts |
| Migration error swallowed, so `Run` starts | line 347 |
| 0012 runs but is not recorded | line 391, the rewritten version check |

## Files changed

`internal/app/upgrade_v190_test.go`, and this task folder. No git writes. Logs and overlays:
`/private/tmp/claude-501/s/289471984867/scratchpad/06b/`.

## Confidence and gaps

- High confidence in the cause and the fix. At the old rate (9 in 8040), 6000 clean runs by luck is about 1 in 800.
- Of the 7 dumps, one was taken after the closing goroutine had already finished, so it does not show it; the failure at old line 386 was
  not dumped. Both appear to have the same cause.
- `TestDEP30_V190DatabaseUpgradesAtStartAndKeepsEveryRow` and the `v1.1.0`, `v1.6.1` and branding start tests also
  read with no-timeout handles after a stop. They wait for the first poll first, so the same race appears possible
  but much rarer; I did not see or measure it. A shared fix belongs in the helpers (`schemaVersion`, `masterSQL`,
  `dumpTables`, `sqliteSequences`), outside this task's scope.
- A temporary build with a fixed 3 ms delay before the rollback gave no failure in 400 runs; it proved nothing.
