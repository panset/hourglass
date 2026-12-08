2026-12-07 Read brief, REVERIFY N1, ExpireTeamTx. Confirmed cause: expiry row skipped when left == 0 and manager never credited this period.
2026-12-07 Decision: always write the (0-token) expiry row in ExpireTeamTx (internal/ledger/service.go); only role removal calls it, month-end rollover is separate code and unchanged. No schema change.
2026-12-07 Checked readers: CreditsNow, grouped creditsNow (MaxID of zero-amount group counted), teamLedgerView skips 0-amount rows (handlers_team.go:840), so the 0 row is hidden as for the existing 0-token case.
2026-12-07 Added ledger and API tests; verified red on old logic, green on new. Updated TestMGR4_FirstCreditAfterRemovalWithNothingLeft (never-credited manager now gets one 0 row).
2026-12-07 Full go build/vet/test pass. Done.
