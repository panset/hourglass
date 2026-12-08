# Result: 01 map domain (roles, tokens, usage, storage)

Date: 2026-12-07. Read-only. No commands other than file reads/greps. Files changed: this RESULT.md and PROGRESS.md only.

## Summary (for a designer)

1. Roles today are exactly `developer` and `admin`, stored as a SET per user in table `user_roles` (`internal/store/migrations/0001_init.sql:20-24`); the column has `CHECK (role IN ('developer','admin'))`, so adding `manager` needs a table rebuild migration (SQLite cannot alter a CHECK). The same CHECK idea is repeated in Go (`internal/api/handlers_admin.go:367-378` normaliseRoles), OpenAPI (`api/openapi.yaml:1763`), and pre-approvals (`roles_json`, via `ParsePreapprovalRoles`, `internal/api/preapproval.go:113`). SPEC already reserves a "Manager (future)" column (`docs/SPEC.md:181-194`) and says "`manager` can be added later without a schema change" (`docs/SPEC.md:205`); the CHECK constraint makes that claim false for the SQL layer.
2. Enforcement: route table `internal/api/routes.go:34-92` gives each route an Access level (public, session, role, admin, local-admin, service); `guard` (`internal/api/api.go:166-181`) maps to `auth.RequireRole` / `RequireAdmin` (`internal/auth/middleware.go:55-85`). "role" means "any role at all" (`internal/auth/auth.go:183`). No per-resource checks for team/ownership exist, except holds (owner vs admin force) in `internal/holds/holds.go:303-318`.
3. "Setup deploy" = acquiring a hold: `POST /api/v1/setups/{id}/acquire` (Access role) -> `holds.Service.Acquire` (`internal/holds/holds.go:169`). It refuses only the local admin or a user with zero roles (`:182`). So any new role (manager) would be allowed to acquire today; requirement a) needs a new check there and in `GET /me` `can_acquire` (`holds.AcquireBlock`, `:264`) and the UI Acquire button.
4. Tokens: integer milli-tokens in an append-only `ledger` (types allowance, grant, debit, expiry, carryover, reset; DB CHECK at `0001_init.sql:87`, OpenAPI enum `openapi.yaml:2021`). Balance = sum of current period; cached in `users.balance_mt`. Monthly allowance is ONE global setting `default_allowance` (300 tokens, `internal/settings/settings.go:27,87`) applied to every role holder by `RolloverDue` (`internal/ledger/service.go:353`). There is no per-user or per-role allowance, no transfer, and no pool or "extra tokens" concept. Requirement f) (per-manager start-of-month amount) therefore needs a new place to store it plus a change in `RolloverDue`, `EnsureFirstAllowanceTx` (`service.go:314`), `reset` (uses `cfg.DefaultAllowanceMT`, `service.go:257-283`) and `GET /me` allowance display (`handlers_user.go:128-130`). A new ledger entry type (for assign/transfer) would also need a table-rebuild migration because of the type CHECK and the append-only triggers.
5. Only admins can give tokens: `POST /api/v1/admin/users/{id}/grants` (`handlers_admin.go:237`) with required reason, any non-zero amount (negative allowed), written by `ledger.Service.Grant` (`service.go:243`) as a `grant` entry with `actor_id`; audited as `ledger.grant`. A grant creates tokens from nothing (no source account).
6. Usage figures exist per user only: `GET /api/v1/me` gives balance, `burn_per_hour_tokens`, `burning[]`, `projection`, `projected_runout_at` (`handlers_user.go:51-70,90-190`); `GET /api/v1/me/usage` gives tokens per day (`:569`). All are computed from the caller's id. The admin users list (`/admin/users`, `admin_views.go:202-243`) shows balance, month-to-date burn and burn/hour across users, but NOT projected run-out or per-day series. Reuse needs the logic factored out of `getMe`/`getMyUsage` to take a user id.
7. Storage: one SQLite file; numbered embedded SQL migrations `internal/store/migrations/NNNN_name.sql`, applied at start in a transaction each, tracked in `schema_migrations` (`internal/store/store.go:252-290`); newer-than-binary DB refuses to start (`:262-268`). Latest is 0008 (`0008_reported_weights.sql`, ALTER TABLE ADD COLUMN example). Config file has no users/roles/tokens keys except `preapproved_users_file` (roles per email) and `admin_password`; allowance lives in the DB settings.
8. API clients: integration API (`/api/v1/integration/*`) exposes no roles or balances to service tokens; but webhook/hook events carry `user.roles` (`docs/integrating.md:564`, `pkg/hourglass/types.go:77` comment says "developer", "admin"), and `GET /api/v1/session` returns `roles` (`internal/auth/session.go:182-194`). New role strings would reach hooks/clients; existing consumers must tolerate an unknown value.
9. Conventions: SPEC ids by prefix (UI, WGT, LED, HOLD, AUTH, SET, ADM, PRE, MET, BRAND, INT, SVC, RULE, EXT, UPG, ...); decisions in a table row `| D<n> | date | decision | why | by |`, highest is D105 (`docs/decisions.md`, last row). SPEC out-of-scope list explicitly defers "The manager role and team budgets" and "token transfers between users" (`docs/SPEC.md:494-496`); no mention of hierarchy or reportees anywhere.
10. Hierarchy (c, e) has no precedent in the schema: there is no manager/reports-to column, no team table. Tree view of usage needs a new table or column plus recursive queries (SQLite supports recursive CTEs; inference).

