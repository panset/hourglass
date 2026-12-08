# Task 32 result: status prints one live sign-in list

Done. The fixed 11-person table (`signin_table`) is gone from `deploy/dev-org/dev-org.sh`; `seed`, `scale` and `status` now call `signin_list`, which checks identity (`own_container`) and then runs `scale.py ... --list [--all]`.
`compact_list` in `deploy/dev-org/scale.py` reads `/api/v1/admin/users`: managers in full with "reports to", then one line per team (developers directly under each manager), `--all` or <= 12 people prints everyone in full; unmanaged developers always in full. Admin and Keycloak console lines are static footer text.

Files changed: deploy/dev-org/dev-org.sh, deploy/dev-org/scale.py, deploy/README.md (command comment and organization paragraph).
Evidence: status.txt and status-all.txt here: Carla with Ana, Ben, Nuno, Orla (20 each), Dana under Carla, Tom within Ana's 20 (status-all shows "Tom K." under Ana Lead).
Commands: `bash -n dev-org.sh`, `python3 -m py_compile scale.py` pass; `status` and `status --all` run (read-only). No seed/scale/reset/up/down run; no __pycache__ left.

Confidence and gaps: the small-org (<= 12) path and `seed`/`scale` end-of-run output were not run (they would change data or need a small stack); that path appears correct by reading. The README paragraph still describes the small seeded organization as before.
