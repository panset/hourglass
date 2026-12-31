# D2 result: events, hooks, integration API as they work today (main @ 5afd30c)

Read-only mapping. Paths are repo-relative from /Users/tejaspanse/projects/hourglass. "Appears" marks inference.

## Headline facts that constrain the design
- A hook returns only `error`. There is no channel for a success reply body, a structured reply, or a field name (`pkg/hourglass/types.go` Hook; `hooks/webhook/webhook.go:127-168`).
- Every event goes to every hook; the dispatcher cannot address one hook (`internal/events/events.go:119-129, 268-277`). All webhook hooks are named `webhook` (`webhook.go:124`).
- The full payload is stored per (event, hook) BEFORE the hook runs, even when the hook's `types` filter will drop it (`events.go:295-305`, filter at `webhook.go:128`).
- Only `hold.acquiring` is vetoable (`pkg/hourglass/events.go` `Vetoable`); `Veto` rejects any other type (`events.go:120`), `Emit` refuses vetoable ones (`events.go:134-137`).
- Existing test asserts one integration route per scope, one scope per route (`internal/api/service_accounts_test.go:176-183`).

## 1. Events
Types (13, order of `EventTypes()`, `pkg/hourglass/events.go`) and emit sites:

| Type | Emitted at |
| --- | --- |
| hold.acquiring (sync) | `internal/holds/holds.go:261-264` (from Acquire :211 and transfer accept `transfer.go:155`) |
| hold.acquired | `holds.go:235` |
| hold.transferred | `transfer.go:186` |
| hold.metering_started / hold.deployed | `internal/collector/collector.go:669, 672` |
| hold.releasing | `holds.go:474` (queued inside the write tx; comment :444-449) |
| hold.released | `holds.go:431` (service), `:541` (user/admin), `collector.go:728-750` (completeRelease) |
| balance.low / balance.overdrawn | built `internal/ledger/service.go:182,185`, emitted `:164` |
| user.pending | `internal/auth/oidc.go:288` |
| user.approved | `internal/api/preapproval.go:153,291`, `handlers_admin.go:235` |
| period.closed | `ledger/service.go:475` |
| poll.failed | `collector.go:312` (counted for metrics by `internal/app/app.go:118-128`) |

Services take a `Dispatcher` interface `{Veto; Emit}` (`holds.go:77-81`); the dispatcher is built at `app.go:233` (`events.New(ext.hooks, st, ...)`).

Envelope (`pkg/hourglass/event_json.go`): `{type, time, user{id,username,email,name,roles}|null, setup{name,labels,details}|null, hold{id,setup,user_id,acquired_at,metering_started_at,deployed_at,release_requested_at,released_at}|null, data{}}`. `data` is always an object (`map[string]any`). Go struct `Event` in `types.go`. `UnmarshalJSON` exists.

Queue (EXT-6/7): one unbounded in-memory slice, one goroutine, in order, hooks in config order (`events.go:91-105, 243-283`). No retry. `Close` drops queued events with a Warn (`:211-240`). `Emit` with zero hooks returns at once (`:138`), so nothing is recorded then.

Storage: `deliver` (`events.go:288-344`) marshals the event and calls `InsertEventDelivery(type, hook, payload_json, started_at)` (`:301`; SQL `internal/store/misc.go:225-235`), then `FinishEventDelivery(id, finished_at, ok, error)` (`:339`; `misc.go:238-248`). `error` = `err.Error()`, which for webhook includes the response body excerpt. Table: `internal/store/migrations/0001_init.sql:121-131`. A filtered-out event gets a row with ok=1 (also documented, `docs/extending.md:523`).
Pruning: `EventRetention = 90 days` (`collector.go:35`), `PruneEventDeliveries` from `pruneIfDue` (`collector.go:199-220`, `misc.go:274`).
Readers: admin collector page only, failed rows, WITHOUT payload: `store/apiadmin_queries.go:190` -> `internal/api/admin_system.go:224-232` (`failed_deliveries[].{id,event_type,hook,error,started_at,finished_at}`, plus `queue_length`). `ListEventDeliveries` (`misc.go:251`) has no non-test caller. No API returns `payload_json`.

