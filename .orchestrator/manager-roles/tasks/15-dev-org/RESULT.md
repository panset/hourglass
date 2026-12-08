# 15 (S7) Dummy organization tooling: RESULT

Date: 2026-12-07 (container clock 2026-12-08 UTC). Status: **done**. No commits, pushes or tags. Stack left stopped (`down`), volumes kept.

## What was built (all under `deploy/dev-org/`, plus a section in `deploy/README.md`)
- `dev-org.sh` with `up`, `seed`, `status`, `down`, `reset`. `compose.yaml` (project `hourglass-devorg`; Hourglass 127.0.0.1:8090, Keycloak 127.0.0.1:8095; the simulator publishes nothing). `realm-devorg.json` (the existing realm with the 11 people and the redirect URL for 8090), `config.yaml`, `seed.yaml` (copies of the samples), `seed.py` (stdlib Python, real API only).
- Identity guard: `own_container` in `dev-org.sh` requires the container from `docker compose -p hourglass-devorg ps` to carry that project label and to publish `127.0.0.1:8090`; `seed` and `status` use it. `up` refuses if 8090 or 8095 is held by something else.
- People (11 SSO + local admin): Carla Senior (manager); Ana Lead (manager + developer), Ben Lead (manager), Dana Dev (developer) report to Carla; Priya N., Sam Lee, Omar Reyes report to Ana; Mei Tanaka, Luis Ortega, Nina Park report to Ben; Tom K. (developer) has no manager. Emails `<name>@northwind.example`.
- `seed` does: local admin sign-in (changes the forced initial password to `dev-only-northwind-admin`); poll interval 1m; pre-approval by role set; OIDC sign-in of all 11 through Keycloak; hierarchy by `PUT /admin/users/{id}/manager`; monthly team tokens (Carla 1000, Ana 500, Ben 300); holds (Omar lab-05 weight 4, Priya lab-03 weight 2, Mei lab-01 weight 1); grant -280 to Omar (20 left, close to running out); assignments: Carla to Ana 200 team tokens, Carla to Dana 100, Ana to Priya 80, Ana to Sam 50, Ben to Mei 60; one take-back (Ana takes back 30 from Priya). Each ledger move is skipped when its tagged reason ("Northwind demo: ...") is already in the ledger.
- Two extras the demo needs, done outside the product DB: the simulator pools of the three held setups are created (metering starts when the provider reports the pool) and the simulated lab pressure is set to 0.7 (below 0.5 the multiplier is 0 and nothing burns). Both go through the simulator's control API, from inside the stack with `docker compose exec deps-ready curl`.

## Sign-in table
URL http://localhost:8090 ("Sign in with SSO"). Password is `dev-only-<user name>`.

| Person | Role(s) | Reports to | User name | Password |
|---|---|---|---|---|
| Carla Senior | manager | - | carla | dev-only-carla |
| Ana Lead | manager + developer | Carla Senior | ana | dev-only-ana |
| Ben Lead | manager | Carla Senior | ben | dev-only-ben |
| Dana Dev | developer | Carla Senior | dana | dev-only-dana |
| Priya N. | developer | Ana Lead | priya | dev-only-priya |
| Sam Lee | developer | Ana Lead | sam | dev-only-sam |
| Omar Reyes | developer | Ana Lead | omar | dev-only-omar |
| Mei Tanaka | developer | Ben Lead | mei | dev-only-mei |
| Luis Ortega | developer | Ben Lead | luis | dev-only-luis |
| Nina Park | developer | Ben Lead | nina | dev-only-nina |
| Tom K. | developer | nobody | tom | dev-only-tom |
| Local admin | admin | - | admin | dev-only-northwind-admin ("Sign in as admin" form) |

Keycloak console http://keycloak.localhost:8095, `admin` / `dev-only-not-a-secret`.

## Evidence (logs in this folder)
- Image: `bazel run //deploy/images:load_hourglass` from the tree, exit 0 (`build.log`). It re-tags `hourglass:dev`. The simulator image was reused.
- Clean `up` then `seed` (`up3.log`, `seed5.log`): 13 change lines. Second `seed` (`seed6.log`): only "hierarchy: 0 change(s)", nothing else. Same on the earlier runs (`seed2.log`, `seed4.log`).
- `down` then `up` then `seed` (`up2.log`, `seed4.log`): no changes; people, teams and ledgers intact.
- `reset` (`reset.log`): `docker volume ls` and `docker ps -a` before and after differ only by `hourglass-devorg_data`, `hourglass-devorg_kcdata` and the six `hourglass-devorg-*` containers. The standing instance on 8080 still answered 200 afterwards. I did not touch `~/standing-instance`, its Keycloak on 8081, or the e2e stack.
- API as the managers (`seed6.log` "proof" block, `proof.log`): Carla's `GET /api/v1/team` returns 9 people at depth levels [1, 2]; Ana 3 and Ben 3 (depth 1); Tom K. is in none of the three teams. Carla's team tokens left 700, Ana's 600, Ben's 240.
- Burn (earlier run, before the final reset): after the pressure smoothing passed 0.5 the collector debited 3 holds; Omar burned 4.0 tokens/h, Priya 2.0, with 19.9 and 349.97 tokens left. `burning` lists the setups from the first poll.

## Gaps and notes
- Usage on earlier days of this month cannot be created through the API (the clock is real, usage is written only by the collector), so the per-day strips start short. Nothing was written to the database directly.
- The simulated pressure is smoothed over many one-minute polls: holds begin to burn roughly 5 to 8 minutes after the first `seed`. "Projected run-out" uses the last 24 hours of burn (`internal/api/handlers_user.go:252`), so it shows "not this month" until the holds have run about an hour; the final fresh stack was not left running long enough to see a date. Inference: a date appears for Omar after roughly an hour.
- After the final `reset` and fresh seed the burn had not started yet when I stopped the stack; it starts again on the next `up` (the holds are still active) once pressure smooths.
- The browser UI was not driven by hand (API and OIDC login by script only). Expected UI wording of the admin sign-in matches `ui/src/pages/login`.
- `up` needs Docker, and Bazel only when `hourglass:dev` or `hourglass-vcsim:dev` is missing. `seed` needs `python3` and `lsof` is used by `up`. The admin password is changed once at the first seed and `reset` is the way back if it is changed by hand.
- Changing `hourglass:dev` (re-tagged by the build) affects any other stack that uses that tag; the e2e stack uses `hourglass-e2e:dev`.

## Files changed
`deploy/dev-org/{dev-org.sh, compose.yaml, realm-devorg.json, config.yaml, seed.yaml, seed.py}` (new), `deploy/README.md` (new section "Dummy organization (dev-org)"), this folder (`PROGRESS.md`, `RESULT.md`, logs).