## 1. Roles and auth

- Roles: `developer`, `admin` (`internal/store/users.go:20-21`). "Unassigned" = zero rows in `user_roles`. Role stored in Hourglass, not the IdP (`docs/SPEC.md:179`).
- Set per user: PK `(user_id, role)` (`0001_init.sql:20-24`); `SetUserRoles` replaces the whole set (`internal/store/users.go:181-192`), `GetUserRoles` (`:173`), `AllUserRoles` (`internal/store/apiadmin_queries.go:90`).
- Assignment: only via admin API `PUT /api/v1/admin/users/{id}/roles` (`handlers_admin.go:120`), pre-approvals by email (`POST /api/v1/admin/preapprovals`, and optional `preapproved_users_file`, default role developer `internal/app/preapproved.go:163`), and the local admin row gets `admin` at creation (`users.go:107-119`). No SSO claim mapping, no config-file role per user.
- First OIDC sign-in: user pending, no role (`users.go:70`; SPEC `:198`). A non-empty role set approves and credits first allowance (`grantRolesTx`, `preapproval.go:137-160`).
- Guards in role-change: cannot demote local admin, self-demote, or last admin; cannot clear roles while holding a setup (`handlers_admin.go:150-182`).
- Middleware: `Authenticate` (session) then per-route `guard` (`api.go:166-181`): `RoleRoute`, `AdminRoute`, `ServiceRoute`. `RequireRole` = active + >=1 role (`middleware.go:55-67`, `auth.go:183`); `RequireAdmin` = has `admin` (`middleware.go:71-85`). CSRF on state-changing methods (`routes.go:27-33`). Contract test ties `routes` to `api/openapi.yaml` (`x-roles`: admin 23, role 8, public 11, service 5, session 2, local-admin 1). Any new route must be added to both.
- Per-handler checks: hold release checks owner/admin in the service (`holds.go:303-318`). `policies/` is NOT an authz policy dir: it holds the default metering policy plugin (`policies/default/default.go`), unrelated to roles.
- UI: `isAdmin(session)` = `roles.includes("admin")` (`ui/src/shell/session.tsx:86`); pages declared in `ui/src/routes.tsx:15-23` with an `admin?: boolean` flag; Gate sends admin to /setups, others to /usage (`ui/src/shell/Gate.tsx:44`). Admin Users page: `ui/src/pages/admin-users/index.tsx` (role checkboxes, grant, reset, reject).

## 2. Setups, deploy/acquire

