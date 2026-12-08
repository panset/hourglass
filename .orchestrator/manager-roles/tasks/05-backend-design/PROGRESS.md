# 05 Backend design — progress

- 2026-12-07 — Read BRIEF, INTENT, RULES, DECISIONS, PLAN, 01 and 02 RESULT. Next: verify the code
  that the design builds on (store migrations, ledger service, rollover, holds, api routes, admin
  handlers, settings, openapi, SPEC).
- 2026-12-07 — Verified code: migrations 0001-0008, store.Open/migrate (per-migration tx, txlock
  immediate, foreign_keys on), ledger pure + service (rollover, first allowance, grant/reset), store
  ledger queries and cache, users/roles, holds.Acquire/AcquireBlock, admin handlers and views, me
  handlers (getMe, ledger view, usage), settings (optional-key precedent D1), openapi enums and closed
  schemas, permissions test (TestPermissions_ManagerIsNotAssignable must be replaced), upgrade fixtures
  README, keycloak realm (4 users), UI ledger label and settings PUT body (skew).
- 2026-12-07 — Decisions: pool = separate append-only pool_ledger + transfers table (not an account
  column on ledger) because every existing ledger query sums by user/period without an account filter;
  personal side keeps new types assign/take_back in the rebuilt ledger; no pool balance cache (sum on
  demand); reporting_lines table with user_id PK (one manager per user enforced by schema); take-back
  setting as optional Settings key manager_take_back (D1 precedent); new access level `manager`.
- Next: write BACKEND.md (sections 1-12 + rule traceability), then RESULT.md.
- 2026-12-07 — Wrote BACKEND.md (sections 0-13: data model with option comparison, full SQL for
  migrations 0009-0011, ledger, rollover, take-back formula with examples E1-E7, permissions, API,
  outside clients, upgrade plan/tests/skew/rollback, dummy org options, build breakdown with MGR-1..12,
  UPG-4, D106-D112, risks Q1-Q15, rule traceability). Fixed the guard citation (auth RoleRoute/AdminRoute,
  internal/auth/middleware.go:144,150).
- 2026-12-07 — Wrote RESULT.md. Task done. Next (for the orchestrator): task 06 review against the UX.
- 2026-12-07 — Coordinator asked for revision 2: align with revised RULES (T5-T7, H5, B6 revised, B7,
  V4, V5) and UX.md rev 2. Read both. Verified: decodeJSON rejects unknown fields
  (internal/api/helpers.go:57), old My usage hides cards on null balance (ui/src/pages/usage/index.tsx:156),
  top bar balance from /me (ui/src/shell/TopBar.tsx:25,60), Grant button hidden on null balance
  (ui/src/pages/admin-users/index.tsx:304).
- 2026-12-07 — Decisions for rev 2: vocabulary in schema (team_token_ledger, kind own|team, ledger types
  assignment/takeback per UX request); manager routes strictly manager-only; admin views under
  /api/v1/admin/teams; per-day series folded into GET /team (one VALUES-joined statement); /team/usage,
  manager_id params and take-back "all" removed; admin grant gains kind=team (T5); roles PUT gains
  known_roles guard (UX Q3); fallback (grant rows) written up as option F.
- Next: rewrite BACKEND.md in place, then RESULT.md.
- 2026-12-07 — Rewrote BACKEND.md as revision 2 (owner summary 29 lines; T5-T7, H5, B6 revised, B7, V4,
  V5 mechanisms; take-back formula and E1-E8 redone; API reshaped to UX section 10 with UX->API table;
  option F fallback written up; three findings as build items; open questions reduced to Q1-Q4).
  Rewrote RESULT.md. Task done.
