# 23 Final run before v1.7.0: FINAL

**Verdict: GO for release v1.7.0.** All six parts ran on the frozen tree and passed. Nothing was skipped. Two
checks were done differently from the brief's wording. The narrow-window look used Chromium device emulation at
390 px (Playwright), because the Chrome window could not be resized. The month rollover ran on the bundled
upgraded database only. Neither changes the verdict; the reasons are in "Not done as written". Before the commit,
someone needs to act on three hygiene items (end of this file).

Date 2026-12-08, 06:12 to 08:00 PST. Tree: branch `manager-roles`, uncommitted, base `v1.6.1` = `91982db`.
`git status --short | shasum` first and last: `17ce59eeb72ee1277a68ba68ff85e21fbc2d629a` (identical; 571 lines,
`git-status-before.txt`). No product file changed. Nothing committed, pushed, tagged or published, and no registry
login. Ports 8080/8081 and `~/standing-instance` were never touched. Nobody changed the tree during the run.

| # | Part | Result | Counts | Evidence |
|---|---|---|---|---|
| 1 | Static and unit | PASS | `./ci.sh` exit 0: SPDX, core-generic, licences, go build, no-tag build, go vet, Gazelle `-mode=diff` printed no diff, `bazel build //...` (229 targets), `bazel test //...` **41/41 pass** (4 executed, 37 cached). `go build/vet` ok; `go test -count=1 ./...` **858 top-level + 1237 subtests pass, 0 fail**, 36 packages (5 with no tests). UI `pnpm typecheck` ok, vitest **32 files, 513 tests pass** | `ci.log`, `ci.exit`, `go-buildvet.log`, `gotest.json`, `ui.log` |
| 2 | Upgrade tests on the recorded v1.6.1 DB | PASS | 16 `TestUPG*` pass, 12 of them `TestUPG4_*` (incl. the v1.6.1 compat replay: **136 recorded responses, 13 writes**). Added fields: **11**, the same as the first verification: `users[].has_own_tokens`, `users[].manager`, `users[].team`; `/me` `assigned_to_you_tokens`, `has_own_tokens`, `latest_takeback`, `manager`, `manager_can_take_back_allowance`, `taken_back_from_you_tokens`, `team_tokens`; `settings.manager_take_back`. `team_burn` is not among them: it is only on `GET /team`, a new endpoint, so the count did not change | `upgrade-tests.txt`, `gotest.json` |
| 3 | Upgrade from the published images | PASS | Bundled and split, real volumes, ports 38080/38081/38091: **58 recorded responses** per deployment. No status change and no removed field. Every difference comes from the hold burning (one new debit), pressure, or `last_login_at`. Additions are exactly the 11 fields. Ledger rows, user_roles, users, holds, settings and pre-approvals are row-identical. Schema 8 -> 9. The active hold keeps debiting after the upgrade. dave acquires and releases. Manager feature: team ledger sums to 80 = team tokens left; alice's ledger sums to her balance. Skew: v1.6.1 UI on the new API works (HTTP, 58 responses, browser). The v1.6.1 API on the migrated DB exits 1 with `database schema version 9 is newer than this binary (8)`. Failed migration: new image exits 1 naming 0009, `.dump` sha unchanged, schema 8, v1.6.1 serves all 58 again. Rollover on the upgraded DB matches the v1.6.1 pattern | `upg/` (see below) |
| 4 | e2e | PASS | `both` exit 0: **bundled** acceptance 1 test / 18 steps + managers 1 test / 10 steps (1132 s); **split** the same, 18 + 10 (1143 s). `integration` exit 0: 1 test / **22 steps** (I0-I10, W1-W6, U20, U22, S1-S3; 1491 s). With no `E2E_*` set, the resolved compose config is identical to v1.6.1's for bundled (137 lines), split (152) and integration (139) | `e2e-both.log`, `e2e-integration.log`, `e2e-steps/`, `cfg/` |
| 5 | Dummy organization from scratch | PASS | `load_hourglass` ok (same image id `1ee123286296`); `reset`, `up`, `seed` (11 people, hierarchy 9 changes), `seed` again (**0 changes**), `status` (11 people, documented shape), `scale` (201 changes; Ana, Ben, Nuno, Orla **20 developers each**, Carla's team 85), `scale` again (**0 changes**), `status`, `status --all` (87 people). `status --all` against the live admin API: **0 differences** in 87 people. New people zane and abel sign in by SSO. In the browser as Carla, My team expanded (wide view, Chrome at 1300 px): pinned header while scrolling, team burn line ("Team: 10.0 tokens / h · 3 people"), sort by Burning now (descending, inside each team). At **390 px** (emulated): `scrollWidth` 390 = viewport, so no sideways page scroll; the table scrolls inside its own container; filter, Collapse/Expand all and the Assign dialog (358 px wide) work. Stack left running in the scale shape | `devorg/`, `narrow.cjs`, `narrow.json`, `shots/` |
| 6 | Repo hygiene | PASS with action items | No `-shm`/`-wal`, `__pycache__`, logs or build output outside `.orchestrator/`, and `.gitignore` covers them. No credential-shaped value, private hostname or non-loopback IP in the changed or untracked files outside `.orchestrator/`. No company name besides Northwind, and no product name besides the project's own tools. v1.7.0 is consistent everywhere. v1.6.1 is not claimed as current. Three items need action, listed below | below |

## Part 3 detail (`upg/`)
- Harness: `upg/compose.yaml` (project `hg23upg`, copied from task 16's, plus a `clock` profile running
  `hourglass-e2e:dev` on 38091), `upg/upg23.py` (task 16's `upg.py` extended with ledger entries matched by id,
  `waitdebit`, `devcycle` and `feature`), `upg/lib.sh`, `upg/dbcmp.sh`. Images: `ghcr.io/panset/hourglass{,-api,-ui}:v1.6.1`
  (pull: up to date), and `hourglass{,-api,-ui}:dev` plus the e2e and vcsim images loaded from this tree (`upg/load-images.log`).
- State created through the v1.6.1 API (`seed-bundled.json`, `seed-split.json`): local admin password changed; settings
  (allowance 250, enforcement on, 3 holds, 1m poll); 4 pre-approvals (one unused); alice (developer), bob
  (developer + admin), carol (admin) signed in by SSO; dave signed in pending, then approved; grants +50/-20; a reset; an
  active hold (alice, lab-03, simulator pool and pressure 0.7 so it really debits: 2 debit rows on v1.6.1 before the
  upgrade); an acquired and released hold (dave); a service account.
- Bundled: `compare-bundled.txt`, `dbcmp-bundled.txt` (rows 1-9 identical; cached balance = old + new rows = ledger
  sum for every user), `devcycle-bundled.json`, `feature-bundled.json`, `rollover-bundled.txt`, `clock-bundled.log`.
- Split: `compare-split.txt`, `dbcmp-split.txt`, `devcycle-split.json`, `feature-split.json`; skew `skew1-pages.txt`,
  `compare-skew1.txt` (0 non-volatile differences from new/new), `skew2-oldapi-refuses.log`; extra direction
  (new UI + v1.6.1 API on an unmigrated clone) `compare-skew3.txt`; screenshots `shots/skew1-*`, `shots/skew3-*`.
- Failed migration (task 16's method): on a clone of the v1.6.1 bundled volume, I planted a ledger row for a missing
  user with foreign keys off. `fail-new.log` shows `migration 0009_manager_roles: constraint failed: FOREIGN KEY
  constraint failed`, exit 1, no restart. `dbfail-before.sha` = `dbfail-after.sha`, and the schema is still 8. v1.6.1
  started on the same volume and `compare-afterfail.txt` holds its 58 responses. They differ only by the planted grant,
  lab-02 no longer deployed (I had removed its pool), the burn and logins.
- Rollover: I used the clock control of the e2e test build (`hourglass-e2e:dev`, `PUT /clock` offset `561h31m16s`, to
  2027-01-01 00:01Z) on the upgraded bundled volume. It closed 2026-12 for 4 users and wrote, per user and in id order,
  an `expiry` of the whole leftover in 2026-12 and an `allowance` of 250000 mt in 2027-01, all at one timestamp. The
  local admin got nothing and every balance afterwards is 250000. That is the same per-user pattern as the recorded
  v1.6.1 `testdata/upgrade-v1.6.1/rollover.json`. Bob's team tokens: expiry -80 in 2026-12 and monthly +100 in 2027-01.
- Seen on the way, not a defect: a release while the provider still reports the setup answers 202. v1.6.1 does the
  same (its seed release on the split stack got 202) and documents it in the v1.6.1 OpenAPI.

## Not done as written (and why it does not change the verdict)
- Narrow window: `resize_window` reported success, but the Chrome window stayed at 1300 px (`innerWidth`
  1300). Same-origin iframes are refused (framing is blocked). So the 390 px check ran in Playwright's Chromium with a
  real 390 x 844 viewport, `isMobile`, DPR 2 (`narrow.cjs`, `narrow.json`, `shots/narrow-390-*`). The wide look was in
  Chrome at 1300 px. The narrow layout was checked through emulation, not a resized desktop window.
- Rollover was run on the bundled upgraded database only, not the split one. Both share the same API binary and
  migration, and the Go test `TestUPG4_RolloverOnTheUpgradedDatabaseGivesEveryUserWhatV161Gave` covers it too.
- Skew 1 (v1.6.1 UI with the new API) was checked over HTTP (index, assets, 5 routes, 58 API responses) and in Chrome
  as alice (My usage, Setups). Admin pages of the old UI were seen over HTTP only.
- No failures. Nothing skipped.

## Observations (minor, for the owner, not blocking)
- At 390 px, 93 controls are under 24 px tall, all of them text links or link-style buttons ("Expand all" 19 px, names
  20 px, sortable headers 17 px). Whether that matters is a judgement call; buttons such as Assign, Take back and the
  team toggle are larger.
- The team burn line was seen on Ana's row only. The other managers' teams had no holds burning at the time of the look.

## Hygiene lists (part 6)
**Must not be committed / needs a decision (untracked, not ignored):**
1. `.orchestrator/` holds 1,554 untracked files from six jobs (setups-declutter 708, manager-roles 458 plus this
   folder, ledger-labels-onboarding 147, reported-weights 119, integration-api 79, ext-feedback-names-modal 43). Among
   them are 480 `.log`, 277 `.png`, 34 `.jpg` and 90 `.exit` files. Earlier jobs did commit some logs and images
   (181 tracked in `.orchestrator/`), so this is the owner's choice. A plain `git add .orchestrator` takes all of them,
   other jobs' included.
2. Untracked, not ignored, over 500 KB (8 files, `hygiene-large-untracked.txt`):
   `.orchestrator/manager-roles/tasks/{16-verify,18-fix-backend,20-reverify,22-verify-n1,23-final-run}/gotest.json`
   (about 1.9 MB each) and `.orchestrator/setups-declutter/tasks/10-verify/mut/M26.log` (1.1 MB), `.../17-verify/mut/M33.log`
   (0.9 MB), `.../10-verify/mut/M10.log` (0.8 MB).
3. `docs/progress.md:218-222` still says the real-image upgrade run and the last full e2e run "are part of the final run
   (task 23)" and that "Openable by v1.6.1" was not shown by running v1.6.1 "unless task 23 records otherwise". This run
   records it (part 3). The text will be stale once this report is accepted.

**Covered already:** `.gitignore` (diff in the tree) ignores `*.sqlite3-shm`, `*.sqlite3-wal`, `__pycache__/`; it
already ignored `*.db*`, `/e2e/out/`, `.DS_Store`. The previously flagged `testdata/upgrade-v1.6.1/*-shm/-wal` and
`deploy/dev-org/__pycache__/` are now ignored. The ignored scratch databases under `.orchestrator/manager-roles/tasks/06-*`
and `07-*` stay out. Outside `.orchestrator/`, the 65 untracked files are all product, test, doc and fixture sources.

**Credentials / hostnames** (added lines since v1.6.1 plus untracked files, outside `.orchestrator/`): no private-key,
GitHub, AWS, Slack, OpenAI-style or JWT-shaped value. The only password literals are the documented `dev-only-*`
values (`dev-only-not-a-secret`, `dev-only-northwind-admin`, `dev-only-e2e-admin-password`, `dev-only-<user>`). Every
other password or secret match is a variable reference. Hostnames: `github.com/panset`, `example.com`, `quay.io`,
`fonts.googleapis.com`, `host.docker.internal`, `opensource.org`, `modernc.org`. The only IP is `127.0.0.1`. Nothing
else to list.

**Company or product name candidates** (case-insensitive, reported, not judged): Northwind (66), Keycloak (77),
panset (28, the GitHub owner), GitHub (28), Docker (15), vCenter (4), vSphere (2), Bazel (4), Playwright (3). "apple"
(3) and "meta" (2) are `apple_touch_icon` and the HTML meta tag. A scan of capitalised words not in the system
dictionary found only invented people (Carla, Priya, Aiko, ... the scale lists), Go identifiers and place names in
time zones (Europe, Kolkata, Tokyo, Angeles). The name of the standing local instance does not appear.

**Versions:** v1.7.0 appears in `api/openapi.yaml` (12), `ui/src/api/schema.gen.ts` (12), docs (deploying,
integrating, progress, decisions D108/D122, design), 5 Go tests and 4 UI files, always as this release. The other
`1.7.0` hits are dependency versions (bazel_skylib, es-module-lexer). The OpenAPI `info.version` is `1.0.0`, as at
v1.6.1, and the binary version is stamped at build time (`internal/version`). v1.6.1 appears only as the previous
release (upgrade sections, fixtures, compat comments, D113 "latest published tag", historical).

## Cleanup
Upgrade stack `hg23upg` and volumes `hg23_vb`, `hg23_vs`, `hg23_vfail`, `hg23_vs_old` were removed. Containers, volumes
and networks equal the baseline lists. The pulled v1.6.1 images are kept. The dev-org stack `hourglass-devorg` is left
running on 8090/8095 in the scale shape. No git worktree was added. The Chrome tabs are closed. Database copies went
to the session scratchpad, not the repo. A v1.6.1 `deploy`/`e2e` extract for the config comparison also went to the
scratchpad.
