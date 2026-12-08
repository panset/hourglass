# Manager roles — backend design

Date: 2026-12-07. **Revision 3 (final, buildable).** Folds in the independent review
(`../06-backend-review/BACKEND-REVIEW.md`, findings R1–R13 and its UX-to-API gap table) and the owner's
go-ahead (`../../DECISIONS.md`, GO-AHEAD entry). All rules in `../../RULES.md` are fixed. The UX is
`../03-ux-design/UX.md` revision 2; where this design changes it, section 13 says how. Design only; no code
changed. Every claim about existing code carries `path:line` (repo root `/Users/tejaspanse/projects/hourglass`);
"appears to" marks inference. People in examples are the UX's invented Northwind names.

## Summary for the owner

- **Stored where.** Own tokens stay in today's ledger. Team tokens get their own append-only ledger
  (`team_token_ledger`), so they can never leak into anyone's own balance or today's totals. Each Assign or
  Take back is one `transfers` row plus one row on each side, written together or not at all. "Who reports
  to whom" is one row per person, so nobody can have two managers.
- **One upgrade step.** A single migration file, `0009_manager_roles.sql`, adds the Manager role, the four
  new tables and the two new ledger entry types. It runs in one transaction: if anything fails (full disk,
  bad old data, a kill), the database stays exactly as v1.6.1 left it and the old image starts on it again.
  It keeps every row, id, index and trigger; this was checked on a copy (section 2.3).
- **Month rollover.** As today, leftover own tokens expire (or a debt carries). The monthly allowance goes
  only to people who can acquire. Then each manager's unassigned team tokens expire and refill to their
  monthly amount. A manager's Assign or Take back in the minutes after midnight on the 1st first runs that
  rollover itself, so it works without waiting for the next poll.
- **Monthly team tokens.** A first amount is credited at once, including for someone who becomes a manager
  again after the role was removed. Changes apply from the next month. The admin screens know beforehand
  which of the two will happen.
- **Admin safety.** Move, Remove and Add people refuse to act on a person someone else moved meanwhile. The
  guard on role edits from old pages is dropped: the v1.6.1 Users page keeps roles it does not show.
- **New endpoints.** `GET /team`, `GET /team/ledger`, `POST /team/assignments`, `POST /team/takebacks` for
  managers; `GET /admin/teams`, `GET /admin/teams/{id}/ledger`, `POST /admin/teams/{id}/members`,
  `PUT /admin/users/{id}/manager`, `PUT /admin/teams/{id}/monthly-tokens` for admins. Grant gains an
  optional `kind`, Save roles accepts Manager, Settings gains the take-back choice, My usage and Users gain
  fields. Nothing is removed or renamed.
- **Testing.** A database written by v1.6.1 is upgraded in a test that compares every row, balance,
  recorded response and the next rollover. Unit, property and service tests cover the take-back formula,
  conservation of tokens, the rollover and the permission matrix with manager users. e2e runs in bundled and
  split mode; the verify task also upgrades a real v1.6.1 image.
- **Build.** Eight tasks in order: S1 store, migration, ledger, rollover, holds; S2 API; S3 UI; S4 upgrade
  tests; S5 docs and decisions; S6 e2e; S7 dummy organization; S8 independent verify. Each compiles and
  passes `ci.sh` on its own (section 12).
- **Dummy organization.** A committed dev-only script under `deploy/dev-org/` starts its own compose stack
  on ports 18080/18081 with its own Keycloak realm, and refuses to talk to anything else. The standing
  instance on 8080 is never touched.

---

## 0. Vocabulary and conventions

- **acquirer**: a non-local user with `developer` or `admin` (R2). Only acquirers have **own tokens** (the UX
  word; "personal balance" in RULES T1).
- **team tokens** (RULES "pool"): a manager's tokens to hand out. Storage names follow the UX words:
  `team_token_ledger`, `manager_monthly_tokens`, `kind` = `own` | `team`.
- **team(M)**: everyone below manager M at any depth (H3). **direct report**: one level down.
- **P**: the current period, `YYYY-MM` in the configured zone (`internal/ledger/service.go:144`). Every
  write computes P inside its transaction, after the immediate lock (R13; as `adjust` does,
  `internal/ledger/service.go:273`).
- API amounts are tokens with up to three decimals and field names ending in `_tokens`
  (`api/openapi.yaml:11-13`); storage is milli-tokens.

---

## 1. Data model

### 1.1 What exists (verified)

- Roles: `user_roles (user_id, role CHECK IN ('developer','admin'))`, PK `(user_id, role)`
  (`internal/store/migrations/0001_init.sql:22-26`); `SetUserRoles` deletes and re-inserts the whole set
  (`internal/store/users.go:181-193`).
- Ledger with a closed `type` CHECK (`0001_init.sql:83-93`), append-only triggers (`0001_init.sql:96-104`,
  `0002_ledger_no_replace.sql`, delete trigger amended for compaction in `0006_ledger_rollup.sql`),
  `rollup_count` (`0006`), covering indexes (`0003_ledger_covering_indexes.sql`, `0006`).
- `AppendLedger` inserts a fixed column list (`internal/store/ledger.go:60`); `ledgerCols` and `scanLedger`
  (`ledger.go:27-29`) list the columns read back.
- Balance cache `users.balance_mt` (`0001_init.sql:17`), kept by `AppendLedger` (`ledger.go:57-87`), rebuilt
  by `RebuildBalances` (`ledger.go:144-162`) at start-up (`internal/app/app.go:352`) and after every
  rollover (`internal/ledger/service.go:399`).
- Write transactions lock at BEGIN (`_txlock=immediate`, `internal/store/store.go:125`): every
  read-check-write in one `Store.Tx` is serialised against the collector's debits.
- The migration runner applies each file in its own transaction together with its `schema_migrations` row
  (`internal/store/store.go:270-285`) and refuses a database newer than the binary (`store.go:265-268`).
- No user is ever deleted; only a pending user can be rejected (`internal/api/handlers_admin.go:220-222`).

### 1.2 New tables

| Table | Purpose | Key facts |
|---|---|---|
| `reporting_lines` | who reports to whom (H1–H3, H5) | `user_id INTEGER PRIMARY KEY` → at most one manager, by schema |
| `manager_monthly_tokens` | monthly team tokens per manager (T2, T6) | row present = an amount was set (even 0); no row = never set, counts as 0; deleted when the role is removed (T6) |
| `transfers` | one row per Assign or Take back | append-only; both sides point to it |
| `team_token_ledger` | team tokens money (T1–T3, T5, T6) | append-only; left = sum for (manager, P) |

`team_token_ledger.type`: `monthly` (start-of-month refill or first credit), `grant` (admin, T5, ±),
`assignment`, `takeback`, `expiry` (month end, written in the closing period; or role removal, written in P).
`ledger` gains `assignment` (+, into own tokens), `takeback` (−, out of own tokens) and a nullable
`transfer_id`. The type strings have no underscore and capitalise to "Assignment" / "Takeback", so the
v1.6.1 UI's generic label stays readable (`ui/src/pages/usage/index.tsx:36-37`).

How each movement is written (milli-tokens, x > 0):

| Movement | `transfers` (direction, kind) | `team_token_ledger` rows | `ledger` rows |
|---|---|---|---|
| M assigns x to U's own tokens | `assignment`, `own` | (M, `assignment`, −x) | (U, `assignment`, +x, actor M) |
| M assigns x to N's team tokens | `assignment`, `team` | (M, `assignment`, −x), (N, `assignment`, +x) | — |
| M takes back x from U's own tokens | `takeback`, `own` | (M, `takeback`, +x) | (U, `takeback`, −x, actor M) |
| M takes back x from N's team tokens | `takeback`, `team` | (N, `takeback`, −x), (M, `takeback`, +x) | — |
| Admin grant to team tokens (T5) | — | (M, `grant`, ±x, actor admin, reason) | — |
| Monthly refill / first credit | — | (M, `monthly`, +amount; actor = admin for a first credit) | — |
| Expiry | — | (M, `expiry`, −left) | — |

Reading a team-ledger row from its owner's side (UX §1 direction rule) needs no extra column: an
`assignment` row with a negative amount is "You assigned", positive is "Assigned to you"; a `takeback` row
positive is "You took back", negative is "Taken back from you". The counterpart is the transfer's other
person.

**Conservation** (testable): for every transfer the sum of its rows in both ledgers is 0. Admin grants and
monthly credits are the only sources of team tokens; expiry is the only sink.

### 1.3 Why a separate team ledger

| | A. `account` column on `ledger` | **B. Separate team ledger + transfers (chosen)** |
|---|---|---|
| Existing queries | About ten queries sum `ledger` by user and period with no account filter (`SumLedger` `internal/store/ledger.go:97-107`, `RebuildBalances` `:144-162`, the `AppendLedger` cache `:57-87`, `LedgerStats` `internal/store/apiadmin_queries.go:30-40`, `LedgerPeriodTotals` `:63-72`, `BalanceThrough` `:83-88`, `LedgerPeriods` `internal/store/apiuser_queries.go:111`, `DebitEntries` `:127`, `LatestAllowancePeriod` `internal/store/ledgersvc_queries.go:13-17`, the `/me` sums `internal/api/handlers_user.go:117-125`); missing one filter corrupts a balance. | Untouched. Team tokens reach own tokens only through the one function that writes a transfer. |
| Cache | A manager + developer needs a second cache column. | None: a manager has a few rows per month, and their sum is one indexed lookup. |
| Old clients | `/me/ledger` must filter out team rows. | Nothing to filter. |

### 1.4 Invariants and where each is enforced

| # | Invariant | Enforced by |
|---|---|---|
| I1 | One manager per person (H2) | schema: `reporting_lines.user_id` PRIMARY KEY |
| I2 | Nobody reports to themselves | schema CHECK; API 400 |
| I3 | A manager holds the `manager` role (H2) | Go, in the write tx: placing checks the role; removing the role is refused while direct reports exist (H4). A trigger cannot do it, because `SetUserRoles` deletes and re-inserts the set (`users.go:184-190`). A test asserts after each scenario that no line points at a non-manager. |
| I4 | No cycles (H2) | Go, in the write tx: refuse when the new manager is the person or is in team(person) (6.1). Serialised by the immediate lock (`store.go:125`). |
| I5 | No reporting chain longer than 63 lines (R7) | Go, in the write tx: refuse a placement that would make any chain through the person longer than 63 (6.1). The walks' cap of 64 is then never reached. |
| I6 | A person placed in a team is active with ≥1 role and is not the local admin | Go (add / move). After placement they may lose every role and stay (H5). |
| I7 | Team tokens left ≥ 0 | Go: Assign checks it; a negative admin grant is capped at what is left (T5); Take back takes at most the giver's left. Property test. |
| I8 | Transfers conserve tokens | one tx; a test sums per `transfer_id` |
| I9 | Ledger, team ledger and transfers are append-only | triggers (section 2) |
| I10 | Only acquirers get the monthly allowance (T1) | `EnsureFirstAllowanceTx`, `RolloverDue` (section 4) |
| I11 | `users.balance_mt` = sum of the person's `ledger` rows in P | unchanged mechanism; the new types go through `AppendLedger` |

---

## 2. The migration: `internal/store/migrations/0009_manager_roles.sql`

### 2.1 One file, one transaction (R1)

The runner commits each file separately (`internal/store/store.go:270-285`). With three files, a failure in
the ledger copy after the first two had committed would leave the database at version 10, which v1.6.1
refuses (`store.go:265-268`). So everything is one file. Any failure rolls the whole upgrade back, the
version stays 8, `store: migration 0009_manager_roles: …` is logged (`store.go:284`), and the v1.6.1 image
starts on the untouched database. The order inside is fixed: the `ledger` rebuild references `transfers`,
so the new tables come first.

Nothing references `user_roles` or `ledger` by foreign key (0001–0008), so dropping them with foreign keys
on (`store.go:121`) touches no other table. The `INSERT … SELECT` copies re-check every historical foreign
key; a violation can only come from hand-edited data and fails safe (R12, 2.4).

### 2.2 Full SQL

