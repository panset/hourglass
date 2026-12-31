# Task 27 Result: the follow-ups (25) and the instructions for an AI agent (26), verified before the release

**26: pass.** An agent that had only `docs/integrating-with-an-ai-agent.md` connected a stand-in automation's deploy and undeploy code to a real stack and carried every case of the brief through without building anything wrong, and I found no false statement in the document.

**25: pass.** Each of the nine items A to I is in the tree and does what its brief asks, and every proof held when I repeated it, the deliberate breaks included.

**Ready to release: yes.** Nothing is blocking: every suite and both browser scenarios are green, the sweep of what would be pushed found none of the names, no secret and no banned word in use, and the upgrade note is true of the code and of the released `v1.9.0` image.

Seven findings, none blocking (below). One thing the owner should know that this push neither causes nor changes: a
near spelling of the service's name is already on public `main`, in 10 files ("Step 5").

Verified on 2026-12-31: branch `feat/deployment-requests`, HEAD `6dbbd1f`, plus the uncommitted work of tasks 25
and 26. I fixed nothing and ran no git write. The working tree's diff has the same SHA-256 at the end as at the
start (`diff-before.sha`); the only new files are in this task folder and in git-ignored `e2e/out/`.

## Step 1: the document followed by an agent that had nothing else

What I read before the code: the document, `e2e/README.md`, the header comment and usage line of
`e2e/integration-stack.sh` (the README names the script), the simulator's `-h` and the route list of its control
API. To play the admin and the tester, who are people in the document, I also read the admin and user routes of
`api/openapi.yaml`, the stack script's body (the admin's sign-in) and the realm file (the test users). I read
nothing about the integration routes, the receiver or the events outside the document.

What I built (`step1/automation/`): `infra.py`, the automation as it is before the integration (`deploy(setup,
parameters)`, `undeploy(setup)`, `list_deployed()`; seconds long, can fail, makes the pool `<setup>_RP` appear and
disappear at the simulator); `bridge.py`, the integration, written from the document section by section:
configuration and switch, receiver with signature check, durable store with the five states, accept and refuse
with a mapping table, worker, reader, events, the two reports, logs.

The stack: `e2e/integration-stack.sh up` with the five port variables (28080, 28081, 28990, 28091, 29100), after
its rendered configuration showed four published ports, all alternative, and the webhook on 29100. Form:
`channel`, `build` (preset `latest_passed`), `replicas`, `access_code` (secret), `keep_logs`.

Carried through, each as the document says it goes (`step1/scenarios.log`):

| Case | Outcome |
| --- | --- |
| Access check, before and after the scopes | 403, then 409 `not_configured`; a wrong token 401; a wrong path 404 `not found` |
| Signature example of the document | 461 bytes as stated; the stated signature is the HMAC; a changed byte differs |
| Test request, good and refused | "accepted" in 4 ms; refused with two field messages; the store empty both times |
| Tester acquires | `hold.acquired` arrives, nothing is deployed |
| Deploy now, with a typed secret | accepted, `in_progress` 200, three progress messages, pool created, deployments report, `succeeded` with `resolved`; the SHA-256 of the access code that `deploy()` got is that of the typed one |
| Undeploy now, hold kept | `succeeded`; the hold stays after the poll |
| Deploy at a set time, by the event | `scheduled` in the read; `deployment_request.due` 3.3 s after the time; carried out. An undeploy asked right after `succeeded`: 409 "It is not known yet whether lab-03 is deployed. Try again in a few minutes.", the service not asked |
| The same with the event ignored | the event came 1.4 s after the time and was dropped by a test switch; the reader found the request `due` and started it 8 s after the time (read interval 15 s) |
| Refusal | 409 `deployment_refused`, the message, two field messages; nothing stored on either side; the hold kept |
| Failed deploy | the deploy code's raw error held the access code; the developer got "The datastore is full. ..."; `failed` 200; no pool; a new request possible at once |
| Change, refused change, cancel | new id with `replaces`; `cancelled` with `replaced`; a refused change leaves the earlier one `scheduled`; `cancelled` with `holder`; no deploy; secrets deleted |
| Restart with a request due | service killed after accepting; the request fell due with the service down (event lost); after the restart the reader started it; one deploy; the secret from before the restart reached `deploy()` |
| Kill -9 during the work | store state `started`; after the restart the reader finished the undeploy and reported `succeeded` once |
| Undeploy with "release when deleted" | `succeeded`; hold still there; released by the next poll; `hold.released` arrives |
| Wrong signature | receiver answers 401; the developer reads "Automation is unavailable."; the admin's test request says `not_delivered`, `status`, 401; nothing stored |
| Release of a deployed setup | 202; `hold.releasing`; teardown; report; the next poll frees it; `hold.released` |

