# Result: 02 map the UI, test and release machinery

Status: done (read-only scout). Repo HEAD = `91982db` = tag `v1.6.1` (tag dated 2026-12-02). No builds, tests or remote calls were run.

## Summary (answers to the six questions)

1. **UI.** React 18 + react-router 6 + Vite, in `ui/src/`. Routes in `ui/src/routes.tsx:15-23`: `/usage` (My usage, all roles), `/setups` (Setups, all roles); admin-only `/admin/users`, `/admin/setups`, `/admin/settings`, `/admin/service-accounts`, `/admin/audit`. `/login`, `/unauthorized`, `/change-password` are public-only (`shell/Gate.tsx:12`). Role gating is in `shell/Layout.tsx:22-26` (admin routes filtered out for non-admins) and `shell/TopBar.tsx:36-53` (nav "Admin" group only for admins). The API is the real gate (`routes.tsx:10`).
2. **Usage figures.** My usage shows Tokens left (`pages/usage/index.tsx:158`), Burning now (`:169`), Projected run-out (`:180`), Tokens per day (`:268`, via `pages/usage/BarChart.tsx`). Admin Users table shows Tokens left and Burned this month (`pages/admin-users/index.tsx:276, 289`); the per-hour burn appears only in the grant panel (`:143`). Setups page: Acquire (`pages/setups/index.tsx:24, 174-186`), Release on own hold (`:~283-290`). No deploy action exists in the UI.
3. **Design artefacts.** `docs/wireframes/project/` holds 8 HTML artboards `<Page>.dc.html` plus `canvas.json` (board x/y/w/h/title). `docs/design/` holds 6 change-request docs. `docs/ui-notes.md` (285 lines) holds the per-page rules (column widths, dialog behaviour, wording). New screens must follow `ui-notes.md` "Shared" (`:192`), "Dialogs (D101)" (`:279`) and the Setups rules (`:59-105`). The Setups wireframe is stated to be behind (`ui-notes.md:63`).
4. **Tests.** `ci.sh:5-14` runs in order: SPDX check, core-genericity check, licence check, `go build ./...`, `CGO_ENABLED=0` build, `go vet ./...`, Gazelle diff, `bazel build //...`, `bazel test //...`; stops at first failure. Run time is not stated in the repo. Go: `go test ./...` (`CONTRIBUTING.md:27`). UI: `cd ui && pnpm install --frozen-lockfile && npm run typecheck && npm test` (`CONTRIBUTING.md:38-43`), Bazel targets `//ui:test`, `//ui:typecheck`, `//ui:api_schema_drift_test` (`ui/BUILD.bazel:58, 72, 114`). e2e: `e2e/run.sh bundled|split|both|integration`, about 12-25 min per mode, needs Docker (`CONTRIBUTING.md:49`, `e2e/README.md`).
5. **Running locally.** `docker compose -f deploy/compose.bundled.yaml up -d --wait` (`deploy/README.md:11`), then http://localhost:8080 (plain HTTP on localhost). Local admin `admin` / `dev-only-not-a-secret`; Keycloak users `alice`, `bob`, `carol`, `dave` (`deploy/README.md:41-42`). Only four Keycloak users exist. No demo-data tool exists in `tools/`; the seed file creates setups and rate rules only (`deploy/seed.sample.yaml`, `deploy/README.md:46`).
6. **Release and upgrade.** Images are built with Bazel `rules_oci` (`docs/deploying.md:31-34`). `deploy/push-images.sh TAG [latest]` pushes `hourglass`, `hourglass-api`, `hourglass-ui` to `ghcr.io/panset` (`deploy/push-images.sh:1-25`). Pushing a tag `v*` runs `.github/workflows/release.yml`, which pushes the images and does not run tests. Upgrade promise: migrations are embedded and run at start, each in a transaction; no down migrations; back up before upgrading (`docs/deploying.md:659-666`). The only upgrade fixtures are `testdata/upgrade-d96a950` (UPG-1) and `testdata/upgrade-v1.1.0` (WGT-19). None is from v1.6.x.

