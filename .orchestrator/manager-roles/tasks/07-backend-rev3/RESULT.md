# 07 Backend design revision 3: result

Status: **done**. Date: 2026-12-07.

## Outcome

`.orchestrator/manager-roles/tasks/05-backend-design/BACKEND.md` is now revision 3: one coherent design with
review findings R1–R13 and every row of the review's gap table folded in, the owner's go-ahead applied
(ledger copy, one migration, no `known_roles` guard, credit at once for a re-made manager, T7 as designed,
inline rollover, committed dummy-org tooling on its own port), no open-questions section, and:
- section 2: the single migration `internal/store/migrations/0009_manager_roles.sql`, full SQL, tested;
- section 12: S1–S8 with write paths, prerequisites, tests to write, done-commands, and every existing test
  that must change with its owner;
- section 13: "Changes the UX document must reflect" (21 rows, UX.md section + exact wording/behaviour);
- section 14: rejected options (grant-rows fallback, `known_roles` guard, three files, and others);
- section 15: risks (nothing open);
- section 16: review response covering R1–R13 and each gap-table row.

## Deviations from the brief or the review (with evidence)

1. **`docs/SPEC.md` is not edited by any task** (brief asked S2 to own "the SPEC roles table"; review R4).
   The repo's convention is that SPEC.md is a copy of an outside source and spec changes are recorded as a
   decision listing the edits the source needs: `docs/decisions.md:10` (D2), `:48` (D40), `:87` (D79, "never
   edited here; the owner applies these"); `git log -- docs/SPEC.md` shows two commits only. The permission
   test parses only the Unassigned/Developer/Admin cells (`internal/api/permissions_test.go:1167` requires 5
   cells and reads cells 1–3), so S2 can change `capMatrix` without a SPEC edit. The spec edits become D115
   (S5). This also removes a shared file.
2. **Two shared-file regions remain, stated explicitly** (12.1), because strict file-level separation is
   impossible: S2 must add `manager: "Manager"` to the `Record<Role, string>` maps at
   `ui/src/pages/admin-users/index.tsx:17` and `ui/src/pages/admin-users/preapprovals.tsx:11` or the
   regenerated schema fails `tsc` (inference from TypeScript's `Record` rules; not compiled here); S4 must
   add its test file and fixture data to `internal/api/BUILD.bazel`, whose srcs S2 also changes. Sequential,
   disjoint regions.
3. **The take-back setting lives in a new `internal/settings/managers.go` owned by S1**, not in `Settings`:
   `Settings.MarshalJSON` writes every key of `keyOrder` (`internal/settings/settings.go:36-40,379`), so
   adding it there in S1 would change `GET /admin/settings` before S2 updates `api/openapi.yaml`, turning
   S1's contract tests red.
4. **R3 precondition is required, not optional**: both routes are new, so no old client exists.

## Design additions beyond the review (stated in BACKEND.md)

- `AcquireBlock` keeps its signature; new `holds.AcquireRoleBlock` (6.3), so S1 edits no `internal/api` file
  (callers at `internal/api/handlers_user.go:112,179`).
- Inline rollover safety: `rolloverMu`, an in-transaction re-check of `LatestOpenedPeriod`, and `n` counting
  people with rows written, so two callers cannot emit `period.closed` twice and manager-only populations do
  not emit it every poll (4.4).
- T6 deletes the `manager_monthly_tokens` row, so "never set" (`monthly_set: false`) returns after the role
  is removed; first credit is "no `monthly` row in P after the latest `expiry` in P" (4.6).
- New error code `hierarchy_too_deep` (R7); errors gain an optional `details` object.
- Migration copies `user_roles` `ORDER BY rowid`; index/trigger SQL now carries no trailing comments, so it is
  byte-identical to a version-8 database (revision 2's copy stored `-- 0006` comments inside the index SQL).

## Evidence

Code facts verified by reading (path:line):
- Runner: one transaction per file `internal/store/store.go:270-285`; newer-version refusal `:265-268`.
- Tests that hard-code schema 8 or the old table set: `internal/store/store_test.go:74,988,1019` and
  `TestSchemaColumnsMatchSpec` `:92-150`; `internal/store/weights_queries_test.go:253,258`;
  `internal/store/ledger_compaction_test.go:967`; `internal/store/integration_queries_test.go:363`;
  `internal/store/migrate0004_test.go:44,65`; `internal/app/upgrade_test.go:164`;
  `internal/app/upgrade_v110_test.go:219,236,254,324-325`.
- Tests that assert `manager` is refused: `internal/api/permissions_test.go:1059`,
  `internal/api/contract_test.go:652`, `internal/api/preapproval_routes_test.go:235`,
  `internal/app/preapproved_test.go:116` (pre-approved file goes through `api.ParsePreapprovalRoles` →
  `normaliseRoles`, `internal/app/preapproved.go:165`, `internal/api/preapproval.go:113-122`).
- `noV1Route` branch rejects any route containing "team": `internal/api/permissions_test.go:732-739`.
- `AppendLedger` column list `internal/store/ledger.go:60`; `ledgerCols` `:27`.
- `CountOverdrawn` already counts role holders only (`internal/store/apiadmin_queries.go:45-53`); narrowing to
  acquirers changes nothing on v1.6.1 data.
- `oidc_issuer` exposed in `GET /admin/settings` runtime view: `internal/api/handlers_admin.go:819`.
- Bundled stack publishes 8080 (`deploy/compose.bundled.yaml:35`); e2e uses alice, dave and the local admin
  only; `bob`/`carol` unused in `e2e/browser/tests/*.spec.ts`.
- Migration embeds are listed in `internal/store/BUILD.bazel` `embedsrcs`.

SQL run (sqlite3 3.54.0) on copies in `tasks/07-backend-rev3/scratch/`:
- `run.sql` (= `PRAGMA foreign_keys=ON; BEGIN IMMEDIATE;` + `0009_manager_roles.sql` + `COMMIT;`) on a copy of
  the reviewer's v1.6.1-shaped `06-backend-review/scratch/v161.db` → exit 0; `integrity_check` ok;
  `foreign_key_check` empty; ledger and user_roles rows identical; `sqlite_sequence.ledger` 5; next id 6.
- On `v8.db` (built from 0001–0008) → `v9.db`: index and trigger SQL of `ledger` and `user_roles`
  byte-identical to v8.
- After migration: UPDATE on ledger → "ledger is append-only"; `assignment` without `transfer_id` → CHECK
  failed; take-back transfer with empty reason → CHECK failed; `manager` role insert ok.
- `fail.db` with a planted `ledger.user_id = 999` → "FOREIGN KEY constraint failed", exit 1; afterwards 0 new
  tables, `user_roles` CHECK still two roles, 3 ledger triggers.
- `o3.sql` first-credit predicate: 1 / 0 / 1 / 0 across never-manager, first credit, T6 expiry, re-made
  credit; left 300000.
- The SQL block in BACKEND.md was extracted and diffed equal to `scratch/0009_manager_roles.sql`.

## Files changed

- `.orchestrator/manager-roles/tasks/05-backend-design/BACKEND.md` (rewritten as revision 3)
- `.orchestrator/manager-roles/tasks/07-backend-rev3/PROGRESS.md`, `RESULT.md`, `scratch/*` (new)

No other file touched; nothing in `testdata/`. No builds or test suites run.

## Confidence and gaps

- High: migration correctness on the tested shapes; the list of existing tests to change (from grep of
  `_test.go` for schema version, added tables and `manager`); the SPEC convention.
- Not verified by compiling: that S1 leaves `internal/api` compiling (follows from no signature change and
  additive store/ledger APIs — inference); that `Record<Role,string>` is the only UI type break from the
  regenerated schema (grep found no other exhaustive maps over the widened enums — inference).
- The migration was not timed on a real large v1.6.1 database; the review's 1.4 s / 300k rows stands.
  A dry run on the largest real database before release is listed as a risk.
- Whether task 08 records a `rollover.json`: unknown; S4 has a fallback (9.1).
- `n` in `period.closed` being unchanged on v1.6.1 data "appears to" hold (every role holder gets an allowance
  row); S4's rollover comparison checks it.
- The UX changes in section 13 are this design's wording; the UX owner may polish them.
