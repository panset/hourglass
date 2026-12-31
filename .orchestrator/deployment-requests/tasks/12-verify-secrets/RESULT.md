# Task 12: verification of secrets (DEP-5) and of tasks 07 to 11

**Verdict: pass.** No blocking finding. Nine findings, none blocking; finding 1 is a question for the owner.

Date: 2026-12-30. Branch `feat/deployment-requests`, `HEAD` d2b0f95, with the uncommitted work of tasks 07 to 11.
I formed this verdict before I read any RESULT.md or PROGRESS.md of tasks 07 to 11 (PROGRESS.md records the moment).

## Findings

| # | Blocking | Finding |
| --- | --- | --- |
| 1 | no, **for the owner** | A service that repeats a secret in a changed form inside a well-formed refusal is not redacted. Changed forms I tried: shortened by three characters at either end, split between `message` and a field message, base64, hex, upper case, lower case, reversed, escaped twice (JSON or URL), percent escapes in lower case, spaced out, numeric character references. The text goes to the holder's own 409 response (up to 500 characters), is stored in `deployment_calls.message` (first 200 characters, kept 90 days, so also in the database file and its `-wal`), and is shown to admins in the calls list of `GET /api/v1/admin/automation`. It reaches no log line, no event, no audit entry, no stored request and no other person. Judged against DEP-5 as worded: **within the requirement** ("the value appears in no ...", "a test searches all four for a known value"; the value as given appears nowhere), but short of the ask ("passwords ... reach the integration service and nothing else"): a password less its last three characters sits in a table admins read. Hourglass cannot recognise every changed form, so this cannot be closed by more redaction. See "The stated limit" below for the choice to put to the owner. |
| 2 | no | Redaction marks the place. When a weak secret is a word of the service's ordinary message, the stored and shown message shows which word: with the secret `passed` the refusal reads "Build 12 has not [redacted] checks." (`internal/deployments/redact.go:66`). It follows from redacting at all; the guide (task 22) can say that a refusal text should not be built from fixed sentences that might contain a short secret. No code change suggested. |
| 3 | no | A test request writes no audit entry. The design disagrees with itself: section F lists "test request" among the audited admin entries (`docs/design/deployment-requests.md:445`), section G and DEP-28 say only the call row is stored, and `docs/SPEC.md:271` (ADM-3) says every admin action is audited. The code follows G: 64 test requests on my scratch server left 64 call rows, each with the admin's `user_id`, and no audit row. Who sent a test request is therefore known for 90 days only. Decision for the orchestrator or owner; I would audit it (action, actor, outcome, no answers), because it sends data to an outside service on an admin's word. |
| 4 | no | The "condition on itself" check has no test of its own. With `internal/deployform/validate.go:253` disabled, every test stays green: the loop check at `validate.go:289` refuses the same form with another message, and `TestDEP4_ConditionOnItselfOrInALoopIsRefused` (`internal/deployform/validate_test.go:116`) does not tell the two messages apart. Either assert the message or drop the redundant check. |
| 5 | no | No test pins that "latest request" is by `created_at` first. With all three queries changed to order by `id` alone (`internal/store/deployments.go:272`, `:445`, `:458`), no test goes red; with `created_at` alone, `TestDEP14_ConfirmedAtIsSetOnceAndNeverCleared` and `TestHoldsToReleaseAfterUndeploy` go red. The first key can matter (inference, not run): an id is taken before the receiver is called, so a slow submit with the lower id can be stored after a quicker request on the same hold has been stored and has ended. |
| 6 | no | `callBearer` picks the client address from the length of the path (`1+len(path)%250`, `internal/api/contract_test.go:358`), not from the path. Two integration routes of equal length would share an address and could meet the failed-attempt limit again. Today's seven lengths differ. |
| 7 | no | When the browser goes away during an accepted submit, the request is stored and the service's answer stands (correct, and tested), but the server logs `"level":"ERROR","msg":"request failed",...,"err":"context canceled"`. Seen twice on my scratch server (deploy and change). An error line for an ordinary event; no data is affected. |
| 8 | no | A call cancelled by a shutdown is recorded with reason `timeout` and its real duration (1.5 s in my runs); a receiver's panic with `invalid_reply`. None of the five reasons fits (task 08's decision 2). An admin reading "timeout, 1510 ms" after a restart may be puzzled. Acceptable; the admin page (a later task) could say so. |
| 9 | no, outside tasks 07 to 11 | Six untracked files of an earlier job hold the name of the owner's local instance, which the owner's notes treat as a customer's name: `.orchestrator/manager-roles/tasks/15-dev-org/ctrs-before.txt`, `16-verify/docker-containers-after-names.txt`, `20-reverify/ctr-before.txt`, `20-reverify/nets-before.txt`, `23-final-run/docker-containers-before.txt`, `23-final-run/docker-networks-before.txt` (saved container and network listings). They must not be committed. No tracked file has the name. |

## Question for the owner (finding 1)