Key gaps for the manager:
- No local way to create non-admin users without SSO. The local admin is the only non-OIDC account (`docs/deploying.md:430`). A dummy org of 11 people (senior manager + 3 + 2 x 3) needs either more Keycloak users or the pre-approved users list.
- The test fixtures do not cover the last published release (v1.6.1).
- `.orchestrator/manager-roles/INTENT.md` says answers are in `DECISIONS.md`. That file does not exist; the repo has `docs/decisions.md`.

## Question 1: UI structure

**Framework.** React 18.3.1, react-router-dom 6.28.0, Vite 5.4, Vitest 2.1 on jsdom (`ui/package.json`). Entry `ui/src/main.tsx`; providers in `ui/src/App.tsx:10-22` (ErrorBoundary, SessionProvider, BrandProvider, ToastProvider, then `Gate`).

**Gate (`ui/src/shell/Gate.tsx`).** Decides from the session alone:
- no session: `/login` (`:28-32`);
- `must_change_password`: only `/change-password` (`:36-38`);
- no roles: only `/unauthorized` (`:39-41`);
- `/`, `/login`, `/unauthorized`, `/change-password` redirect to `/setups` for admins, `/usage` for others (`:43-45`);
- otherwise `<Layout/>`.

**Page list (`ui/src/routes.tsx:15-23`).** Each is lazy-loaded from `pages/<name>/index.tsx`.

| Route | Title | Who sees it | Main file |
|---|---|---|---|
| `/usage` | My usage | all role users (the local admin sees the page without personal data: `pages/usage/index.tsx:64`) | `ui/src/pages/usage/index.tsx:61` |
| `/setups` | Setups | all role users | `ui/src/pages/setups/index.tsx:56` |
| `/admin/users` | Users | admin | `ui/src/pages/admin-users/index.tsx:180` |
| `/admin/setups` | Setup inventory | admin | `ui/src/pages/admin-setups/index.tsx:31` |
| `/admin/settings` | Settings | admin | `ui/src/pages/admin-settings/index.tsx` |
| `/admin/service-accounts` | Service accounts | admin | `ui/src/pages/admin-service-accounts/index.tsx` |
| `/admin/audit` | Audit log | admin | `ui/src/pages/admin-audit/index.tsx` |

Public pages: `pages/login/index.tsx`, `pages/change-password/index.tsx`, `pages/unauthorized/index.tsx`, `pages/not-found/index.tsx`.

**Navigation by role.** `Layout.tsx:22-26` filters admin routes out for non-admins. `TopBar.tsx:36-53` renders "My usage" and "Setups" for everyone, then an "Admin" group with the five admin routes for admins. The top bar also shows the balance and the lab pressure pill (`TopBar.tsx`, `ui-notes.md:194-203`). Admin users see a pending-count suffix on Users (`TopBar.tsx:29`).

**Where the requested data appears.**
- Users: `pages/admin-users/index.tsx`. Pending requests table (`:220-242`). All-users table with columns User, Role, Tokens left (`:276`), Burned this month (`:289`), Holding (`:294`), and a Grant action (`:305`). The grant panel shows balance and burn for one user (`:133-143`). Pre-approved users section (`:"Pre-approved users"`, `pages/admin-users/preapprovals.tsx`).
- Usage figures for self: `pages/usage/index.tsx` cards Tokens left (`:158`), Burning now (`:169`), Projected run-out (`:180`); holds table (`:~226-262`); Tokens per day (`:268`); ledger.
- Usage figures for reportees: not present. The brief's manager view is not built yet.
- Setups list: `pages/setups/index.tsx`. Columns Setup, State, Held by (`:256-273`), Cost (`:274`), action (`:276-290`): Release on own hold (`:~283-290`), Releasing badge when a release is pending, Acquire on free setups (`:174-186` is the handler). Acquire and release call `POST /api/v1/setups/{id}/acquire` (`:24`) and the hold release (`pages/usage/holdApi.ts`).
- Deploy: no UI action. A setup becomes "Deployed" from the provider's poll (`pages/setups/index.tsx:267-268`). Admin Setup inventory has Enable/Disable (`pages/admin-setups/index.tsx:15-24`) and per-setup actions in the edit panel (`docs/ui-notes.md:168`).

