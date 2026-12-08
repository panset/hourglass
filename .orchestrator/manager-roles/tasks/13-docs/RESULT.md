# 13 (S5) Docs — RESULT

Date: 2026-12-07. Status: done. No commits, pushes or tags.

## What was done
- `docs/decisions.md`: D106-D115 appended (owner-directed for D106, D109, D114; D115 lists the `docs/SPEC.md` edits for the owner to apply upstream).
- `docs/design/manager-roles.md` (new): asks a-f, rules, MGR-1..13 and UPG-4, data model, API list, take-back formula with two worked examples, upgrade notes. `docs/` is exempt from `tools/check_spdx.sh` (line 8 of that script), so it carries no header.
- `docs/deploying.md`: "Upgrading to v1.7.0 (manager roles; migration 0009)" before "Data retention".
- `docs/integrating.md`: a bullet in "If you already run an integration" and a paragraph in "React to events".
- `pkg/hourglass/types.go`: comment on `User.Roles` only.

## Evidence for behaviour statements (path:line)
- manager role, `IsAcquirer`: `internal/store/users.go:24,32`; manager-only cannot acquire: `internal/holds/holds.go:185`.
- Migration copies user_roles and ledger, one file, one transaction: `internal/store/migrations/0009_manager_roles.sql:1-20`; migration tests: S1 RESULT (`internal/store/migrate0009_test.go`).
- Newer-schema refusal: `internal/store/store.go:276`.
- Routes and access levels: `internal/api/routes.go:69-72,79-83`; role route `:74`; manager gate `internal/auth/middleware.go:166`.
- Take-back formula and reason codes: `internal/ledger/team.go:168,179`; team rollover `:201`; reason max 500 `:88`.
- Chain cap 63, cycle/too-deep errors: `internal/store/teams.go:36,45,48`.
- H4 (has_team_members), T6 expiry on role removal: `internal/api/handlers_admin.go:150-156,187-195`.
- Setting key and default: `internal/settings/managers.go:19`; PUT optional `internal/api/handlers_admin.go:1047`.
- Inline rollover, assign/take back/grant/monthly/expire: `internal/ledger/service.go:600,616,658,668,856,915,975`; rollover under lock `:70,388`; allowance to acquirers only `:435`; `period.closed` users = people with rows `:466-475`.
- Request bodies: `internal/api/handlers_team.go:987-997` (assign/take-back, `seen_mode`), `:1346-1349` (add people), `:1455-1458` (manager set); monthly-tokens response `:1533-1584`.
- Take-back notice 7 days: `internal/api/handlers_user.go:107`. Audit names: `internal/api/admin_common.go:33`, `handlers_admin.go:39-45`.
- Time/disk figures: `tasks/06-backend-review/BACKEND-REVIEW.md` section 5.1 (1.4 s for 300k rows; 61 to 78 MB; WAL about the copy size). The "about twice the database" free-disk figure is from BACKEND.md 2.4.
- Other claims (D107 rationale, D111-D112 owner confirmations, D109 (i)) come from DECISIONS.md, RULES.md and BACKEND.md.

## Commands
- `go build ./...` after the comment edit: exit 0.

## Confidence and gaps
- D113 and D114 record decisions whose artifacts do not exist yet in the tree: `deploy/dev-org/`, `internal/app/upgrade_v161_test.go` and `internal/api/upgrade_v161_compat_test.go` (tasks S4, S7). Their text says the tests and tooling are built by other tasks only for D114; re-check D113's "API-level checks (task S4)" once S4 lands.
- The release number v1.7.0 comes from BACKEND.md; it is not tagged and the owner has not confirmed it.
- "An older binary appears to refuse `manager` in a pre-approved users file" is inference (BACKEND.md 8), not run.
- Mixed-image behaviour (v1.6.1 UI with the new API) is from the design review, not run.
- UI page names and labels are deliberately not cited: the UI task is still editing `ui/src` and `docs/ui-notes.md`.
- Free-disk "twice the file" is the design's estimate; the measurement shows the kept growth and WAL size only.
- `docs/progress.md` was named in BACKEND.md S5 but not in this brief's scope; not edited.
