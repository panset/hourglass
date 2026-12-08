# 14 (S6) e2e for manager roles - RESULT
Date: 2026-12-07. Status: **done**. No commits, pushes or tags. Nothing under deploy/, docs/, ui/src or product code touched. Port 8080 (the standing instance) was never touched.

## Command for another agent (8080 and 8081 occupied)
    E2E_HTTP_PORT=28080 E2E_KEYCLOAK_PORT=28081 E2E_SIM_PORT=28990 E2E_CLOCK_PORT=28091 E2E_RECEIVER_PORT=29100 e2e/run.sh both
(28xxx/29100 were free and differ from the dev-org stack's 8090/8095.) Only one e2e run at a time: the compose project names are fixed.

## Step 0: port override (e2e only)
- `e2e/run.sh` reads E2E_HTTP_PORT, E2E_KEYCLOAK_PORT, E2E_SIM_PORT, E2E_CLOCK_PORT (defaults 8080/8081/8990/8091) and E2E_RECEIVER_PORT (9100, integration). If any of the first four differs, it adds `e2e/compose.ports.<mode>.yaml` (`ports: !override`, issuer, redirect URL, Keycloak internal port and its health checks; Compose v2.30.3 supports it) and a copy of the realm with the redirect URI rewritten, in `e2e/out/<mode>/`. Integration mode also gets `compose.ports.integration.yaml` and a config copy for the receiver port. Keycloak listens on the new port inside the container, so the issuer is identical for browser and Hourglass.
- Specs read the same variables (`KC_PORT`, `APP_HOST`, receiver port).
- Defaults unchanged, proven: `E2E_CONFIG_ONLY=1 e2e/run.sh <mode>` output equals `docker compose -f deploy/compose.<mode>.yaml -f e2e/compose.<mode>.yaml config` (diff empty for bundled, split, integration; files `config-*-default.txt`). Overridden configs: `config-*-ports.txt`.
- Baseline (existing acceptance scenario, before any new spec) passed on the alternative ports in both modes: `baseline.log`, exit 0 (18 steps each).

## New scenarios: `e2e/browser/tests/managers.spec.ts`
Runs per mode after acceptance on a fresh stack (run.sh restarts it; `E2E_SPECS=managers|acceptance` selects one). Cast: admin, carol (manager only), bob (manager and developer, under carol), dave (developer under bob), alice (developer, no manager). Steps M0 set-up; M1 scenario 1; M2 and M2b scenario 2 (M2b waits for polls: burning now, run-out, per-day strip); M3 scenario 3; M4, M4b scenario 4 (limit 40.0 of 55 assigned in total, over-limit and empty-reason refusals, notice and ledger line, setting switched, sub-manager monthly tokens untouchable: 60.0 not 220/200); M5 scenario 5 (page and API 403); M6 scenario 6 (UI and API 404); M7 scenario 7.
Deviation from BACKEND.md 12.7: a separate file on a fresh stack instead of steps appended after A9 (alice's balance is mid-burn and clock-shifted there, so exact "+40" assertions would not hold); dave, not alice, is bob's report; alice is the person outside every team.

## Results (full run: `full.log`, exit 0, `full.exit`)
| Mode | acceptance | managers |
| --- | --- | --- |
| bundled | 1 test, 18 steps, passed (11.0 m) | 1 test, 10 steps, passed (6.0 m) |
| split | 1 test, 18 steps, passed (11.0 m) | 1 test, 10 steps, passed (6.0 m) |
Artifacts: `e2e/out/<mode>/` and `e2e/out/<mode>/managers/` (steps.json, screenshots). Iteration logs: mgr1..mgr6.log. No product failures were found; the iteration failures were wrong selectors and wording in my spec, and an unset base multiplier (fresh stack meters at 0x, so A0's setting is repeated in M0).

## Files changed
e2e/run.sh, e2e/README.md, e2e/browser/tests/acceptance.spec.ts, e2e/browser/tests/integration.spec.ts (port variables only), new e2e/compose.ports.{bundled,split,integration}.yaml, new e2e/browser/tests/managers.spec.ts; this folder.

## Cleanup
`docker ps -a`, volumes and networks show no `hourglass-bundled`/`hourglass-split` leftovers (run.sh tears down with -v). Only what this task started was removed.

## Confidence and gaps
- The `integration` mode was not run on alternative ports (not part of `both`); the receiver-port override is untested, only its resolved config was inspected.
- Ledger "Detail" for a non-direct manager (carol above bob) is only asserted to contain carol's name.
- Not run: ci.sh, Bazel gazelle checks of e2e (none apply).
- M2b depends on collector polls (about 6 minutes); other timing is UI-only.