- A setup is a named, labelled, priced lab resource (`setups`, `setup_labels`; SPEC `:23-30`). Hourglass does NOT deploy anything itself (SPEC `:51-52`); "deploying a setup" in the owner's words maps to acquiring (holding) a setup, which starts metering.
- Endpoints: `GET /api/v1/setups` (role), `POST /api/v1/setups/{id}/acquire` (role), `POST /api/v1/holds/{id}/release` (role; owner, or admin with force) (`routes.go:64-66`). Admin CRUD: `POST/PUT/DELETE /api/v1/admin/setups[/{id}]` (`:76-78`).
- Acquire guard: `holds.Service.Acquire` (`holds.go:169-260`): user exists, >=1 role, not local admin (`:182`), setup exists/enabled/free, then `AcquireBlock` (enforcement + balance <= 0, hold limit) (`:264-275`). `GET /me` returns `can_acquire`/`cannot_acquire_reason` from the same function (`handlers_user.go:176-178`).
- UI: Setups page `ui/src/pages/setups/` with Acquire dialog (D105).
- Consequence (fact): a user whose only role is a new `manager` would pass `len(roles) == 0` and could acquire. A manager who is also developer or admin: requirement a) says managers cannot deploy, so role combination semantics (one role vs a set) need a decision.

## 3. Tokens

- Unit: milli-tokens, 1000 per token (`internal/metering`, `MilliPerToken`). 1 token = weight-1 setup for 1 hour at 1x multiplier (SPEC `:21`).
- Ledger: table `ledger` (`0001_init.sql:80-96`): `user_id, period (YYYY-MM), type, amount_mt, hold_id, actor_id, reason, created_at`; triggers forbid update/delete/replace (`0001`, `0002`); `0006` added `rollup_count` and a compaction exception for old debits. Entry kinds in Go `internal/ledger/ledger.go:20-31`. Labels shown in UI ledger view built in `ledgerView` (`handlers_user.go:330`).
- Start-of-month allowance: global `default_allowance` in the `settings` table, key `KeyDefaultAllowance` (`internal/settings/settings.go:27`), default 300 tokens (`:87`), editable at `PUT /api/v1/admin/settings` (ADM-2) and applied "from the next reset". Not per role, not per user. `labels_json` on users is "reserved for allowance rules" but unused (`SPEC.md:322`).
- Rollover: the collector calls `Ledger.RolloverDue` each poll (`internal/collector/collector.go:273`), implemented at `internal/ledger/service.go:353-436`: for each missed period, one transaction, for every user from `ListRoleHolders` (`internal/store/ledgersvc_queries.go:27-33`: non-local users with any role), write expiry (positive closing) or carryover (negative closing) then an allowance of `cfg.DefaultAllowanceMT` (`ledger.go:113-123`), skipping if the allowance entry already exists. Emits `period.closed` event. Note: every role holder (including a future manager role) would automatically receive the global allowance.
- First allowance: `EnsureFirstAllowanceTx` (`service.go:314-350`) when a user first gets a role, once per period.
- Top-ups/grants: admin grant only (`ledger.Grant`, `service.go:243`; handler `handlers_admin.go:237`), reset to default allowance (`:251`, `handlers_admin.go:286`). No transfers (explicitly out of scope, `SPEC.md:496`). No concept of "extra" or reserved token pool.
- Audit: each grant/reset writes `audit_log` rows `ledger.grant` / `ledger.reset` (`service.go:257-310`; vocabulary list at `handlers_admin.go:20-33`).
- Can an admin give tokens to one user today? Yes: `POST /api/v1/admin/users/{id}/grants` body `{amount_tokens, reason}` (not for local admin or role-less user, `service.go:222-241`).

## 4. Usage figures

