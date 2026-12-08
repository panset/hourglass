# Local stacks

`docker compose up` brings up a complete local Hourglass with Keycloak and the vCenter simulator. Nothing needs a real vCenter. Development only: every secret in these files is a fake value (`dev-only-...`).

## Load the images
Needs Bazel and Docker. `deploy/load-images.sh` builds and loads `hourglass`, `hourglass-api`, `hourglass-ui`, `hourglass-e2e`, `hourglass-api-e2e` and `hourglass-vcsim` as `<name>:dev`; name the ones you need to load only those (the bundled stack runs `hourglass` and `hourglass-vcsim`, the split stack `hourglass-api`, `hourglass-ui` and `hourglass-vcsim`). Keycloak (`quay.io/keycloak/keycloak:26.4.0`) and a small curl image used for readiness probes are pulled by compose.

## Start and stop
Both stacks use the same host ports, so run one at a time (they have different project names).

    docker compose -f deploy/compose.bundled.yaml up -d --wait     # one container serves API and UI
    docker compose -f deploy/compose.split.yaml up -d --wait       # hourglass-api + hourglass-ui
    docker compose -f deploy/compose.<mode>.yaml down -v           # stop and delete the data volume

To run the bundled stack over HTTPS with a self-signed certificate (Hourglass serves TLS itself on port 8443, D64), make a development certificate and add the override file. It is a separate project, `hourglass-tls`, with its own data volume:

    deploy/make-dev-cert.sh                                        # writes deploy/certs/, which git ignores
    docker compose -f deploy/compose.bundled.yaml -f deploy/compose.tls.yaml up -d --wait
    curl --cacert deploy/certs/tls.crt https://localhost:8443/healthz
    docker compose -p hourglass-tls down                           # stop; add -v to delete its data

Open https://localhost:8443. The browser warns until it trusts `deploy/certs/tls.crt`. The Keycloak realm allows the redirect URL `https://localhost:8443/auth/callback` as well as the plain one.

Add `down` without `-v` to keep the database. The stacks run the product images (`hourglass:dev`; `hourglass-api:dev` and `hourglass-ui:dev`) and publish no clock control port. The end-to-end test (`e2e/run.sh`, see `e2e/README.md`) layers `e2e/compose.<mode>.yaml` over these files to swap in the test builds `hourglass-e2e:dev` and `hourglass-api-e2e:dev`, which add the clock control endpoint on port 8091.

`deploy/smoke.sh <bundled|split>` loads the product images (and the simulator), starts the stack, checks it, and tears it down. It takes about 2 to 5 minutes.

## Ports on the host
| Port | What |
|---|---|
| 8080 | Hourglass (the UI container in split mode). Open http://localhost:8080 |
| 8443 | Hourglass over HTTPS, only with `compose.tls.yaml`. Open https://localhost:8443 |
| 8081 | Keycloak, http://keycloak.localhost:8081 |
| 8990 | Simulator control API (`/pools`, `/pressure`, `/healthz`) |
| 8091 | End-to-end clock control (`GET/PUT /clock`); published only by the `e2e/` override files, never by these stacks |

## One issuer URL
The browser runs on the host; Hourglass runs in a container. The OIDC issuer is `http://keycloak.localhost:8081/realms/hourglass` for both: browsers resolve `*.localhost` to loopback, and Keycloak has the network alias `keycloak.localhost` and listens on 8081 inside and outside, so containers reach it under the same name. The redirect URL is `http://localhost:8080/auth/callback` (the session cookie is `Secure`; browsers accept that on `http://localhost`). `curl` also treats `*.localhost` as loopback.

## Signing in
- Local admin: username `admin`, password `dev-only-not-a-secret` (from `HOURGLASS_ADMIN_PASSWORD` in the compose file; read only when the account is first created). Hourglass makes you change it at first sign-in.
- Keycloak users (realm `hourglass`, client `hourglass`): `alice` / `dev-only-alice`, `bob` / `dev-only-bob`, `carol` / `dev-only-carol`, and `dave` / `dev-only-dave`. A new OIDC user lands on the not-authorized page until the admin gives them a role. `dave` (`dave@example.com`) is reserved for the pre-approval end-to-end step: the admin pre-approves his address and he signs in for the first time with a role already in place. No other scenario signs him in, so keep him unused if you want to repeat that step by hand.
- Keycloak admin console: http://keycloak.localhost:8081, `admin` / `dev-only-not-a-secret`.

