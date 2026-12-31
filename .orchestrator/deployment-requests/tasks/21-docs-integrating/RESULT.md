# Result: 21 docs-integrating

Status: done. 2026-12-31.

## What was done

`docs/integrating.md` has a sixth job, "Carry out deployment requests", and the rest of the guide was brought into line with it. 19 examples were run on a fresh stack in one run (`examples/run-all.sh`); each has its commands (`NN-*.sh`) and raw output (`NN-*.txt`). One line of `e2e/README.md` was corrected.

### Anchors of the new sections (for `docs/extending.md`, `docs/deploying.md`)

- `integrating.md#carry-out-deployment-requests` (the whole job; the one to link to)
- `#what-changes-in-your-service`, `#what-an-admin-sets-up`, `#the-request-you-are-asked-to-accept`, `#accept-or-refuse`, `#read-the-open-requests`, `#report-how-it-goes`, `#changes-cancels-and-the-two-events`, `#rules-for-doing-the-work`, `#undeploy-and-release`, `#one-request-from-start-to-end`
- `#the-five-jobs` is now `#the-six-jobs`; no document linked to the old one.

### The design's deliverables, item by item

| Item | Section |
| --- | --- |
| What an admin sets up first; the receiver flag; the two scopes | What an admin sets up |
| Submit call, body, signature, the reply that decides | The request you are asked to accept; Accept or refuse |
| The two events | Changes, cancels and the two events; React to events |
| The read; the status report with every refusal | Read the open requests; Report how it goes; Errors |
| Worked example with the owner's sample form | One request from start to end; the form table; all examples |
| Real once listed; `in_progress` first; 2 minutes; 404 = try again | Rules 1 and 3; the refusals table |
| Key by `id`; keep a change beside the old request | The request...; Changes, cancels... |
| Missing from the read = ended; secrets until the end, never in a message | Rules 3 and 4; Secrets |
| Plain 200 is no acceptance | Accept or refuse |
| Weight only while deployed | Undeploy and release; Report weights; Checklist |
| `not_configured` = the setting is off; `request_ended` after a retry | Read...; Report how it goes; rule 7 |
| "Deploy on `hold.acquired`" and "held, not deployed: deploy it" replaced | What changes in your service; React to events; Reconcile; The full lifecycle; Verify; Checklist |
| Notes of the brief: empty `username`, redaction, shutdown = timeout, `due` may be ignored, change = new request, test request, 2xx | The request...; Secrets; Accept or refuse; Changes...; What an admin sets up |

## Lists and limits, checked against the code

| Statement | Code |
| --- | --- |
| Scopes | `internal/auth/service.go:50-51`; one route each `internal/api/routes.go:126-127` |
| Event types | `pkg/hourglass/events.go:23-24`; the submit type `pkg/hourglass/deployment.go:35` |
| Events reach the receiver whatever `types` says | `hooks/webhook/webhook.go:205`; seen: the example stack leaves both out of `types` (`examples/stack.sh`), 08 and 09 |
| Phases | `internal/store/deployments.go:33-38` |
| End reasons | `internal/store/deployments.go:43-48`; `not_stored` `internal/deployform/request.go:19` |
| In progress survives `hold_releasing` | `internal/store/deployments.go:423-430`; example 17 |
| `cancelled` before `hold.released` | `internal/collector/collector.go:784-799`; example 14 |
| Answer kinds | `pkg/hourglass/deployment.go:63-67`; blank, hidden and trimmed answers `internal/deployform/answers.go` (`CheckAnswers`, `checkAnswer`) |
| 500 characters: answers; messages and resolved values | `internal/deployform/validate.go:30`; `internal/deployments/deployments.go:25`, `status.go` (`Report`, `checkResolved`) |
| 30 seconds | `internal/deployments/deployments.go:23`; example 04 (30001 ms) |
| 2xx, 64 KiB, no redirects, `accepted` required | `hooks/webhook/webhook.go:223`, `:69`, `:120`, `:249`; examples 04, 18 |
| Not-delivered reasons; shutdown is a timeout | `pkg/hourglass/deployment.go:79-83`; `hooks/webhook/webhook.go` (`transportReason`) |
| Only one receiver | `internal/deployments/deployments.go:48` |
| No event after a call that was not delivered | `internal/deployments/requests.go` (`Submit`, last return; `notStored` is reached only after an accept) |
| Id never reused | `internal/store/migrations/0012_deployment_requests.sql:20-22` |
| Overdue after 600 seconds | `internal/deployform/request.go:14`; example 13 |
| Due within 10 seconds | `internal/deployments/schedule.go:15`; example 09 |
| Holder cancels while scheduled or overdue | `internal/deployments/access.go:147`; examples 13, 19 |
| Fields of the read and of a status | `internal/deployform/request.go` (`Request`, `ServiceRequest`, `RequestStatus`); example 07 |
| Mode `off` while requests are open, else 409 | `internal/deployments/status.go` (`OpenRequests`, `RequireReportable`); example 16 |
| Refusals of a report and their order; `resolved` last | `internal/api/handlers_integration.go:403-435`, `internal/deployments/status.go` (`Report`); examples 01, 07, 10, 16 |
| 2 minutes ahead | `internal/reported/reported.go:24` |
| Ended requests forgotten after 90 days | `internal/collector/collector.go:37`, `:222`; the latest request of an active hold is kept (D138) |
| Redaction forms | `internal/deployments/redact.go`; examples 04, 18 |
| Release after an undeploy | `internal/store/deployments.go:458`, `internal/collector/collector.go:581-586`; example 11 |
| Nobody can ask until the next poll after a success | `internal/deployments/requests.go` (`Deployed`) |
| `poll.last_ok_at` is when the poll started | `internal/api/handlers_integration.go:265-268`; `internal/collector/collector.go` (`RunOnce`, "one poll at T") |

