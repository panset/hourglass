# 09 (S1) Store, single migration, ledger, rollover, holds — RESULT

Date: 2026-12-07. Status: **done**. No commits, pushes or tags.

## Outcome

Task S1 of BACKEND.md revision 3 is built below the HTTP layer and tested. Migration
`0009_manager_roles.sql` is a byte-for-byte copy of the reviewed SQL. The store now has the manager role,
reporting lines, monthly team tokens, transfers and the team token ledger. The ledger service has Assign,
Take back, admin team grants, monthly amounts with the first credit, the T6 expiry, the revised rollover and
the inline rollover. Acquire refuses a manager-only user. `go build ./...`, `go vet ./...` and
`go test ./...` pass for the whole repo. No `internal/api`, `api/`, `ui/`, `docs/`, `e2e/`, `deploy/` or
`testdata/` file was touched.

## What was built (evidence)

- **Migration.** The file `internal/store/migrations/0009_manager_roles.sql` was copied from
  `07-backend-rev3/scratch/0009_manager_roles.sql`, and `diff` shows it equal to the SQL in section 2.2. It is
  listed in `embedsrcs` of `internal/store/BUILD.bazel`.
- **Store.**
  - `LedgerEntry.TransferID` is in the INSERT, in `ledgerCols` and in `scanLedger`
    (`internal/store/ledger.go:25-46,66`).
  - New in `internal/store/users.go:32`: `RoleManager`, `IsAcquirer` and `HasRole`.
  - New `LatestOpenedPeriod` (`internal/store/ledgersvc_queries.go:24`).
  - `CountOverdrawn` now counts acquirers only (`internal/store/apiadmin_queries.go:47`).
  - New `internal/store/teams.go` holds:
    - reporting lines: get, list, set, delete and count of direct reports;
    - `TeamDown`, `ChainUp`, `InTeam` and `TeamHeight`, with the walk cap 64;
    - `CheckPlacement` with `ErrHierarchyCycle` and `ErrHierarchyTooDeep` (`MaxChainLength = 63`, `:191`);
    - monthly amounts: get, upsert, delete, list and `RefillAmounts`;
    - transfers: insert, get, list, `TransferNet` and `TransferSums`;
    - the team ledger: append, list, left, count, grouped sums and closing balances;
    - `CreditsNow`, which uses the design's SQL verbatim (`:500`).
  - Grouped reads in `internal/store/usage.go:107,148`: `SumDebitsSinceByUser`, and `DailyLedgerDebits`
    (a VALUES list of local days).
  - New `store.SchemaVersion()` (`internal/store/store.go:225`).
- **Settings.** New `internal/settings/managers.go`: `KeyManagerTakeBack`, `TakeBackMode`, `Managers`,
  `LoadManagers` (`:58`; no row reads as `assigned_only`) and `SaveManagers` (`:84`; returns `[]Change`).
  `Settings` and `GET /admin/settings` are unchanged, and `Load` ignores the key.
- **Ledger, pure functions.**
  - `TypeAssignment` and `TypeTakeback`, plus `Entry.TransferID` (`internal/ledger/ledger.go`).
  - New `internal/ledger/team.go`: team entry types, `Kind`, `Mode` (an alias of
    `settings.TakeBackMode`), reason codes, typed errors, `TakeBackMax` (`:168`), `TakeBackReason` (`:179`)
    and `TeamRollover` (`:201`).
- **Ledger service** (`internal/ledger/service.go`).
  - `eligible` (`:241`) returns `ErrNoOwnTokens` for a non-acquirer.
  - `EnsureFirstAllowanceTx` (`:337`) uses `IsAcquirer` and `LatestOpenedPeriod`.
  - `RolloverDue` (`:388`):
    - runs under `rolloverMu` and uses `LatestOpenedPeriod`;
    - re-checks in each period's transaction and skips a period that is already closed;
    - gives the allowance to acquirers only;
    - expires and refills team tokens (`rolloverTeamsTx`, `:501`);
    - counts in `n` only the people it wrote rows for.
  - New methods: `EnsureRolledOver` (`:600`), `Assign` and `TakeBack` (`:658,668`, steps 1–11 of section 3.3),
    `GrantTeam` (`:856`), `SetMonthlyTokens` (`:915`) and `ExpireTeamTx` (`:975`).
- **Holds.** New `AcquireRoleBlock`, which returns `no_acquire_role` (`internal/holds/holds.go:272`).
  `Acquire` refuses with 403 `forbidden`, "Your roles do not include acquiring setups." (`:185`).
  `AcquireBlock`'s signature is unchanged.

