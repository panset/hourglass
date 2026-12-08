# 08 v1.6.1 upgrade fixture: result

Status: done.

## What was done
- Recorded `testdata/upgrade-v1.6.1/` from a worktree at tag v1.6.1 (91982db): `hourglass.sqlite3` (schema 8), `responses.json` (recorded responses), `rollover.json`, `openapi.yaml` (git show v1.6.1:api/openapi.yaml), `README.md`, and the recorder `recorder_upg_v161_record_test.go.txt`.
- Layout and README follow `testdata/upgrade-v1.1.0/`. Difference from the convention: no `recorder_testenv.patch`, because v1.6.1's `internal/api/testenv_test.go` already has the `dbPath` option (line ~100).
- Root `BUILD.bazel`: four `exports_files` entries for the new files (like the older fixtures).

## Contents (matches BACKEND.md 9.1)
Users: local admin, developers, developer+admin, admin only, active no role, pending, rejected, one used and one unused pre-approval. Settings non-default (default_allowance 250, enforcement on, reported_weights set, others). Ledger over 2026-09, 10, 11: allowance, positive and negative grant, reset, expiry, carryover (two), debit raw and compacted (63 rows replaced by 10 roll-ups; sqlite_sequence 124 for 71 rows). Holds active, pending release, released; two service accounts; 10 audit rows. responses.json: all user GETs per principal (10), all admin GETs for five principal kinds, integration state, then the old-UI writes (settings PUT, roles PUT without known_roles, grants without kind, reset, acquire, release).
Note: section 9.1 also lists "service accounts; audit rows" and "a rejected user": present. It lists "every role and admin GET for each principal": admin GETs are recorded for admin, dev+admin, admin-only, developer and no-role principals, not for every one of the ten.

## Evidence
- Determinism: ran the recorder twice into separate directories, `diff -r` printed no difference. Only the local admin hash/created_at, migration applied_at, token last_used_at, outbox, sessions and label order are normalized (see README); csrf tokens are deterministic (fixed session key and ids).
- Opening: a throwaway test in the worktree (`store.Open` on a copy, then `RebuildBalances`) showed 8 migrations, max version 8, `applied_at` unchanged (no migration applied), repair Changed=0. `sqlite3` integrity_check and foreign_key_check are clean.
- `go build ./...` and `go vet ./...` in the main tree: exit 0. Worktree removed.

## Files changed
testdata/upgrade-v1.6.1/* (new), BUILD.bazel (exports_files), this task folder.

## Confidence and gaps
- Section 9.1 of BACKEND.md was read once while another agent was revising it; the contents above appear to match it.
- "Pending release" hold: `ben`'s lab-03 hold has a release requested while the provider still reports it; the later days of metering continued, so its state is shown in responses.json (me_holds_ben).
- The `-shm` and `-wal` files under testdata/upgrade-v1.1.0 were already untracked before this task; not touched.
- The local admin's `email` is empty, so its key in the recorder's name map is "" (harmless).
