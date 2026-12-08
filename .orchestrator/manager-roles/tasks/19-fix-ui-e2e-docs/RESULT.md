# Result, task 19 (D4 to D10)
Status: done.

## D4 month-start dates
- The API sends month starts as UTC instants of the deployment's local midnight (`ts(refill)`, internal/api/handlers_team.go:636, store.FormatTime = UTC). The deployment zone is only in the admin Settings (`timezone`), not for managers or in `/me`. The UI therefore cannot know it exactly.
- `formatMonthStart` (ui/src/lib/format.ts) takes the nearest UTC midnight (instant + 12 h, UTC date). Right for deployments in UTC-12 to UTC+12 (Paris, Tokyo, Los Angeles checked in the test), wrong only for UTC+13/+14. Used at pages/team/index.tsx (refill), pages/admin-teams/index.tsx (Teams card), admin-teams/dialogs.tsx (Monthly dialog, "from" in the saved notice), and by `lastDayOf` (lib/team.ts, "expire Nov 30" in Assign/Take back previews, same defect in a browser ahead of the server).
- To make it exact, `/me` and `/team` would need a field such as `timezone` (IANA name) or `period_start_date` ("2027-01-01"); `formatDay` already shows such a date without conversion. Not done (internal/ is off limits).
- Not changed: admin-users "Unused tokens expire <Time>" still shows a date and time in the browser zone (not a month-start date, outside the brief).
- Tests (browser zone America/Los_Angeles via src/test/browserZone.ts): lib/format.test.ts, pages/team/review-fixes.test.tsx, pages/admin-teams/admin-teams.test.tsx.

## D5 top bar refresh
- The app did not refresh the top bar after Acquire either (each page reads /me on its own), so a small shared mechanism was added: ui/src/shell/meRefresh.ts. TopBar subscribes and reloads /me; `notifyMeChanged()` is called after a successful Assign or Take back (pages/team/index.tsx onDone), admin Grant and Reset (admin-users/index.tsx), and Teams monthly-tokens / other Teams dialogs (admin-teams/index.tsx `done`).
- Tests: shell/manager-shell.test.tsx (a second GET /api/v1/me at once), pages/team/review-fixes.test.tsx (listener called once on success, not on a refusal).

## D6 singular
- `tokensText(n, {team, fixed, signed})` gives "1 token" / "1 team token" (also -1). Applied to: usage take-back notice, Assign/Take back dialogs (labels, context, previews, errors, toasts), Grant/Reset notices, role-change confirmations, Teams monthly dialog and toasts, person dialog, My team rows, top bar, "N tokens debited" in My usage, person dialog and chart titles. Left alone: "tokens / h" units, "Setups" holder balance in SetupPanel (existing), "up to 1.0" labels with no noun.
- Tests: usage.test.tsx ("took back 1 token" / "2 tokens"), review-fixes.test.tsx ("Assign 1 token", "Assigned 1 token to"), manager-shell.test.tsx ("1 team token"), format.test.ts.
- Checked by reverting the fixes: the D4 (2), D5 and D6 tests fail without them.

## D7, D9, D10
- .gitignore: `*.sqlite3-shm`, `*.sqlite3-wal`, `__pycache__/`. Deleted deploy/dev-org/__pycache__. testdata/upgrade-v1.6.1 `-wal` was 0 bytes, so `-shm` and `-wal` were deleted (fixture db untouched). The v1.1.0 side files remain, now ignored (check-ignore confirms); `git status --short` shows no shm, wal or pycache entry.
- D9: docs/design/manager-roles.md:30 now says "until 7 days have passed or the month ends, whichever comes first".
- D10: e2e/run.sh: the realm and config rewrites write into `$out` and `compose config` needs them, so `$out` has to exist before the config-only return. The `rm -rf` is now skipped when `E2E_CONFIG_ONLY` is set (`mkdir -p` stays). With no variable set the sequence is the same as before. `bash -n` passes. In config-only mode the rewritten realm file is still rewritten (same content), never deleted.

## D8 e2e assertion (not run)
- managers.spec.ts M2b now expects `row.getByText("not this month", { exact: true })` visible and no "not burning" or "run out" in the row text.
- Reasoning: the cell text comes from `runoutCell` (ui/src/pages/team/index.tsx:223-231): "run out" if overdrawn, a date if projection=date, "not this month" if projection=not_this_month, else "not burning". Dave has about 355 tokens (spec line 422), so not overdrawn. The wait loop proves a debit exists (strip is not "None this month"), so burn24 > 0, so not "not burning". The server (handlers_team.go:697-704) gives a date only if `balance*24/burn24` hours is before the next month start; that needs about 11 tokens or more debited in 24 h (more near month start), impossible a few minutes after acquiring. Hence "not this month". If this fails, read the failing text: a date "Mon D" would mean the burn24 is unexpectedly large (a different setup rate or a test clock); "not burning" would mean the row was read before burn24 was summed.

## Other change
- pages/team/PersonDialog.tsx `you()` takes `actor_id | undefined`: the regenerated schema (by the other agent) made `ActorTokens.actor_id` optional, which broke tsc. A hidden manager now never counts as "you".

## Commands
- `npx --yes pnpm@9 exec vitest run`: 31 files, 494 tests pass. `npx --yes pnpm@9 exec tsc --noEmit -p tsconfig.json`: clean. There is no lint script in ui/package.json. `bash -n e2e/run.sh`: ok.

## Files changed
ui/src: lib/format.ts, lib/team.ts, shell/meRefresh.ts (new), shell/TopBar.tsx, test/browserZone.ts (new), pages/team/{index,PersonDialog,TransferDialogs}.tsx, pages/admin-teams/{index,dialogs}.tsx, pages/admin-users/index.tsx, pages/usage/{index,BarChart}.tsx(x), and tests format.test.ts, usage.test.tsx, admin-teams.test.tsx, manager-shell.test.tsx, team/review-fixes.test.tsx (new). Also e2e/run.sh, e2e/browser/tests/managers.spec.ts, docs/design/manager-roles.md, .gitignore; deleted deploy/dev-org/__pycache__ and the two v1.6.1 side files.

## Confidence and gaps
- D8 assertion is from reading code, not run. e2e/run.sh config-only behaviour was not run (no docker use). The nearest-midnight rule for D4 is an inference about deployment zones; exact needs an API field.
