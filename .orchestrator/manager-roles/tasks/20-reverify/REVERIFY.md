# 20 Re-verify after tasks 18 and 19: REVERIFY

Date: 2026-12-07. Tree: branch `manager-roles`, uncommitted. Verifier did not write the fixes.

## Verdict

**Ready for release after one owner decision (or not ready, if the owner wants D2 closed in every case).**
Everything runs green and D1, D3-D10 are fixed or behave as documented. D2 is **partly** fixed: the verifier's
case and every variant asked for are fixed, but one variant still lets a senior manager take back an admin's fresh
credit (N1 below, minor, rare, reachable through the API). One documentation inaccuracy in the D4 fix (N2, minor).

## Test counts

| What | Result |
|---|---|
| `./ci.sh` (`ci.log`) | exit 0: SPDX, core-generic, licenses, go build, no-tag build, go vet, Gazelle diff clean, `bazel build //...`, `bazel test //...` 41/41 targets pass (19 executed, 22 cached; includes `//ui:test`, `//ui:typecheck`, `//ui:api_schema_drift_test`) |
| `go test -count=1 ./...` (`gotest.json`, my temp tests skipped) | 855 top-level + 1237 subtests pass, 0 fail |
| UI `npm run typecheck` (`ui-typecheck.log`) | exit 0, clean. `ui/src/pages/admin-users/index.tsx:128` compiles (the error task 18 saw is gone) |
| UI `npm test` (`ui-test.log`) | 31 files, 494 tests pass. No lint script exists in `ui/package.json` |
| `schema.gen.ts` vs `api/openapi.yaml` | regenerated to scratch with `gen-api.mjs`: byte-identical |
| e2e `both`, ports 28080/28081/28990/28091/29100 (`e2e.log`) | exit 0. bundled: acceptance 18 steps ok, managers 10 ok; split: acceptance 18 ok, managers 10 ok. M2b (rewritten projected run-out assertion) passed in both modes; **no assertion changed** |

## D1-D10

