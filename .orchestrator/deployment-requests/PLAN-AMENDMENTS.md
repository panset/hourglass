> Installed by the orchestrator on 2026-12-29 from `tasks/03c-owner-answers/PLAN-amendments.md`, after the checks 03d, 03f and 03h. One clause was added to card 17b on 03h's note 1. Where a card in `PLAN.md` and its amendment here differ, the amendment wins.

# Amendments to the task cards of PLAN.md (the owner's answers, all three rounds, 2026-12-29)

Add each block to the end of the card it names. "The design" is the revised copy, once installed.

**Route count: unchanged.** No answer adds a route. The totals per task stay 61, 63 (07), 64 (08), 68 (09), 72 (10),
74 (11), 75 (14). No error code, scope, event type or table is added either. One column is (answer 10, card 04b).

Cards 01 to 06 and 11: no change. Answers 14 and 16 change no card.

## 04b The confirmed-success column in migration 0012 (answer 10): a new card
- **Goal.** `deployment_requests` can say when a poll first agreed with a reported success. Design A5 and E.
- **Closes.** DEP-14 (storage). Nothing calls the new queries yet: 13 sets the column, 14 reads it.
- **Do.** In `internal/store/migrations/0012_deployment_requests.sql`, edited in place because no release contains it, add
  `confirmed_at TEXT` (null) after `resolved_json`, with a comment: the first successful poll that agreed with a success;
  never cleared. The index on `(phase, run_at)` stays the last statement. In `internal/store/deployments.go`:
  `DeploymentRequest.ConfirmedAt *time.Time`, the column in `deploymentRequestCols` and in the scan; a query for the
  successes a poll at time T can confirm (phase `succeeded`, `confirmed_at` null, `status_received_at` earlier than T, the
  latest request of a hold with `released_at` null); a method of `Tx` that sets `confirmed_at` on given ids, only where it
  is null and the phase is `succeeded`, and leaves `updated_at` alone. Inserting, reporting and cancelling do not write it.
- **Tests that move.** `TestSchemaColumnsMatchSpec` in `internal/store/store_test.go`: `confirmed_at` in the column list of
  `deployment_requests`, and nothing else.
- **Tests expected to pass unedited**, from reading them: `migrate0012_test.go` compares names of objects and rows of
  `v1.9.0` tables, not the new table's columns; the golden files of `internal/deployform` hold the form, answers and
  resolved values, not the row, and format version 1 does not change. If one of them fails, move only what the column
  forces and report it.
- **Tests added.** `TestDEP14_ConfirmedAtIsSetOnceAndNeverCleared` (`internal/store`: null after insert, a report and a
  cancel; set once; a second call changes nothing; not for a failed request, one that is not the latest, one reported at or
  after T, or one whose hold has ended; for a hold pending release; `updated_at` unchanged).
- **Must stay untouched.** `testdata/upgrade-v1.9.0/` and every other fixture; the migration counts and table lists (the
  same version, the same five tables); every assertion of the upgrade tests in `internal/app`, `internal/api` and
  `internal/store`. The only edit to an existing assertion is the column list above.
- **Note.** A database that already ran the committed `0012` (`87d66f5`) is not migrated again and lacks the column. Only
  scratch databases of tasks 04 to 06 can be in that state; make them anew.
- **Done when.** `./ci.sh` passes, and `git diff` of existing tests shows the one list.

## 07 The form (answers 5, 8)
- **Do, added.** Refuse a `secret` with `required: true`, with `field` `fields[n].required` and a message that names the
  field's label. `GET` and `PUT /api/v1/admin/automation/form` answer with `revision` (0 when no form is saved). A `PUT`
  sends `revision` beside `fields`; it is not stored in the definition. Missing: 400 `validation`, `field: "revision"`.
  Not the saved form's: 409 `form_changed` and nothing saved or audited. Compare and save in one write transaction;
  `GetDeploymentForm` and `SaveDeploymentForm` need no change for it. This task therefore adds the code `form_changed`;
  task 10 reuses it.
- **Tests added.** `TestDEP5_RequiredSecretIsRefusedAndNamed`; `TestDEP2_FormSavedMeanwhileIsNotOverwritten` (two saves
  from one revision, a first save by two admins, a save without a revision).

## 08 The receiver and the test request (answer 8; task 04's note)
- **Do, added.** `ReceiverError` has `HTTPStatus`, set for the reason `status` only. The test request's result has
  `http_status`, only when `reason` is `status`. The stored call then has `message` "HTTP 502" (or the code received),
  written by Hourglass; no new column, and never text from the far end.
