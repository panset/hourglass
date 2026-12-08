# Manager roles: review of the backend design (BACKEND.md revision 2)

Date: 2026-12-07. Reviewer: independent backend engineer (task 06). Read: `BRIEF.md` with its addendum,
`INTENT.md`, `RULES.md`, `DECISIONS.md`, `BACKEND.md` rev 2, `UX.md` rev 2 (newer than `UX-REVIEW.md`, so it
wins), `UX-REVIEW.md`, and the code cited below. Paths are relative to the repo root. "Verified" means I
read the code or ran the SQL; "appears to" marks inference. Scratch SQL and databases are in `scratch/`.

---

## 1. Verdict

**Approve with required changes.**

The data model is sound. The take-back formula matches RULES B1–B7 on every example I tried. Permissions
are checked inside the write transaction, and the API is additive. I ran the migration SQL on SQLite 3.54
(the driver embeds 3.54.1). It keeps every row, the id high-water mark, every index and every trigger, and an
interrupted run rolls back cleanly.

There is one blocker. It is not the copy itself but the *partial* upgrade between files (R1). Five
should-fix items follow. The two items left open for me are ruled on in section 5: **ship the rebuild**,
as one migration, and **drop the `known_roles` guard**, whose premise does not hold against the v1.6.1 UI
code.

### Required changes (summary)

1. **R1 (blocker).** Merge 0009, 0010 and 0011 into one migration file, so that the whole upgrade commits
   or nothing does.
2. **R2.** Drop `known_roles` and `role_not_shown` (section 5.2).
3. **R3.** Add a precondition to Move, Remove and Add people, so a stale dialog cannot move or detach
   someone an admin has already moved.
