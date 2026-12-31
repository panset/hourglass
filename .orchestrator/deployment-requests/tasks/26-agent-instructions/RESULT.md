# Result: 26 agent instructions

Status: done, 2026-12-31. `docs/integrating-with-an-ai-agent.md` is written, about 9,000 words in nine sections. It has not been followed on a running stack: that is task 27.

Files changed: `docs/integrating-with-an-ai-agent.md` (new); one line and a blank in `docs/integrating.md` (first paragraph of "Carry out deployment requests"); one list item in `README.md` ("Documentation"). No git writes, no stack, no build, no suite.

`EX` is `tasks/21-docs-integrating/examples/`. "Read" means read in the code, not run by me. Line numbers are of the working tree of 2026-12-31, while task 25 was editing.

## Section 3: where each statement was checked

| Statement | Checked in |
| --- | --- |
| Submit: POST, content type, event header, body and member names | EX `05-submit.txt`; undeploy `11-undeploy.txt`; `pkg/hourglass/deployment.go` (`MarshalJSON`) |
| An id is never used twice; 0 for a test | `internal/store/deployments.go:239`; EX `03-test-request.txt` |
| Signature over the raw body, lower-case hex, absent without a secret | `hooks/webhook/webhook.go` (`post`, from line 176); EX `06-signature.txt` |
| The signature example (461 bytes) | Computed by me; the document's own Python function, extracted from the document, accepts it, and refuses a changed byte, another secret and a missing header |
| 2xx only, no redirects, `accepted` required, 64 KiB | `webhook.go:223`, `:121`, `:249`, `:69`; EX `04-replies.txt` |
| A wrong signature answered 401: "not delivered", reason `status` | `webhook.go` (`ReceiveDeploymentRequest`), read; the recorded case is a 503 (EX 04) |
| 30 seconds; the five reasons; no second try | `internal/deployments/deployments.go:23`, `:190` on; EX 04 (`timeout`, `unreachable`, `status`, `invalid_reply`); `certificate` read only |
| Texts cut at 500; unknown field keys dropped; an undeploy has no fields | `deployments.go:140-153` |
| A refused request is not stored | EX `12-developer-refused.txt` |
| Events: one after another, 30 s each, at most once | `internal/events/events.go:243`, `:22` (read) |
| The two request events pass `types` | `webhook.go:205` (read); seen in EX 08, 09 (task 23 says that stack leaves them out of `types`) |
| `due` within 10 s; not sent for a request for now | requirement DEP-13; `internal/deployments/schedule.go`; EX `09-due.txt`, `13-overdue-cancel.txt` ("due events received: 0") |
| `cancelled` and its seven reasons | EX 08 (`replaced`), 13 (`holder`), 14 (`hold_released`), 15 (`not_stored`), 17 (`hold_releasing`), 19 (`admin`); `hold_transferred` read: `internal/holds/transfer.go:177` |
| `hold.releasing` before its `cancelled`; `cancelled` before `hold.released` | EX 17, 14; `internal/holds/holds.go:493` on |
| A transfer sends `hold.transferred` and no `hold.released` | `internal/holds/transfer.go:196` (read) |
| Which requests can be cancelled when; a running one survives `hold.releasing` | `internal/deployments/access.go:147`; `internal/store/deployments.go:423`; EX 17, 19 |
| Release waits for teardown only with the setting on and after a good poll | `internal/holds/holds.go:423` (read) |
| `poll.failed` has null `user`, `setup`, `hold` | `internal/collector/collector.go:319`; `pkg/hourglass/event_json.go:29` (read) |
| The read: every member, `overdue_after_seconds`, `secret_given`, `mode` off with open requests | EX `07-read.txt`, `09-due.txt`, `13`, `16-turned-off.txt` |
| Status: body, answer, limits, message cleared, resolved kept, refusals | EX `10-status.txt`; `internal/deployments/status.go:114-195` |
| `failed` can be reported straight from `due` | EX 16 (request 9); `internal/store/deployments.go:382` |
| `in_progress` is accepted again | EX 10 |
| A 404 shortly after accepting | Read: the row is stored after the answer (`requests.go`, `Submit` then `store`). The 2 minutes are the guide's rule, not a limit in the code |
| Deployments report: complete set, null refused, names, `unknown`, `stale_report`, expiry | `internal/api/handlers_integration.go:113-185`; `internal/reported/reported.go:149-182` (read). The answer shown is a sample built from the struct |
| Pressure report; both reports needed for a poll | `handlers_integration.go`; `providers/reported/reported.go` (read); task 23's run needed both |
| State: members used, `last_ok_at` null until the first good poll | `handlers_integration.go:187-320` (read); the example is a trimmed sample |
| "It is not known yet ..." after a success and after a start | `requests.go:380-415`; seen in task 23, finding 3 |
| Release after an undeploy, by the poll that sees both | EX 11; `internal/collector/collector.go:765`; `store/deployments.go:458` |
| Test request: null setup and hold, action always deploy, works while off, stores no request | EX 03; `internal/deployments/testrequest.go:41-60` |
| Redaction, and what it cannot find | EX 04, `18-short-secret.txt`; `internal/deployments/redact.go` |
| Answer kinds, 500 characters, trimming, missing keys (section 4) | `internal/deployform/answers.go:86-160`; EX 05 |