- **Do, added (task 04).** The call path writes a `deployment_calls` row for every attempt that drew an id, whatever its
  outcome, with that id: the prune dates the rows of `deployment_request_ids` by them.
- **Tests added.** `TestDEP28_FailedCallCarriesItsStatusCode` (in the result and in the stored call).

## 09 The setting, testers, availability, the admin status (answer 8)
- **Do, added.** Each tester in `GET /api/v1/admin/automation` has `name` and `email`. Each refusal to add a tester has its
  own message, in the words of `UX.md` 9.4: not signed in yet, cannot acquire, the built-in administrator, already a
  tester. Only enabled service accounts are listed as holding both scopes. A failed call or test among the latest calls
  carries its status code in `message`.
- **Tests added.** `TestDEP27_TestersAreNamedAndEachRefusalSaysWhy`, `TestDEP29_DisabledAccountDoesNotCount`.

## 10 Requests: submit, read, change, cancel (answers 4, 8; task 04's notes)
- **Do, added.** `GET /api/v1/deployment-requests/{id}` has `created_at`, `due_at` once the request is due, and for a
  cancelled one `end_reason` and, when an admin ended it, `end_note`. The holder and admins read the same.
- **Do, added (task 04).** Every submit attempt, a change included, leaves a call row. Set `CreatedAt` when the request is
  stored, inside the storing transaction, not when its id is drawn: "the latest request of a hold" and the prune depend on it.
- **Tests added.** `TestDEP12_HolderReadsWhyAnAdminEndedTheRequest`, `TestDEP14_ReadOfOneRequestHasItsTimes`. Extend `TestDEP11_OneOpenRequestPerHold` with: an
  attempt that is refused and one that is not delivered each leave a call row with their id, and `created_at` is the time
  of storing.

## 12 VERIFY the secrets (answers 5, 7)
- **Do, added.** Save a form with a required secret and confirm the refusal. Confirm that "HTTP 502" in a stored call is
  Hourglass's own text when the 502's body echoes the secret.

## 13 Hold changes, undeploy with release, the charging pins (answers 9, 10)
- **Closes, added.** DEP-14's confirmation. **This task sets `confirmed_at`**, with the queries of 04b.
- **Do, added.** In the write transaction of a successful poll, before it completes any release, set `confirmed_at` to the
  poll's time on each success it can confirm and agrees with: the setup reported after a deploy, not reported after an
  undeploy (design A5). A poll that failed, or that started before the report arrived, confirms nothing.
- **Do, added.** Change `PruneDeployments` in `internal/store/deployments.go`, as task 04 built it, to keep the latest
  request (by `created_at`, then `id`) of every hold with `released_at` null, and correct its comment. Then call it from the
  daily prune. Task 04's `TestDeploymentCallsAndPrune` should pass unedited, because the request it expects to go has a
  later one on the same hold; if it does not, stop and report.
- **Tests added.** `TestDEP19_PruneKeepsTheLatestRequestOfAnActiveHold` (in `internal/store`: kept after 90 days, pruned
  once a later request exists or the hold has ended; in `internal/collector`: an undeploy with the option succeeded, the
  provider reports the setup for 91 days with daily prunes, then stops, and the hold is released);
  `TestDEP14_TheFirstPollThatAgreesConfirmsASuccess` (a deploy and an undeploy; not by a poll that disagrees, failed or
  started before the report; also on a hold pending release; kept after the setup is changed by hand and after a restart).

## 14 What a user may do, and the whole permissions matrix (answers 3, 4, 8, 10)
- **Do, added.** `automation_available: true` on the caller's own active holds in `GET /api/v1/me/holds` when the feature is
  available to them, absent otherwise and never `false`. `end_reason` in `automation.request` of `GET /api/v1/setups`, only
  on a cancelled request; the admin's note is not in that response. `confirmed: true` in the same object when `confirmed_at` is
  set, absent otherwise and never `false`; **this task reads the column**. The admin request list has the holder's display name,
  `due_at`, `updated_at`, and for a cancelled request `end_reason` and `end_note`. The release option was not approved for
  this list: leave it out.
- **Tests added.** `TestDEP7_MyHoldsSayWhenTheFeatureIsAvailable` (absent while off, for a non-tester in testing and on a
  released hold), `TestDEP16_ListNamesTheHolderTheTimesAndWhyARequestEnded`,
  `TestDEP14_SetupsSayWhyARequestEndedAndWhetherItIsConfirmed`. `TestDEP7_HoldWithoutARequestIsUnchanged`
  allows `automation_available` beside the `automation` object. `TestDEP27_NonTesterGetsExactlyWhatOffGives` covers
  `/me/holds`. The `TestDEP24_*` tests still pass unedited, with their empty allow-list.

