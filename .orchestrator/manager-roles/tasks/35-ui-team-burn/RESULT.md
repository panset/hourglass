# 35 UI: team burn on a manager's row (done)
## What
- ui/src/pages/team/index.tsx `burningCell`: team line "Team: X tokens / h · N person/people" (formatRate, plural) from `team_burn`; manager-only (no developer role) with a team_burn shows only that line or "Team not burning"; manager+developer keeps own burn first, no team line when idle; "Not burning" then the team line when only the team burns.
- ui/src/pages/team/teamModel.ts `sortValue`: rows with team_burn sort by `total_burn_per_hour_tokens`; null when neither own nor team burns, so those stay last both ways. Tree/sibling sorting unchanged.
- ui/src/test/teamFixtures.tsx: `team_burn: null` default.
- ui/src/pages/team/team-burn.test.tsx: 6 tests (four cases, singular/plural, sort both directions, no-burn last).
- Docs: tasks/03-ux-design/UX.md (3.2), docs/ui-notes.md, docs/wireframes/project/MyTeam.dc.html (Ana and Ben rows).
## Admin Teams page
Not changed; ui/src/pages/admin-teams/ has no burn figure at all (grep).
## e2e
managers.spec.ts asserts Burning now text only for dave (a developer leaf, team_burn null), so no change.
## Commands
`cd ui && npx --yes pnpm@9 typecheck && npx --yes pnpm@9 test`: exit 0, 32 files, 513 tests passed (task.log).
## Confidence and gaps
Not seen in a browser. A manager with team_burn null (nobody under them) shows today's text. Manager-only is inferred from roles lacking "developer".
