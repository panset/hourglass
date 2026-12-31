# Task 17, UI: the Setups row, the Deploy dialog, Acquire and deploy. Result

Status: **done**, with two things to know:
- **The Undeploy button is on the row (UX 2.2) but pressing it does nothing.** Its dialog is task 17b's. Do not release before 17b.
- **No Linux or Windows browser was used** for the widths (see Widths).

## Widths (UX 2.4), measured before building

The design's columns, buttons and lines were put into today's page by a script; Chromium on a Mac, server from this tree, scratch database.

| | Mac, system font | Arial | Verdana (a wide bound) |
| --- | --- | --- | --- |
| Three buttons with padding (column: 320) | 311.5 | 304.1 | 318.2 |
| "Maximilian Featherstone · 12 d 23 h" with padding (264) | 251.8 | 247.4 | 278.2 |
| Table at 1280 px, no pending transfer (1152 available) | 1152 | 1152 | 1156 |
| Undeploy, "Transfer pending", Release (320) | 368.9 | 357.9 | 379.2 |
| Table with that row | 1181 | 1165 | 1217 |

- **The set of 2.4 holds: rest / 224 / 264 / 176 / 320.** Measured columns 168/224/264/176/320 at 1280 and 1265 px. The built page gives the same.
- The page itself never scrolls sideways (1280, 1265, 400 px). At 400 px the table scrolls in its own scroller.
- With a pending transfer beside Undeploy **and** a long holder name, the table is 29 px too wide and scrolls in its own scroller, so Release is cut
  at the right in *every* row while the offer lasts. UX 2.4 accepts this; `screenshots/01-holder-rows.png` shows it.
- "Deployed by automation · 3 min ago", "Undeploy in progress · 23 h 59 m ago" and "Undeployed by automation · ..." wrap onto a second line, as 2.4 says of long
  lines. The first is the usual line after every success.
- Row heights: 65 px with no or one line (as today), 76 with two, 94 when line 1 wraps, 111 for an undeploy with release and a message.
- **Not done: a real Linux browser.** The command that would have run Chromium in a container, reaching the dev server through a forwarder listening on
  all interfaces, was refused by the permission system. It was not retried. Arial has the metrics of Liberation Sans, a common Linux default, so it is
  an approximation. The public image `mcr.microsoft.com/playwright:v1.49.1-noble` had been pulled before that and is still on the machine, unused.

## What was built (`/Users/tejaspanse/projects/hourglass/ui/src/`)

- `pages/setups/DeploymentStatus.tsx`: the table R1 to R8 (`statusLines`), the button that opens the details (`StatusLines`), what a refresh announces (`phaseNews`).
- `pages/setups/DeployDialog.tsx`: form, When, every outcome of section 4, earlier answers after a failed or cancelled deploy.
- `pages/setups/AcquireDialog.tsx`: the Acquire confirmation, with "Acquire and deploy" only when `can_acquire_and_deploy`.
- `pages/setups/deploymentApi.ts`: calls and outcome wording. `index.tsx`, `setups.module.css`: columns, badge, buttons, focus on return.
- `components/DeploymentForm.tsx`: `form.fill(values)`, `form.check(more)`, `givenBefore` on `DeploymentFields`. Task 16's tests pass unedited.
- `pages/setups/deployments.test.tsx`: new.

## Checks

| Command | Outcome |
| --- | --- |
| `./ci.sh` (run again after the last test change) | exit 0, 43 of 43 targets |
| `npx vitest run` | **744 UI tests** in 36 files (596 in 35 before); 148 new. No existing test edited |
| `go test -count=1 -v ./...` | exit 0, **1020 top-level tests**, 2526 subtests, none failed or skipped |

- **Tests.** All those named in the card and its amendment exist. `DEP-14 the row follows the table` has 106 cases: each row, deploy and undeploy, reported or
  not, active and (except R3, R4) pending release.
- **Without the feature** (`DEP-1 no automation field, no new action`): same buttons, badges, widths and Acquire dialog, and only the requests `session`, `setups`, `me`.
  Seen in the browser too, as a developer who is not a tester.
- **39 deliberate breaks, all red in the end.** One was green at first: a secret written to storage was missed, because the test looked after a later write. My first
  repair was wrong too (it failed only because local Node gives jsdom no `localStorage`). The test now records every write and fails on the secret.
- **One unexplained failure:** `BRAND-1 with no custom branding...` (`shell`, not touched here) failed once in a full run straight after the Go tests,
  and in none of the 9 full runs after it. It appears to be timing under load; not investigated.
- Browser: 23 pictures in `screenshots/`, the prototype in `screenshots/widths/`. After an accepted submit the secret was not in storage, the URL or the page, nor
  in the server's log. Server, vite and receiver are stopped; 8080 and 8081 were not used.
- Requests, holds and sessions in the browser check were inserted into the scratch database; submits, refusals and Acquire and deploy went through the real server.

- `api/openapi.yaml` and `schema.gen.ts` changed while this task ran: task 15b's three descriptions, no type. Not edited here; typecheck and ci pass with them.

## Departures from UX.md

1. The status text opens the details with focus on "Price", not "Deployment": that section is 17b's.
2. The Undeploy button opens nothing yet (above).

## Decisions for the orchestrator

- **Closing "Acquire and deploy" after a lost answer or a server error shows no toast.** UX 5.2's "No deployment was requested." could be false then.
- A refresh also announces "deploy succeeded", "deploy overdue" and "deploy cancelled by an admin"; UX 12.5 gives three examples only.
- The banner's "{n} fields need an answer" counts the date and time as a field.
- The first notice (just acquired, or type your secrets again) stays until a request is sent, also after the browser's own check found something.
- When the dialog's body is replaced by one sentence, focus goes to Close.
- A holder whose feature was switched off with a request open gets the new badge and widths, because the setup carries `automation`.

## For task 17b

- Undeploy: the button is in `index.tsx`, marked "Task 17b opens the Undeploy dialog here". Give it `onClick`.
- Details: `StatusLines` calls `onOpen`, which sets `detailsId`; the focus on "Deployment" is still to add.
- Reuse from `deploymentApi.ts`: `submitDeployment`, `getDeploymentRequest`, `earlierAnswers`, `refusalLines`, `unavailableText`, `deadEnd`. The last three word a deploy only;
  Change ("Your scheduled request is unchanged.", `request_ended`) and Undeploy need their own cases.
- `DeployDialog` takes a `DeployTarget`; Change needs `replaces`, the old time, its title and its button labels. "Deploy again" can use it as it is.
- Focus on return: set `returning.current = { id }` when a dialog closes.
- Test fixtures `held`, `free`, `request`, `can`, `list`, `stored`, `routes` are in `deployments.test.tsx`. `mockApi` does not wait for a promise; see the "while sending" test.

## Confidence and gaps

- High for the row, the wording and the outcomes (tests and browser). Chromium on a Mac only; no screen reader was run.
- Seen in tests only, not in a browser: form changed, session ended, network lost, and the sentences that replace the form.