## 15 VERIFY the permissions (answers 3, 4, 8, 9, 10)
- **Do, added.** With the setting off, confirm that none of `automation_available`, `end_reason` and `confirmed` appears in any `v1.9.0`
  route, also after an admin cancelled a request made earlier. Confirm that another user cannot read `end_note`. This check also
  covers 13: make a poll confirm without looking at the setup, and let the prune take a hold's latest request; a test must go
  red each time.

## 16 UI: admin (answers 4, 5, 7, 8)
- **Builds, added.** The "Show" button in the shared form renderer, so also in Preview and the test request. No "Required"
  for a secret in the field dialog. The save that sends `revision`, and what the editor does when it is refused
  (`UX.md` 10.2). The hint in the Cancel and Close dialogs that the holder sees the reason. Testers with name and email;
  the status code in the test result and in the latest calls; who or why under a Cancelled badge.
- **Tests added.** `DEP-2 a form saved meanwhile is not overwritten`, `DEP-5 the editor offers no Required for a secret`,
  `DEP-5 Show reveals one secret until it is pressed again`, `DEP-12 the admin is told that the holder sees the reason`.

## 17 UI: the row, Deploy, Acquire and deploy (answers 1, 6, 7, 10, 12)
- **Closes, added.** The row's part of DEP-14.
- **Builds, added.** First look at the widths of `UX.md` 2.4 in a browser, as that section says, and report them before
  building the row. The status text under the badge opens the details. What stands under the badge follows the table of design H
  and nothing else (`UX.md` 2.2 has the same rows, R1 to R8, with the wording); `confirmed` in the response tells R7 from R8.
- **Tests added.** `DEP-14 the row follows the table` (each row, for a deploy and an undeploy, the setup reported and not, on
  an active hold and, except R3 and R4, on one pending release), `DEP-14 the status text opens the details`.

## 17b UI: details, Undeploy, Transfer (answers 2, 3, 4, 11, 13, 15)
- **Closes, added.** The UI part of DEP-7.
- **Builds, added.** Release asks first, on Setups and on My usage, while the hold has a deploy that is due (overdue
  included) or in progress, from `automation.request` or `open_request` (`UX.md` 8.2). Only when the page
  showed an open request for that hold does pressing Release first read the page's list again and go by that answer; when that
  read fails or the hold is gone, nothing is released. With no open request shown, Release is sent at once, exactly as
  today, with no read before it; so also for a user without the feature, unless a request of theirs made earlier is still open and shown (then the read happens for them too; `UX.md` 8.2, D143). The test `DEP-19 release goes by the hold as read again` gains that case. The badge on My usage, by the Setups
  rule, from `automation_available` or `open_request` (8.3). The details of a request an admin ended show the reason.
- **Tests added.** `DEP-19 release asks first only while a deploy is starting or in progress` (both pages, every phase of
  both actions, overdue included), `DEP-19 release goes by the hold as read again` (an open request is shown),
  `DEP-19 release with no request shown reads nothing first` (both pages: while the feature is off, and for a user with the
  feature on a hold with no open request), `DEP-7 one badge rule on Setups and My usage`, `DEP-12 the details show the admin's reason`.

## 18 The whole path as one Go test (answer 8)
- **Do, added.** The scripted admin saves the form with the `revision` it read (0 the first time).

## 19 The whole path in a browser (answers 2, 6, 10)
- **Do, added.** After the reported success the row reads "Deployed by automation"; after a poll that reports the setup it reads
  "Deployed" with nothing under the badge. In the
  scenario, Release pressed while a deploy is in progress asks first, and "Keep it" releases nothing.

## 20 VERIFY the end-to-end scenario and the whole (all answers)
- **Do, added.** Judge DEP-5, DEP-14 and DEP-19 by their wording after the last five rows of the "Revisions" table. Check
  each answer of the three rounds (D138, D141, D143) in the running product. Deliberate breaks for DEP-19 include the prune, and for
  DEP-14 the poll's confirmation. Make Release read first on every hold; `DEP-19 release with no request shown reads nothing
  first` must go red.

## 21, 22 Documentation; 23 its check (answers 8, 9)
- **21.** No change.
- **22, added.** `docs/deploying.md`: ended requests are kept 90 days, except the latest one of an active hold.
  `docs/extending.md`: `ReceiverError.HTTPStatus`. `docs/ui-notes.md`: the "Show" button, the question before Release, the
  status text as a way into the details. The final list of spec-source edits starts from D136 and D140.
- **23, added.** Checks those statements against the code.