## 2. The vetoable call
Path: `POST /api/v1/setups/{id}/acquire` -> `acquireSetup` (`handlers_user.go:1092-1111`) -> `holds.Service.Acquire` (`holds.go:169`; all core checks first) -> `vetoAcquire` (`:261-275`) -> `Dispatcher.Veto(ctx, ...)` with a Hold of ID 0, `data` nil -> `deliver` per hook, first error stops, returns `*events.VetoError{Hook, Err}` -> `refuse(CodeHookVeto, ve.Error())` (`:268`) -> `writeError`/`classifyBase` (`internal/api/helpers.go:139-180`) -> 409 `hook_veto`.
- The hook runs outside any DB transaction; the limit is re-checked inside `Tx` afterwards and the unique index settles a race (`holds.go:214-233`). Transfer accept does check / veto / re-check (`transfer.go:120-170`).
- Timeout: `DefaultTimeout` 30 s per call (`events.go:19-20, 309`), per hook, so N hooks can take N x 30 s. On expiry the message is `hook <name> timed out` (`:317-327`). `cctx` derives from the request ctx, so a client disconnect cancels the call. Webhook client also has a 60 s safety timeout (`webhook.go:53,101`). The server sets only `ReadHeaderTimeout` 10 s; no write timeout (`app.go:271`).
- Non-2xx: webhook reads at most 200 + len(secret) bytes, redacts the secret, cuts to 200 bytes, trims (`webhook.go:150-168`). The user-visible message is the whole error string: `webhook: endpoint returned status 409: <excerpt>` (prefix included), or `webhook: POST failed: <class>` for transport errors (`:145-148, 173-193`: timeout, canceled, TLS certificate error, connection failed, request failed).
- 2xx body is discarded.
- Storage: yes. The synchronous delivery goes through the same `deliver`, so payload and, on failure, the error text (with response excerpt) are in `event_deliveries`; a successful response is not stored. A vetoed acquire is therefore a failed delivery on the admin collector page.
- Logging: `Veto` logs nothing about the hook; only the request line (status 409). Errors recording the delivery are logged (`events.go:303, 340`). A panic in a hook becomes an error `hook <name> panicked: <value>` (`:312-316`), which would reach the stored row and the user.

## 3. Hooks
- Interface `pkg/hourglass/types.go`: `Hook{ Name() string; Handle(ctx, Event) error }`. Registry `pkg/hourglass/registry.go`: `RegisterHook(name, HookFactory(json.RawMessage))`, `NewHook`, `Hooks()`.
- Config: `Config.Hooks []Extension` yaml `hooks` (`internal/config/config.go:121`; type required :274-276); built at `app.go` `buildExtensions` (`hooks[i]` errors). Bundled webhook is blank-imported at `cmd/hourglassd/main.go:23`. Unknown config keys stop the start.
- Real example (`docs/integrating.md:157-164`, also `docs/extending.md:531-538`, `e2e/config.integration.yaml:28-31`):
  ```yaml
  hooks:
    - type: webhook
      config:
        url: https://lab-automation.example.com/hourglass
        secret: PASTE-THE-CONTENTS-OF-webhook.secret
        types: [hold.acquired, hold.releasing, hold.released, poll.failed]
  ```
