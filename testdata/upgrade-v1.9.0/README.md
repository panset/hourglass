Compatibility fixtures recorded from the release code of `v1.9.0` (commit `5afd30c`), for the upgrade tests of the automated deployment requests (DEP-30, DEP-24). They are recorded the way `testdata/upgrade-v1.6.1/` was, and then checked against the released container image (last section).

Nothing here is edited by hand. The recording is deterministic: the clock, the ids and the secrets are fixed, and a second run writes identical files (checked with `diff -r`).

## Contents

- `hourglass.sqlite3`: a SQLite database written by the release code (schema version 11, eleven migrations, no WAL file, `integrity_check` and `foreign_key_check` clean). The clock at the end is 2026-12-29T15:50:00Z, timezone Europe/Berlin. Rows per table are in `responses.json` under `facts.rows_per_table`. Contents:
  - Settings: `default_weight` 1.25, `display_label_keys` `["tier","zone"]`, `bands` with steps at 0.5 and 0.75, `default_allowance` 250, `max_holds_per_user` 4, `poll_interval` 10m, `enforcement` on, `reported_weights` enabled (min 0.5, max 20, max age 24h), `manager_take_back` `anything_left`. `release_requires_teardown` keeps its default (true), because a pending release needs it, so it has no row. There is no `seed_state` row either: the application writes that marker at its first start on a database, and the recorder does not run the application (see the image check).
  - Rate rules in order: `tier=gold` 2, `memory-gb=64` 1.5, `tier=free` 0. Setups `lab-01` to `lab-12`, all but `lab-06` with labels (`lab-05` disabled, `lab-06` never held, `lab-10` with a weight override of 3).
  - Users (`facts.user_ids`, `facts.user_kinds`): the local admin; `rita` (admin only); `cara` (developer and admin); `dmitri` (manager only); `mia` (manager and developer); `ana`, `ben`, `omar`, `priya`, `sam` (developers); `nils` (developer, overdrawn, with a carryover into November and into December); `olga` (developer, 5 tokens left); `tomas` (developer, approved through a pre-approval); `nadia` (active, her roles were removed); `elena` (active, never had a role); `farid` (pending); `gita` (rejected). Email addresses end in `@example.test` (pre-approvals in `@northwind.example.test`). The names are invented.
  - The team: `mia` and `omar` report to `dmitri`, `ana` and `ben` to `mia`. Monthly team tokens 500 (`dmitri`) and 300 (`mia`), an admin's grant of team tokens, five assignments and two take-backs, of own and of team tokens.
  - Holds, thirteen (`facts.hold_ids`, by what they are):

    | Key | Id | Setup | State |
    | --- | --- | --- | --- |
    | `active_deployed` | 1 | lab-01, `ana` | active, reported deployed |
    | `active_not_deployed` | 2 | lab-02, `ana` | active, never reported deployed, metering since two hours after the acquire |
    | `active_not_metering` | 13 | lab-04, `priya` | active, just acquired, not reported, not metering yet |
    | `active_overdrawn_holder` | 7 | lab-12, `nils` | active, deployed, the holder is overdrawn |
    | `active_weight_override` | 9 | lab-10, `cara` | active, deployed, priced by the override |
    | `pending_release` | 11 | lab-03, `ben` | release requested, still deployed |
    | `offered_for_transfer` | 12 | lab-08, `sam` | offered to `omar`, offer version 2 (the first was cancelled) |
    | `transferred_predecessor` | 6 | lab-07, `omar` | released by the transfer |
    | `transferred_successor` | 10 | lab-07, `priya` | active, `previous_hold_id` 6, deployed |
    | `released_after_teardown` | 3 | lab-04, `ben` | released, completed by the poll that no longer saw it |
    | `released_not_deployed` | 4 | lab-08, `nadia` | released at once |
    | `released_by_admin` | 5 | lab-09, `tomas` | force-released with a reason |
    | `released_by_service` | 8 | lab-11, `mia` | released by the service account `reporter` |
  - Ledger, three periods (2026-10, 2026-11, 2026-12): allowance, grant (positive and negative), reset, expiry, carryover, assignment, takeback and debit. The days up to 2026-12-21 are compacted (117 rows replaced by roll-ups with `rollup_count` set, so `sqlite_sequence` for `ledger` is above the number of rows); the debits of 2026-12-28 and 2026-12-29 are raw.
  - Two service accounts, `reporter` (every scope) and `viewer` (`state:read`), one valid token each, and a third token, of `viewer`, that expired on 2026-11-15. The stored deployments (six setups, one with labels), pressure (0.8) and weights reports (four setups, two with attributes, and one unknown name, `lab-99`), all sent at the recorded time.
  - Two pre-approvals, one used and one unused. 58 audit rows. Four outages. No sessions, no pending events (the outbox is emptied).