- Tokens left: `balance_tokens` in `GET /api/v1/me` (`meJSON`, `handlers_user.go:51-71`; computed from ledger sums `:114-135`).
- Burning now: `burn_per_hour_tokens` and `burning[]` (per active metering hold, weight x current multiplier via `metering.HourlyCostMT`, `metering.go:148`) (`handlers_user.go:150-165`).
- Projected run-out: `projection` (`date|not_this_month|not_burning`) and `projected_runout_at`, via `metering.ProjectedRunOut(balance, last-24h debits, now)` (`metering.go:156`, call at `handlers_user.go:176-184`).
- Tokens per day: `GET /api/v1/me/usage?period=` returns `days[{date, debited_tokens}]`, `total_debited_tokens`, `available_periods` (`handlers_user.go:569-632`).
- All are caller-scoped (`userCaller`). Admin cross-user view exists only as list columns in `GET /api/v1/admin/users`: balance, overdrawn, month_to_date_burn, burn_per_hour, active_holds (`adminUserView`, `admin_views.go:171-188,202-243`; `LedgerStats` query `internal/store/apiadmin_queries.go:30`). It has no projected run-out and no daily series. Also `GET /api/v1/setups` shows each holder's balance to any role (SPEC `:187`).
- Therefore (inference): a manager view for reportees can reuse the `getMe` / `getMyUsage` computations if they are lifted to functions taking a user id; the data is all in the ledger/holds tables.

## 5. Storage and upgrade

- DB: one SQLite file (WAL), SPEC `:318-320`; schema = embedded `internal/store/migrations/*.sql` (`store.go:26-27`).
- Mechanism: `loadMigrations` (`store.go:229`), `migrate` (`:252`): create `schema_migrations(version,name,applied_at)`, run each pending file in a transaction and record it; refuse a DB newer than the binary (`:262-268`). Read-only open requires versions to match (`:144-176`).
- Examples: `0008_reported_weights.sql` (two CREATE TABLE + `ALTER TABLE usage_samples ADD COLUMN weight_source`, `ALTER TABLE setups ADD COLUMN weight_override`); `0007_preapprovals.sql` (new table); `0004` (DROP COLUMN); `0006` (ADD COLUMN, triggers, indexes). Migrations are additive and tolerate old rows. No existing migration rebuilds a table with a CHECK change; that would be a first.
- Upgrade tests: `internal/api/upgrade_compat_test.go` (uses `testdata/upgrade-d96a950` DB + responses + openapi), `upgrade_v110_compat_test.go`, `internal/app/upgrade_test.go`, `upgrade_v110_test.go`; response snapshot `internal/api/testdata/led11_pre_change_responses.json`. UPG requirement ids cover this (docs/design/ledger-labels-onboarding.md "Compatibility").
- Config (`internal/config/config.go:110-130`): `listen, database, session_key, timezone, admin_password, oidc{...}, provider, pressure, metering, hooks, seed, preapproved_users_file, ui, cors, metrics, tls, branding`. Nothing for users/roles/tokens apart from `preapproved_users_file` (`users[{email, roles}]`, `internal/app/preapproved.go:21-31`) and `admin_password`. `seed` covers setups and rate rules only (`internal/app/seed.go:27-49`; sample `deploy/seed.sample.yaml`). Allowance is a DB setting, documented at `docs/deploying.md:192`.
- Relevant risk (fact): `user_roles` CHECK and `ledger.type` CHECK are in the 0001 DDL; both block new values without a rebuild.

## 6. API surface (from `internal/api/routes.go:34-92`)

