# 16 (S8) Independent verification of manager roles: VERIFY

Date: 2026-12-07. Verifier: task 16. Tree: branch `manager-roles`, uncommitted, base `v1.6.1` (91982db).
`git status --short | wc -l` before: **560**; after: see the end of this file. No product file was left changed;
no commit, push, tag or image publish. Port 8080/8081 (standing instance) never touched.

## Overall verdict

**Ready for the owner's manual test**, with two "should fix" defects and several minor ones listed below
(none is a blocker). The owner's hard constraint holds: the published v1.6.1 images (bundled and split) were
upgraded in place on real volumes with no manual step, every recorded response came back with only the
11 expected additive fields, ledger/roles/balances are row-identical, both skew directions work, and a failed
migration leaves a database the v1.6.1 image starts on again.

## Ranked defects

### D1. should fix: a manager sees the names of managers outside their tree (V3)
- Rule: V3 "A manager cannot see anyone outside their tree."
- Steps (reproduced live on the dev-org stack, `attack.log`): Ben Lead (peer of Ana under Carla) assigns 7 own
  tokens to Mei Tanaka (Ben's report); admin moves Mei from Ben to Ana (`PUT /admin/users/{mei}/manager`);
  Ana calls `GET /api/v1/team`.
- Expected: nothing about Ben (he is outside Ana's tree).
- Actual: Mei's `this_month.assigned_to_them` is `[{"actor_id":4,"display_name":"Ben Lead","tokens":67}]`
  (the person-details dialog shows it as "assigned to them by Ben Lead").
- Fault: `internal/api/handlers_team.go:579` (`TransferSums` over every manager) and `actorList` at
  `:615-628`, which keeps every `k.manager` without checking it is the viewer or in the viewer's tree.
  Test gap: `TestMGR10_ManagerSeesTheWholeTreeAndNothingElse` (`manager_roles_test.go:125`) only searches two names.
- Owner may decide this history is acceptable; if not, name such actors "another manager".

### D2. should fix (rare): after a manager role is removed and given back in the same month, a senior manager can take back the admin's fresh credit (B6)
- Rule: B6 "a manager can take back from a sub-manager's pool only the unassigned part of what they themselves assigned into it."
- Steps (temporary service test, copy in `adversarial_test.go.txt`, `TestVerify16_TeamTakeBackAfterRoleRemovedAndRestored`):
  Carla assigns 120 team tokens to Ana; admin removes Ana's manager role (T6 expires Ana's 120); admin gives the
  role back and sets 50 monthly (credited at once); Carla takes back 50 team tokens from Ana.
- Expected: refused (Carla's 120 expired; the 50 are the admin's).
- Actual: allowed: transfer written, Ana's team tokens 50 -> 0, Carla +50.
- Fault: `internal/ledger/service.go:766-770` uses `TransferNet` for the period, which ignores the T6 expiry
  (`ExpireTeamTx`, `service.go:975`); `TakeBackMax` (`internal/ledger/team.go:168`) then takes min(120, 50).
  Fix idea: count net only from transfers after the member's latest team expiry in the period.

### D3. minor / owner question: a monthly amount changed from 0 to a positive amount in a later month is credited at once (T2)
- Rule: T2 "A change applies from the next month start ...; the first amount set for a manager who has none yet is credited immediately."
- Steps (temporary test, deleted): Nov: set 100 (credited), set 0; Dec rollover writes no monthly row; Dec 10:
  set 100 -> `credited_now_tokens: 100`, Ben has 100 at once.
- Fault: `CreditsNow` (`internal/store/teams.go:500-508`) asks only "no monthly row this period since the last
  expiry"; `SetMonthlyTokens` credits when it holds (`internal/ledger/service.go:939-952`). The UI shows
  `credits_now_if_saved`, so the admin is warned. Whether "0 this month" counts as "has none yet" is the owner's call.

### D4. minor: month-start dates are shown in the browser's zone, not the deployment's
- Steps: dev-org (server timezone UTC) viewed from a PST browser: My team note "on Dec 31 your team tokens refill
  to 1,000", Teams card "1,800 from Dec 31", Monthly dialog "From Dec 31" (`shots/screenshot-1796711171099-11.jpg`,
  `shots/screenshot-1796711181471-12.jpg`, `shots/narrow-carla-team.png`).