- webhook config is exactly `{url, secret, types}`, unknown fields rejected (`webhook.go:64-97`). `url` http or https absolute. `types` nil = all, `[]` = nothing, unknown type fails startup (`:106-119`).
- Signing: `X-Hourglass-Signature: sha256=<hex HMAC-SHA256 of raw body>`; `X-Hourglass-Event: <type>`; `Content-Type: application/json` (`:54-55, 137-143`). No timestamp or delivery id header.
- TLS/timeout options: none configurable. Default transport (system roots), redirects not followed (`:101-104`). http is accepted.
- Config redaction in logs: each hook block is `[redacted]` (`config.go` `Redacted`, ~:405-426).
- Settings page: `GET /api/v1/admin/settings` -> `runtime.hooks: []string` of hook names only (`handlers_admin.go:944-968, 981-984`; `api.Runtime.Hooks`, filled `app.go` `runtime()`); rendered at `ui/src/pages/admin-settings/index.tsx:301-302`. The collector response embeds the same runtime view (`admin_system.go:125`). Nothing says which hook receives which types.
- `hourglass.EventTypes()` is checked against the SPEC event table by `pkg/hourglass/hourglass_test.go:222-256` (a hardcoded table in the test).

## 4. Logging
- Logger: one `slog` JSON handler on stdout (`app.go`, `log := slog.New(slog.NewJSONHandler(stdout, nil))`), injected into store consumers, dispatcher, API. `internal/ledger/service.go:466-490` uses the default `slog`.
- Request middleware `logRequests` (`internal/api/middleware.go:38-49`): method, path, status, duration_ms. Never bodies, headers, cookies or query. Test `TestNFR_RequestLogHasNoBodyCookieTokenOrQuery` (`router_test.go:372`).
- Event payloads are never logged. Hook response text IS logged for background events: `events.go:275` `"events: hook failed" ... "error", err` (err holds the 200-byte excerpt). Not for Veto.
- Other places an error string could carry data: `helpers.go:142` logs `err` for any 500; `recoverer` logs panic type and stack only (`middleware.go:53-75`); `collector.go:306-312` logs and emits the poll error.
- Decode errors echo field names and Go types, never values (`helpers.go:70-90`).

## 5. Audit log
- Table `audit_log(id, actor_id, action, target, before_json, after_json, created_at)` (`0001_init.sql:140-149`) plus `actor_service` (`0005_integration_api.sql`, last line).
- Write: `store.AuditEntry` (`misc.go:331-340`) / `AppendAudit` on `queries`, so usable on `Store` and `Tx` (`misc.go:352-360`). API helper `putAudit`/`putAuditAs(ctx, tx, actorID, action, target, before, after, at)` marshals any to JSON, nil = null; "never secrets, never setup details" (`internal/api/admin_common.go:75-106`). `targetID("kind", id)` :108. Action constants `admin_common.go:20-33`; services define their own (e.g. `holds.AuditServiceRelease`).
- Before/after are whatever the caller passes; written in the same tx as the change (ADM-3). No scrubbing on read: `listAudit` (`handlers_admin.go:1127`) -> `auditView` (`admin_system.go:301`) returns both as stored.
- Settings change: `updateSettings` (`handlers_admin.go:1026-1112`): load old in tx, `settings.SaveAt` returns `[]Change{Key, Before, After}` for changed keys only (`internal/settings/settings.go`, SaveAt), action `settings.update`, target `settings`, before/after = `{key: value}` maps (:1101-1105).
- Admin action with a reason: force release, `hold.force_release` in the holds service tx; service release `hold.service_release` (`holds.go` ~:505-535) with `ActorService`, target `hold:<id>`, reason in after_json; reason 1..500 chars trimmed, `MaxServiceReleaseReason`.
- A user (non-admin) action audited: `hold.transfer` (`transfer.go:175-183`).