| Method path | Who | Handler |
|---|---|---|
| GET /api/v1/session | session | internal/auth (session.go:182) |
| GET /api/v1/me | role | getMe handlers_user.go:90 |
| GET /api/v1/me/holds | role | listMyHolds :194 |
| GET /api/v1/me/ledger | role | listMyLedger :449 |
| GET /api/v1/me/usage | role | getMyUsage :569 |
| GET /api/v1/pressure | role | getPressure :634 |
| GET /api/v1/setups | role | listSetups :787 |
| POST /api/v1/setups/{id}/acquire | role | acquireSetup :930 |
| POST /api/v1/holds/{id}/release | role (owner/admin) | releaseHold :959 |
| GET /api/v1/admin/users | admin | listAdminUsers handlers_admin.go:49 |
| PUT /api/v1/admin/users/{id}/roles | admin | setUserRoles :120 |
| POST /api/v1/admin/users/{id}/reject | admin | rejectUser :201 |
| POST /api/v1/admin/users/{id}/grants | admin | grantTokens :237 |
| POST /api/v1/admin/users/{id}/reset | admin | resetBalance :286 |
| GET/POST/DELETE /api/v1/admin/preapprovals[/{id}] | admin | internal/api/preapproval.go |
| GET/PUT /api/v1/admin/settings | admin | getSettings/updateSettings :853/:865 |
| GET /api/v1/admin/audit | admin | listAudit :933 |
| /api/v1/admin/setups, rules, collector, service-accounts... | admin | handlers_admin.go, handlers_service.go |
| /api/v1/integration/* (pressure, deployments, state, holds release, weights) | service token + scope | handlers_integration.go |

- External-client exposure: `roles` in the session JSON and in webhook `user.roles` (`docs/integrating.md:564`); OpenAPI role enum `[developer, admin]` (`openapi.yaml:1763`) and ledger type enum (`:2021`) are closed enums in the published spec, so generated clients may reject unknown values (inference). `adminUserView` and `meJSON` have required-field lists (`openapi.yaml:1885`); adding fields is additive, changing or removing is not. Integration routes expose no balances or roles (`docs/integrating.md:631`).

## 7. Conventions

- Requirement ids: bullets `- **PREFIX-n** text` in `docs/SPEC.md` sections (e.g. AUTH `:211`, LED `:258-265`, ADM `:267-272`, UI `:285+`); design docs add ids (PRE, UPG, WGT, BRAND, SVC, INT, CMP) in `docs/design/*.md`. Prefixes seen: UI, WGT, LED, HOLD, AUTH, SET, ADM, PRE, MET, BRAND, INT, SVC, RULE, EXT, UPG, CMP.
- Decisions: one table row per decision in `docs/decisions.md`: `| D<n> | date | **bold headline.** (a)(b)... why | by |`; highest is **D105** (2026-12-02). Owner-directed work gets a design doc in `docs/design/` (e.g. `branding.md`, status line "implemented ... (D102)") and wireframes in `docs/wireframes/project/*.dc.html`.
- Also tracked: `docs/progress.md`, `docs/ui-notes.md`, `.orchestrator/` per job (D3).
- Managers/teams/hierarchy/delegated tokens: SPEC mentions "Manager (future)" column (`:181-194`: grant tokens "Within own team", "See team usage, move tokens between team members"), out-of-scope note (`:494`), and `decisions.md` has one match on "team" in D80 context (line 88, unrelated to hierarchy). No decision about hierarchy exists. Reuse note: the SPEC's future-manager column differs from the intent (SPEC manager can acquire; intent says cannot).

## Commands run
Only `ls`, `grep`, `sed`, `cat`, file reads. No builds, tests or writes outside this folder.

## Confidence and gaps
- High confidence: roles, guards, acquire, ledger, rollover, settings, migrations mechanism, route list (read directly).
- Not verified: UI behaviour in detail (only manifest and session helper read; Setups/Usage page code not read); full list of other places that hard-code the two roles (grep showed handlers_admin.go, holds.go, middleware.go, handlers_user.go:802 `isAdmin`, store consts; test files not examined); `docs/progress.md`, `ui-notes.md`, `docs/design/*` other than headers; collector internals around rollover timing; how e2e fixtures create users; whether `GET /api/v1/admin/audit` filters by action (not read).
- Inference only: recursive CTE suitability, client breakage on unknown enum values, SQLite rebuild being the first CHECK-changing migration (I saw no earlier one in 0001-0008).
- `hourglass.yaml`: the repo's config sample is `deploy/config.sample.yaml`; I did not open it, keys taken from `internal/config/config.go`.
