# Task 20: independent verification of the whole feature (automated deployment requests)

Date: 2026-12-30, 22:20 to 23:55 PST. Tree: branch `feat/deployment-requests`, HEAD `521e1ce` plus the
uncommitted work of tasks 15b to 19. I changed nothing in the repository (proof at the end).

## Verdict: **pass**, with DEP-26 (the documents) not verified because it is not built yet

- 29 of the 30 requirements are **met**: DEP-1 to DEP-25 and DEP-27 to DEP-30.
- **DEP-26 (the documents) is not verified, because it is not built yet.** The plan puts it after this task
  (tasks 21 to 23). `docs/integrating.md`, `docs/extending.md`, `docs/deploying.md` and `README.md` do not
  mention the feature today. I count it "not verified", not "not met", because the plan builds it after this
  task. Read to the letter with DEP-26 as "not met", the brief's rule would make this a fail until tasks 21 to
  23 pass; that is the orchestrator's call. The feature is not complete until they do.
- No blocking finding. 12 findings, all about tests, tooling, wording or housekeeping. Finding 1 needs
  action before the next commit.
- No product defect found in 42 scripted browser sessions by hand (56 screenshots), 12 deliberate breaks of the
  server, 3 of the UI and 1 of the whole stack.

## Requirement by requirement

Short names: `api/` is `internal/api/`, `dep/` is `internal/deployments/`, `store/` is `internal/store/`,
`coll/` is `internal/collector/`, `form/` is `internal/deployform/`, `ui/` is `ui/src/pages/setups/`. "Walk" is
my hand walk in a browser on a server built from this tree (section "Hand walk"). Every named test passed in
my own uncached runs. "Break" names the test that went red when I broke the rule (section "Deliberate breaks").