## 6. Service accounts and scopes
- Scopes: constants and list `internal/auth/service.go:37-61` (`state:read, pressure:write, deployments:write, holds:release, weights:write`). Also `ServiceScope` enum `api/openapi.yaml:3333-3336`, UI hints `ui/src/pages/admin-service-accounts/api.ts:15-20`. Stored as `service_accounts.scopes_json` (0005). Existing accounts get nothing new automatically.
- Route declares scope in the table: `Route{Method, Pattern, Access: AccessService, OperationID, Scope}` (`internal/api/routes.go`, last block of `routes`); `guard` panics if a service route is outside `/api/v1/integration/` and calls `auth.ServiceRoute(scope)` (`api.go` `guard`; `service.go:268-273`, panics on unknown scope).
- Restriction: bearer is read only by `RequireService` (`service.go:221-246`), which only integration routes use; session cookie is not read there; no CSRF (`routes.go` `StateChanging`). Principal `ServicePrincipal{AccountID, AccountName, Scopes, TokenID}` (:119), read with `auth.ServiceFrom(ctx)`. 401 generic, 403 `not allowed`, 429 limiter (SVC-7).
- Integration routes (all of them, 5):
  | Route | Scope | Handler |
  | --- | --- | --- |
  | PUT /api/v1/integration/pressure | pressure:write | `handlers_integration.go` reportPressure |
  | PUT /api/v1/integration/deployments | deployments:write | reportDeployments |
  | GET /api/v1/integration/state | state:read | getIntegrationState |
  | POST /api/v1/integration/holds/{id}/release | holds:release | serviceReleaseHold |
  | PUT /api/v1/integration/weights | weights:write | `handlers_weights.go:71` reportWeights |
- Admin routes for accounts: six under `/api/v1/admin/service-accounts` (`routes.go`; `handlers_service.go`). Design: `docs/design/integration-api.md` "Service accounts".
- `409 not_configured` for weights: `reportWeights` loads settings per request and, if `!ReportedWeights.Enabled`, calls `weightsOff` (`handlers_weights.go:81-90`, :40-47) before reading the body (order D53: scope, switch, body, ordering). Message names the admin setting. For pressure/deployments it comes from config: `notConfigured(w, key)` (`handlers_integration.go:73-76`) when `Runtime.Reported*MaxAge` is 0. Code `apierr.NotConfigured` = 409 (`apierr.go:34,70`).
- A 400 weights report is kept in memory for admins (`handlers_weights.go:91-101`, `reported.RecordWeightsRefusal`), shown on the collector view.

Setting pattern (for an on/off admin switch): keys in `internal/settings/settings.go` (`KeyReportedWeights`, `keyOrder`, `Defaults`, `Validate`, encode/decode); table `settings(key, value_json, updated_by, updated_at)`; `PUT /admin/settings` requires the old keys (`settingsKeys`, `handlers_admin.go:1019-1021`) and treats newer keys as optional so older UIs do not reset them (:1046-1065, :1078-1082). A second group `settings.Managers` is kept outside `Settings` (`managers.go`, `settingsView` :987-1011). Audit is automatic through `Change`.

## 7. State read
- `GET /api/v1/integration/state` -> `getIntegrationState` (`handlers_integration.go`, types `integrationStateJSON`, `stateSetupJSON`, `stateHoldJSON`); contract `api/openapi.yaml:1874-` and `IntegrationState` schema; design `integration-api.md:158-193`.
- Shape: `server_time`, `poll{interval_seconds,last_ok_at}`, `pressure{source,reported,smoothed,multiplier}`, `deployments{provider,observed_at,expires_at}`, `weights{...}`, `setups[{name,labels,details,enabled,reported_deployed,hold|null,weight}]`, `hold{id,user{id,username,email,name},acquired_at,metering_started_at,deployed_at,release_requested_at}`.
- Every setup, disabled included; fixed query count whatever the number of setups (comment on the handler).
- Leaves out: balances, ledger, other users (only holders), rate rules, other settings, audit (INT-8). Also no setup id (keyed by name), no user roles, no transfer offer, no released holds.
- Additive fields are the compatibility pattern; the guide tells clients to accept unknown fields (`docs/integrating.md:31`), and reconcile "at startup and every 5 minutes" (:97).

