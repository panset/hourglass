# 06 backend review — progress

- 2026-12-07 read BRIEF (incl. addendum), INTENT, RULES, DECISIONS, PLAN, BACKEND.md rev 2. Next: migrations + store.go.
- 2026-12-07 read migrations 0001-0008 and store.go runner (one tx per file, FK on via DSN, _txlock=immediate). modernc sqlite v1.62.0 embeds SQLite 3.54.1; local sqlite3 is 3.54.0, so scratch SQL checks are representative.
- 2026-12-07 scratch SQL (scratch/): extracted 0009-0011 from BACKEND.md; applied to a v1.6.1-shaped DB with a compaction gap (seq 5 > max id 1). Result: all rows kept, seq kept, indexes/triggers recreated, append-only + compaction exception work, CHECK on transfer_id works, FK check ok. Without the sqlite_sequence lines seq drops to 1 (so they are needed). Uncommitted 0011 rolls back cleanly. 300k-row ledger: rebuild 1.4 s, file 61->78 MB (freelist 5202 pages). F1 ALTER: 0.01 s.
- 2026-12-07 decision: rule on Q1 = rebuild, but only with 0009-0011 merged into one migration (a 0011 failure otherwise strands the DB at v10, refused by v1.6.1). Reason: partial-upgrade state is the real hard-constraint risk, not the copy itself.
- 2026-12-07 verified old Users page keeps roles it does not show (ui/src/pages/admin-users/index.tsx:27,71): premise of known_roles guard is wrong. Decision: recommend dropping it.
- 2026-12-07 found build-breakdown gaps: AcquireBlock signature (B2) breaks internal/api compile (B3); SPEC.md roles table is read by permissions_test meta-test (B3 vs B7); internal/app/upgrade_v110_test.go hard-codes version 8 and added tables (no owner task).
- 2026-12-07 read UX.md rev 2 (sections 2-7, 10-12) for the gap table. Next: write BACKEND-REVIEW.md, then RESULT.md.
- 2026-12-07 wrote BACKEND-REVIEW.md (verdict approve with required changes; R1 blocker) and RESULT.md; corrected three citation line numbers after re-checking. Done.