"Within 2 minutes" for a 404 and for dropping a request is the design's rule for the service; no code enforces it. "Read every 10 to 60 seconds" is advice written here, not a limit.

## Findings

1. **`e2e/integration-stack.sh` ignores the `E2E_*_PORT` variables**; only `e2e/run.sh` reads them. Run as it is, it publishes 8080 and 8081, and it signs in to whatever answers on 8080. The brief assumes that the variables work. I did not run it directly: `examples/stack.sh` runs a generated copy with the override files `e2e/run.sh` uses. Worth fixing in the script (not in my scope).
2. Design C1 says "the service answers `200`"; the code takes any 2xx (`hooks/webhook/webhook.go:223`, D151). The guide says 2xx; a 202 was run (example 18).
3. Design, Compatibility, says "the guide already tells a receiver to ignore types it does not know". It did not: it said so for roles and ledger types only. Added to "React to events" and to "If you already run an integration".
4. Design C1's sample `hold` has four fields; the code sends eight, as in every event. `data.request` of an event also holds `user`, `setup` and `hold`. The guide shows the real bodies.
5. A status report whose body is valid JSON but not an object answers ` must be of type api.deploymentStatusRequest`, with an empty field name and a Go type name (seen while writing example 10, not kept as an example; `internal/api/helpers.go:80-82`, shared by every route that uses `decodeJSON`). Cosmetic.

Nothing was found that the requirements ask the guide to describe and the product does not do.

## Choices made here

- The guide tells the reader that `in_progress` is accepted again for a request already in progress, so it is not a lock (example 10). The design does not mention it, and two workers or a restart would start twice.
- After an undeploy that keeps the hold, the guide says to keep the weight until a poll has seen the setup gone, so that the last interval is charged at the reported weight; then to leave it out (DEP-17).
- The guide's rule for the testing stage is the design's default: from the moment the webhook is the receiver, the service deploys only on request. The guide adds: mark it when testing is about to start.

## How the examples were pasted

From the last complete run. JSON was only re-spaced; the generator checked that each full body equals the received one. Shortened: the `cancelled` event (`{...}`). The token never appears (`$HOURGLASS_TOKEN`), and the password is the invented `example-not-a-password`. Signature: that of the pasted submit's original bytes, made with the stack's fake secret. Request ids in the URLs are the run's own.

To run again: `STATE=<new empty directory> examples/run-all.sh` (about 15 minutes; needs Docker and the images from `deploy/load-images.sh hourglass-e2e hourglass-vcsim`). It overwrites the `.txt` files unless `OUT` names another directory. Ports: 28080, 28081, 28990, 28091, 29100.

## Commands and outcome

- `deploy/load-images.sh hourglass-e2e hourglass-vcsim`: exit 0.
- `examples/run-all.sh`: 19 of 19 examples ran (an earlier complete run had 17); everything stopped, the stack's volume removed.
- `./ci.sh`: see the last line of `PROGRESS.md`.
- 8080 and 8081: the same two listeners before and after, by process id.

## Files changed

`docs/integrating.md`, `e2e/README.md` (the `E2E_STEPS` example and its sentence), this folder.

## Confidence and gaps

- Not run, read in the code only: the reasons `certificate` and `hold_transferred`, a shutdown during a call, two receivers, a body over 64 KiB, and the 90 days.
- That a late accept is not followed by an event was read in the code; the timeout itself was run with a test request.
- The verification step 8 and the checklist lines are instructions; their parts were run as examples, not as one manual pass.
