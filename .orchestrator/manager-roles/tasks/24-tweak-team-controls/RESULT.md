# 24 RESULT: Team controls decluttered (done)

## What changed
- Toolbar now: one text box (placeholder "Name, email or role", matches name, email, role "Manager"/"No role") and Expand all / Collapse all only when someone in the tree has reports (`hasNestedTeams`, `ui/src/pages/team/teamModel.ts`).
- Removed: view switch, flat views, Managers columns, `TeamView`, `VIEW_LABEL`, the Managers table. No URL param or stored preference existed for views (only expansion is stored; kept).
- Sorting: shared `Table` column option `sort` (`ui/src/components/Table.tsx`, `Table.module.css`): button header, `aria-sort`, arrow. Cycle in `nextSort`: first direction, reverse, default. Tree kept via `sortTree` (siblings sorted per level; no-value last both ways). Run-out: overdrawn counts as soonest; "not this month"/"not burning"/no tokens have no value. Per day sorts by `days.average_tokens`; "None this month" has no value.
- No-match text: `No team member matches "x" by name, email or role.` Status line: "Default order." / "Sorted by <column>, ascending|descending."
- Files: ui/src/components/{Table.tsx,Table.module.css}, ui/src/pages/team/{index.tsx,teamModel.ts,team.module.css,team.test.tsx}, docs/ui-notes.md, docs/wireframes/project/MyTeam.dc.html, .orchestrator/manager-roles/tasks/03-ux-design/UX.md. (lib/team.ts and teamFixtures untouched; admin-teams still uses `matchesPerson`.)

## Verification
- `cd ui && npx --yes pnpm@9 run typecheck`: pass. `npx --yes pnpm@9 exec vitest run`: 31 files, 502 tests passed (was 480+; team.test.tsx rewritten).
- Grep of ui/src for removed labels: only a generated comment in schema.gen.ts (not editable).
- Phone width: not viewed; toolbar shrank, table keeps its own scroller (appears to introduce no page overflow).

## e2e
`e2e/browser/tests/managers.spec.ts` references none of the removed controls (grep), so unchanged.

## Admin Teams page (not changed)
It has a "Name or email" search and Expand/Collapse all but no sort controls and no view switch; its search matches name/email only, and its Expand/Collapse is always shown.
## API
`GET /team` has no sort or filter query parameter in api/openapi.yaml (inference from grep); API untouched. The schema comment "By manager order" remains true for the default.

## Confidence and gaps
Layout not checked by eye or in a browser; header arrow/mobile appearance unverified. Role match uses only roles the row shows (Manager, No role); "developer" does not match.
