# Task 17b, UI: details, Change, Cancel, Undeploy, Transfer, Release. Result

Status: **done**. No contradiction between `UX.md` and the requirements was found. No existing test was edited, task 17's two included.

## What was built (`/Users/tejaspanse/projects/hourglass/ui/src/`)

- **Task 17's two leftovers.** The Undeploy button opens the Undeploy dialog. The status text opens the details with focus on "Deployment"; the cost button still lands on "Price".
- `pages/setups/useRelease.tsx`: Release, one hook for both pages. `openRequest.ts`: the badge rule, the Transfer sentence, the release toasts, shared by both pages.
- `pages/setups/DeploymentSection.tsx`, `DetailsDialog.tsx`: the section and its footer actions. `CancelDialog.tsx`. `UndeployDialog.tsx`.
- `pages/setups/requestDialog.tsx`: the frame and every outcome of a submit, moved out of task 17's `DeployDialog.tsx`, which now also does Change.
- `pages/setups/index.tsx`, `SetupPanel.tsx`, `TransferDialog.tsx`, `deploymentApi.ts`, `setups.module.css`; `pages/usage/index.tsx`.
- `components/`: `SendFooter` can be red, `WhenFields` takes its own line about waiting, `whenOf(run_at)`, `ConfirmDialog` takes `fallbackFocus`.
- `docs/ui-notes.md`: section "Automated deployment, the holder's side".
- Tests: `pages/setups/details.test.tsx`, `pages/setups/release.test.tsx` (each Release, Transfer and badge case runs on both pages), and their data in `requestFixtures.tsx`.

## Release, as built

- **No open request shown:** `POST release` is the first call, then the reads the page always made. Tested on both pages with the feature off and on, deployed and not
  (`DEP-19 release with no request shown reads nothing first`), and seen in the browser on Setups.
- **One shown:** the page's own list is read once, through the page's own refresh, so the list shows what was read. If the read fails or the hold is gone, nothing is sent.
- It asks only for a deploy that is due or in progress in that answer. After "Release" in the question there is no further read.

## Checks

| Command | Outcome |
| --- | --- |
| `./ci.sh`, after the last change | exit 0, 43 of 43 targets |
| `npx vitest run`, twice | **895 UI tests** in 38 files (744 in 36 before); 151 new |
| `go test -count=1 ./...` | exit 0, **1020 top-level tests**, 2526 subtests, none failed or skipped |

- **41 deliberate breaks, all red in the end.** Two were green at first. Focus after "Keep it": jsdom leaves the focus on a disabled button, so the test now moves it away as a
  browser does. "The recipient is told": my break changed nothing, because the alert also stands in the owner's branch only; a break that really shows it is red.
- The tests named in the card and the amendment exist under those names. Every one had at least one break aimed at it.
- **Browser** (Chromium on a Mac, server from this tree, scratch database, ports 28080, 28100, 29100; all stopped). One setup went through the real server from scheduled deploy,
  change, starting, in progress, succeeded, confirmed, undeploy with release, change, succeeded, to Free. 33 pictures in `screenshots/`. The page never scrolls sideways at 1280 or 400 px;
  the table is at most 1181 px, as task 17 measured. The typed secret was not in storage, the URL, the page or the server's log.

## Departures from UX.md

1. **"You still hold lab-07. Deploy again, or release it on the Setups page."** is left out when Deploy is not offered (deployed by hand since, or already releasing). Table 6.1 has no such exception.
2. **A label selector can hide the setup** when Release reads the list again. Then the page says "Could not check lab-03, ..." and not "You no longer hold ...", which could be false. Nothing is released.
3. **Change refused with `conflict`:** the API's sentence, then "Your change was not made." For a started request that is exactly the text of section 4; the API uses the same code when
   the setup was deployed by hand or is being released, where UX's fixed sentence would be false.
4. **A rule stands above "When" in the Undeploy dialog**, as in the Deploy dialog (3.1). The wireframe of 7 shows none.

## Decisions for the orchestrator (UX.md is silent)

- Change of an undeploy starts with the release box as the request has it. A new undeploy always starts unticked.
- The toast of a changed undeploy has no "It is released when it is deleted.": section 4 gives its exact words without it. The row says it when scheduled.
- The Undeploy dialog does not mention an offered transfer; section 3.1 asks for that line in the Deploy dialog only. The Transfer dialog does say it.
- An undeploy has no answers. If reading its request fails, the details show the API's message with Retry in place of "Could not load the answers."
- "Was due" of an overdue request made for now shows when it became due.
- "Requested" and the admin's reason come from the request's own route, so they appear a moment after the rest.
- If Change's earlier answers cannot be loaded, the form opens as new with the Deploy dialog's banner, at the old time.
- Dismissing a dialog that came from the details goes to the page when the setup no longer shows a request.
- No "nothing was requested" text on closing Change or Undeploy after a lost answer.
- When a second list error would say the same as "Could not check ...", only the latter shows.

## For task 19: texts and roles

- Row: buttons "Deploy lab-03", "Undeploy lab-03", "Transfer", "Release"; the status text is a button whose name ends in "Deployment details for lab-03".
- Dialogs by name: "Details: lab-03", "Change deployment of lab-03", "Cancel the deployment of lab-03?", "Undeploy lab-03", "Change undeploy of lab-03", "Release lab-03?", "Transfer lab-03".
- Details: headings (level 3) "Price", "Deployment"; footer buttons "Change", "Cancel deployment", "Cancel undeploy", "Deploy again", "Undeploy again", "Close" (the x is also named "Close").
- Undeploy: radios "Now", "At a set time"; checkbox "Release lab-03 when it is deleted"; "Undeploy now", "Schedule undeploy". Change: "Save and schedule", "Save and deploy now", "Save and undeploy now".
- Release question: "Release", "Keep it"; "Automation is deploying lab-03 now, and may still finish after you release it."
- Toasts: "Undeploy requested for lab-03. It is released when it is deleted.", "Changed. Deployment requested for lab-03.", "Cancelled the deployment of lab-03.",
  "Released lab-03. Its request was closed. Automation may still finish it."

## Confidence and gaps

- High for Release, the wording and the outcomes (tests; the main path also in the browser). No screen reader, no Linux or Windows browser.
- Seen in tests only: refusals of Change and Undeploy, "You no longer hold ...", the wait while the list is read, and the page of a user without the feature (task 17 looked at that in a browser).
- After a failed check the focus is lost, because Release was disabled while the list was read. The error is announced (`role="alert"`). A failed release does the same today.
- The release toast goes by the request as it was read when the question was asked. If the deploy ends while the question is open, "Automation may still finish it." is out of date.
- `BRAND-1`, which failed once for task 17, did not fail here.
- `internal/api/deployment_walk_test.go` was in the tree as an untracked file of another task; the Go count includes it.
