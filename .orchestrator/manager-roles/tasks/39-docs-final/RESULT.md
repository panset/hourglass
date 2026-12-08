# Result, task 39 (final docs pass for v1.7.0)
Status: done. Nothing committed, pushed or tagged. No host ports used.

## Corrections (file: wrong / now)
- docs/decisions.md D114: listed `up, seed, status, down, reset` / now includes `scale` and says `status` reads the live organization (D121).
- docs/decisions.md D115 (7): SPEC wording did not mention the new `/team` field or the hidden-actor rule / now names `team_burn` (D119) and "Another manager" (D116).
- docs/decisions.md D109: no mention of in-period expiry / new (j) points to D117.
- docs/design/manager-roles.md: "planned as v1.7.0, not yet merged" / now confirmed release; Seeing, Taking back, API table row for `GET /team`, MGR-7, MGR-10 now state `team_burn`, "Another manager" (no id) and the in-period expiry/reset rule.
- docs/ui-notes.md: admin Teams line said "same search" only / now states Expand all / Collapse all always shown, no header sorting, pinned header; My team gained the "Another manager", month-start date (exact UTC-11 to UTC+12), top-bar refresh and singular wording notes. The tweak lines (header sort, name-or-email box, expand rule, per-manager button, 1228 px, team_burn) were already correct and match ui/src/pages/team/index.tsx, teamModel.ts and Table.module.css:87.
- docs/progress.md: entry said nothing confirmed, "planned" v1.7.0, D106-D115, "checked so far" before verification / now names v1.7.0, D106-D122, the verification and ci.sh result, scale shape, what is kept as built (D122) and what was not seen in a real browser.
- api/openapi.yaml `GET /team` description (text only): now describes `team_burn`, "Another manager" and the take-back rule. ui/src/api/schema.gen.ts regenerated with the repo's generator (gen-api.mjs); only that comment changed.
- Not changed because correct or not applicable: docs/integrating.md (no `/team` description; the v1.7.0 note is right), docs/deploying.md "Upgrading to v1.7.0", deploy/README.md (already has the scale and status text), docs/SPEC.md (untouched).

## Decisions added
D116 names outside a manager's view; D117 take-back after in-period expiry or reset; D118 My team controls; D119 `team_burn`; D120 pinned header at 1228 px; D121 dummy organization scale shape; D122 kept as built (amount after a month at 0, manager-only sees setup holders, v1.6.1 Users page skew, preview lines, month-start dates UTC-11 to UTC+12). No number clash (grep).

## Checks
- Grep of docs/, api/openapi.yaml, deploy/README.md (SPEC and wireframes excluded) for "Running out first", "Burning fastest", "By managers", Managers view/table, role filter, known_roles, 1100: clean. (The wireframes were not searched; out of scope.)
- `go test ./internal/api/ -run Contract`: ok. `pnpm typecheck` in ui/: exit 0.

## Confidence and gaps
- Statements about code were checked in ui/src (team/index.tsx, teamModel.ts, admin-teams/index.tsx, Table.module.css) and internal/store/teams.go; D116 to D122 wording of dates and the owner's quotes comes from DECISIONS.md and task RESULTs. "Kept as built by the owner's go-ahead" in D122 is an inference from the owner's "Lets merge ... Release v1.7.0".
- Not re-run: ci.sh, e2e, UI tests. Wireframes and UX.md were not edited (out of scope), so the MyTeam wireframe may still show older controls.
