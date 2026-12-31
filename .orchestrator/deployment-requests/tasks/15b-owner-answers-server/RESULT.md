# 15b result: done

Date: 2026-12-30. All six points are in the tree. The first report was partial: point 3 and one assertion in
`hooks/webhook` waited as patches for the orchestrator's word. That came, the patches are applied (and deleted), and
three descriptions in `api/openapi.yaml` were brought into line.

## For the orchestrator: one test failed once, and not again

`TestUPG4_ApplicationStartsOnV161DatabaseMigratesAndRestartsClean` failed in one of my full `go test` runs with
"database is locked (5) (SQLITE_BUSY)" at `internal/app/upgrade_v161_test.go:196`, after the restart. It then passed 8
times in a row alone, in the next full run, and in Bazel and `ci.sh`. This task did not touch `internal/app`. The
helper that failed, `dumpTables` (`upgrade_v110_test.go:54`), opens the file with no busy timeout, so this appears to
be a timing problem in the test. I did not prove that, or check whether it is older than this task.

## What was done

| Point | Change | Test | Deliberate break that went red |
| --- | --- | --- | --- |
| 1, D146 | New query `LastDeploymentResults` (`internal/store/deployments.go:323`), used only by the admin's list (`internal/deployments/access.go:135`) | `TestDEP16_AChangedRequestIsNotTheLastResult`: the verifier's case, a holder's cancel, a request ended with its hold | The list back on the old query: the new test. Leaving out every cancelled request: the two older `TestDEP16_` tests |
| 2, D147 | The call row takes no text of the service (`internal/deployments/deployments.go`, `log`); `message` is null for a refusal, "HTTP 502" as before | `TestDEP5_RefusalTextIsNotStored`: reversed and base64, for a submit, a change and a test request; the holder and the admin still read the text | The text stored again: the new test, `TestDEP5_ReceiverEchoIsRedacted`, `TestCallLogsEveryAttempt` |
| 3, D148 | Entry `automation.test_request`, target `automation:test_request`, after `{"outcome", "reason"}` | `TestDEP28_ATestRequestIsAudited`: every outcome and reason, entry compared whole | Answers put in the entry: the new test, `TestDEP5_SecretValueAppearsNowhere` and `TestDEP5_SecretReachesOnlyTheReceiver`. No entry written: the new test and `TestDEP28_TestRequestStoresNothingAndNeedsNoHold`. The reason left out: the new test |
| 5 | The `TestMGR10_` guard exempts by the prefixes `/api/v1/setups/`, `/api/v1/holds/`, `/api/v1/deployment-requests/` | same test | A wrong prefix: red |
| 6 | `TestDEP17_AReportedStatusChangesNoCharge` (`internal/api/deployment_status_test.go:462`): reports through the route; hold, samples and ledger equal a twin's | same test | A success that marks the hold deployed, and one that releases it: both red |

- **Other readers of the old query** are unchanged: the deployed check on submit (`requests.go:381`) and what the API
  offers (`access.go:64`). They ask whether the last ended request is a success no poll has followed yet. They look at
  the phase, so a `replaced` row only ever means "no".
- **Panics.** The named one (`deployment_access_test.go:794`) now fails cleanly. The same break also made
  `TestDEP14_SetupsSayWhyARequestEndedAndWhetherItIsConfirmed` panic, so I gave it the same treatment (`:854`), which
  the brief did not name. With the releasing break, all four tests now report their failures and nothing panics.

## Existing assertions edited

The stored text of a refusal (point 2, D147), in `internal/deployments/deployments_test.go`:
- `TestDEP5_ReceiverEchoIsRedacted`, each echo (line 118): stored message was the redacted text, now refused and empty.
- The same test, "across the cut" (line 128): stored length was 200, now 0. The 200-character limit is gone, so the
  loop runs around the cut at 500 only.
