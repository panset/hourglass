# 22 Verify the N1 fix: VERIFY-N1

Date: 2026-12-07. Tree: branch `manager-roles`, uncommitted. The verifier did not write the fix.

## Verdict

**Fixed.** N1's exact steps are now refused under both take-back settings, and `/team` shows a take-back maximum
of 0. Every variant in the brief behaves as B6/T6/T2 say. The always-written marker has no side effect I could
find: rollover, `credits_now_if_saved`, the first-amount credit, the ledger views and the audit count are unchanged.
**No new defect.** One cosmetic observation (O1, not a defect).

## The fix (as read)

`internal/ledger/service.go:975-1004` `ExpireTeamTx` now always appends the role-removal expiry row (amount
`-max(left,0)`, reason `manager role removed`). Before, the guard was `left > 0 || !creditsNow`. The only caller is the
admin roles PUT when the manager role goes (`internal/api/handlers_admin.go:217-227`). Pre-approval
(`preapproval.go:270`) only ever runs for pending SSO users (`:236`), so it cannot remove a manager role. Readers of
the marker:
- `liveTransfer` (`internal/store/teams.go:358-364`): team transfers before the latest in-period expiry no longer count.
- `CreditsNow` (`teams.go:525`) and the grouped `teamFig.creditsNow` (`internal/api/handlers_team.go:122`): a 0 row
  after any monthly row still gives "credits now". That was the answer before for a never-credited manager.
- `teamLedgerView` skips rows of amount 0 (`handlers_team.go:833-835`). The API never sends the row, so the UI wording
  (`ui/src/lib/team.ts:120`) is never reached for it.
- Rollover: `TeamRollover` writes an expiry only when the closing amount is positive (`internal/ledger/team.go:203`). A
  0 marker adds no row and does not add the person to `period.closed`.

## Variants tried

The temp tests are kept as `zz_verify22_ledger_test.go.txt` and `zz_verify22_api_test.go.txt` in this folder. They
were deleted from `internal/` before ci.sh ran.

| # | Variant | Settings | Outcome |
|---|---|---|---|
| 1 | **N1 original steps** through the API (Carla 400; 120 team to Ana; Ana passes 120 to Priya; Priya and Sam moved to Carla; role removed, restored; monthly 50) | both | **Refused**: 409 `nothing_to_take_back`. `/team` shows `max_tokens 0`, `reason_code team_tokens_not_from_you` |
| 2 | Role removed while 100 left, restored, monthly 50 | both | expired 100; first amount credited 50; take-back of 1 refused |
| 3 | Removed with nothing left, monthly 10 was credited earlier; restored; monthly 50 | both | 50 credited at once (T2); take-back of 50 refused |
| 4 | Removed and restored twice in one period, nothing left either time (120 then 40 passed on) | both | refused. Ana has exactly 7 team rows (2 markers, nothing extra) |
| 5 | Assign 100, pass on, remove, restore, assign 30 (no monthly amount) | both | max 30, 31 refused, 30 ok, then 1 refused |
| 6 | Senior two levels up (Carla > Ana > Ben, manager only > Kai): Carla 100 + Ana 20 into Ben's team, all passed on, Kai moved, Ben's roles cleared and manager restored, monthly 50 | both (ledger) / default (API) | Carla and Ana both refused. Both see `max 0` on `/team` (API). After Carla assigns 7 more: Carla max 7, Ana still refused |
| 7 | Never had any team row, role removed | default | exactly one row: 0, expiry, role-removed reason. `CreditsNow` true. Restore and set 40: credited 40; set 60: credited 0 |
| 8 | Removal on the last day (Nov 30 23:50 UTC) then rollover. Ana has 0 left (marker); Ben has 30 left | default | Personal ledger row counts for all 7 people (Nov and Dec) equal a control org with no removal. Ana: +1 row (the marker) only. Ben: monthly + one role expiry of -30, no second expiry, no Dec refill. Invariants I7/I8/I11 hold |
| 9 | **v1.6.1 fixture**: on 2026-11-30 23:40 Berlin, give Omar and Ben (developers) the manager role, credit Ben 20, remove both. Then the recorded rollover at 2026-12-06T15:55Z | default | The personal rows written by the rollover equal `rollover.json` in order: 14 rows, same users, types and amounts. Team rows are exactly Ben monthly 20000, Omar expiry 0, Ben expiry -20000, all in 2026-11; nothing in 2026-12. `period.closed` users = 7, as recorded |