When the integration service refuses a request and its text contains a changed form of a password (shortened, split, re-encoded), should Hourglass still keep that text in the admins' call log? The options: (a) leave as is and put the rule in the guide, as for a later status message; (b) for submit and change calls, show the service's refusal text only to the person who typed the password and store only "refused" in the call log. Option (b) closes the stored copy for every form; admins then see that a call was refused, not why. I recommend (b) unless admins need the service's words to diagnose refusals.

## Part A: secrets

### Section F's places

| Where it could leak (design F) | Result | Evidence |
| --- | --- | --- |
| `event_deliveries` | **Holds.** No secret in any of 60 delivery rows. A row of a failed delivery of a `deployment_request.*` event holds only "webhook: endpoint returned status 500", also when that 500 body repeated the secret. | Searches after every case; `run/results2.jsonl`, case "events to the receiver answered 500 ..." |
| Any hook that receives every event | **Holds.** The second, ordinary webhook hook received 30 events (15 cancelled, 1 due, hold and user events) and never a `deployment_request.submit`; no secret in anything it received. The receiver got 194 submit calls. | `run/sink.log`, `run/receiver.log` |
| `deployment_requests` | **Holds.** Stored answers are `{"secret_given":true}`. With the stripping removed, three named tests go red. | `internal/deployform/answers.go:166`; break "stripping-removed" |
| `deployment_calls`, and every response | **Holds for the value as given and for its JSON-, HTML-, query- and path-escaped forms**, whole, inside a text, across the cut at 500, for two secrets at once, with spaces around it, in the echoed request body. **Does not hold for other changed forms: finding 1.** Bodies of non-2xx, oversized, malformed and redirect answers are never used; the stored message is Hourglass's own "HTTP 502". A panic of the receiver is reported without its value. | `internal/deployments/deployments.go:145`, `:174`, `:217`, `:219`; `redact.go:33`; attack table below |
| The audit log | **Holds.** No secret in any of 33 audit rows or in `GET /api/v1/admin/audit`. Submit, change and the holder's cancel write none; a test request writes none (finding 3 is about that, not about a leak). A form with a secret default or a required secret cannot be saved (400, form unchanged). | `run/results2.jsonl`, cases "form save: ..." |
| Logs | **Holds.** 62,506 lines of the process's log, 194 of them "deployment call" lines with kind, action, request id, outcome, duration and reason only. No secret, whole or in part, in any case. | `run/server.log`; `internal/api/middleware.go:46` |
| Validation errors | **Holds.** 20 wrong places for the secret and 19 malformed or unknown-member bodies, each on submit, change and test request: every refusal is a fixed text; an unknown member is not named ("the request body has a member this route does not know, or is not an object"). | `internal/api/handlers_automation.go:120`, `:143`, `:157` |
| The UI | **Not verified: not built yet.** Tasks 07 to 11 changed only `ui/src/api/schema.gen.ts`. | |

### How I attacked

A real server process (`cmd/hourglassd`, built from this tree) on 127.0.0.1:18480 with a scratch database; the real webhook hook as the receiver (`deployment_requests: true`); a second ordinary webhook hook; a scripted far end on 18481 to 18484 that also stood in for the identity provider. Ports 8080 and 8081 were never bound. After each case a search of: the database file, `-wal` and `-shm` as bytes; a dump of every table; `event_deliveries`, `deployment_calls`, `deployment_requests`, `audit_log` by table; the process log; what the second hook received; and every GET route as 17 principals (the holder, another developer, a manager, a manager who is also a developer, an SSO admin, the local admin, a person with no role, one service account for each of the seven scopes, one with every scope, one with none, nobody), plus the response to the submitter. The search looked for every 6-character run of the secret's letters and digits ("plain", which no escaping changes) and every 8-character run of its base64, hex, upper, lower and reversed forms.

259 requests carrying a secret in 86 cases, 51 searches of 911 to 1,115 places each, and a final search for all 280 secrets used over 7,286 places (every stored request id on every route). Each secret had `&`, `<` and `"` in it.

