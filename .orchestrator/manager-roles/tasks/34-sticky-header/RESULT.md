# 34 Sticky header: result
Status: done.

## What changed
- `ui/src/components/Table.tsx`: opt-in `stickyHeader` prop; adds class `stickyHead` and `data-sticky-header="true"` to the scroller only when set.
- `ui/src/components/Table.module.css` (end of file): all pinning rules, inside `@media (min-width: 1100px)`:
  - `.stickyHead { overflow: visible }` (a wrapper with overflow-x set scrolls on both axes and would capture the sticky).
  - `.stickyHead thead th { position: sticky; top: 0; z-index: 2; background: var(--color-bg); box-shadow: inset 0 -1px 0 var(--color-border); border-bottom: 0 }` (opaque, shadow instead of border because border-collapse drops it).
  - `.stickyHead thead th:first-child { z-index: 3 }` (corner above pinned header cells; body Person cells are z-index 1 from team.module.css).
  - `.stickyHead tbody :is(button, a, input, select, textarea, [tabindex]) { scroll-margin-top: 3.5rem }`.
- Used on `pages/team/index.tsx:362` and `pages/admin-teams/index.tsx:304`. Other tables unchanged (not-in-team table, setups, etc.).
- Test: `components.test.tsx` "pins the header only when stickyHeader is set".
- Docs: one dated line each in `tasks/03-ux-design/UX.md` (after 3.2 and 5.2 headings) and `docs/ui-notes.md`.

## Choice and why
Wide (>= 1100 px): header pinned to the viewport top (top bar is not fixed, so top: 0). The wrapper does not scroll sideways there, so the Person column pin (left: 0) is harmless but idle.
Narrow (< 1100 px): fall back to today's behaviour: sideways scroll with Person pinned, header scrolls away. Pinning both on the page without scroll JavaScript is not possible, since sideways scrolling needs overflow-x on the wrapper, which captures sticky. An inner-scrolling table (max-height) would work but nests scrolling, so not chosen.
Verifier: check at 1280 px that header sticks and no sideways page scroll; between 720 and 1099 px that table scrolls inside the wrapper; at 1100 to ~1200 px that the table (Person min 240 px plus the 216 px action column) still fits without page overflow, and if not raise the breakpoint.

## Commands
`cd ui && npx --yes pnpm@9 typecheck && npx --yes pnpm@9 test`: exit 0, 31 files, 507 tests passed (log: task.log).

## Confidence and gaps
Not seen in a browser. Appears to work by CSS semantics; sticky inside `thead` with border-collapse, the 1100 px threshold and the 3.5rem scroll margin (appears to exceed header height ~37 px) are unverified. Light and dark themes both use var(--color-bg).
