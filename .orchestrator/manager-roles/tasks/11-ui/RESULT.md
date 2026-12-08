# 11 (S3) UI: manager roles — RESULT

Date: 2026-12-07. Status: **done** (with the gaps and deviations below). No commits, pushes or tags.

## Outcome
Every screen and dialog of UX.md sections 2 to 7 is built on the S2 API: My team, Teams, the Users, Settings, My usage and Setups changes, the
top-bar balance, navigation and landing. `cd ui && npm run typecheck && npm test`: exit 0, **30 files, 480 tests passed** (baseline 384, +96).
`go build ./...`: exit 0. `ci.sh`, Bazel and e2e were not run (as briefed).

## Files changed
- Shell and shared: `ui/src/routes.tsx`, `shell/{Gate,TopBar}.tsx`, `shell/TopBar.module.css`, `api/{client,types}.ts` (ApiError gains `details`), `components/{AppLink.tsx,index.ts}`, `lib/team.ts`, `test/{mockApi.ts,teamFixtures.tsx}`.
- My team: `pages/team/{index,api,teamModel,MicroStrip,TransferDialogs,PersonDialog,TeamLedger}.ts(x)`, `team.module.css`.
- Teams: `pages/admin-teams/{index,api,teamsModel,dialogs,MoreMenu}.ts(x)`, `teams.module.css`.
- Changed pages: `pages/admin-users/{index,preapprovals}.tsx`, `pages/admin-settings/{index.tsx,form.ts}`, `pages/usage/index.tsx`, `pages/setups/index.tsx`.
- Docs: `docs/ui-notes.md` (new "Manager roles" section); wireframes `docs/wireframes/project/{MyTeam,AdminTeams}.dc.html` (new), `AdminUsers.dc.html` (Teams link, Manager options), `canvas.json`.
- Not edited: `schema.gen.ts`, Go, `api/`, `e2e/`, `deploy/`.

## Tests added (96)
- `lib/team.test.ts`: landing, breakdown, amount parsing, ledger wording (4 gap rules), relation phrases.
- `shell/manager-shell.test.tsx`: nav and landing for the five role combinations; balance for one and two figures; manager-only at /usage; v1.6.1 `session`/`me` samples (from `testdata/upgrade-v1.6.1/responses.json`, copied inline) for a developer and an admin (Teams link hidden without `has_own_tokens`).
- `pages/team/team.test.tsx`: cards, empty/never-set/zero/spent pool, views and sorting, search, No role, ledger, Person details; Assign (validation, success, kind choice, each error code); Take back (read-only reasons, validation, seen_mode, zero-balance warning with enforcement on/off, both kinds, team kind, `exceeds_max`, `nothing_to_take_back`, `setting_changed`, `not_found`).
- `pages/admin-teams/admin-teams.test.tsx`: tree, collapse, search, row actions and More menu, old-API 404, Move/Remove (stale, cycle), Monthly dialog (all live lines and errors), Add people (row states, request body, stale, `not_a_manager`), Add to a team, Manager details.
- `pages/admin-users/manager-users.test.tsx`: Manager box, Team column, old-API absence, role guards (H4 refusal, T6 and T7 confirmations, hold refusal, notice), Grant to team/own (no `kind` sent for own), pre-approval roles.
- `pages/admin-settings/manager-settings.test.tsx`: card, save; old API shows no card and never sends `manager_take_back`.
- `pages/usage/manager-usage.test.tsx`: manager line, breakdown, value-2 note, take-back notice, ledger wording with relations, manager-only My usage and Setups, 6.4 reason.

## Checked live
Scratch API (`hourglassd` built from the tree, scratch DB under this folder, port 8791, no SSO) plus Vite on 5191; port 8080 untouched. I signed in as the local admin and seeded 8 users, a 3-level hierarchy and monthly amounts with sqlite3. Seen: Teams (cards, tree, row actions at 1280 px, 480 px), Users (Manager boxes, Team column, Grant), Settings (Managers card). No horizontal page overflow at 500 px on Teams, Users, Settings. **Not seen live** (only local admin can sign in without SSO): My team, Person details, Assign/Take back, My usage and Setups for a manager, top-bar balance; these rely on tests. Everything stopped, binary and DB deleted (logs kept).
Live findings fixed: the Users Team column wrapped to three lines at 200 px, now 260 px.

## UX.md items built differently, and why
1. **UI-1 vs the preview lines.** The brief says the UI never computes money; UX 4.1/4.2 specify "will have 111.0 tokens left" and "Your team tokens will be 450.0". Built as display-only previews (`previewAfter`, one helper, stated in ui-notes). Decision for you: keep, or drop the two lines.
2. **Person details per-actor split.** UX shows totals ("100 assigned to them (80 by you, 20 by Ana Lead)"); the API gives only per-actor figures, so the dialog lists each ("+ 80 assigned to them by you + 20 assigned to them by Ana Lead") instead of summing.
3. **Teams link for the local admin** is always shown: the TopBar never reads `/me` for the local admin (an existing Gate test requires it), so it cannot detect an old API; the page shows "Teams are not available yet" on a 404.
4. **Users Team column** 260 px, not 200 (wraps otherwise).
5. **Monthly dialog prefill** uses `monthly_next_tokens` (the stored amount per the API description); UX names `monthly_tokens`.
6. **Dates** (e.g. "from Dec 1", "expire Nov 30") use the browser's zone like the rest of the app; the seeded UTC server showed "Dec 31" in PST for a Jan 1 refill.
7. **Disclosure label count** "Show Ana Lead's team (N)" uses `team.member_count`.
8. "Take back" preselects the kind when only one is enabled (design gives no default there).
9. Admin ledger "Granted" row, expired row and zero rows follow the 10-api wording table; `parts.expired_tokens` is shown only when above 0.
10. The More menu may clip at the bottom row of a scrolling table (not seen live, since menu is absolutely positioned inside the scroller); inference.
11. `AdminUsers.dc.html` still draws role selects, not the built checkboxes (already behind before this task).

## Gaps for the API/other tasks
None blocking. `AdminTeamsResponse.people` carries no `has_own_tokens`; the UI derives it from `roles`.

## Confidence and gaps
- Layout of My team, the dialogs and the manager views is verified by tests only, not by eye. The sticky Person column and the 216 px action column were not checked at 1280 px for My team.
- The Gazelle/Bazel `ui/BUILD.bazel` file list was not checked (new files are under globbed `src/`, inference).
- `localStorage` is absent in this jsdom, so expansion persistence is untested (the code guards with try/catch).