| Case (each for submit, change and test request unless said) | Reached the receiver | Outcome |
| --- | --- | --- |
| Accepted; accepted with the secret in the reply's `message` | yes | Found nowhere. An accepted reply's texts are dropped. |
| Refused, secret echoed: whole; inside a text; JSON-escaped with and without HTML escaping; HTML-escaped (two forms); query-escaped; path-escaped; after 480 filler characters (across the cut); the whole request body echoed in `message` | yes | `[redacted]` in the response; found nowhere. |
| Refused, secret as a key of `fields` | yes | Key dropped; found nowhere. |
| Refused, echoed in a changed form (the thirteen forms of finding 1) | yes | **Not redacted.** In the submitter's response, `deployment_calls.message`, the database files, and the admins' `GET /api/v1/admin/automation`. Nowhere else: not the log, the second hook, `event_deliveries`, the audit log, `deployment_requests`, or any other principal. |
| Far end answers 500, 502 or 409 with the secret in the body and in a header | yes | 409 `automation_unavailable` to the holder; `not_delivered`, `http_status` in the admin's test result; stored message "HTTP 500", "HTTP 502", "HTTP 409". Found nowhere. |
| 1 MiB valid reply; 1 MiB invalid; malformed JSON; a 200 that echoes the request; no `accepted` member; a 307 whose `Location` carries the secret; a dropped connection; no answer for 45 s | yes | `not_delivered` (`invalid_reply`, `status` 307, `unreachable`, `timeout` after 30,002 ms). The redirect was not followed. Found nowhere. |
| Secret with a newline in it, through accept, six echo forms and a 500 | yes | Redacted; found nowhere. |
| The secret in 20 wrong places (a secret member in a choice, text or checkbox field; other members in the secret field; as a choice value; as a preset key; in a hidden field; as an unknown field key; as an unknown member of an answer; as a bare string; as a list; 501 characters; beside a missing required field; with an undeploy) | **no** | 400 `validation` with a fixed text; found nowhere. |
| 19 malformed bodies (cut inside or after the secret; trailing comma; trailing data; unquoted; single quotes; a bare string; an array; an unknown top-level member whose name, value, or both are the secret; `answers` as the secret string; wrong content type; a body over the limit) | **no** for 16 of them. Three are valid JSON to Go's decoder and went on as ordinary requests: invalid UTF-8 beside the secret and a NUL inside it (the receiver got the secret, as for any submit), and a duplicate `answers` member (the last one, without the secret, was used) | 400 with a fixed text for the 16; an ordinary refusal for the three; found nowhere. This covers brief item 10 (iii) on all three routes. |
| The browser disconnects during the call | yes | Request stored, call `accepted`; found nowhere. Finding 7 is the log line. |
| SIGTERM during the call (server restarted afterwards) | yes | The waiting request is answered within 0.2 s (`automation_unavailable`, or `not_delivered` for a test); nothing stored for it but the call row; server "stopped" under 10 ms after "shutting down"; the database files searched after the stop: nothing. |
| The receiver panics with the secret (a string, an error, the whole call, the call formatted) | in process, through a build overlay | `not_delivered`, `invalid_reply`; 114 places each: nothing. |
| A secret equal to a field key; two secrets echoed together; spaces around the secret; 500 characters, whole and across the cut | yes | Redacted; found nowhere. |
| A secret equal to another field's text answer | yes | The text answer is stored, shown and sent in events, as a non-secret answer must be; `access_code` is `secret_given`. A user's own doing, not a leak of the secret field. |
| A form with a required secret, a secret default, presets on a secret, a condition on a secret | not applicable | Each refused with 400 naming the field; the form stayed at revision 1. (PLAN-AMENDMENTS point for task 12.) |
| Events to the receiver answered 500 with the secret it remembered | not applicable | Delivery rows and the log hold only "webhook: endpoint returned status 500". |
| A later status message containing the secret; `resolved` for a secret field | not applicable | The message is stored and shown to the holder and admins: outside DEP-5, as the requirement says. `resolved` for a secret field is refused with 400. |

Not searched: memory of the process, core dumps, anything a proxy in front of Hourglass might log.

### The stated limit (brief item 4)

Exactly what happens when the service repeats the secret in a form the redaction does not know:

- **Shown to the holder?** Yes, in the 409's `message` and `details.fields`, up to 500 characters each. The holder typed the value.
- **Shown to admins?** Yes: the test request's result (the admin typed that value), and for submit and change the calls list on `GET /api/v1/admin/automation` (latest 20 calls).
- **Stored?** Yes: `deployment_calls.message`, first 200 characters, until the 90-day prune. A split secret loses the half that was in a field message, since field messages are not stored.
- **Logged?** No. **Sent in an event, to another hook, to a service account, to another user?** No. **In the audit log or the stored request?** No.

Judgement: **within DEP-5 as worded, and a gap to put to the owner** (finding 1). The requirement's Revisions row says "also when the service repeats the value at submit"; a shortened or re-encoded text is not the value, and the requirement's test searches for the known value, which is found nowhere. A shortened echo keeps nearly all of a password, though, and the requirement's ask is that passwords reach the service and nothing else. The design's F claims no more than the code does.

### Removing the protections (brief item 5)

| Break | Went red | Restored |
| --- | --- | --- |
| Redaction removed (`r.needles = nil` in `newRedactor`, `internal/deployments/redact.go`) | `TestDEP5_ReceiverEchoIsRedacted` (9 subtests), `TestDEP5_SecretValueAppearsNowhere` (both), `TestDEP5_SecretReachesOnlyTheReceiver`, `TestDEP5_NothingTheServiceRepeatsLeavesTheCallPath/a_refusal` | by copy; `cmp` identical |
| Stripping removed (the secret kept in `Form.Keep`, `internal/deployform/answers.go`) | `TestDEP5_SecretValueAppearsNowhere` (both), `TestDEP2_RequestKeepsItsLabelsAndAnswersAfterAFormEdit`, `TestDEP22_ReadLeavesOutBalancesLedgerSettingsAndAudit` | by copy; `cmp` identical |

## Part B: tasks 07 to 11

### Test counts

