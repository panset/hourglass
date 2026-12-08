# VERIFY-TWEAK4-FIXES (2026-12-08)
Verdict: READY with one low-severity note. Both defects from task 36 are fixed.

## ci.sh
Exit 0 (ci.log). 41 Bazel test targets, all pass (3 executed, rest cached).

## UI test stability
- pnpm (npx pnpm@9 exec vitest run): 32 files, 513 tests pass (pnpm.log).
- `bazel test //ui:test --runs_per_test=3 --nocache_test_results`: 2 of 3 passed, 1 FAILED (bazel3.log): src/shell/brand.test.tsx "the sign-in page shows the custom name..." expected document.title "Northwind", got "Loading…" (line 46: title asserted right after the heading appears, so it appears racy). The 3 runs executed in parallel (47 s each vs 11 s alone), i.e. under load. brand.test.tsx is a committed file (6d5454a), untouched by this work; the team tests did not fail. Three sequential `bazel test //ui:test --nocache_test_results` runs: 3 of 3 PASSED (11-12 s; bazel-seq.log).
- LOW defect: brand.test.tsx title assertion is timing-sensitive under CPU load. Steps: run //ui:test with --runs_per_test=3. Not caused by the fix (appears pre-existing; not proven at HEAD).

## Fix review (ui/src/test/setup.ts)
Clears localStorage and sessionStorage in beforeEach and afterEach for every test file (global setupFile), in try/catch. Matches the stated root cause (team page reads hourglass.team.expanded.<id> on mount, written by earlier tests). Only ui/src/test/setup.ts changed for it; no product code changed for item 1. Item 2 changed only Table.module.css (1100 -> 1228) plus docs; no unit test names it (css:false).

## Served build
Stack on 8090 serves Time-*.css (a lazy chunk, not index-*.css) containing `@media (min-width: 1228px)`; confirmed via document.styleSheets in the page; no 1100 rule left.

## Breakpoint evidence
- REAL viewport: only 1120 px. resize_window to 1300 did not change innerWidth (stayed 1120). Carla, My team, Expand all (85 rows): matchMedia(min-width:1228px)=false, table 1164 px wide, scrollWidth 1120 = clientWidth (no sideways scroll); header scrolls away (top -1090 at scrollY 1500), first column sticky: the correct below-breakpoint branch. Window was 1120, not wide, so the pinned branch was not seen in this window (task 36 saw it at 1680).
- EMULATED (root width set, wrapper overflow-x forced visible to mimic pinned mode; the pinned rule itself is not applied): My team table is 1164 px wide, left edge 32, right edge 1196. Page overflow (scrollWidth minus root width): 1120 -> 76 px, 1150 -> 46, 1200 -> 0, 1215/1227/1228/1240/1300 -> 0. So sideways overflow exists only below 1196 and the 1228 breakpoint leaves a 32 px margin, so no overflow in the pinned branch. Arithmetic: 1164 + 2 x 32 = 1228.
- Admin Teams (127.0.0.1, admin, 86 rows; real viewport 1120): matchMedia false, scrollWidth 1120, table 1056 wide (stretches to fill); natural minimum width measured 954 px (root forced to 800/1000), so natural 954 + 64 = 1018 < 1228. Emulated forced-visible overflow 0 at 1120, 1150, 1180, 1200, 1228, 1300. So admin Teams cannot overflow in pinned mode; the 1228 breakpoint is safe there (merely conservative).

## Setups test error ("loading state", setups.test.tsx)
Exists at the last commit too: in a temporary git worktree of HEAD (removed afterwards), `vitest run src/pages/setups/setups.test.tsx --sequence.shuffle.tests --sequence.seed=1` passed 72 tests but reported 1 unhandled error ("Cannot read properties of undefined (reading 'deployed')"). Pre-existing, not introduced by this feature.

## Housekeeping
No changes to the stack, no product files, no e2e, no commits. Browser: one new tab, closed. Carla signed out via button; admin Sign out clicked just before the tab closed (not re-checked). Only session UI state changed (Expand all in localStorage).
