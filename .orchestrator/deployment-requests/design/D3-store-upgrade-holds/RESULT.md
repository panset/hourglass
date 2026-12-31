# D3 Storage, migrations, fixtures, settings, clock, hold lifecycle: how it works today

Status: done. Read-only map at HEAD `5afd30c` (= tag `v1.9.0`; no diff under internal/, api/, cmd/, ui/).
"Appears to" / "inference" marks anything not directly verified.

## Findings a designer must not miss
1. `holds.deployed_at` is set once and never cleared (`internal/store/holds.go:141`, `:162`; no `deployed_at = NULL` anywhere). There is no "un-deployed" transition, column or event. The UI's `deployed` is the latest poll's answer, not `deployed_at` (`internal/api/user_views.go:122`, `:265`).
2. "Deployed" in the API is false until the first successful poll after a restart (`user_views.go:123`, `l.view.OK`; poll view is in memory).
3. A reported weight applies by setup name whether or not the setup is deployed (`internal/weights/weights.go:112-157`; `docs/design/reported-weights.md:180`). DEP-17's "rate-rule price until reported deployed, reported weight afterwards" holds only if the service reports weights for deployed setups only; the current guide tells services to report every setup (`docs/integrating.md:469`).
4. Every hook gets an `event_deliveries` row, even a webhook that filters the type out: the row is written before `Handle` (`internal/events/events.go:294-301`), and the filter is inside `Handle` (`hooks/webhook/webhook.go:127-129`). The payload is the whole marshalled event.
5. No existing test injects a failure into a "current latest" migration generically; the two failure tests are hard-wired to 0009 and schema version 8 (see Q1).

## 1. Database, migrations
- SQLite via pure-Go `modernc.org/sqlite`; one file (`internal/store/store.go:3-24`).
- `Open` (`store.go:118`): pragmas foreign_keys, busy_timeout 10 s, WAL, synchronous NORMAL, `_txlock=immediate` (`:121-125`). `OpenReadOnly` (`:147`) requires exactly this binary's version.
- Migrations: `internal/store/migrations/*.sql`, embedded (`store.go:26`), also listed in `embedsrcs` of `internal/store/BUILD.bazel`. Latest is `0011_hold_ownership.sql`; so schema version 11. Files: 0001_init ... 0008_reported_weights, 0009_manager_roles, 0010_hold_transfer, 0011_hold_ownership.
- Loader `loadMigrations` (`store.go:239`): name `NNNN_name.sql`, sorted by number. `SchemaVersion()` (`:225`).
- Runner `migrate` (`store.go:262`): table `schema_migrations(version, name, applied_at)` (`:267`); each pending file runs in its own `s.Tx` together with its version row (`:282-295`). Error text: `store: migration %04d_%s: %w`. Atomic per file, not across files: if 0012 succeeds and 0013 fails, the database stays at 12, which v1.9.0 refuses. DEP-30's "leaves the database as it was / earlier release still starts" is therefore automatic only with one new migration file (0009 states this reasoning, `migrations/0009_manager_roles.sql:1-7`).
- No down migrations. Newer database refused at `store.go:275-277` ("database schema version N is newer than this binary (M)"; M is `len(migs)`). Test `TestMigrateNewerDatabaseIsError` (`internal/store/store_test.go:113`). `docs/deploying.md:659-664` already says it, with backup advice (`:623-640`).
- Failed part-way tests: `TestUPG4_Migration0009AllOrNothing` (`internal/store/migrate0009_test.go:332`) and `TestUPG4_FailedMigrationLeavesTheDatabaseOpenableByV161` (`internal/app/upgrade_v161_test.go:386`). Method: plant an FK violation with foreign keys off so the copy inside 0009 fails; assert `store.Open` and `app.Run` name the migration, sqlite_master and all rows unchanged, version unchanged. An additive-only migration cannot be failed that way; it needs another injection (inference, e.g. a pre-created object with a clashing name).
- Migration house rules: `CONTRIBUTING.md:137-146` (SPDX line, never edit a shipped file, run gazelle, update store tests that count migrations/columns).
- Tests that will notice new schema: `TestSchemaColumnsMatchSpec` (`store_test.go:123`, table and column lists, table count at `:184`), `latestSchemaVersion` (`store_test.go:39`), `TestMigrateFreshAndReopen` (`:54`).
- One-time upgrade notes (advisory log lines): `internal/store/upgradenote.go`, logged at `internal/app/app.go:203`.

