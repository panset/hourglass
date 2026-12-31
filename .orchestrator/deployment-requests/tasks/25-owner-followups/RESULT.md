# Task 25 Result: the owner's accepted follow-ups

Status: done, items A to I. 2026-12-31, on `6dbbd1f` plus these uncommitted changes. No git write.

## Per item

| Item | State | What changed | Proof |
| --- | --- | --- | --- |
| A. Loop every 5 s | done | `internal/deployments/schedule.go:16`; tests `internal/deployments/schedule_test.go:103-104`, `internal/api/deployment_walk_test.go:236-237`, `internal/app/schedule_test.go:61-62`; browser step D7 `e2e/browser/tests/integration.spec.ts:1922`; `docs/design/deployment-requests.md:130` (the interval only); `docs/progress.md:265` | With the interval back at 10 s, `TestDEP13_ScheduledRequestBecomesDueAtItsTime` and `TestDEP25_WholePathWithAScriptedService` went red; restored, `cmp` equal |
| B. No "Automation:" prefix | done | `tasks/02-ux-design/UX.md:110-112` (the rule) and `:54-56` (change list). No product change | `ui/src/pages/admin-automation/RequestsCard.tsx:115-119` shows the message bare |
| C. Busy timeout | done | One suffix `readOnly`, `internal/app/upgrade_test.go:26`, used by every read-only open in `upgrade_test.go`, `upgrade_v110_test.go`, `upgrade_v161_test.go`, `upgrade_v190_test.go` (`checkSound` at `:307`); the workaround in `readV190State` is gone. Same timeout on the check handle at `upgrade_v161_test.go:418` and on `internal/api/upgrade_v161_compat_test.go:541` | Below, "Loops" |
| D. Port variables | done | `e2e/integration-stack.sh` (ports, generated copies in `e2e/out/integration-stack/`, new command `config`); `e2e/README.md:97` | Rendered configs only: set, the published ports are 28080, 28081, 28990, 28091 and the webhook goes to 29100; unset, 8080, 8081, 8990, 8091 and 9100. The unset config is identical to that of `e2e/run.sh`; the set one differs only in the folder of the two generated copies. No stack was started with this script |
| E. Three wording gaps | done | `docs/integrating.md:630` (wrong signature: answer 401), `:975` (heading of rule 1), `:926` (409 until the first successful poll) | Read in the code: `hooks/webhook/webhook.go:166-179`, `:223`, `:237-238`; `internal/events/events.go:286-345`; `internal/deployments/requests.go:225-231`, `:391-392`, `:406-420`; `internal/deployments/access.go:109-125`; `internal/collector/collector.go:173-199`; `ui/src/pages/setups/deploymentApi.ts:72-73` |
| F. Links | done | `docs/extending.md:561`, `:640`; `docs/deploying.md:250`; `README.md:13`, `:159` | A script over the links and anchors of `README.md`, `e2e/README.md`, `docs/*.md` and the two design files: none broken |
| G. Dead branch | done | `ui/src/pages/admin-automation/index.tsx:256` | The test at `admin-automation.test.tsx:64` gives a refusal a text and expects none shown |
| H. Not an object | done | `internal/api/helpers.go:80-81`: "request body must be a JSON object"; new `TestDecodeJSON_NotAnObjectSaysSoInPlainWords` (`helpers_test.go:88`) | No recorded response and no test held "must be of type" before. With the new case disabled the new test is red; restored, `cmp` equal. The API description holds no such text, so nothing was regenerated |
| I. Status, release notes | done | `docs/design/deployment-requests.md:3`, `docs/design/deployment-requests-requirements.md:3` (status only); `docs/deploying.md:818-820`, title "Upgrading to v1.10.0 (automated deployment requests; migration 0012)" as the older entries are titled; `docs/progress.md:231` | The log-level change of D157 was in the entry already (`docs/deploying.md:828`) |

Notes
- A: `docs/integrating.md`, `extending.md`, `deploying.md` and `ui-notes.md` never state the interval. The guide's "within 10 seconds" is the promise and stays.
- I: the new title changes the entry's anchor. The one link to it, `docs/integrating.md:83`, follows.
- `docs/progress.md:268` now says that the start tests' reads have a busy timeout.

## Loops (item C)