**Shared components.** `ui/src/components/index.ts` exports:
- `Table<T>` with `Column` (`components/Table.tsx:4-30`), `Clip` for cut text (`:75`);
- `Modal` (`components/Modal.tsx:56`) and `ConfirmDialog` (`:188`);
- `Button`, `LinkButton` (`components/Button.tsx:22, 29`);
- `Field`, `Input`, `Select` (`components/Field.tsx:21, 46, 50`);
- `Alert`, `ToastProvider`, `useToast` (`components/Alert.tsx:12, 37, 76`);
- `Badge`, `Chip` (`components/Badge.tsx:13, 18`);
- `Time`, `zoneLabel` (`components/Time.tsx:5, 10`);
- `ErrorBoundary`, `BrandMark`, `BuiltInMark`.
Shared admin helpers: `pages/admin-shared/useAction.ts`, `pages/admin-shared/fixtures.ts`. Data fetching: `ui/src/hooks/useApi.ts`, `usePolling.ts`. Display names: `ui/src/lib/person.ts`.

**Role check on the UI.** Per `routes.tsx:10`, the API enforces roles and the UI only reflects them.

## Question 2: Design artefacts

**`docs/wireframes/project/`** (`ls` output, 8 HTML files + `canvas.json`):
- `Main.dc.html` (developer My usage), `Setups.dc.html` (developer Setups), `Login.dc.html`, `Unauthorized.dc.html`, `AdminUsers.dc.html`, `AdminSetups.dc.html`, `AdminSettings.dc.html`.
- Format: standalone HTML with `<x-dc>` and `<helmet>` (`Main.dc.html` header). Naming is `<PageName>.dc.html`. `canvas.json` (`v: 3`) lists boards by file name with x, y, w, h, and title (`canvas.json` head).
- Wireframes name the Audit log link `#audit`, which goes nowhere (`docs/ui-notes.md:200`).

**`docs/design/`** (6 files, all dated change requests): `branding.md`, `integration-api.md`, `ledger-labels-onboarding.md`, `login-page-ux.md`, `reported-weights.md`, `setups-declutter.md`. Each opens with a status line and cites decision numbers (`D93`, etc.) in `docs/decisions.md`, and requirement ids (`UI-15`, etc.). `setups-declutter.md:3` states that the later amendment wins.

**`docs/ui-notes.md`** (285 lines). Per-page sections: Sign in (`:8`), Not authorized (`:22`), My usage (`:33`), Setups (`:59`), Users (`:107`), Setup inventory (`:145`), Settings (`:171`), Shared (`:192`), Differences from the spec (`:244`), Dialogs (`:279`). It says the spec is the contract and lists each rule with an id (UI-n) and a decision (Dn).

Stated UI rules a new screen must follow:
- Top bar layout and nav order (`:194-203`). Developer view shows only two nav items.
- Tables: Setups columns have fixed stated widths: State 176 px, Held by 296 px, Cost 176 px, action 112 px, Setup takes the rest; actions flush right; one line per cell (`:80`). Users table has no fixed widths stated.
- Money and number wording: tokens shown with one decimal (`:39`), "Cost (tokens / h)" header (`:93`), "Cost now X tokens / h, up to Y tokens / h at the highest multiplier (N×)" (`:90-102`).
- Dialogs (D101, `:279-285`): one `Modal` with a header (title and × labelled "Close"), scrolling body, footer. Close by ×, Escape, or backdrop per kind; forms and one-time secrets ignore backdrop; no close while busy; focus returns to the opener.
- People display (`:222-230`): display name is session `display_name`, else username, else email (`:203`). Names cut at fixed character counts with the full text in `title`.
- Pre-approval and grant wording: "Approving credits the monthly allowance" (`pages/admin-users/index.tsx:239`).