## 2. Upgrade fixtures
### Contents
- `testdata/upgrade-d96a950/` (UPG-1..3): README.md, hourglass.sqlite3 (schema 5), responses.json, openapi.yaml, recorder_upg_record_test.go.txt, recorder_testenv.patch.
- `testdata/upgrade-v1.1.0/` (WGT-19, WGT-20; schema 7): README.md, hourglass.sqlite3 (plus untracked -shm/-wal), responses.json, poll.json, openapi.yaml, recorder_upg_v110_record_test.go.txt, recorder_testenv.patch.
- `testdata/upgrade-v1.6.1/` (UPG-4; schema 8): README.md, hourglass.sqlite3, responses.json, rollover.json, openapi.yaml, recorder_upg_v161_record_test.go.txt. No patch needed.
- Every fixture file is listed in `exports_files` in the root `BUILD.bazel:15-29`, and in the `data` of each consuming go_test (`internal/app/BUILD.bazel:51-60`, `internal/store/BUILD.bazel:66-67`, `internal/collector/BUILD.bazel:35-36`, and internal/api's).

### How v1.6.1 was recorded
`.orchestrator/manager-roles/tasks/08-fixture-v161/{BRIEF,RESULT}.md`, `testdata/upgrade-v1.6.1/README.md` ("How it was produced").
- From source, not from a binary or image: `git worktree add --detach /tmp/old v1.6.1`; copy the recorder to `internal/api/upg_record_test.go`; `RECORD_DIR=/tmp/rec go test ./internal/api -run TestRecordUpgradeFixtureV161 -count=1`; copy outputs; `git show v1.6.1:api/openapi.yaml`; remove the worktree.
- The recorder is an in-process test using the release's own test environment (fake clock, fake provider and pressure, real HTTP handlers): `recEnv`, `recAccount`, `recSession` (recorder `:48-90`), main at `:198`, responses at `:462`, rollover at `:565`.
- Seeding through routes and `e.step`: setups lab-01..06 (`:223-228`); acquire, grants, resets; release while reported = pending release (`:278-287`); released hold; two service accounts (`:254-255`); reports (`:355`). Contents listed in the README: settings non-default, rules, 10 users of every kind, ledger over 3 periods with compaction, pre-approvals, 10 audit rows.
- States: active, pending release, released. NOT "offered for transfer" (HOLD-10 is later than 1.6.1), which DEP-30 requires in the v1.9.0 fixture, as well as (inference) a completed transfer (`previous_hold_id`, `hold.transfer` audit).
- Responses: `{name, principal, request, status, response}` for reads by all principals, admin GETs, integration state, then writes as the old UI sent them; `facts` holds balances, sums, ids, rows per table.
- Determinism: fixed clock, ids, secrets (`recSecret`, `:40`); normalises admin hash/created_at, migration applied_at, token last_used_at; empties outbox and sessions; reorders labels; VACUUM; verified with `diff -r`.

### Consumers
- UPG-1: `TestUPG1_ReleaseDatabaseUpgradesAtStartAndKeepsEveryNumber` (`internal/app/upgrade_test.go:85`).
- UPG-2, UPG-3: `internal/api/upgrade_compat_test.go:167`, `:339`.
- UPG-4: `internal/app/upgrade_v161_test.go:120` (start, migrate, restart), `:258` (rows), `:386` (failed migration), `:496` (ledger guarantees); `internal/api/upgrade_v161_compat_test.go:254` (every recorded response, with a per-family allow-list `v161Families` of added fields), `:324` (old writes), `:388` (settings), `:411` (rollover), `:570` (contract: nothing removed); `internal/store/migrate0009_test.go:246`, `:332`, `:387`.
- v1.1.0: `internal/app/upgrade_v110_test.go:302`, `:344`; `internal/api/upgrade_v110_compat_test.go:485,521,593,698`; `internal/collector/upgrade_v110_replay_test.go:61`.
- Consequence: any field added to an existing response (/me, /setups, /admin/settings, holds, integration state) must be added to the v1.6.1 and v1.1.0 (and likely d96a950) allow-lists, or those tests fail.
- Test hook: `backendOpts.dbCopy` / `newBackend` (`internal/api/testenv_test.go:78`, `:97`, `:105`).

### Getting the released v1.9.0 binary
- Releases are container images only. `.github/workflows/release.yml` runs `deploy/push-images.sh` on a `v*` tag, pushing ghcr.io/panset/{hourglass,hourglass-api,hourglass-ui}, linux/amd64 and arm64. There is no GitHub release or downloadable binary (`gh release view v1.9.0`: "release not found").
- Checked 2026-12-29: `gh run list` shows the v1.9.0 release run succeeded; `docker manifest inspect ghcr.io/panset/hourglass:v1.9.0` returns amd64 and arm64 manifests. Docker 27.3.1 is installed. Not pulled or run. Binary inside is `/usr/local/bin/<name>` (`deploy/images/defs.bzl:71`), distroless base.
- Alternative (the precedent): worktree at tag v1.9.0 (= HEAD), build or run the in-process recorder. Go 1.27.4 and Bazel 7.4.1 are present.
- Trade-off: the released image has a wall clock only (the movable clock is only in `e2e/hourglassd-e2e`), so it cannot seed several periods or compaction and is not byte-reproducible; the `reported` provider and integration routes would allow hold states. The in-process recorder has a fake clock. The job plan says "from the released v1.9.0 binary"; the existing convention is "release code at the tag". The designer or owner should choose knowingly. The image tag could also be used to prove "v1.9.0 still starts on the database after a failed migration".

## 3. Settings
- Table `settings(key PK, value_json, updated_by -> users, updated_at)` (`migrations/0001_init.sql:133`). Store: `PutSetting` upsert (`internal/store/misc.go:315`), `AllSettings` (`:324`).
- Package `internal/settings`: keys in `keyOrder` (default_weight, display_label_keys, bands, default_allowance, max_holds_per_user, release_requires_teardown, poll_interval, enforcement, reported_weights). `Defaults()` (`settings.go:82`: enforcement false, reported weights disabled, release_requires_teardown true, poll 5 m, holds 2). `Validate` (`:109`) returns `*FieldError`. `Load` (`:453`): missing key = default, unknown key ignored, undecodable = error. `SaveAt` (`:478`) writes only changed keys and returns before/after.
- After install and after upgrade no row is written; absent row reads as default.
- Precedent for a setting outside that struct: `manager_take_back` in `internal/settings/managers.go` (`LoadManagers`/`SaveManagers`, own defaults; "An upgrade writes nothing"). The API merges it into the Settings object (`settingsView`, `internal/api/handlers_admin.go:990-1011`).
- Routes: `GET`/`PUT /api/v1/admin/settings`, admin only (`internal/api/routes.go:95-96`). `updateSettings` (`handlers_admin.go:1026`): whole object required (`settingsKeys`, `:1019`); `reported_weights` and `manager_take_back` optional so an older UI changes nothing (`:1046-1082`). Unknown keys are refused. PUT of a new mandatory key would break old clients.
- Audit: same transaction, `settings.update`, target "settings", before/after of changed keys only (`handlers_admin.go:1096-1105`; `putAudit` `internal/api/admin_common.go:81`). Audit row: actor_id, actor_service, action, target, before_json, after_json (`store/misc.go:352`).
- Hooks are read-only on Settings via `runtimeView().Hooks` (names only, `handlers_admin.go:946-968`).
- Off refusal precedent: `409 not_configured` (`weightsOff`, `handlers_weights.go:42`, called at `:88`; `notConfigured`, `handlers_integration.go:74`).
- How non-admins learn effects: there is no config or feature route. Effects are inline in ordinary responses: `/me` has `enforcement`, `can_acquire`, `cannot_acquire_reason` (`handlers_user.go:147-251`, built on the same `holds.AcquireBlock` that Acquire uses, `holds/holds.go:303`); `/setups` has `reported_weights_enabled` (`handlers_user.go:1047`). `/session` is identity and roles only (`internal/auth/session.go:178-196`) and, for a user with no role, fixed by AUTH-5.
- UI settings page: `ui/src/pages/admin-settings/index.tsx` (+ form.ts); UI polling hook `usePolling(fn, 60_000)`.

## 4. Time and background work
- Public seam: `hourglass.Options.Clock` with `Now()` (`pkg/hourglass/run.go:36-39`); wall clock default (`internal/app/app.go:211-214`). Each package declares its own one-method `Clock` (holds `:84`, collector `:45`, api `:41`, events `:32`, ledger, reported); auth takes `WithClock(now)`.
- Tests: fake clock via `backendOpts.start` and `Advance` (`internal/api/testenv_test.go`); collector waits are injectable (`Deps.After`, `collector.go:68-69`, default `time.After`).
- E2E: `e2e/hourglassd-e2e` offset clock, `GET`/`PUT /clock {"offset":"720h"}` on `HOURGLASS_E2E_CONTROL` (`clock.go`, `main.go`). The offset moves `Now()` but not real timers: a loop still wakes on real time (inference from `clock.go` + `collector.go:195`); e2e polls are a minute apart.
- Scripted integration service: `e2e/browser/reporter/reporter.ts` with `e2e/browser/tests/integration.spec.ts`, `e2e/run.sh integration`, receiver on host port 9100, config `e2e/config.integration.yaml`.
- Background goroutines started by `app.Run`: (a) the event dispatcher, one worker, in-memory FIFO (`app.go:233-234`, `events.go:243`), queue dropped on Close (`:211-225`, EXT-7), timeout 30 s per hook (`:22`); (b) the collector (`app.go:300-305`). Also the HTTP servers. There is no other scheduler or ticker for domain work.
- Collector loop (`collector.go:171-197`): poll immediately, then prune if due, compact if due, wait `poll_interval` (re-read each cycle; default 5 m, minimum 1 m, so a due time driven by this loop would be late by up to the interval). A settings change does not wake it.
- Each cycle: month rollover (`RolloverDue`, `collector.go:273`), poll, emit events after commit (`:290-293`). Pending-release completion is inside the poll transaction (`:566-575`).
- Prune: every 24 h (`:36`, `pruneIfDue :200`): usage samples older than 13 months, event deliveries older than 90 days (`:34-35`, `:215`) and expired sessions; it also marks ledger compaction pending.
- Restart: balances rebuilt before the first poll (`app.go:238`); `lastPrune` is in memory so prune runs at start; a gap over twice the interval is an uncharged outage (`collector.go:516-550`); poll view empty until the first success; queued events are lost; pending releases are rows, so they survive.
- A report upload does not trigger a poll (`RunOnce` has no caller outside `Run` in internal/).

## 5. Holds
- Columns: id, setup_id, user_id, acquired_at, metering_started_at, deployed_at, released_at, released_by, release_reason (0001), release_requested_at, released_by_service (0005:46-47), transfer_to (0010), offer_version, previous_hold_id, setup_acquired_at (0011). Struct `store.Hold` (`internal/store/holds.go:13`). One active hold per setup by partial unique index (`ErrSetupHeld`, `:77`).
- There is no state column. active = released_at null; pending release = released_at null and release_requested_at set (`holds.Pending`, `internal/holds/holds.go:321`); offered = transfer_to set; released = released_at set.
- Events (`pkg/hourglass/events.go:7-19`): hold.acquiring (vetoable), acquired, transferred, metering_started, deployed, releasing, released; balance.*, user.*, period.closed, poll.failed.

| Action | Function | Transaction | Events | Audit |
|---|---|---|---|---|
| Acquire (HOLD-1) | `Service.Acquire` `holds.go:169` | checks and veto outside; limit re-check + insert in one tx (`:218-228`); unique index decides races | `hold.acquiring` veto before (`:261`), `hold.acquired` after commit (`:235`) | none |
| Release by holder/admin | `Service.Release` `holds.go:333` | one tx (release + audit if forced) | `hold.released` after commit, data forced/reason | `hold.force_release` when forced |
| Pending release (HOLD-6) | `requestRelease` (below Release) | one tx; `SetReleaseRequested` also nulls transfer_to (`store/holds.go:168`) | `hold.releasing`, queued inside the tx, once | none |
| Service release (HOLD-8) | `Service.ReleaseByService` (end of holds.go); route `handlers_integration.go:346` | one tx; skips teardown check, completes a pending one | `hold.released` with `service_account` | `hold.service_release` |
| Pending completes (HOLD-7) | `Collector.completeRelease` `collector.go:728` | inside the poll tx | `hold.released` after commit (forced false, reason "") | none |
| Offer / cancel offer (HOLD-10) | `Service.Transfer` `holds/transfer.go:20-83` | one tx | none | none |
| Accept | `acceptTransfer` `transfer.go:110-190` | check tx, veto hook outside, second tx: release old + `ContinueHold` + audit | `hold.acquiring` veto for recipient, then only `hold.transferred` (no released/acquired), data previous_hold_id, previous_user_id | `hold.transfer` |

- `Release` details: permission (owner, or admin with force) before "already released"; non-forced on a pending hold returns it unchanged; pending only when release_requires_teardown AND a provider is configured AND the latest successful poll reports the setup name. HTTP: 200, or 202 when pending (`handlers_user.go:1199-1246`).
- Accept creates a NEW hold id (`store/holds.go:93-101`) copying deployed_at; anything keyed to a hold id stays with the old, released one. The successor link is `previous_hold_id` (`Successor`, `:113`). `transferHold` refuses released or pending holds (`transfer.go:86`).
- Writers of hold ends, all of them: `ReleaseHold` (holds.go Release, transfer accept, collector completeRelease) and `ReleaseHoldByService`. A design that must react to "hold ended" has these four call sites, two of them inside `internal/holds` user paths, one in the collector.
- A setup with an active hold cannot be disabled, renamed or deleted (`handlers_admin.go:690,697,747`; `noActiveHold :773`). Removing a user's role does not release holds (appears to; no ReleaseHold call in admin handlers).
- Events are queued after commit (except releasing): a crash between loses them.

## 6. Deployed state
- Report in: `PUT /api/v1/integration/deployments` (scope deployments:write) `handlers_integration.go:114` -> `reported.Service.SubmitDeployments` (`internal/reported/reported.go:149`): full set replaces the stored one (`store/reported.go:118`), stale `observed_at` refused; only stores.
- The `reported` provider serves the stored set to the collector and errors when older than max_age (`providers/reported`, test `reported_test.go:383`); a failed poll changes nothing (`collector.go:305`; HOLD-9). Other providers (static, vsphere) report without any integration service.
- Poll: allocation belongs to the setup of the same name (D40, `collector.go` poll step 3). `applyHold` (`collector.go:587`): first time a held setup is reported, `SetDeployed` and `hold.deployed` (`:625-632`, emitted `:672`).
- Marked setup-level: `/setups` `deployed` = reported in latest poll, held or not (`handlers_user.go:940-1013`); active hold `deployed` likewise (`user_views.go:265`). Integration state `reported_deployed` comes from the stored report (`handlers_integration.go:198`, `:308`), not the poll view, so the two can differ for up to a poll interval.
- UI: held and not reported shows "Acquired . deploying" (`ui/src/pages/setups/index.tsx:36-42`, `:280-290`). Today every non-deployed held setup is labelled as deploying, which DEP-19 ("shows as Acquired") and a manual-deploy world need to consider.
- "Was deployed, now not": nothing happens to the hold except completion of a pending release. No event, no `deployed_at` change, metering continues (`policies/default/default.go:79-81`: once started, always metered).
- Pending release when no longer reported: next successful poll, after metering that last interval, releases it with released_by = owner and release time = poll time (`collector.go:566-575`, `:728-750`). Disabled setups are still loaded by the poll (`ListSetups(ctx,false)` means all, `internal/store/setups.go:172-176`). Detection of "no longer reported" needs a successful poll: a silent reporter fails the poll and nothing completes.

## 7. Charging (DEP-17)
Each poll, `Collector.poll` resolves every setup's weight with `weights.Resolve(setup, rate rules, settings, stored weights report, t)` (`internal/weights/weights.go:112`): rate rule or `default_weight`, replaced by the admin override, else by a fresh in-bounds reported weight when `reported_weights` is enabled. The metering policy's `Decide` (`policies/default/default.go:78`; default starts on first allocation or 2 h after acquire, `:49`) says whether to meter, and a positive `Decision.Weight` replaces the resolved one (`collector.go:636-650`). `applyHold` -> `billOwners` (`:680`) writes a usage sample (weight, source) and `ledger.DebitTx` with `metering.DebitMT(weight, multiplier, elapsed)`; the first metered sample is free (`:651`). Reads use `lab.holdWeight`/`activeWeight` (`user_views.go:195-217`). Nothing consults deployed_at or any request-like state when choosing the price (finding 3). A DEP-17 test: two identical held setups, one with a request (including "succeeded" without any report), compare usage_samples, ledger rows and `deployed_at` over several `RunOnce` calls with the fake clock; then add the deployment and weight report.

## 8. Users and roles
- `AcquireBlock(localAdmin, ...)` -> `local_admin` (`holds.go:286,303`); `Acquire` refuses `u.AuthSource == store.AuthLocal` or no role (`:182`), then `AcquireRoleBlock` (`:291`, `store.IsAcquirer`: developer or admin). Transfer accept requires active + OIDC + acquirer (`transfer.go`, check). `/me` answers `local_admin` (`handlers_user.go:167-171`).
- Roles in `user_roles(user_id, role)` with CHECK developer, admin, manager (`migrations/0009:12-21`). "Unassigned" = no role rows. Status pending/active/rejected.
- `users` columns: id, auth_source, oidc_sub, username, email, name, status, labels_json (default '{}'), password_hash, must_change_password, balance_mt, created_at, last_login_at (`0001_init.sql:6`; struct `store/users.go:52`, `userCols :68`). No tester or per-user flag column. `labels_json` exists but is not used by any feature I saw a writer for beyond storage (not fully checked; do not assume free). Per-user side-table precedents: `manager_monthly_tokens` (row present = set), `reporting_lines` (`migrations/0009`). "Additive" in DEP-30 favours a new table; adding users columns would also change `TestSchemaColumnsMatchSpec` and the row dumps.

## 9. Versioned or JSON storage
- No format-version marker exists anywhere: nothing stored carries `format_version`/`version` for its JSON (grep found none; only `holds.offer_version`, a concurrency counter).
- JSON-in-column precedents, all unversioned: `settings.value_json` (object values, e.g. bands and reported_weights, `settings.go:169-240`, decoded with `strictDecode` `:294` which rejects unknown fields, so a newer shape fails on an older reader); `setups.details_json`; `users.labels_json`; `rules` selector/value; `service_accounts.scopes_json`; `preapprovals.roles_json`; `reported_weights.attributes_json`; `audit_log.before_json/after_json`; `event_deliveries.payload_json`.
- Closest "stored document replaced whole, ordered list" precedents: the rate rules list (`PUT /api/v1/admin/rules`, audit `rules.replace`, `handlers_admin.go:923-936`) and the reported sets with a single-row meta table.

## 10. ./ci.sh
`ci.sh` (set -euo pipefail, stops at first failure): 1 `tools/check_spdx.sh`; 2 `tools/check_core_generic.sh`; 3 `tools/check_licenses.sh`; 4 `go build ./...`; 5 `CGO_ENABLED=0 go build ./cmd/hourglassd`; 6 `go vet ./...`; 7 gazelle diff; 8 `bazel build //...`; 9 `bazel test //...`.
- Time, from earlier job records (not run now): about 7 s fully cached; 2 min 44 s for one partly cached run; `bazel test //... --nocache_test_results` about 56 s on top of build; one note says about 5 min cached, 10+ uncached. So from under a minute to about 10 minutes depending on cache. Known flake `TestNFR_LedgerAppendTimeIsLinear` under load.
- e2e is not part of ci.sh: `e2e/run.sh bundled|split|both|integration`, about 12-26 min per mode, needs Docker.
- Genericity check (`tools/check_core_generic.sh`): core = internal/, pkg/hourglass, pkg/hourglasstest; banned terms include `vcenter|vsphere|resource pool|extralarge|size=|keycloak` and `_RP`. It does not catch the sample form's names (release, installer, xlarge, password), so keeping them out of core tests is by discipline.

## Commands run
Read-only: cat, sed, grep, ls, git log/show/diff/status/tag, `gh release view v1.9.0`, `gh run list --workflow release.yml`, `docker manifest inspect ghcr.io/panset/hourglass:v1.9.0`, `docker images`, tool version queries. No builds, tests or servers. Files written: this RESULT.md and PROGRESS.md.

## Confidence and gaps
- v1.9.0 image not pulled or run; that it starts on a given database is untested.
- ci.sh duration is from past logs, not measured.
- The `reported` provider's List code was not read line by line.
- Whether role removal touches holds is an inference.
- The d96a950 and v1.1.0 compat allow-lists were not read; that they need new fields added is inferred from the v1.6.1 one.
- Permission matrix (`internal/api/permissions_test.go`) and contract test were outside these questions.