| Run | Result |
| --- | --- |
| `./ci.sh`, once | exit 0. Bazel reported all 43 test targets cached and executed none, so the counts below come from my own uncached runs. |
| `go test -count=1 -json ./...` | exit 0: **985 top-level tests and 1,548 subtests passed, 0 failed, 0 skipped**; 43 packages, 38 with tests. |
| UI, `bazel test //ui:test --nocache_test_results` | **32 files, 520 tests passed.** |
| `go test -count=1 -v -run TestDEP5_ ./...` | 8 top-level tests (one name in two packages), 22 subtests, all passed, none skipped. |
| Whole Go suite five more times, uncached | each run 985 and 1,548 passed, 0 failed, 0 skipped. **No test failed even once.** |
| `TestDEP28_ShutdownCancelsACallInFlight` alone, `-count=1000` | 0 failures (189 s). |
| The same under `-race`, `-count=300` | 0 failures, no race report (440 s). |

### Named tests (brief item 7)

Every test named in cards 07 to 11 and their amendments exists, ran and passed; none was skipped.

| Task | Test | Package | Ran |
| --- | --- | --- | --- |
| 07 | `TestDEP2_FormSaveNamesTheInvalidField` | `internal/deployform`, `internal/api` | yes, pass |
| 07 | `TestDEP2_FormChangeIsAuditedWithBeforeAndAfter` | `internal/api` | yes, pass |
| 07 | `TestDEP3_PresetAndTypedTextAreDistinctOnTheWire` | `internal/deployform` | yes, pass |
| 07 | `TestDEP4_HiddenFieldIsRefusedAndNeverRequired` | `internal/deployform` | yes, pass |
| 07 | `TestDEP4_ConditionOnItselfOrInALoopIsRefused` | `internal/deployform` | yes, pass |
| 07 | `TestDEP5_RequiredSecretIsRefusedAndNamed` | `internal/deployform`, `internal/api` | yes, pass |
| 07 | `TestDEP2_FormSavedMeanwhileIsNotOverwritten` | `internal/api` | yes, pass |
| 08 | `TestDEP21_SubmitBodyAndSignature` | `hooks/webhook` | yes, pass |
| 08 | `TestDEP21_TestRequestIsMarked` | `hooks/webhook` | yes, pass |
| 08 | `TestDEP28_TestRequestStoresNothingAndNeedsNoHold` | `internal/api` | yes, pass |
| 08 | `TestDEP28_OutcomesAcceptedRefusedAndEachNotDeliveredReason` | `hooks/webhook`, `internal/api` | yes, pass |
| 08 | `TestDEP28_WorksForTheLocalAdminInEveryMode` | `internal/api` | yes, pass |
| 08 | `TestDEP5_ReceiverEchoIsRedacted` | `internal/deployments` | yes, pass |
| 08 | `TestDEP5_SecretReachesOnlyTheReceiver` | `internal/api` | yes, pass |
| 08 | `TestDeploymentReceiver` | not a Go test: the conformance function `hourglasstest.TestDeploymentReceiver`; run by `TestDEP21_ReceiverConforms` (`hooks/webhook`), `TestDEP21_FakeReceiverConforms` and `TestDEP21_BrokenReceiverIsCaught` (`pkg/hourglasstest`) | yes, through those three; all pass |
| 08 | `TestDEP28_FailedCallCarriesItsStatusCode` | `internal/api` | yes, pass |
| 09 | `TestDEP1_ModeCannotLeaveOffWithoutFormAndReceiver` | `internal/api` | yes, pass |
| 09 | `TestDEP1_ModeChangeIsAudited` | `internal/api` | yes, pass |
| 09 | `TestDEP27_TesterChangesAreAudited` | `internal/api` | yes, pass |
| 09 | `TestDEP29_StatusNamesEachMissingItem` | `internal/api` | yes, pass |
| 09 | `TestDEP1_ReceiverRemovedMakesTheFeatureUnavailable` | `internal/deployments` | yes, pass |
| 09 | `TestDEP27_TestersAreNamedAndEachRefusalSaysWhy` | `internal/api` | yes, pass |
| 09 | `TestDEP29_DisabledAccountDoesNotCount` | `internal/api` | yes, pass |
| 10 | `TestDEP5_SecretValueAppearsNowhere` | `internal/api` | yes, pass |
| 10 | `TestDEP6_OnlyTheHolderCanAsk` | `internal/api` | yes, pass |
| 10 | `TestDEP9_PastTimeIsRefusedAtTheTimeField` | `internal/api` | yes, pass |
| 10 | `TestDEP9_TimeIsStoredInUTC` | `internal/api` | yes, pass |
| 10 | `TestDEP10_FormIsCheckedBeforeTheReceiverIsCalled` | `internal/api` | yes, pass |
| 10 | `TestDEP10_RefusalStoresNothingAndCarriesFieldMessages` | `internal/api` | yes, pass |
| 10 | `TestDEP10_SlowOrUnreachableReceiverIsAutomationUnavailable` | `internal/api` | yes, pass |
| 10 | `TestDEP11_OneOpenRequestPerHold` | `internal/store`, `internal/api` | yes, pass |
| 10 | `TestDEP12_HolderChangesAndCancelsOnlyWhileScheduled` | `internal/api` | yes, pass |
| 10 | `TestDEP12_ChangeIsANewRequestValidatedAgain` | `internal/api` | yes, pass |
| 10 | `TestDEP12_CancelTellsTheService` | `internal/api` | yes, pass |
| 10 | `TestDEP12_AdminCancelNeedsAReasonAndIsAudited` | `internal/api` | yes, pass |
| 10 | `TestDEP12_HolderCancelsAnOverdueRequest` | `internal/api` | yes, pass |
| 10 | `TestDEP2_FormChangedIsItsOwnRefusal` | `internal/api` | yes, pass |
| 10 | `TestDEP2_RequestKeepsItsLabelsAndAnswersAfterAFormEdit` | `internal/api` | yes, pass |
| 10 | `TestDEP18_UndeployOnlyOnTheCallersDeployedHold` | `internal/api` | yes, pass |
| 10 | `TestDEP12_HolderReadsWhyAnAdminEndedTheRequest` | `internal/api` | yes, pass |
| 10 | `TestDEP14_ReadOfOneRequestHasItsTimes` | `internal/api` | yes, pass |
| 11 | `TestDEP13_ScheduledRequestBecomesDueAtItsTime` | `internal/deployments` | yes, pass |
| 11 | `TestDEP13_DueAtStartWhenTheTimePassedWhileDown` | `internal/app` | yes, pass |
| 11 | `TestDEP13_OverdueTenMinutesAfterDueWithNoStatus` | `internal/deployments` | yes, pass |
| 11 | `TestDEP14_StatusIsShownToTheHolderAndToNoOtherUser` | `internal/api` | yes, pass |
| 11 | `TestDEP14_ReportForAMissingOrEndedRequestHasItsOwnError` | `internal/api` | yes, pass |
| 11 | `TestDEP15_ResolvedValueAndFailureReasonAreShown` | `internal/api` | yes, pass |
| 11 | `TestDEP22_ServiceThatGetsNoEventStillCarriesOutADueRequest` | `internal/api` | yes, pass |
| 11 | `TestDEP22_ReadLeavesOutBalancesLedgerSettingsAndAudit` | `internal/api` | yes, pass |
| 11 | `TestDEP23_EachNewIntegrationRouteHasItsOwnScope` | `internal/api` | yes, pass |
| 11 | `TestDEP10_LateAcceptStoresNothingAndItsReportIsNotFound` | `internal/api` | yes, pass |
| 11 | `TestDEP12_AdminClosesARequestThatIsDueOrInProgress` | `internal/api` | yes, pass |

