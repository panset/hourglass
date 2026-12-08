Compatibility fixtures recorded from the release code of `v1.6.1` (commit `91982db`), for the manager-roles upgrade tests (UPG-4). They are recorded the way `testdata/upgrade-v1.1.0/` was.

Nothing here is edited by hand. The recording is deterministic: the clock, the ids and the secrets are fixed, and a second run writes identical files (checked with `diff -r`).

- `hourglass.sqlite3`: a SQLite database written by the release code (schema version 8, eight migrations, no WAL file, `integrity_check` and `foreign_key_check` clean). The clock at the end is 2026-11-12T15:55:00Z, timezone Europe/Berlin. Rows per table are in `responses.json` under `facts.rows_per_table`. Contents:
  - Settings: `default_allowance` 250, `enforcement` on, `default_weight` 1.25, `display_label_keys` `["tier","zone"]`, `max_holds_per_user` 4, `reported_weights` enabled (min 0.5, max 20, max age 15m). `bands` and the two other keys are not stored, so they read as defaults.
  - Rate rules in order: `tier=gold` 0.5, `memory-gb=64` 0.25, `tier=free` 0. Setups `lab-01` to `lab-06` (`lab-05` disabled, `lab-06` never held).
  - Users (`facts.user_ids` and `facts.user_kinds`): the local admin; `ana` and `ben` (developers holding setups); `cara` (developer and admin); `dmitri` (admin only); `elena` (active, no role); `farid` (pending); `gita` (rejected); `nadia` (developer, overdrawn in September, reset in October); `omar` (developer); `tomas` (developer, approved through a pre-approval). Email addresses end in `@example.test` (pre-approvals in `@northwind.example.test`). The names are invented.
  - Pre-approvals: one used (`tomas`, roles developer) and one unused (developer and admin).
  - Ledger, three periods (2026-09, 2026-10, 2026-11): allowance, grant (positive and negative), reset, expiry, carryover (September to October for `nadia`, October to November for `ben`) and debit. The days of September and October are compacted (63 rows replaced by 10 roll-ups with `rollup_count` set, so 71 rows remain and `sqlite_sequence` for `ledger` is 124, above the number of rows); the November debits are raw.
  - Holds: `ana` holds `lab-01` and `lab-02` (active); `ben` holds `lab-03` with a release requested and the setup still deployed (a pending release) and had `lab-04` (released). All metered.
  - Two service accounts, `reporter` (every scope) and `viewer` (`state:read`), one token each, and the stored deployments (three setups and one unknown name) and pressure (0.8) reports.
  - Ten audit rows. No sessions, no pending events (the outbox is emptied).
- `responses.json`: what the release code answered on a copy of that database, in a fresh process (no poll had run), at the recorded time. `responses` is a list of `{name, principal, request {method, path, body}, status, response}`; `facts` holds balances, per-period sums, per-hold charges, the ids, `ledger_sqlite_sequence`, `ledger_max_id`, `compacted_rows_replaced` and `rows_per_table`. Reads come first: for each of the ten principals `/session`, `/me`, `/me/usage`, `/me/holds`, `/me/ledger`, `/setups`, `/pressure` (a 403 for pending and rejected users), the day, `period=2026-09` and `period=2026-10` ledger views for three of them, every admin GET for the admin, for a developer and admin, for an admin-only user, for a developer and for a user with no role, and `/integration/state` for two service tokens and with no credential. Then the writes, as the v1.6.1 UI sends them: the settings PUT with the nine current keys, roles PUTs without `known_roles`, grants without `kind` (positive and negative), a reset, a pre-approval, acquire and release, and the lists again.
- `rollover.json`: the rows the release code's `RolloverDue` writes into the next month (the clock moved 24 days on a copy, into December), the periods it closed, and the balances after.
- `openapi.yaml`: `api/openapi.yaml` of `v1.6.1`, byte for byte (`git show v1.6.1:api/openapi.yaml`).
- `recorder_upg_v161_record_test.go.txt`: the recorder. It is text, not compiled. The test environment of v1.6.1 already has the database path option, so there is no `recorder_testenv.patch`.

The passwords and tokens in it are not real. The local admin's password hash is that of the unit tests' own password, and the service tokens' secrets are derived from fixed labels in the recorder (`recSecret`); the database stores only their hashes. They open nothing but this fixture. The `csrf_token` values in `responses.json` are derived from the unit tests' fixed session key and fixed session ids.

How it was produced (2026-12-07):

    git worktree add --detach /tmp/old v1.6.1
    cd /tmp/old
    cp <repo>/testdata/upgrade-v1.6.1/recorder_upg_v161_record_test.go.txt internal/api/upg_record_test.go
    RECORD_DIR=/tmp/rec go test ./internal/api -run TestRecordUpgradeFixtureV161 -count=1
    # /tmp/rec/{hourglass.sqlite3,responses.json,rollover.json} -> this folder
    git show v1.6.1:api/openapi.yaml > <repo>/testdata/upgrade-v1.6.1/openapi.yaml
    cd <repo> && git worktree remove --force /tmp/old

Run it twice into two directories and `diff -r` them: they are identical.

What the recorder does to make the files reproducible: it replaces the local admin's creation time and password hash (wall clock and a random salt), the migrations' `applied_at`, and the service tokens' `last_used_at`; it empties the event outbox and the sessions table; it re-inserts the setup labels in key order; and it runs `VACUUM`. It does not touch the ledger, holds, usage samples, rules, settings, setups, users, reports or audit rows. Opening the fixture with the v1.6.1 store applies no migration and `RebuildBalances` reports no change (checked 2026-12-07).

Loading it in a test: `newBackend(t, backendOpts{start: <now>, loc: Europe/Berlin, dbCopy: "../../testdata/upgrade-v1.6.1/hourglass.sqlite3", runtime: <recRuntime of the recorder>})`, with the fake provider and pressure source named `reported` and a policy that meters every hold. `now` is `responses.json` `now`. Sessions need the test's own helper; `recSession` of the recorder makes the same ones.
