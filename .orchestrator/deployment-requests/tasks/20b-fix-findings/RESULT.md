# 20b Result: findings 2, 3, 4, 7 (new test), 9 and 12 closed

Status: done. No product code changed.

| Finding | Change | Proof |
| --- | --- | --- |
| 2 | `ui/src/pages/setups/deployments.test.tsx:228-235`: with `can_deploy: false`, not deployed and no open request, the row has only Transfer and Release; two cases, no request and a success no poll has confirmed | With the verifier's break in `ui/src/pages/setups/index.tsx` (Deploy from the row's own state) both cases are red and the other 432 tests of Setups and My usage pass. File restored; no diff |
| 3 | `e2e/browser/tests/integration.spec.ts:86-96`, `:2175-2195`; header of `e2e/run.sh:19-20`. A run that left steps out prints "PART RUN, not the whole scenario: ... ran ...; left out ...", writes `part_run` to `steps.json`, and fails unless `E2E_PART_RUN=1` | `E2E_STEPS='^D1$'` alone: exit 1, all 4 steps ok, the only error "steps left out by E2E_STEPS; set E2E_PART_RUN=1 if a part run is meant". With `E2E_PART_RUN=1`: exit 0, the PART RUN line printed |
| 4 | `integration.spec.ts:1622-1624`, in `withoutFeature`: no button of the Setups table begins with Deploy or Undeploy, and Acquire is among them (so the read is not empty) | Passes in the two runs above. A third run with a "Deploy" button put in the row by a temporary line: D1 FAIL, "bob: Deploy and Undeploy buttons". Line removed (`cmp` equal) |
| 7 | `internal/app/upgrade_v190_test.go:107-112`, `readV190State`: the path it gives to the shared read helpers carries `_pragma=busy_timeout(10000)`. The older test files are untouched | 200 runs alone and 6 x 200 at once: 1400 pass, 0 fail. Without the change, 6 x 200: 1 of 1200 failed with SQLITE_BUSY. A scratch test that holds an exclusive lock for 0.7 s: the read waits and passes, without the change it fails at once; the handle is still read-only |
| 9 | `tasks/02-ux-design/UX.md` 9.3, 9.6, the last line of 10.6, and one line in the changes at the top, citing D147 | Read against `docs/decisions.md` D147 |
| 12 | `api/openapi.yaml:4589`, `ui/src/pages/setups/details.test.tsx:105`, `:114` now `1.2.3`; `ui/src/api/schema.gen.ts:3507` regenerated with `npm run gen:api` | The generated file differs in that one line |

## Differences from the brief
- **UX 10.6.** Its table row, where the dialog shows "Automation: {message}" for a refusal, stays. D147 says the admin
  who sent the test sees the text in the result, and the product does that (`ui/src/pages/admin-automation/TestRequestDialog.tsx:65-68`).
  Only the line on the table of calls was amended.
- **`e2e/README.md:77` was not changed** (not in the write list). It needs the new variable: its example
  `E2E_STEPS='^D' e2e/run.sh integration` now ends non-zero without `E2E_PART_RUN=1`, and the left-out steps are now
  named in `steps.json` under `part_run`.

## Search for the same shape (`n.n.n-nnn`)
- `ui/src` and `api/`: only the places changed above. None left.
- `e2e/browser/tests/integration.spec.ts`: `5.1.1-207` and `5.1.1-3120` (the report and the check in D9, the search in
  D14). They belong to the sample form's scenario; left as they are.
- `docs/design/deployment-requests-requirements.md:212` and `docs/design/deployment-requests.md:356`: `5.0.4-207`; out of scope.

## Commands
- `./ci.sh`: exit 0, 43 of 43 test targets pass, all from the cache ("Executed 0 out of 43"). The UI log it stands on
  holds the new tests: 897 UI tests in 38 files (895 before, plus 2).
- `go test -json ./...`: exit 0, 1020 tests and 2526 subtests pass, 0 fail, 0 skipped.
- `tsc --noEmit` in `e2e/browser`: no errors.
- Three runs of `e2e/run.sh integration` through `tasks/19-browser-e2e/run-e2e.sh` (alternative ports): 381, 351 and 351 s.
- Afterwards no container of the suite is left; 8080 and 8081 are held by the same processes as before (12832, 16038).

## Confidence and gaps
- The full scenario was not run (the brief leaves it to the next check). That a run without `E2E_STEPS` is unchanged is
  read from the code: nothing is left out, so there is no line, no `part_run` and no failure.
- In a part run of D1 neither developer holds a setup, so the row assertion was exercised on free rows only; in the full
  scenario alice appears to hold one since U20 (read, not run).
- One failure in 1200 without the timeout is a low rate, so the loop alone is weak evidence; the lock test is the strong one.
- `e2e/out/integration/` holds the third run, the one with the deliberate break. The next run replaces it.
- `checkSound` in the same file still has no busy timeout. In this test it runs while a `store.Open` handle is open;
  I saw no failure there.