"A table test of 'shown' over chains of conditions" (card 07) is `TestDEP4_ShownFollowsChainsOfConditions` (`internal/deployform`), which ran and passed.

### Upgrade tests (brief item 8)

`TestDEP30_FailedMigration0012LeavesTheDatabaseAsItWas` (`internal/store`, `internal/app`), `TestDEP30_Migration0012OnlyAdds`, `TestDEP30_SecondStartAppliesNothing` (`internal/store`), `TestDEP30_V190DatabaseUpgradesAtStartAndKeepsEveryRow` (`internal/app`), `TestDEP30_FormatOneFormAndRequestStillLoad`, `TestDEP30_UnknownFormatIsAnError` (`internal/deployform`), `TestDEP24_NothingOfTheV190ContractIsRemoved`, `TestDEP24_V190ResponsesAreUnchangedWhileOff`, `TestDEP23_UpgradedAccountsHoldNoNewScope` (`internal/api`): all ran and passed. Their files (`internal/deployform/format_test.go`, `internal/app/upgrade_v190_test.go`, `internal/api/upgrade_v190_compat_test.go`, `internal/store/migrate0012_test.go`) have no difference from `HEAD`. `TestDEP23_EachNewIntegrationRouteHasItsOwnScope` is in the new file `internal/api/deployment_status_test.go`.

### Existing test files: what moved (brief items 7, 10 and 12)

Eleven existing test files differ from `HEAD`. Lines removed, in total: 16.

| File | Added / removed | What changed | Allowed? |
| --- | --- | --- | --- |
| `internal/api/manager_roles_test.go` | 1 / 1 | One line in `TestMGR10_DeveloperCannotReadAnotherDevelopersUsage`: `/deployment-requests/` added to the loop's condition. Nothing else. | yes, item 10 (i) |
| `internal/api/router_test.go` | 11 / 3 | Route count 61 to 74; `seed` gained a tester **and one deployment request row** (every route is called with id 1); a comment. | yes; the request row is seed data, not an assertion, though the brief names only the tester |
| `internal/api/weights_report_test.go` | 2 / 1 | `want` of `TestWGT11_ScopeAddedLastAndNotGrantedToExistingAccounts`: the two new scopes appended; the first five unchanged and in order. | yes, item 12 (a) |
| `internal/api/service_accounts_test.go` | 3 / 0 | Two rows in `svcDesignRoutes`. `TestSVC7_FailedBearerAttemptsAreRateLimitedPerAddress` is untouched, asserts five failures from one address then 429, and passed. | yes |
| `internal/api/contract_test.go` | 122 / 0 | New requests for the new routes; one line in `callBearer` giving the request a client address. No assertion changed. See finding 6. | yes, item 12 (b) |
| `internal/api/perf_scale_test.go` | 31 / 10 | A `requestID` field (the 10 removed lines are the struct, realigned), seed data (mode on, a form, one request), one path case. No assertion changed. | yes, item 10 (ii) |
| `internal/api/permissions_test.go` | 142 / 0 | New routes added to the lists; additions only. | yes |
| `internal/api/testenv_test.go` | 15 / 1 | The harness gained the fake receiver and the deployments service (the removed line is the `Deps` literal, extended). Not an assertion; not in the brief's list. | noted, no finding |
| `pkg/hourglass/hourglass_test.go` | 2 / 0 | Two event rows. | yes |
| `pkg/hourglasstest/hourglasstest_test.go` | 92 / 0 | New tests for the fake receiver and the conformance function. | additions only |
| `tools/ci_test.go` | 40 / 0 | A test for rule 5 of the generic-core check. | additions only |

