# Result: 06 independent review of the manager-roles backend design

Date: 2026-12-07. Status: **done**.

## Outcome

`BACKEND-REVIEW.md` (this folder) reviews `../05-backend-design/BACKEND.md` revision 2.

**Verdict: approve with required changes.**

| # | Severity | Required change |
|---|---|---|
| R1 | blocker | Merge migrations 0009, 0010 and 0011 into one file. Today a failed 0011 (disk full, foreign-key re-check, killed copy) leaves the database at version 10. The new binary keeps failing on it, and v1.6.1 refuses it (`internal/store/store.go:265-268,270-285`), so the only way back is restoring a backup. |
| R2 | should fix | Drop the `known_roles` guard. Its premise is false: the v1.6.1 Users page keeps roles it does not display (`ui/src/pages/admin-users/index.tsx:27,71`). |
| R3 | should fix | Add a precondition (`expected_manager_id`) to Move, Remove and Add people. A stale Remove otherwise detaches someone from their *new* manager, and Add people moves people silently. |
| R4 | should fix | Fix the build breakdown (details below). |
| R5 | should fix | Monthly team tokens: the API must say whether saving credits now, and whether an amount was ever set. Give an immediate credit after T6 followed by the role being given back. |
| R6 | should fix | Dummy organization: make it survive a Keycloak restart (no Keycloak volume today, so a re-run duplicates every user). Make the script verify the issuer, because port 8080 is shared with a standing local instance. |

Build-breakdown problems behind R4:
- B2's `AcquireBlock` signature change breaks compilation of `internal/api`, which belongs to B3.
- The SPEC "Roles and permissions" table is a test input of `permissions_test.go`, which B3 changes, but
  the table is owned by B7.
- `internal/app/upgrade_v110_test.go` hard-codes schema 8 and the exact set of added tables, and no task
  owns it.
- `AppendLedger` must gain `transfer_id`.

Minor findings R7–R13: the depth-64 cap makes the cycle check unsound past 64 levels; Assign and Take back
fail in the midnight window before the rollover; `seen_mode` is checked for the team kind, where the mode
has no effect; `/me` allowance fallback; "T7 exactly as today" is not quite true; the rebuild re-checks
foreign keys and leaves free pages in the file; P must be read inside the transaction; unused API surface.

Rulings the addendum asked for:
- **Ledger rebuild vs F1:** ship the rebuild, merged into one migration with the rest (R1). F1's costs are
  permanent and silent; the rebuild's risks are measured and become fail-safe with R1. BACKEND-REVIEW 5.1
  lists what would change my mind.
- **`known_roles`:** drop it. It is not needed against the old page, does not cover the stale-data hazard
  in the new UI, and turns valid role-replacing script calls into 409s. If a guard is still wanted, use an
  optional generic `expected_roles`.
- **SSO claim:** confirmed. Option C touches only the repo's dev Keycloak and needs no Hourglass SSO
  change, with R6's two corrections.

## Evidence

All are scratch checks, under `scratch/` in this folder:
- **Proposed SQL.** 0009–0011 were extracted from BACKEND.md and applied with foreign keys on, each in
  `BEGIN IMMEDIATE`, using sqlite3 3.54.0. The driver, modernc v1.62.0, embeds SQLite 3.54.1. The
  database had v1.6.1's schema and a compaction gap (`seq=5`, max id 1).
  - All rows were kept and `seq` stayed 5.
  - All 5 old indexes and 3 triggers came back.
  - `integrity_check` and `foreign_key_check` were clean.
  - The append-only triggers and the compaction exception work.
  - The CHECK rejects an `assignment` row without `transfer_id`.
  - The next id is 6.
- **Sequence lines.** Removing the design's `sqlite_sequence` lines drops `seq` to 1, so the lines are
  required.
- **Interrupted 0011.** With no COMMIT, the old table, triggers and `seq` are intact.
- **0011 without 0010.** The rename fails with "no such table: main.transfers".
- **Empty ledger.** Works.
- **Size.** A 300k-row ledger rebuilds in 1.4 s, and the file grows from 61 to 78 MB (5,202 free pages).
  F1's `ADD COLUMN` takes 0.01 s.
- **Code read.** The code behind every claim is cited `path:line` in BACKEND-REVIEW.md. The main ones:
  - `internal/store/store.go:118-141,252-288`, `internal/store/migrations/0001-0008`
  - `internal/store/ledger.go:57-162`, `internal/store/ledger_compaction.go:150-215`
  - `internal/ledger/service.go:185-435`
  - `internal/holds/holds.go:169-275`
  - `internal/api/handlers_admin.go:140-198,367-382`, `internal/api/preapproval.go:113-150`
  - `internal/api/handlers_user.go:57-190`, `internal/api/admin_views.go:197-240`
  - `internal/auth/middleware.go:60-160`, `internal/auth/auth.go:173-187`
  - `internal/api/permissions_test.go:609-633,1059-1070,1142-1170`
  - `internal/app/upgrade_v110_test.go:205-237`, `internal/store/store_test.go:988`
  - `ui/src/pages/admin-users/index.tsx:15-34,71,304`, `ui/src/pages/admin-users/preapprovals.tsx:66`
  - `ui/src/pages/usage/index.tsx:36-51,156`, `ui/src/pages/setups/index.tsx:44-55`
  - `deploy/compose.bundled.yaml:40-102`, `deploy/README.md`, `docs/SPEC.md:178-205`
  - the tag `v1.6.1` (`91982db`)

## Files changed

Only this task folder: `BACKEND-REVIEW.md`, `PROGRESS.md`, `RESULT.md`, and `scratch/` (the extracted SQL,
`seed.sql`, `run.sql`, `f1.sql` and the scratch `.db` files).

## Commands run

All read-only, except writes into `scratch/`:
- `sqlite3` to build and migrate the scratch databases, as described above;
- `grep`, `sed` and `git tag` / `git rev-parse` on the repo.

No build and no test suite.

## Confidence and gaps

- **High:** the SQL behaviour, which I verified on the same SQLite minor version. Also the R2 premise,
  R4's compile and test coupling, and R6's missing Keycloak volume, which I verified in the code and
  config.
- **Not run through the Go driver.** The migrations ran in the CLI, not through modernc's multi-statement
  `ExecContext`. That appears equivalent (0001 already uses multi-statement files), but B1's tests must
  prove it.
- **Real ledger sizes are unknown.** The 300k figure is synthetic, with one user and one hold. The time on
  a real, multi-index-heavy ledger appears to scale linearly, but that is inference.
- **Not read in full:** `UX-REVIEW.md` (read the API-related lines and Q8), `UX.md` §1 and §9, and
  `docs/integrating.md` (I relied on BACKEND 8's claim that the integration API exposes no ledger or
  roles).
- **Not checked:** the old TopBar null-balance claim (`ui/src/shell/TopBar.tsx:60`) and the old settings
  page's fixed keys (`ui/src/pages/admin-settings/index.tsx:255`). I accepted BACKEND's citations for
  both.
- **Inference:** that the old UI is the only practical consumer of `LedgerEntryType` (cookie-authenticated
  route), and whether a real deployment holds hand-edited, foreign-key-violating rows (R12).
