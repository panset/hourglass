# 14 e2e progress
- 2026-12-07 read BRIEF, INTENT, RULES, BACKEND S6, 10-api and 11-ui RESULTs, e2e/README.md, e2e/run.sh.
- 2026-12-07 checked ports: 8080 is held by the standing local process (pid 12832) and 8081 by the standing-keycloak container. Both are fixed in deploy/compose.bundled.yaml (ports, OIDC redirect URL, Keycloak KC_HTTP_PORT) and the specs default to them. e2e/run.sh and e2e/compose.*.yaml have no port override (only image names are variables; the specs take E2E_BASE_URL etc. but the stack cannot move).
- 2026-12-07 decision: the brief says stop and report blocked in this case. No files written, no Docker resources started.
- Next: the owner either stops the standing instance for the run, or approves a port override (needs deploy/ or e2e/compose edits plus realm redirect changes).
2026-12-07 step 0 done: e2e/compose.ports.{bundled,split,integration}.yaml, run.sh env vars (E2E_HTTP_PORT etc, defaults unchanged, config proof in config-*-default.txt), specs read E2E_KEYCLOAK_PORT/E2E_RECEIVER_PORT. Ports chosen 28080/28081/28990/28091/29100 (dev-org uses 8090/8095). Next: baseline run both on alt ports into baseline.log, then write the new spec.
2026-12-07 baseline: acceptance 1/1 (18 steps) passed bundled and split on 28080/28081/28990/28091 (baseline.log). run.sh now runs acceptance then managers (fresh stack each; E2E_SPECS to pick). Next: iterate managers.spec.ts in bundled.
2026-12-07 managers.spec.ts passes except M4b wording fixed; starting full e2e/run.sh both on alt ports -> full.log
