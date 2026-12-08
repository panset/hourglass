# Progress (task 30)
- 2026-12-08 Read brief, 15-dev-org RESULT, dev-org.sh, seed.py. State found: Tom K. moved under Ana by hand (Ana has 4 developers); free setups lab-02 and lab-06.
- Decision: new Keycloak users via admin API on 8095 (admin-cli, dev-only admin credential), because the realm file is imported only once. Separate scale.py reuses seed.py's Browser.
- Wrote deploy/dev-org/scale.py and `scale` + compact `status` in dev-org.sh. Next: run scale (15 min limit, log file), run again, then proofs.
- 2026-12-08 Ran scale (198 changes, 14 s), second run 0 changes, proofs in proof.log, docs updated, checks pass. Done.