Nothing was weakened.

### Deliberate breaks (brief items 9 and 12 c)

Each made by my script from a copy, one at a time; each restore proved with `cmp` ("identical" every time). Record: `evidence/breaks-results.jsonl`.

| Requirement | Break | Went red |
| --- | --- | --- |
| DEP-2 | The loop check in `checkLoop` disabled (`internal/deployform/validate.go:289`) | `TestDEP4_ConditionOnItselfOrInALoopIsRefused`, `TestDEP2_FormSaveNamesTheInvalidField` |
| DEP-4, author's point | Only the self-condition check disabled (`validate.go:253`) | **nothing** (finding 4) |
| DEP-6 | The holder check in `checkHold` disabled (`internal/deployments/requests.go:341`) | `TestDEP6_OnlyTheHolderCanAsk` |
| DEP-10 | The receiver called before the answers are checked (`requests.go`, `Submit`) | `TestDEP10_FormIsCheckedBeforeTheReceiverIsCalled` |
| DEP-11, A | The open-request check skipped inside the transaction, index kept (`requests.go:352`) | `TestDEP12_ChangeIsANewRequestValidatedAgain/two_at_once` (the second of two changes at once gets `request_ended`, not `request_open`). `TestDEP11_OneOpenRequestPerHold` stays green: the unique index still refuses. |
| DEP-11, B | A, and the index made non-unique (`internal/store/migrations/0012_deployment_requests.sql:79`) | `TestDEP11_OneOpenRequestPerHold` in `internal/api` and in `internal/store`, `TestDEP12_ChangeIsANewRequestValidatedAgain` |
| DEP-11, C | The index made non-unique only | `TestDEP11_OneOpenRequestPerHold` (`internal/store`) |
| DEP-12, A | The "old request is no longer scheduled" check disabled (`requests.go`) | `TestDEP12_ChangeIsANewRequestValidatedAgain`, `TestDEP12_HolderChangesAndCancelsOnlyWhileScheduled` |
| DEP-12, B | A, and the store's cancel accepting any open phase | the same two |
| DEP-12, C | The store's cancel accepting any open phase, only | nothing: the service's own check refuses first. One of two layers. |
| DEP-13 | `Run` waits before its first pass (`internal/deployments/schedule.go:21`) | `TestDEP13_DueAtStartWhenTheTimePassedWhileDown` |
| DEP-23 | The status route given the read scope (`internal/api/routes.go:126`) | `TestDEP23_EachNewIntegrationRouteHasItsOwnScope`, `TestSVC3_EachIntegrationRouteRequiresItsScope`, `TestSVC8_DesignTableDecidesEveryNewRouteForEveryPrincipal`, `TestSVC8_PermissionsCoverEveryNewRouteForEveryPrincipal` |
| DEP-28, item 12 (c) | `deploySvc.Close()` removed before `srv.Shutdown` (`internal/app/app.go:343`) | `TestDEP28_ShutdownCancelsACallInFlight` |
| Storage point | "Latest" by `id` only | **nothing** (finding 5) |
| Storage point | "Latest" by `created_at` only | `TestDEP14_ConfirmedAtIsSetOnceAndNeverCleared`, `TestHoldsToReleaseAfterUndeploy` |

For every requirement of item 9 a named test goes red when the behaviour is gone. Where a break left everything green, a second layer still enforced the rule (DEP-11 A's index, DEP-12 C's service check), or the check is redundant (finding 4), or the test does not tell the cases apart (finding 5).

### Repository rules (brief item 11)

- `tools/check_core_generic.sh`: exit 0, "277 core files, 277 Go files checked, no violations". Its new rule 5 looks for the sample form's field names.
- No field name of the owner's sample form in `internal/`, `pkg/hourglass/` or `pkg/hourglasstest/` (my own search, and none of its version numbers). The label "Release" is too common a word to search for and is not a field label anywhere in core.
- No customer name: the one name I know of, from the owner's local notes, is in no tracked file and in no file of tasks 07 to 11. See finding 9 for six untracked files of an earlier job.
- "connector": 0 occurrences in `ui/src`, `api/openapi.yaml`, `internal/`, `pkg/`, `hooks/`, `cmd/`.