```sql
-- SPDX-License-Identifier: MIT
-- Manager roles (docs/design/manager-roles.md; MGR-1, MGR-2, MGR-8, D108).
-- One file on purpose: the runner applies each file in one transaction with
-- its schema_migrations row, so the whole upgrade commits or nothing does and
-- a failure leaves schema version 8, which v1.6.1 still opens.
-- Order matters: the ledger rebuild references transfers, so the new tables
-- come before it.

-- 1. user_roles gains 'manager'. SQLite cannot alter a CHECK, so the table is
--    copied with every row kept. Nothing references user_roles, and it has no
--    index or trigger besides its primary key.
CREATE TABLE user_roles_new (
    user_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    role    TEXT NOT NULL CHECK (role IN ('developer', 'admin', 'manager')),
    PRIMARY KEY (user_id, role)
);
INSERT INTO user_roles_new (user_id, role) SELECT user_id, role FROM user_roles ORDER BY rowid;
DROP TABLE user_roles;
ALTER TABLE user_roles_new RENAME TO user_roles;

-- 2. New tables. No ON DELETE CASCADE: users are never deleted, and a future
--    delete must fail rather than drop history.
CREATE TABLE reporting_lines (
    user_id    INTEGER PRIMARY KEY REFERENCES users (id),   -- at most one manager each
    manager_id INTEGER NOT NULL REFERENCES users (id),
    created_by INTEGER REFERENCES users (id),
    created_at TEXT NOT NULL,
    CHECK (user_id <> manager_id)
);
CREATE INDEX reporting_lines_manager ON reporting_lines (manager_id);

-- A row exists once an admin has set an amount ("set", even to 0); no row
-- means "never set" and counts as 0. Removing the manager role deletes it.
CREATE TABLE manager_monthly_tokens (
    user_id    INTEGER PRIMARY KEY REFERENCES users (id),
    amount_mt  INTEGER NOT NULL CHECK (amount_mt >= 0),
    updated_by INTEGER REFERENCES users (id),
    updated_at TEXT NOT NULL
);

CREATE TABLE transfers (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    period     TEXT NOT NULL CHECK (period GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]'),
    direction  TEXT NOT NULL CHECK (direction IN ('assignment', 'takeback')),
    kind       TEXT NOT NULL CHECK (kind IN ('own', 'team')),
    manager_id INTEGER NOT NULL REFERENCES users (id),   -- the acting manager
    user_id    INTEGER NOT NULL REFERENCES users (id),   -- the team member
    amount_mt  INTEGER NOT NULL CHECK (amount_mt > 0),
    reason     TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL,
    CHECK (manager_id <> user_id),
    CHECK (direction = 'assignment' OR reason <> '')      -- MGR-7: take-back needs a reason
);
CREATE INDEX transfers_net ON transfers (period, user_id, manager_id, kind, direction, amount_mt);
CREATE TRIGGER transfers_no_update BEFORE UPDATE ON transfers
BEGIN
    SELECT RAISE(ABORT, 'transfers are append-only');
END;
CREATE TRIGGER transfers_no_delete BEFORE DELETE ON transfers
BEGIN
    SELECT RAISE(ABORT, 'transfers are append-only');
END;
CREATE TRIGGER transfers_no_replace BEFORE INSERT ON transfers
WHEN NEW.id IS NOT NULL AND EXISTS (SELECT 1 FROM transfers WHERE id = NEW.id)
BEGIN
    SELECT RAISE(ABORT, 'transfers are append-only');
END;

CREATE TABLE team_token_ledger (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    manager_id  INTEGER NOT NULL REFERENCES users (id),  -- whose team tokens
    period      TEXT NOT NULL CHECK (period GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]'),
    type        TEXT NOT NULL CHECK (type IN ('monthly', 'grant', 'assignment', 'takeback', 'expiry')),
    amount_mt   INTEGER NOT NULL,
    transfer_id INTEGER REFERENCES transfers (id),
    actor_id    INTEGER REFERENCES users (id),
    reason      TEXT NOT NULL DEFAULT '',
    created_at  TEXT NOT NULL,
    CHECK ((type IN ('assignment', 'takeback')) = (transfer_id IS NOT NULL))
);
CREATE INDEX team_token_ledger_manager_period ON team_token_ledger (manager_id, period, type, amount_mt);
CREATE INDEX team_token_ledger_period_type ON team_token_ledger (period, type);
CREATE TRIGGER team_token_ledger_no_update BEFORE UPDATE ON team_token_ledger
BEGIN
    SELECT RAISE(ABORT, 'team token ledger is append-only');
END;
CREATE TRIGGER team_token_ledger_no_delete BEFORE DELETE ON team_token_ledger
BEGIN
    SELECT RAISE(ABORT, 'team token ledger is append-only');
END;
CREATE TRIGGER team_token_ledger_no_replace BEFORE INSERT ON team_token_ledger
WHEN NEW.id IS NOT NULL AND EXISTS (SELECT 1 FROM team_token_ledger WHERE id = NEW.id)
BEGIN
    SELECT RAISE(ABORT, 'team token ledger is append-only');
END;

-- 3. ledger gains the types 'assignment' and 'takeback' and the column
--    transfer_id. Rebuilt with every row, id and column kept. The
--    AUTOINCREMENT high-water mark is carried over so an id removed by
--    compaction (D69) is never reused. users.balance_mt is not touched: no
--    period's sum changes. Indexes and triggers are recreated exactly as 0002,
--    0003 and 0006 left them; no new index (nothing reads ledger by transfer).
DROP TRIGGER ledger_no_update;
DROP TRIGGER ledger_no_delete;
DROP TRIGGER ledger_no_replace;

CREATE TABLE ledger_new (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id      INTEGER NOT NULL REFERENCES users (id),
    period       TEXT NOT NULL CHECK (period GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]'),
    type         TEXT NOT NULL CHECK (type IN ('allowance', 'grant', 'debit', 'expiry', 'carryover', 'reset',
                                               'assignment', 'takeback')),
    amount_mt    INTEGER NOT NULL,
    hold_id      INTEGER REFERENCES holds (id),
    actor_id     INTEGER REFERENCES users (id),
    reason       TEXT NOT NULL DEFAULT '',
    created_at   TEXT NOT NULL,
    rollup_count INTEGER,
    transfer_id  INTEGER REFERENCES transfers (id),
    CHECK ((type IN ('assignment', 'takeback')) = (transfer_id IS NOT NULL))
);

INSERT INTO ledger_new (id, user_id, period, type, amount_mt, hold_id, actor_id, reason, created_at, rollup_count)
    SELECT id, user_id, period, type, amount_mt, hold_id, actor_id, reason, created_at, rollup_count
    FROM ledger ORDER BY id;

INSERT INTO sqlite_sequence (name, seq)
    SELECT 'ledger_new', 0 WHERE NOT EXISTS (SELECT 1 FROM sqlite_sequence WHERE name = 'ledger_new');
UPDATE sqlite_sequence
    SET seq = MAX(seq, COALESCE((SELECT seq FROM sqlite_sequence WHERE name = 'ledger'), 0))
    WHERE name = 'ledger_new';

DROP TABLE ledger;
ALTER TABLE ledger_new RENAME TO ledger;

CREATE INDEX ledger_user_period_type ON ledger (user_id, period, type, amount_mt);
CREATE INDEX ledger_hold_type ON ledger (hold_id, type, amount_mt);
CREATE INDEX ledger_period_type ON ledger (period, type, amount_mt);
CREATE INDEX ledger_raw_debit_created ON ledger (created_at)
    WHERE type = 'debit' AND rollup_count IS NULL AND hold_id IS NOT NULL;
CREATE INDEX ledger_raw_debit_hold ON ledger (hold_id, created_at)
    WHERE type = 'debit' AND rollup_count IS NULL AND hold_id IS NOT NULL;

CREATE TRIGGER ledger_no_update BEFORE UPDATE ON ledger
BEGIN
    SELECT RAISE(ABORT, 'ledger is append-only');
END;
CREATE TRIGGER ledger_no_delete BEFORE DELETE ON ledger
WHEN OLD.type <> 'debit' OR NOT EXISTS (SELECT 1 FROM ledger_compaction)
BEGIN
    SELECT RAISE(ABORT, 'ledger is append-only');
END;
CREATE TRIGGER ledger_no_replace BEFORE INSERT ON ledger
WHEN NEW.id IS NOT NULL AND EXISTS (SELECT 1 FROM ledger WHERE id = NEW.id)
BEGIN
    SELECT RAISE(ABORT, 'ledger is append-only');
END;
```

The same text, as run, is `../07-backend-rev3/scratch/0009_manager_roles.sql`. S1 copies it verbatim and adds
it to `embedsrcs` in `internal/store/BUILD.bazel`.

### 2.3 What was checked on scratch databases (sqlite3 3.54.0; the driver embeds 3.54.1)

Applied inside `BEGIN IMMEDIATE … COMMIT` with `foreign_keys=ON` (scripts in `../07-backend-rev3/scratch/`):
- On the reviewer's v1.6.1-shaped database (compacted ids, `seq` 5 for one remaining row): integrity and
  foreign-key checks clean; every `ledger` row and id identical apart from the new NULL column; `user_roles`
  identical; `seq` stays 5 and the next ledger id is 6.
- On a fresh database built from 0001–0008: works with an empty ledger.
- The `CREATE` text of every index and trigger on `ledger` and `user_roles` is byte-identical to a database
  at version 8 (diffed from `sqlite_master`).
- After the migration: UPDATE on `ledger` is refused ("ledger is append-only"); an `assignment` row without
  `transfer_id` fails the CHECK; a `takeback` transfer with an empty reason fails the CHECK; `manager` is
  accepted in `user_roles`.
- Failure: with a dangling `user_id` planted in `ledger` (foreign keys off), the migration fails at the
  ledger copy and nothing remains: no new table, `user_roles` keeps its two-role CHECK, all three ledger
  triggers present.
- Time and disk, from the review: 1.4 s for 300k ledger rows; the file grew 61 → 78 MB and keeps the freed
  pages until a `VACUUM`.

### 2.4 Release notes this migration needs (S5 writes them in `docs/deploying.md`)

- Back up before upgrading (as `docs/deploying.md:681,693` already advise for earlier migrations).
- Free disk of about twice the database file during the first start; the file stays about one ledger copy
  larger until the existing `VACUUM` step (`docs/deploying.md:783`).
- If the first start fails, nothing changed: start the v1.6.1 image again. To diagnose, run
  `PRAGMA foreign_key_check;` on a copy (R12).
- Finish upgrading both images before editing roles or pre-approvals: the v1.6.1 pre-approved list renders
  `manager` as a blank label (`ui/src/pages/admin-users/preapprovals.tsx:66`, R13).
- Webhook consumers must tolerate the role value `manager` (section 8).

---

## 3. Ledger

### 3.1 Types and pure functions (`internal/ledger/ledger.go`, new `internal/ledger/team.go`)

- `TypeAssignment`, `TypeTakeback` join the entry types (`ledger.go:17-33`). A `TeamEntryType` set covers
  `monthly`, `grant`, `assignment`, `takeback` and `expiry`.
- `TeamRollover(managerID, closingMT, amountMT, old, next, at)` mirrors `Rollover` (`ledger.go:113-123`):
  `expiry` when closing > 0 (never a carryover, I7), `monthly` only when amount > 0.
- `TakeBackMax(kind, mode, net, balOrLeft)` and `TakeBackReason(...)` hold the formula and reason codes of
  section 5.

### 3.2 Store changes (`internal/store`)

- `LedgerEntry` gains `TransferID *int64`; `AppendLedger`'s INSERT (`ledger.go:60`), `ledgerCols` and
  `scanLedger` (`ledger.go:27-29`) gain `transfer_id` (R4). Without this the CHECK rejects every transfer row.
- New `internal/store/teams.go`: reporting lines (get, set, delete), the down and up walks (6.1), chain
  height, monthly amounts (upsert, delete, get many), transfers and team-ledger inserts and grouped sums,
  `LatestOpenedPeriod` (4.1), `IsAcquirer(roles)`.
- `CountOverdrawn` (`internal/store/apiadmin_queries.go:45-55`) counts acquirers only, so a manager-only user
  with history and a 0 balance is not counted. v1.6.1 data is unaffected (every role holder is an acquirer,
  `0001_init.sql:24`).

### 3.3 Atomic transfer

New `ledger.Service` methods; the only writers of `transfers` and `team_token_ledger`:

```
Assign(ctx, managerID, userID int64, kind Kind, amountMT int64, reason string) (Transfer, error)
TakeBack(ctx, managerID, userID int64, kind Kind, amountMT int64, reason string, seenMode *Mode) (Transfer, error)
GrantTeam(ctx, adminID, managerID, amountMT int64, reason string) (TeamEntry, error)            // T5
SetMonthlyTokens(ctx, adminID, managerID, amountMT int64) (MonthlyResult, error)                 // T2, O3
ExpireTeamTx(tx, managerID, actorID int64, at time.Time) (expiredMT, oldAmountMT int64, err error) // T6
EnsureRolledOver(ctx) error                                                                       // O6
```

Each of the first four calls `EnsureRolledOver` before its transaction (4.5), then runs in one `st.Tx`
(immediate lock). `Assign` and `TakeBack`:
1. **P** is computed now, inside the transaction (R13). An Assign queued behind the rollover therefore
   writes into the new month, never into the closed one.
2. **Caller.** Active with `manager`, else `ErrNotManager`.
3. **Target.** In team(M) (6.1), else `ErrNotInTeam`. The caller themselves is refused (`ErrSelf`).
4. **Kind.** `own` needs an acquirer target; `team` needs a target with `manager`. A member with no role (H5)
   fits neither: `ErrKindUnavailable`.
5. **Reason.** Take-back needs a non-empty reason, else `ErrReasonRequired` (B7); the schema CHECK is the
   belt. Trimmed, at most 500 characters.
6. **Read** in P: `left(M)`; for a take-back also `bal(U)` or `left(N)`, `net` (section 5) and the mode
   (`settings.LoadManagers`, 3.6).
7. **Assign check.** `amount > left(M)` → `ErrTeamTokensInsufficient{LeftMT}`.
8. **Take-back checks**, in order:
   - kind `own`, `seenMode` given and different from the current mode → `ErrSettingChanged{MaxMT, Mode,
     ReasonCode}`. Not checked for `team`, whose formula is the same in both modes (R9).
   - `max == 0` → `ErrNothingToTakeBack{ReasonCode, Mode}`.
   - `amount > max` → `ErrExceedsMax{MaxMT, Mode}`.
