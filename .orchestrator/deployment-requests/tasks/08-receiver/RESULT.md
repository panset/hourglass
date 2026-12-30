# 08 The receiver and the test request: result

Status: **done**. `./ci.sh` exits 0: "Executed 27 out of 43 tests: 43 tests pass" (Bazel targets; the rest were cached).
`go test ./... -count=1`: 936 top-level Go tests ran, 2402 with subtests; none failed or skipped. UI: 520 tests in 32 files.

## What was built
- **Interface** `pkg/hourglass/deployment.go`: `DeploymentReceiver`, `DeploymentCall` (its JSON is the body on the wire),
  `DeploymentRequest`, `FieldAnswer`, `DeploymentAnswer`, `ReceiverError{Reason, HTTPStatus, Detail}`, the five reasons.
- **Webhook** `hooks/webhook/webhook.go`: `deployment_requests: true` makes the hook the receiver. The body of a 2xx decides;
  a non-2xx body is not read. Its errors hold a reason and a status code only.
- **Call path** `internal/deployments`: `Service.Call`: 30 seconds, also when the receiver ignores its context; the context
  belongs to the process. Every error is reduced to a known reason and a code. It writes the `deployment_calls` row.
- **Redaction** `internal/deployments/redact.go`: finds every occurrence of every secret first, then replaces, then cuts.
  It also finds a secret JSON-, Go-, HTML- or URL-escaped, or without the space around it.
- **Fake and suite** `pkg/hourglasstest`: `FakeReceiver`, `TestDeploymentReceiver`.
- **Start and stop** `internal/app/app.go`: two receivers stop the start before the database is opened, and both are named.
  A shutdown cancels calls in flight before it waits for HTTP, so the row is still written.
- **Route** `POST /api/v1/admin/automation/test-request` (`sendTestRequest`); 64 routes. The body is `{"answers": {...}}`.

## Existing test lines changed
- `internal/api/router_test.go`: route count 63 to 64.
- `internal/api/permissions_test.go` (`probeOps`, `probe`, `permExtraCover`) and `contract_test.go`: additions only.
- `internal/api/testenv_test.go`: every test backend now has a `FakeReceiver` (option `noReceiver`); it gets no events.

The `TestDEP30_*`, `TestDEP24_*` and `TestDEP23_*` tests pass unedited.

## Tests, and how each was seen to fail
The breaks ran through `go test -overlay`, so no repository file was altered.

| Test | Break that turned it red |
| --- | --- |
| `TestDEP21_SubmitBodyAndSignature` (webhook) | No signature; a preset under another name; `replaces` dropped |
| `TestDEP21_TestRequestIsMarked` (webhook), `TestDEP28_TheReceiverGetsAMarkedTest` (api) | The mark dropped on the wire; dropped by the service |
| `TestDEP28_TestRequestStoresNothingAndNeedsNoHold` (api) | A request id drawn for a test |
| `TestDEP28_OutcomesAcceptedRefusedAndEachNotDeliveredReason` (webhook, api) | Any 2xx accepts; status ignored; no size limit; certificate as unreachable; body put in the error; reason lost |
| `TestDEP28_FailedCallCarriesItsStatusCode` (api) | `http_status` left out; the row's "HTTP 502" replaced |
| `TestDEP28_WorksForTheLocalAdminInEveryMode` (api) | Refused while off; the local admin refused |
| `TestDEP5_ReceiverEchoIsRedacted` (deployments) | No redaction; cut first; field messages left out; only the raw form looked for; one secret after another; panic value logged |
| `TestDEP5_SecretReachesOnlyTheReceiver` (api) | No redaction; panic value logged |
| `TestDEP5_SigningSecretInAReplyIsWithheld` (webhook) | The check removed |
| `TestDEP21_TwoReceiversRefuseTheStart`, `TestDEP28_ShutdownCancelsACallInFlight` (app) | Two allowed; no cancel at shutdown |
| `TestDEP28_OnlyAnAdminSendsATestRequest`, `TestDEP28_AnswersAreCheckedBeforeTheCall` (api) | Open to every role; answers not checked |
| `TestCallLogsEveryAttempt`, `TestCallEndsAtTheLimitEvenWhenTheReceiverDoesNot` (deployments) | No row; the limit not enforced |
| `TestDEP21_ReceiverAlwaysGetsTheDeploymentEvents` (webhook) | The `types` filter applied |