### The authors' points (brief items 10 and 12)

| Point | Judgement |
| --- | --- |
| 07: removing only the self-condition check turns nothing red | **True**, and a small defect of the tests: finding 4. |
| 07: an unanswered checkbox counts as not ticked in conditions, and no answer is sent | **Accept.** `internal/deployform/answers.go:66` to `:79`, `:107`. The design says only that a required checkbox must be ticked. The service must read "no answer" as not ticked; the guide (task 22) must say so. |
| 08: F against G and DEP-28 on auditing a test request | **A real disagreement inside the design**, and with SPEC ADM-3: finding 3. The code's choice is defensible and leaks nothing. |
| 09: `deployments.New` logs the "receiver removed" warning | **Accept.** The design asks that "the start logs a warning" (`docs/design/deployment-requests.md:372`); the constructor runs once at start and reads one setting (`internal/deployments/availability.go:245`). A constructor that reads the database is unusual; moving the call to `internal/app` would be tidier and changes nothing a user sees. |
| 09: refusal for an email two active people share | **Accept.** "More than one person signs in with this email." (`availability.go:174`), as the transfer of a hold refuses it. `UX.md` 9.4 lacks the case; the text is new wording the owner has not seen. It does not say what the admin can do next. |
| Storage re-check: no test pins "latest by `created_at`, then `id`" | **Half true**: the tie-break is pinned, the first key is not. Finding 5. |
| 10 (i): the one edit to the MGR10 guard | **Confirmed**: the only change in that file. `TestDEP6_OtherPeopleLearnNothingOfARequest` (`internal/api/deployment_requests_test.go:360`) covers another developer, the holder's manager and a manager-only user on both routes. **Tried myself** on the scratch server against a scheduled request: another developer 404 `not_found`; a manager who is also a developer 404; a manager only 409 `not_configured`; a person with no role 403; nobody and a service token 401; on the read and on cancel, with and without a reason. Each response was identical to the one for an id that does not exist, and the request stayed scheduled. |
| 10 (ii): `perf_scale_test.go` | **Confirmed**: seed data and one path; no assertion changed. |
| 10 (iii): the unknown member's name in a refusal | **Attacked** on submit, change and test request with the secret as the member's name, its value, and both: fixed text, found nowhere. |
| 10 (iv): the real webhook receiver | **Done**: every process-level case above ran through `hooks/webhook` with `deployment_requests: true`. |
| 12 (a): `TestWGT11_...` want list | **Confirmed.** |
| 12 (b): `callBearer` | **Confirmed**: one line, no assertion changed, the limit is still asserted by an untouched test that passes. Finding 6 on how the address is chosen. |
| 12 (c): the flaky shutdown test | **The cause was in the test, not the product** (inference from reading it, supported by the runs): the test's client could hold a second connection that never carried a request, and Go's `http.Server.Shutdown` waits about five seconds for such a connection. The fix gives the test one connection per request (`internal/app/receiver_test.go:86`); no assertion or limit changed. The product cancels the call before the HTTP shutdown (`internal/app/app.go:343`). 1000 runs and 300 under `-race`: no failure. With `Close` removed it goes red. On my scratch server a SIGTERM during a call ended the call and the process within 10 ms. What remains, older than this feature: a browser holding an unused connection can delay a stop by some seconds, inside the shutdown limit. |

### "Decisions for the orchestrator" in the authors' RESULT.md files (read last)

