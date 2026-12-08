# VERIFY-TWEAK2: per-manager expand/collapse control (2026-12-08)

Verdict: PASS (no defects above minor). Stack http://localhost:8090, look-only; no data changed.

## Tests
- `cd ui && npx --yes pnpm@9 run typecheck`: exit 0. `pnpm exec vitest run`: 31 files, 507 tests passed.
- New tests in team.test.tsx assert behaviour (aria-expanded and name in both states, count 1 and 3, no control for leaf, Enter, Space, Expand/Collapse all vs row controls), not just rendering.

## Measurements (My team as Carla, 1200 px viewport)
- Button: BUTTON type=button, 136 x 28 px (includes count text). Chevron box 28 x 28, SVG chevron 16 x 16.
- At rest: 1 px border rgb(138,138,138), fill rgb(244,244,244). Chevron rgb(26,26,26).
- Contrast: chevron vs box fill 15.8:1; border vs row background (white) 3.45:1 (meets 3:1 for UI components).
- Closed: svg transform none (points right). Open: rotate 90 deg (matrix(0,1,-1,0,0,0)), points down.
- Closed: aria-label = title = "Show Ana Lead's team", aria-expanded=false. Open: "Hide Ana Lead's team", true.
- Text beside name: "4 direct reports" (Ana), "3 direct reports" (Ben); shown closed and open. Singular "1 direct report" covered by unit test only (no such person live).

## Decisions 1 to 7
1. Real button, chevron 16, hit area 28x28, border and fill at rest: yes (above). Hover/focus rely on global styles (not hand-checked for hover colour; focus via keyboard worked).
2. Count in same button: clicking the count text toggled the row (verified). Shown open and closed: yes.
3. Name/title/aria-expanded: yes, exact wording.
4. Dana (no reports): no control; names of Ana, Ben, Dana all start at x=44 px. Ana's own page (Omar, Priya, Sam, Tom) and Ben's (Luis, Mei, Nina): zero controls, names all at x=44, no gap.
5. Row click / names unchanged (name is still a link). Expand all / Collapse all stay in step (true,true after expand all; false,false after collapse all; one open then Collapse all gives false,false). Mouse, Enter and Space each toggled (Enter opened Ben, Space closed him; focus stayed on the button).
6. Admin Teams uses the same component: identical sizes and colours, 3 controls (Carla, Ana, Ben), toggle and Expand all work. Rest of page as before.
7. Phone width: browser window cannot go below 500 px (real viewport 500). The app blocks iframes, so I emulated 390 by fixing html/body width to 390 px at the 500 px viewport (media queries under 480 px therefore NOT exercised). Control stayed 28x28 box / 16 px chevron / 28 px high, name and count on one line, no overlap; body scrollWidth 390 (no page scroll). The table scrolls inside its own wrapper (existing Table behaviour; columns to the right are cut off but reachable). Gap: true 390 px device emulation not available.

## Sorting and filter (Carla)
- Sorting by Tokens left: parents ordered (Ana, Dana, Ben), children sorted inside their parent (Omar, Tom, Priya, Sam), open state kept.
- Filter "manager": Ana and Ben only; both controls show "Hide ... true" although no child rows match. Minor wording oddity (filter forces open); likely pre-existing behaviour.

## Counts: what the pages show
- My team, Carla: Ana "4 direct reports", Ben "3 direct reports"; stat card "Team members 10: 3 direct reports, 7 in Ana Lead's and Ben Lead's teams" (total still visible there).
- Admin Teams: Carla "3 direct reports", Ana "4 direct reports", Ben "3 direct reports". The total per manager tree is NOT shown anywhere on Admin Teams now (cards: Managers 3, Monthly team tokens 1,800, Not in a team 0). Minor information loss vs the old "(n)" label; one-line fix would be a title or second line. On Carla's My team the total (10) remains in the card.
- Ana's page: card "Team members 4, all direct reports". Ben's: 3.

## Themes
App has only a light theme (no prefers-color-scheme or data-theme in ui/src).

## Other pages
Setups (Carla), My usage (Ana), Admin Users looked normal.

## e2e and files
- e2e specs: acceptance, integration and managers.spec.ts have mtimes Dec 7 (before this tweak); none newer than the tweak brief. `managers.spec.ts:152` row regex `^(?:(?:Hide|Show) )?name` still matches because the link text comes first in the row name. No selector uses the old "(n)" label or arrow.
- Files newer than tweak brief: ui/src/components/{TeamToggle.tsx,TeamToggle.module.css,index.ts}, pages/team/{index.tsx,team.test.tsx,team.module.css}, pages/admin-teams/{index.tsx,admin-teams.test.tsx} (docs not diffed individually; whole branch is uncommitted, so git status cannot separate them). All in scope.

## Notes
- Keycloak session stuck between people; ended it at http://keycloak.localhost:8095 logout page each time. Final state signed out.
- Live data differs from the seed doc (Tom K. is under Ana, 4 reports).

## Screenshots (this folder)
carla-closed.jpg, carla-open.jpg, carla-phone-390.jpg (390 px emulated), admin-teams.jpg
