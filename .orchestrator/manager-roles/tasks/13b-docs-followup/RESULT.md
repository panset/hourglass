# 13b Docs follow-up: RESULT

Date: 2026-12-07. Status: done. No builds, tests, Docker, commits or pushes. Files changed: `docs/progress.md`, `docs/decisions.md` (rows D112, D113, D114 only), and this folder.

## Corrections
Note: in the file D113 is the v1.6.1 fixture and D114 the dummy organization (the brief has them the other way round). I edited by content.

1. `docs/decisions.md` D113, test description.
   - Before: "The migration test opens a copy and checks ... the API-level checks (task S4) compare the responses...", and "The migration test is `internal/store/migrate0009_test.go`."
   - After: names all three test files and what each checks; lists the fixture contents (136 responses, recorder, README); says the independent image check had not run; "openable by v1.6.1" marked inference.
   - Truth: `internal/store/migrate0009_test.go:385` (TestUPG4_Migration0009OnV161Fixture), `internal/app/upgrade_v161_test.go:120,258,382,492`, `internal/api/upgrade_v161_compat_test.go:254,324,388,411,570`; `testdata/upgrade-v1.6.1/README.md`; `tasks/12-upgrade-tests/RESULT.md` (136 of 136).
2. `docs/decisions.md` D114, ports and mechanics.
   - Before: "ports 18080 and 18081, so the standing instance on 8080 is not touched ... The tooling is built by a separate task".
   - After: compose project `hourglass-devorg`, 127.0.0.1 ports 8090 (Hourglass) and 8095 (Keycloak), `dev-org.sh up|seed|status|down|reset`, `seed.py` via real API and OIDC only, identity guard, idempotence by tagged reasons, pressure set in the simulator; the tooling is built and run; development only.
   - Truth: `deploy/README.md:51-60`, `deploy/dev-org/` (compose.yaml, dev-org.sh, seed.py), `tasks/15-dev-org/RESULT.md`. The head count (ten people plus one developer, 11 in all) was already right.
3. `docs/decisions.md` D112(b).
   - Before: "only active people with a role can be placed".
   - After: "... can be placed or moved ... (they can then only be removed)".
   - Truth: `tasks/10-api/RESULT.md` deviation 9 (Move applies I6).
4. `docs/progress.md`: new section "Manager roles, teams and team tokens (owner-directed, 2026-12-07)" before "Milestones", in the form of the earlier feature sections (Built / Not finished); "Last updated" is now 2026-12-07. Test and verification status stated as what is known: ci.sh, full e2e and independent verification had not run.

## Checked and left alone (statements that hold)
- D106-D111, D115, design doc, deploying "Upgrading to v1.7.0", integrating notes: code references exist at the cited places (`internal/store/users.go:32`, `internal/holds/holds.go:185,272`, `internal/ledger/team.go:168,179,201`, `internal/ledger/service.go` EnsureRolledOver/teamWrite/RolloverDue/SetMonthlyTokens/ExpireTeamTx, `internal/store/teams.go:36`, `internal/settings/managers.go:19`, `internal/store/store.go:276` message text, take-back notice 7 days `internal/api/handlers_user.go:107`, migration tables `internal/store/migrations/0009_manager_roles.sql`). Reason codes, nine routes, the `EnsureRolledOver` calls in the team, admin team and role routes (`handlers_team.go:477,1154`, `handlers_admin.go:155`) match.
- D115 SPEC line numbers (181, 205, 494) match `docs/SPEC.md`.
- The v1.6.1 UI blank label for `manager` in the pre-approved list is confirmed: `git show v1.6.1:ui/src/pages/admin-users/preapprovals.tsx` line 11 and 66 (`LABEL[r]` has no `manager` key).
- The 10-api deviations 1 to 12 and the 11-ui deviations concern shapes and UI details these documents do not state (flat `AdminUser.team`, `direction`/`expiry_cause`, optional YAML fields, Teams link for the local admin, preview lines); no sentence in the files in scope contradicts them. `docs/ui-notes.md` is out of scope.

## Release number v1.7.0: every place
Docs (change in one pass): `docs/deploying.md:754` (heading; its anchor is not linked elsewhere), `docs/integrating.md:34`, `docs/design/manager-roles.md:3` and `:98`, `docs/decisions.md:116` (D108). `docs/progress.md` says "planned as `v1.7.0`" in the new section (one place).
Outside docs (not mine to edit): `api/openapi.yaml:2141,2321,2325,2328,2333,2340,2352,2435,2508,2820,2930,3020`; `ui/src/api/schema.gen.ts:1402,1558,1560,1562,1565,1569,1579,1650,1695,1962,2050,2123` (generated from the YAML; regenerate); `ui/src/shell/TopBar.tsx:29`, `ui/src/pages/admin-users/preapprovals.tsx:28`, `ui/src/pages/admin-users/index.tsx:18,333`, `ui/src/pages/admin-settings/form.ts:21`; tests `internal/api/settings_reported_weights_test.go:229`, `admin_users_test.go:129`, `admin_system_test.go:161`, `user_test.go:74`, `upgrade_v110_compat_test.go:299,301`. Also `.orchestrator/` files (not searched).

## Confidence and gaps
- Not run: anything. Statements about e2e and ci.sh in progress.md are taken from `tasks/14-e2e/PROGRESS.md` (managers spec in progress) and the builders' RESULTs.
- Finding for the owner: `testdata/upgrade-v1.6.1/` contains `hourglass.sqlite3-shm` and `-wal`, but its README says "no WAL file"; `testdata/upgrade-v1.1.0/` has untracked -shm/-wal too (git status). They look like test-run leftovers. I did not touch testdata.
- Also: `deploy/dev-org/__pycache__` exists (untracked, probably should not be committed).
- UI wording and layout were not checked against the running UI; the docs in scope hardly state any.