- **Task 07** (11 decisions): accept all. 1 is the checkbox point above. 2 (a secret is not trimmed; only spaces is blank): the redaction knows both the raw and the trimmed form, which I confirmed with a padded secret. 3 (a hidden field may carry no answer): confirmed by attack. 8 (an invalid form from an old revision gets 400, not 409): accept. 11 (rule 5 searches field names only): accept.
- **Task 08** (12 decisions): accept all but note 1 and 2. 1: finding 3. 2: finding 8. 4, 5, 6, 8, 9 confirmed by attack (accepted reply's texts dropped; 500 shown and 200 stored; over 64 KiB is `invalid_reply`; a key the form lacks is not repeated; the result's shape). 10 (a reply holding the webhook's signing secret is replaced whole): its test passes; I did not attack it live. 11 (a call row that cannot be written is logged and does not change the outcome): not verified.
- **Task 09** (9 decisions): accept all. 1 and 5 are judged above. 3 (with the receiver gone, testing to on is still accepted and nobody gets the feature): agrees with the design's "leaving off". 7 (a tester who can no longer acquire stays listed): accept; the admin page should show it (later task).
- **Task 10** (8 decisions): accept all. 2 (feature turned off during the call: nothing stored, the service gets `not_stored`): sound, and `TestDEP1_NothingIsStoredAfterTheFeatureIsTurnedOff` passes; not attacked live. 3 (`details.reason` only for admins): confirmed, a holder's 409 has no details. 6 (an admin who holds the setup and gives no reason cancels as its holder; a holder who is no admin and gives a reason is refused): accept; the UI never sends a reason for a holder.
- **Task 11** (9 decisions): accept all. 2 (a report's answer is only `id`, `phase`, `observed_at`, `received_at`): confirmed live, and right: the write scope must not read. 3 (`message` optional also for `failed`): then the holder of a failed request sees no reason; DEP-15 can only show what the service gives, so the guide must ask for one. **6 needs the orchestrator's eye**: until task 13 ends requests with their holds, a released hold can leave a request open in the database; the read leaves it out but it still counts as open. That is a known interim state of this plan, not a defect of task 11, and the verifier of task 13 must check it is closed.

## Disagreements between the design and the requirements

1. **Auditing a test request.** Design F says audited; design G and DEP-28 say only the call row is stored; SPEC ADM-3 says every admin action is audited. Finding 3.
2. **How far DEP-5 reaches.** The requirement's ask is wider than its acceptance criterion; the design and the code meet the criterion. Finding 1.
3. Not a disagreement: design G speaks of fourteen new routes, 61 to 75; there are 74 now because task 14 adds the last, as the plan says.

I compared the two documents for the requirements tasks 07 to 11 touch (DEP-1 to DEP-6, DEP-9 to DEP-15, DEP-18, DEP-21 to DEP-24, DEP-27 to DEP-30), not line by line for the rest.

## What I could not verify

- The UI row of section F: no UI for the feature exists yet.
- The lints inside `./ci.sh` (licence headers, licences, gazelle) ran from cache; I ran `tools/check_core_generic.sh` and both test suites myself, not the other lints.
- The webhook's signing-secret withholding and a failed write of a call row: covered only by the authors' tests, which pass.
- "No customer name" beyond the one name I know from the owner's local notes.
- The race detector ran on the shutdown test only, not on the whole suite.
- A real browser against the server.

## Files changed

Outside `.orchestrator/`: none. `git status --porcelain` outside `.orchestrator/` is byte for byte the same at the end as at the start (57 lines), and the SHA-256 of all 67 modified or untracked files is unchanged (`evidence/git-status-start-outside.txt`, `evidence/git-status-end-outside.txt`, `evidence/sha-start.txt`, `evidence/sha-end.txt`). No git write was run. Inside `.orchestrator/`, I wrote only this task's folder: `PROGRESS.md`, `RESULT.md`, `evidence/`. The folders of tasks 13, 14 and 15 appeared during my run; they are not mine.

Processes: I started one `hourglassd` (four times, after each stop of my own) and one far end, on ports 18480 to 18484, and stopped both; nothing of mine listens now. The owner's instance on 8080 was never touched and is still running.

## Commands run

- `./ci.sh` (exit 0, all cached); `go test -count=1 -json ./...` six times in all (exit 0 each); `bazel test //ui:test --nocache_test_results` (pass); `go test -count=1 -v -run TestDEP5_ ./...` (pass).
- `go build ./cmd/hourglassd` into the scratch folder; the attack driver (`attack.py`, `attack2.py`) against it.
- `go test -count=1 -overlay ... -run TestT12_ -v ./internal/api` (the panic case; 4 subtests pass; nothing written into the repository).
- 18 temporary edits through `brk.py`, each followed by `go test -count=1` on the packages concerned and a restore from the copy with `cmp`.
- `go test -count=1000 -run '^TestDEP28_ShutdownCancelsACallInFlight$' ./internal/app`; the same with `-race -count=300`.
- `bash tools/check_core_generic.sh` (exit 0); read-only `git diff HEAD`, `git status`, `git ls-files`, `git grep`.

The harness, logs and the scratch database are in `/private/tmp/claude-501/s/289471984867/scratchpad/t12/` (`farend/main.go`, `lib.py`, `attack.py`, `attack2.py`, `brk.py`, `brk2.py`, `brk3.py`, `overlay/`, `run/`, `breaks/`, `loops/`). That folder is not durable; the small records that hold no test secret are copied to `evidence/`.

## Confidence and gaps

- **High** that the value as given, and its JSON-, HTML- and URL-escaped forms, reach only the receiver: two independent searches agree (the authors' in-process test with its own receiver, and mine against a real process with the real webhook hook), and removing either protection turns named tests red.
- **High** on the test counts and on "no test failed even once" in six uncached runs of the Go suite.
- **High** that nothing outside `.orchestrator/` differs from the start.
- **Medium** on finding 5's scenario: reasoned from the code (the id is taken before the call), not run.
- **Medium** on the cause of the old flakiness: I read the fix and could not make the fixed test fail in 1,300 runs, but I did not reproduce the old failure.
- My search works on runs of 6 and 8 characters; a form that breaks every such run (the "spaced out" echo, numeric character references) was caught by reading the response, not by the search, so a stored copy of such a form in a place other than `deployment_calls` would have been missed by the search alone. I read `deployment_calls`, the log's "deployment call" lines and the event rows directly for those cases and saw none.
- The first run of my break script crashed after it had restored the file (shown by `cmp` and the checksums); the first attack run stopped when my driver used up local ports. Both were faults of my tools, fixed and rerun; neither touched the product.