## 8. Tests that enumerate routes: what a new route needs
1. `api/openapi.yaml`: operation with `operationId`, `x-roles` (`service` for integration), `x-csrf`, success response and at least one documented 4xx/5xx.
2. `internal/api/routes.go` row; handler in `api.go` `handlers()` map (panics at build if missing).
3. `router_test.go:56-58`: hardcoded `len(Routes()) != 61`; `concretePath` replaces only `{id}`, `{tokenId}` (:19-21), and `seed()` must make the ids exist (:24-43).
4. `contract_test.go`: `TestUI2_ContractRoutesMatch` :172 (route set, x-roles, CSRF), `TestContract_CSRFDeclarationMatchesBehavior` :215, `TestUI2_ContractResponsesMatchSchemas` :645 needs a validated success and error for EVERY operation in the `newWorld` fixture (:435; coverage loop ~:920-950; exemptions `errorNotProvokable` :951). Response schemas are closed (`closeSchemas` :73): an undeclared field fails. All date-times must be RFC 3339 ms with Z (`ts()` in `helpers.go`).
5. `permissions_test.go`: actors (:135-148) Anonymous, Unassigned, Rejected, Roles_removed, Developer, Admin, Local_admin, Local_admin_before_password_change, Service_account_with/without_scope, Manager_only, Manager_and_developer. Add to `probeOps` :280, a case in `probe` :306, and `capMatrix` :717 or `permExtraCover` :742 (meta-test :1335-1397 also compares `capMatrix` with the SPEC.md capability table, so a new matrix ROW would need a spec row; SPEC is not to be edited, so `permExtraCover` is the route used since D42). Non-public, state rules go in `ruleRefusal` (~:810).
6. Service routes: `service_accounts_test.go` `svcDesignRoutes` :534 (independent table), `TestSVC3_` :146 (each service route answers 200 with only its scope, and `len(scopes) == len(serviceRoutes())` with each scope used once, :176-183), `TestSVC8_` :504/:557. A second route under an existing scope breaks TestSVC3 as written.
7. `registration_test.go` :20, :57 forbid handlers outside the table. 
8. Compatibility: `upgrade_compat_test.go` :271-355 (and v110, v161 siblings) fail if any item of a released `openapi.yaml` is missing from today's. Additions are fine.
9. UI types: `ui/src/api/schema.gen.ts` generated by `cd ui && npm run gen:api` (`ui/scripts/gen-api.mjs`); drift test `ui/BUILD.bazel` `api_schema_drift_test` (~:112-118). Procedure: `CONTRIBUTING.md` "Add an API route".
Go files added: `bazel run //:gazelle` (ci.sh:12 checks).

## 9. Genericity check and test helpers
- `tools/check_core_generic.sh`: core = `internal/`, `pkg/hourglass`, `pkg/hourglasstest`. rule1 no imports of `providers|pressure|policies|hooks|examples` or govmomi from core .go (tests included); rule2 case-insensitive `vcenter|vsphere|govmomi|vcsim|resource pool|resourcepool|extralarge|size=|keycloak` in any core file; rule3 govmomi only in `providers/vsphere`, `deploy`, `e2e`; rule4 `_RP|resource_name_template` (with 3 exempt files). Run by `ci.sh:6`, pinned by `tools/ci_test.go:50`. It does not check the owner's sample form names. Note: `size=` and `extralarge` are banned substrings (a query or field `...size=` in core would trip it). The sample value `xlarge` alone does not match.
- `pkg/hourglasstest`: `FakeProvider`, `FakePressureSource`, `FakePolicy`, `FakeHook` (records events, `SetError(type, err)`, `SetGate(ch)` for slow/timeouts, `EventsOfType`), `FakeClock`, `NewSnapshot` builder, conformance `TestProvider/TestPressureSource/TestMeteringPolicy/TestHook` (hook checks call every `EventTypes()` with nil user/setup/hold and require return within the deadline; `conformance.go:355-420`). FakeHook cannot return a reply body. No scripted integration service here.
- Scripted integration service exists only in e2e: `e2e/browser/tests/integration.spec.ts` (Playwright; receiver on port 9100 verifying signatures :42-43, :1491; scenario :389) against `e2e/config.integration.yaml`, `e2e/compose.integration.yaml`, `e2e/integration-stack.sh`; run with `e2e/run.sh integration`. `e2e/simulator` is a vCenter simulator, unrelated.
- Go API test fixtures: `newEnv`, `newBackend`, `newWorld`, `newPermFix`, `mintServiceAccount` (`internal/api/*testenv_test.go`); a fake clock and `startEvents: true` option.

