# 12 (S4) Upgrade tests on the v1.6.1 fixture: RESULT

Date 2026-12-07. Status: done. No product code, fixture, ui or docs touched; no commits.

## Files
- New: internal/api/upgrade_v161_compat_test.go, internal/app/upgrade_v161_test.go
- Edited (data and srcs only): internal/api/BUILD.bazel, internal/app/BUILD.bazel
- Root BUILD.bazel already exported the fixture files.

## Coverage of the seven groups (all pass)
1. Start on a copy, one step: app TestUPG4_ApplicationStartsOnV161DatabaseMigratesInOneStepAndRestartsClean (healthz, first poll, exactly one new schema_migrations row, integrity and FK clean, restart applies nothing).
2. Rows, roles, balances, settings: app TestUPG4_OpenKeepsEveryRowRoleBalanceAndSetting (every table equal in v1.6.1's columns, ledger only gains null transfer_id, sqlite_sequence kept, new tables empty, recorded balances and sums, no manager role, default assigned_only without a row); api TestUPG4_SettingsUnchangedAndNewSettingHasItsDefault.
3. Responses: api TestUPG4_EveryRecordedV161ResponseIsReproducedWithOnlyTheNamedAdditions: 136 of 136 recorded responses compared (13 writes), same status, no changed or removed value, only listed additions. Also TestUPG4_NoItemOfTheV161ContractIsRemoved.
4. Rollover: api TestUPG4_RolloverOnTheUpgradedDatabaseGivesEveryUserWhatV161Gave: 14 rows equal to rollover.json (ids, users, types, amounts, times), same periods closed, same balances, one period.closed with 7 users, team tables empty.
5. Writes: replayed in the recording plus api TestUPG4_V161WritesStillWorkUnchanged (settings PUT, roles PUTs, grants, reset, acquire, release).
6. Failed migration: app TestUPG4_FailedMigrationLeavesTheDatabaseOpenableByV161 (planted FK violation in ledger; store.Open and Run both fail naming 0009; version 8, sqlite_master and all rows unchanged, integrity ok, user_roles still refuses manager, no new table).
7. Ledger guarantees: app TestUPG4_LedgerStillRefusesUpdateAndDeleteAndStillCompacts.

## Allow-list of new fields (full)
- GET /me (me, me_after_writes): has_own_tokens, assigned_to_you_tokens, taken_back_from_you_tokens, manager, team_tokens, latest_takeback, manager_can_take_back_allowance
- GET /admin/users (also after writes): users[].has_own_tokens, users[].manager, users[].team
- GET and PUT /admin/settings: settings.manager_take_back
- Roles PUT answer (top level): has_own_tokens, manager, team
- Grant and reset answers: user.has_own_tokens, user.manager, user.team
- Ignored per run: session csrf_token. Every other route: no additions.

## Commands and evidence
- go test -count=1 -v ./internal/app/... ./internal/api/... exit 0, 48 s; 284 top-level tests passed, 0 failed (gotest.log). 9 new TestUPG4_* tests in these two files (4 app, 5 api).
- Deliberate breaks, each went red then restored (diff against backup clean): removed latest_takeback from the allow-list; changed a recorded me_ana balance_tokens; changed an expected rollover amount; unplanted the foreign-key violation.

## Confidence and gaps
- v1.6.1 itself is not run; "openable by v1.6.1" is shown as version 8, identical sqlite_master and rows, and v1.6.1's own CHECK still present (inference). Image level is S8.
- No product defect found.