Secrets: 21 random values were typed as the form's secret over all runs. None, whole or as either half, is in the
service's log, its output, my scenario logs, or the Hourglass container's log.

Statements of the document tried on the stack beyond the scenarios (`step1/probes.log`, `step1/replies.log`): 58
answers, each as the document says. Among them: `in_progress` on a scheduled request 409 `conflict`; on an ended
one 409 `request_ended`; unknown id 404 "Request not found."; unknown member, wrong content type, message of 501
characters, `resolved` for an unknown key or a secret field: 400; `in_progress` twice: 200 twice; a report without
`message` clears it and keeps `resolved`; older `observed_at`: 409 `stale_report`; the holder cannot cancel a due
or running request; an admin's close gives `cancelled` with `admin`; with the setting off and a request open the
read answers `"mode": "off"` and a status is taken, and afterwards both answer 409 `not_configured`; a transfer
gives `cancelled` with `hold_transferred` and no `hold.released`, also for a request in progress; a blank secret
reads `{"secret_given": false}`; the deployments report's `stale_report`, the 2 minutes, `unknown`, a repeated
name, an own member; pressure outside 0 to 1; the reasons `invalid_reply` (three ways), `status` for a redirect,
`timeout` after 30.0 s; a secret repeated in a refusal comes out as `[redacted]`, half of it does not, a key the
form lacks is dropped, a text is cut at 500; five failed sign-ins then 429 with `Retry-After: 900`, and the valid
token still answered 200.

### Where I had to guess, was sent elsewhere, or found the document wrong

Wrong: nothing found.

Sent to something that is not in it:

1. **The trial stack's values.** The document sends to `e2e/README.md`, which names the script in one sentence.
   Neither says how the admin signs in there, what the signing secret is, on which host port and path the
   receiver must listen, or who can be a tester. They are in the script's header comment (admin, password),
   `e2e/config.integration.yaml` (secret, `/hourglass`, port 9100) and `deploy/keycloak/realm-hourglass.json`
   (the test users). The stack's account has five scopes, not the two, and there is no form; the document does
   say that both are needed.

Guesses, none of which led to something wrong:

2. What to answer to a correctly signed body that is not JSON or has no `type` (I answer 400).
3. Whether `failed` may be reported for a request that is `due` and was never reported `in_progress` (step 6,
   "You lost it"). I sent `in_progress` first. The probe shows `failed` straight from `due` is answered 200, so
   the table works as written; one clause would say so.
4. `hold.releasing` or `hold.released` for a setup for which the service has no hold id on record (deployed by
   hand, or before the integration). Step 7 says to skip only when the recorded id is higher; rule 12 says to do
   nothing when unsure. I tore down.
5. A progress report answered `request_ended`: "do as for `deployment_request.cancelled`", but without the event
   there is no reason, so "stop" (`admin`, `hold_released`) and "finish" (`hold_transferred`) cannot be told
   apart. I stopped.
6. The largest body to accept ("at least 1 MB"): I chose 2 MB.
7. Whether the report of what is deployed is also sent after a request that was closed while it ran. I send it.

## Step 2: the document against the code and against `docs/integrating.md`