## Section 6: where each rule comes from

| Rule | Basis |
| --- | --- |
| 1 Deploy only on request | Guide, "What changes in your service" |
| 2 Only after 200 | Guide, rule 1 as task 25 reworded it; `status.go:135-145`; EX 07 (409 before the time) |
| 3 At most once | EX 10 (`in_progress` twice: 200 twice). A second `due` event after a failed commit is inference (`schedule.go`, task 23 finding 6) |
| 4 Cancelled or replaced | EX 08, 13; the old request stands until the new one is stored: `requests.go:253-290` (read) |
| 5 Secrets | DEP-5; `answers.go:166` (`Keep`) |
| 6 Signature | `webhook.go` (`post`) |
| 7 Time | EX 04 (30001 ms) |
| 8 Always an end | EX 19; `access.go:147` |
| 9 Words of a failure | UI: `ui/src/pages/setups/DeploymentStatus.tsx` |
| 10 No half-built setup | Inference from `requests.go:380-399` and `access.go:124`: Deploy is offered only when the setup is not reported, Undeploy only when it is |
| 11 Restart | Events are in memory, dropped at shutdown (`events.go`, `Close`) |
| 12 When unsure, nothing | Guide, "If you are an AI agent" |

Advice of mine, not behaviour of Hourglass: the five local states and the recovery table, the lease between copies, hold ids compared before a teardown (ids only grow: `migrations/0001_init.sql:56`, AUTOINCREMENT), a fallback final report after a 400, deployments report before `succeeded` (the guide allows either order; the reason given is inferred from `requests.go:406-417`), timeouts and intervals of the client, the refusal of unknown form keys.

## Read once as the target agent: where I would have had to guess

All closed in the document.

1. What to do when the read shows `in_progress` and my record is only `accepted` (the 200 was lost). Added to the table of step 6.
2. How "no worker is on it" is known with several copies of the service. A lease in the record (step 5).
3. Whether to claim a request that waits behind another job for the same setup. No: ask right before the start (step 5).
4. What to do when the deploy code only starts a job. Save its id and follow it (step 5).
5. Whether the body of an answer to an event matters, and where `setup` is in an event. Said in "The events".
6. A client timeout for calls to Hourglass. 20 seconds suggested (step 1).
7. What the endpoint does when my switch is off, and what happens to open requests. Step 1.
8. After `hold.releasing` or `hold.released` during a running request: report its end or not. The first yes, the second no (step 7).
9. Whether to send the deployments list when the provider is not `reported`, and whether pressure still matters then. Said in "How Hourglass learns what is deployed".
10. What answer a bad signature gets, whether a read must come before the start, and why a request is refused right after a start: task 23's findings 1 to 3. All three are answered.
11. Which button to press in the Acquire dialog, and that Testing needs Apply. Section 7.

12. What to do when the answer to a read is older than the store: a request started meanwhile is not in it, and one just closed still is. Two rows and a sentence in step 6.

## Commands run

- A Python script over the document: every anchor resolves in the document or in `docs/integrating.md`; the file behind the one other link exists (`e2e/README.md`); every complete JSON block parses; the signature example verifies; the banned word and "customer" occur 0 times.
- Reading and searching only, otherwise.

## Confidence and gaps

For the verifier, on a running stack:

1. The table "Check it against a real Hourglass", all 13 rows. The wording of the pages was read in `ui/src/pages/`, not seen in a browser. Rows 10 to 13 were not recorded as one sequence.
2. A 401 from the receiver: what the developer and the admin's test request show.
3. The 404 with `not found` on a Hourglass older than v1.10.0 (read in `internal/api/api.go:151`, for the current code).
4. The restart cases of step 6, in particular a crash between `claimed` and `started`.
5. `hold_transferred` for a request in progress.
6. The trial stack through `e2e/README.md`: task 25 was changing the script while I wrote.

Not certain:

- `v1.10.0` as the first version with the feature is from INTENT.md, phase C; the tag does not exist yet.
- The links go to `github.com/panset/hourglass/blob/main/`, because the file is handed over alone. They work once `main` is pushed; I did not open them.
- I was not given the customer names to search for. The document uses only the names the brief allows and the `size=large` label of the repository's samples.
- The document says to test with a lower poll interval on a trial instance; the first interval after a change of the setting can still be the old one (`e2e/README.md` says so of the first poll).