9. **Write** the transfer and its team-ledger row(s). For `own`, `AppendLedger` with actor M, the transfer id,
   the reason and P, which keeps the balance cache exact.
10. **Audit** `team.assignment` / `team.takeback` in the same tx (actor M, target `user:<U>`, before and after
    balances, kind, amount, transfer id), as `adjust` does (`internal/ledger/service.go:291-296`).
11. **Events.** For an own take-back, compute balance crossings (`service.go:163-176`) and emit
    `balance.low` / `balance.overdrawn` after commit (`service.go:304`).

Any error rolls everything back.

`GrantTeam` (T5): required reason, non-zero amount (as LED-4); the target holds `manager` (manager-only is
fine); a negative amount larger than `left(M)` → `ErrTeamTokensInsufficient{LeftMT}`. Writes one `grant` row
with the admin as actor and audits `ledger.grant` with `kind: "team"`.

### 3.4 Balances and cache

- **Own tokens.** LED-2 unchanged. The new rows go through `AppendLedger`; `RebuildBalances` sums every
  type (`ledger.go:144-162`).
- **Team tokens.** No cache. `left(M, P)` is one indexed sum; views fetch every manager they need in one
  grouped statement.

### 3.5 Compaction and existing views

- **Compaction** selects only raw debits (`internal/store/ledger_compaction.go:35`); the delete trigger is
  recreated identically. The team ledger and transfers are never compacted.
- **`/me/ledger`** (`ledgerView`, `handlers_user.go:330-363`) merges only debits, so each assignment and
  take-back is its own entry with `actor_name` (`handlers_user.go:539-551`), `reason` and the new
  `actor_relation` (7.3).
- **Unchanged totals.** `granted_tokens` in `/me` (`handlers_user.go:124`) and "granted this month"
  (`apiadmin_queries.go:63-72`) still count only `grant`. Lab-wide totals stay own tokens only.

### 3.6 The take-back setting (`internal/settings/managers.go`, new)

The setting is not a metering setting, and adding it to `Settings` would change `GET /admin/settings` before
the API contract does: `Settings.MarshalJSON` writes every key of `keyOrder`
(`internal/settings/settings.go:36-40,379`). So it is a separate group in the same `settings` table:
- `KeyManagerTakeBack = "manager_take_back"`, values `assigned_only` (default, B3) and `anything_left`.
- `LoadManagers(ctx, Reader) (Managers, error)`: an absent row reads as `assigned_only`; nothing is written
  on upgrade.
- `SaveManagers(ctx, Writer, old, next Managers, actorID int64, at time.Time) ([]Change, error)`: same
  `Change` shape as `Save` (`settings.go:472-484`), so the API audits it in the same `settings.update` entry.

---

## 4. Month rollover and first credit

### 4.1 Last opened period

Today, "last opened" is the newest `allowance` period (`internal/store/ledgersvc_queries.go:13-17`, used at
`service.go:328,354`). The new `LatestOpenedPeriod` is the larger of that and the newest `monthly` period in
`team_token_ledger`; without it a manager-only population never rolls over. On v1.6.1 data the value is
unchanged (the team ledger is empty). Both `RolloverDue` and `EnsureFirstAllowanceTx` switch to it.

### 4.2 Own tokens (R2, T1, T7)

`RolloverDue` (`service.go:353-435`) goes through every non-local role holder (`ListRoleHolders`,
`ledgersvc_queries.go:29-33`, unchanged):
- **Expiry or carryover** when the closing balance is non-zero (`ledger.go:113-120`), for every role holder.
- **Allowance** only for acquirers.

`EnsureFirstAllowanceTx` (`service.go:314-346`): `len(roles) == 0` at `:324` becomes "not an acquirer".

**T7, Developer removed from a manager + developer** (confirmed, O5):
- Refused while they hold a setup (6.4).
- Otherwise the own balance stays in the ledger, is no longer shown (`/me.balance_tokens` null), and expires
  at month end. No allowance comes from next month. Adding Developer again this month shows the balance
  again with no second allowance (`service.go:335`).
- **Difference from today, stated in D110 (R11).** A user whose roles are all cleared today leaves
  `ListRoleHolders`, and the rollover writes nothing for them. A manager-only user stays a role holder, so
  month end writes their `expiry`, or a `carryover` of a debt every month for as long as they stay
  manager-only, and `period.closed`'s `users` count includes them when a row is written for them.

The team and its team tokens are untouched by T7.

### 4.3 Team tokens (T2, T3)

In the same per-period transaction, after the own-tokens loop:
1. **Expiry.** For every `manager_id` with a positive closing `left(·, old)`, write `expiry` = −closing in
   `old`. This covers any id, not just current managers, so nothing is stranded.
2. **Refill.** For every current non-local manager whose `manager_monthly_tokens.amount_mt > 0` and who has
   no `monthly` row in `next`, write `monthly` = amount in `next`.

The amount is read at rollover, so "applies from next month" needs no extra state.

### 4.4 Re-runs, concurrency and the event count

- **Idempotence.** One transaction per closed period (`service.go:359-401`). On a re-run, expiry finds a
  closing balance of 0, and `allowance` / `monthly` are skipped when a row for (user, next) exists
  (`service.go:379-386`, mirrored for teams).
- **Missed months.** `PeriodsToClose` (`ledger.go:127-137`) replays each month in order; for teams each month
  expires and refills.
- **Two callers.** The collector (`internal/collector/collector.go:273`) and now `EnsureRolledOver` can both
  call `RolloverDue`. A `rolloverMu` mutex in `ledger.Service` serialises them in-process, and each period's
  transaction re-reads `LatestOpenedPeriod` first and skips the period when it is already ≥ `next`. That
  keeps `period.closed` from being emitted twice.
- **The event count.** `n` counts the people for whom the transaction wrote at least one row (own or team),
  instead of every role holder. A period that writes nothing is still "not closed" (as today); a population of
  manager-only users with amount 0 therefore does not emit `period.closed` every poll. On v1.6.1 data every
  role holder appears to get an allowance row, so `n` is unchanged there (inference; the S4 rollover
  comparison checks it).

### 4.5 Inline rollover on team actions (R8, O6)

`EnsureRolledOver(ctx)`: read `LatestOpenedPeriod`; when it is non-empty and older than P, call
`RolloverDue`. One indexed query on other days. Called by:
- the four team-write methods of 3.3, before their transaction;
- `GET /api/v1/team` and `GET /api/v1/admin/teams`, before reading, so the pages do not show zeros after
  midnight;
- `PUT …/roles` before its transaction when the set loses `manager` (T6 expiry must hit the right month).

So from 00:00 on the 1st, a manager's Assign or Take back, and My team, see the new month at once. The
`rollover_pending` field of revision 2 is dropped. Own-token pages (`/me`) keep today's behaviour until the
next poll.

### 4.6 Monthly amounts and the first credit (T2, T6, R5, O3)

**First credit.** `SetMonthlyTokens(admin, M, amount)` runs in one tx after `EnsureRolledOver`:
1. M must hold `manager` (else `ErrNotAManager`).
2. Upsert `manager_monthly_tokens` (`amount_mt`, `updated_by`, `updated_at`).
3. Credit now when `amount > 0` and **`creditsNow(M, P)`** holds:

```sql
-- creditsNow: no monthly row for M in P since M last became a manager.
-- A role-removal expiry (T6) is the only expiry ever written in the current
-- period (month-end expiries are written in the closing period), so "since
-- the latest expiry in P" is "since they last became a manager".
SELECT NOT EXISTS (
  SELECT 1 FROM team_token_ledger m
  WHERE m.manager_id = ?1 AND m.period = ?2 AND m.type = 'monthly'
    AND m.id > COALESCE((SELECT MAX(e.id) FROM team_token_ledger e
                         WHERE e.manager_id = ?1 AND e.period = ?2 AND e.type = 'expiry'), 0));
```

   The credit is a `monthly` row in P with the admin as actor ("first amount, set by Riley Admin"). Tested on
   scratch (`../07-backend-rev3/scratch/o3.sql`): never a manager → true; after a first credit → false; after
   a T6 expiry → true; after the re-made manager's credit → false, with 300 left.
4. A fresh install whose first manager is set before any allowance has `LatestOpenedPeriod = ""`; this is
   treated as "not pending", as `service.go:332` does (R8), and the credit opens P.
5. Audit `team.monthly_tokens` {before, after, credited_now}.

**T6, Manager role removed (no direct reports).** In the roles transaction, `ExpireTeamTx` writes `expiry`
for what is left in P (reason "manager role removed") and **deletes** the `manager_monthly_tokens` row. The
audit `user.roles` after-value carries `team_tokens_expired` and the old amount. Re-granting the role starts
from "never set".

**What the API derives** (no extra state):
- `monthly_set` = a `manager_monthly_tokens` row exists.
- `monthly_next_tokens` = the stored amount (0 when not set): what the next month starts with.
- `monthly_tokens` = this month's `monthly` sum (0 when none).
- `credits_now_if_saved` = `creditsNow(M, P)`: saving an amount > 0 now credits it at once. The UI picks the
  §5.6 live line from it.

---

## 5. Take-back rules (B1–B7)

### 5.1 Definitions (milli-tokens, period P, evaluated inside the write transaction)

- `bal(U)` = U's `ledger` sum in P (= `users.balance_mt`).
- `left(N)` = N's `team_token_ledger` sum in P.
- `net(M, U, kind)` = Σ `transfers.amount_mt` (P, manager M, member U, kind, `assignment`) minus the same for
  `takeback`.
- `mode` ∈ {`assigned_only` (value 1, default, B3), `anything_left` (value 2)}.

Preconditions: U ∈ team(M); U ≠ M; caller holds `manager`; U holds a role that has that kind (H5); reason
non-empty (B7).

| Kind | `assigned_only` | `anything_left` |
|---|---|---|
| own (B1, B2, B4, B5) | `max(0, min(net(M,U,own), bal(U)))` | `max(0, bal(U))` |
| team (B6 revised) | `max(0, min(net(M,N,team), left(N)))` | **same** |

- **Own, value 1, is B4.** The member's allowance counts as spent first, so what remains of M's assignment is
  the balance left, capped by M's net assignment.
- **Team, both values, is B6 revised.** A sub-manager's monthly team tokens and admin grants are never
  reachable; of what M put in, only the part N has not assigned on can come back.
- **`max(0, …)`** covers a negative balance and a negative `net` (possible after the setting moves from value
  2 to value 1 mid-month).
- **Only P is reached** (B5). Taken-back tokens go to the taker's team tokens (B5).

**Reason code when the maximum is 0** (UX §4.2). The first rule that matches wins:

| Kind, mode | Code | Condition |
|---|---|---|
| own, value 2 | `no_balance` | `bal(U) ≤ 0` |
| own, value 1 | `never_assigned` | no `assignment` from M to U (own) in P |
| own, value 1 | `already_taken_back` | `net(M,U,own) ≤ 0` |
| own, value 1 | `assigned_spent` | `net > 0` and `bal(U) ≤ 0` |
| team, any | `team_tokens_not_from_you` | `net(M,N,team) ≤ 0` or `left(N) ≤ 0` |

### 5.2 Worked examples

Allowance 300. Whole tokens shown; storage is milli-tokens.

