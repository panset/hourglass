# VERIFY-TWEAK1 (My team toolbar tweak)
Verdict: PASS. No defects found.

Tests: `pnpm run typecheck` pass; vitest 31 files, 502 tests passed. team.test.tsx asserts behaviour, not just render: aria-sort on all five headers and reset of the others, 3-click cycle (asc, desc, default row order), siblings sorted at two levels with no-value rows last in both directions, run-out/burning/per-day order, "manager" filter leaves Ana and Ben only, "zzz" shows empty wording, "no role", Expand all shown for nested team and hidden for flat team, expand/collapse effect.
e2e: managers.spec.ts is untracked (new with the feature), mtime Dec 7 22:41, before the tweak; it contains none of the removed labels. Not run. hourglass:dev not touched.

Browser (Chrome, viewport 500 px wide, i.e. phone-like; read-only):
- Carla: toolbar = text box + Expand all + Collapse all only; no removed controls. Each of 5 headers: 3 clicks give first direction / reverse / none, aria-sort and arrow match, tree kept at both levels, no-value rows last both ways (e.g. Tokens left: Dana 400 before Ana, Ben with no own tokens last; Ana's reports 95, 300, 337.7, 350 ascending). Headers are native buttons (tabindex 0, type=button).
- Filter: "manager" leaves Ana, Ben (also with sort active); "sam", "northwind", "mei@" work; "zzzz" shows `No team member matches "zzzz" by name, email or role.`; Collapse all then "manager"/"priya" shows matches, clearing returns to collapsed; Expand all then sort keeps tree.
- Ana (flat, 4 reports): toolbar = text box only, no Expand/Collapse, sorting works, "manager" shows the empty wording.
- Ben: NOT separately viewed (the SSO session stayed on Ana after sign-out; I did not chase it). Ben has the same flat shape as Ana; covered by the flat unit test.
- No horizontal page overflow (scrollWidth 500/500) on My team, Setups, My usage; Setups and My usage headers have no sort buttons (unchanged). Admin pages not viewed in browser (needs admin); covered by passing unit tests.
Screenshots: carla-manager-filter.jpg, ana-flat-toolbar.jpg, setups-unchanged.jpg.

Docs grep: removed labels absent from ui/src (other than generated schema.gen.ts), docs/ui-notes.md, the MyTeam wireframe. UX.md: sorting section is updated (line 141) but the old wireframe line 483 still reads "Find a person [Name or email]" and lines 680/788 mention the removed views (Running out first, Burning fastest) in the requirements/review tables: minor stale text (low).
Scope: builder's changed files are consistent with its list; nothing in internal/, api/, admin-teams touched by this tweak (that tree has other uncommitted feature changes, cannot be separated by git status alone).

Side effects: I signed in as Carla and Ana and out; Keycloak logout page was visited once. Nothing changed in data.