- `responses.json`: what the release code answered on a copy of that database, in a fresh process (no poll had run, so `deployed` is false everywhere and the poll has no last success), at the recorded time. `responses` is a list of `{name, as, principal, request {method, path, body}, status, response}`. `as` says who sent it: a key of `facts.user_ids`, `service:<label>` for a token (`reporter`, `viewer`, `viewer-expired`; ids in `facts.service_token_ids`), or empty for no credential. Replay them in order: the reads come first, then the writes, then the lists again. An empty body (204) is recorded as `""`.
  - Reads: for sixteen principals `/session`, `/me`, `/me/usage`, `/me/holds` (all and active), `/me/ledger`, `/setups`, `/pressure`, `/team`, `/team/ledger`; the by-day and earlier-period views for some; the recipients of a transfer; every admin GET for the three admins and seven principals who are refused; `/integration/state` with a full, a narrow, an expired and no token; the public reads.
  - Writes: every kind of write the `v1.9.0` UI sends on its pages, with its bodies, some of them refused, and the four integration writes (plus one weight over the maximum and one call without the scope). Not recorded: signing in and out and changing the local admin's password.
  - Two values are masked, because they are random or the wall clock of the recording: `token` in `write_service_token_issue_admin` (`<token>`) and the viewer's `last_used_at` in `write_service_account_put_admin` (`<last_used_at>`). `csrf_token` differs in every session.
  - `facts` holds balances, per-period sums, per-hold charges, the ids, `ledger_sqlite_sequence`, `ledger_max_id`, `compacted_rows_replaced` and `rows_per_table`.
- `openapi.yaml`: `api/openapi.yaml` of `v1.9.0`, byte for byte (`git show v1.9.0:api/openapi.yaml`).
- `recorder_upg_v190_record_test.go.txt`: the recorder. It is text, not compiled. The test environment of `v1.9.0` already has the database path option, so there is no `recorder_testenv.patch`.

The passwords and tokens in it are not real. The local admin's password hash is that of the unit tests' own password, and the service tokens' secrets are derived from fixed labels in the recorder (`recSecret`); the database stores only their hashes. They open nothing but this fixture. The `csrf_token` values in `responses.json` are derived from the unit tests' fixed session key and fixed session ids.

## How it was produced (2026-12-29)

    git worktree add --detach /tmp/old v1.9.0
    cd /tmp/old
    cp <repo>/testdata/upgrade-v1.9.0/recorder_upg_v190_record_test.go.txt internal/api/upg_record_test.go
    RECORD_DIR=/tmp/rec go test ./internal/api -run TestRecordUpgradeFixtureV190 -count=1
    # /tmp/rec/{hourglass.sqlite3,responses.json} -> this folder
    git show v1.9.0:api/openapi.yaml > <repo>/testdata/upgrade-v1.9.0/openapi.yaml
    cd <repo> && git worktree remove --force /tmp/old

Run it twice into two directories and `diff -r` them: they are identical.

The recorder writes through the routes, except where there is none or the route is random: people arrive through the store (there is no SSO provider), the pre-approval is applied by the sign-in step's own function, and the service tokens are stored with fixed secrets. The polls are the release's collector with a fake clock, provider, pressure source and policy; the policy decides as the bundled `default` one does.

What the recorder does to make the files reproducible: it replaces the local admin's creation time and password hash (wall clock and a random salt), the migrations' `applied_at`, and the service tokens' `last_used_at`; it empties the event outbox and the sessions table; it re-inserts the setup labels in key order; and it runs `VACUUM`. It does not touch any other table.

Loading it in a test: `newBackend(t, backendOpts{start: <now>, loc: Europe/Berlin, dbCopy: "../../testdata/upgrade-v1.9.0/hourglass.sqlite3", runtime: <recRuntime of the recorder>})`, with the fake provider and pressure source named `reported` and the policy named `default`. `now` is `responses.json` `now`. Open a copy, never the file here: opening it leaves `-shm` and `-wal` files.

## Checked against the released image (2026-12-29, 20:56Z)

`ghcr.io/panset/hourglass:v1.9.0` (index digest `sha256:a263ff5e1d9ae81eee52d85b516af548252316fca076691e3c34e125557258ae`, run on arm64) was started on a copy of `hourglass.sqlite3`, with this config and `HOURGLASS_SESSION_KEY` set:

    listen: ":8080"
    database: /data/hourglass.db
    timezone: Europe/Berlin
    provider: {type: reported, config: {max_age: 10m}}
    pressure: {type: reported, config: {max_age: 15m}}
    metering: {type: default}

- It started and applied no migration: after it stopped, `sqlite_master` and every row of `schema_migrations` were as before. Its start-up check of the balances against the ledger reported `changed: 0`.
- The local admin signed in with the recorded password, and both valid tokens were accepted.
- All 30 recorded reads that need no SSO session were sent, and every status was the recorded one: 20 of the local admin, 4 with a service token, 6 with no credential. 24 answers were identical. Six differed, only in these fields, all of which come from the wall clock, the new session or the image's own first poll:
  - `session_admin`: `csrf_token`.
  - `admin_users_admin`: the local admin's `last_login_at` (the sign-in of the check).
  - `integration_state_reporter`, `integration_state_viewer`: `server_time`.
  - `healthz_anonymous`: `last_poll_age_seconds`.
  - `admin_collector_admin`: `last_error` and one more entry at the top of `recent_runs`. The image polls when it starts, and that poll failed, as it should, because the stored deployments report was five hours old (`max_age` 10m).
- In the database the image changed only: one `settings` row added (`seed_state`, `{"state":"existing_database"}`, the seed marker that every start on a database without it writes), one failed `collector_runs` row, one session, the local admin's `last_login_at`, and the two tokens' `last_used_at`.
- Not compared: the 270 recorded reads of SSO users, who cannot sign in to the image without an SSO provider, and the writes with what follows them.

The image has only a wall clock, so a later check differs more. More than 24 hours after the recorded time the weights report has expired, and the prices in `/setups` and in the integration state fall back to the rate rules. From 2027-01 on, the first start closes December: it writes expiry, carryover and allowance rows, and balances and the current period change.