The routes, headers, bodies, statuses, limits and rules of the document were exercised on the stack (above) or
read in the code; the few I took from task 26's own reading are named under "Confidence and gaps". Read: `hooks/webhook/webhook.go:69` (64 KiB), `:120` (no redirects), `:149` and `:205` (the `types`
filter and the two request events), `:190` (no header without a secret); `internal/deployments/deployments.go:23`
(30 s) and `:49` (one receiver); `internal/events/events.go:22` (30 s, one queue, at most once);
`internal/deployments/status.go:114-191`; `internal/deployform/request.go:14` (overdue after 10 minutes);
`internal/deployform/validate.go:30` (500); `internal/api/helpers.go:30` (1 MB); `internal/collector/collector.go:37`
and `:222` (90 days); `providers/reported/reported.go:36` (10 minutes); `internal/holds/holds.go:423` (a release
waits only with the setting on and after a good poll); `internal/deployments/requests.go:401-419` ("not known
yet"); `internal/deployments/schedule.go:16` (5 s). The page texts the document quotes are in `ui/src`
(`pages/setups/DeploymentStatus.tsx:31-51`, `pages/admin-automation/index.tsx:76-78`, `TestRequestDialog.tsx:64`,
`UndeployDialog.tsx:50`). Against the released `v1.9.0` image, started without any published port: the new route
answers 404 `{"error":{"code":"not_found","message":"not found"}}`, as the access table says.

Links: 224 links and anchors in the 12 changed documents resolve in the tree, the three GitHub links of the new
document included (`docs/integrating.md#carry-out-deployment-requests`, `#undeploy-and-release`, `e2e/README.md`);
`origin` is `panset/hourglass`.

Contradictions between the two documents: none of fact. Two differences of advice:

- The guide lets an undeploy send the deployments report and `succeeded` "in either order"; the document always
  sends the report first and says why. The reason it gives is true of the code (`requests.go:406-418`).
- The guide's event table says `hold.acquiring` is sent "only if you add it to `types`" (`docs/integrating.md:610`,
  already on `main`); the document says "Without `types` you get every event". **The document is right**:
  `hooks/webhook/webhook.go:149` filters only when `types` is given. See finding 2.

## Findings

None is blocking.

1. **Not blocking (26, `e2e/README.md`).** The trial stack's sign-in, signing secret, receiver port and path and
   test users are in neither document (guess list, 1). A customer's agent has to open three files nobody named.
2. **Not blocking (26).** "Without `types` you get every event" (document, section 2) includes `hold.acquiring`,
   which is sent inside a user's acquire, and to which any answer outside 200 to 299 refuses the acquire
   (`internal/events/events.go:119-128`). The 401 for a wrong secret, the 404 of the switch of step 1 and a service
   that is down would then stop every acquire. The document's own example lists `types` without it, and its event
   table says to answer 2xx to any other event, so an agent that follows it builds nothing wrong; a sentence
   would close the gap. The guide's line 610 is the inexact one.
3. **Not blocking (25, item I).** `docs/design/deployment-requests.md:57` still says "migration `0012`, which is
   not released", three lines of table under a status line that now says released. It is the reason given, on
   2026-12-29, for adding a column to that migration. Item I allowed the status line only. It is the one place in
   the tree that says something of the feature is not released; if the rule "no false statement" is read to the
   letter, it wants three words ("then not released").
4. **Not blocking (25, item D, older behaviour).** `e2e/integration-stack.sh up` loads the two test images only
   when they are missing (`e2e/integration-stack.sh:78`), so after a `git pull` it runs the old build without a
   word. In my run the images in use were byte-identical to a rebuild from this tree (`step1/images-*.txt`).
5. **Not blocking (25, item C).** One write in a start test still opens the file without a busy timeout, after
   two failed starts (`internal/app/upgrade_v190_test.go:334`, used at `:369`). The brief named the read helpers
   only, and 4680 looped runs under load did not fail there.