## 10. Error envelope
- `{"error":{"code","message","field"?,"details"?}}` (`internal/api/apierr/apierr.go:~95-135`; schema `Error` `openapi.yaml:2195-2210`). Writers `Write`, `WriteField`, `WriteDetails`, `WriteCode`.
- ONE `field` per response; there is no list of per-field errors anywhere. Services use `*settings.FieldError{Field, Message}` (dotted names like `reported_weights.max`) or `adminRefuseWith(code,msg,field,details)` (`admin_common.go:35-72`); field naming examples `rules[1].selector`, `people[0].expected_manager_id`. `details` is a closed, documented set (`ErrorDetails`, `openapi.yaml:3603`; `apierr.Detail` comment says absent otherwise).
- Request decoding: `decodeJSON` (`helpers.go:51`), 1 MiB limit (:30), unknown fields rejected, `field` set when known.
- Codes (`apierr.go:14-47`, `ErrorCode` `openapi.yaml:2125`): unauthenticated 401; no_role, forbidden, csrf, password_change_required 403; not_found 404; validation, invalid_selector 400; insufficient_tokens, hold_limit, setup_held, setup_disabled, hook_veto, has_active_hold, last_admin, self_demote, local_admin_protected, conflict, stale_report, not_configured, team_tokens_insufficient, exceeds_max, nothing_to_take_back, setting_changed, kind_unavailable, has_team_members, hierarchy_cycle, hierarchy_too_deep, not_a_manager, no_own_tokens 409; rate_limited 429; internal 500. A new code goes in `apierr.go` (const + `statusOf`) and the yaml enum.

## Also noticed (for the designer)
- `GET /api/v1/setups` gives no per-action flags: the UI derives from `state`, `holder.is_you`, `holder.release_requested_at` etc. (`handlers_user.go:870-890, 1012-1052`). `me` does give `can_acquire` / `cannot_acquire_reason` (:72-77), the precedent for "API says what applies".
- Nothing in the core schedules work at a given time. The only periodic loop is the collector (poll interval, minimum 1 minute, `settings.MinPollInterval`; `collector.go` ~:180-200). Appears to be the only candidate clock-driven loop; I did not search for other tickers beyond it and the limiter.
- The next decision id is D124 (`docs/decisions.md:131` ends at D123).

## Files changed
Only `PROGRESS.md` and `RESULT.md` in this task folder.

## Commands run
`cat`, `sed -n`, `grep`, `ls`, `git log --oneline`. No builds, tests, servers or commits.

## Confidence and gaps
- Claims are from reading source; no test was run, so runtime behaviour (e.g. timeout messages) is not exercised.
- Line numbers marked "~" are approximate.
- Not read in detail: `handlers_service.go`, `internal/reported`, `ratelimit.go`, the Playwright spec body, `upgrade_v161_compat_test.go`. Whether the v1.6.1 upgrade tests replay settings or route behaviour beyond the contract shape was not checked (D3 appears to cover upgrades).
- Reverse proxies or clients may cut a long synchronous request earlier than 30 s; the repo sets no server write timeout, and I saw no UI fetch timeout in `ui/src/api/client.ts` (it only passes an optional signal).