Side effects (temp API test, both settings):
- **Audit:** the role removal writes exactly 1 audit row (`user.roles`, after-JSON includes `team_tokens_expired: 0`).
- **`credits_now_if_saved`** (`/admin/teams`): `true` after the restore. After the first amount it is `false`, with left = 50 (T2).
- **Ledger views:** `/team/ledger`, `/team/ledger?rollup=day` and `/admin/teams/{id}/ledger` contain no 0-token row.
  This was checked also while Ana was not a manager. The newest balance is 50.

## Deliberate break

The old guard (`CreditsNow` + `if left > 0 || !creditsNow`) was put back in `ExpireTeamTx`. Red results:
- Permanent tests: `TestMGR4_FirstCreditAfterRemovalWithNothingLeft`, `TestMGR7_TeamTakeBackAfterRemovalWithNothingLeft`
  (ledger) and `TestMGR7_TakeBackAfterRemovalWithNothingLeftAPI` (api).
- My temp tests: 8 of them (ledger: variants 4, 6, 7, 8; api: 1, 6, 9).

Variants 2, 3 and 5 stay green on the old code, as expected: those paths always wrote a row. The file was restored from
a scratch copy. Its sha1 `79fe394625a4017a5f912d24d69f37661f5dc22a` is identical before and after (`break-before.sha`),
and the tests are green again.

## Test counts

| What | Result |
|---|---|
| `go build ./... && go vet ./...` (`buildvet.log`) | ok |
| `go test -count=1 -json ./...` (`gotest.json`, temp tests removed) | exit 0: **857 top-level + 1237 subtests pass, 0 fail**. This is task 20's 855 plus task 21's two new tests |
| `./ci.sh` (`ci.log`, `ci.done`) | **exit 0**. core-genericity ok, licences ok, Gazelle diff clean, Bazel **41/41 tests pass** (7 executed, 34 cached; api, app and ledger re-ran) |
| Recorded-response upgrade tests | `TestUPG2/3/4_*`, `TestUPG1_*`, `TestWGT19/20_*` pass. UPG4 allow-list = **the same 11 additive fields**: `has_own_tokens`, `manager`, `team` on users; 7 `/me` fields (`assigned_to_you_tokens`, `has_own_tokens`, `latest_takeback`, `manager`, `manager_can_take_back_allowance`, `taken_back_from_you_tokens`, `team_tokens`); `settings.manager_take_back` |
| e2e | not run (per brief) |

## New defects

None.

**O1 (observation, cosmetic, not a defect; from reading the code, not exercised in a view):**
`TeamLedgerPeriods` (`internal/store/teams.go:584-589`) lists every period with any team row. Take someone given the
manager role and removed in the same month without ever having a team row. That person now has that period, and its
only row is the hidden 0 marker. An admin's team ledger for them would then appear to offer that month with an empty
page. Before the fix, such a person had no period. This is rare and harmless.

## Cleanup

- `git status --short | shasum`: `b3f5b9d7286213f34fe73dadd66fea7635a3696a` before and after (identical).
- The temp test files were removed from `internal/` (copies here as `.txt`). `internal/ledger/service.go` was restored
  byte-identical.
- Ports 8080/8081/8090/8095 were not used. The dev-org stack and `hourglass:dev` were not touched. ci.sh does not use
  Docker. No commit, push, tag or publish.

## Confidence and gaps

- The variants ran through the ledger service and the HTTP API in tests, not in a browser or on a running stack.
- O1 is inferred from the code: the period list in the UI was not opened.
- Variant 6 through the API ran only under the default setting. Through the ledger service it ran under both.
