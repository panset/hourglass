# 07 Backend rev 3: progress

- 2026-12-07 — Read BRIEF, INTENT, RULES, DECISIONS (GO-AHEAD), BACKEND rev 2, BACKEND-REVIEW, UX rev 2.
  Next: verify the code facts the rewrite depends on (migration runner, tests hard-coding schema 8,
  AcquireBlock callers, SPEC table read by permission tests, RolloverDue, AppendLedger columns).
- 2026-12-07 — Verified code facts: runner one tx per file (`internal/store/store.go:270-285`); schema-8
  assertions in 9 existing tests (store, app); AcquireBlock callers `internal/api/handlers_user.go:112,179`;
  `Record<Role,string>` maps at `ui/src/pages/admin-users/index.tsx:17`, `preapprovals.tsx:11` break tsc when
  the Role enum grows; settings marshal iterates keyOrder (`internal/settings/settings.go:36,379`), so a key
  added in S1 would leak into GET /admin/settings before S2 updates openapi.
- 2026-12-07 — Decision: docs/SPEC.md is NOT edited. Evidence: decisions D2, D40, D79 (`docs/decisions.md:10,48,87`)
  say SPEC.md is a copy of an outside source and spec edits are recorded as a decision entry; git log shows
  only 2 commits touching it. The permission test parses only the Unassigned/Developer/Admin cells
  (`internal/api/permissions_test.go:1166-1168`), so S2 can update capMatrix without a SPEC edit. This
  replaces the review's "S2 owns the SPEC roles table" (R4) and removes a shared file.
- 2026-12-07 — Decision: take-back setting lives in a new `internal/settings/managers.go` (S1), composed into
  the API's settings JSON by S2, so S1 stays green without touching openapi.
- 2026-12-07 — Scratch: single migration `scratch/0009_manager_roles.sql` applied in one tx to the
  reviewer's v1.6.1-shaped db and to a fresh 0001–0008 db: integrity and FK checks clean, ledger rows and
  ids identical, seq kept (5), index+trigger SQL of ledger/user_roles byte-identical to a v8 db; injected
  FK violation rolls back everything (user_roles CHECK unchanged, no new tables). O3 first-credit predicate
  tested (`scratch/o3.sql`).
  Next: write BACKEND.md revision 3.
- 2026-12-07 — Wrote BACKEND.md revision 3 (sections 0–16): single migration with tested SQL (embedded text
  diffed equal to scratch file), R1–R13 folded in, S1–S8 breakdown with owned paths, two stated shared-file
  regions, existing tests per task, UX-changes section, rejected options, risks, review response.
- 2026-12-07 — Decisions while writing: R3 precondition made required (new routes, no old client);
  `hierarchy_too_deep` code for R7; errors gain an optional `details` object; T6 deletes the monthly amount
  row so "never set" returns; rollover gets `rolloverMu`, an in-tx re-check and `n` = people with rows, so
  inline rollover cannot duplicate `period.closed`; `GET /team` and `GET /admin/teams` also call
  EnsureRolledOver; Person details shows email (orchestrator's "managers see email").
  Next: RESULT.md, then report.
- 2026-12-07 — RESULT.md written. Task done; nothing next.