## Question 3: Tests

- **`ci.sh`** (14 lines): `set -euo pipefail`; runs `tools/check_spdx.sh`, `tools/check_core_generic.sh`, `tools/check_licenses.sh`, `go build ./...`, `CGO_ENABLED=0 go build -o /dev/null ./cmd/hourglassd`, `go vet ./...`, `bazel run //:gazelle -- update -mode=diff`, `bazel build //...`, `bazel test //...` (`ci.sh:5-14`). Stop-at-first-failure (`CONTRIBUTING.md:35`). Duration: not stated in the repo.
- **Go tests:** `go test ./...`; race on internal: `go test -race -count=1 ./internal/...` (`CONTRIBUTING.md:27-28`). Scale tests behind `HOURGLASS_SCALE_TEST=1` (`CONTRIBUTING.md:53-66`).
- **Contract and permissions:** `internal/api/contract_test.go` and `internal/api/permissions_test.go` (`CONTRIBUTING.md:84`). Route tests named per requirement, e.g. `TestHOLD2_ReleaseRefusedWhileDeployed` (`CONTRIBUTING.md:133`).
- **UI tests:** Vitest. Local: `cd ui && npm test`. Bazel: `//ui:test` (`ui/BUILD.bazel:58`), `//ui:typecheck` (`:72`), `//ui:api_schema_drift_test` (`:114`, checks `ui/src/api/schema.gen.ts` against `api/openapi.yaml`; regenerate with `npm run gen:api`, `ui/package.json`).
- **e2e (`e2e/`):** `e2e/run.sh <bundled|split|both|integration>` (`e2e/README.md`). One Playwright test: `e2e/browser/tests/acceptance.spec.ts` (Chromium, one worker), steps A0 to A9 plus added steps. Integration: `e2e/browser/tests/integration.spec.ts`, scenario I0-I10, W1-W6, U20-S3. Needs Docker, Bazel 7.4.1, Node, free ports 8080, 8081, 8990, 8091 (and 9100 for integration). About 12-25 min per mode, 18-26 min integration. Artifacts in `e2e/out/`.
- **e2e seeding of users and roles:** users are not seeded in the stack. The test signs in as `alice` via Keycloak, and the admin approves her in the UI (step A2); `dave` is pre-approved through the admin page (step A2p). Keycloak realm is `deploy/keycloak/realm-hourglass.json` (`e2e/README.md`, step A2p). Setups come from `deploy/seed.sample.yaml` (`deploy/README.md:46`); the integration run uses `/etc/hourglass/seed.yaml` (`e2e/config.integration.yaml:9`).
- **Smoke:** `deploy/smoke.sh bundled|split`, about 2-5 min (`CONTRIBUTING.md:49`).
- **Upgrade tests:** see question 6.

## Question 4: Running locally

