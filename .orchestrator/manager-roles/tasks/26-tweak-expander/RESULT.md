# 26 RESULT: per-manager expander made obvious (done)

## What changed
- New shared `ui/src/components/TeamToggle.tsx` (+ `.module.css`, exported from `components/index.ts`). One `<button>`: a 28 x 28 px box (1 px border `--color-control-border`, fill `--color-panel`, radius `--radius-control`) holding a 16 px SVG chevron (stroke 2, `currentColor` = `--color-text`), pointing right closed and rotated to down when open; then the text "N direct report(s)" (13 px, `--color-muted`, `--color-text` on hover; "1 direct report" singular). Hover: box fill `--color-bg`, border `--color-text`. Focus ring is the app's global `:focus-visible` (2 px `--color-accent`). Button min-height 28 px, `margin-left` 8 px after the name, inline so it wraps under the name at 390 px; chevron box is `flex: none`.
- Accessible name and `title`: "Show Ana Lead's team" / "Hide Ana Lead's team"; `aria-expanded`. Visible count is aria-hidden-free text but the label overrides it for the name.
- Rendered only when the manager has `direct_report_count > 0` (My team: `pages/team/index.tsx` nameCell; Teams: `pages/admin-teams/index.tsx` personCell, tree mode only as before). The control sits after the name, so names stay aligned with siblings (no leading spacer needed); old `.disclosure`/`.disclosureSpacer` CSS removed from `team.module.css`.
- My team second line for a manager is now "Manager" (the count moved into the button, to avoid saying it twice).
- Point 6: admin Teams had the same small arrow; it now uses the same component. Row click / person details behaviour unchanged; Expand all / Collapse all unchanged and in step (tested).
- Old name suffix "(2)" (member count) is gone; tests updated.

## Tests
- team.test.tsx: updated one test; added: name/aria-expanded/title/count both states and no control for people without reports; "1 direct report" and "3 direct reports"; Enter and Space; Expand all / Collapse all against row controls. admin-teams.test.tsx: name updated.
- `cd ui && npx --yes pnpm@9 run typecheck`: pass. `npx --yes pnpm@9 exec vitest run`: 31 files, 507 tests passed.

## Docs
UX.md (My team Person column and Teams table lines, dated 2026-12-08), docs/ui-notes.md (My team, Teams), wireframes MyTeam.dc.html and AdminTeams.dc.html (new `.tg` / `.tgb` styles).

## e2e
`e2e/browser/tests/managers.spec.ts:152` row matcher `^(?:(?:Hide|Show) )?<name>` still matches (the row's accessible name now starts with the person's name; the optional prefix is simply unused). Searched all e2e specs for the old name "...'s team (n)", arrows, disclosure: none. No e2e change; not run.

## Confidence and gaps
- Not viewed in a browser or at 390 px; no overflow expected (inline, wraps) but unverified.
- The count shows direct reports only (not total members, as the old label's number did).
- A manager with zero direct reports shows no control (per brief point 4).