| # | Status | Evidence |
|---|---|---|
| D1 | **fixed** | `teamSight` (`internal/api/handlers_team.go:893`) used by `/team` `actorList` (`:629-651`) and `/team/ledger` (`:982-998`). Temp API test (`zz_reverify20_api_test.go.txt`): Ben (peer) assigns/takes back own and team tokens to Mei, Eli (manager) and Zed (Eli's report); admin moves Mei and Eli under Ana. Raw bodies of Ana's `/team`, `/team/ledger`, `/team/ledger?rollup=day`, `/me`, `/me/ledger` and Eli's `/team` and both ledger forms: no name or id of Ben, Dana or Kai; every "User x" name present is in the viewer's tree, chain or the admin. Hidden actors merged ("Another manager" 7 and 2 for Mei; 4 for Zed next to Eli's named 5). Carla still sees Ben; `/admin/teams`, `/admin/teams/{id}/ledger`, Mei's and Zed's `/me/ledger` still name Ben. Admin name kept only on non-transfer rows: the only writers of such rows with an actor are `GrantTeam`, `SetMonthlyTokens`, `ExpireTeamTx`, called only from `handlers_admin.go:220,330` and `handlers_team.go:1637`, all `AccessAdmin` routes (`routes.go:74,76,83`); a transfer row whose actor is outside the view is always hidden (`:995`). |
| D2 | **partly** | Verifier test now permanent and passing. My variants (`zz_reverify20_ledger_test.go.txt`), both setting values: removed+restored twice -> refused; assign 100, remove, restore, assign 30 -> max 30, 31 refused; own tokens after two resets -> refused. `/team` shown max equals the write (task 18 API test plus my N1 run: shown 50, write 50). **N1 below** is a remaining hole. |
| D3 | unchanged (owner question) | Not in either fix brief; still an open owner decision. |
| D4 | **fixed with a stated limit** | `formatMonthStart` (`ui/src/lib/format.ts:85`) formats the nearest UTC midnight in UTC, so the browser zone never matters (unit tests pass under TZ Asia/Tokyo, Pacific/Honolulu, Pacific/Kiritimati). Checked over 15 deployment zones for Jan 1 and Jul 1 2027: correct for UTC-11 to UTC+12 (Los Angeles, New York, Paris, Kolkata, Tokyo, Sydney, Honolulu, Pago Pago). See N2 for the zones where it is wrong. |
| D5 | fixed | `ui/src/shell/meRefresh.ts`, `notifyMeChanged()` at `pages/team/index.tsx:296`, `admin-users/index.tsx:495`, `admin-teams/index.tsx:98`; unit tests pass. |
| D6 | fixed | `tokensText` singular; no `${n} tokens` template left in new strings (grep); `SetupPanel.tsx:98` is pre-existing and was out of scope. |
| D7 | fixed | `.gitignore` rules for `*.sqlite3-shm`, `*.sqlite3-wal`, `__pycache__/`; `git status --short` has no shm/wal/pycache entry; v1.6.1 side files gone, fixture intact (tests pass); v1.1.0 side files remain but are ignored (`git check-ignore`). |
| D8 | fixed | e2e M2b assertion ran and passed in both modes; Go gaps closed by task 18 tests (B6 under `anything_left`, Add-people audit count, T7). |
| D9 | fixed | `docs/design/manager-roles.md:30` "until 7 days have passed or the month ends, whichever comes first". |
| D10 | fixed | `e2e/run.sh:50` skips `rm -rf` under `E2E_CONFIG_ONLY`; a marker file in `e2e/out/integration` survived a config-only run (alt ports, nothing started). |

## New defects

### N1. minor (rare): a removal with nothing left writes no expiry marker, so a senior manager can still take back the admin's fresh credit (B6, residue of D2)
- Steps (API, temp test `TestRV20_D2RemovalWithNothingLeftAPI`; also in the ledger service under both setting values):
  Carla monthly 400; Carla assigns 120 team tokens to Ana (Ana has no monthly amount of her own); Ana assigns
  all 120 to Priya; admin moves Priya and Sam to Carla; admin removes Ana's manager role, then gives it back;
  admin sets Ana's monthly to 50 (credited at once). Carla's `/team` shows take-back max 50 for Ana's team tokens;
  `POST /team/takebacks` 50 -> 201.
- Expected (fix intent, B6): refused; Carla's 120 was passed on and the role removal ended it; the 50 is the admin's.
- Fault: `ExpireTeamTx` (`internal/ledger/service.go:986`) writes the expiry row only when `left > 0 || !creditsNow`;
  with 0 left and no monthly row this period it writes nothing, so `liveTransfer` (`internal/store/teams.go:359`)
  has no boundary and Carla's 120 still counts. Fix idea: always write the 0-amount marker at role removal when
  the manager has any standing transfer in the period (or always; 0 rows are already hidden from views).
- Context: without any role removal, an admin team grant on top of a passed-on assignment can also be taken back
  (`TestRV20_ControlGrantWithoutRemoval`); that is the design's `min(net, left)` formula, not this defect.

### N2. minor (docs/UI): D4 helper wrong for deployments at UTC+13/+14 and UTC-12
- Pacific/Auckland in January (NZDT, +13), Pacific/Chatham, Tonga, Samoa (Apia), Kiritimati: month start shows the
  day before (Dec 31, Jun 30 for +13 all year zones). Etc/GMT+12: shows Jan 2. Task 19 says "right for UTC-12 to
  UTC+12, wrong only for +13/+14": UTC-12 is also wrong, and New Zealand is a real deployment zone affected every
  southern summer. Exact fix needs the API field task 19 named (`period_start_date` or the IANA zone).

## Upgrade / contract
- `TestUPG2/3/4_*`, `TestUPG1_*`, the v1.6.1 and v1.1.0 compat tests pass. `upgrade_v161_compat_test.go` (mtime
  20:06) and `testdata/upgrade-v1.6.1/` (19:03) are older than VERIFY.md (22:34), so the allow-list is unchanged:
  `users[].has_own_tokens|manager|team`, 7 `/me` fields, `settings.manager_take_back` = the same 11 additions.
- Task 18's OpenAPI change (`ActorTokens.actor_id` optional, new `TeamLedgerCounterpart`) touches only
  `TeamMember.this_month` and `TeamLedgerEntry`, used only by `/team`, `/team/ledger`, `/admin/teams/{id}/ledger`,
  all new in this feature (none in `HEAD:api/openapi.yaml`). Loosening on new endpoints only.

## Deliberate breaks (`breaks/`)
| Break | Red | Restored |
|---|---|---|
| D1: `teamSight` returns true for all | api `TestMGR10_ManagerDoesNotLearnManagersOutsideTheTree` (+ my temp test) | sha1 b237f4fb... identical |
| D2: `liveTransfer` made always true | ledger `TestMGR7_TeamTakeBackAfterRoleRemovedAndRestored`, `TestMGR7_OwnTakeBackAfterAReset`; api `TestMGR7_TakeBackIgnoresWhatAnExpiryOrResetRemoved` | sha1 0546ea6c... identical |
Both files are untracked, so `git diff --stat` is empty for them before and after; checksums in `breaks/before.sha`.

## Hygiene
- No `-shm`, `-wal`, `__pycache__` in `git status --short`.
- Names (1485 changed/untracked files, case-insensitive): "Northwind" in 41 files. The name of the standing local instance appears only in
  `.orchestrator/manager-roles/` notes (PLAN.md and 9 task files), not in product files. Company-suffix grep: only
  "Remix Software Inc." inside built JS bundles under `.orchestrator/setups-declutter/tasks/*/dist*/` (a library
  licence string). Reported without judgment.

## Cleanup and side effects
- `git status --short`: 565 lines, sha1 b3f5b9d7 before and after (identical list). Temp tests deleted from
  `internal/` (copies kept here as `.txt`).
- Containers, volumes, networks: identical to the baseline lists. The dev-org stack was not touched.
- **Image tags:** e2e's normal `deploy/load-images.sh` reloaded the `:dev` tags. `hourglass:dev` kept the same image
  id (1d597821e26e, same tree); `hourglass-ui:dev`, `hourglass-api:dev`, `hourglass-e2e:dev`, `hourglass-api-e2e:dev`
  got new ids. ci.sh does not touch Docker.
- Ports 8080/8081 never used.

## Confidence and gaps
- D3 not re-tested (not in a fix brief). D5/D6 checked by unit tests and grep, not in a browser.
- N1 severity is my judgement: it needs a sub-manager with no monthly amount who passed everything on, had all
  reports moved, and had the role removed and restored in the same month.