- **Compose stack (preferred):** `docker compose -f deploy/compose.bundled.yaml up -d --wait` (one container) or `deploy/compose.split.yaml` (API and UI). Build the images first: `deploy/load-images.sh` (needs Bazel 7.4.1 and Docker) (`deploy/README.md:6-11`). TLS variant: `deploy/compose.tls.yaml`, `deploy/make-dev-cert.sh` (`deploy/README.md:18`).
- **Seeded accounts:** local admin `admin` / `dev-only-not-a-secret`, forced password change on first sign-in (`deploy/README.md:41`). Keycloak users `alice`, `bob`, `carol`, `dave` / `dev-only-<name>`; a new SSO user sees the not-authorized page until approved (`deploy/README.md:42`). Keycloak admin console on port 8081.
- **Config:** `deploy/config.sample.yaml` is the reference config. Hourglass reads `HOURGLASS_CONFIG` (or env vars only), keys in `docs/deploying.md:98-120`; `seed:` path points at the seed file (`docs/deploying.md:117, 595-612`). `database` defaults to `hourglass.db` (`internal/config/config.go:137`).
- **Dev UI against a running API:** `cd ui && npm run dev` (Vite dev server), with `HOURGLASS_CORS_ALLOWED_ORIGINS` on the server set to the dev origin (`CONTRIBUTING.md:38-45`).
- **Other examples:** `examples/custom/` (config.yaml, seed.yaml, `cmd/labd`) is an extension example; `testdata/` holds only the two upgrade fixtures; `tools/` holds only SPDX, licence and genericity checks, no demo-data generator.
- **Local users with different roles without SSO:** the only non-OIDC account is the local admin (`docs/deploying.md:430`). Local `POST /auth/local` is for that account only (`docs/deploying.md:379-402`). Other roles come from OIDC sign-in, then approval or pre-approval. Pre-approval sources: the admin page (`docs/deploying.md:355`), the admin API (`:377-416`), or `preapproved_users_file` (`docs/deploying.md:139-150`). An email in the file or the list gets its roles at first sign-in. No way to create a developer or admin locally without OIDC was found.

## Question 5: Release

- **Build:** Bazel with `rules_oci`, no Dockerfile. Each image for `linux/amd64` and `linux/arm64`, base `gcr.io/distroless/static-debian12:nonroot` pinned by digest in `MODULE.bazel` (`docs/deploying.md:31`).
- **Images:** `hourglass` (bundled), `hourglass-api`, `hourglass-ui`. Test images `hourglass-e2e`, `hourglass-api-e2e`, `hourglass-vcsim` are never pushed (`docs/deploying.md:33-39`).
- **Push:** `deploy/push-images.sh TAG [TAG...]` runs `bazel run //deploy/images:push_<name> -- --tag TAG` for the three product images (`deploy/push-images.sh:1-25`). Registry: `ghcr.io/panset`, set in `deploy/images/BUILD.bazel` (`REGISTRY`), overridable with `HOURGLASS_REGISTRY` (`docs/deploying.md:51-58`). Needs `docker login ghcr.io` (write:packages).
- **Automated release:** `.github/workflows/release.yml` runs on tags `v[0-9]*`. It pushes the three images under the tag and, unless the tag has a hyphen, also `latest` (`.github/workflows/release.yml`). It does not run tests; `ci.sh` must run first (`release.yml` header, `docs/deploying.md:57`).
- **Latest version:** tag `v1.6.1` (`git tag`), on commit `91982db`, which is HEAD of `main`. `git log v1.6.1..HEAD` is empty. Tag order: v1.1.0 ... v1.6.0, v1.6.1 (`git tag`). Release notes per version are in `docs/deploying.md` (e.g. "Upgrading to v1.6.0", `:737`).
- **How merges to main happen:** from `git log --first-parent main`, the recent commits appear as direct commits on `main` with requirement ids in the subject, with no PR number. `git log --merges` shows one merge commit in the visible history (`87b46ea`, "Merge vSphere provider and pressure source"). `git log main | grep '(#'` finds nothing. `CONTRIBUTING.md:7` and `:158` say to keep commits small and not to rewrite pushed history; no PR policy is written. Appears to be direct commits to main, not PRs (inference from history; no remote was contacted).
- **Not verified:** whether `v1.6.1` images were pushed (that needs registry access, not allowed here).

## Question 6: Upgrade path