- Expected (UX.md): the next month start, Jan 1.
- Actual: Dec 31 (Jan 1 00:00 UTC formatted in PST).
- Fault: `ui/src/pages/team/index.tsx:116` and `ui/src/pages/admin-teams/index.tsx:88` format with the browser zone
  (builder deviation 11-ui #6). Confusing for admins in a zone behind the server.

### D5. minor: the top-bar team tokens stay stale after an Assign
- Steps: Carla assigns 10 team tokens to Ana on My team: the card shows 691.0, the top bar keeps "701 team tokens"
  for up to 60 s (`shots/screenshot-...` taken at 22:24; zoom after 8 s still 701).
- Fault: `ui/src/shell/TopBar.tsx:20-21` refreshes `/me` every 60 s only; the team pages do not invalidate it.

### D6. minor: "took back 1 tokens"
- Priya's take-back notice reads "Carla Senior took back 1 tokens on Dec 7: probe." (`shots/screenshot-1796711158372-10.jpg`).
- Fault: `ui/src/pages/usage/index.tsx:165` (no singular).

### D7. minor (hygiene, must handle before any commit)
- Untracked, not ignored, would be picked up by `git add testdata deploy`: `testdata/upgrade-v1.6.1/hourglass.sqlite3-shm`
  and `-wal` (the -shm changed at 20:04, an hour after the fixture was written, so something opened the fixture in
  place once; the fixture itself is intact and every test copies it), `testdata/upgrade-v1.1.0/hourglass.sqlite3-{shm,wal}`
  (pre-existing), `deploy/dev-org/__pycache__/seed.cpython-313.pyc`. The README of the v1.6.1 fixture says "no WAL file".

### D8. minor (tests): weak or missing assertions
- `e2e/browser/tests/managers.spec.ts:538`: the projected run-out check is the regex
  `/Projected|not this month|not burning|[A-Z][a-z]{2} \d+/`, which matches almost any row text: scenario 2's
  "projected run-out" is visited, not asserted. The other six scenarios are really asserted (exact figures,
  wording, API status codes).
- Break b3 (team take-back using `left` under value 2) was caught only by the pure table test
  `TestMGR7_TakeBackMaxAndReasonWorkedExamples`; no service or API test covers B6 under `anything_left`.
- No test counts the Add-people audit rows (D2), and none asserts the personal balance and pool after the developer
  role is removed (T7) (from the read-only rule map, inference not run).
- D1's test gap above.

### D9. minor (docs): take-back notice window
- `docs/design/manager-roles.md:30` says "latest take-back made in the last 7 days"; the code
  (`internal/api/handlers_user.go:301`, current period only) and UX.md 6.1 ("ends after 7 days or at month end")
  also end it at month end. Doc should say both.

### D10. minor (tooling): `E2E_CONFIG_ONLY=1 e2e/run.sh <mode>` deletes `e2e/out/<mode>`
- `e2e/run.sh:47` runs `rm -rf "$out"` before the config-only return at `:64`. Running it while a real run of the
  same mode is in progress deleted that run's rewritten realm file (I did this by accident and restarted the run).

### Low / inference only
- R2 race (inference, same pattern as v1.6.1): `Acquire` checks roles before its transaction
  (`internal/holds/holds.go:178-187`), so a roles PUT racing an acquire could leave a manager-only user holding a setup.
- Under `go test -race`, 12 of 140 concurrent ledger writes hit `SQLITE_BUSY` after the 10 s busy timeout; none without
  `-race` in 3 runs. Load artifact, noted only.

## Open questions for the owner
1. D1: may a manager see a former manager's name in a member's this-month figures?
2. D3: should setting an amount for a manager whose amount was 0 this month credit at once?
3. Manager-only users see every setup holder on Setups (outside their tree), as developers already do; V3 read
   literally forbids it. Keep?
4. During skew, a v1.6.1 Users page that saves roles without `manager` silently removes it (T6 expires the pool) for a
   manager with no reports; `docs/deploying.md` mentions it. Acceptable?
5. The Assign/Take back dialogs' preview lines computed in the browser (from task 11): keep or drop.

---

## Part 1. Run everything

| What | Command | Result |
|---|---|---|
| CI | `./ci.sh` (`ci.log`, `ci.exit`=0) | SPDX, core-generic, licenses, go build/vet, Gazelle diff clean, `bazel build //...`, `bazel test //...`: 41/41 targets pass (21 executed, 20 cached) |
| Go tests | `go test -count=1 -json ./...` (`gotest.json`) | 848 top-level + 1235 subtests pass, 0 fail, 0 skip. api 230, app 51, auth 65, store 84, ledger 51, holds 33, settings 12 |
| UI | `npm run typecheck && npm test` (`ui.log`) | typecheck ok; 30 files, 480 tests pass |
| e2e both | not re-run | task 14 `full.log` (exit 0; bundled and split: acceptance 18 steps + managers 10 steps each) started 21:26:41, after the newest product-file mtime (21:26:40, `managers.spec.ts`); image IDs loaded by my later run are identical, so the same tree |
| e2e integration on alt ports | `E2E_HTTP_PORT=28080 ... e2e/run.sh integration` (`e2e-integration.log`) | exit 0: 1 test, 22 steps (I0-I10, W1-W6, U20, U22, S1-S3) all ok in 24.0 min on ports 28080/28081/28990/28091/29100; receiver override works |
| default config unchanged | v1.6.1 `docker compose ... config` vs `E2E_CONFIG_ONLY=1 e2e/run.sh <mode>` with no E2E_* set (`cfg/`) | identical for bundled, split, integration (only diff: the script's own "== start" echo line) |

Verdict: green.

## Part 2. Upgrade from the published v1.6.1 images (real images, `upg/`)
- Images: `ghcr.io/panset/hourglass{,-api,-ui}:v1.6.1` pulled; new images `hourglass{,-api,-ui}:dev` loaded from this
  tree by `deploy/load-images.sh`. Own compose project `hg16upg` on 127.0.0.1:38080/38081, own Keycloak realm copy.
- State created through the v1.6.1 API (`upg/upg.py seed`): local admin password change; settings changed (allowance
  250, enforcement on, 3 holds, 1m poll); four pre-approvals (one unused); alice, bob, carol signed in by SSO with
  pre-approved roles, dave signed in pending and approved; grants +50 and -20, a reset, an active hold, an acquired
  and released hold, a service account. 58 GET responses recorded as 5 principals (`rec-old-*.json`).
- Bundled: v1.6.1 stopped, new image started on the same volume: healthy, no manual step. `upg.py compare`
  (`compare-bundled.txt`): 0 removed or changed fields apart from `last_login_at` (my sign-ins), pressure history
  and `metering.reason` (null -> "waiting for the provider..."); restarting v1.6.1 itself on a copy produced the same
  `metering.reason` change, so it is time-dependent, not the upgrade. Added fields, exactly the allow-list:
  `settings.manager_take_back`; `users[].has_own_tokens|manager|team`; `me.assigned_to_you_tokens|has_own_tokens|latest_takeback|manager|manager_can_take_back_allowance|taken_back_from_you_tokens|team_tokens`.
  DB (`db-old-bundled`, `db-new-bundled`): schema 8 -> 9, every ledger row identical (id..created_at), user_roles,
  balances and `sqlite_sequence` (7) identical.
- Split: same, with api + ui images (`compare-split.txt`): same result, same additions.
- Skew: v1.6.1 UI + new API, and new UI + v1.6.1 API (on an un-migrated copy): SSO sign-in (alice), My usage, Setups,
  admin Users/Settings load; the new UI on the old API hides the Manager boxes and Team column and shows "Teams are not
  available yet" (`shots/`).
- Pages in a browser after upgrade (bundled): My usage, Setups (alice), Setups, Users, Settings (admin): all load.
- Failed upgrade: copy of the v1.6.1 volume, a ledger row with a missing user planted with FKs off; the new image
  exits 1 with `migration 0009_manager_roles: constraint failed: FOREIGN KEY constraint failed` (`fail-new.log`);
  the database `.dump` is byte-identical afterwards (schema 8, user_roles CHECK without manager); the v1.6.1 image
  then starts on the same volume and serves every recorded route (only differences: my planted grant in the summary).
- Not tested: debits/compaction through real images (metering needs the simulator pool and pressure; covered by the
  Go fixture tests and the e2e acceptance path); a full disk or read-only volume as the failure cause.
- Everything removed: containers, network, volumes `hg16_*`.

Verdict: pass.

## Part 3. Rules against the diff
- Rule-to-code-to-test map: every rule id has enforcing code and at least one test (read-only helper, checked by
  spot reading): see the table in `PROGRESS.md` notes; weak spots are D1, D8, T7 (no balance assertion), V1/V2 (per-day
  and projection asserted in UI tests and e2e only).
- Money (`adversarial_test.go.txt`, run then deleted): 60 concurrent assigns of 37 from an 800 pool to own and team
  targets, plus 20 rounds of {own take-back, team take-back, sub-manager onward assign, hold debit}, in both modes,
  3 runs each: I7 (no negative pool), I8 (each transfer two rows summing to 0), I11 (cache = ledger) and conservation
  across both ledgers held every time; assigns racing `RolloverDue` at 00:00:01 on Dec 1: pools refill exactly to the
  monthly amount, all assigns land in December. Defect D2 found.
- Permissions (live, `attack.py` / `attack.log`, 52 of 53 pass): assign and take-back on a person above, a peer, a
  peer's report, a person with no manager, an unknown id: 404 `not_found`; self: 400; developers (dana, tom, priya)
  on `/team`, team writes, `/admin/teams`, admin team ledger: 403; manager+developer on admin routes: 403; local admin
  on `/team`: 403; tree sizes Carla 9, Ana 3, Ben 3; manager-only acquire: 403, `/me` `no_acquire_role`,
  `has_own_tokens:false`, balance null; cycle: 409 `hierarchy_cycle`; non-manager as manager: 409 `not_a_manager`;
  self-manager: 400; stale `expected_manager_id`: 409 `conflict`; H4 both ways: 409 `has_team_members`; F1 leak = D1.
- Take-back formula: Carla from Ana (team): max 200 = what she assigned, under both values; Carla from Priya (own,
  never assigned): `nothing_to_take_back` under value 1, allowed under value 2; Carla from Dana: max 100 (value 1)
  vs 400 = balance (value 2); blank reason 400.
- Accepted departures S1 (3): in-transaction rollover guard: sound, and my rollover race test agrees; 0-amount expiry
  marker: sound, hidden from views; `ErrNoOwnTokens`: sound. S2 (12): all additive or display; #9 (Move applies I6)
  and #5 (admin ledger for former managers) are reasonable. None breaks a rule apart from the gaps above.
- Non-manager, no manager (tom, alice): `/me` additions are null/true only; pages identical in the browser and in e2e M7.

Verdict: pass with D1, D2, D3.

## Part 4. Deliberate breaks (`breaks/`: patch, log, before/after diff of each file)
| Break | Area | Red tests | Restored |
|---|---|---|---|
| b1 migration drops admin role rows of users 1-3 | migration | store UPG4 x2, app WGT19 x2 + UPG4 x2, api UPG2/WGT20/UPG4 (7) | identical |
| b1b migration omits one ledger index | migration | 12 store + 2 app | identical |
| b2 `InTeam` true for anyone | tree permission | store MGR2, ledger MGR6/MGR7, api MGR10 + contract | identical |
| b3 team take-back uses `left` under value 2 | take-back limit | ledger `TestMGR7_TakeBackMaxAndReasonWorkedExamples` only (api green) | identical |
| b4 manager-only acquire allowed | acquire rule | holds MGR1, api MGR1 + permissions | identical |
| b5 refill carries the unassigned pool | rollover refill | ledger MGR5 x4, api MGR9 | identical |
No break went uncaught; b3 is caught by one pure-function test only (D8).

## Part 5. Product in a browser (dev-org on 8090/8095)
- Signed in as Carla (manager only), Ana (manager + developer), Priya (developer, taken back from), local admin; Ben
  and Tom through the API probes. Screens: My team (cards, By manager / Running out first views, Take back with
  nothing to take, Take back up to 50.0 with wording, Assign with kind choice and preview, assign done), team ledger,
  My usage (manager line, breakdown "+ 80 assigned to you − 31 taken back from you", take-back notice, ledger wording
  "Carla Senior (Ana Lead's manager): probe"), My usage for manager-only (no own tokens line), Setups for manager-only
  (explanation, no Acquire), Teams (tree, cards, Monthly dialog), Users (Manager box, Team column), Settings
  (Managers card wording). Screenshots `shots/screenshot-*.jpg`.
- Narrow window: Chrome could not be resized here, so Playwright at 400 px (`narrow.cjs`, `shots/narrow-*.png`):
  no horizontal page overflow on My team, My usage, Setups, Teams, Users, Settings; the team table scrolls inside
  its own container.
- Not seen: per-day strip with real history and a projected run-out date (pressure had only just started metering).
- Findings: D4, D5, D6. Wording otherwise matches UX.md where compared.
- Stack left stopped with data reset and freshly seeded (`dev-org.sh reset; up; seed; down`, logs `devorg-*.log`).

Verdict: works; minor UI defects.

## Part 6. Repo hygiene
- Names: the helper grepped every added line and untracked file outside `.orchestrator/` for company names: only
  "Northwind" and invented people. SPDX: `tools/check_spdx.sh` passes inside ci.sh; new files carry headers.
- `-shm`/`-wal`, `__pycache__`: D7. No logs outside `.orchestrator/` and the ignored `e2e/out/`.
- `~/standing-instance`: only its own running process wrote (`hourglass.log`, its WAL); nothing of mine touched it.
- Docs: ten statements from `docs/design/manager-roles.md` and `docs/deploying.md` checked (helper, spot-verified):
  8 true, 2 partly false (T2 "later change applies next month" -> D3; "last 7 days" -> D9).
- OpenAPI vs routes: 59 method+path pairs on each side, no mismatch (helper; the contract test also enforces it).

Verdict: pass apart from D7 and D9.

## Cleanup
- `git status --short | wc -l` after: **560** (identical list to `git-status-before.txt`; `diff` empty). The temporary
  test files `internal/ledger/zz_verify16_test.go` and `zz_verify16b_test.go` were deleted; every break restored
  byte-identical.
- Docker containers, volumes and networks equal the baseline lists. Left on purpose: the pulled images
  `ghcr.io/panset/hourglass{,-api,-ui}:v1.6.1` and `alpine:3.20` (images, not stacks; remove with `docker rmi` if unwanted).
- dev-org stack stopped, volumes holding a fresh seed. Browser tab closed.