| Id | Verdict | Evidence | What I ran or saw | Break that went red |
| --- | --- | --- | --- | --- |
| DEP-1 | met | `dep/availability.go:58`; `api/deployment_access_test.go:100`, `:235`, `:287`; `api/automation_test.go:53` | Walk: off shows nothing new to a developer, a manager or an admin's Setups page, and `/admin/automation` is "Page not found" for non-admins. Off with a request open: its holder keeps the status lines and Cancel only. Receiver removed: warning on the admin page, a WARN line at start, nobody has the feature. Form and submit routes answer 409 `not_configured`. | Off no longer withholds the feature: `TestDEP1_OffAfterInstallAndEveryRequestRouteAnswersNotConfigured` and 4 more. UI: offer in the Acquire dialog for everyone: `DEP-1 no automation field, no new action`. |
| DEP-2 | met | `api/deployment_form_test.go:48`, `:64`, `:131`; `api/deployment_requests_test.go:717`; `form/validate_test.go:49` | Walk: every field type added, edited, moved, deleted in the editor; refusals name the field; preview; a save made meanwhile by another admin is refused with the banner; a request made before a label was renamed and a field deleted still shows its old labels. | (not asked) |
| DEP-3 | met | `form/answers_test.go:59`; `hooks/webhook/deployment_test.go:81` | Walk: preset and "A specific value"; the text box shows only then; the resolved value "12.0.4-207 (12)" in the details. | (not asked) |
| DEP-4 | met | `form/answers_test.go:83`, `:101`; `form/validate_test.go:116` | Walk: Replicas and Region appear and disappear with Channel; the other answers stay; deleting Channel is refused while they depend on it. | (not asked) |
| DEP-5 | met | `form/answers.go:166` (what is kept); `dep/redact.go`; `api/deployment_secret_test.go:95`, `:256`; `dep/deployments_test.go:93`; `hooks/webhook/deployment_test.go:233` | Section "Secrets": five secrets typed in the browser (Deploy, Change, test request, split mode) and by API: 0 hits, in plain, reversed and base64 form, in 36 tables, the raw database files, 3223 log lines, 304 GET responses, the other hook's 103 deliveries, browser storage and addresses. Masked until "Show". A required secret is refused, naming the field. | Answers stored with the secret: `TestDEP5_SecretValueAppearsNowhere` and 4 more. Answers logged: the same test, `TestDEP25_WholePathWithAScriptedService`, and step D14 of the browser scenario. |
| DEP-6 | met | `dep/requests.go:324` (checkHold), `:380`; `api/deployment_requests_test.go:273`, `:326`, `:360` | Walk: Deploy and Undeploy only on the holder's own row. By API: another developer gets 403 `not_holder` on submit and 404 on a read; neither action is offered between a success and the next poll (flags read before and after each poll). | Holder check off: `TestDEP6_OnlyTheHolderCanAsk`, `TestDEP18_UndeployOnlyOnTheCallersDeployedHold`. |
| DEP-7 | met | `api/deployment_access_test.go:441`, `:549`; `ui/release.test.tsx` | Walk: a hold with no request reads as today for everyone; the one exception (badge "Acquired" for the holder who has the feature) on Setups and My usage. `automation_available` absent while off and for a non-tester. | (not asked) |
| DEP-8 | met | `ui/AcquireDialog.tsx:18`; `ui/deployments.test.tsx` (describe DEP-8) | Walk: the sentence and both buttons only with the feature; plain Acquire as today (one POST, no form); Acquire and deploy acquires first, then the form with "You now hold lab-01"; closing gives "You still hold lab-01. No deployment was requested."; when someone else took the setup first: "This setup is already held.", no form. | (not asked; the Acquire-dialog break is under DEP-1) |
| DEP-9 | met | `api/deployment_requests_test.go:406`, `:434` | Walk: "Date and time (PST)", PDT for a July date; "Choose a time in the future." at the field; button says Deploy now or Schedule deployment; `run_at` sent in UTC; time on the row and in the details. | (not asked) |
| DEP-10 | met | `dep/requests.go:157`; `api/deployment_requests_test.go:446`, `:501`, `:521`; `api/deployment_status_test.go:371` | Walk: own check first; accepted reads starting or scheduled; refusal with messages at their fields, answers kept; HTTP 502 gives "Automation is unavailable ... deploy lab-01 yourself". By API: a service that accepts after 35 s: 409 at 30.0 s, nothing stored, id 39 never used again, its later report answered 404. | A refused request stored anyway: `TestDEP10_RefusalStoresNothingAndCarriesFieldMessages` and 4 more. |
| DEP-11 | met | `dep/requests.go:348`; `store/deployments_test.go:68`; `api/deployment_requests_test.go:563` | Walk: no Deploy or Undeploy while a request is open; offered again after it ends. By API: 409 `request_open`. | Open-request check off: `TestDEP11_OneOpenRequestPerHold` and 2 more. |
| DEP-12 | met | `dep/requests.go:458`; `api/deployment_change_test.go:51`, `:98`, `:264`, `:306`; `api/deployment_status_test.go:398` | Walk: Change (secrets typed again, refused and unavailable leave it "unchanged", accepted), Cancel, neither while in progress, holder cancels an overdue one, admin Cancel and Close with a reason; audit rows carry who, the phase before and after and the reason. | (not asked) |
| DEP-13 | met | `dep/schedule.go:15`, `:21`; `dep/schedule_test.go:102`, `:177`; `internal/app/schedule_test.go:18` | Walk: after the clock moved to the set time the due event arrived 0.46 s later, signed; a request whose time passed while the server was stopped was due 4 ms after "http listening"; overdue on the row, in the details and in the admin's list. Finding 6 on the margin. | The loop waits 30 s: `TestDEP13_ScheduledRequestBecomesDueAtItsTime`, `TestDEP25_...`. |
| DEP-14 | met | `coll/collector.go:744` (confirmation); `api/deployment_status_test.go:67`; `api/deployment_access_test.go:680`, `:843`; `coll/deployment_test.go:405` | Walk: phase, message and last update on the row and in the details; nothing under the badge after a poll agreed with a success, of a deploy and of an undeploy; the details keep the message; other users, the holder's manager and an SSO admin see "Acquired · deploying" and nothing else on the Setups page. | The poll confirms without looking: `TestDEP14_TheFirstPollThatAgreesConfirmsASuccess` and 3 more. |
| DEP-15 | met | `api/deployment_status_test.go:189` | Walk: resolved value beside the preset; failure reason in red on the row and whole in the details; "You still hold lab-07. Deploy again, or release it on the Setups page."; "Deploy again". | (not asked) |
| DEP-16 | met | `api/deployment_list_test.go:37`, `:93`, `:283` | Walk: the admin's Requests table with 19 rows, Overdue amber and Failed red on top, filter; answer 17 reproduced (a failure, then a scheduled request, then a change: the list shows the open one and the failure, not the replaced one). | (not asked) |
| DEP-17 | met | `dep/status.go:112` (a report changes the request only); `api/deployment_status_test.go:462`; `coll/deployment_test.go:507`, `:585` | Walk: a reported success did not mark the hold deployed or start charging; the poll that saw the setup did. No text ties a status to a charge. | A reported success marks the hold deployed: `TestDEP17_AReportedStatusChangesNoCharge` and 1 more. |
| DEP-18 | met | `api/deployment_requests_test.go:738` | Walk: Undeploy only on a deployed setup the viewer holds, now and at a set time, with Change, Cancel and status as for a deploy; a failed undeploy leaves the hold ("Nothing was released. You still hold lab-03."). By API: a past time, a refusal and a service that is down are each refused for an undeploy and store nothing. | (see DEP-6) |
| DEP-19 | met | `coll/collector.go:765` (release); `store/deployments.go:586` (prune); `coll/deployment_test.go:208`, `:332`, `:374`; `store/deployments_test.go:602`; `ui/useRelease.tsx:63`; `ui/release.test.tsx` | Walk: the option unticked with both sentences; ticked: released by the poll that no longer saw the setup, `hold.released` sent, row Free; unticked: "Acquired" with Deploy; Release asks first while a deploy is starting, overdue or in progress, on both pages, and in no other state; with no request shown it sends the release with no read first. The daily prune on the running server with the clock 100 days on: every one of 35 rows kept or removed as the rule says. | No release after the undeploy: `TestDEP19_ReleaseWhenDeletedReleasesAtThePollThatNoLongerSeesTheSetup`. Prune exception removed: `TestDEP19_PruneKeepsTheLatestRequestOfAnActiveHold`. UI reads first on every hold: `DEP-19 release with no request shown reads nothing first` (8 cases). |
| DEP-20 | met | `internal/holds/holds.go:175`; `internal/holds/deployment_test.go:150`, `:263`; `api/deployment_holds_test.go:69` | Walk: release with a scheduled request (toast "Released lab-06. Its request was cancelled."); transfer accepted (request cancelled, the recipient sees nothing of it); the Transfer sentence on both pages. Over HTTP: an admin's force release and a service account's release each end the request and tell the receiver before `hold.released`. | A hold's end no longer ends its request: `TestDEP20_ARequestEndsWithItsHold`, `TestDEP20_RacingEndsOfAHoldEndItsRequestOnce` and 4 more. |
| DEP-21 | met | `hooks/webhook/deployment_test.go:81`, `:127`, `:281`; `internal/app/receiver_test.go:43` | Walk: the receiver got a signed submit with user, setup, hold, the request and the secret; the due and cancelled events without the secret; a second, plain hook got the events and never a submit. | (not asked) |
| DEP-22 | met | `api/deployment_status_test.go:227`, `:274` | Walk: the read lists due requests with `overdue` and `overdue_after_seconds`; step D13 of the browser scenario (the service misses the event and finds the request by reading). | (not asked) |
| DEP-23 | met | `api/deployment_list_test.go:163` (the 14 new routes, every principal, every mode); `api/deployment_status_test.go:327` | Walk: 8 principals against 9 routes over HTTP, each answer as the design's table says; the two scopes in the service account dialog. | (covered by the DEP-1 and DEP-27 breaks, which turned this test red) |
| DEP-24 | met | `api/upgrade_v190_compat_test.go:180` (361 recorded responses), `:221` | Section "Upgrade with the real image": 30 of 30 statuses as recorded; 23 of 30 answers byte-identical to the released image's, the rest clock and session values; no field added or removed; mode off with no settings row. Events are not compared with v1.9.0 (none were recorded). | (DEP-30's break turned `TestDEP24_V190ResponsesAreUnchangedWhileOff` red) |
| DEP-25 | met | `api/deployment_walk_test.go:419`; `e2e/browser/tests/integration.spec.ts:1699` (D1) to D14 | My run of `e2e/run.sh integration`: 36 steps, D1 to D14 among them, all ok. Findings 3 to 5 on what the browser steps do not assert. | Answers logged: step D14 red (below). The Go walk went red in 6 of the 12 server breaks. |
| DEP-26 | **not verified: not built** | plan rows 21 to 23, "pending" | `grep` for the feature in the four documents: 0 lines each. `docs/decisions.md` has D124 to D149. | - |
| DEP-27 | met | `dep/availability.go:76`; `api/deployment_access_test.go:319`, `:407`; `api/automation_test.go:147` | Walk: in testing only the tester has the feature (most of the walk was done as a tester in testing: deploy now and later, change, cancel, undeploy with release); each tester refusal in its own words; one confirmed step to On; confirmations on leaving On. | Every developer has it in testing: `TestDEP27_NonTesterGetsExactlyWhatOffGives` and 7 more. |
| DEP-28 | met | `api/test_request_test.go:95`, `:163`, `:233`, `:423` | Walk: test request from the Automation page and the editor, by the local admin who holds nothing: accepted, refused with field messages, refused in general, HTTP 502, and the form's own check; one call row and one audit row each, no request stored. | (not asked) |
| DEP-29 | met | `api/automation_test.go:197`, `:280` | Walk: checklist with advice for each missing item, the account that holds both scopes by name, the last test, the latest calls, "Testers' requests so far: 3 completed, 1 failed." from real requests. | (not asked) |
| DEP-30 | met | `internal/store/migrations/0012_deployment_requests.sql`; `internal/app/upgrade_v190_test.go:170`, `:329`; `store/migrate0012_test.go:78`, `:156`, `:198`; `form/format_test.go:31`, `:101` | Section "Upgrade with the real image": schema 12 once, 0 of 306 `sqlite_master` lines changed, no stored row changed but by my own sign-in, second and third start apply nothing. `docs/deploying.md:661-664` has the backup and the refusal of a newer database. | Migration rewrites one settings row: `TestDEP30_V190DatabaseUpgradesAtStartAndKeepsEveryRow`, `TestDEP30_Migration0012OnlyAdds` and 7 more. |