- **Promise (`docs/deploying.md:659-666`):** "Schema changes ship as numbered SQL migrations embedded in the binary and applied at start, each in a transaction. To upgrade, back up, stop, start the new binary, and check `/healthz`." No down migrations; to go back, restore the backup (`:663`). Each release section states its migration and config changes (for example migration 0005 `:671`, 0006/0007 `:677`, 0008 `:689`, v1.3.0 `:706`, v1.6.0 `:737`). v1.6.0 has no migration and no config or API change (`:739`).
- **Rollback caveat:** an older binary refuses a newer schema: `database schema version N is newer than this binary` (`:673`, `:681`, `:693`). The branding section says a release older than branding refuses a `branding` config block (`:273`).
- **Tests that exercise old data under a new binary:**
  - UPG-1: `TestUPG1_ReleaseDatabaseUpgradesAtStartAndKeepsEveryNumber` (`internal/app/upgrade_test.go:85`). Uses `testdata/upgrade-d96a950/` (`:23-37`): a database written by the release at commit `d96a950`, plus recorded responses (`testdata/upgrade-d96a950/README.md`, `CONTRIBUTING.md:71-73`). `d96a950` is in tag v1.1.0.
  - WGT-19 on v1.1.0 data: `TestWGT19_MigrationRewritesNoRowOfV110Database` (`internal/app/upgrade_v110_test.go:302`), `TestWGT19_ApplicationStartUpgradesV110DatabaseAndKeepsEveryNumber` (`:344`), and `TestWGT19_ReplayV110PollsWithFeatureOff` (`internal/collector/upgrade_v110_replay_test.go:61`). Uses `testdata/upgrade-v1.1.0/`.
  - **No fixture exists for v1.6.x** (the last published release). The two fixture folders are `upgrade-d96a950` and `upgrade-v1.1.0` only (`ls testdata`). So the upgrade from the current published images is not exercised by any test found.
- **Where state lives in a deployment:**
  - SQLite database. Default file `hourglass.db` (`internal/config/config.go:137`), overridable by `HOURGLASS_DATABASE` (`:186`). In the image the working directory is `/data`, owned by uid 65532; compose uses named volume `hourglass-data:/data` (`docs/deploying.md:45-86`, `deploy/README.md`).
  - Settings are stored in the database (`docs/deploying.md:183`). The seed marker is a row in the settings table (`docs/deploying.md:597`).
  - Config file (`HOURGLASS_CONFIG` path) and env vars (`HOURGLASS_*`), and optional files: pre-approved users file, branding image files. Branding must not sit in the container filesystem (`docs/deploying.md:272`).
  - Backup: `docs/deploying.md:623` ("Backup and restore").

## Files changed

- Written: `.orchestrator/manager-roles/tasks/02-map-ui-release/PROGRESS.md`, `.orchestrator/manager-roles/tasks/02-map-ui-release/RESULT.md`.
- No other file was written.

## Commands run

- Read-only: `ls`, `find`, `cat`/Read on repo files, `git tag`, `git log` (several forms, including `--first-parent`, `--merges`, `--oneline v1.6.1..HEAD`, `grep '(#'`), `git rev-parse`, `git merge-base --is-ancestor`, `git show`-equivalent `git log -1 --format`.
- Not run: builds, tests, bazel, docker, npm, anything that reaches a registry or remote.

## Confidence and gaps

- **Verified:** route list, gating, page files, shared component exports, CI script steps, release workflow and push script, upgrade doc text, fixture folders, tag `v1.6.1` at HEAD.
- **Inference (marked):** merges to main are direct commits (from history shape, not from GitHub settings). Whether any PR is configured as required is unknown.
- **Not determined:** `ci.sh` run time (not documented); whether `v1.6.1` images exist in the registry; the exact Keycloak realm user list beyond the four named in `deploy/README.md:42`; whether `deploy/keycloak/realm-hourglass.json` contains more users (not read); whether any DB migration tests cover v1.6.x data (none found by name).
- **Not read in depth:** `docs/SPEC.md`, `docs/decisions.md`, `docs/progress.md`, `internal/api` route table, `pages/admin-settings`, `pages/admin-audit`, `pages/admin-service-accounts`, `docs/design/*` bodies beyond headers.
- **Discrepancies:** `INTENT.md` names `DECISIONS.md` (missing; `docs/decisions.md` exists). `docs/ui-notes.md:33` names My usage as `/`, but the route is `/usage` (`routes.tsx:16`). The wireframe note at `ui-notes.md:63` says the Setups wireframe is behind.
