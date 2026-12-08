# 10 (S2) API, OpenAPI, settings, generated UI schema — RESULT

Date: 2026-12-07. Status: **done**. No commits, pushes or tags.

## Outcome

The HTTP layer for manager roles is built on S1's store and ledger service. Every route of BACKEND.md section 7
exists. Each one is in `api/openapi.yaml`, is covered by the contract test and the permission matrix, and has
behaviour tests. `ui/src/api/schema.gen.ts` is regenerated. Domain rules stay in `internal/ledger` and
`store.CheckPlacement`. The handlers validate input, map errors to codes with `details`, and shape the replies.

Commands (all exit 0):
- `go build ./...`, `go vet ./...`
- `go test ./...`: 36 packages ok (`gotest.log`).
- `cd ui && pnpm install --frozen-lockfile && npm run typecheck && npm test`: 23 files, 384 tests passed (`vitest.log`).
- Running `npm run gen:api` a second time leaves no diff.

## Endpoints (final path, access level)

| Method and path | x-roles | CSRF | Operation |
|---|---|---|---|
| GET /api/v1/team | manager | – | getTeam |
| GET /api/v1/team/ledger | manager | – | listTeamLedger |
| POST /api/v1/team/assignments | manager | yes | createTeamAssignment |
| POST /api/v1/team/takebacks | manager | yes | createTeamTakeback |
| PUT /api/v1/admin/users/{id}/manager | admin | yes | setUserManager |
| GET /api/v1/admin/teams | admin | – | listAdminTeams |
| GET /api/v1/admin/teams/{id}/ledger | admin | – | listAdminTeamLedger |
| POST /api/v1/admin/teams/{id}/members | admin | yes | addTeamMembers |
| PUT /api/v1/admin/teams/{id}/monthly-tokens | admin | yes | setTeamMonthlyTokens |

**Changed routes (additive only):**
- **GET /me** gains `has_own_tokens`, `assigned_to_you_tokens`, `taken_back_from_you_tokens`, `manager`,
  `team_tokens`, `latest_takeback` and `manager_can_take_back_allowance`. `cannot_acquire_reason` gains
  `no_acquire_role`.
- **GET /me/ledger**: entries may be `assignment` or `takeback`, and those entries carry `actor_relation`.
- **AdminUser**, on every route that returns it, gains `has_own_tokens`, `manager` and `team`.
- **POST …/grants** takes an optional `kind`.
- **POST …/reset** answers 409 `no_own_tokens` for a manager-only user.
- **PUT …/roles** accepts `manager` and has the guards H4, hold and T6.
- **GET/PUT /admin/settings**: `manager_take_back`, optional on PUT.
- **Pre-approvals and the users file** accept `manager`, through `normaliseRoles`.

**Access level `manager`** (`routes.go`, `api.go` guard, `auth.ManagerRoute` in `internal/auth/middleware.go`):
- needs an active user with the manager role;
- an admin without that role gets 403 `forbidden`;
- 401 and 403 `no_role` are answered as before.

**New error codes** (`internal/api/apierr/apierr.go`, `classifyTeam` in `handlers_team.go`), all 409:
`team_tokens_insufficient`, `exceeds_max`, `nothing_to_take_back`, `setting_changed`, `kind_unavailable`,
`has_team_members`, `hierarchy_cycle`, `hierarchy_too_deep`, `not_a_manager` and `no_own_tokens`. Each comes with
its `details`. `conflict` carries `details.current_manager_id`, and `field` names the stale entry.

## For the UI task (S3): fields and wording for the four 07b gaps