## Findings

None is blocking. "Fix" says what I would do; I changed nothing.

1. **Housekeeping, act before the next commit.** Three untracked files of task 19 hold the name of the owner's
   local instance, inside container and compose-project names: `tasks/19-browser-e2e/before.txt` (3 lines),
   `after.txt` (4 lines) and `PROGRESS.md` (1 line). No tracked file and nothing outside `.orchestrator/` holds it.
   The repository tracks only `BRIEF.md` and `RESULT.md` of a task folder, so by habit these would stay out, but
   nothing stops a `git add` of the folder. Fix: delete the two lists and reword the one line. (Older jobs' folders
   have the same in untracked lists of containers; not this job's.)
2. **Test gap (UI).** No UI unit test pins that Deploy is shown from the server's `can_deploy`. I made the row
   work it out from the page's own state (shown when not deployed and no open request): all 432 tests of the
   Setups and My usage pages passed. The cases that differ are a success not yet confirmed by a poll, and a
   deployed state not yet known. The server refuses the request in both, and step D9 of the browser scenario
   looks at the buttons after a success, so the product is right today; a later change could break it unseen by
   the unit tests. Fix: one fixture with `can_deploy: false`, no open request, not deployed.
3. **Test tooling.** `E2E_STEPS`, added by task 19, makes `e2e/run.sh integration` run I0 to I2 and only the
   matching steps, and exit 0. `run.sh` neither prints nor clears it, and nothing checks that every step ran. A
   shell that still has it exported gives a green run of a subset. Fix: `run.sh` prints it in its last line and
   `steps.json`, or the run ends non-zero unless a second variable says a part run is meant. The 60-minute
   limit only gives a slow run time to end; it hides nothing (my full run took 29.0 minutes).
4. **Test wording (browser).** Step D1 records "neither developer has a Deploy or Undeploy button", but the row
   buttons are only collected into a string that step D4 compares for the second developer
   (`e2e/browser/tests/integration.spec.ts:1613-1616`, `:1710`). What D1 does assert: no `automation` in the
   list, the Acquire dialog's exact buttons and text, and 409 from the two routes. Fix: assert the button texts.
5. **Coverage (browser).** DEP-8's second and fifth criteria (plain Acquire with the feature available; a
   failed acquire shows no form) are not in the browser scenario. Both are in the UI unit tests and I saw both
   by hand. Also not in the browser scenario, as task 19 said: split mode, Change, Cancel, a failure, overdue,
   Transfer, and Release's "Release" answer. I covered each by hand (below), split mode included.