- `TestCallLogsEveryAttempt` (line 198): the refused row had Hourglass's default sentence, now no message.
- `TestDEP5_NothingTheServiceRepeatsLeavesTheCallPath/a_refusal` (`hooks/webhook/deployment_test.go:247`): the
  expected stored text was `no: [redacted]`, now empty. Same reason; allowed by the orchestrator.

One for point 3 (D148), allowed by the orchestrator:
- `TestDEP28_TestRequestStoresNothingAndNeedsNoHold` (`internal/api/test_request_test.go`): `audit_log` is left out of
  the comparison before and after. Instead the test asserts exactly one new entry, whole, so no answer fits in it.
  Every other table but the call row is still compared, so a stored request, schedule or hold still fails it.

Changed in form, not in what they accept today: the MGR-10 guard (point 5) and the two unchecked type assertions
(point 6). The upgrade tests and `TestDEP25_WholePathWithAScriptedService` are unedited and pass.

## Design sentences (`docs/design/deployment-requests.md`)

| Line | Before | After |
| --- | --- | --- |
| 427, section E | "`message` is at most 200 characters, redacted before it is cut (F)." | "`message` is never the service's text: the row of a refused call says only that it was refused (D147, F)." |
| 444, section F | "...replaced by `[redacted]` before the text is cut to length, shown, stored or logged." | "...replaced by `[redacted]` before the text is cut to length and shown to the person who typed the answers. Neither text is stored or logged: the row of a refused call says only that it was refused (D147)." |
| 468, section G | "stores a `deployment_calls` row and nothing else." | "stores a `deployment_calls` row, writes an audit entry (`automation.test_request`: who, when and the outcome, never an answer; D148) and stores nothing else." |
| 469, section G | "Every open request, and the last ended request per setup:" | "Every open request, and the last result per setup, which is its last ended request, leaving out one that was only changed (`replaced`, D146):" |

Line 427 is in section E; the brief says "F or G" but also "wherever the stored text of a refused call is described".

## For the UI tasks

- Request table: an ended row never has `end_reason` `replaced`. A setup whose only ended requests were changed has none.
- Latest calls and `last_test`: `message` is null for a refused call. Only a call that ended with a status has one.
- The test request's own response is unchanged and still has the service's text and field messages.
- The audit log has a new action, `automation.test_request`.

## Commands and outcomes

| Command | Outcome |
| --- | --- |
| `./ci.sh`, once | exit 0; 43 of 43 targets pass, the UI ones included |
| `bazel test //internal/... //pkg/... //hooks/... //tools/...` | 26 of 26 targets pass |
| `go test -count=1 -json` on the same trees, last run | 909 top-level and 2416 subtests pass, 0 fail, none skipped |
| The same, the run before | 908 pass, 1 fails: the test named at the top |

The three breaks of point 3 were made in the tree and restored (checksum equal). Those of the other points were made
in a scratch copy, because another agent is working in the tree.

## API descriptions (`api/openapi.yaml`)

Text only: the description of the test request (audit entry added), the summary and description of the admin's list
(last result, `replaced` left out), and the description of a call's `message` (null for a refusal).
`ui/src/api/schema.gen.ts` was regenerated with `npm run gen:api`. With comments removed, the file is identical to the
one before, compared with the TypeScript printer.

## Files changed

`internal/store/deployments.go`; `internal/deployments/access.go`, `deployments.go`, `testrequest.go` (a comment),
`deployments_test.go`; `internal/api/admin_common.go`, `handlers_automation.go`, `test_request_test.go`, `deployment_access_test.go`, `deployment_list_test.go`,
`deployment_secret_test.go`, `deployment_status_test.go`, `manager_roles_test.go`; `hooks/webhook/deployment_test.go`;
`api/openapi.yaml`; `ui/src/api/schema.gen.ts` (generated); `docs/design/deployment-requests.md`;
this folder. The changes to `internal/api/BUILD.bazel` and `testenv_test.go` were there before this task.

## Confidence and gaps

- The cause of the one failure at the top is not established.
- A test request whose audit entry cannot be written answers 500 although the service was called. No test covers that.