**E1. The owner's example, value 1.** Carla assigns 50 to Sam, who has spent nothing: `bal = 350`, `net =
50`, `max = 50`. Carla takes back 50 with the reason "rebalancing": Sam has 300, Carla's team tokens rise by
50, and the next maximum is 0 (`already_taken_back`).

**E2. Allowance spent first.** As E1, but Sam has spent 320: `bal = 30`. Value 1: `min(50, 30) = 30`. Value
2: 30.

**E3. Negative balance.** Priya received 80 from Carla and is at `bal = −12`. Value 1: 0, `assigned_spent`.
Value 2: 0, `no_balance`. This is the UX wireframe case (§3.4).

**E4. A hold burning during the request.** Priya burns 6 tokens/h. Carla opened the dialog when `max = 80.0`
(value 1, `net = 100`). A poll debits 0.5 before Carla submits 80. The take-back transaction gets the lock
after the poll's commit (`store.go:125`), reads `max = 79.5`, and answers 409 `exceeds_max` with
`details.max_tokens: 79.5`. Had the poll committed second, the take-back takes 80 and the poll leaves
`bal = −0.5`. Either order gives a correct ledger. Taking her to 0 emits `balance.overdrawn`; her hold keeps
charging (LED-6); the UI warned beforehand (UX §4.2 item 6).

**E5. Two managers in one chain (Carla → Ana → Priya).** Carla assigned 50 and Ana 30 to Priya, who has
spent 310: `bal = 70`. Value 1: Carla's maximum 50, Ana's 30; if Carla takes 50 first, Ana's becomes 20.
First request served first. Had Carla assigned nothing, her maximum is 0 (`never_assigned`, B5). Value 2:
both maximums are 70.

**E6. Team tokens, B6 revised.** Ana's monthly team tokens are 500; Carla assigned 200 into them; an admin
granted Ana 100; Ana assigned 600 on: `left(Ana) = 200`. Both values: Carla's maximum is `min(200, 200) =
200`. If Ana assigns 150 more, Carla's maximum is 50. Carla never reaches Ana's monthly 500 or the grant.

**E7. Month boundary.** On Nov 30 Carla assigned 50 to Sam, who closes November at 120. The December
rollover writes Sam's `expiry −120` (Nov) and `allowance +300` (Dec), and expires and refills Carla's team
tokens. On Dec 1, value 1: `net(Dec) = 0`, maximum 0 (`never_assigned`); value 2: 300. At 00:05 on Dec 1,
before the collector's next poll, Carla's take-back first runs the rollover inline (4.5), so it sees the same
figures as later that day.

**E8. Setting switched mid-month.** Under value 2, Carla takes 100 from Sam after assigning him 20 (`net =
−80`). The admin switches to value 1. Carla's own-token maximum is now 0 (`already_taken_back`). A dialog
opened before the switch sends `seen_mode: "anything_left"` and gets 409 `setting_changed` with the new
maximum and reason code. A team-kind take-back is never refused with `setting_changed` (R9).

### 5.3 Tests

`TakeBackMax` and `TakeBackReason` are table-tested with E1–E8. A service test replays E4 with a real
collector debit in a parallel goroutine. A property test runs random Assign, Take back, grant, monthly and
rollover sequences and asserts I7, I8 and I11 after each step.

---

## 6. Permissions and hierarchy

### 6.1 Team queries, cycles and depth

Down (team(M) for views):

```sql
WITH RECURSIVE team (user_id, manager_id, depth) AS (
    SELECT user_id, manager_id, 1 FROM reporting_lines WHERE manager_id = ?1
    UNION ALL
    SELECT r.user_id, r.manager_id, t.depth + 1
    FROM reporting_lines r JOIN team t ON r.manager_id = t.user_id
    WHERE t.depth < 64
)
SELECT user_id, manager_id, depth FROM team;
```

Up (membership of one target for every write; also the cycle check):

```sql
WITH RECURSIVE up (id, depth) AS (
    SELECT manager_id, 1 FROM reporting_lines WHERE user_id = ?1          -- ?1 = target
    UNION ALL
    SELECT r.manager_id, u.depth + 1 FROM reporting_lines r JOIN up u ON r.user_id = u.id
    WHERE u.depth < 64
)
SELECT EXISTS (SELECT 1 FROM up WHERE id = ?2);                           -- ?2 = manager
```

- **Cycle check** for "X reports to Y": refuse if X = Y or `up(Y)` contains X → `ErrHierarchyCycle`.
- **Depth cap (R7).** Placing X under Y makes chains of length `len(up(Y)) + 1 + height(X)`, where
  `height(X)` is the deepest `depth` of the down walk from X (0 for no reports). Refuse when that exceeds 63
  (`ErrHierarchyTooDeep`). No chain ever reaches the walks' cap of 64, so membership and cycle checks are
  exact. A test builds a chain of 63, refuses the 64th, and inserts a cycle directly to show the walks still
  terminate.
- **Cost.** The up walk is O(depth) on the primary key; the down walk uses `reporting_lines_manager`.
- **Admin Teams view.** The whole forest is one plain `SELECT` of `reporting_lines`; the tree is assembled
  in Go.

### 6.2 Access level `manager` and per-route rules

- **The level.** `AccessManager = "manager"` (`internal/api/routes.go:12-19`; `x-roles` in
  `api/openapi.yaml:25-27`): active, at least one role, and the `manager` role. Otherwise 403 `forbidden`,
  and 401 / 403 `no_role` as today. A new case in `guard` (`internal/api/api.go:165-181`) calls a new
  `ManagerRoute` next to `RoleRoute` / `AdminRoute` (`internal/auth/middleware.go:144,150`).
- **Admins** do not pass this level unless they hold `manager`; their views of teams are admin routes.

| Route | Rule |
|---|---|
| `GET /team`, `GET /team/ledger` | The caller's own team and team tokens only; no parameter names another manager. |
| `POST /team/assignments`, `/team/takebacks` | Target in team(caller), else 404 `not_found` (does not reveal whether the user exists). Self → 400. No admin override: D1 gives admins grants, amounts and the hierarchy, not a manager's team tokens. |
| `GET /admin/teams`, `/admin/teams/{id}/ledger`, the admin writes | `admin`, as today (`middleware.go:71-85`) |
| `GET /me` | unchanged access (`role`); new fields describe only the caller |

A manager can never read anyone outside their team (V3): every team query is rooted at the caller.

### 6.3 Acquire (R2)

- New `holds.AcquireRoleBlock(roles []string) string` returns `no_acquire_role` for a non-acquirer, else "".
  `holds.Service.Acquire` (`internal/holds/holds.go:182`) calls it after loading the user and refuses with
  403 `forbidden`, "Your roles do not include acquiring setups.". `AcquireBlock`'s signature
  (`holds.go:264`) is unchanged, so its callers (`internal/api/handlers_user.go:112,179`) still compile after
  S1 (R4).
- `GET /me` (S2) calls `AcquireRoleBlock` after the local-admin case and before `AcquireBlock`, so
  `can_acquire` and Acquire cannot disagree (UI-1). The v1.6.1 Setups page disables Acquire from
  `can_acquire` with its default wording (`ui/src/pages/setups/index.tsx:44-55`).
- **One definition** of acquirer, `store.IsAcquirer(roles)` (developer or admin), used by holds, rollover,
  first allowance, the views and SQL (`role IN ('developer','admin')`).

### 6.4 Role-change guards (`setUserRoles`, `internal/api/handlers_admin.go:147-189`)

`normaliseRoles` (`handlers_admin.go:367-382`) accepts `manager`; its message lists three roles. Inside the
existing transaction, after the admin guards (`:159-171`), in this order:
1. **H4.** `manager` removed while the user has direct reports → 409 `has_team_members`,
   `details.direct_report_count`.
2. **T7 and the hold guard.** Acquire capability removed (had developer or admin, will have neither) while
   the user holds a setup → 409 `has_active_hold`, naming the setup. Today only an empty set is guarded
   (`:172-180`).
3. **T6.** `manager` removed with no direct reports → `ExpireTeamTx` (4.6).
4. **`manager` added.** Nothing is credited (T2).

The UX's confirmations (T6, T7) read their figures from `GET /admin/users` (7.3). No dry-run route.

### 6.5 Hierarchy writes (admin)

- **Precondition (R3).** Every Move, Remove and Add people request states, per person, the manager the
  dialog showed (`expected_manager_id`, a user id or null for "no manager"). Inside the transaction, a
  mismatch with the stored line → 409 `conflict`, `field` naming the entry, `details.current_manager_id`.
  Nothing is written. Both routes are new, so the field is required; there is no old client.
- **Add people (R13).** All or nothing. The ids are checked one by one in request order, each against the
  lines already written in the same transaction: precondition, I6 (active, a role, not the local admin),
  the cycle check, the depth cap. The target manager's own id is refused as a cycle. A person who already
  reports to this manager with a matching precondition is a no-op.
- **Move / Remove.** `PUT /admin/users/{id}/manager {manager_id|null, expected_manager_id}`: the same checks;
  `manager_id` null deletes the line. Unchanged → 200 with no audit row.
- **Audit** `user.manager` per changed person {before, after}.

### 6.6 Lifecycle

- **Reject.** Only pending users can be rejected, and pending users cannot be placed (I6).
- **Delete.** None exists; the foreign keys make any future delete fail while history references the user.
- **All roles removed from a member (H5).** Allowed as today. The line stays; the member appears with
  `roles: []` and `has_no_role: true`; Assign and Take back are refused (`kind_unavailable`); an admin can
  remove them from the team.
- **Move.** Earlier transfers keep their `manager_id`. The old manager can no longer reach the person. Under
  value 1 the new manager can take back only what they assigned themselves.

---

## 7. API

All additive: nothing removed, renamed or retyped.

### 7.1 Errors

The `Error` object (`api/openapi.yaml:1737-1751`) gains an optional `details` object whose keys depend on
the code (below); `field` is also used by `conflict`. New `ErrorCode` values with `x-http-status`
(`api/openapi.yaml:1686-1736`; `internal/api/apierr`):

| Code | HTTP | `details` | When |
|---|---|---|---|
| `team_tokens_insufficient` | 409 | `team_tokens_left` | Assign > left; negative team grant > left |
| `exceeds_max` | 409 | `max_tokens`, `mode` | Take back > maximum |
| `nothing_to_take_back` | 409 | `reason_code`, `mode` | maximum is 0 |
| `setting_changed` | 409 | `max_tokens`, `mode`, `reason_code` | own-kind take-back with a `seen_mode` that differs |
| `kind_unavailable` | 409 | — | the target has no role that has this kind |
| `has_team_members` | 409 | `direct_report_count` | H4 |
| `hierarchy_cycle` | 409 | `user_id`, `manager_id` | add, move |
| `hierarchy_too_deep` | 409 | `max_depth` (63) | add, move (R7) |
| `not_a_manager` | 409 | — | the named manager lacks the role |
| `no_own_tokens` | 409 | — | own-token grant or reset to a non-acquirer (`eligible`, `internal/ledger/service.go:222-238`) |

Existing `conflict` (409) is reused for the hierarchy preconditions (6.5) with `details.current_manager_id`.

### 7.2 Manager routes (`x-roles: manager`)

Shared objects:

```
TeamTokens = {                         // parts add up to left_tokens (UX §3.1)
  left_tokens, monthly_set, monthly_next_tokens, refill_at,
  parts: { monthly_tokens, granted_tokens,
           assigned_to_owner_tokens, taken_back_from_owner_tokens,     // by managers above
           assigned_by_owner_tokens, taken_back_by_owner_tokens,       // by the owner
           expired_tokens } }

Burning = existing schema (setup name, tokens_per_hour, ...)
TakeBack = { max_tokens: number|null, reason_code: string|null }  // null max = kind not applicable

TeamMember = {
  id, display_name, email, manager_id, depth, roles[], has_own_tokens, is_manager, has_no_role,
  tokens_left: number|null, overdrawn,
  burn_per_hour_tokens, burning: Burning[],
  projection: date|not_this_month|not_burning, projected_runout_at,
  days: { debited_tokens[] /* aligned with response.dates */, average_tokens,
          highest: {date, tokens}|null, total_tokens },
  team: null | { left_tokens, monthly_set, monthly_tokens, monthly_next_tokens, direct_report_count,
                 member_count, you_assigned_net_tokens },
  this_month: { allowance_tokens, granted_tokens,
                assigned_to_them: [{actor_id, display_name, tokens}],
                taken_back_from_them: [{actor_id, display_name, tokens}],
                you_assigned_tokens, you_took_back_tokens },
  take_back: { own: TakeBack, team: TakeBack } }

