# 01 v1.9.0 upgrade fixture: result

Status: done.

## What was done
- Recorded `testdata/upgrade-v1.9.0/` with an in-process recorder in the detached worktree at tag `v1.9.0` (`5afd30c`): `hourglass.sqlite3` (schema 11), `responses.json` (361 requests: 300 reads, then 45 writes with the reads between and after them), `openapi.yaml`, the recorder text, `README.md`. No product code was changed in the worktree.
- Added the five files to `exports_files` in the root `BUILD.bazel`.
- Checked the database against `ghcr.io/panset/hourglass:v1.9.0`.
- The README lists the full contents, the hold table and the image check.

## Evidence
- Holds: 13, covering the six states of the brief: active not deployed (id 2, 13), active reported deployed (1, 7, 9), pending release (11), offered for transfer (12), released (3, 4, 5, 8), transferred (6, released, and its successor 10 with `previous_hold_id` 6). Read back with `sqlite3`.
- Schema: `max(version)` 11, 11 rows. `integrity_check` ok, `foreign_key_check` empty.
- Ledger: 2026-10, 2026-11 and 2026-12, all eight entry types; 117 rows compacted. `nils` is at -30 tokens, `olga` at 5.
- Determinism: two runs, `diff -r` empty. SHA-256: database `8f9da0cc8c3a27d2e1452fbc2e356740a78673b25a5dd5990473c93adc09c314`, responses `980662638dd408609c0c607ee0a989c6bf612ece07d2911f6fb3ff486f434542`.
- `openapi.yaml` equals `git show v1.9.0:api/openapi.yaml` (`cmp`).
- Image (digest `sha256:a263ff5e1d9ae81eee52d85b516af548252316fca076691e3c34e125557258ae`, arm64, host port 127.0.0.1:18190): started, no migration (`sqlite_master` and `schema_migrations` identical afterwards), balances check `changed: 0`. Of the 30 reads that need no SSO session, all 30 statuses match, 24 bodies are identical and 6 differ only in the fields listed below.
- `./ci.sh`: exit 0, "Executed 0 out of 41 tests: 41 tests pass" (all cached: nothing consumes the fixture yet).
- `git status` outside `.orchestrator/`: `BUILD.bazel` and `testdata/upgrade-v1.9.0/` only. No `-shm` or `-wal` in the new directory. The pair in `testdata/upgrade-v1.1.0/` was there before this task and was left alone.

## Decisions for the orchestrator
1. **The image wrote a settings row the fixture does not have.** At its first start it added `seed_state` = `{"state":"existing_database"}`. This is documented behaviour (SET-7, `internal/app/seed.go:143-191`), not a migration: any start on a database without the marker writes it. A database from a real installation already has this row; the fixture has none because the recorder does not run the application. The older fixtures were recorded the same way. I left it so. Consequence for task 05: an application start on the fixture adds this one row, so a row-for-row test of `settings` must expect it.
2. **Six of the 30 comparable answers differ from the recording**, each explained by the check itself:
   - `csrf_token` in the session read (new session)
   - `last_login_at` of the local admin (the sign-in of the check)
   - `server_time` in the two integration state reads
   - `last_poll_age_seconds` in `/healthz`
   - `last_error` and one extra run in `/admin/collector`: the image polls at start, and the poll failed because the stored deployments report was older than `max_age`
3. **The image check depends on the date.** The image has no movable clock. More than 24 hours after 2026-12-29T15:50Z the weights report expires and prices in `/setups` and the integration state change; from January the first start closes December and writes ledger rows. A verifier who runs it later should expect those differences.

## Choices made
- Periods October to December 2026, ending just before the real date, so the image is in the same month as the recording. `reported_weights.max_age` is 24h for the same reason.
- `release_requires_teardown` stays at its default: a pending release needs it.
- Each recorded response has an extra field, `as`, naming the sender, so a test need not derive it from the name.
- Two response values are masked: an issued token (random) and one `last_used_at` (wall clock).
- No `rollover.json`: the brief does not ask for one, although the v1.6.1 fixture has it.

## Files changed
- `testdata/upgrade-v1.9.0/` (new, five files)
- `BUILD.bazel` (`exports_files`)
- This task folder: `PROGRESS.md`, `RESULT.md`, `image_check.py` (the comparison; usage in its header)

## Commands
- `RECORD_DIR=<dir> go test ./internal/api -run TestRecordUpgradeFixtureV190 -count=1` in the worktree, twice; then `diff -r`.
- `docker run ... ghcr.io/panset/hourglass:v1.9.0` with the README's config, then `python3 image_check.py http://127.0.0.1:18190 <responses.json>`; container stopped and removed. The pulled image was kept.
- `./ci.sh`.

## Confidence and gaps
- 270 recorded reads belong to SSO users and could not be compared with the image. The writes and the reads after them were not sent to it.
- After the image check, three recorded write bodies were corrected to what the UI's code sends, and the fixture was recorded again. The database is byte-identical and only those writes' request bodies changed, so the check was not repeated.
- The write bodies were taken from reading the UI's source, not from a captured browser session.
- The recorded reads were answered before any poll, so `deployed` is false in all of them, as in the v1.6.1 fixture. A test that needs `deployed: true` has to poll first.
- Signing in and out and the local admin's password change are not in `responses.json`.
- Polls used the release's collector with a fake provider, pressure source and policy; the policy copies the bundled default's rules and is not that code.