New without a break of my own: `TestDEP5_NothingTheServiceRepeatsLeavesTheCallPath` (webhook, over real HTTP),
`TestDEP28_ADisconnectDoesNotCancelTheCall`, `TestDEP28_NeedsASavedFormAndAReceiver`, `TestCloseCancelsTheCallInFlight`,
`TestFindReceiver`, `TestDEP21_OnlyAMarkedHookIsAReceiver`, and the conformance runs. `TestDEP21_BrokenReceiverIsCaught`
gives four of the suite's five checks a broken receiver; the check on concurrent use has none.

## Decisions for the orchestrator
1. **A test request is not audited.** Design F lists "test request" among the admin audit entries; design G says it stores
   the call row "and nothing else", and DEP-28 that nothing is stored. I followed G and DEP-28. The call row names the admin.
2. A panic is logged as `invalid_reply`, and a call cancelled by a shutdown as `timeout`: none of the five reasons fits.
3. An error that is no `ReceiverError`, or has an unknown reason, is `timeout` when the time is up, else `unreachable`.
4. An accepted reply's `message` and `fields` are dropped. An empty refusal gets "Automation did not accept this request."
5. Shown messages are cut at 500 characters (the limit of a status message in A5), the stored one at 200.
6. A reply over 64 KiB is `invalid_reply`. Members the service adds to the reply are ignored.
7. No form or no receiver: 409 `not_configured`, with a message that names what is missing.
8. Refused answers: 400 `validation`, `field` `answers.<key>`, all messages in `details.fields`. A key the form does not have
   is not repeated, because a misplaced secret could be that key.
9. The result always has `message`, `fields` and `reason` (null or empty where they do not apply); `http_status` only with `status`.
10. A reply text that contains the webhook's signing secret is replaced whole by `[redacted]`.
11. A call row that cannot be written is logged as an error and does not change the call's outcome.
12. The body has no `form_revision`: the answers are checked against the form saved now.

## For the next tasks
- **09**: `Service.ReceiverName() (name, ok)`; `store.LastDeploymentTestCall` and `ListDeploymentCalls`. In tests:
  `backend.receiver`, `backend.deploy`, `backendOpts.noReceiver`, `saveForm`.
- **10**: `Service.Call(kind, call, form) Result`, with `ToAnswers(clean)` for the answers, an empty form for an undeploy, and
  the id from `NextDeploymentRequestID` in `Request.ID`. It writes the row, so do not write another. It takes no context.
  `decodeAnswers` and `answersRefused` in `handlers_automation.go` read and refuse answers without quoting them.
  `backendOpts.callTimeout` shortens the 30 seconds.
- **10**: the webhook receiver already passes `deployment_request.*` events whatever `types` says, and leaves the far end's
  body out of their errors, which `event_deliveries` stores. Add the two types to `EventTypes()` only.
- **21, 22**: `deployment_requests`, the 64 KiB limit and the wire form are in the package comments; `docs/` is untouched.

## Files changed
- New: `pkg/hourglass/deployment.go`, `internal/deployments/{deployments,redact,testrequest,deployments_test}.go` and its
  `BUILD.bazel`, `hooks/webhook/deployment_test.go`, `internal/api/test_request_test.go`, `internal/app/receiver_test.go`
- Changed: `hooks/webhook/webhook.go`, `pkg/hourglass/{doc,event_json}.go`, `pkg/hourglasstest/{conformance,doc,fakes,hourglasstest_test}.go`,
  `internal/app/app.go`, `internal/api/{api,routes,handlers_automation}.go`, `internal/api/{contract,permissions,router,testenv}_test.go`,
  `api/openapi.yaml`, `ui/src/api/schema.gen.ts` (regenerated), and the `BUILD.bazel` files Gazelle wrote

## Commands
`npm run gen:api`; `bazel run //:gazelle`; `tools/check_core_generic.sh` (OK); `go test ./... -count=1 -v`; `go test -race` on the
new tests; `npx vitest run`; the breaks; `./ci.sh`. No git writes; ports 8080 and 8081 not used.

## Confidence and gaps
- **Not redacted:** a secret the service splits across messages, shortens itself, or encodes another way (base64, other
  letter case). The design asks for "every secret value"; a partial or transformed one is not found.
- A very short secret is redacted wherever its characters occur, so a one-character secret makes a message hard to read.
- A receiver that ignores its context leaves its goroutine running after the 30 seconds; nothing can stop it.
- The `submit` and `change` kinds are tested on `Service.Call` only; their routes come with task 10.
- `testdata/upgrade-v1.1.0/` still holds the `-shm` and `-wal` files task 04 reported. I left them alone.