6. **Not blocking (25's own findings 1 and 2, still there).** `ui/src/pages/admin-automation/wording.ts:39` keeps
   the twin of the removed branch; a member of the wrong type still shows a Go type ("resolved must be of type
   map[string]string", seen on the stack).
7. **For the owner, not part of this push.** See "Step 5".

## Step 3: task 25, item by item

| Item | Verdict | What I checked |
| --- | --- | --- |
| A | holds | `internal/deployments/schedule.go:16` is 5 s. With 10 s and with 30 s: `TestDEP13_ScheduledRequestBecomesDueAtItsTime` and `TestDEP25_WholePathWithAScriptedService` red both times, `internal/app` green (its test is of the first pass). The design's diff since `6dbbd1f` is the status line and the one interval sentence. No document states an interval of 10 s any more. Measured on the stack: the due event 3.3 s after the time |
| B | holds | `tasks/02-ux-design/UX.md` rule and change list; `RequestsCard.tsx:115-119` shows the message bare |
| C | holds | Every read-only open in the four upgrade test files and the compat test has the timeout; no assertion in the diff. With it taken out of the five opens of `upgrade_v110_test.go`: 3 of 1200 runs of `TestWGT19_ApplicationStart...` fail with "database is locked" (8 processes x 150). With it: 0 of 1200, and 0 of 4680 over all nine upgrade tests (8 x 65) |
| D | holds | Rendered only: set, published 28080, 28081, 28091, 28990, webhook 29100, issuer and redirect on the alternative ports; unset, 8080, 8081, 8091, 8990. Against `E2E_CONFIG_ONLY=1 e2e/run.sh integration`: unset 0 differing lines; set 4, the folder of the two generated copies. With the script made to ignore `E2E_SIM_PORT`, `E2E_RECEIVER_PORT` or `E2E_HTTP_PORT`, `check-ports.sh` fails each time. I then brought the stack up with it on the alternative ports and took it down |
| E | holds | The three sentences (`docs/integrating.md:630`, `:926`, `:975`) are true: the 401 case and the "not known yet" case seen on the stack, rule 1 read against `status.go:135-145` |
| F | holds | `README.md:13`, `:159`, `docs/extending.md:561`, `:640`, `docs/deploying.md:250` point to the section; anchors resolve |
| G | holds | `ui/src/pages/admin-automation/index.tsx:256`; the server keeps no refusal text (D147); UI suite green |
| H | holds | `internal/api/helpers.go:80-81`. On `main` only `helpers.go` holds the old text; no file under a `testdata` folder is modified; on the stack `[]`, `"x"`, `5` give "request body must be a JSON object", a wrong member keeps its name |
| I | holds, with finding 3 | Requirements: the status line only. Design: the status line and the interval sentence. `docs/deploying.md:818-828` and `docs/progress.md:231`. The entries for v1.8.0 and v1.9.0 are still missing, as reported |

Every break was restored from a copy in `breaks/` and compared with `cmp`.

## Step 4: the suites, run by me

| Run | Outcome | Before |
| --- | --- | --- |
| `./ci.sh` | exit 0; 43 of 43 targets pass (all from the cache: the tree is byte for byte the one of the cached run) | 43 |
| `go test -count=1 -json ./...` | exit 0; 1021 tests and 2526 subtests pass, 0 fail, 0 skipped | 1020, plus the one of item H |
| `npx vitest run` (ui) | 897 tests in 38 files pass | 897 |
| `bazel test //... --cache_test_results=no` | exit 0; 43 of 43 executed and pass | 43 |
| `e2e/run.sh both`, ports 28080, 28081, 28990, 28091 | exit 0; bundled 1191 s, split 1183 s; 56 of 56 steps pass (18 acceptance and 10 manager steps per mode) | 56 |
| `e2e/run.sh integration`, the same ports and 29100 | exit 0 after 1791 s; 36 of 36 steps pass, D1 to D14 among them (`both` does not include them); in D7 the due event came 1.0 s after the set time | 36 |

Logs: `runs/`.

## Step 5: the sweep of what would be published

The list: `git diff --name-only main` (273 files) without the four modified files of other jobs, plus the new
document and the BRIEF.md and RESULT.md of tasks 25, 26 and 27: 276 files with this file, which I searched last. Also every line added by the 9
commits `main..HEAD`.

| Searched for | In the files of the push | In the added lines of the commits |
| --- | --- | --- |
| The owner's instance name (any case) | 0 | 0 |
| The service's name, the four spellings given, and the same in the singular | 0 | 0 |
| "connector" in any form | 24 lines in 23 job-folder files, each a quotation of the rule that bans it (this file adds one more, in this row); 0 in `ui/`, `api/`, `e2e/`, `internal/`, `pkg/`, `hooks/`, `README.md` and the documents changed | 22, all in job-folder files |
| The owner's home path | 0 outside `.orchestrator/`; 51 job-folder files hold the repository path | 0 outside `.orchestrator/` |
| The owner's email | 0 | 0 |
| Service tokens, PEM blocks, vendor keys, JWTs | 0 | 0 |
| Passwords and secrets by assignment | 35 distinct values, all invented or test values; the 16 of 64 hex characters are the CSRF tokens of the recorded v1.9.0 fixture, which its README declares not real | |
| The binary fixture `testdata/upgrade-v1.9.0/hourglass.sqlite3` | no name, no path; addresses only at `example.test` | |
| The sample form's names in core | `tools/check_core_generic.sh`: OK, 284 files | |

Two things outside the push, for the owner and the orchestrator:

- **Already on public `main`, unchanged by this push:** the service's name in the singular is in 10 tracked
  files, one line each: `docs/design/reported-weights.md:311`, and nine files under
  `.orchestrator/reported-weights/` and `.orchestrator/setups-declutter/`. `docs/design/setups-declutter.md:42`
  has the banned word for such services in general. The spellings I was given (plural) occur nowhere. I do not
  know whether the singular is the real name; if it is, taking it out means a new commit and, to remove it from
  history, a rewrite that only the owner can decide.
- **Untracked, never to be added:** `tasks/24-local-server/machine-before.txt`, `machine-after.txt` and this
  task's `machine-before.txt` and `machine-after.txt` hold names that must not be committed. Stage by explicit
  path.

## Step 6: readiness for `v1.10.0`

- The upgrade note (`docs/deploying.md:818-828`) is true of the code: migration `0012` creates five tables and
  two indexes (`internal/store/migrations/0012_deployment_requests.sql`); fourteen operations are new in
  `api/openapi.yaml` (61 on `main`, 75 now); the log line is at `internal/api/helpers.go:153`.
- Against the released image `ghcr.io/panset/hourglass:v1.9.0`, on a copy of the stack's upgraded database, with
  no port published: with the new config key it stops with `hooks[0]: webhook: invalid config: json: unknown
  field "deployment_requests"`; without the key it stops with `store: database schema version 12 is newer than
  this binary (11)`. Both as the note says.
- `.github/workflows/release.yml` runs on a pushed tag `v[0-9]*` and calls `deploy/push-images.sh "$TAG" latest`.
  The branch changes nothing under `.github/` or `deploy/`, and the tree holds no version number to change
  (`internal/version` is `0.0.0-dev` as before). That the workflow succeeds on GitHub is inference: it is the
  file that published `v1.9.0`.
- Nothing in the tree says the feature is unbuilt. Finding 3 is the one leftover of "not released".
- "Released in `v1.10.0`" and the three GitHub links become true with the push and the tag, as agreed.

## The machine

Listeners and containers were listed at the start and at the end (`machine-before.txt`, `machine-after.txt`, not
quoted). At the end the listeners on 8080, 8081 and 18480 to 18483 are the same
processes with the same pids as at the start, the four running containers are the same four, and 8080 and 18480
answer their health check. Nothing of mine runs: no stack, no container, no network, no process; the alternative
ports are free. As after any e2e run, the local `:dev` image tags now point at builds of this tree.

## Commands

Listed with their outcome in `PROGRESS.md` and in the tables above. Scripts: `step1/admin.sh`, `user.sh`,
`login.cjs`, `drive.py`, `scenarios.py`, `run-bridge.sh`; `check-ports.sh`; `runs/suite.sh`, `runs/e2e.sh`.
The test token, the signing secret's copy, the typed secrets and the service's database were kept outside the
repository, in the session's scratch folder.

## Confidence and gaps

- The pages were not looked at by me in a browser during step 1: the admin and the tester acted through the API.
  The page texts in the document's table were read in `ui/src`, and the browser scenario's D steps cover them.
- Not exercised by me on a stack, read in the code only: the reasons `unreachable` (the browser scenario's step
  D12 covers a receiver that is down) and `certificate`; `not_stored`; `overdue` (10 minutes); the 90 days; a 404 to
  `in_progress` right after accepting (my first report was always answered 200); several copies of the service
  and the lease of step 5; the null members of `poll.failed`; that `hold.releasing` comes before the `cancelled`
  it causes. For these I rely on the code and on task 26's reading, not on a run of mine.
- The receiver ran over `http` on the workstation, as the stack is built; `https` and a private CA were not tried.
- The images on ghcr.io, both architectures, cannot be checked before the tag is pushed.
- Whether the singular name on `main` is a real name is not something I can tell.
- My service is a stand-in of about 500 lines, not a customer's codebase: what the document asks an agent to
  find in a real codebase (section 2, "Find these in the codebase") was answered by my own module.