Transfer = { id, direction: assignment|takeback, kind: own|team, user_id, amount_tokens, reason, created_at }
```

| Method path | Serves (UX) | Request | 2xx |
|---|---|---|---|
| `GET /api/v1/team` | My team page, cards, table and views, day strips, Person details, Assign and Take back context (§3, §4) | — | 200 `{period, period_ends_at, dates[], take_back_mode, viewer: {manager: {id, display_name}\|null, has_own_tokens}, team_tokens: TeamTokens, cards: {burn_per_hour_tokens, people_holding, setups_held, member_count, direct_report_count, sub_teams: [{id, display_name, member_count}]}, members: TeamMember[]}`. Members in "By manager" order (direct reports who are managers first, then others, each by display name ignoring case). |
| `GET /api/v1/team/ledger?period=&rollup=day&limit=&cursor=` | Team tokens ledger (§3.6) | as `/me/ledger` (`handlers_user.go:277-309`) | 200 `{period, available_periods[], entries: [TeamLedgerEntry], next_cursor}`, newest first |
| `POST /api/v1/team/assignments` (CSRF) | Assign (§4.1) | `{user_id, kind: own\|team, amount_tokens > 0, reason?}` | 201 `{transfer: Transfer}` |
| `POST /api/v1/team/takebacks` (CSRF) | Take back (§4.2) | `{user_id, kind, amount_tokens > 0, reason, seen_mode?}` | 201 `{transfer: Transfer}` |

- **TeamLedgerEntry.** `{id, created_at, period, type: monthly|grant|assignment|takeback|expiry,
  amount_tokens, balance_after_tokens, counterpart: {id, display_name}|null, kind: own|team|null, actor_name,
  reason, first_amount: bool, entry_count}`. `rollup=day` merges entries of the same type, counterpart and
  local day.
- **Reasons** are trimmed, at most 500 characters, optional on assignments (A3), required on take-backs (400
  `validation`, field `reason`).
- **Errors on both writes:** 400 `validation` (field named; self); 403 `forbidden` (no longer a manager); 404
  `not_found` (not in the team); 409 `team_tokens_insufficient`, `kind_unavailable`, `exceeds_max`,
  `nothing_to_take_back`, `setting_changed`.
- The POST responses carry only the transfer: the UX refetches `/team` after every write (R13, unused
  surface).

**No N+1.** `GET /team` calls `EnsureRolledOver` (4.5), then runs a constant number of statements however
big the team is, outside a transaction. Figures may come from slightly different instants; that is display
only, because every write re-checks. It must not be wrapped in `Store.Tx`: `_txlock=immediate` would take the
write lock and serialise the page with the collector (R13). Statements:
1. The down query joined to `users` (names, emails).
2. Roles of those users.
3. The admin snapshot (setups, active holds, last samples, multiplier) via `loadAdminState(ctx,
   noLedgerStats, "")` (`internal/api/admin_views.go:56-121`).
4. Per-member own-token sums in P by type, grouped.
5. 24-hour debits per member, grouped (`SumDebitsSince` made grouped, `internal/store/usage.go:84-91`).
6. Per-day debits: Go computes the local day starts of P (at most 31 instants); one statement
   `WITH days(d, s, e) AS (VALUES …) SELECT l.user_id, days.d, -SUM(l.amount_mt) FROM ledger l JOIN days ON
   l.created_at >= days.s AND l.created_at < days.e WHERE l.period = ? AND l.type = 'debit' AND l.user_id IN
   (<team>) GROUP BY 1, 2`. Exact for any zone offset.
7. Team-ledger sums per (manager, type) in P for the viewer and every manager in the team.
8. `manager_monthly_tokens` for those managers.
9. Transfers in P where the member is in the team, grouped by (user, manager, kind, direction): `net`, the
   per-actor split, the take-back maximums and codes.
10. The take-back setting.

A test asserts this with `Store.StatementCount` (`internal/store/store.go:98-101`) at 3 and 60 members.
Projection uses `metering.ProjectedRunOut`, factored out of `getMe` (`handlers_user.go:181-187`); burn reuses
`userView`'s loop (`admin_views.go:225-236`).

### 7.3 Admin routes (`x-roles: admin`)

| Method path | Serves (UX) | Request | 2xx | Errors | Audit |
|---|---|---|---|---|---|
| `GET /api/v1/admin/teams` | Teams page, cards, tree, Not in a team, Manager details (§5.2, §5.7) | — | 200 `{period, period_ends_at, cards: {managers, managers_with_members, monthly_this_month_tokens, monthly_next_month_tokens, not_in_team}, people: [{id, display_name, email, roles[], manager_id, has_no_role, tokens_left\|null, overdrawn, team: null\|AdminTeam}], not_in_team: [{id, display_name, email, roles[]}]}`; `people` = every manager and everyone with a manager | — | — |
| `GET /api/v1/admin/teams/{id}/ledger` | Manager details ledger (§5.7) | as `/team/ledger` | 200 same shape | 404 | — |
| `POST /api/v1/admin/teams/{id}/members` (CSRF) | Add people, Add to a team (§5.3) | `{people: [{user_id, expected_manager_id: int\|null}] (1..200)}`, all or nothing; may move people from other teams | 200 `{added, moved}` | 404; 409 `not_a_manager`, `hierarchy_cycle`, `hierarchy_too_deep`, `conflict` (`field` `people[i].expected_manager_id` stale, or `people[i].user_id` no role / not active / local admin) | `user.manager` per changed person |
| `PUT /api/v1/admin/users/{id}/manager` (CSRF) | Move, Remove from team (§5.4, §5.5) | `{manager_id: int\|null, expected_manager_id: int\|null}` | 200 `AdminUser` | 400 (self), 404, 409 `local_admin_protected`, `not_a_manager`, `hierarchy_cycle`, `hierarchy_too_deep`, `conflict` (field `expected_manager_id`) | `user.manager`; nothing when unchanged |
| `PUT /api/v1/admin/teams/{id}/monthly-tokens` (CSRF) | Monthly team tokens (§5.6) | `{amount_tokens >= 0}` | 200 `{credited_now_tokens, applies_from: date-time\|null, monthly_set: true, monthly_tokens, monthly_next_tokens}` | 400, 404, 409 `not_a_manager` | `team.monthly_tokens` {before, after, credited_now} |

`AdminTeam = {team_tokens: TeamTokens, monthly_set, monthly_tokens, monthly_next_tokens,
credits_now_if_saved, direct_report_count, member_count}`.

**Changed admin routes.**
- **`POST /api/v1/admin/users/{id}/grants`** (T5) gains an optional `kind: own|team`; absent means `own`,
  exactly as today. `team`: the target holds `manager`, the reason is required, a negative amount is capped
  (409 `team_tokens_insufficient`); the response's `entry` comes from the team ledger, plus `kind`. `own` to
  a non-acquirer: 409 `no_own_tokens`.
- **`POST …/reset`**: own tokens only; 409 `no_own_tokens` for a non-acquirer.
- **`PUT /api/v1/admin/users/{id}/roles`**: accepts `manager`, with the guards of 6.4. No new request field.
- **`GET/PUT /api/v1/admin/settings`**: the `settings` object gains `manager_take_back`, enum
  `[assigned_only, anything_left]`, default `assigned_only`. The handler composes it from
  `settings.LoadManagers` next to `Settings` (`internal/api/handlers_admin.go:840-850`). Optional on PUT: an
  absent key keeps the stored value, as `reported_weights` does (`handlers_admin.go:855-860`; D1). One
  `settings.update` audit entry covers both groups.
- **Pre-approvals** (`internal/api/preapproval.go:113-122`) and the pre-approved users file
  (`internal/app/preapproved.go:163-167`) accept `manager` through `normaliseRoles`.

### 7.4 Changed reads

**`GET /api/v1/me`** (`meJSON`, `handlers_user.go:57-77`) gains:
- **`has_own_tokens`.** False for the local admin and for non-acquirers, whose `balance_tokens` is null and
  `allowance_tokens` 0. The branch comes before the allowance fallback at `handlers_user.go:134-136`, which
  would otherwise report the default allowance (R10). The v1.6.1 page already hides its cards on a null
  balance (`ui/src/pages/usage/index.tsx:156`).
- **`assigned_to_you_tokens`, `taken_back_from_you_tokens`**: sums in P.
- **`manager`**: `{id, display_name}` or null.
- **`team_tokens`**: `{left_tokens}` or null (the top bar's second figure).
- **`latest_takeback`**: `{actor_name, actor_relation, amount_tokens, at, reason}` or null; the newest
  take-back from the caller in P when less than 7 days old (V5). The window is the API's (UI-1).
- **`manager_can_take_back_allowance`**: true when the mode is `anything_left` and the caller has a manager.
- **`cannot_acquire_reason`** gains `no_acquire_role` (6.3).

**`GET /api/v1/me/ledger`**: entries may be `assignment` / `takeback`; new field `actor_relation`:
`direct_manager` | `managers_manager` | `higher` | null, computed against the current lines.

**`GET /api/v1/session`**: no new field (the schema is closed, `api/openapi.yaml:1865`); `roles` may contain
`manager`.

**`AdminUser`** (`admin_views.go:175-195`, every route that returns it) gains `has_own_tokens`, `manager`
(`{id, display_name}` or null) and `team` (null or `AdminTeam` without `team_tokens.parts`, plus
`left_tokens`). `balance_tokens` is null and `overdrawn` false when `has_own_tokens` is false. Two grouped
statements are added. The UI's Add people checklist walks ancestors client-side from `manager` over the
unpaged `/admin/users` (`api/openapi.yaml:688`).

### 7.5 UX → API table

| Screen or action (UX section) | Endpoint | Fields |
|---|---|---|
| Top bar balance, nav, landing (§2) | `/session`, `/me` | `roles`; `balance_tokens`, `has_own_tokens`, `team_tokens.left_tokens` |
| `/usage` for manager-only (§2.2) | `/me` | `has_own_tokens: false` |
| My usage "Your manager is" (§6.1) | `/me` | `manager.display_name` |
| My usage Tokens left sub-line (§6.1) | `/me` | `allowance_tokens`, `granted_tokens`, `assigned_to_you_tokens`, `taken_back_from_you_tokens`, `carryover_tokens` |
| Value-2 line (§6.1) | `/me` | `manager_can_take_back_allowance` |
| Take-back notice (§6.1, V5) | `/me` | `latest_takeback` |
| My usage ledger rows (§6.2) | `/me/ledger` | `type`, `actor_name`, `actor_relation`, `reason` |
| Setups for manager-only (§7); out of tokens + manager (§6.4) | `/session`, `/me` | `roles`; `can_acquire`, `cannot_acquire_reason`, `manager` |
| My team title, notes (§3.1) | `/team` | `viewer.manager`, `viewer.has_own_tokens`, `team_tokens.monthly_next_tokens`, `refill_at` |
| Team tokens left card (§3.1) | `/team` | `team_tokens.left_tokens`, `team_tokens.parts.*` |
| Team burning now, Team members cards (§3.1) | `/team` | `cards.*` |
| Table, four views, search, expansion (§3.2) | `/team` | `members[]` |
| Tokens left, Burning now, Projected run-out columns | `/team` | `tokens_left`, `overdrawn`, `team.left_tokens`, `burn_per_hour_tokens`, `burning[]`, `projection`, `projected_runout_at` |
| Tokens per day strip (§3.3) | `/team` | `dates[]`, `days.*` |
| Assign disabled when 0 left; refill date (§3.2) | `/team` | `team_tokens.left_tokens`, `monthly_next_tokens`, `refill_at` |
| "Not set yet" state (§3.7) | `/team` | `team_tokens.monthly_set` |
| Person details (§3.5) | `/team` | `email`, `this_month.*`, `days.*`, `team.*`, `take_back.*`, `manager_id` |
| Assign dialog (§4.1) | `/team`; `POST /team/assignments` | `tokens_left`, `team.left_tokens`, `team_tokens.left_tokens`; errors in 7.2 |
| Take back dialog (§4.2) | `/team`; `POST /team/takebacks` | `take_back.{own,team}.*`, `take_back_mode`; `seen_mode` (own only); errors in 7.2 |
| Amber warning (§4.2 item 6) | `/me`, `/team` | `/me.enforcement` (`handlers_user.go:71`), `burning[]`, `tokens_left` |
| Team tokens ledger (§3.6) | `GET /team/ledger` | `TeamLedgerEntry` |
| Users: Manager checkbox, guards, confirmations (§5.1) | `PUT …/roles`; `/admin/users` | `has_team_members`, `has_active_hold`; `team.left_tokens`, `balance_tokens` |
| Users Team column (§5.1) | `/admin/users` | `manager`, `team.direct_report_count`, `team.monthly_set`, `team.monthly_next_tokens` |
| Grant panel own or team (§5.1, T5) | `POST …/grants`; `/admin/users` | `kind`; `team.left_tokens`, `team.monthly_tokens` |
| Pre-approved users (§5.1) | existing pre-approval routes | `roles` with `manager` |
| Teams page and cards (§5.2) | `GET /admin/teams` | `cards.*`, `people[]`, `not_in_team[]` |
| Add people, Add to a team (§5.3) | `POST /admin/teams/{id}/members`; `/admin/users` for the checklist | `people[].expected_manager_id`; `manager` per user |
| Move, Remove from team (§5.4, §5.5) | `PUT /admin/users/{id}/manager` | `manager_id`, `expected_manager_id`; `conflict` |
| Monthly team tokens (§5.6) | `PUT /admin/teams/{id}/monthly-tokens`; `/admin/teams` | `monthly_set`, `credits_now_if_saved`, `monthly_tokens`, `monthly_next_tokens`; response `credited_now_tokens`, `applies_from` |
| Manager details (§5.7) | `/admin/teams`; `/admin/teams/{id}/ledger` | `people[].team`, `manager_id` |
| Settings Managers card (§5.8) | `/admin/settings` | `manager_take_back` |
| Audit log (§5.9) | `/admin/audit` (unchanged) | actions in section 8 |

### 7.6 Keeping `api/openapi.yaml` and the contract tests in step

- **Routes.** The route table (`internal/api/routes.go:43-98`) and the YAML gain the 9 routes together.
  `TestUI2_ContractRoutesMatch` (`internal/api/contract_test.go:172-213`) fails on any `x-roles` or `x-csrf`
  mismatch; `TestUI2_ContractResponsesMatchSchemas` (`:547`) gets a probe for every new route and error.
- **YAML header.** The `x-roles` list (`api/openapi.yaml:25-27`) gains `manager`.
- **Request schemas.** `GrantRequest` (closed, `api/openapi.yaml:2496`; unknown fields are rejected,
  `internal/api/helpers.go:57`) gains the optional `kind`. `SetRolesRequest` is unchanged apart from the
  `Role` enum.
- **Operation ids**: `getTeam`, `listTeamLedger`, `createTeamAssignment`, `createTeamTakeback`,
  `listAdminTeams`, `listAdminTeamLedger`, `addTeamMembers`, `setUserManager`, `setTeamMonthlyTokens`.
- **UI types.** `ui/src/api/schema.gen.ts` is regenerated in the same task, or `//ui:api_schema_drift_test`
  (`ui/BUILD.bazel:114`) fails.

---

## 8. Outside clients

| Surface | Effect | Handling |
|---|---|---|
| Webhook and hook events | `user.roles` may contain `"manager"` (`internal/ledger/service.go:156-158`; `docs/integrating.md:564`). No new event types (V5). An own take-back emits `balance.low` / `balance.overdrawn` like a grant. `period.closed.users` may count manager-only users (4.4). | `docs/integrating.md` and the release notes say consumers must tolerate a new role value. The comment in `pkg/hourglass/types.go:77` gains `"manager"`; no type change. |
| Integration API | None: it exposes no roles or balances (`docs/integrating.md:631`). | — |
| Pre-approvals | `manager` accepted in `roles_json` and the users file. | A v1.6.1 binary appears to refuse a file entry with `manager` at start (`internal/app/preapproved.go:165`): rollback notes (9.4). |
| Audit vocabulary (`handlers_admin.go:35-44`, `internal/api/admin_common.go:23-29`) | New actions `user.manager`, `team.monthly_tokens`, `team.assignment`, `team.takeback`; `ledger.grant` gains `kind`; `user.roles` may carry `team_tokens_expired`. A manager can appear as an actor. | The existing exact-name filter works (UX §5.9). |
| Closed enums and schemas | `Role`, `LedgerEntryType` (`api/openapi.yaml:2019-2021`), `ErrorCode`, `cannot_acquire_reason` gain values; `Settings` (`:2582`) and `Error` gain optional properties. | Only the UI is known to use the cookie API (inference). The release notes list every new value. `TestUPG3` checks only that nothing is removed (`internal/api/upgrade_compat_test.go:339-353`). |