6. **No margin on "within 10 seconds".** The loop waits exactly 10 seconds less the time of its own pass
   (`internal/deployments/schedule.go:15`, `:33`), so the worst case is 10 seconds plus the milliseconds of a
   pass and of the delivery. The browser step allows "< 11". I measured 0.46 s and 0.004 s. Fix, if the owner
   wants the letter of DEP-13: look every 5 seconds.
7. **Flaky start tests, older than this job, and one new test with the same pattern.**
   `TestUPG4_ApplicationStartsOnV161DatabaseMigratesAndRestartsClean` failed with `database is locked (5)
   (SQLITE_BUSY)` in 3 of 1350 runs on this tree and in 1 of 1350 on a copy of `main`, six processes at once.
   Every failure is the test's own read-only read just after the server stopped (lines 136 and 196; 195 on
   `main`), which has no busy timeout. So it is not this job's doing; whether this job made it more likely I
   cannot say from these numbers. The new `TestDEP30_V190DatabaseUpgradesAtStartAndKeepsEveryRow` reads the same
   way and failed the same way once in six runs of its package (`internal/app/upgrade_v190_test.go:200`). The
   owner has not decided on a busy timeout for these helpers (`OWNER-ANSWERS-UX.md`, third round).
8. **UI tests fail by time-out under load.** One at a time the 895 pass. Eight runs of the whole suite, four at
   once, while images were building: 6 runs had 1 to 6 failures, all the 5-second test limit or the 1-second
   `findBy` limit, in old files and in this job's alike. `BRAND-1` itself did not fail in those runs; its file is
   not touched by this job, and it is the first test of its file, which is where these time-outs fall.
9. **The UX document is behind D147.** `tasks/02-ux-design/UX.md` 9.3, 9.6 and 10.6 still show a refusal's text
   in the checklist and the latest calls ("Refused ... Automation: {message}"). The product shows "Refused"
   only, as the owner decided. Fix: amend the three lines.
10. **Weak spots in tests that I closed by hand, not defects.** An admin's Close is audited but the test only
    counts the row (I read the rows: actor, phase before and after, reason). An admin's force release and a
    service account's release with a request present are tested at the holds service only (I did both over HTTP).
    Past time, refusal and a service that is down are never sent for an undeploy (I sent all three). The secrets
    search in the unit tests does not use the real wiring with a second hook (mine did).
    Still open: events are not compared with v1.9.0; a weight reported for an undeployed setup that has a
    request is not pinned; "a newer database is refused" rests on the older store test.

11. **Wording, owner's call.** The admin's request table shows the service's message with no "Automation:"
    before it. `UX.md` line 102 gives that rule for tables; section 9.5 and its wireframe show none. See the
    table below.
12. **Sample-like value.** `api/openapi.yaml:4589` and `ui/src/pages/setups/details.test.tsx:105` use
    `5.0.4-207` as an example build, the shape of a value in the owner's sample form. Not in core, and the
    requirements document itself carries the sample. A neutral value such as `1.2.3` would end the question.

## Known departures from the UX document, each judged

| Departure | Judgement |
| --- | --- |
| Request table Time column 256 px, not 232 | Acceptable. The six columns come to 1110 of 1152 px at a 1280 px window; nothing scrolls sideways. |
| No "Automation:" before the message in the admin's request table | Owner's call, small. UX.md line 102 gives the rule for tables. The risk is an admin reading the service's words as Hourglass's. One word to add, or one line of UX.md to change. |
| Preview omits "You keep holding ..." | Acceptable. The preview has no setup to name. |
| Singular forms for a count of one ("the 1 tester") | Acceptable. Correct English. |
| "Deploy again, or release it ..." left out when Deploy is not offered | Acceptable, and right by the clutter rule: no advice to do what the page does not offer. |
| Release says "Could not check lab-02, so nothing was released. Try again." when a label selector no longer matches the setup | Acceptable. Nothing is released, which is the safe side. "Try again" cannot work until the filter is cleared; the case needs the setup's labels to change while the page is open. |
| A Change refused with `conflict` shows the API's own reason | Acceptable. I saw "The scheduled request has already started. Your change was not made." |
| A rule above "When" in the Undeploy dialog | Acceptable. Cosmetic. |
| No "No deployment was requested." toast after a lost answer | Right. After "Cannot reach the server. Your request may have been sent." that toast could be false. |

## Hand walk

Server: `hourglassd-e2e` built from this tree, scratch database, on `127.0.0.1:18580` (clock control on
`127.0.0.1:18591`), with a scripted service of mine on `127.0.0.1:18581` behind two webhook hooks: the receiver,
and a plain one that gets every event. Browser: headless Chromium of the e2e suite on macOS, 1280 x 900, zone
America/Los_Angeles, one session per person, seeded in the database as verifier 15 did. People: a tester, a
developer who is not one, a second and third developer, a manager who is not an admin, an SSO admin who is a
developer, the local admin. 42 scripted sessions, 56 screenshots, all in scratch.

Seen, and matching `UX.md` word for word unless a row above says otherwise:

- **Feature off**: Setups and My usage as today for every role; no nav entry and "Page not found" for non-admins.
- **Admin**: the Automation page on first visit; all three settings with each confirmation ("Turn on automated
  deployment for everyone?" with "No test request has been accepted yet.", "Go back to testing?", "Turn off
  automated deployment?"); the checklist in every state; testers with each of five refusals; the Requests table,
  its order, filter, Cancel and Close dialogs; latest calls; a 60-second refresh that keeps the radio, the
  filter and the email box; failure of one read and of the page; the editor in every state named in UX 10;
  the test request with every outcome; a form with no fields.
- **Tester and developer with the feature**: the Acquire dialog both ways; the Deploy dialog with every
  validation, every submit outcome, a lost answer, a form changed under it (`form_changed`), a form that does
  not load; rows R1 to R8; the details in every phase; Change (also after the request became due); Cancel (also
  overdue); Undeploy with and without release, failed, confirmed; Release in every state on both pages; Transfer
  offered, pending, accepted; what a refresh announces ("lab-03: undeploy failed.").
- **Developer who is not a tester, manager, SSO admin on Setups**: "Acquired · deploying", no status line, no
  new button, the details with the four sections of today.
- **A holder who lost the feature with a request open**: status lines, "This request can no longer be changed.
  It still runs at its time.", Cancel, and nothing else new.
- **Clutter rule**: I found no action shown to someone it cannot apply to. The Acquire buttons disappear at the
  hold limit, as today.
- **Split mode**: the API with `HOURGLASS_UI_SERVE=false` and `hourglass-ui` from this tree on
  `127.0.0.1:18583`: a submit whose answer took 8 seconds, details, Change, Cancel, refused, down, accepted,
  failed, Transfer, and the 30-second limit (409 after 30.0 s through the UI server).
- **Narrow and keyboard**: the Deploy dialog at 420 px (388 px wide, no sideways scroll); Tab stays inside the
  dialog and follows the visual order; Enter in a field does not submit; Escape closes the Release question
  and releases nothing; focus on opening was on the first field (Deploy) and on Cancel (the setting's
  confirmation). I did not check where focus lands after every close (see "Not verified").
- **A 32-character setup name** at 1280 px: cut with the full name in a title, no sideways scroll, action column
  352 px with three buttons.

The owner's 19 answers (`OWNER-ANSWERS-UX.md`), each seen in the running product: 1 (wider columns, the status
text opens the details), 2 and 11 (Release asks while starting, overdue, in progress), 3 (`automation_available`
on `/me/holds`, absent while off), 4 (the holder reads "By an admin:" and the admin's reason, on the row and in
the details), 5 (no Required on a secret; the server answers 400 naming the field), 6, 10 and 12 (nothing under
the badge after a confirmed deploy or undeploy; `confirmed: true`), 7 (Show and Hide), 8 (a save refused with
409 after another admin's save; "HTTP 502" among the latest calls), 9 (the prune, on the running server), 13 and
15 (one read of the page's own list before a release only when a request was shown; else the POST is the first
call), 14 (a holder without the feature sees nothing of an ended request), 16 (Deployed above "Deploy failed"
after deploying by hand), 17 (lab-04: failure, scheduled, changed: the list shows the open request and the
failure), 18 (refusals whose text held a secret plain, reversed and in base64: the call rows keep no text at
all, and no stored row holds any of the three forms), 19 (6 test requests, 6 audit rows, each only `{"outcome":
...}` with a reason for a failed delivery).

The five assertions task 15b edited: `TestDEP5_ReceiverEchoIsRedacted` (two places), `TestCallLogsEveryAttempt`,
`TestDEP5_NothingTheServiceRepeatsLeavesTheCallPath/a_refusal`, `TestDEP28_TestRequestStoresNothingAndNeedsNoHold`.
Each now asserts what D147 or D148 decided and nothing weaker: the holder's redacted text is still compared, the
stored text must be empty, and the audit entry is compared whole while every other table must be unchanged.

## Secrets end to end

Typed in the browser: one secret in the Deploy dialog (sent accepted, refused, to a service that was down, and
to one that repeated it back plain, reversed and in base64), one in Change, one in the test request, one in
split mode; one more by API. Searched for each in plain, reversed and base64 form, twice (22:50 and 23:41):

| Place | Result |
| --- | --- |
| Every row of all 36 tables | 0 hits |
| Raw bytes of the database file, `-wal` and `-shm` | 0 hits |
| The server's log, 3223 lines (56 "deployment call" lines) and the UI server's log | 0 hits |
| 304 GET responses over all 36 GET routes, as holder, SSO admin, local admin and service | 0 hits |
| Audit log and call log (in the tables and the responses above) | 0 hits |
| The plain hook's 103 deliveries | 0 hits |
| Browser: localStorage, sessionStorage, cookies, IndexedDB, caches, page address, request addresses, console | empty or 0 hits |
| The receiver (the service's own copy, excepted by the brief) | each secret arrived, in `deployment_request.submit` only |

The page's HTML holds the value while the dialog is open, as any form does, and not after it closes. When the
service repeats a secret plain, the admin and the holder see `[redacted]`; reversed or in base64 they see what
the service sent, in the answer only (D147).

## Upgrade with the real image

Image `hourglass:dev`, id `197ca77fe02b`, loaded from this tree by my e2e run before any break. Database: a
copy of `testdata/upgrade-v1.9.0/hourglass.sqlite3`, configuration from its README, ports `127.0.0.1:18690` and
`18691`, containers `v20-upg-*`, all removed.

- First start: schema 12, one new `schema_migrations` row, 0 of 306 `sqlite_master` lines of v1.9.0 removed or
  changed (5 tables and 2 indexes added), `integrity_check` ok, 0 foreign-key violations.
- Rows of v1.9.0 changed: only the local admin's last sign-in and two tokens' `last_used_at`, by my own replay.
  Rows added: the migration, `seed_state`, one collector run, my sessions. No `automated_deployment` row; the
  mode reads off; `GET /deployment-form` answers 409 `not_configured`.
- Second and third start: `schema_migrations` and `sqlite_master` identical, no migration line in the log.
- The 30 recorded reads that need no SSO session: 30 statuses as recorded. Against the released
  `ghcr.io/panset/hourglass:v1.9.0` started at the same minute on a fresh copy: 23 of 30 answers byte-identical
  (status, body, content type, cache-control); the other 7 differ only in `csrf_token`, `last_login_at`,
  `last_used_at`, `server_time` and poll values. No field added or removed.
- Not repeated here: the failed-migration and newer-database runs of verification 06 (their tests are among the
  133 and went red in my DEP-30 break).

## Searches of the tree

- **The one name in the owner's notes**: finding 1. Searched without writing it (taken from the notes' file name
  at run time). 0 tracked files, 0 files outside `.orchestrator/`.
- **The word the brief bans for the deployment service** (step 7; the product says "automation"): in no file a
  user or an integrator reads (0 files outside `.orchestrator/`). It appears in
  orchestration briefs, which state the rule, and in two verifiers' reports quoting it.
- **The sample form in core**: no field name of the owner's sample form in any spelling, and none of its values
  (release numbers, sizes, the preset's wording), in `internal/`, `pkg/hourglass/` or `pkg/hourglasstest/`.
  Outside core, `api/openapi.yaml:4589` and one UI test use `5.0.4-207` as an example build; the requirements
  document in `docs/` carries the sample itself, so this is not a leak, only a value that could be neutral.

## Existing tests edited

`git diff --stat main` over `*_test.go`, `*.test.tsx`, `*.test.ts`: 44 files, 9370 lines added, 40 removed.
Every changed assertion in a test that existed on `main` is on a list:

- Design, Compatibility: `internal/api/router_test.go` (61 to 75 routes), `internal/app/upgrade_v161_test.go`
  and `upgrade_v110_test.go` (schema version, counts of migrations, lists of new tables),
  `internal/store/store_test.go`, `pkg/hourglass/hourglass_test.go` (the event table),
  `internal/api/service_accounts_test.go` (`svcDesignRoutes`), `ui/.../admin-service-accounts.test.tsx` (5 to 7
  scopes).
- D139: `internal/store/migrate0009_test.go` (two counts). D145: `manager_roles_test.go` (one more exempt
  prefix), `weights_report_test.go` (two scopes appended), `contract_test.go` (`callBearer`, no assertion).
  D149: `ui/src/shell/manager-shell.test.tsx` (the nav lists).
- Changed with no assertion changed, on no list: `internal/api/perf_scale_test.go` (seeds a request, one more
  path), `testenv_test.go` (helper), `permissions_test.go`, `pkg/hourglasstest/hourglasstest_test.go`,
  `tools/ci_test.go` (additions only), `e2e/browser/tests/integration.spec.ts` (a "skip" status and
  `E2E_STEPS`; the last assertion still fails the run on any failed step).
- I found no changed assertion that the lists do not name. No existing test of the Setups or My usage page
  was edited, though both pages changed.

## Deliberate breaks

One at a time. Each file was copied to scratch first, edited, the tests run, the copy put back with `cp` and
compared with `cmp`; after every batch the checksum of `git diff HEAD` outside `.orchestrator/` equalled the one
taken at the start. No git command that writes was run. "+ n" counts further tests that went red.

| Rule broken (file) | Tests that went red |
| --- | --- |
| DEP-1: Off no longer withholds the feature (`dep/availability.go`) | `TestDEP1_OffAfterInstallAndEveryRequestRouteAnswersNotConfigured` + 4 (DEP-23, DEP-25, DEP-27, DEP-7 tests) |
| DEP-27: every developer has it in testing (`dep/availability.go`) | `TestDEP27_NonTesterGetsExactlyWhatOffGives` + 7 |
| DEP-5: the kept answers include the secret (`dep/requests.go`) | `TestDEP5_SecretValueAppearsNowhere` + 4 |
| DEP-6: holder check off (`dep/requests.go`) | `TestDEP6_OnlyTheHolderCanAsk`, `TestDEP18_UndeployOnlyOnTheCallersDeployedHold` + 1 |
| DEP-10: a refused request is stored (`dep/requests.go`) | `TestDEP10_RefusalStoresNothingAndCarriesFieldMessages` + 4 |
| DEP-11: open-request check off (`dep/requests.go`) | `TestDEP11_OneOpenRequestPerHold` + 2 |
| DEP-13: the loop waits three times as long (`dep/schedule.go`) | `TestDEP13_ScheduledRequestBecomesDueAtItsTime`, `TestDEP25_WholePathWithAScriptedService` |
| DEP-14: the poll confirms a success without looking (`coll/collector.go`) | `TestDEP14_TheFirstPollThatAgreesConfirmsASuccess` + 3 |
| DEP-17: a reported success marks the hold deployed (`dep/status.go`) | `TestDEP17_AReportedStatusChangesNoCharge` + 1 |
| DEP-19: no release after the undeploy (`coll/collector.go`) | `TestDEP19_ReleaseWhenDeletedReleasesAtThePollThatNoLongerSeesTheSetup` + 2 |
| DEP-19: the prune's exception removed (`store/deployments.go`) | `TestDEP19_PruneKeepsTheLatestRequestOfAnActiveHold` (store and collector), `TestDEP19_LatestIsByTimeOfStoringThenID` |
| DEP-20: a hold's end no longer ends its request (`internal/holds/holds.go`) | `TestDEP20_ARequestEndsWithItsHold`, `TestDEP20_RacingEndsOfAHoldEndItsRequestOnce` + 4 |
| DEP-30: migration 0012 rewrites one settings row | `TestDEP30_V190DatabaseUpgradesAtStartAndKeepsEveryRow`, `TestDEP30_Migration0012OnlyAdds`, `TestDEP24_V190ResponsesAreUnchangedWhileOff` + 6 `TestUPG4` tests |
| UI: Release reads first on every hold (`ui/useRelease.tsx:63`) | the 8 cases of `DEP-19 release with no request shown reads nothing first` (Setups and My usage) and the older `HOLD-2 Release posts to the hold with the CSRF header and refetches` |
| UI: the Acquire dialog offers the feature to everyone (`ui/AcquireDialog.tsx`) | `DEP-1 no automation field, no new action` |
| UI: Deploy worked out from the page's state, not from `can_deploy` (`ui/index.tsx`) | **none**: 432 of 432 passed. Finding 2. |
| Whole stack: the server logs the submitted answers (`dep/requests.go`, 3 lines) | Go: `TestDEP5_SecretValueAppearsNowhere`, `TestDEP25_WholePathWithAScriptedService`. Browser scenario with `E2E_STEPS='^D'`, images built from the broken tree: 17 steps, 16 ok, **D14 FAIL** ("places that hold the installer password of the first deployment, or half of it": "the server: its log"), exit 1 after 658 s. |

After the last one the file was put back (`cmp` equal), the images were loaded again from the restored tree
(`hourglass:dev` has the id it had before any break, `197ca77fe02b`), and every Bazel test was run uncached.

## Counts of every suite (my own runs, this tree)

| Suite | Result |
| --- | --- |
| `./ci.sh` | exit 0. 43 test targets pass, **all 43 from the cache** ("Executed 0 out of 43"). Gazelle, build, genericity check (284 files) and licence check ok. Because all were cached I ran the next three. |
| `go test -count=1 ./...` | exit 0. 1020 tests pass (133 named `TestDEP...`), 2526 subtests, 0 fail, 0 skipped; 38 packages ok, 5 have no tests. |
| `bazel test //ui:test //ui:typecheck //ui:api_schema_drift_test --cache_test_results=no` | exit 0. 895 UI tests in 38 files pass. |
| `bazel test //... --cache_test_results=no`, after the last restore | exit 0. "Executed 43 out of 43 tests: 43 tests pass", none cached. This is the run that shows the tree passes after every break was undone. |
| `e2e/run.sh integration` (alternative ports, `E2E_STEPS` unset) | exit 0 after 1795 s. **36 steps: 36 ok, 0 FAIL, 0 skip** (I0 to I10, W1 to W6, U20, U22, S1 to S3, D1 to D14); 114 asserted lines; one Playwright test, 29.0 minutes. |
| `e2e/run.sh both` (alternative ports) | exit 0. Bundled: 28 steps ok in 1184 s. Split: 28 steps ok in 1186 s. **56 steps, 0 FAIL, 0 skip**; four Playwright tests (12.1 and 6.0 minutes in each mode). These steps do not touch the feature; they show the rest is as before with it off. |

Each long run was wrapped in `caffeinate -i`; none timed out.

## Flaky tests

- `TestUPG4_...RestartsClean`: finding 7. 3 failures in 1350 runs on this tree (and 2 in 150 earlier runs of the
  package); 1 failure in 1350 runs on a `git archive main` copy. Same message, same kind of line.
  Older than this job.
- `BRAND-1`: finding 8. Not reproduced by name; what reproduces is time-outs across the UI suite under load.
- `go test -count=6 ./internal/app` also fails `TestEXT2` and `TestEXT3` from the second repeat on (they
  register in process-wide registries). That is an effect of `-count` above 1, not of this job, and no suite
  runs so.

## The browser scenario of task 19

- **D1 to D14 against DEP-25**: every item of DEP-25's path has a step: off (D1), form (D2), test request (D3),
  testers and testing (D4), on (D5), acquire and deploy at a set time (D6), due within the bound and the service
  told (D7), in progress and the Release question (D8), deployed and the poll's confirmation (D9), undeploy with
  release (D10), refused (D11), unavailable (D12), the service finds a due request by reading (D13), no secret
  anywhere and nothing for the second developer (D14). The real webhook hook, the real server image and a real
  browser are used. It runs in bundled mode only.
- **DEP-8**: the offer in the Acquire dialog, its absence without the feature, and Acquire and deploy are in D1,
  D4 and D6; criteria 2 and 5 are not (finding 5).
- **What it lacks**, each seen in my hand walk: split mode, Change, Cancel, a failed deploy and undeploy,
  overdue, Transfer, Release answered "Release".
- **Its leak search works**: with the server logging the answers, D14 failed and named the server's log.
- **`E2E_STEPS`** and the **60-minute limit**: finding 3. Used as meant it is useful (my break run took 11
  minutes, not 30).
- D steps run last and the steps after a failed one are recorded as "skip"; the run still fails. Acceptable.

## The authors' decisions and departures, read after my own verdicts

All acceptable unless a finding says otherwise. Each line gives the decision in a few words and my view.

- **15b**: the five edited assertions (judged above). Its note that one start test failed once: finding 7
  answers what it left open (older than the job).
- **16** (admin): a `replaced` row would read "Cancelled" (cannot arrive since D146; harmless). Requests card
  shown while Off only with rows or an error (seen; right, an admin must be able to close an open request).
  After a failed refresh the last data stays under the error (seen). An email shared by two people is refused
  in the server's words (fine). The form's own refusal of a test request shows at the fields with no banner
  (seen; right, automation was not asked). A form changed under an open dialog keeps the answers that still fit
  (seen). A call ended by a shutdown reads as a time-out (not seen; fine). Focus after save and Apply (fine).
  Its five departures are in the table above; the zone formatter's place in `components/Time.tsx` is a matter
  of code layout.
- **17** (row and Deploy dialog): no toast after a lost answer (right). More phases announced on a refresh
  than UX 12.5's three examples (seen two; right). The banner's count includes the date and time (fine). The
  first notice stays until a request is sent (fine). The badge and widths for a holder who lost the feature
  with a request open (seen; follows DEP-1's fifth criterion). Its two departures were closed by 17b: the status
  text opens the details at "Deployment", and Undeploy opens its dialog (both seen).
- **17b** (details, Change, Undeploy, Release): Change of an undeploy starts with the release box as the
  request has it, a new undeploy unticked (seen the latter; DEP-19 asks for it). No "It is released when it is
  deleted." in the toast of a changed undeploy (the row says it). The Undeploy dialog does not mention an
  offered transfer (fine; the Transfer dialog does). "Was due" of a request made for now shows when it became
  due (seen). "Requested" and the admin's reason arrive a moment after the rest (fine). The
  rest are about failures of a read and where focus goes; none shows anything false. Release as built matches
  answers 2, 11, 13 and 15 (seen and broken, above).
- **18** (Go walk): the conformance fake over HTTP instead of the real webhook hook. Acceptable, because the
  browser scenario and my walk use the real hook. The second developer's access asserted from reads, not by
  a request of his: acceptable; my walk sent requests as a second developer when the setting was On.
- **19** (browser): the list of steps is the author's (judged above). The sample form's two untyped fields
  made required text (test data in `e2e/`, not core). The service repeats a password in D11 (good). D14 reads
  the log and the database files of the container the run started (good; it is what caught my break).

## Not verified

- **DEP-26**, the documents: not written yet.
- **A Linux or Windows browser, Firefox, Safari**: not seen by me or anyone. All browser work was Chromium on
  macOS. The zone names (PST, PDT) come from the browser and can differ elsewhere (for example "GMT-8").
- **A screen reader**: none run. What I checked instead: the status value has `role="status"`
  (`ui/DeploymentSection.tsx:102`), a refresh writes "lab-03: undeploy in progress." into a live region, dialogs
  have names, Tab stays in the dialog. Where focus lands after every close (UX 12.3) I checked in a few places only.
- **Events against v1.9.0**: no recorded events exist to compare with.
- **A real deployment service**: every service here was scripted, by the suite or by me.
- **A real identity provider in my walk**: sessions were seeded in the database. The e2e runs sign in through
  Keycloak.
- **The daily prune at its real hour and the 90 days in real time**: seen by moving the test build's clock.
- **Load**: nothing measured beyond the existing scale test, which passes with one request seeded.

## What I read that the brief asked me to leave for later

Before my verdicts I read nothing of tasks 16 to 19's reports on purpose. Two searches of the tree printed a
few lines of task 19's `PROGRESS.md` and `RESULT.md` by accident: a heading that names its deliberate breaks,
two notes that its first runs passed, and the line that holds the instance name (masked). I used none of it as
evidence.

## Proof that nothing else was touched

Taken at the start and again at the end (files `*.before.txt` and `*.after.txt` in scratch):

| What | Start and end |
| --- | --- |
| Listener on 8080 | identical: the owner's server, the same process id, `127.0.0.1:8080` |
| Listener on 8081 | identical: Docker's forward for the owner's identity-provider container, the same process id, `127.0.0.1:8081` |
| Containers (`docker ps -a`: id, name, image, running or not) | identical: 11, of which 3 running |
| Volumes, networks | identical: 20 and 8 |
| Images | identical ids, 45. The e2e runs load the `*:dev` images again from the tree, as every e2e run does; after the last restore they have the ids they had at the start. |
| `git status --porcelain` outside `.orchestrator/` | identical, 64 lines |
| sha256 of `git diff HEAD` outside `.orchestrator/` | identical: `056b9ffc104aaaba5a0559c73b646e72650d431a2e74991401a3ef8a2924fbc0` |
| sha256 of each of the 34 untracked files outside `.orchestrator/` | identical |
| HEAD, branch, stashes | `521e1ce`, `feat/deployment-requests`, none |

Inside `.orchestrator/` the only differences are this task's folder, and the folders of tasks 21 and 22,
which appeared while I worked and are not mine.

- I bound only `127.0.0.1`, on ports 18580, 18581, 18583, 18591, 18690, 18691, and the e2e stacks on 28080,
  28081, 28990, 28091 and 29100. Nothing on all interfaces. No browser in a container.
- I stopped only what I started: my server, UI server and scripted service by their recorded process ids, my
  `v20-upg-*` containers by name; the e2e stacks were taken down by `e2e/run.sh` itself.
- No command was refused by the permission system.
- Written outside scratch and this folder: only what the suites always write (`e2e/out/`, which git ignores,
  and tool caches).

## Confidence and gaps

- **High** for the server rules (DEP-1, 5, 6, 10, 11, 13, 14, 17, 19, 20, 27, 30): each has tests that passed
  uncached, a break that turned them red, and a matching observation on a running server.
- **High** for secrets: two independent searches (mine and D14), and D14 shown to catch a leak.
- **High** for the upgrade: the real image on the real fixture, compared with the released image.
- **Medium to high** for the UI's wording: I compared what the pages showed with UX.md in 42 sessions and
  found the nine known differences and no other, but I did not diff every sentence of UX.md by machine, and a
  state I did not reach could differ.
- **Medium** for accessibility and other browsers: see "Not verified".
- **The gap that matters**: DEP-26. After tasks 21 to 23 someone must read the documents against the product;
  this report does not cover them.
- My hand walk ran on the test build with a movable clock, the same code as the product except for the clock
  and its control port. The real image was used for the upgrade and by the e2e runs.