| Run, 8 processes at once x 150 | Passes | "database is locked" |
| --- | --- | --- |
| The nine upgrade tests of `internal/app`, this tree | 1200 of 1200 for each | 0 |
| The same on a copy of `6dbbd1f` | 11 failures: `TestUPG1_...` 4, `TestWGT19_ApplicationStart...` 4, `TestUPG4_ApplicationStarts...` 3 | 11 |
| The five tests of `upgrade_v161_compat_test.go` (`internal/api`), 4 processes x 130 | 520 of 520 for each | 0 |

The first two runs overlapped for several minutes, and the third overlapped the second.

## Existing assertions edited

- `internal/deployments/schedule_test.go:103`: at most 5 s, was 10.
- `internal/api/deployment_walk_test.go:236`: at most 5 s, was 10.
- `internal/app/schedule_test.go:62`: the first due event within 4 s, was 5, so that it stays inside one wait of the loop.
- `e2e/browser/tests/integration.spec.ts:1922`: due less than 10 s after its time, was 11.
- `ui/src/pages/admin-automation/admin-automation.test.tsx:64`: a refused last test shows no text of the service; it expected "Automation: No room." (written in this job, before D147).
- Item C changed no assertion.

## Rows for `docs/decisions.md`

| D161 | 2026-12-31 | **The owner's answers on automated deployment requests before the release.** (a) The loop that makes scheduled requests due runs every 5 seconds, not 10; this replaces the interval in D129. A request is still due within 10 seconds of its time. (b) The admin's request table shows the service's message without "Automation:" before it, as built; this closes D159(b), and the UX document is amended. (c) The older start tests read the database with a busy timeout, `e2e/integration-stack.sh` honours the port variables of `e2e/run.sh`, and the small findings of the documentation check are closed. (d) The release is `v1.10.0`. | (a) With a wait of 10 seconds there was no margin for the pass and the delivery. | owner |
| D162 | 2026-12-31 | **REVIEW. A request body that is JSON but not an object is answered with "request body must be a JSON object", on every route.** It was " must be of type" and the name of a Go type. The status (400), the code (`validation`) and the absent `field` are unchanged, and a member of the wrong type is still named as before. | The old text showed an internal name and no field. No recorded `v1.9.0` response and no older test holds it. | agent |
| D163 | 2026-12-31 | **REVIEW. The integration guide tells a service to answer 401 to a call whose signature is wrong.** Any status outside 200 to 299 works the same. | Hourglass reads no meaning into the number; 401 is the usual one, and the admin's test request shows it. | agent |

The version in D161(d) is the orchestrator's reading in `INTENT.md`, phase C, not the owner's words; move it to an "agent" row if that matters.

## Findings, not acted on

1. `ui/src/pages/admin-automation/wording.ts:39` has the twin of the branch removed in G: the latest calls would show "Refused: {message}", and the server stores no message for a refusal since D147. Pinned by `admin-automation.test.tsx:79`. Not named in the brief.
2. A member of the wrong type still shows a Go type ("resolved must be of type map[string]string"). Item H covers only the body itself.
3. `docs/deploying.md` still has no upgrade entry for v1.8.0 and v1.9.0.
4. The status lines, `docs/deploying.md` and `docs/progress.md` say "released in v1.10.0". That is true only once the tag is pushed.

## Commands

- `./ci.sh`: exit 0, 43 of 43 test targets (10 run, the rest cached).
- `go test -count=1 -json ./...`: exit 0; 1021 tests (1020 before, plus the one of H) and 2526 subtests pass, 0 fail, 0 skipped.
- `npx vitest run` in `ui/`: 897 tests in 38 files pass (897 before).
- `caffeinate -i tasks/19-browser-e2e/run-e2e.sh integration` (ports 28080, 28081, 28990, 28091, 29100): exit 0, 36 of 36 steps, 1794 s. In D7 the due event came 0.7 s after the set time.
- Afterwards the listeners on 8080, 8081 and 18480 to 18483 are the same processes as at the start and each answers HTTP; the container list is the same; nothing of mine runs.

## Confidence and gaps

- `e2e/integration-stack.sh` was not brought up on the alternative ports; the brief asked for the rendered configuration.
- The words of item E were checked by reading the code, not by sending a wrongly signed call to a running stack.
- D7 is one measurement; the bound of 5 seconds plus one pass rests on the code and the unit tests.
- `e2e/run.sh both` was not run; the brief asks for the integration scenario.
- `docs/integrating-with-an-ai-agent.md` and its link lines are task 26's; I did not check them against my wording of the guide.