## Tests (all pass)

- **Store** (`migrate0009_test.go`, `teams_test.go`):
  - the migration on an empty database;
  - the migration from version 8 with rows and a compacted ledger: rows and ids identical, `seq` kept,
    index and trigger SQL equal, append-only triggers on all three ledgers, the compaction delete exception
    still works;
  - all or nothing: a planted foreign-key violation leaves version 8, the same `sqlite_master` and the same
    rows;
  - the **v1.6.1 fixture**: every row unchanged, row counts, `seq` 124, max id 124, balances and per-period
    sums as recorded, `RebuildBalances` changes nothing, `foreign_key_check` clean;
  - `AppendLedger` with `TransferID`;
  - the walks, the 63-line cap (also when a subtree is attached), and a planted cycle that still terminates;
  - the per-day query in Asia/Kolkata, in one statement;
  - `CountOverdrawn` with a manager-only user;
  - `LatestOpenedPeriod`;
  - the O3 sequence of `CreditsNow`;
  - the grouped sums.
- **Ledger** (`team_test.go`, `team_service_test.go`):
  - examples E1–E8, in a table and through the service;
  - Assign at any depth, and every refusal;
  - balance events on a take-back;
  - E4 in three orders, including a parallel `DebitTx`;
  - atomicity under three injected faults (audit, ledger and team-ledger inserts);
  - a property test (6 seeds × 120 steps) for I7, I8 and I11, across rollovers and changes of the setting;
  - the T5 cap;
  - manager-only users get no own tokens;
  - the first credit, T6, and a manager made again (including when nothing was left), plus the `""` case;
  - the rollover: own and team tokens, a re-run, missed months, the R11 debt carry, `n` counting only people
    with rows, concurrent callers emitting one event, the inline rollover at 00:05, and an Assign behind the
    lock landing in the new month.
- **Holds**: `AcquireRoleBlock`, and Acquire refused for a manager-only user.
- **Settings**: the default with no row, the list of changes, and a store round trip.
- **The d96a950 and v1.1.0 fixtures** go through the new migration in the existing
  `TestUPG1_ReleaseDatabaseUpgradesAtStartAndKeepsEveryNumber` and `TestWGT19_*` (`internal/app`). They pass.
- **Tests run in the changed packages** (`go test -count=1 -v`): 227 top-level and 164 subtests, none failed
  or skipped.

  | Package | Top-level tests |
  |---|---|
  | store | 84 |
  | ledger | 51 |
  | holds | 33 |
  | settings | 12 |
  | app | 47 |

  The log is in `gotest-changed.log`, and the whole-repo run is in `gotest.log` (exit 0, 36 packages ok).
- **Deliberate breaks.** Each of these turns a named test red, and was restored afterwards:
  - dropping the `sqlite_sequence` carry-over (`TestUPG4_Migration0009FromVersion8KeepsEveryRow`);
  - dropping ledger rows in the copy (the v8 and v1.6.1 tests);
  - reading P outside the transaction (`TestMGR5_AssignBehindTheLockWritesNewMonth`);
  - giving manager-only users the allowance (`TestMGR5_RolloverOwnAndTeam`,
    `TestMGR5_PeriodClosedCountsOnlyPeopleWithRows`).

## Existing tests modified, and why

Every change is the schema-8 hard-coding that section 12.2 lists:

- `internal/store/store_test.go`: the version checks use `latestSchemaVersion()`. `TestSchemaColumnsMatchSpec`
  gains the four tables and `ledger.transfer_id`.
- `internal/store/weights_queries_test.go`: the version check. It now trims every `schema_migrations` row
  after the ones that existed before.
- `internal/store/ledger_compaction_test.go`, `integration_queries_test.go` and `migrate0004_test.go`: the
  version checks.
- `internal/app/upgrade_test.go`: the version check, now `store.SchemaVersion()`.
- `internal/app/upgrade_v110_test.go`:
  - the version check;
  - the added tables and the `ledger: [transfer_id]` column;
  - `len(want)+2`;
  - comments.

## Files changed

- **New:**
  - `internal/store/migrations/0009_manager_roles.sql`
  - `internal/store/teams.go`
  - `internal/store/migrate0009_test.go`
  - `internal/store/teams_test.go`
  - `internal/ledger/team.go`
  - `internal/ledger/team_test.go`
  - `internal/ledger/team_service_test.go`
  - `internal/settings/managers.go`
  - `internal/settings/managers_test.go`
  - `internal/holds/manager_test.go`
