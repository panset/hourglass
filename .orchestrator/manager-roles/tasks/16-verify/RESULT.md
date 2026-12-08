# 16 (S8) Independent verification: RESULT

Status: **done**. Verdict: **ready for the owner's manual test**; 0 blockers, 2 should-fix, 8 minor defects.
Full report with evidence, reproduction steps and fault lines: `VERIFY.md` (this folder).

## Outcome
- ci.sh green (Gazelle clean, 41/41 Bazel targets); `go test ./...` 848 top-level + 1235 subtests pass; UI 480 tests pass;
  e2e `both` green in task 14's log on the same tree; e2e `integration` on alternative ports run by me: 22/22 steps ok.
  Default e2e compose config is identical to v1.6.1's when no E2E_* variable is set.
- Upgrade with the published v1.6.1 images (bundled and split) on real volumes: starts with no manual step, 58 recorded
  responses per deployment come back with only the 11 allow-listed additions, ledger/roles/balances row-identical;
  both skew directions sign in and load pages; a failed migration leaves the DB byte-identical and v1.6.1 starts on it.
- Money: concurrent adversarial test (both modes) kept every invariant and conservation; permissions: 52/53 live probes
  as expected; six deliberate breaks each turned tests red and were restored byte-identical.

## Defects (details in VERIFY.md)
- should fix: D1 manager sees names of managers outside their tree in GET /team this_month (V3), `internal/api/handlers_team.go:579,615-628`;
  D2 B6 broken after a manager role is removed and re-given in one month, `internal/ledger/service.go:766-770`.
- minor: D3 T2 credit-at-once after a 0 month (owner question); D4 month-start dates in browser zone ("Dec 31");
  D5 top-bar team tokens stale 60 s after Assign; D6 "1 tokens"; D7 untracked -shm/-wal and __pycache__ next to
  committed files; D8 weak/missing assertions (e2e run-out regex, B6 under value 2, add-people audit, T7);
  D9 design doc "7 days" omits month end; D10 `E2E_CONFIG_ONLY` wipes e2e/out.

## Files changed
Only this folder (PROGRESS.md, VERIFY.md, RESULT.md, logs, scripts `upg/`, `attack.py`, `narrow.cjs`, `breaks/`,
`shots/`, `cfg/`). No product file changed (560 before and after, identical). No commit, push, tag or publish.

## Confidence and gaps
- Not tested with real images: debits and compaction across the upgrade (covered by Go fixture tests only); full-disk
  or read-only-volume failure. Per-day strip with real history and a projected run-out date were not seen in the
  browser (metering had only just begun). Chrome could not be resized, so the narrow check used Playwright at 400 px.
- The rule-to-test map and the docs/OpenAPI checks came from a read-only helper agent; I spot-checked and re-ran its
  key findings (F1 live, T2 by test); the R2 acquire race and the T7 test gap are inference.