1. **Direction of a team-ledger entry.** `TeamLedgerEntry.direction` is `in` (the owner's team tokens rose) or
   `out`. Never read it from the sign.

   | type | direction | Label | Detail |
   |---|---|---|---|
   | `assignment` | `out` | "You assigned" | "to {counterpart.display_name}: {reason}"; add " (team tokens)" after the name when `kind` = `team` |
   | `assignment` | `in` | "Assigned to you" | "{counterpart.display_name}: {reason}" |
   | `takeback` | `in` | "You took back" | "from {counterpart.display_name}: {reason}" |
   | `takeback` | `out` | "Taken back from you" | "{counterpart.display_name}: {reason}" |

   - `counterpart` is always the transfer's other person, seen from the ledger owner.
   - Drop the reason, and its ": ", when `reason` is null.
   - On the admin Manager details ledger, replace "You" with the owner's name, for example "Ana Lead assigned" and
     "Ana Lead took back".
2. **Expired.** `expiry_cause` is `month_end` → Detail "unassigned team tokens at month end", or `role_removed` →
   "manager role removed". It is null on every other type. Zero-amount rows (S1's T6 marker) are never returned.
3. **`parts.expired_tokens`.** Show it only when above 0, which can happen only when the manager role was removed and
   given back in the same month. Phrase in the §3.1 breakdown: "− {n} expired when the manager role was removed".
4. **409 `no_own_tokens`** (an own-token grant or reset to a manager-only user). UX text: "{Name} has no own tokens.
   Give them the Developer or Admin role first." The Grant panel already hides "Own tokens" when `has_own_tokens`
   is false.

Also for S3:
- **`first_amount`** is true on a `monthly` row that an admin credited at once.
- **`actor_name`** is null on month-start refills, on month-end expiries and on merged (`rollup=day`) entries.
- **`/me/ledger`** puts `actor_relation` only on `assignment` and `takeback` entries. Its values are
  `direct_manager`, `managers_manager`, `higher`, or null when the actor is no longer above the user.
- **Monthly team tokens response:** `applies_from` is null exactly when `credited_now_tokens > 0`.

## Files changed

- **New**
  - `internal/api/handlers_team.go`
  - `internal/api/manager_roles_test.go`
  - `internal/auth/manager_test.go`
- **Modified, API**
  - `internal/api/{routes.go, api.go, handlers_admin.go, handlers_user.go, admin_views.go, helpers.go, admin_common.go, BUILD.bazel}`
  - `internal/api/apierr/{apierr.go, apierr_test.go}`
- **Modified, auth**: `internal/auth/{middleware.go, helpers_test.go, BUILD.bazel}`
- **Modified, contract and UI**
  - `api/openapi.yaml`
  - `ui/src/api/schema.gen.ts` (generated)
  - the `LABEL` line of `ui/src/pages/admin-users/index.tsx:17` and of `ui/src/pages/admin-users/preapprovals.tsx:11`
- **S1's file `internal/store/teams.go`**: four grouped reads appended. These are the smallest additions the no-N+1
  views needed:
  - `TeamLedgerFlows`: by manager, type and direction, with `MaxID` for credits-now in grouped form;
  - `TeamLedgerPeriods`;
  - `LedgerTypeSums`;
  - `LatestLedgerOfType`.

  No S1 behaviour changed.
- **Tests listed in the next section.**
- `preapproval.go` needed no edit: it calls `normaliseRoles`.

## Existing tests modified, and why

- **`permissions_test.go`**
  - It gains the actors `Manager_only` and `Manager_and_developer`, a `manager` cell on `capRow` (set in the test,
    not parsed from SPEC), the `AccessManager` gate, and probes for the 9 operations.
  - Team member and team-token fixtures are created per probe.
  - The team row gets the four ops, and the `noV1Route` branch goes.
  - The admin team routes go into `permExtraCover`.
  - `ruleRefusal` gains "manager-only acquire or release → 403".
  - `releaseHold` "own" now needs an acquirer.
  - TestAUTH8 lists the new user route and tries it on the local admin.
  - `TestPermissions_ManagerIsNotAssignable` is replaced by `TestMGR1_ManagerIsAssignable`.
- **`contract_test.go`**
  - `{"roles":["manager"]}` becomes `"auditor"`.
  - The CSRF declaration test uses a manager for manager routes.
  - The no-role 403 loop covers manager routes.
  - New `contractTeams()` validates every new route with data and every new error code.
- **`preapproval_routes_test.go:235` and `internal/app/preapproved_test.go:116`**: the "unknown role" case uses
  `auditor`.
- **`router_test.go`**: the route count goes from 50 to 59.
- **`perf_scale_test.go`**: a manager over every developer, two levels deep, with team tokens. The
  statement-count-equality check now also covers `/team` and `/team/ledger`, and `{id}` is filled in.
- **Shape tests that list exact keys** get the additive fields: `admin_users_test.go` (TestADM1),
  `admin_system_test.go` (TestADM2), `user_test.go` (TestLED2_MeShape) and `settings_reported_weights_test.go`
  (TestWGT17 checks that `manager_take_back` is kept, then drops it).
- **`upgrade_v110_compat_test.go`** (TestWGT20 allow-lists): the AdminUser, Me and Settings additions are added.
  The upgrade test that S4 owns was not touched.

## Tests written (all pass)

- **`manager_roles_test.go`** (17 test functions):
  - the whole tree in "By manager" order and nothing outside it;
  - outsiders, unknown ids and one's own manager answer 404 on both writes, with nothing written;
  - a developer or admin cannot reach the team routes, and no role route takes another user's id;
  - a manager-only user cannot acquire, and `/me` shows `no_acquire_role`, a null balance and allowance 0 (R10);
  - H4, with "1 direct report";
  - the hold guard naming the setup;
  - T6 through PUT roles: expiry, amount deleted, audit, re-grant credits at once;
  - stale Move, Remove and Add people answer 409 `conflict` and nothing is written; unchanged writes no audit;
  - Add people in request order, including the manager's own id;
  - the depth cap at 63;
  - every new error code and its details, with `seen_mode` checked only for own tokens;
  - the team-ledger fields (`direction`, `expiry_cause`, `counterpart`), `/me/ledger` `actor_relation`, and the
    7-day take-back notice;
  - the settings key: default, optional on PUT, audit, value-2 line and maximum;
  - grant `kind` (absent behaves as today);
  - the monthly-tokens response, and `monthly_set` and `credits_now_if_saved` in `/admin/teams` and `/admin/users`;
  - **GET /team runs the same number of statements at 3 and at 60 members**, and the inline rollover at 00:05 on
    Dec 1;
  - H5: a member with no role.
- **`internal/auth/manager_test.go`**: the manager route chain.
- **`apierr_test.go`**: `details` and the statuses.

**Deliberate breaks**, each restored afterwards:
- Removing the Move precondition turned TestMGR2_StaleDialogPreconditions red.
- A per-member `GetUser` in `/team` turned TestMGR9 red (26 vs 83 statements) and TestNFR red (34 vs 64).

**Test counts in the changed packages** (`go test -count=1 -v`, `gotest-changed.log`, 0 failed, 0 skipped):

| Package | Top-level tests | Subtests |
|---|---|---|
| api | 225 | 399 |
| apierr | 3 | 0 |
| auth | 65 | 52 |
| app | 47 | 53 |
| store | 84 | 6 |

## Deviations from BACKEND.md

1. **`AdminUser.team` is flat.** It is `{left_tokens, monthly_set, monthly_tokens, monthly_next_tokens,
   credits_now_if_saved, direct_report_count, member_count}` (schema `AdminUserTeam`), not "AdminTeam without
   parts, plus left_tokens", which would repeat the same figures. `GET /admin/teams` keeps the full `AdminTeam`
   with `team_tokens.parts`.
2. **`TeamLedgerEntry` gains `direction` and `expiry_cause`** (the 07b gaps). Rows of amount 0 are left out of the
   team-ledger views.
3. **New fields on existing schemas are optional in the YAML.** They are not in `required`, so the generated UI
   types reflect version skew. The server always sends them. In `/me/ledger`, `actor_relation` is present only on
   `assignment` and `takeback` entries, so every older entry stays byte-identical.
4. **Statement counts.** AdminUser team data costs three grouped statements (lines, flows, monthly amounts), not
   two. Single-user responses add one more to name the manager.
5. **Admin ledger route.** `GET /admin/teams/{id}/ledger` answers 200 for any existing user, a former manager's
   history included, and 404 only for an unknown id.
6. **Team grant response.** Only a team grant's `entry` carries `kind: "team"`. An own grant's response is unchanged
   (no `kind`).
7. **Monthly tokens response.** `applies_from` is null when the amount was credited at once; otherwise it is the
   next month start.
8. **`this_month`.** `assigned_to_them` and `taken_back_from_them` count own tokens only. `you_assigned_tokens` and
   `you_took_back_tokens` sum both kinds.
9. **Hierarchy writes.**
   - Add people with an unknown person answers 404 with `field people[i].user_id`.
   - Move also applies I6: an inactive or no-role person cannot be moved, only removed.
10. **`has_active_hold` message.** It now names the setup. An emptied role set keeps the v1.6.1 message.
11. **Role-removal audit.** The `user.roles` audit "after" gains `team_tokens_expired` and `monthly_team_tokens_was`,
    both in tokens.
12. **Shared parameters.** New `RollupQuery`, `LimitQuery` and `CursorQuery` parameters were added to the YAML. The
    `/me/ledger` route keeps its inline parameters, so the old contract items are unchanged.

No disagreement with RULES.md was found.

## Confidence and gaps

- **Not run, as the brief says:** `ci.sh`, Gazelle, Bazel and e2e. The BUILD edits follow the sorted-srcs
  convention, but whether Gazelle agrees is inference.
- **v1.6.1 responses not compared.** I did not compare against `testdata/upgrade-v1.6.1/responses.json` directly;
  that is S4. The evidence that responses are additive is TestWGT20 against v1.1.0 (only listed additive keys
  appear), plus the LED-11 byte comparison of `/me/ledger`.
- **pnpm.** pnpm is not on PATH here, so `pnpm install --frozen-lockfile` was run as `npx --yes pnpm@9 …`, which
  downloads pnpm 9 from the npm registry.
- **Full-scale perf test.** `HOURGLASS_SCALE_TEST` was not run. Only the reduced scale ran.
- **`GET /team` consistency.** It runs outside a transaction, as designed, so its figures may mix instants (display
  only).