- **Modified:**
  - `internal/store/{ledger.go,users.go,ledgersvc_queries.go,apiadmin_queries.go,usage.go,store.go,BUILD.bazel}`
  - `internal/ledger/{ledger.go,service.go,BUILD.bazel}`
  - `internal/holds/{holds.go,BUILD.bazel}`
  - `internal/settings/BUILD.bazel`
  - the tests listed above
- **BUILD files.** The `srcs` lists are kept sorted, as Gazelle writes them. One hand-kept attribute was
  added: `data = ["//:testdata/upgrade-v1.6.1/{hourglass.sqlite3,responses.json}"]` on `//internal/store:store_test`.
  Gazelle keeps attributes it does not manage. The labels are exported by the root `BUILD.bazel` that task 08
  edited.

## Deviations from BACKEND.md (and why)

1. **In-transaction "period not opened" guard on team writes** (`teamWrite`, `service.go:616`).
   - The design runs `EnsureRolledOver` before the transaction and reads P inside it. If the clock crosses
     the 1st between the two, a first-credit `monthly` row would open P while the previous month's own
     rollover had not run. `LatestOpenedPeriod` would then skip that month for good.
   - The guard re-checks inside the transaction, runs the rollover again and retries (3 attempts at most).
   - It goes ahead when the rollover for this same P found nothing to write.
2. **A 0-amount `expiry` marker in `ExpireTeamTx`** (`service.go:986`).
   - The `CreditsNow` SQL only resets on an expiry row. The design writes the T6 expiry "for what is left".
   - With nothing left, no row would be written, and a manager made again would not get the first credit.
     That breaks the done-when case "role removed and given back".
   - So a 0-amount expiry is written when nothing is left but the manager was credited this period. No row
     is written for a manager who was never credited.
   - S2 may want to hide 0-amount rows in the team ledger view.
3. **Exported `store.SchemaVersion()`** instead of a test-only helper, so that `internal/app` tests can use it
   too.
4. **`eligible` returns the new `ErrNoOwnTokens`** for own-token grants and resets to a non-acquirer. S2 maps it
   to 409 `no_own_tokens`. Until S2, the API cannot create a manager-only user, so nothing is visible.
5. **Names and placement.**
   - `Assign` and `TakeBack` return `store.Transfer`, and `GrantTeam` returns `store.TeamLedgerEntry`.
   - Added errors: `ErrBadKind`, `ErrNotPositive`, `ErrNegativeAmount`, `ErrReasonTooLong` (500 characters).
   - `CheckPlacement` lives in the store.
   - The per-day query takes day ranges that the caller computes. There is no day-start helper; S2 builds them.
6. **The v1.6.1 migration test is in `internal/store`**, not in S4's `internal/app/upgrade_v161_test.go`, so
   that S4's file stays S4's.

No disagreement between BACKEND.md and RULES.md was found.

## Commands run

- `go build ./...` and `go vet ./...`: ok.
- `go test ./...`: exit 0; log in `gotest.log`.
- `go test -count=1 -v` on the 5 changed packages: exit 0; log in `gotest-changed.log`.
- Not run, as the brief says: `ci.sh`, `bazel test`, e2e.

## Confidence and gaps

- **Gazelle not run.** `gazelle -mode=diff` and Bazel were not run. The BUILD edits appear to match what
  Gazelle would write (inference); `ci.sh` in a later task is the check.
- **No pre-existing failure to prove.** Every test passed, so no clean-stash comparison was needed.
- **`period.closed` count on v1.6.1 data.** It appears unchanged, because every acquirer gets a row
  (inference). This was not checked against `rollover.json`; S4 does that.
- **The parallel E4 subtest is not deterministic.** It accepts either valid order. The two ordered subtests
  are deterministic.
- **`RefillAmounts` and the transfer caller checks.** Refills, like `ListRoleHolders`, do not filter on user
  status. Assign and Take back require the caller to be `active`.
- **Finding, not mine.** `testdata/upgrade-v1.6.1/hourglass.sqlite3-shm` and `-wal` (dated 19:03, from task 08)
  and the older `testdata/upgrade-v1.1.0/hourglass.sqlite3-{shm,wal}` (Nov 24) are untracked files next to the
  fixtures. They should not be committed. This task's tests only read copies.
- **Gofmt.** `internal/auth/oidc_test.go` is reported by `gofmt -l`. It is not modified and was not touched.