## First-run admin steps
The seed (`seed.sample.yaml`) creates `lab-01` to `lab-06` and the rate rules once. The pools are named `<setup>_RP`; `pool_name_suffix: _RP` in the provider block of `config.sample.yaml` makes the provider report them under the setup names.

## Files
`config.sample.yaml` (the reference scenario's config), `seed.sample.yaml`, `keycloak/realm-hourglass.json` (imported with `--import-realm`), `compose.bundled.yaml`, `compose.split.yaml`, `compose.tls.yaml` and `make-dev-cert.sh` (the HTTPS variant), `push-images.sh`, `smoke.sh`; the end-to-end overrides are `../e2e/compose.bundled.yaml` and `../e2e/compose.split.yaml`. Distroless product images have no shell, so readiness is probed by two small curl containers (`deps-ready`, `stack-ready`) in the compose files.

## Dummy organization (dev-org)
`dev-org/dev-org.sh` stands up a separate local Hourglass built from this working tree, with an invented company, Northwind, to test manager roles by hand. Development only; CI and the end-to-end test do not use it. It has its own compose project (`hourglass-devorg`), its own volumes and its own ports, all bound to 127.0.0.1: Hourglass on http://localhost:8090 and Keycloak on http://keycloak.localhost:8095. It does not touch the stacks above, which use 8080 and 8081.

    deploy/dev-org/dev-org.sh up       # loads hourglass:dev and the simulator image if missing, starts the stack
    deploy/dev-org/dev-org.sh seed     # creates the organization through the real API; run it again any time
    deploy/dev-org/dev-org.sh scale    # grows it to the scale-test shape (below); run it again any time
    deploy/dev-org/dev-org.sh status   # what runs, plus the sign-in list read from the stack (--all lists every person)
    deploy/dev-org/dev-org.sh down     # stops; people and data stay
    deploy/dev-org/dev-org.sh reset    # stops and deletes this stack's volumes (and only those)

`seed` refuses to run unless the Hourglass container belongs to the `hourglass-devorg` compose project and publishes 127.0.0.1:8090, so it cannot seed another instance. It signs the local admin in, pre-approves the eleven people, signs each in through Keycloak (the OIDC flow), then sets the hierarchy, the monthly team tokens, three holds and a few assignments and one take-back through the API. A second run changes nothing. Keycloak keeps its users in a volume (the realm file is `dev-org/realm-devorg.json`), so `down` then `up` keeps everyone.

The organization: Carla Senior (manager) has Ana Lead (manager and developer), Ben Lead (manager) and Dana Dev (developer). Ana has Priya N., Sam Lee and Omar Reyes; Ben has Mei Tanaka, Luis Ortega and Nina Park. Tom K. (developer) has no manager. `seed`, `scale` and `status` print one sign-in list, read from the running stack each time (so it always matches the organization as it is now; a small organization is listed in full, a large one as managers in full plus one line per team) (user names are the first names in lower case, passwords `dev-only-<user name>`). Hourglass forces the local admin to change the initial password at the first sign-in; the script changes it to `dev-only-northwind-admin`.

### Scale test shape (`scale`)
`scale` grows the running organization to four managers under Carla Senior, each with 20 developers (about 85 people in Carla's team): Ana Lead and Ben Lead plus two new manager-only managers, with developers added until each has 20. Nobody is moved: people you already placed by hand count toward the 20, and anyone else (Dana Dev, Tom K., the admin) is left alone. New people are invented names from two fixed lists in `scale.py` (the same every run), with user names the first name in lower case and password `dev-only-<user name>`. They are created in the dev-org Keycloak through its admin API on 8095 (the dev-only admin credential), then signed in once, so each can use "Sign in with SSO". It also sets monthly team tokens for the two new managers, has Carla and the managers assign different amounts to about a third of their people, sets a few low balances (two near zero) and takes the free setups (one new hold each, spread over the teams). Everything goes through the real API; it adds only, never removes. It refuses to run unless the Hourglass and Keycloak containers belong to the `hourglass-devorg` project and publish 127.0.0.1:8090 and 127.0.0.1:8095. A second run reports `0 change(s)`; `status` prints the managers in full and one line per team (`status --all` lists everyone). To get back to the small organization, run `reset` then `up` and `seed`; `scale` works again afterwards.

Limits: usage on earlier days cannot be created through the API (the clock is real), so the per-day strips start short. Three setups are held (one near running out); they begin to burn a few minutes after `seed`, because the simulated lab pressure is smoothed over several one-minute polls. `seed` sets the poll interval to 1m and the simulated pressure to 0.7 for that reason. The projected run-out date uses the last 24 hours of burn, so it appears after the holds have run for about an hour.
