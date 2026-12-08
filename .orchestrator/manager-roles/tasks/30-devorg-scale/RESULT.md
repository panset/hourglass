# 30 Scale shape: RESULT
Status: done. No commits, resets or restarts. Nothing on 8080/8081 touched.

## What was built
- `deploy/dev-org/scale.py` (new, stdlib Python, reuses `seed.py`'s Browser) and `scale` in `deploy/dev-org/dev-org.sh`; `status` now also prints a compact list (managers in full, one line per team; `status --all` every person).
- New people are created in Keycloak through its admin API on 8095 (admin-cli, the dev-only admin credential), because the realm file is imported only once; so `scale` also works after `reset`, `up`, `seed`. Then pre-approved and signed in once through SSO.
- Guards: `own_container` (Hourglass, project hourglass-devorg, 127.0.0.1:8090) and new `own_keycloak` (127.0.0.1:8095) in dev-org.sh before anything runs.
- Names: 98 first names x 44 surnames, fixed lists, asserted free of "manager", "admin", "lead". New managers: Nuno Lead (nuno), Orla Lead (orla); developers use first name in lower case, password dev-only-<user name>.

## Found state, rules applied
Tom K. had been moved under Ana by hand; Ana already had 4 developers (Priya, Sam, Omar, Tom), so 16 were added. Ben had 3 (17 added). Dana Dev, Tom, admin untouched. After a reset Ana would get 17.

## Evidence (logs in this folder)
- `scale1.log`: exit 0, 198 changes, 14 s. `scale2.log`: second run, "0 change(s)". `status.log`: compact list.
- `proof.log` (as admin and as Carla): Ana 20, Ben 20, Nuno 20, Orla 20 direct developer reports; 87 users in all; Carla's direct reports Ana, Ben, Dana, Nuno, Orla; `GET /api/v1/team` as Carla returns 85 people (depth 1 and 2).
- Zoe Jensen (new, under Nuno) signed in through Keycloak: session roles [developer], `/api/v1/me/usage` 200, `/api/v1/me` 200 (balance 300).
- Timing, 10 requests each: `/api/v1/team` median 7 ms, slowest 8 ms, 61,236 bytes; `/api/v1/admin/teams` median 2 ms, slowest 5 ms, 17,729 bytes; `/api/v1/admin/users` median 3 ms, slowest 4 ms, 42,316 bytes. No errors, nothing near one second.
- Figures: monthly team tokens Nuno 400, Orla 250; Carla assigned 120 and 90 team tokens; each manager gave 10 to 35 tokens to every third person; 16 admin grants set balances (lowest left: uma 3, arjun 4, kofi 8, nadia 9, camila 18). Free setups were lab-02 and lab-06, so two new holds: theo (Nuno's team, lab-02) and marek (Orla's team, lab-06). Six people now hold setups in all (the simulator has six setups; four were held already).
- Checks: `bash -n dev-org.sh` and `py_compile scale.py` pass; `__pycache__` removed; `git status --short deploy/` shows `deploy/README.md` and `deploy/dev-org/`.

## Files changed
`deploy/dev-org/scale.py` (new), `deploy/dev-org/dev-org.sh`, `deploy/README.md` (subsection "Scale test shape"), `docs/decisions.md` (one sentence in D114), this folder.

## Confidence and gaps
- Idempotence verified once (second run). The ledger moves are skipped by their tagged reason ("Northwind scale: ..."), so manual hand-made moves are not repeated or undone; not tested after a `reset` (appears fine by design, Keycloak users are created on demand).
- Holds: only free setups are taken; the new holds start burning after the pressure smoothing, as with seed. The grants set balances relative to the balance at the time (inference: after a reset the same targets result).
- Ledger check reads only the first page of a person's ledger (appears sufficient at this size).
- Browser UI not driven; timings are API-only on localhost.
