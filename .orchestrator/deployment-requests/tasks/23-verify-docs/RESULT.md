# Result: 23 verify-docs

**DEP-26: met.** A service written from `docs/integrating.md` alone carried a deploy request to "succeeded" twice (once started by the event, once by the read), and no false statement was found in the six documents or in D145 to D160.

**20b: pass.** The six fixes do what their brief asks, the two deliberate breaks go red, no product code changed, and the full scenario passes with them: 36 of 36 steps ok, none failed, none skipped.

Status: done, 2026-12-31. Findings: 9, none blocking. I fixed nothing.

## Findings

None is blocking. For a document, the sentence is quoted and what is true follows.

1. **Not blocking. The guide does not say what to answer to a call whose signature is wrong.** `docs/integrating.md:621`: "Verify the signature when a secret is configured." The sixth job repeats that the submit is signed as webhooks are. Nothing says which status to return, and for the submit call the answer matters: any non-2xx is shown to the developer as "not delivered" with reason `status` (true, example 04), so a 401 or 403 works. I guessed 401. One sentence would end the guess.
2. **Not blocking. The heading of rule 1 and its body say two things.** `docs/integrating.md:971`: "**A request is real when the read lists it.** Before you start, report `in_progress`, and start only if the answer is `200`." and `:946`: "Not sent for a request made for now: start that one after you accept it". A reader can take the heading to mean that a read must list the request before work starts. What is true: the `200` to `in_progress` is enough and the read is not needed first (run 1, request 3: `in_progress` answered 200 at once after the accept). The body of the rule is right; the heading is the looser sentence.
3. **Not blocking. The guide does not say that a developer's request is refused until the first successful poll after Hourglass starts.** `docs/integrating.md:922` gives only the case after a success: "After a success, nobody can ask for a deploy or undeploy of that setup until the next poll has succeeded." What is also true: right after a start, a submit answers 409 "It is not known yet whether lab-03 is deployed. Try again in a few minutes." (`internal/deployments/requests.go:392`, seen in run 1 before the first poll). It does not change what the service must do; it surprises whoever follows "Verify end to end" on a stack that has just started.
4. **Not blocking. `docs/extending.md` and `docs/deploying.md` link to the guide's file, never to the new section.** `docs/extending.md:5`, `:561`, `:640`, `:763` and `docs/deploying.md:250`, `:605`, `:815` all have the target `integrating.md`; `README.md:13`, `:156`, `:159` have `docs/integrating.md`. The only anchors into the guide that these three files use are `#report-weights`. The anchor `#carry-out-deployment-requests` exists and resolves (`docs/integrating.md:701`). The links work; a reader lands at the top of an 1100-line file. Task 22 says why (it was written before task 21's section existed).
5. **Not blocking. No document tells a reader how to bring up a stack to try a service against, and the one pointer there is does not warn about the ports.** The brief expected the guide to tell its reader to run `e2e/integration-stack.sh`; none of the six documents names that script. `e2e/README.md:79` does: "To bring the same stack up by hand and keep it running, see `e2e/integration-stack.sh`." The section "Other host ports" below it says "set these before `e2e/run.sh`", which is true, but the script ignores all five variables and publishes 8080, 8081, 8091 and 8990 (`e2e/integration-stack.sh:12`, `:16`). A reader who has set the variables and runs the script binds the default ports. One sentence in `e2e/README.md` would do; better, the script could read the variables as `e2e/run.sh:30-31` does.
6. **Not blocking, inference (read, not run). "At most once" appears to have one exception for the `due` event.** `docs/integrating.md:942`: "Like every event, each is sent at most once and never retried". `internal/deployments/schedule.go:38-42` says an event whose transaction then fails is harmless because "the next pass makes the request due again", and the event is handed to an in-memory queue inside the transaction (`internal/deployments/requests.go:86-90`), so after a failed commit the same request appears to get a second `due` event ten seconds later. A service that keys its work on the request id and starts only after a `200` to `in_progress`, as the guide tells it, is not harmed: `in_progress` is no lock (the guide says so), so the checklist's "and only once" is what protects it.
7. **Not blocking, cosmetic (task 21's finding on the error text).** A status report whose body is JSON but not an object answers 400 `validation` with the message " must be of type api.deploymentStatusRequest": an empty field name, then the name of a Go type. Probed: `[]` and `"in_progress"` give that text; `resolved` as a list gives "resolved must be of type map[string]string"; `message: 5` gives "message must be of type string". It is no leak: the text is the name of a type in a public repository, with no data of the installation, no path, no secret and nothing of another request. It comes from the helper every route shares (`internal/api/helpers.go:80`), older than this job. The guide promises no wording for it (`docs/integrating.md:930` gives examples of `validation` messages). Worth a plain "request body must be a JSON object" some day, for all routes.
8. **Not blocking (task 21's findings on the design).** `docs/design/deployment-requests.md:285` says "The service answers `200`"; its line 292 and the code take any 2xx (`hooks/webhook/webhook.go:223`); the requirement speaks of "a non-2xx status" as not delivered (`docs/design/deployment-requests-requirements.md:291`). The guide says 2xx, and a 202 was accepted when run (example 18). The same design section shows a `hold` of four fields (`:277`); the call carries eight, as in every event (seen in `examples-out/05-submit.txt`; the guide's body at `docs/integrating.md:799` is the real one). In both, the guide is true and the design's sample is the shorter one; D151(a) records the first. No requirement is contradicted. The design's header still says the feature is not built (task 22's finding 6); a note there would save the next reader.
9. **Not blocking. Small things outside the six documents.** (a) `tasks/20b-fix-findings/RESULT.md` says `e2e/README.md:77` was not changed and still needs the new variable; it has it now (task 21 edited the line), and it is true: I ran its case without `E2E_PART_RUN` and the run ended non-zero. (b) `ui/src/pages/admin-automation/index.tsx:256` can still show a refusal's text in the checklist; the server stores none since D147, so the branch never runs (task 22 found it too). (c) The values `5.1.1-207` and `5.1.1-3120` remain in `e2e/browser/tests/integration.spec.ts:1961`, `:1977`, `:2155`; they belong to the sample form's scenario, which 20b's brief excludes, and 20b listed them. (d) `checkSound` in `internal/app/upgrade_v190_test.go` still reads without a busy timeout (20b says so); in 980 runs of the test I saw no failure. (e) D160 says the exact text of the seventeen spec-source edits is in `.orchestrator/deployment-requests/tasks/22-docs-rest/RESULT.md`; the file is there and has 17 edits, but its folder is not committed yet, so the row points nowhere until it is.

## Step 1: a service from the guide alone

Written before I opened any code, test, design or the scripted service: `service/service.py` (Python, standard library only, about 300 lines). The stack was started with `tasks/21-docs-integrating/examples/stack.sh`, after I read it: it runs a copy of the stack script outside the repository with the two port override files and the base URL on 28080; `stack.sh config` showed the published ports 28080, 28081, 28091 and 28990 and no other.

| What the guide says | What happened |
| --- | --- |
| The scope command and its output | The same output |
| Read without the scope: 403; with the setting off: 409 `not_configured` | Both as written |
| The setting cannot leave off without a form | 409 `conflict`, "... no form is saved." |
| A test request: `test: true`, id 0, no setup or hold, the admin as user; nothing stored | As written; accepted, and refused with a field message |
| Run 1, by the event: a scheduled deploy, then a change | Request 1 accepted; request 2 with `replaces: 1`; `deployment_request.cancelled` with reason `replaced` for 1; `deployment_request.due` for 2 three seconds after its time; `in_progress` 200; `succeeded` with `resolved` 200; after my deployments report and a poll the hold was deployed and the developer saw the resolved value |
| Undeploy now, with release | `in_progress` 200 at once; `succeeded`; the hold released at the next poll; `hold.released` followed |
| Run 2, by the read (the `due` event ignored) | A scheduled deploy was found `due` in the read and carried to `succeeded` |
| Cancel by the holder | Event with reason `holder`; a late report answered 409 `request_ended` |
| `in_progress` before the time | 409 `conflict`, "This request is not due yet." |
| A secret typed in the form reaches the service and nothing else | The typed value is in the server log of both runs 0 times |

What happened differed from the guide nowhere. Where it left me guessing is findings 1, 2 and 3. Evidence: `service/run1.log.jsonl`, `service/run2.log.jsonl` (no bodies, no secrets), `state/run1-hourglass.log`.

## Step 2: the examples

19 of 19 ran (`examples/run-all.sh` with `OUT` set to `examples-out/`, so the author's files were not overwritten), each with exit 0. 19 of 19 outputs equal the author's after masking times, signatures and durations. 19 of 19 agree with the guide's text in status, body shape, field names and codes. Among them: `invalid_reply`; `status` with `http_status` 503; `timeout` at 30000 ms; `unreachable`; `[redacted]` in a message that repeated the secret; a 202 taken as an answer; `hold_released` before `hold.released`; `hold.releasing` before `hold_releasing`; a request in progress that outlives a pending release; `not_stored`; mode `off` with a request still open, then `not_configured`; an admin's close with reason `admin`, then `request_ended`. The secret is in that run's server log 0 times.

## Step 3: lists checked against the code

All true. "Doc" is where the statement is; "Code" is what makes it true.

| Statement | Doc | Code | Verdict |
| --- | --- | --- | --- |
| 15 event types, in the order of `EventTypes()`; the two new ones last and not vetoable | `docs/extending.md:460-476` | `pkg/hourglass/events.go:23-24` and the list below them | true |
| The submit is a call, not an event (`deployment_request.submit`) | `docs/integrating.md` "The request you are asked to accept"; `docs/extending.md:591` | `pkg/hourglass/deployment.go:23`, `:113-157` | true |
| Seven scopes; the two new ones; none granted by the upgrade | `docs/integrating.md:304`; `docs/deploying.md:252`, `:825`; `docs/ui-notes.md:306` | `internal/auth/service.go:40-57`; `internal/api/routes.go:126-127` | true |
| Six phases | `docs/integrating.md:889`, `:909` | `internal/store/deployments.go:33-40` | true |
| Seven end reasons (`holder`, `admin`, `replaced`, `hold_released`, `hold_releasing`, `hold_transferred`, `not_stored`) | `docs/integrating.md:956-964` | `internal/store/deployments.go:43-50`; `internal/deployform/request.go:19` | true |
| Five reasons for a call not delivered | `docs/integrating.md:843-849`; `docs/extending.md:629-635` | `pkg/hourglass/deployment.go:78-84`; `internal/deployments/deployments.go:190` | true |
| `ReceiverError.HTTPStatus`, for `status` only | `docs/extending.md:635` | `pkg/hourglass/deployment.go:89` | true |
| Eight new error codes (40 in all, 32 at v1.9.0) | `docs/deploying.md:826`; `docs/integrating.md` "Errors" | `internal/api/apierr/apierr.go:47-54`; `internal/deployments/requests.go:26-40` | true |
| Fourteen new routes: 4 for users, 8 for admins, 2 for the service | `docs/deploying.md:826` | `internal/api/routes.go:71-74`, `:112-119`, `:126-127` | true |
| The setting `automated_deployment`: `off`, `testing`, `on`; off by default | `docs/deploying.md:201` | `internal/settings/automation.go:17-28` | true |
| The webhook key `deployment_requests`; at most one receiver or no start | `docs/deploying.md:247`; `docs/extending.md:549` | `hooks/webhook/webhook.go:83`; `internal/deployments/deployments.go:49`; `internal/app/app.go:90` | true |
| The two events reach the receiver whatever `types` says | `docs/extending.md:549`; `docs/integrating.md` "What an admin sets up" | `hooks/webhook/webhook.go:204-221`; seen: the example stack leaves both out of `types` | true |
| 30 seconds for the call, not configurable | `docs/integrating.md:835`; `docs/deploying.md:250` | `internal/deployments/deployments.go:23`; example 04 | true |
| 500 characters: answers, messages, resolved values | `docs/integrating.md:910-912`, `:930` | `internal/deployform/validate.go:24-30`; `internal/deployments/deployments.go:25`; `internal/deployments/status.go:121`, `:147-189` | true |
| 64 KiB for the reply; any 2xx; no redirects; `accepted` required | `docs/integrating.md:845` | `hooks/webhook/webhook.go:69`, `:120`, `:223`, `:249` | true |
| Due within 10 seconds | `docs/integrating.md:946` | `internal/deployments/schedule.go:15`; run 1 (3 s) | true |
| Overdue after 600 seconds | `docs/integrating.md:869` | `internal/deployform/request.go:14`; example 13 | true |
| 2 minutes ahead at most for `observed_at` | `docs/integrating.md` "Report how it goes" | `internal/reported/reported.go:24`; `internal/deployments/status.go:130` | true |
| Order of the refusals of a report; `resolved` checked last | `docs/integrating.md:924-934` | `internal/deployments/status.go:117-189`; `internal/api/handlers_integration.go:403` | true |
| The answer to a report holds only `id`, `phase`, `observed_at`, `received_at` | `docs/integrating.md` "Report how it goes" | `internal/api/handlers_integration.go:393` | true |
| Ended requests kept 90 days, except the latest of a hold still active | `docs/deploying.md:836` | `internal/collector/collector.go:37`, `:222`; `internal/store/deployments.go:578-610` | true |
| The last 20 calls on the admin page | `docs/ui-notes.md` "Automated deployment" | `internal/deployments/availability.go:29` | true |
| Migration `0012`: five tables, two indexes, nothing altered | `docs/deploying.md:823` | `internal/store/migrations/0012_deployment_requests.sql` | true |
| v1.9.0 refuses a database at version 12 | `docs/deploying.md:824`, `:714` | `internal/store/store.go:276` | true (read; the start itself was not run by me) |
| v1.9.0 refuses the config with `deployment_requests` | `docs/deploying.md:824` | `git show v1.9.0:hooks/webhook/webhook.go`, line 82 (`DisallowUnknownFields`) | true (read) |
| "client went away" at info, on every route | `docs/deploying.md:828` | `internal/api/helpers.go:146-151` | true |
| Leaving off needs a form and a receiver; the refusal names what is missing | `docs/deploying.md` "Automated deployment requests" | `internal/deployments/availability.go:92`; seen in step 1 | true |
| Tester rules (an email two people share; a tester who cannot acquire) | `docs/deploying.md`, `docs/ui-notes.md` | `internal/deployments/availability.go:122`, `:148-150` | true |
| `details.reason` for admins only | `docs/deploying.md:826` | `internal/api/handlers_deployments.go:53-54` | true |
| `automation`, `open_request`, `automation_available` are optional additions | `docs/deploying.md` upgrade entry | `internal/api/user_views.go:70-71`; `internal/api/handlers_user.go:898` | true |
| Shutdown order | `docs/extending.md` "`hourglass.Options`" | `internal/app/app.go:336-367` | true |
| `cancelled` before `hold.released`; `hold.releasing` before the `cancelled` it causes | `docs/extending.md` "Events"; `docs/integrating.md:956-964` | `internal/holds/holds.go:175`, `:520-526`; `internal/collector/collector.go:570-590`, `:765`; examples 14, 17 | true |
| Release after an undeploy, by the poll that no longer sees the setup | `docs/integrating.md` "Undeploy and release" | `internal/store/deployments.go:458`; `internal/collector/collector.go:570-590`; run 1 | true |
| Redaction of a repeated secret, escaped forms included | `docs/integrating.md` "Secrets" | `internal/deployments/redact.go:26-40`, `:74`; examples 04, 18 | true |
| The "Show" button on a secret | `docs/ui-notes.md:277`, `:304` | `ui/src/components/DeploymentForm.tsx:328` | true |
| The question before Release, focus on "Keep it" | `docs/ui-notes.md:284` | `ui/src/pages/setups/useRelease.tsx:115-117` | true |
| The status text is the way into the details | `docs/ui-notes.md` "Automated deployment" | `ui/src/pages/setups/DeploymentStatus.tsx:65` | true |
| "Automation" between Settings and Service accounts; read again every 60 seconds | `docs/ui-notes.md:293` | `ui/src/routes.tsx:27-31`; `ui/src/hooks/usePolling.ts:5` | true |
| The 17 test names and steps D1 to D14 cited | `docs/progress.md:244-256` | each name found in the tree; D1 to D14 in `e2e/browser/tests/integration.spec.ts` | true |
| The figures of 2026-12-30 (43 targets, 1020 Go tests, 895 UI tests, 36 steps) | `docs/progress.md:258` | a record of that day; today 43, 1020, 897 (895 and 20b's 2), 36 | consistent |
| The feature paragraph and the out-of-scope line | `README.md:13`, `:164` | the above | true |

Not found: nothing. False: nothing.

## Step 4: decisions D150 to D159

Each lettered point was read in the code. None contradicts a requirement.

| Decision | Points | Is it what the code does? |
| --- | --- | --- |
| D150 form rules | a to e | Yes. `internal/deployform/validate.go:24-30`, `answers.go:67`, `:86`, `:128` |
| D151 what counts as an answer | a to d | Yes. `hooks/webhook/webhook.go:69`, `:223`, `:249`, `:262`; `internal/deployments/deployments.go:25`, `:29`, `:190`. (a) agrees with the requirement's "non-2xx" |
| D152 the setting and the testers | a to e | Yes. `internal/deployments/availability.go:58`, `:92`, `:122`, `:148-150`; `internal/api/handlers_automation.go:363-387`; `internal/store/deployments.go:338-341` |
| D153 submit, change, cancel | a to e | Yes. `internal/deployments/requests.go:249-315`, `:458-477`; `internal/api/handlers_deployments.go:53-54`; (a) seen in example 15 |
| D154 "not known yet" belongs to the setup | one | Yes. `internal/deployments/requests.go:380-392`, `:406` |
| D155 a status report | a to d | Yes. `internal/api/handlers_integration.go:393`, `:403`; `internal/store/deployments.go:370`. For (d): phase, message and time are checked before the lookup, `resolved` after it, which is what the guide says ("resolved comes last") |
| D156 release at the edges, order of events | a to d | Yes. `internal/collector/collector.go:570-590`, `:765`; `internal/holds/holds.go:175`, `:520-526`; (c) seen in example 17. (a) and (b) read, not run |
| D157 "client went away" | one | Yes. `internal/api/helpers.go:146-151` |
| D158 a request that ends while the feature is off | one | Yes. `internal/deployments/requests.go:429-450`; in the known limits of `docs/deploying.md` |
| D159 screens | a to g | (a), (b), (d), (e), (f), (g): yes, read in `ui/src/pages/admin-automation/` and `ui/src/pages/setups/`. (c): appears to hold; I found no text saying that nothing was requested, and did not make the browser lose an answer |

D145 to D149 and D160 were read and agree with the code where they state a fact about it (D146: `internal/store/deployments.go:327`; D147: no refusal text is stored; D149: the navigation order).

## Step 5: the six fixes of 20b

Each point was judged from the diff and from a run before I read 20b's report.

| Point (finding) | What the brief asks | What I found | Verdict |
| --- | --- | --- | --- |
| 1 (2) | A UI test pins that Deploy follows the server's `can_deploy`; the verifier's break turns it red | `ui/src/pages/setups/deployments.test.tsx:228-235`, two cases. **Break:** `ui/src/pages/setups/index.tsx:428` changed to work Deploy out from the row's own state. `vitest run src/pages/setups/deployments.test.tsx`: 150 passed before; with the break 2 failed (the two new cases) and 148 passed. Restored from my copy, `cmp` identical, the same sha1 before and after | pass |
| 2 (3) | A part run cannot be green unnoticed: it says so, records it in `steps.json`, and ends non-zero unless a second variable is set; a full run is unchanged | `e2e/browser/tests/integration.spec.ts:90-96`, `:2175-2195`. **Run:** `E2E_STEPS='^D1$'` alone ended with exit 1 after 352 s; I0, I1, I2 and D1 ok; it printed "PART RUN, not the whole scenario: E2E_STEPS='^D1$' ran I0 I1 I2 D1; left out" and the 32 other steps; the only error was "steps left out by E2E_STEPS; set E2E_PART_RUN=1 if a part run is meant"; `steps.json` holds `part_run` with the same lists (`state/part-run-steps.json`). The full run: exit 0, 36 steps, no PART RUN line and no `part_run` in `steps.json` (`state/full-run-steps.json`). The case with `E2E_PART_RUN=1` I did not run; that it ends zero is read at `integration.spec.ts:2195` | pass |
| 3 (4) | D1 asserts that neither developer has a Deploy or an Undeploy button | `integration.spec.ts:1622-1624`: no button of the Setups table begins with Deploy or Undeploy, and Acquire is among them, so the read is not empty. D1 passed in the part run and in the full run. I did not repeat 20b's break (a Deploy button put into the row); the brief asks me for breaks 1 and 4 | pass |
| 4 (7) | The read after the server stops gets a busy timeout; the older start tests are untouched | `internal/app/upgrade_v190_test.go:112`. **Break:** a temporary test held the copied v1.9.0 database under an exclusive lock for 2 s while `readV190State` ran. With 20b's line the read waited 2.11 s and passed; with the line removed it failed at once with "database is locked (5) (SQLITE_BUSY)". Restored from my copy, `cmp` identical, the same sha1 before and after; the temporary test file is deleted. The real test in a loop: 320 runs alone and 660 six at once, 0 failed. `upgrade_v110_test.go` and `upgrade_v161_test.go` are unchanged | pass |
| 5 (9) | UX.md 9.3, 9.6 and 10.6 say "Refused" only; one line in the list of changes cites D147 | `tasks/02-ux-design/UX.md`: the three places amended and a section "Changes after decision D147 (20b)" at line 50. 20b kept the row of 10.6 where the dialog of the test request shows the service's message to the admin who sent it; that is what D147 says and what the product does | pass |
| 6 (12) | A neutral example value; the schema regenerated and different in that value only; the same shape searched for | `api/openapi.yaml:4589`, `ui/src/pages/setups/details.test.tsx:105`, `:114`, `ui/src/api/schema.gen.ts:3507`, all `1.2.3`; the generated file differs in one line; `//ui:api_schema_drift_test` passes. What is left is in finding 9(c), within the brief's exception | pass |

**No product code changed.** Against the last commit, the files changed outside `docs/` and `.orchestrator/` are: `api/openapi.yaml` (one example value), `ui/src/api/schema.gen.ts` (that value), `ui/src/pages/setups/deployments.test.tsx`, `ui/src/pages/setups/details.test.tsx`, `internal/app/upgrade_v190_test.go`, `e2e/browser/tests/integration.spec.ts`, `e2e/run.sh` (two comment lines), `e2e/README.md`, and `README.md` (one of the six documents). No file of the server or of the UI that is not a test is among them.

## Counts of each suite

All run by me on 2026-12-31, on the tree with 20b's and the documents' changes.

| Suite | Command | Outcome |
| --- | --- | --- |
| The repository's check | `./ci.sh` | exit 0; 43 of 43 test targets pass (from the cache); gazelle, build, genericity and licences ok |
| Everything, not from the cache | `bazel test //... --cache_test_results=no` | exit 0; 43 of 43 targets executed, 43 pass (run last, after both breaks were restored) |
| Go | `go test -count=1 -json ./...` | exit 0; 1020 tests passed (133 named `TestDEP...`), 2526 subtests, 0 failed, 0 skipped; 38 packages ok, 5 without tests |
| UI | `bazel test //ui:test //ui:typecheck //ui:api_schema_drift_test --cache_test_results=no` | exit 0; 897 tests in 38 files passed (895 and 20b's 2); 3 of 3 targets ran |
| Browser scenario, whole | `e2e/run.sh integration`, no `E2E_STEPS`, alternative ports | exit 0 after 1793 s; 36 steps ok (I0 to I10, W1 to W6, U20, U22, S1 to S3, D1 to D14), 0 failed, 0 skipped; no PART RUN line |
| Browser scenario, part (meant to fail) | `E2E_STEPS='^D1$' e2e/run.sh integration` | exit 1 as designed; 4 steps ok; the PART RUN line and `part_run` present |
| Examples of the guide | `examples/run-all.sh` | 19 of 19 ran, 19 of 19 equal to the author's output and to the guide |
| The DEP-30 start test in a loop | the compiled test of `internal/app` | 320 alone, 660 six at once, 0 failed |

## Step 6: searches

| Search | Where | Result |
| --- | --- | --- |
| The name in the owner's notes (customer or local instance), not written down here | the seven documents, `git grep` over the tree, my task folder | 0 hits |
| The word the brief bans for "automation" | the seven documents | 0 hits |
| A real-looking token or signing secret | the six documents and the examples | none. Placeholders only (`$HOURGLASS_TOKEN`, `PASTE-THE-CONTENTS-OF-webhook.secret`, `a-long-shared-secret`, `example-not-a-password`); the one signature shown (`docs/integrating.md:782`) is that of the example body made with the test stack's fake secret |
| Links and anchors between the documents | the six documents and `docs/decisions.md`, by a script | 141 relative links and anchors, 0 unresolved |

## The machine: nothing of the owner's touched

- Before anything was started: 8080 is held by a host process and 8081 by the container runtime's proxy (`state/ports-before.txt`, by process id); the container list was saved as ids and states only (`state/containers-before.txt`).
- At the end: the same two listeners with the same process ids (`state/ports-after.txt`, no difference); the same 11 containers in the same states (`state/containers-after.txt`, no difference); no container and no volume of the suite's project is left, and nothing listens on the five alternative ports.
- Every stack of mine ran on 28080, 28081, 28990, 28091 and 29100, one at a time. `e2e/integration-stack.sh` was never run directly.
- Stopped: only what I started (my service, the receiver of the examples, and each stack I started, with its volume).
- `git status` outside `.orchestrator/`: the same 15 modified files as at the start, no difference (`state/git-status-before.txt`); HEAD is still `7521cfc`; no stash.
- No git write. Two files of the repository were changed for the breaks and restored by hand from a copy, each proved with `cmp`: `ui/src/pages/setups/index.tsx` and `internal/app/upgrade_v190_test.go`. One temporary test file was created in `internal/app` and deleted.
- `deploy/load-images.sh hourglass-e2e hourglass-vcsim` was run once for the examples; the image it loaded has the id it had before.

## The authors' reports, read after my verdicts

- **Task 21** lists five findings. Its 1 (the stack script ignores the port variables) is my finding 5, confirmed by reading the script and by `stack.sh config`. Its 2 and 4 (the design's `200` and its shorter `hold`) are my finding 8. Its 3 (the guide did not yet tell a receiver to ignore unknown event types) is closed in the guide: `docs/integrating.md:39` and `:631`. Its 5 (the Go type name) is my finding 7. Its table of lists agrees with mine.
- **Task 22** lists eight. Its 1 (rows D145 to D149 with three cells) no longer holds: each row has five cells now. Its 2 is my finding 8, its 7 my 9(b), its 8 my finding 4. Its 3, 4 and 5 (no upgrade entry for v1.8.0 and v1.9.0, the manager role in the README's out-of-scope line, no version number in the upgrade entry's title) are older than this job or wait for the release; I did not check them. Its three questions for the owner stand as it wrote them.
- **Task 20b** reports the same counts I measured (1020 Go tests, 897 UI tests, 43 targets) and the same outcome of a part run. It could show one failure in 1200 without the busy timeout; I saw none in 980 with it. Its statement on `e2e/README.md:77` is out of date (finding 9(a)).

## Question for the owner

One, and it blocks nothing: should `e2e/integration-stack.sh` read the five port variables as `e2e/run.sh` does (finding 5)? Until it does, anyone who runs it beside a running instance binds that instance's ports. The ten REVIEW rows D150 to D159 are the owner's to accept; I found each true of the code and none against a requirement.

## Files changed

Only this folder: `PROGRESS.md`, `RESULT.md`, `service/` (the service, its driver scripts and the logs of the two runs), `examples-out/` (the outputs of my run of the examples), `state/` (the listeners, the container ids, `git status`, two server logs, the two `steps.json`). `e2e/out/integration/` holds the artifacts of my full run, as after any run of the suite; it is not tracked.

## Not verified

- Not run by me against a stack; read in the code, and covered by Go tests that passed in my run: the reason `certificate` (`TestDEP28_OutcomesAcceptedRefusedAndEachNotDeliveredReason/certificate`), `hold_transferred` (`TestDEP20_ARequestEndsWithItsHold/transfer_accepted`), a call cut short by a shutdown (`TestDEP28_ShutdownCancelsACallInFlight`), two receivers in one config (`TestDEP21_TwoReceiversRefuseTheStart`), the pruning after 90 days and its exception (`TestDEP19_PruneKeepsTheLatestRequestOfAnActiveHold`).
- Read in the code only: D156 (a) and (b); D159 (c). A reply over 64 KiB was not sent by me; `hooks/webhook/deployment_test.go:167-168` sends two of 1 MiB and expects `invalid_reply`, and passed.
- That `v1.9.0` refuses the upgraded database and the new config key: read in the code of that tag and in this tree; I did not start the `v1.9.0` image.
- Finding 6 is an inference from the code; I did not make a commit fail.
- The steps of "Verify end to end" and the checklist were not walked as one manual pass; their parts ran in steps 1 and 2.
- The UI statements of `docs/ui-notes.md` were read in the source and are exercised by the browser scenario; I did not look at the pages myself in a browser.
- 20b's own break for point 3 (a Deploy button put into the row) was not repeated.
- `e2e/run.sh both` (56 steps) was not run; the brief asks for the integration scenario.
- The figures in `docs/progress.md:258` are a record of 2026-12-30; today's counts agree with them, the day's own runs cannot be repeated.

## Confidence and gaps

- **DEP-26, high.** The guide was enough to build a working service without any other source, both ways of learning that a request is due worked, and every example ran again with the same result. Every list in the six documents was found in the code. The guesses that remained (findings 1 to 3) cost minutes, and none would make a service that does not work.
- **20b, high.** Both breaks went red for the reason the fix addresses, and went green again on the restored files. Point 2 was shown in both directions: a part run fails and says why, the whole run has no such line and passes.
- **Gaps.** My service is minimal and ran on a test stack with a simulator; no real integration service has used the feature (`docs/progress.md` says the same). The service was written by an agent that had the guide's vocabulary fresh in mind: a first-time human reader may stumble where I did not. The order of two events and the timing figures were seen in single runs, not measured over many.
