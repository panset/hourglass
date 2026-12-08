# Result: done
## Item 1 root cause
team.test.tsx tests ("Collapse all", row toggles, keyboard toggle) write hourglass.team.expanded.<id> via saveExpanded (ui/src/pages/team/index.tsx:35); the page reads it on mount (index.tsx:26,63). Nothing cleared storage (ui/src/test/setup.ts only did cleanup/unstub), so later tests started collapsed. Evidence: the failing Bazel log dump shows the button named "Show Ana Lead's team", aria-expanded=false, where tests expect "Hide ...". Not a product bug: stored ids are only a convenience. Why pnpm passed and Bazel failed is inferred: different Node (local v26.7.0, Bazel toolchain 20.18.0, MODULE.bazel:17) so storage behaviour in the test environment differs; not proven.
Fix: ui/src/test/setup.ts clears localStorage and sessionStorage in beforeEach and afterEach, covering every test file. No Bazel/config change.
## Item 2 breakpoint
Derived: table 1164 px (measured by verifier; fixed columns 136+176+136+176+216=840 in pages/team/index.tsx:274-278 plus Person column about 324, content-driven, so no single constant exists) + 2 x --page-pad 32 px (styles/tokens.css:45) = 1228 px. Raised from 1100 in ui/src/components/Table.module.css (comment ties it to the column widths and page-pad). Below 1228 the wrapper scrolls sideways with first column pinned, so the page never scrolls sideways; at or above it the table fits and the header is pinned. docs/ui-notes.md:310 and UX.md (lines 136, 462) updated. No unit test names the breakpoint (css:false).
## Commands
- bazel test //ui:test: before 3 failed, after PASSED (11.2s). Tail: "//ui:test PASSED in 11.2s".
- pnpm exec tsc --noEmit: exit 0. vitest run: 32 files, 513 tests pass.
- Shuffled: --sequence.shuffle.files seeds 1,2,3 pass (513); src/pages/team with --sequence.shuffle.tests seed 1: 57 pass.
## Files changed
ui/src/test/setup.ts, ui/src/components/Table.module.css, docs/ui-notes.md, .orchestrator/manager-roles/tasks/03-ux-design/UX.md
## Confidence and gaps
- Breakpoint not checked in a real browser (no live viewport); arithmetic from the verifier's measurement. Admin Teams table width was not measured; if it is wider than 1164 px it can still overflow between 1228 and its own width plus 64.
- Whole-suite --sequence.shuffle.tests (seeds 1,2) passes all 513 tests but reports 1 unhandled error from setups.test.tsx "loading state" (setups/index.tsx:332, data.summary undefined). Same with the original setup.ts, so pre-existing and unrelated; not fixed (outside scope).
- Cause of pnpm vs Bazel difference is inference (Node version).
