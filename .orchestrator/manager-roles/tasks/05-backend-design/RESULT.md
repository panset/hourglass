# Result: 05 backend design for manager roles (revision 2)

Date: 2026-12-07. Status: **done**. Design only; no code, build or test touched.

## Outcome

`BACKEND.md` (this folder) is now one current design. It is aligned with the revised `RULES.md` (T5, T6,
T7, H5, B6 revised, B7, V4, V5) and with `../03-ux-design/UX.md` revision 2. It has:
- a 29-line owner summary;
- sections 1–12 of the brief;
- a UX → API table (7.4);
- a rule → mechanism table (13).

What changed from revision 1:
1. **Vocabulary in the schema.**
   - Tables: `team_token_ledger`, `manager_monthly_tokens`, `transfers (direction, kind own|team)`.
   - Ledger types: `assignment` and `takeback`, which have no underscore so the v1.6.1 UI's generic label
     stays readable (UX §10 request).
   - Team ledger types: `monthly`, `grant`, `assignment`, `takeback`, `expiry`.
2. **New rules.**
   - T5: admin grant to team tokens through the existing grants route with `kind: team`; reason
     required; negative capped at what is left; works for manager-only users.
   - T6: team tokens expire and the amount goes to 0 on role removal.
   - T7: refused while holding a setup, otherwise today's behaviour (hidden, expires at month end).
   - H5: a member with no role stays in the team, with no actions.
   - B6 revised: team-token take-back = `min(net assigned by me into it, their team tokens left)` under
     both values.
   - B7: reason required, in the API, the service and a schema CHECK.
   - V5: `/me.latest_takeback`, with the 7-day window decided by the API.
3. **Take-back.** The formula is redone, with reason codes matching the UX (`never_assigned`,
   `assigned_spent`, `already_taken_back`, `no_balance`, `team_tokens_not_from_you`). There are eight
   worked examples, including the B6 team-token case (E6) and a setting change mid-dialog (E8,
   `setting_changed`).
4. **API reshaped to the screens.**
   - Manager routes: `GET /team` (everything for My team in one call, including day strips via one
     VALUES-joined statement and per-person take-back maximums), `GET /team/ledger`,
     `POST /team/assignments`, `POST /team/takebacks`.
   - Admin routes: `GET /admin/teams`, `GET /admin/teams/{id}/ledger`, `POST /admin/teams/{id}/members`,
     `PUT /admin/users/{id}/manager`, `PUT /admin/teams/{id}/monthly-tokens`.
   - Removed because no screen uses them: `/team/usage`, the `manager_id` parameters, the take-back
     `all` flag.
   - The `manager` access level now means the manager role only. Admins use admin routes.
5. **Old Users page guard (UX open question 3).** The new UI sends `known_roles`. Without it, a roles
   PUT that would drop a stored `manager` is refused with 409 `role_not_shown`. BACKEND.md 9.3 states
   exactly what is refused and what still slips through.
6. **Fallback written up fully (option F, 3.5).**
   - Storage: transfers as `grant` rows with `transfer_id`, a pairing trigger, and an `ADD COLUMN`
     instead of the rebuild.
   - API sub-options: F1 keeps `type: grant` plus a `transfer` object, so no new enum value; F2 maps the
     rows to the new types.
   - It lists the code that must change and what is lost, with an honest comparison table.
7. **The three findings are now explicit build items with tests.** Replace
   `TestPermissions_ManagerIsNotAssignable` (`internal/api/permissions_test.go:1059-1071`) in B3. Add a
   hold guard when a holder is left with only Manager (`internal/api/handlers_admin.go:172-180` guards
   only an empty set) in B3. Make `CountOverdrawn` count acquirers only
   (`internal/store/apiadmin_queries.go:45-55`) in B1.

## Evidence added in this revision

- `decodeJSON` rejects unknown fields (`internal/api/helpers.go:57`). So the new UI must not send
  `known_roles`, `kind` or `manager_take_back` to an old API, and BACKEND.md 9.3 says how it detects one.
- The old My usage page hides its cards on a null balance (`ui/src/pages/usage/index.tsx:156`). The top
  bar reads its balance from `/me` (`ui/src/shell/TopBar.tsx:25,60`). The old Grant button hides on a
  null balance (`ui/src/pages/admin-users/index.tsx:304`).
- `SetRolesRequest` and `GrantRequest` are closed schemas (`api/openapi.yaml:2425,2496`). They gain
  optional properties.
- Revision 1 evidence still holds: migrations, store transactions, ledger and rollover, holds, settings,
  OpenAPI, and the fixture pattern.

## Files changed

`.orchestrator/manager-roles/tasks/05-backend-design/BACKEND.md` (rewritten), `PROGRESS.md`, `RESULT.md`.
Nothing else.

## Commands run

Read-only: `cat`, `sed -n`, `grep`, `awk`, `wc`. One `python3 -I` edit of BACKEND.md's summary section,
inside the task folder. No builds, tests, git writes, network or Docker.

## Open questions for the owner (BACKEND.md section 12)

- **Q1.** Copy the ledger table (recommended), or store transfers as grant rows (F1)?
- **Q2.** Accept the `known_roles` guard, so API scripts must declare it to remove Manager (recommended),
  or rely on a release note only?
- **Q3.** For T7, keep today's behaviour: own tokens hidden and expiring at month end (recommended)?
- **Q4.** Commit the dev-org script under `deploy/dev-org/`?

## Confidence and gaps

- **From memory, not verified here.** Two SQLite behaviours: `DROP TABLE` under foreign keys fires no
  triggers, and `RENAME` carries the `sqlite_sequence` row. The upgrade test asserts both outcomes.
- **Inference.**
  - The ledger size estimate.
  - That the UI is the only cookie-API client.
  - That a v1.6.1 binary refuses a `manager` entry in the pre-approved file.
- **Not checked against the UX review file (04).** Only UX.md revision 2, which incorporates it, was
  read.
- **Not determined.** Whether the per-day VALUES join stays fast at 200 members × a full month. It is
  one indexed scan of the team's debits in P (inference). The B1 test with statement counts and a
  scale case should confirm it.