---

## 9. Upgrade plan and tests

### 9.1 v1.6.1 fixture (UPG-4)

`testdata/upgrade-v1.6.1/` is recorded by orchestrator task 08 (running, outside S1–S8) from a worktree at tag
`v1.6.1` (`91982db`), schema version 8, following the convention of `testdata/upgrade-v1.1.0/`. Its contents:
- **Users:** the local admin; developers; one developer + admin; one admin-only user; an active user with no
  role; a pending user; a rejected user; one used and one unused pre-approval.
- **Settings:** non-default `default_allowance`, `enforcement` on, `reported_weights` set.
- **Ledger:** two closed months (an expiry and a carryover), allowances, a positive and a negative grant, a
  reset, raw debits and compacted roll-ups (so `sqlite_sequence` for `ledger` is above deleted ids).
- **Holds:** active, pending release and released; service accounts; audit rows.
- **`responses.json`** for the routes existing clients use; **`openapi.yaml`** from
  `git show v1.6.1:api/openapi.yaml`; where the convention allows, **`rollover.json`** (the rows v1.6.1's
  `RolloverDue` writes into the next month, on a copy). If task 08 records no `rollover.json`, S4 records
  the expectation by running the v1.6.1 rollover rules in the test on a copy before migrating; the README of
  the fixture says which.

### 9.2 What "nothing changes for existing users" is asserted on (S4)

Tests `TestUPG4_*` in `internal/app/upgrade_v161_test.go` and `internal/api/upgrade_v161_compat_test.go`:
1. **Rows.** After `store.Open` on a copy, every pre-existing table equals the fixture row by row; the
   ledger is identical apart from `transfer_id` being NULL; new tables are empty; `seq` for `ledger` is
   unchanged; the index and trigger SQL of `ledger` and `user_roles` equals that of the fixture.
2. **Balances.** `RepairBalances` reports `Changed == 0`; every `SumLedger(P)` equals the fixture.
3. **Settings.** `GET /admin/settings` equals the recorded body plus only `manager_take_back:
   "assigned_only"`; no settings row is written.
4. **Responses.** Each recorded response is a subset of the new one; the only extra keys are on an allow-list
   in the test (the fields of 7.4).
5. **Rollover.** Moving the clock into the next month writes exactly the expected rows, no team-ledger row,
   and the same `period.closed` `users` count.
6. **Old UI writes.** The v1.6.1 settings body (fixed keys, `ui/src/pages/admin-settings/index.tsx:255`) gets
   200 and keeps the setting; a roles PUT of `["developer"]` behaves as recorded; grant without `kind`,
   reset, acquire and release behave as recorded.
7. **Old contract shape.** Every item of v1.6.1's `openapi.yaml` is still present (the
   `internal/api/upgrade_compat_test.go:335-353` pattern).
8. **Restart.** Opening the database again applies nothing.
9. **Failure leaves v1.6.1 able to start (R1).** A copy with a planted foreign-key violation in `ledger`
   (written with foreign keys off) fails `store.Open` with `migration 0009_manager_roles`, stays at schema
   version 8 with byte-identical `sqlite_master`, and opens with the v1.6.1 migration set (the
   `openAtVersion(…, 8)` helper, `internal/store/store_test.go:1024-1050`).
10. **Image level** (S8, not CI): run `ghcr.io/panset/hourglass:v1.6.1` on a volume, create data through its
    UI, start the new image on that volume, sign in as each user, check `/healthz`, My usage, Setups and
    Users; repeat for the split images; then start v1.6.1 on a copy whose upgrade was made to fail and
    confirm it starts.

### 9.3 Version skew in split deployments (U3)

**Old UI, new API** (recommended order: API first):
- Sign-in and session are unchanged.
- Ledger rows show "Assignment" / "Takeback" with "Ana Lead: reason" (`ui/src/pages/usage/index.tsx:36-51`).
- Acquire is disabled with the default wording for `no_acquire_role` (`ui/src/pages/setups/index.tsx:44-55`).
- My usage for manager-only users hides its cards on a null balance (`ui/src/pages/usage/index.tsx:156`); the
  top bar shows no balance (`ui/src/shell/TopBar.tsx:60`).
- Settings save omits `manager_take_back`, which is kept.
- Grant sends no `kind`, so it targets own tokens; the Grant button hides for manager-only users (null
  balance, `ui/src/pages/admin-users/index.tsx:304`).
- **Roles.** The v1.6.1 Users page keeps roles it does not show: each cell starts from `user.roles`
  (`ui/src/pages/admin-users/index.tsx:71`) and a checkbox only adds or removes its own role (`:27`). It
  cannot drop `manager` unless its data is stale, which the new UI shares. H4 refuses dropping `manager` from
  anyone with direct reports from every client; without reports the loss is T6, which is audited and undone
  with a team Grant. The release note says to finish upgrading both images before editing roles. The
  pre-approved list renders `manager` blank (`preapprovals.tsx:66`); same release note.

**New UI, old API.** The new UI treats `me.has_own_tokens === undefined` as an old API: it hides My team,
the Team column, the Manager checkbox, the Managers card and the Grant `kind` choice, never sends `kind` or
`manager_take_back`, and treats 404 from `/team*` and `/admin/teams*` as "not available". Sign-in and existing
pages use only old fields.

### 9.4 Rolling back the binary

- **Upgrade failed.** Nothing changed (2.1): start the old image.
- **Upgrade succeeded.** v1.6.1 refuses a database at version 9 (`internal/store/store.go:265-268`;
  `docs/deploying.md:664`). To go back: stop, restore the pre-upgrade backup, remove `manager` from the
  pre-approved users file, start the old image. Everything written since is lost. No down migration:
  reversing would mean deleting rows from append-only ledgers.

---

## 10. Local dummy organization (O4; committed under `deploy/dev-org/`)

### 10.1 What it is

Ten people plus one developer with no manager, all invented, with the UX's Northwind names where it has them:
- **Carla Senior**, manager only, no manager. Direct reports: **Ana Lead** (manager + developer), **Ben Lead**
  (manager only), **Dana Dev** (developer).
- Ana Lead's team: **Priya N.**, **Sam Lee**, **Tom K.** (developers).
- Ben Lead's team: three invented developers (S7 picks the names, e.g. **Lena Park**, **Omar Haddad**,
  **Rui Costa**).
- **Kai Morgan**, developer with no manager: the "Not in a team" row, and a check that no manager sees them.
- Monthly team tokens: Carla 800, Ana 500, Ben 300. A few assignments and one take-back so every ledger has
  rows, and three held setups so "Burning now" is non-empty.

### 10.2 Its own stack, its own port, its own realm (R6)

A standalone compose project, not an override of the e2e/dev stacks (an override cannot remove the `8080`
port mapping of `deploy/compose.bundled.yaml:34-35`):
- `deploy/dev-org/compose.yaml`, `name: hourglass-devorg`, with its own `data` volume. Services as the bundled
  stack (`hourglass:dev`, Keycloak `26.4.0`, `hourglass-vcsim:dev`, the two readiness probes), but:
  - Hourglass published on `127.0.0.1:18080:8080`; `HOURGLASS_OIDC_REDIRECT_URL:
    http://localhost:18080/auth/callback`;
  - Keycloak with `KC_HTTP_PORT: "18081"`, `KC_HOSTNAME: http://keycloak.localhost:18081`, published on
    `127.0.0.1:18081:18081`, network alias `keycloak.localhost`, realm file `./realm-northwind.json`;
  - `HOURGLASS_OIDC_ISSUER: http://keycloak.localhost:18081/realms/northwind`;
  - the simulator's control port not published.
- `deploy/dev-org/realm-northwind.json`: realm `northwind`, client `hourglass` with redirect
  `http://localhost:18080/auth/callback` only, and the 11 users with **fixed `id`s** (so `sub` is the same
  after every Keycloak restart; without a Keycloak volume the realm is re-imported on each start), emails
  `@northwind.example`, passwords `dev-only-<first name lower case>`. The e2e realm file is not touched.

### 10.3 The script and its target check

`deploy/dev-org/dev-org.sh up|seed|down|status`, bash + curl + jq, idempotent:
1. **Refuse anything but its own stack, before any request that writes.** The base URL is hard-coded to
   `http://localhost:18080` (no flag or variable overrides it). The script checks that
   `docker compose -p hourglass-devorg ps` lists a running `hourglass` service publishing 18080; that
   `http://keycloak.localhost:18081/realms/northwind/.well-known/openid-configuration` answers with that
   issuer; and, after the local admin signs in, that `GET /api/v1/admin/settings` reports
   `runtime.oidc_issuer` = `http://keycloak.localhost:18081/realms/northwind` (`internal/api/handlers_admin.go:819`).
   Any mismatch exits non-zero with a message and writes nothing. Port 8080 is never used.
