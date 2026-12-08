# 18 progress
- 2026-12-07 read brief, VERIFY D1/D2/D8, handlers and ledger code.
- D2 fix: store `liveTransfer` filter (transfers before the member's latest in-period reset / team expiry no longer count); used by `TransferNet` (the write) and new `TransferLiveSums` (the /team "can take back" figures). Decision: apply to own tokens after reset too (same mistake: reset wipes the assigned tokens, yet min(net, bal) still allowed them).
- D1 fix: `teamSight` in handlers_team.go; hidden actors in /team merged to "Another manager" with no actor_id; /team/ledger counterpart and transfer actor_name hidden likewise; admin routes unchanged. OpenAPI: ActorTokens.actor_id optional, new TeamLedgerCounterpart schema; `npm run gen:api` run.
- Tests added (api/manager_roles_test.go, ledger/team_service_test.go); before/after run done by neutralising the two fixes temporarily, then restored.
- Full go build/vet/test run: green. RESULT.md written.