4. **R4.** Fix the build breakdown. As written, B2 breaks compilation of `internal/api` (B3's files). The
   SPEC roles table is a test input for B3 but is owned by B7. Existing upgrade tests that hard-code
   schema 8 have no owner.
5. **R5.** Monthly team tokens: let the API say whether a save credits now, and whether an amount was ever
   set. Fix the first credit after T6 followed by the role being given back.
6. **R6.** Dummy organization: make it survive a Keycloak restart, and make sure it can only ever talk to
   the compose stack.

---

## 2. Findings, ranked

Severity: **blocker** (must change before build) / **should fix** (change in the build) / **minor**.

### R1. Blocker: a failed 0011 strands the database at version 10, which v1.6.1 refuses

- **Where.** BACKEND.md section 2, "Crash between files": "The database stays at version 9 or 10 … an old
  one refuses it."
- **Scenario.** The runner commits each file separately (`internal/store/store.go:270-285`). 0009 and 0010
  commit. 0011 then fails, for one of these reasons:
  - the disk fills during the copy (it needs about the ledger's size again, plus the WAL);
  - a historical row fails the foreign-key re-check that the `INSERT … SELECT` now performs (see R12);
  - the process is killed during a long copy.
- **What happens next.**
  - The new binary retries 0011 on every start and fails each time.
  - The owner's natural rollback is "start the old image again". It fails, because v1.6.1 refuses
    version 10 (`internal/store/store.go:265-268`). The only way back is restoring the backup.
  - That breaks "no manual step" (U1) on exactly the path where something already went wrong.
- **Evidence.**
  - The rollback itself is clean. I ran 0011 without COMMIT and exited: the old `ledger`, its three
    triggers and `seq=5` were intact (`scratch/crash.db`).
  - The problem is only the version left behind by the earlier files.
- **Fix.**
  - Ship one file, `0009_manager_roles.sql`, containing the `user_roles` rebuild, the new tables and the
    `ledger` rebuild, in that order. The `ledger` rename needs `transfers` to exist first: running 0011
    without 0010 fails with "no such table: main.transfers".
  - Any failure then leaves version 8, and v1.6.1 starts as before.
  - Optional: before that migration, check that free disk is at least twice `page_count × page_size`, and
    fail with an actionable message.

### R2. Should fix: the old-page roles guard rests on a false premise (drop it)

- **Where.** BACKEND.md 6.4 item 1, 7.2 (`known_roles`), 9.3 "The old-page guard", Q2. The same premise
  appears in UX §10 and UX-REVIEW Q8.
- **What is claimed.** "The old Users page shows only Developer and Admin; saving roles there would drop
  `manager`."
- **What the code does.** The v1.6.1 page keeps roles it does not display:
  - the cell starts from `useState<Role[]>(user.roles)` (`ui/src/pages/admin-users/index.tsx:71`);
  - a checkbox only adds or filters out its own role: `[...value, r]` / `value.filter((x) => x !== r)`
    (`:27`).
  - So an old page sends `["developer","manager"]` after unticking Admin. It cannot remove `manager`
    unless its data is stale.
- **What is left.**
  - Stale data: a page loaded before another admin granted Manager. The new UI has the same hazard, and
    the guard does not cover it.
  - Scripts.
- **Costs of the guard.**
  - a request field whose content the design never reads (presence only);
  - a new error code;
  - a 409 for role-replacing scripts on managers.
- Ruling and alternatives: section 5.2.

### R3. Should fix: Move, Remove and Add people act on stale dialogs

- **Where.** 7.2 `PUT /admin/users/{id}/manager {manager_id|null}` and `POST /admin/teams/{id}/members`
  ("moves people from other teams").
- **Scenario.**
  1. Admin A opens "Remove Priya N. from Ana Lead's team" (UX §5.5).
  2. Admin B moves Priya to Ben Lead.
  3. A confirms. The request `{manager_id: null}` removes Priya from **Ben's** team.
  4. UX §5.5 expects "Priya N. is no longer in Ana Lead's team", which the API cannot detect. It
     answers 200, or 200 with nothing changed.
- **Same for Add people.** A row shown as "No manager" may have been placed meanwhile. Add people then
  moves the person silently, although the UX makes moves explicit ("Will move from Ben Lead's team",
  review F15).
- **Fix.** An optional precondition:
  - `PUT …/manager {manager_id, expected_manager_id}`;
  - `POST …/members {user_ids, expected_managers: {id: manager_id|null}}`.
  - 409 `conflict` when it does not match. The new UI always sends it; old clients are unaffected.

### R4. Should fix: the build breakdown is not independent where it claims to be

- **AcquireBlock.**
  - B2 changes `holds.AcquireBlock` to take `acquirer bool` (6.3). It is called from
    `internal/api/handlers_user.go:112` and `:179`, which are B3's files.
  - After B2, `internal/api` does not compile, so B2 cannot pass `ci.sh` on its own.
  - Fix: B2 updates the two call sites, or adds a new function and leaves the old one.
- **SPEC.md and the permission test.**
  - `TestPermissions_*` reads the capability table of `docs/SPEC.md` "Roles and permissions"
    (`internal/api/permissions_test.go:1142-1170`). It cross-checks `capMatrix`, including
    `noV1Route: true` for the "Manager (future)" row (`:633`, `:733`, `:1214`).
  - Today's SPEC row says Manager can "Acquire and release a setup for self: Yes"
    (`docs/SPEC.md:187`), which contradicts R2 of the rules.
  - B3 changes the matrix, but the table belongs to B7, so B3 is red until B7 lands.
  - Fix: B3 owns the SPEC "Roles and permissions" table; B7 owns the rest of SPEC.md.
- **Existing upgrade tests.**
  - `internal/app/upgrade_v110_test.go:218` asserts schema version 8, and `:236` asserts that the added
    tables are exactly `reported_weights` and `reported_weights_meta`. It will fail as soon as B1 adds a
    migration.
  - No task lists this file: B6 writes only new files, and B1 writes only `internal/store/*_test.go`.
    `internal/store/store_test.go:988` (`v != 8`) is B1's and fine.
  - Fix: give `internal/app/upgrade_v110_test.go` (and any similar check) to B1.
- **`AppendLedger`.**
  - It inserts a fixed column list without `transfer_id` (`internal/store/ledger.go:60`).
  - `LedgerEntry`, `ledgerCols` and `scanLedger` must gain the column, or the CHECK
    `(type IN ('assignment','takeback')) = (transfer_id IS NOT NULL)` rejects every transfer row. I
    verified the CHECK rejects such a row.
  - The design says "call `AppendLedger` … the transfer id" but lists no change to it. Make it explicit
    in B1.
- **e2e users.**
  - e2e has four Keycloak users. `dave` is reserved for pre-approval (`deploy/README.md`), which leaves
    alice, bob and carol plus the local admin.
  - That is enough for a senior → sub-manager → member chain, but B5 must say it reuses those users
    without breaking existing steps, and that it does not edit the realm file.

### R5. Should fix: monthly team tokens cannot be described correctly before saving

- **Where.** 4.4 and 7.2 `PUT …/monthly-tokens`; UX §5.6 live line and §3.7 "not set yet".
- **What the UI cannot tell.**
  - **First credit.** It cannot tell "saving now credits at once" apart from "applies from Dec 1". The
    rule "no `monthly` row in P, no rollover pending, amount > 0" is server state the UI cannot see.
  - **The T6 case.** Ana is a manager and got 500 on Nov 10. The role is removed on Nov 20 (T6: expiry,
    amount 0) and given back on Nov 25. The admin sets 300.
    - A `monthly` row exists in November, so nothing is credited.
    - The UX says "Ana Lead gets 300 team tokens now", and Ana has 0 until December.
  - **Never set versus set to 0.** These look the same (absent row = 0). The UX prefills "empty when
    never set" and says "An admin has not set your monthly team tokens yet".
- **Fix.**
  - Add `credits_now_if_saved: bool` and `monthly_set: bool` to `people[].team` in `/admin/teams` and to
    `AdminUser.team`.
  - Count "first" from the latest T6 expiry, or the role grant, rather than from the start of the
    month. Owner question O3.

### R6. Should fix: the dummy organization is not repeatable and could hit the wrong server

- **Where.** Section 10, option C.
- **Keycloak has no data volume.** Only the realm file is mounted
  (`deploy/compose.bundled.yaml:40-49`; the only volume is Hourglass `data`, `:101-102`).
  - Users created through the admin REST API vanish when the container is recreated.
  - A re-run then gives every person a new `sub`. A Hourglass user is keyed by `oidc_sub`
    (`internal/store/users.go:86-96`), so everyone becomes a second, pending user with the same email,
    and the pre-approvals approve the duplicates.
  - "Idempotent" holds only while the Keycloak container lives.
- **Port 8080 is shared.** The owner keeps a standing local instance outside the repo on 127.0.0.1:8080,
  the same port as the compose stack's UI. A script that defaults to `http://localhost:8080` and signs in
  as the local admin could write pre-approvals and teams into that instance if the stack is not up.
- **Fix.**
  - Import a dev-org realm file with fixed user ids through a compose override, or add a Keycloak volume
    in that override.
  - The script checks that `GET /api/v1/auth/methods` (or the session's issuer) is
    `http://keycloak.localhost:8081/realms/hourglass` and refuses otherwise.
  - Section 5.3 covers the SSO claim.

### R7. Minor: the cycle check is unsound beyond the depth cap of 64

- **Where.** 6.1.
- **Scenario.**
  - The up walk stops at depth 64.
  - If an admin builds a chain deeper than 64, `up(Y)` misses X, and "X reports to Y" creates a cycle.
  - Membership checks also return false for real members below level 64.
- **Fix.** Refuse a placement that would make any chain deeper than 63, so the cap is never reached. The
  belt then really is a belt.

### R8. Minor: the midnight window refuses valid work for up to one poll

- **Where.** 4.5.
- **Scenario.**
  - From 00:00 on the 1st until the collector's next rollover (`internal/collector/collector.go:273`), the
    new P has no rows.
  - Assign answers `team_tokens_insufficient` with `team_tokens_left: 0`. The UX words that as "You have
    0.0 team tokens left now".
  - Every Take back maximum is 0, and My team shows everyone at 0.
  - `rollover_pending` is in the response, but no UX screen uses it.
- **Fix, either of:**
  - call `RolloverDue` before the write transaction when `LatestOpenedPeriod < P`. It is idempotent and
    serialised, as the collector's call is. That makes the field unnecessary;
  - or give the UX a sentence for `rollover_pending`.
- **Related.** The first-credit guard "LatestOpenedPeriod ≥ P" (4.4) is false when the value is `""` (a
  fresh install whose first manager is set before any allowance). Mirror `service.go:332`: treat `""` as
  not pending.

### R9. Minor: the take-back setting check fires where the setting has no effect

- **Where.** 3.2 step 7.
- **Problem.** `seen_mode` is compared for both kinds. For `team` the formula is the same in both modes
  (B6), so 409 `setting_changed` is spurious.
- **Fix.** Compare only for `own`. Or drop `seen_mode` and put `mode` in the `exceeds_max` and
  `nothing_to_take_back` bodies: the maximum is re-checked at write time anyway, and that covers the UX
  row.

### R10. Minor: the manager-only `/me` needs one more branch

- **Problem.** `getMe` replaces an allowance ≤ 0 by the default (`internal/api/handlers_user.go:134-136`).
  A manager-only user, or someone who lost Developer (T7), would show `allowance_tokens: 300`. 7.3
  promises 0.
- **Fix.** Branch on `has_own_tokens` before that fallback. Add it to the B3 tests.

### R11. Minor: "T7 is exactly as today" is not quite true

- **Today.** A user whose roles are cleared leaves `ListRoleHolders`
  (`internal/store/ledgersvc_queries.go:29-33`). The rollover writes nothing for them, and the leftover
  simply stays in the old period.
- **In the design.**
  - A manager-only user stays a role holder, so they get an `expiry` row, or a `carryover` every month
    for a debt.
  - A debt therefore re-carries every month for as long as they remain manager-only.
  - `period.closed` `users` counts them (`internal/ledger/service.go:416`).
- **Verdict.** Harmless and arguably more correct. State it in D110 rather than claim "exactly as today".

### R12. Minor: the rebuild re-validates every historical foreign key

- **Problem.** The `INSERT … SELECT` into `ledger_new` checks `user_id`, `hold_id` and `actor_id` row by
  row (foreign keys are on, `store.go:121`). `ADD COLUMN` (option F1) does not.
- **When it bites.** Only if someone edited the file with the `sqlite3` CLI, where foreign keys are off by
  default. With R1 the failure is safe. The release note in 2 ("run `PRAGMA foreign_key_check`") is the
  right answer.
- **Disk.** On my 300k-row test the file grew from 61 to 78 MB and kept 5,202 free pages after the drop.
  The file does not shrink by itself. Mention the existing `VACUUM` step (`docs/deploying.md:783`).

### R13. Minor: things to state in the build

- **Where P is read.** Compute P inside the `Tx` callback, after the immediate lock, as `adjust` does
  (`internal/ledger/service.go:273`). If P were computed before BEGIN, an Assign queued behind the
  rollover would write into the closed month: the member's +x would never expire or count, and M's
  closed month would go negative.
- **Add people.** Check the user ids one by one, each against the lines already written in the same
  transaction, and refuse the manager's own id as a cycle.
- **`GET /team` consistency.** It runs about 10 statements outside a transaction, so the figures can come
  from different instants. This is display only, because every write re-checks.
  - Do not "fix" it with `Store.Tx`. `_txlock=immediate` would make the read take the write lock and
    serialise it with the collector.
- **Old UI in the skew window.** The pre-approvals list renders `LABEL[r]` (`ui/src/pages/admin-users/preapprovals.tsx:66`),
  so `manager` shows as blank ("Developer, "). Add it to the "finish upgrading both images" release note.
- **Unused surface.**
  - `rollover_pending` (see R8).
  - The `member` and `team_tokens` bodies of the two POSTs: the UX refetches.
  - The `ledger_transfer` partial index: no query reads `ledger` by `transfer_id` except a test. Dropping
    it also makes the rebuild slightly smaller.

### Checked, no issue (for the record)

- **0009 and 0011 keep every row, column, default, index, trigger and foreign key.**
  - Nothing references `user_roles` or `ledger` (0001–0008 read in full).
  - Applied to a v1.6.1-shaped database with compacted ids (`scratch/v161.db` → `scratch/up.db`):
    - `PRAGMA integrity_check` and `foreign_key_check` are clean;
    - the indexes `ledger_user_period_type`, `ledger_hold_type`, `ledger_period_type`,
      `ledger_raw_debit_created` and `ledger_raw_debit_hold` are present, plus `ledger_transfer`;
    - the triggers `ledger_no_update`, `ledger_no_delete` (with the compaction exception) and
      `ledger_no_replace` are present.
  - Behaviour after the rebuild:
    - UPDATE, DELETE and INSERT OR REPLACE are refused;
    - a compaction-style delete with the marker set succeeds;
    - the next id is 6 after `seq=5`, so compacted ids are not reused.
  - On a fresh, empty ledger the sequence logic also works.
- **The sequence lines are necessary and correct.** Without them, `seq` for `ledger` drops from 5 to 1
  (`scratch/noseq.db`). That would reuse compacted ids and break cursors and `entry_id` values.
- **Foreign keys on inside the transaction** are safe here, because both rebuilt tables are children only.
  The `DROP` of the old table must not violate anything, and it does not.
- **Rebuild time.** 300k rows took 1.4 s (`scratch/big.db`).
- **Cached balance.**
  - The new own-token rows go through `AppendLedger`, which updates the cache in the same transaction
    (`internal/store/ledger.go:57-87`).
  - `RebuildBalances` sums every type (`:144-162`).
  - Team tokens have no cache. Nothing can drift.
- **Can tokens be created or destroyed?** No.
  - Every transfer is one immediate-lock transaction whose rows sum to 0.
  - The take-back maximum is bounded by the balance or tokens left at write time. Two concurrent takers
    are serialised (E5).
  - A take-back racing a debit is correct in either order (E4).
- **Two assigns from one pool** are serialised by `_txlock=immediate` (`store.go:125`). The second reads
  the first's row.
- **Rollover re-run after a crash.** There is one transaction per period with the team steps inside it,
  and each step is guarded by an existence check. A re-run writes nothing new.
- **Take-back against RULES B1–B7.** My own examples:
  - Value 1, assigned 50, balance 20 → 20.
  - Value 1 after a 50 take-back, net 0 → 0, `already_taken_back`.
  - Value 2, balance −5 → 0, `no_balance`.
  - Senior assigned nothing, sub-manager assigned 30 → senior gets 0 under value 1 (B5).
  - A sub-manager's pool: monthly 500, +200 from the senior, 650 assigned on → `min(200, 50) = 50`.
    The monthly 500 is never reachable (B6).
  - All match the formula and the RULES text.
- **Permissions.**
  - Every team write checks the caller's role and team membership inside the same transaction (3.2
    steps 1–2). Roles are loaded on each request (`internal/auth/session.go:145`).
  - Acquiring has exactly one entry point (`internal/api/handlers_user.go:943` → `holds.Acquire`), which
    6.3 gates.
  - Outsiders get 404 before any check that could reveal data.
  - A removed manager can keep neither reportees (H4) nor a pool (T6).
  - The local admin's roles cannot change (`internal/api/handlers_admin.go:152-154`), and I5 keeps the
    local admin out of teams.
  - Pre-approvals reach only pending users and share `normaliseRoles`
    (`internal/api/preapproval.go:113-122`), so they cannot strip `manager` from an existing manager.
- **Old clients.** v1.6.1 role holders are all acquirers (`0001_init.sql:24`), so `CountOverdrawn`,
  allowances, `/me` and `AdminUser` are unchanged for them.
  - The old Setups page words `no_acquire_role` with its default text (`ui/src/pages/setups/index.tsx:52`).
  - The old ledger label capitalises unknown types (`ui/src/pages/usage/index.tsx:36-37`).
  - `TestUPG3` checks only that nothing is removed (`internal/api/upgrade_compat_test.go:339-353`), so
    widened enums pass.

---

## 3. UX → API gap table

UX.md revision 2 against BACKEND.md revision 2. Only rows with a gap, an N+1, or a naming difference are
listed. Everything else in BACKEND 7.4 I checked and found served by one call.

| UX screen or action | Gap | Proposed |
|---|---|---|
| §5.5 Remove from team, "If already gone" | API cannot detect; may detach from the *new* manager (R3) | `expected_manager_id`, 409 `conflict` |
| §5.4 Move, stale dialog | same (R3) | same |
| §5.3 Add people, a row shown "No manager" placed meanwhile | silent move (R3) | `expected_managers` |
| §5.6 live line "gets 500 now" vs "From Dec 1"; prefilled "empty when never set" | not derivable (R5) | `credits_now_if_saved`, `monthly_set` |
| §3.7 "An admin has not set your monthly team tokens yet" | not set vs 0 indistinguishable (R5) | `monthly_set` in `/team` `team_tokens` |
| Midnight window (no UX text) | `rollover_pending` returned but no screen uses it; Assign reads "0.0 left" (R8) | inline rollover, or UX sentence |
| §4.2 "Setting changed meanwhile" | fires for team kind too (R9) | own kind only |
| §10 / §11 item 3, old Users page drops `manager` | premise false (R2) | drop the request; release note |
| §5.3 Add people checklist (role holders, current manager, "reports to them", "team of 4 moves") | served by `/admin/users` (not paginated: only `status`, `api/openapi.yaml:688`) plus `manager` and `team.member_count`; ancestors walked client-side from `manager` | none; state in B4 that the walk uses `/admin/users` |
| §5.1 Users "Manages 3 · 500 team tokens / month" | which figure, this month's or next? | use `monthly_next_tokens`, as 7.4 says; UX to confirm |
| §4.2 amber warning ("Block acquiring at zero tokens" is on) | needs the enforcement flag for a non-admin | none: `/me.enforcement` exists (`internal/api/handlers_user.go:71`) |
| Naming | UX-REVIEW calls it `last_taken_back` and `roles_known`; BACKEND uses `latest_takeback` and `known_roles` | BACKEND names win; no UX text depends on them |

**API surface no screen uses:**
- `rollover_pending` (R8).
- `known_roles` (R2).
- The `member` and `team_tokens` in POST responses (the UX refetches).
- `TeamMember.email`. The orchestrator decided to show it, but no UX column displays it. Keep it only if
  the "Find a person" box should match email.
- The `ledger_transfer` index.

**No N+1 found.**
- `GET /team` is a constant number of statements, asserted by `StatementCount`.
- `/admin/teams`, `/admin/users` and the ledgers are single calls.
- Person details and the Assign and Take back context come from `/team`.

---

## 4. Questions only the owner can answer

| # | Question | Recommendation |
|---|---|---|
| O1 | Ledger rebuild, or option F1 (section 5.1)? | **Rebuild, as one migration with the rest (R1).** Before release, dry-run it on a copy of the largest real v1.6.1 database you have. |
| O2 | Keep the `known_roles` guard? (section 5.2) | **Drop it.** The v1.6.1 page cannot drop `manager`. H4 protects anyone with a team. Add the release note "finish upgrading both images before editing roles". |
| O3 | A manager's role is removed and given back in the same month, then a monthly amount is set: credit it now? | **Yes, credit now.** "First amount" should mean "first since they last became a manager". Otherwise the admin must also Grant, and the dialog's promise is wrong. |
| O4 | Commit the dummy-organization script (BACKEND Q4)? | **Yes, under `deploy/dev-org/`, with R6's realm import and target check**, so it is repeatable and cannot touch anything but the compose stack. |
| O5 | T7 (BACKEND Q3): own tokens of someone who loses Developer stay hidden and expire at month end? | **Agree with the design.** Note R11: debts of manager-only users re-carry monthly. |
| O6 | Should a manager's Assign or Take back work in the minutes after midnight on the 1st, before the collector's rollover? | **Yes.** Run the rollover inline on a team write (R8). It costs nothing on other days. |

---

## 5. The two choices left to the reviewer, and the SSO claim

### 5.1 Ledger table rebuild (primary) vs option F1 (Assign and Take back as `grant` rows)

**What I measured** (SQLite 3.54.0 CLI; the Go driver modernc v1.62.0 embeds 3.54.1):
- **Correctness.** Every row, id, column, index and trigger is kept. The id high-water mark is kept, and
  the design's explicit `sqlite_sequence` lines are needed for that. Foreign keys are clean. The
  append-only triggers and the compaction exception behave as before.
- **Crash.** Killed before COMMIT, nothing changes.
- **Time.** 1.4 s for 300k ledger rows. BACKEND estimates 10^5–3·10^5 rows at NFR scale (inference) after
  compaction.
- **Disk.**
  - About 1.3× the file is kept afterwards as free pages (61 → 78 MB).
  - The WAL peaks at about the size of the copy.
  - F1's `ALTER TABLE … ADD COLUMN … REFERENCES transfers (id)` took 0.01 s and grew the file by nothing.

**Risks of the rebuild against the hard constraint.**
- The real one is the half-upgraded state (R1). It is removed by shipping one migration file: any failure
  then leaves v1.6.1 able to start on the untouched database.
- What remains, each fail-safe with R1:
  - free disk (about the size of the database);
  - a foreign-key violation in hand-edited data (R12);
  - start-up time on a very large, uncompacted ledger.
- F1 still needs the `user_roles` rebuild for the CHECK, so it does not make the upgrade rebuild-free. It
  only makes it smaller.

**Old clients and the old UI meeting new type values.**
- `LedgerEntryType` grows `assignment` and `takeback`. Only `GET /me/ledger` returns them, and only to
  someone who received one.
- That route is cookie-authenticated. The integration API exposes no ledger (BACKEND 8), so the
  practical consumer is the UI. The v1.6.1 UI capitalises the raw type ("Assignment · Ana Lead: …",
  `ui/src/pages/usage/index.tsx:36-51`).
- F1 avoids the enum change. But during the skew window, and forever for any old client, a take-back then
  reads "Grant" with a negative amount, which is less honest than "Takeback".

**What F1 loses, permanently.**
- `grant` stops meaning "an admin created or removed tokens with a reason" (LED-4). Three existing
  queries need a `transfer_id IS NULL` filter:
  - `granted_tokens` in `/me` (`internal/api/handlers_user.go:124`);
  - "granted this month" (`internal/store/apiadmin_queries.go:63-72`);
  - `LatestLedgerEntry` (`:75-80`). A manager + admin's own assignment could otherwise be picked up as
    their latest grant.
- Every future grant query must remember the filter. That is the same class of fragility that rightly
  sank option A.
- Audit and reporting by ledger type alone become wrong, for example "total granted by admins this
  month".

**Ruling: ship the rebuild, merged with 0009 and 0010 into one migration (R1).**
- With R1, its risks are one-time, measured, and fail-safe: the worst outcome is "the new image does not
  start, start the old one again".
- F1's costs are permanent and silent: a forgotten filter mis-states balances or totals without any
  error.

**What would change my mind:**
- a real v1.6.1 database with a ledger well above 10^6 rows (for example compaction disabled or far
  behind) on a disk without room for a copy;
- a dry-run on a copy of a real database that fails the foreign-key re-check;
- the owner stating that no table copy at all is acceptable. Note that F1 still copies `user_roles`, so
  that would also need a different `manager` storage, such as a separate table.

### 5.2 The `known_roles` guard

**Is it sound?** It does what it says: without the field, a stored `manager` is never removed. But it
guards the wrong thing:
- The v1.6.1 Users page keeps `manager` (`ui/src/pages/admin-users/index.tsx:27,71`), so the scenario that
  motivated it (UX §10, UX-REVIEW Q8) does not occur from that page.
- The one real hazard, a stale page, also hits the new UI, and the guard does not cover the new UI.
- The design only tests whether the field is present. Its contents are never used.

**Is it additive for existing API scripts?**
- On v1.6.1 data, yes: nobody holds `manager`.
- Once managers exist, a script that replaces role sets (for example syncing from an IdP group) starts
  getting 409 `role_not_shown` for managers. The request was valid and is now refused.
- That is a behaviour change for an existing route, not purely additive.

**Is there a simpler guard?**
- **None (recommended).** H4 already refuses dropping `manager` from anyone with a team, the dangerous
  case, from every client.
  - Without a team, the loss is T6: the unassigned pool expires. That is audited, and an admin can undo
    it at once with a team Grant (T5).
  - Add the release note "finish upgrading both images before editing roles".
- **If the owner wants protection against stale writes:** an optional `expected_roles` on
  `PUT …/roles`, answered with 409 `conflict` when the stored set differs.
  - It is generic, covers the new UI too, and the new UI always sends it.
  - Scripts that do not send it behave exactly as today.
- **Not recommended:** "keep roles the client did not declare". It changes the PUT's replace semantics
  silently.

### 5.3 Can the dummy organization be stood up locally without SSO changes that touch a production deployment?

**Confirmed, with two corrections (R6).**
- Option C uses only the repo's dev compose stack:
  - Keycloak `start-dev`, realm imported read-only from `deploy/keycloak/realm-hourglass.json`, with the
    dev admin credentials (`deploy/compose.bundled.yaml:40-49`);
  - the Keycloak admin REST API at runtime;
  - pre-approvals;
  - real OIDC sign-ins.
- No Hourglass code or config change is involved, the realm file is not edited (so e2e is untouched), and
  no production IdP or deployment is contacted.
- Corrections:
  1. The users must survive a Keycloak restart: fixed-id realm import or a Keycloak volume in an override.
     Otherwise a re-run duplicates every person.
  2. The script must confirm it is talking to the compose stack, by checking the issuer, before it writes
     anything. Port 8080 is also used by a standing local instance outside the repo.
- The organization size: 1 + 3 + 2 × 3 = 10, plus one unmanaged developer. This matches INTENT.

---

## 6. Coverage of the brief's sections 1–7

| Brief section | Result |
|---|---|
| 1 Upgrade from v1.6.1 | R1 (blocker), R12, R4 (existing upgrade tests); rows, indexes, triggers, sequence, foreign keys and crash: checked, no issue (section 2 "Checked"). Users who never become managers: checked, no change. The plan really tests v1.6.1: yes. B0 records with the v1.6.1 tag (`91982db`, verified), and B9 runs the published images. |
| 2 Money | R13 (P inside the tx); conservation, races, rollover re-run, cache and B1–B7 examples: checked, no issue. |
| 3 Permissions | R3 (stale Move/Remove), R7 (depth cap); tree membership in the write tx, Acquire gate, outsiders, removed managers, cycles under concurrency: checked, no issue. |
| 4 API and clients | R2, R9, R10, R13 (old pre-approvals list); hooks gain only a role value; contract tests stay honest, plus R4 (SPEC table coupling). |
| 5 Fit with the UX | section 3. |
| 6 Scope | R2 (guard), R9 (`seen_mode`), R13 and section 3 (unused fields, index). Nothing else is over-built for asks a–f; the per-day strips, the Managers view and Manager details are all required by the reviewed UX. |
| 7 Build breakdown | R4 (compile break, SPEC table owner, existing upgrade tests, `AppendLedger`, e2e users), R6 (B8). The SPEC ids, D106–D113, the `docs/deploying.md` upgrade note (B7) and e2e in both modes (B5) are present. |
