# 12 progress
- 2026-12-07 Read brief, BACKEND.md 9.2/12.5, fixture README, tasks 08/09/10 results, v1.1.0 precedents.
- 2026-12-07 Wrote internal/api/upgrade_v161_compat_test.go (replay of 136 recorded responses with an explicit allow-list, writes, settings, rollover, contract) and internal/app/upgrade_v161_test.go (app start and restart, rows, failed migration, ledger triggers and compaction). BUILD data and srcs added in both packages.
- 2026-12-07 Decision: reused the v1.1.0 diff helpers (same package) rather than copy them; allow-list is by route family and every listed addition must appear at least once.
- 2026-12-07 Deliberate breaks (dropped allow-list entry, altered recorded value, altered rollover row, unplanted failure) each turned a test red; restored.
- 2026-12-07 go test ./internal/app/... ./internal/api/... exit 0 (gotest.log). Next: nothing; report.