2. Local admin first sign-in and password change with the compose file's dev value.
3. Pre-approve the 11 emails with their roles (`POST /api/v1/admin/preapprovals`), skipping existing ones.
4. Sign each user in once through the OIDC code flow with a curl cookie jar (Keycloak login form).
5. Build the lines (`POST /admin/teams/{id}/members` with `expected_manager_id`), set monthly team tokens,
   make the assignments and the take-back (only when Carla's team ledger has no assignment this month), and
   acquire three setups (as Priya, Sam and Dana) when they hold none.
6. Print a sign-in table (name, username, password, roles, manager).

`down` runs `docker compose -p hourglass-devorg down` (add `-v` to delete its data). Documented in
`deploy/README.md` ("Dummy organization"), with the ports table gaining 18080 and 18081. Not used by e2e or CI.

---

## 11. Rule → mechanism traceability

| Rule | Mechanism (section) |
|---|---|
| R1 | `manager` in the role set; migration 0009; `normaliseRoles` (2, 6.4) |
| R2 | `IsAcquirer`; `AcquireRoleBlock`; `no_acquire_role` (6.3) |
| T1 | separate team ledger (1.3); allowance only for acquirers (4.2); `has_own_tokens`, null balance (7.4) |
| T2 | `manager_monthly_tokens`; `SetMonthlyTokens`; first credit; derived fields (4.3, 4.6, 7.3) |
| T3 | team rollover; assigned tokens expire with own tokens (4.2, 4.3) |
| T4 | allowance unchanged for acquirers; transfers on top (4.2, 3.3) |
| T5 | `GrantTeam`; grants route `kind: team` (3.3, 7.3) |
| T6 | `ExpireTeamTx`; amount row deleted (4.6, 6.4) |
| T7 | hold guard; balance hidden, expires at month end; R11 difference stated (4.2, 6.4) |
| H1 | admin routes for teams (7.3) |
| H2 | I1–I6 (1.4) |
| H3 | recursive team query (6.1) |
| H4 | `has_team_members` (6.4) |
| H5 | line kept; `has_no_role`; `kind_unavailable` (6.6) |
| A1 | Assign to team(M) at any depth (3.3, 6.2) |
| A2 | `kind` rules; never self (3.3) |
| A3 | `team_tokens_insufficient`; optional reason (3.3, 7.2) |
| B1–B5 | formula, codes, examples (5) |
| B6 | team row of the formula, same in both modes; no `setting_changed` for team (5) |
| B7 | required reason: API, service, schema CHECK (3.3, 2) |
| V1, V2 | `GET /team` (7.2) |
| V3 | team-rooted queries, 404 outside; `/me.manager`; `actor_name`, `actor_relation` (6.2, 7.4) |
| V4 | landing from `roles` and `has_own_tokens` (7.4) |
| V5 | `/me.latest_takeback`; ledger rows; no new events (7.4, 8) |
| D1 | admin routes, settings key (7.3) |
| D2 | audit actions (3.3, 6.5, 7.3, 8) |
| U1 | one migration, rows kept, additive API, UPG-4 (2, 7, 9) |
| U2 | v1.6.1 fixture (9.1) |
| U3 | skew rules, feature detection (9.3) |

---

## 12. Build breakdown

### 12.1 Order and principles

S1 → S2 → (S3, S4, S5 in parallel) → S6 (after S3) → S7 (after S2) → S8 (after all). Each task leaves
`go build ./...`, `go vet ./...` and `./ci.sh` green on its own. Each task owns the `BUILD.bazel` of the
packages it adds files to (gazelle runs in `ci.sh` with `-mode=diff`). `docs/SPEC.md` is **not edited** by any
task: by the repo's convention it is a copy of an outside source, and spec changes are recorded as a decision
listing the edits the source needs (`docs/decisions.md:10` D2, `:48` D40, `:87` D79). The permission test
reads only the Unassigned, Developer and Admin cells of its roles table
(`internal/api/permissions_test.go:1143-1172`), so no test needs a SPEC edit.

**Shared files.** Two files have regions owned by two tasks, never edited concurrently (the later task starts
after the earlier one is done):

| File | First owner and region | Later owner |
|---|---|---|
| `ui/src/pages/admin-users/index.tsx`, `ui/src/pages/admin-users/preapprovals.tsx` | S2: only the `LABEL` map (`:17`, `:11`) gains `manager: "Manager"`, because the regenerated `Role` enum makes `Record<Role, string>` fail `tsc` without it | S3: the rest |
| `internal/api/BUILD.bazel` | S2: srcs for its new files | S4: only the `go_test` `srcs` line for `upgrade_v161_compat_test.go` and the `data` lines for `//:testdata/upgrade-v1.6.1/*` |

### 12.2 S1 — store, single migration, ledger, rollover, holds

- **Prerequisites:** this design.
- **Writes:**
  `internal/store/migrations/0009_manager_roles.sql` (verbatim from 2.2);
  `internal/store/{ledger.go,users.go,ledgersvc_queries.go,apiadmin_queries.go,usage.go}`, new
  `internal/store/teams.go`, `internal/store/BUILD.bazel`, `internal/store/*_test.go`;
  `internal/ledger/{ledger.go,service.go}`, new `internal/ledger/team.go`, `internal/ledger/BUILD.bazel`,
  `internal/ledger/*_test.go`;
  `internal/holds/holds.go`, `internal/holds/*_test.go`;
  new `internal/settings/managers.go`, `internal/settings/BUILD.bazel`, `internal/settings/*_test.go`;
  the existing tests listed below in `internal/app/`.
  No file in `internal/api`, `api/` or `ui/`: nothing S1 changes is visible through the API yet
  (`AcquireBlock`'s signature and `Settings` are unchanged).
- **Existing tests S1 must change** (each hard-codes schema 8 or the old table set):
  - `internal/store/store_test.go:74` and `:1019` (`n != 8` → 9); `:988` (`v != 8` → 9; the ledger index list
    at `:1000` stays the same); `TestSchemaColumnsMatchSpec` (`:92-150`): the spec map gains the four tables
    and `ledger.transfer_id`.
  - `internal/store/weights_queries_test.go:253` (version) and `:258-260` (trim every `schema_migrations` row
    after the ones that existed before, not just one).
  - `internal/store/ledger_compaction_test.go:967`, `internal/store/integration_queries_test.go:363`,
    `internal/store/migrate0004_test.go:44,65` (version 8 → 9).
  - `internal/app/upgrade_test.go:164-165` (version).
  - `internal/app/upgrade_v110_test.go:219-220` (version), `:236` (added tables gain
    `manager_monthly_tokens`, `reporting_lines`, `team_token_ledger`, `transfers`), `:254` (added columns gain
    `ledger: [transfer_id]`), `:300` comment and `:324-325` (`len(want)+1` → `+2`: rows for 0008 and 0009),
    `:361` comment.
  - Prefer a helper `latestSchemaVersion()` = number of embedded migrations over a second hard-coded 9.
- **Tests to write:**
  - Migration: on an empty database; from version 8 (`openAtVersion(…, 8)`) with rows in every table and a
    compacted ledger (rows and ids identical, `seq` kept, index and trigger SQL of `ledger` and `user_roles`
    equal to the version-8 database's, append-only triggers on all three ledgers, the compaction delete
    exception still works); **all-or-nothing**: a planted foreign-key violation makes `Open` fail and leaves
    version 8 and an identical `sqlite_master`.
  - Store: `AppendLedger` with `TransferID`; team walks incl. a forced cycle and a 63-deep chain; per-day
    `VALUES` query against a half-hour zone; `CountOverdrawn` ignores a manager-only user at 0;
    `LatestOpenedPeriod`.
  - Ledger: `TakeBackMax` / `TakeBackReason` for E1–E8; Assign / TakeBack / GrantTeam atomicity under fault
    injection; conservation per transfer; I7 by property test; `seen_mode` ignored for team; P read inside
    the tx (an Assign blocked behind a rollover writes into the new month); rollover (own + team, re-run,
    missed months, manager-only gets no allowance, no duplicate `period.closed` with two concurrent callers,
    `n` counts only people with rows); `EnsureRolledOver` at 00:05 on the 1st; first credit incl. the O3
    sequence and `LatestOpenedPeriod = ""`; T6 expiry and amount row deleted; T5 cap; E4 with a parallel
    debit.
  - Holds: `AcquireRoleBlock`; `Acquire` refused for a manager-only user with 403 `forbidden`.
  - Settings: `LoadManagers` default without a row; `SaveManagers` change list.
- **Done when:** `go build ./... && go vet ./... && go test ./...` and `./ci.sh` pass.

### 12.3 S2 — API, OpenAPI, settings API, generated UI schema, permission matrix

- **Prerequisites:** S1.
- **Writes:** `internal/api/{routes.go,api.go,handlers_admin.go,handlers_user.go,admin_views.go,helpers.go,
  admin_common.go,preapproval.go}`, new `internal/api/handlers_team.go`, `internal/api/apierr/*`,
  `internal/api/BUILD.bazel` (its region), `internal/api/*_test.go` except `upgrade_v161_compat_test.go`;
  `internal/auth/middleware.go` and its tests; `api/openapi.yaml`; `ui/src/api/schema.gen.ts`; the two
  `LABEL` lines of 12.1; `internal/app/preapproved_test.go`.
- **Existing tests S2 must change:**
  - `internal/api/permissions_test.go`: `TestPermissions_ManagerIsNotAssignable` (`:1058-1071`) asserts the
    opposite of MGR-1 → replaced by `TestMGR1_ManagerIsAssignable`; the row "See team usage, move tokens
    between team members" (`:633`) loses `noV1Route` and gets `ops` `getTeam`, `listTeamLedger`,
    `createTeamAssignment`, `createTeamTakeback` (its Unassigned/Developer/Admin cells are already No, which
    matches `x-roles: manager`); the `noV1Route` branch (`:732-739`) goes; `capRow` gains a `manager` cell set
    in the test (not parsed from SPEC); actor classes (`:52-62`) gain `Manager_only` and
    `Manager_and_developer`; the admin team routes go into `permExtraCover` pointing at `TestMGR2_*`;
    `ruleRefusal` (`:703-712`) gains "manager-only acquire → 403 `forbidden`".
  - `internal/api/contract_test.go:652` (`{"roles":["manager"]}` is now valid; use an unknown role such as
    `"auditor"`), plus probes for every new route and error code.
  - `internal/api/preapproval_routes_test.go:235` and `internal/app/preapproved_test.go:116` ("unknown role"
    cases use `manager`; switch to `auditor`).
- **Tests to write:** contract and permission matrices with manager actors; outsider → 404 on both team
  writes; H4; hold guard (removing Developer/Admin from a holder who keeps only Manager is 409
  `has_active_hold`); T6 through `PUT …/roles`; every new error code and its `details`; `seen_mode` only for
  own; preconditions on Move, Remove and Add people (stale → 409 `conflict`, nothing written); Add people
  checks in request order incl. the manager's own id; depth cap; `GET /team` statement count at 3 and 60
  members and inline rollover after midnight; `/me` for manager-only (`allowance_tokens: 0`, R10,
  `no_acquire_role`); settings key optional on PUT and default on GET; grant `kind` absent = today; monthly
  tokens response and `credits_now_if_saved` / `monthly_set` in `/admin/teams` and `/admin/users`.
- **Done when:** `go build ./... && go vet ./... && go test ./...`; `cd ui && npm run gen:api` leaves no diff;
  `./ci.sh` passes.

### 12.4 S3 — UI

- **Prerequisites:** S2; UX.md as amended by section 13.
- **Writes:** `ui/src/**` except `ui/src/api/schema.gen.ts`; `docs/ui-notes.md`; `docs/wireframes/project/**`.
- **Tests to write:** per UX page (My team, Teams, Users, Settings, My usage, Setups, the dialogs), incl. the
  §13 changes; feature detection against an old-API `Me` (no `has_own_tokens`); never sending `kind` or
  `manager_take_back` to an old API.
- **Done when:** `cd ui && npx tsc --noEmit && npx vitest run`; `./ci.sh` passes.

### 12.5 S4 — upgrade tests on the v1.6.1 fixture

- **Prerequisites:** S2; task 08 done (`testdata/upgrade-v1.6.1/` present).
- **Writes:** new `internal/app/upgrade_v161_test.go`, `internal/app/BUILD.bazel` (data and srcs), new
  `internal/api/upgrade_v161_compat_test.go`, `internal/api/BUILD.bazel` (its region, 12.1).
- **Tests to write:** 9.2 items 1–9, named `TestUPG4_*`.
- **Done when:** `go test ./internal/app/ ./internal/api/ -run UPG4`; `./ci.sh` passes.

### 12.6 S5 — docs, requirement ids, decisions

- **Prerequisites:** S2 (names of routes, fields and codes are final).
- **Writes:** new `docs/design/manager-roles.md` (the contract: rules, MGR-1 to MGR-13 and UPG-4 with their
  text, the API summary); `docs/decisions.md` (D106–D115, 12.10); `docs/deploying.md` ("Upgrading to v1.7.0",
  2.4 and 9.4); `docs/integrating.md` (role value, `period.closed` count); `docs/progress.md`;
  `pkg/hourglass/types.go` (comment only). Not `docs/SPEC.md`.
- **Tests:** none new; `tools/check_spdx.sh` passes; every requirement id a test name cites exists in
  `docs/design/manager-roles.md` (a grep in the task's report).
- **Done when:** `./ci.sh` passes.

### 12.7 S6 — e2e

- **Prerequisites:** S3.
- **Writes:** `e2e/**` (incl. `e2e/README.md`). Not `deploy/keycloak/realm-hourglass.json`.
- **Users.** Reuses the dev realm's unused `bob` and `carol` (`deploy/README.md:41-42`); `dave` stays reserved
  for pre-approval and `alice`'s earlier steps are unchanged. New steps appended after A9 (so earlier
  balances and assertions do not move): the admin makes `carol` manager-only and `bob` manager + developer
  reporting to `carol`, puts `alice` in `bob`'s team, sets monthly team tokens; `carol` sees the tree, assigns
  to `bob`'s team tokens; `bob` assigns to `alice` and takes some back with a reason; `alice` sees the notice,
  the manager line and the ledger rows; `carol` has no Acquire and lands on My team.
- **Done when:** `e2e/run.sh bundled` and `e2e/run.sh split` pass; `./ci.sh` passes.

### 12.8 S7 — dummy organization tooling

- **Prerequisites:** S2 (routes final); S3 for a useful hand test.
- **Writes:** `deploy/dev-org/**` (`compose.yaml`, `realm-northwind.json`, `dev-org.sh`), `deploy/README.md`
  (new section and the ports table).
- **Tests:** on a machine where something listens on 8080, `dev-org.sh seed` with the dev-org stack down exits
  non-zero and writes nothing; `up` then `seed` on a fresh stack; `seed` again (no duplicates, no second
  assignment); `down` and `up` again (same users, same `sub`, no pending duplicates).
- **Done when:** the four checks pass and `./ci.sh` passes (SPDX headers on the new files).

### 12.9 S8 — independent verify

- **Prerequisites:** S1–S7.
- **Writes:** none in the repo (its own task folder).
- **Checks:** `./ci.sh`; `e2e/run.sh bundled` and `split`; deliberate breaks (remove the hold guard, the
  precondition, the `transfer_id` column in `AppendLedger`, the in-tx P; each must turn a named test red);
  9.2 item 10 on real images; the dummy organization on 18080 with the 8080 instance untouched.

### 12.10 Requirement ids and decisions

**New requirement ids** (in `docs/design/manager-roles.md`):
- **MGR-1** The `manager` role; roles as a set; acquiring needs developer or admin (R1, R2).
- **MGR-2** Teams: admins only; one manager; the manager holds the role; no cycles; chains at most 63; placed
  people are active with a role; members without a role stay; stale-dialog preconditions (H1–H3, H5).
- **MGR-3** Role-change guards: H4, T7 holding, T6 expiry.
- **MGR-4** Monthly team tokens: never set vs set; next month; first amount at once, also after T6 (T2, O3).
- **MGR-5** Team rollover: expiry and refill; idempotent; missed months; inline on team actions (T3, O6).
- **MGR-6** Assign (A1–A3).
- **MGR-7** Take back: the setting, the formula, reason codes, reason required (B1–B7).
- **MGR-8** Transfers: atomic, conserved, append-only; ledger types `assignment` and `takeback`.
- **MGR-9** The team view without N+1 (V1, V2).
- **MGR-10** Visibility; take-back notice (V3, V5).
- **MGR-11** Admin grant to team tokens (T5).
- **MGR-12** Manager-only users: no own tokens, no allowance (T1, T7).
- **MGR-13** Audit actions (D2).
- **UPG-4** A database written by v1.6.1 upgrades with no manual step and nothing changes for existing users;
  a failed upgrade leaves a database v1.6.1 starts on.

**New decisions** (highest today D105):
- **D106** Owner-directed: manager role, teams and team tokens (asks a–f, answers 1–4, the go-ahead on every
  default).
- **D107** Team tokens in a separate append-only ledger with transfers; no cache.
- **D108** One migration `0009_manager_roles` that copies `user_roles` and `ledger` (not grant rows, not three
  files).
- **D109** Take-back setting and formula; B6 revised; first request served first; reason codes; `seen_mode`
  for own tokens only.
- **D110** Manager-only users have no own tokens; T7 as "stops acquiring", with the R11 difference stated.
- **D111** Rollover runs inline on team actions; first amount means "first since they last became a
  manager"; the amount row is deleted with the role.
- **D112** Hierarchy writes carry the expected current manager; chains are capped at 63; no `known_roles`
  guard on role edits (the v1.6.1 page keeps roles it does not show).
- **D113** v1.6.1 fixture and the image-level upgrade check.
- **D114** Dummy-organization tooling committed under `deploy/dev-org/`: own compose project, ports
  18080/18081, own realm with fixed ids, target check.
- **D115** Edits the source of `docs/SPEC.md` needs (as D79): the roles table (Manager column: no acquire, no
  grant; the manager rows), the false "without a schema change" (`docs/SPEC.md:205`), LED-1 and LED-3 types,
  HOLD-1, the out-of-scope list (`:494-495`), and the MGR and UPG-4 texts.

---

## 13. Changes the UX document must reflect

UX.md is not edited here. Each row is a change the UI builder (S3) implements and the UX owner copies into
UX.md.

| UX.md section | Change | New wording or behaviour |
|---|---|---|
| Summary "Owner decisions still open: §11 (four items)"; §11 | All four are settled (DECISIONS GO-AHEAD) | §11 becomes "Settled": (1) T7 as designed, confirmed; (2) notice 7 days, latest only; (3) no backend guard, release note only (see §10 row); (4) no month picker. |
| §3.5 Person details | Managers see name and email (orchestrator decision) | Under the title, muted: the person's email (`TeamMember.email`). |
| §3.2 Find a person | Matches email too | Placeholder "Name or email"; filter on name or email. "No team member matches "{typed}"." unchanged. |
| §3.7 "No monthly team tokens set" | "Never set" and "set to 0" are now told apart (`team_tokens.monthly_set`, R5) | Never set: as written. Set to 0: card sub-line "Your monthly team tokens are 0."; toolbar alert "You have no team tokens to assign. An admin sets your monthly team tokens." |
| §4.2 refusal "Setting changed meanwhile" | Only for own tokens (R9) | Row reads "Setting changed meanwhile (own tokens only)". A team-token take-back never shows it; a changed maximum there is the "Maximum fell since opening" row. |
| §4.2 refusals "Maximum fell" / "Nothing left" | Figures now come from `error.details` | Use `details.max_tokens` and `details.reason_code`; the why-line follows `details.mode`. |
| (no section) midnight on the 1st | Inline rollover (R8, O6) | No new text: from 00:00 on the 1st My team and both dialogs show the new month. Do not add a "rollover pending" state. |
| §5.1 H4 refusal | Count is direct reports (`details.direct_report_count`) | "Ana Lead still has 3 direct reports. Move them to another manager or remove them from the team on the Teams page first." (1: "1 direct report") |
| §5.1 T6 confirmation | Amount row deleted | Body adds nothing new; after re-granting Manager the monthly amount shows as not set. |
| §5.1 T7 confirmation | Confirmed reading; a debt keeps carrying (R11) | Drop "(The backend designer confirms; see §11.)". For a negative balance: "Carla Senior will no longer acquire setups and gets no monthly allowance from next month. Their balance of −12 tokens is no longer shown and carries into each new month until an admin grants it away. Their team and team tokens do not change." |
| §5.1 Team column line 2 | Which figure, and "not set" | "Manages 3 · 500 team tokens / month" uses `team.monthly_next_tokens` (what each month starts with). Not set: "Manages 3 · monthly team tokens not set". |
| §5.3 Add people | Precondition per person (R3); depth cap (R7) | The request carries each ticked row's manager as shown. Stale (409 `conflict`, field `people[i].expected_manager_id`): alert "Prisha R. was moved to another team since you opened this. Nobody was added. The list has been refreshed."; the row's note updates; selections kept. Too deep (409 `hierarchy_too_deep`): "Teams can be at most 63 levels deep. Nobody was added." |
| §5.4 Move | Precondition (R3); depth cap (R7) | Stale (409 `conflict`): "Priya N. has been moved since you opened this. They are now in Ben Lead's team. The list has been refreshed." (or "now have no manager"); primary removed, "Close". Too deep: "Priya N. cannot report to Tom K.: teams can be at most 63 levels deep." |
| §5.5 Remove from team "If already gone" | Now detected by the API (R3) | Shown on 409 `conflict` (field `expected_manager_id`); wording unchanged: "Priya N. is no longer in Ana Lead's team. The list has been refreshed." |
| §5.6 Monthly team tokens, prefill | `monthly_set` (R5) | Empty when `monthly_set` is false (also after T6 and re-grant), else the stored amount. |
| §5.6 live line | Chosen from `credits_now_if_saved` (R5, O3) | True and amount > 0: "Ana Lead gets 500 team tokens now, and 500 at the start of each month." (also for a re-made manager). False: the existing "From Dec 1…" lines. Toast from the response: `credited_now_tokens > 0` → the "now has" toast, else the "change to … from" toast. |
| §5.2 cards and column | Unchanged figures; "800 from Dec 1" | Shown when `monthly_set` and `monthly_next_tokens ≠ monthly_tokens`. |
| §10 Compatibility, old Users page | Premise false (R2, O2) | Replace the paragraph with: "The v1.6.1 Users page keeps roles it does not show, so it cannot drop `manager` unless its data is stale. No backend guard; the release note says to finish upgrading both images before editing roles." Remove the request for a `known_roles`-style field; there is no `role_not_shown` error. |
| §10 Actions 4 and 5 | Request shapes | Add people sends `{people: [{user_id, expected_manager_id}]}`; Move/Remove send `{manager_id, expected_manager_id}`. Errors add "moved meanwhile" and "too deep". |
| §10 Actions 1–2 | POST responses | Return only the transfer; the UI refetches `/team` (as §4 already says). |
| §12 Review response, "Coverage: Q8 old Users page" | Superseded | "Accepted as a backend request" → "Withdrawn: the v1.6.1 page keeps roles it does not show (backend review R2)". |
| Naming in UX-REVIEW (`last_taken_back`, `roles_known`) | Backend names win | `latest_takeback`; `roles_known` does not exist. |

---

## 14. Rejected options

- **Assign and Take back stored as `grant` rows (revision 2's option F1).** Rejected by the owner at the
  go-ahead: every present and future grant query would need a `transfer_id IS NULL` filter, and `grant` would
  stop meaning "an admin created or removed tokens".
- **The `known_roles` / `role_not_shown` guard on role edits.** Dropped (R2, O2): the v1.6.1 Users page keeps
  roles it does not show (`ui/src/pages/admin-users/index.tsx:27,71`), so the guard protected nothing and
  refused valid role-replacing scripts.
- **Three migration files (0009–0011).** A failure after the first commits stranded the database at a version
  v1.6.1 refuses (R1).
- **A free-disk pre-check before the migration (R1, optional).** Not built: with one transaction a full disk
  fails safe, SQLite's "database or disk is full" names the cause, and a portable check needs per-OS code.
  The release note covers it.
- **`rollover_pending` in `GET /team`.** Replaced by the inline rollover (R8).
- **The `ledger_transfer` index.** No query reads `ledger` by transfer (R13); it also made the copy larger.
- **`member` and `team_tokens` in the POST responses.** Unused; the UX refetches (R13).
- **`expected_roles` on `PUT …/roles`** (the review's optional stale-write guard). Not adopted: the owner
  chose no guard; H4 already protects managers with a team.
- **Editing `docs/SPEC.md`** (revision 2's B7 and the review's R4 ownership split). The repo records spec
  changes as a decision for the outside source (D2, D40, D79).

---

## 15. Risks

- **Large or damaged real databases.** The one-time copy needs free disk of about the database size and
  re-checks every historical foreign key. Both fail safe (2.1), but the new image then does not start until
  disk is freed or the data repaired. Mitigation: the release note, and a dry run on a copy of the largest
  real v1.6.1 database before release (review O1).
- **Stale role edits.** An admin page loaded before another admin made someone a manager can, on save, remove
  the role from a manager with no direct reports; T6 then expires their team tokens. Audited, reversible with
  a team Grant; accepted by the owner (O2).
- **`docs/SPEC.md` stays stale** until the owner applies D115 to the outside source; until then its roles
  table still shows "Manager (future)" with acquire allowed.
- **Manager-only debts re-carry monthly** (R11) and count in `period.closed` (4.4). Webhook consumers counting
  users may see a higher number once manager-only users exist.
- **e2e length.** The new steps lengthen both e2e modes by a few minutes.
- **`rollover.json` in the fixture** depends on task 08's convention (9.1); S4 has a fallback.

---

## 16. Review response

| Finding | What changed | Where |
|---|---|---|
| R1 blocker: partial upgrade strands at version 10 | One file `0009_manager_roles.sql`, new tables before the ledger copy; checked on scratch incl. an injected failure; UPG-4 item 9 and S1 all-or-nothing test. Optional free-disk check not built (14). | 2, 9.2, 12.2, 14 |
| R2 `known_roles` guard rests on a false premise | Dropped with `role_not_shown`; release note instead. | 6.4, 7.3, 9.3, 13, 14 |
| R3 stale Move, Remove, Add people | Required `expected_manager_id` per person; 409 `conflict` with `details.current_manager_id`. Required rather than optional: both routes are new, so no old client exists, and "absent vs null" needs no special decoding. | 6.5, 7.3, 13 |
| R4 build breakdown | (a) `AcquireBlock` signature kept; new `AcquireRoleBlock`, so S1 touches no `internal/api` file. (b) SPEC table: **not adopted as written** — `docs/SPEC.md` is not edited by repo convention (D2, D40, D79) and the permission test parses only three cells (`permissions_test.go:1166-1168`), so S2 updates `capMatrix` alone. (c) Existing schema-8 tests named and owned by S1 (12.2). (d) `AppendLedger`, `ledgerCols`, `scanLedger` gain `transfer_id` in S1. (e) e2e reuses `bob` and `carol`, realm untouched. Also: the take-back setting moved to `internal/settings/managers.go` so S1 does not leak a key into `GET /admin/settings`; two shared-file regions stated. | 3.2, 3.6, 6.3, 12 |
| R5 monthly tokens not describable | `monthly_set`, `credits_now_if_saved`; first credit counted from the latest T6 expiry in P (O3); T6 deletes the amount row. | 4.6, 7.2, 7.3, 13 |
| R6 dummy organization | Own compose project on 18080/18081, own realm with fixed user ids, hard-coded target and issuer check before any write. | 10 |
| R7 cycle check unsound beyond 64 | Chains capped at 63 (`hierarchy_too_deep`), so the walks' cap is never reached. | 1.4, 6.1, 7.1 |
| R8 midnight window; `""` first-credit guard | Inline rollover on team actions and on the team pages (O6); `rollover_pending` dropped; `""` treated as not pending. Added: `rolloverMu`, in-tx re-check, `n` counts people with rows, so two callers do not duplicate `period.closed`. | 4.4, 4.5, 4.6 |
| R9 `seen_mode` for team kind | Compared for own tokens only. | 3.3, 5.2 E8 |
| R10 manager-only `/me` allowance | Branch on `has_own_tokens` before the fallback at `handlers_user.go:134-136`; S2 test. | 7.4, 12.3 |
| R11 T7 "exactly as today" | Difference stated; goes into D110. | 4.2, 12.10 |
| R12 FK re-check; disk | Release note: `PRAGMA foreign_key_check`, `VACUUM`; failure is safe with R1. | 2.1, 2.4 |
| R13 P in tx; Add people order; `GET /team` consistency; old pre-approvals label; unused surface | P computed inside every write tx; Add people checks in order incl. the manager's own id; `GET /team` stays outside `Store.Tx`; release note for the blank label; `rollover_pending`, POST `member`/`team_tokens` and `ledger_transfer` dropped; `TeamMember.email` kept and shown (13). | 0, 3.3, 6.5, 7.2, 2.4, 14 |
| Gap: §5.5 Remove "If already gone" | `expected_manager_id` → 409 `conflict` | 6.5, 13 |
| Gap: §5.4 Move stale | same | 6.5, 13 |
| Gap: §5.3 Add people silent move | `people[].expected_manager_id` | 6.5, 13 |
| Gap: §5.6 live line, prefill | `credits_now_if_saved`, `monthly_set` | 4.6, 13 |
| Gap: §3.7 not set vs 0 | `team_tokens.monthly_set` | 7.2, 13 |
| Gap: midnight window | inline rollover; no UX text | 4.5, 13 |
| Gap: §4.2 setting changed for team | own only | 3.3, 13 |
| Gap: §10 old Users page | guard dropped; release note | 9.3, 13 |
| Gap: §5.3 checklist source | `/admin/users` (unpaged) + `manager`; S3 walks ancestors client-side | 7.4, 12.4 |
| Gap: §5.1 "Manages 3 · 500 / month" figure | `monthly_next_tokens` | 13 |
| Gap: §4.2 amber warning needs enforcement | `/me.enforcement` exists; no change | 7.5 |
| Gap: naming `last_taken_back`, `roles_known` | backend names win | 13 |
| Unused: `TeamMember.email` | kept; UX shows it and searches it | 13 |
