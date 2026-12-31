# Plan: automated deployment requests

Intent: `INTENT.md`. Decisions: `DECISIONS.md`. Contract for task agents: `tasks/CONTRACT.md`.
The design that phase B builds: `docs/design/deployment-requests.md`.

## Phase A: design (this run, 2026-12-29)

| # | Task | Kind | Model | Depends on | Writes to | Status |
|---|---|---|---|---|---|---|
| D1 | Read the sample screens; inventory in `design/D1-screens/RESULT.md` | explore | orchestrator | - | design/D1-screens/ | done |
| D2 | Map events, hooks, the vetoable call, service accounts, the integration routes, the tests that count routes | explore | sonnet | - | (read-only) | done |
| D3 | Map storage, migrations, upgrade fixtures, settings, the clock and loops, the life of a hold, charging | explore | sonnet | - | (read-only) | done |
| D4 | Map the UI pages, the e2e harness, the documents, how earlier jobs ran a UX pass | explore | sonnet | - | (read-only) | done |
| -- | The 11 assumptions put to the owner in one batch | orchestrator | - | - | DECISIONS.md | done: all answered |
| D6 | Write `docs/design/deployment-requests.md` | design | orchestrator | D1 to D4, answers | docs/design/ | done |
| D5 | Independent review of the design against the requirements and the code | verify | opus | D6 | (read-only) | done: approve with required changes (3 blockers, 15 should fix, 9 minor) |
| D6b | Fold the review into the design, the decisions and this plan | design | orchestrator | D5 | docs/design/, DECISIONS.md | done: all 3 blockers and 15 should-fix items applied; see DECISIONS.md |
| D7 | Re-check of the revised design; first check of this plan and of D124 to D136 | verify | opus | D6b | (read-only) | done: approve with required changes, no blockers (6 should fix in the design, 3 in the plan) |
| D7b | Fold the re-check into the design, the decisions and this plan | design | orchestrator | D7 | docs/design/, docs/decisions.md, PLAN.md | done; not re-checked a third time |
| -- | CHECKPOINT: the owner reads the design, the REVIEW decisions and this plan, and gives the go-ahead | orchestrator | - | D7b | - | done: go-ahead given in the kick-off message of 2026-12-29 (INTENT.md); D125, D129 to D132 and D134 stand as designed |

## Phase B: build (started 2026-12-29 on the owner's go-ahead)

Branch `feat/deployment-requests`, cut from `main`. Build tasks that share `internal/api`, the store or
`api/openapi.yaml` run one at a time, in the order below. Only the orchestrator runs git writes:
first one commit of the design-run files, then a local commit each time a verification passes, naming
paths. No push, tag or pull request without asking the owner.

| # | Task | Kind | Model | Depends on | Writes to | Closes | Status |
|---|---|---|---|---|---|---|---|
| 01 | Record the `v1.9.0` upgrade fixture, before any schema change | build | opus | go-ahead | `testdata/upgrade-v1.9.0/`, root `BUILD.bazel` | DEP-30 (fixture) | verified (06), committed `87d66f5` |
| 02 | UX design of every user-facing page and dialog: `UX.md` | design | opus | go-ahead | tasks/02-ux-design/ | - | done (awaits 03): 5 open questions, 3 design/requirements disagreements reported |
| 03 | Senior UX designer's review of 02 | verify | fable | 02 | tasks/03-ux-review/ | - | done: approve with required changes (2 blockers for the owner, 13 should fix, 14 polish); 8 questions for the owner |
| 02b | The designer revises `UX.md` against the review | design | opus | 03 | tasks/02-ux-design/ | - | done: 27 of 29 findings applied in full, 2 polish in part, none declined (`RESULT-02b.md`) |
| -- | CHECKPOINT: the owner answers the UX pass's open questions | orchestrator | - | 02b | DECISIONS.md | - | done 2026-12-29: the owner accepted the recommended option of all nine (1a 2a 3a 4a 5a 6a 7a 8b 9a); see `tasks/OWNER-ANSWERS-UX.md` |
| 03c | Fold the owner's nine checkpoint answers into copies of the requirements and the design; decision rows D138 to D140; card amendments | design | opus | UX checkpoint | tasks/03c-owner-answers/ (the orchestrator installs the copies) | - | done (awaits 03d): 3 requirement ids and 19 design sections changed; two points not fully carried |
| 02c | The designer applies the owner's answers to `UX.md` | design | opus | UX checkpoint | tasks/02-ux-design/ | - | done (awaits 03d); two extensions of the answers put to the owner |
| 03d | VERIFY 03c and 02c: each answer carried, nothing else changed | verify | fable | 03c, 02c | (read-only) | - | done: **fail, narrowly** (3 blocking, 6 minor, all on the Setups row after a reported success); five questions put to the owner; fix task 03e and re-check 03f follow the answers; the copies are not installed |
| 03e | Close 03d's findings in the copies and `UX.md`, with the owner's second-round answers (10c, 11a, 12a, 13b, 14 as designed) | design | opus | 03d, owner | tasks/03c-owner-answers/, tasks/02-ux-design/UX.md | - | done (awaits 03f): column `deployment_requests.confirmed_at`; 8 of 9 findings closed, half of finding 8 stands |
| 03f | Re-check of 03e; then the orchestrator installs the copies and records D138 on | verify | fable | 03e | (read-only) | - | done: **fail, narrowly**, on a new point (1 blocking, 6 wording): the read before Release has no bound, so it would change Release while the feature is off. The row subject of 03d is closed; all 14 answers carried; all 50 hunks trace to an answer. Two questions put to the owner; then 03g (fix, opus) and 03h (narrow re-check, fable) |
| 03g | Close 03f's findings in the copies and `UX.md`, with the owner's third-round answers (15b, 16a) | design | opus | 03f, owner | tasks/03c-owner-answers/, tasks/02-ux-design/UX.md | - | done (awaits 03h): the blocking finding and 5 of 6 wording ones closed; decision rows now D138 to D144 |
| 03h | Narrow re-check of 03g (03f's seven findings and the bound on the read before Release); then the orchestrator installs the copies and records D138 on | verify | fable | 03g | (read-only) | - | done: **pass**, 0 blocking, 4 notes. Copies installed, D138 to D144 recorded, committed `4adf406` |
| 04 | Migration `0012`, store queries, format versions, the mode setting; the fixed counts of existing tests moved forward | build | opus | 01 | `internal/store`, `internal/deployform` (versions only), `internal/settings`, the two files `internal/app/upgrade_v161_test.go` and `upgrade_v110_test.go` | DEP-30 (migration, formats), DEP-1 (off by default) | verified (06), committed `87d66f5` |
| 05 | Upgrade tests on the `v1.9.0` fixture | build | opus | 01, 04 | `internal/app`, `internal/api`, `internal/store` tests | DEP-30, DEP-24 | verified (06), committed `87d66f5` |
| 06 | VERIFY the migration, independently; real `v1.9.0` image to the new binary and back | verify | fable | 05 | (read-only) | - | done: **pass**, 7 findings, none blocking (899 Go tests, 520 UI tests, run uncached) |
| 06b | Fix finding 1 of 06: the app-level failed-migration test fails rarely with SQLITE_BUSY (a test timing defect) | build | opus | 06 | `internal/app/upgrade_v190_test.go` | DEP-30 (test) | verified (06c), committed `d2b0f95` |
| 04b | The confirmed-success column in migration `0012` (owner's answer 10c): the column, the store, task 04's tests that move | build | opus | 03f, 06b | `internal/store`, `internal/deployform` if the format needs it | DEP-14 (storage) | verified (06c), committed `d2b0f95` |
| 06c | Re-check of 06b and of 04b | verify | fable | 06b, 04b | (read-only) | - | done: **pass** for both; 900 Go tests run uncached; 3 findings, none blocking |
| 07 | The form: definition, validation, answers, admin form routes, the genericity rule | build | opus | 06 | `internal/deployform`, `internal/api`, openapi, schema, `tools/` | DEP-2, DEP-3, DEP-4 (server) | verified (12), committed `3eaf099` |
| 08 | The receiver: interface, webhook, fake and conformance, the call path with redaction, the call log, the test request | build | opus | 07 | `pkg/hourglass`, `hooks/webhook`, `pkg/hourglasstest`, `internal/deployments`, `internal/app`, `internal/api`, openapi, schema | DEP-21 (submit), DEP-28, DEP-5 (call path) | verified (12), committed `3eaf099`; auditing a test request is with the owner |
| 09 | The setting, testers, availability, the admin status | build | opus | 08 | `internal/deployments`, `internal/api`, openapi, schema | DEP-1 (setting), DEP-27 (admin side), DEP-29 | verified (12), committed `3eaf099` |
| 10 | Requests: submit, read, change (a request that replaces a scheduled one), cancel; the two event types | build | opus | 09 | `internal/deployments`, `internal/deployform`, `pkg/hourglass`, `internal/api`, openapi, schema | DEP-5, DEP-6, DEP-9, DEP-10, DEP-11, DEP-12, DEP-18 (server) | verified (12), committed `3eaf099`; D145 REVIEW |
| 11 | Schedule and status: the due loop, overdue, the due event, the two integration routes, the two scopes | build | opus | 10 | `internal/deployments`, `internal/auth`, `pkg/hourglass`, `internal/app`, `internal/api`, openapi, schema | DEP-13, DEP-14, DEP-15, DEP-21 (events), DEP-22, DEP-23 (scopes) | verified (12), committed `3eaf099`; D145 REVIEW |
| 12 | VERIFY the secrets, independently | verify | fable | 11 | (read-only) | - | done: **pass**, 9 findings, none blocking (985 Go tests uncached, six full runs; 259 attack requests) |
| 12b | Close findings 4, 6 and 7 of 12 (a test for the self-condition check; `callBearer`'s address; the ERROR log line when a client leaves mid-submit) | build | opus | 12 | `internal/deployform` test, `internal/api` | - | verified (15), committed `521e1ce` |
| 13 | Hold changes, undeploy with release, the charging pins | build | opus | 12 | `internal/holds`, `internal/collector`, `internal/deployments`, `internal/store`, tests in `internal/api` | DEP-17, DEP-19, DEP-20 | verified (15), committed `521e1ce` |
| 14 | What a user may do: the `automation` fields of `/setups`, the admin request list, every route in off and testing, the whole permissions matrix | build | opus | 13 | `internal/api`, openapi, schema | DEP-1, DEP-7, DEP-16, DEP-23, DEP-24, DEP-27 | verified (15), committed `521e1ce`; DEP-16 after a changed request not met (15b, waits for the owner) |
| 15 | VERIFY the permissions, independently | verify | fable | 14 | (read-only) | - | done: **pass**, 8 findings, none blocking (1015 Go tests uncached, four full runs; 840 matrix cases; 2804 calls on a real server) |
| 15b | Close what the owner decides on three open points (the call log's text on a refusal; auditing a test request; DEP-16's last result after a change) and the minor findings of 15 | build | opus | 15, owner | `internal/api`, `internal/deployments`, `internal/store` | DEP-16, DEP-5, DEP-28 | verified (20), committed `7521cfc`: D146 to D148 in the code and the design; 1020 Go tests by `go test ./...` |
| 16 | UI: the Automation admin page, the form editor, preview, the test request, the scopes | build | opus | 18, UX checkpoint | `ui/src/pages/admin-automation`, `ui/src/components`, `ui/src/shell`, `ui/src/pages/admin-service-accounts` | DEP-2, DEP-3, DEP-4, DEP-16, DEP-27, DEP-28, DEP-29 (UI) | verified (20), committed `7521cfc`: 596 UI tests; an existing shell test's two admin link lists gained the entry (D149 REVIEW); four departures from `UX.md` for 20 to judge |
| 17 | UI: the Setups row, the Deploy dialog, Acquire and deploy | build | opus | 16 | `ui/src/pages/setups` | DEP-1, DEP-5, DEP-6, DEP-8, DEP-9, DEP-10 (UI) | verified (20), committed `7521cfc`: 744 UI tests, no existing test edited; widths hold on a Mac, not seen on Linux or Windows; the Undeploy button is inert until 17b |
| 17b | UI: the details section with Change and Cancel, the Undeploy dialog, the Transfer sentence on both pages | build | opus | 17 | `ui/src/pages/setups`, `ui/src/pages/usage`, `docs/ui-notes.md` | DEP-12, DEP-14, DEP-15, DEP-18, DEP-19, DEP-20 (UI) | verified (20), committed `7521cfc`: 895 UI tests, no existing test edited; four departures from `UX.md` for 20 to judge |
| 18 | The whole path as one Go test with a scripted service | build | opus | 15 | `internal/api` tests | DEP-25 (in `./ci.sh`), DEP-22 | verified (20), committed `7521cfc`: no product defect found; the real webhook hook is left to 19 |
| 19 | The whole path in a browser: the integration e2e scenario with a scripted receiver | build | opus | 17b | `e2e/` | DEP-25, DEP-8 | verified (20), committed `7521cfc`: 14 steps D1 to D14; integration 3 in a row (36 steps), both 3 in a row (56 steps); no product defect; not in a browser: split mode, Change, Cancel, failed, overdue, Transfer |
| 20 | VERIFY the end-to-end scenario and the whole, independently: requirement by requirement | verify | fable | 19 | (read-only) | - | done: **pass**; 29 of 30 requirements met, DEP-26 waits for 21 to 23; 12 findings, none blocking (1020 Go, 895 UI, e2e 36 and 56 steps, 16 breaks, 42 browser sessions) |
| 20b | Close findings 2, 3, 4, 7 (the new test), 9 and 12 of 20 | build | opus | 20 | UI and Go tests, `e2e/`, `api/openapi.yaml` (an example value), `UX.md` | - | verified (23): 897 UI tests, 1020 Go tests; a part run of the e2e suite now ends non-zero unless `E2E_PART_RUN=1` |
| 21 | Documentation: `docs/integrating.md`, every example run against the real server | build | opus | 20 | `docs/integrating.md` | DEP-26 | verified (23): the sixth job, 19 examples run on the alternative ports; `e2e/integration-stack.sh` ignores the port variables (older than this job) |
| 22 | Documentation: `docs/extending.md`, `docs/deploying.md`, `README.md`, `docs/ui-notes.md`, `docs/progress.md`; decisions and the spec-source edits handed to the orchestrator | build | opus | 20 | those files | DEP-26 | verified (23): ten decision rows D150 to D159 (all REVIEW) and the 17 spec-source edits (D160) recorded by the orchestrator |
| 23 | Documentation check: a second agent runs every example again and checks each list against the code | verify | fable | 21, 22 | (read-only) | DEP-26 | done, pass (2026-12-31): DEP-26 met, 20b's six fixes hold; `./ci.sh` exit 0, 1020 Go tests, 897 UI tests, e2e integration 36 steps; 9 findings, none blocking |
| 24 | A local server for the owner to try: this branch's build, invented sample data (users, setups, holds, the neutral sample form, a tester), a scripted automation receiver that answers; on ports other than 8080 and 8081; left running, with the address, the sign-ins and how to stop it | build | opus | 23 | a directory outside the repo; task folder | - (the owner's request of 2026-12-29) | done (2026-12-31; not independently verified, the orchestrator checked that it answers): running at `http://hourglass-demo.localhost:18480`, loopback only, ports 18480 to 18483, in `~/hourglass-demo/` |
| 25 | The owner's accepted follow-ups: due loop 5 s; UX document amended (no "Automation:" prefix in the admin's table); busy timeout in the older start tests; `e2e/integration-stack.sh` honours the port variables; guide wording and links; a dead branch; the validation text; status headers and the `v1.10.0` upgrade note | build | opus | 23 | `internal/deployments`, tests, `e2e/`, the documents, `UX.md` | DEP-13, DEP-26 | verified (27): A to I all done; `./ci.sh` exit 0, 1021 Go tests, 897 UI tests, e2e integration 36 of 36; D161 to D163 recorded |
| 26 | Instructions for a customer's AI agent: how to connect an automation service's own deploy and undeploy logic to deployment requests | build (docs) | opus | 23 | one new file under `docs/`, one link line each in `docs/integrating.md` and `README.md` | the owner's request of 2026-12-31 | verified (27): `docs/integrating-with-an-ai-agent.md`, nine sections, stands alone; nothing run on a stack (27 does) |
| 27 | VERIFY 25 and 26: follow the instructions as the customer's agent would, on a real stack; the fixes with deliberate breaks; the whole suite and both browser scenarios; a sweep of everything that will be pushed | verify | fable | 25, 26 | (read-only) | - | done, pass (2026-12-31): 26 pass, 25 pass, ready to release; `./ci.sh` exit 0, 1021 Go tests, 897 UI tests, bazel uncached 43 of 43, e2e both 56 of 56 and integration 36 of 36; 7 findings, none blocking |
| 28 | Merge to `main`, push, tag `v1.10.0`, push the tag, confirm the images | release | orchestrator | 27 | git, the remote | the owner's request of 2026-12-31 | done (2026-12-31): merge commit `cf43f80` pushed to `main`; `v1.10.0` tagged on it and pushed; the release run succeeded; `hourglass`, `hourglass-api` and `hourglass-ui` on ghcr.io at `v1.10.0` and `latest`, each for linux/amd64 and linux/arm64 |

A verification that finds something gets a fix task (`06b`, `12b`, `15b`, `20b`) and a re-check before
the next build task starts. The plan ends at 24 (the local server the owner asked for during the build). Committing, merging, the version number and the
release are the owner's call and are not tasks here.

## Notes

- **Card amendments.** The owner's sixteen answers at the UX checkpoint (`tasks/OWNER-ANSWERS-UX.md`) amend the cards of 07 to 23 and add card 04b: see `PLAN-AMENDMENTS.md`. Where a card below and its amendment differ, the amendment wins. Every brief from 07 on cites both.

- **Order.** 02, 03 and 02b write only to their task folders and run beside 01 and 04 to 15. Everything
  else is one at a time, in number order: 18 runs after 15 and before 16, because the tasks share one
  working tree and `./ci.sh` covers the UI too.
- **Who edits the contract.** 07, 08, 09, 10, 11 and 14 each edit `api/openapi.yaml` and regenerate
  `ui/src/api/schema.gen.ts`; they never overlap. 16 and 17 read the generated types and do not edit them.
- **Routes per task** (14 in all; the route-count test goes 61, 63, 64, 68, 72, 74, 75):
  07 adds `GET` and `PUT /admin/automation/form`. 08 adds `POST /admin/automation/test-request`. 09 adds
  `GET /admin/automation`, `PUT /admin/automation/mode`, `POST /admin/automation/testers` and
  `DELETE /admin/automation/testers/{id}`. 10 adds `GET /deployment-form`,
  `POST /setups/{id}/deployment-requests`, `GET /deployment-requests/{id}` and
  `POST /deployment-requests/{id}/cancel`. 11 adds the two integration routes. 14 adds
  `GET /admin/automation/requests`.
- **Each route-adding task adds its routes to the route count, the contract test's fixture, the
  permissions matrix (`probeOps`, `probe`, `permExtraCover`) and, for integration routes,
  `svcDesignRoutes`.** Those tests fail otherwise. Task 14 then closes what only the whole can show:
  every route in off, in testing for a non-tester, and for every principal.
- **Models (the owner's instruction, 2026-12-29).** Every design, build and documentation task runs on
  Opus 5.6 (`model: "opus"`). Every verification runs on Fable 5.2 (`model: "fable"`), as a fresh
  subagent that did not see the work. No task runs on a smaller model. If an opus task comes back
  partial because it was too hard, stop and ask the owner; do not move it to another model unasked.
- **What each verification covers.** Besides its own subject, each verification checks the "Done when"
  of every build task since the one before it: it runs their tests itself, with counts, and reads their
  changes against their cards. 03 covers 02; 06 covers 01, 04, 05; 12 covers 07 to 11; 15 covers 12b, 13, 14;
  20 covers 16 to 19 and the whole; 23 covers 20b, 21, 22; 27 covers 25, 26. A task is `verified` only when its verification
  has passed; a failed one goes back as a fix task on opus, and is verified again on fable.
- **Decisions.** Task agents list theirs in RESULT.md; the orchestrator records them in
  `docs/decisions.md` (from D138 in the build) after each task.
- **Before any commit**: no `-shm` or `-wal` in `testdata/`; Gazelle run;
  the staged tree searched for customer names and for "connector"; never a broad `git add`.
- **D5.** Its findings were folded into the design before the checkpoint; what was changed is in
  `DECISIONS.md`. The review did not see this plan or the sample-screen departures.
- **Existing tests with a fixed count** are amended by the task that moves the count, and by no other:
  04 the schema lists in `internal/store/store_test.go`, and the schema version, the migration counts and
  the table lists in `internal/app/upgrade_v161_test.go` and `internal/app/upgrade_v110_test.go` (they fail
  the moment `0012` exists, so they move with it); each route-adding task the route count; 10 the event
  table in `pkg/hourglass/hourglass_test.go`; 11 the scope counts in
  `internal/api/service_accounts_test.go`; 16 the scope count in the Service accounts UI test. A task
  that has to change any other existing assertion stops and reports it.

## Task cards

Each card is the source of the task's `BRIEF.md`, which the orchestrator writes just before spawning,
adding the paths of the results the task depends on. Briefs for 01, 02 and 03 are already written.
"Tests" lists what the task adds, by the names in the design's Tests table.

### 01 Record the v1.9.0 upgrade fixture
- **Goal.** `testdata/upgrade-v1.9.0/` exists, written by the release's code at tag `v1.9.0`, with
  holds in every state, and the released image reads it as its own.
- **Closes.** DEP-30: the fixture its tests need. Nothing in the schema or product code changes.
- **Do.** Follow `testdata/upgrade-v1.6.1/README.md` and
  `.orchestrator/manager-roles/tasks/08-fixture-v161/`: a detached worktree at `v1.9.0`, an in-process
  recorder test with the fixed clock, `hourglass.sqlite3`, `responses.json`, `openapi.yaml`, the
  recorder source as `.go.txt`, a README. Seed: users of every kind and role (unassigned, pending,
  rejected, developer, manager only, manager and developer, admin, the local admin, a team with
  reporting lines and team tokens); setups enabled and disabled; holds **active, pending release,
  offered for transfer, released, and one that was transferred** (a successor with `previous_hold_id`);
  ledger entries over three periods with compaction; non-default settings with reported weights on and
  `manager_take_back` set; rate rules; two service accounts with tokens and different scopes; reports;
  audit rows. Record every read as every kind of principal, the integration state, and the writes the
  `v1.9.0` UI sends.
- **Then check against the released image.** Start `ghcr.io/panset/hourglass:v1.9.0` on a copy of the
  database: it starts without migrating (schema 11), and its answers to the recorded reads that need no
  SSO (the local admin's and the service tokens') equal `responses.json`. Record the outcome in the README.
- **Tests added.** None in `./ci.sh` yet (05 consumes the fixture). Self-checks: recording twice gives
  identical files (`diff -r`); `exports_files` lists every file; no `-shm` or `-wal`; `./ci.sh` passes.
- **Done when.** The files exist, the README says how they were produced and what they contain, the
  image check is recorded, and the working tree has no other change.

### 02 UX design; 03 its review; 02b the revision
- **Goal.** One `UX.md` that specifies every screen, dialog, state and piece of wording, so 16 and 17
  can build without inventing any. Then a review by an agent that did not write it, and a revision.
- **Reads.** The design (sections H, D3, B, "Departures"), `design/D1-screens/RESULT.md`, the canvas
  itself if the agent can open it, `design/D4-ui-e2e/RESULT.md`, `docs/ui-notes.md`, the existing pages.
- **Must settle.** Vocabulary with "automation"; the row for every state in section H, with three
  buttons fitting the action column at the stated widths; the Deploy dialog with a long form; the
  date-time input and how the zone is named; refused, unavailable, overdue, failed and cancelled states;
  the Acquire dialog's two primary actions; the details section; the Undeploy dialog's two charging
  sentences; the Transfer sentence; the Automation page and the form editor (field dialog, conditions as
  checkboxes, presets, reorder, delete with dependants, preview); the test request with its three
  outcomes; the request table with Overdue and Failed; empty, loading and failure states; narrow widths;
  focus and keyboard order (D101); what the UI needs from the API that the design does not give.
- **Done when.** Every DEP with a UI criterion maps to a screen in a traceability table; each departure
  from `docs/ui-notes.md` or from the design is named with its reason; open questions carry a
  recommendation. The review's verdict is approve or approve with required changes, and 02b applies them.

### 04 Migration 0012, store, format versions, the mode setting
- **Goal.** The schema of design section E (five tables, the form's `revision`, the id table), the
  queries the later tasks need, and the setting key.
- **Closes.** DEP-30 (additive migration, all-or-nothing, second start, format versions); DEP-1 (off
  after install and upgrade).
- **Tests added.** `TestDEP30_Migration0012OnlyAdds`, `TestDEP30_FailedMigration0012LeavesTheDatabaseAsItWas`
  (store level, by the clashing-index method), `TestDEP30_SecondStartAppliesNothing`,
  `TestDEP30_FormatOneFormAndRequestStillLoad` with golden files, `TestDEP11_OneOpenRequestPerHold`
  (the index; ids from the id table are never reused), `TestDEP1_ModeIsOffWithNoRow`.
  `TestSchemaColumnsMatchSpec` and `latestSchemaVersion` updated, and the fixed numbers of the two
  existing upgrade test files moved forward, each listed in RESULT.md with the reason it is safe.
- **Done when.** `./ci.sh` passes; one migration file; no existing object's SQL in `sqlite_master` differs.

### 05 Upgrade tests on the v1.9.0 fixture
- **Closes.** DEP-30 (the upgrade), DEP-24 (nothing changes while off).
- **Tests added.** `TestDEP30_V190DatabaseUpgradesAtStartAndKeepsEveryRow` (start, migrate, restart,
  every table row for row, holds in all five states), the app-level
  `TestDEP30_FailedMigration0012LeavesTheDatabaseAsItWas` (`app.Run` stops and names the migration),
  `TestDEP24_V190ResponsesAreUnchangedWhileOff` (every recorded response, with an empty allow-list),
  `TestDEP24_NothingOfTheV190ContractIsRemoved`, `TestDEP23_UpgradedAccountsHoldNoNewScope`.
  The recorded-response assertions of the `d96a950`, `v1.1.0` and `v1.6.1` tests pass with no edit (their
  fixed counts were moved forward by 04).
- **Done when.** `./ci.sh` passes. These tests stay green, unedited, through every later task.

### 06 VERIFY the migration
- **Given.** The requirements (DEP-24, DEP-30), design section E and Compatibility, the code. Not the
  authors' results.
- **Do.** Run `./ci.sh` and report how many tests ran. Break the migration on purpose three ways (drop a
  column in a scratch copy of the file, split it in two, make it rewrite a table) and confirm a test goes
  red each time; restore. Build the new image; on a copy of the fixture and on a database written live by
  the `v1.9.0` image: upgrade, compare the reads, start twice. Force the failure, then start the real
  `v1.9.0` image on the result. Start `v1.9.0` on an upgraded database and confirm the refusal.
- **Done when.** A verdict per criterion of DEP-30 and DEP-24, with the command and its outcome.

### 07 The form
- **Closes.** DEP-2, DEP-3, DEP-4 on the server.
- **Do.** `internal/deployform` as in design B1 to B3; `GET`, `PUT /api/v1/admin/automation/form` with
  the audit entry; rule 5 of `tools/check_core_generic.sh` and its pin in `tools/ci_test.go`.
- **Tests added.** `TestDEP2_FormSaveNamesTheInvalidField` (a table: duplicate key, choice with no
  values, condition on a missing field, on itself, a loop, on a secret, a secret with a default),
  `TestDEP2_FormChangeIsAuditedWithBeforeAndAfter`, `TestDEP3_PresetAndTypedTextAreDistinctOnTheWire`
  (the answer types), `TestDEP4_HiddenFieldIsRefusedAndNeverRequired`,
  `TestDEP4_ConditionOnItselfOrInALoopIsRefused`, a table test of "shown" over chains of conditions.
  Permissions rows for the two routes.

### 08 The receiver and the test request
- **Closes.** DEP-21 (what the service receives at submit, signed; a test is marked), DEP-28, and the
  call path of DEP-5.
- **Do.** Design C1 and F: the optional interface and its types; the webhook's `deployment_requests`
  key, signing, the reply that decides, the five reasons, never a far-end body in an error; two receivers
  refuse the start; a shutdown cancels a call in flight;
  `FakeReceiver` and `TestDeploymentReceiver`; `internal/deployments` `Call` with the 30-second limit on
  a context a disconnect does not cancel, redaction of every secret of the submission in everything that
  comes back, and the `deployment_calls` row; `POST /api/v1/admin/automation/test-request`.
- **Tests added.** `TestDEP21_SubmitBodyAndSignature`, `TestDEP21_TestRequestIsMarked`,
  `TestDEP28_TestRequestStoresNothingAndNeedsNoHold`,
  `TestDEP28_OutcomesAcceptedRefusedAndEachNotDeliveredReason` (a plain 200 with no body is
  `invalid_reply`), `TestDEP28_WorksForTheLocalAdminInEveryMode`, `TestDEP5_ReceiverEchoIsRedacted`
  (message and field message redacted before the cut; a non-2xx body, a malformed body and a panic value
  never used; a secret with `&`, `<` and `"`), `TestDEP5_SecretReachesOnlyTheReceiver`.

### 09 The setting, testers, availability, the admin status
- **Closes.** DEP-1 (the setting and its preconditions), DEP-27 (admin side), DEP-29.
- **Do.** Design D1 and the `GET /api/v1/admin/automation` row of G: mode with audit; testers with
  audit and the refusal for someone who cannot hold; `Available(user)`; the status with what is missing.
- **Tests added.** `TestDEP1_ModeCannotLeaveOffWithoutFormAndReceiver`, `TestDEP1_ModeChangeIsAudited`,
  `TestDEP27_TesterChangesAreAudited`, `TestDEP29_StatusNamesEachMissingItem`, a test that a receiver
  removed from the config makes the feature unavailable without changing the stored setting.

### 10 Requests: submit, read, change, cancel
- **Closes.** DEP-5, DEP-6, DEP-9, DEP-10, DEP-11, DEP-12, DEP-18 on the server. Four routes.
- **Do.** Design A2 to A4, B3, C1, D2: the checks in order; the id drawn from the id table before the
  call; the call; the re-check inside the transaction, and `cancelled` with reason `not_stored` for the
  new id when it fails; storing with secrets stripped; `GET /api/v1/deployment-form` with the revision
  and the `form_changed` refusal; a change as a new request with `replaces`, stored in the transaction
  that cancels the old one and only while the old one is still scheduled; cancel by holder and by admin
  with a reason, `deployment_request.cancelled` queued after the commit; the two event types in
  `EventTypes()` with the test table that mirrors the spec's, and the payload builder in
  `internal/deployform`; the eight error codes and the two `details` keys.
- **Tests added.** `TestDEP5_SecretValueAppearsNowhere`, `TestDEP6_OnlyTheHolderCanAsk`,
  `TestDEP9_PastTimeIsRefusedAtTheTimeField`, `TestDEP9_TimeIsStoredInUTC`,
  `TestDEP10_FormIsCheckedBeforeTheReceiverIsCalled`,
  `TestDEP10_RefusalStoresNothingAndCarriesFieldMessages`,
  `TestDEP10_SlowOrUnreachableReceiverIsAutomationUnavailable`, `TestDEP11_OneOpenRequestPerHold` (two
  submits at once), `TestDEP12_HolderChangesAndCancelsOnlyWhileScheduled`,
  `TestDEP12_ChangeIsANewRequestValidatedAgain` (accepted, refused, not delivered, the old one due
  meanwhile, two changes at once), `TestDEP12_CancelTellsTheService`,
  `TestDEP12_AdminCancelNeedsAReasonAndIsAudited`, `TestDEP12_HolderCancelsAnOverdueRequest`,
  `TestDEP2_FormChangedIsItsOwnRefusal`,
  `TestDEP2_RequestKeepsItsLabelsAndAnswersAfterAFormEdit`, `TestDEP18_UndeployOnlyOnTheCallersDeployedHold`.

### 11 Schedule and status
- **Closes.** DEP-13, DEP-14, DEP-15, DEP-21 (the events), DEP-22, DEP-23 (the two scopes and routes).
- **Do.** Design A3, A5, C2, C3: `Run` and `RunOnce` with an injectable wait, started by `internal/app`
  and stopped before the dispatcher and the store close; `deployment_request.due` queued inside the
  transaction that makes a request due; the receiver webhook passing the two types whatever its `types`
  says; a first report that arrives before the request is stored answers 404 and succeeds when tried again;
  `observed_at` with its default and its 2-minute limit;
  overdue computed on read; the two scopes; the read; the status report with its four refusals; `TestSVC3_` and
  `svcDesignRoutes` amended for seven scopes; the Service accounts UI test that counts scopes is left to 16.
- **Tests added.** `TestDEP13_ScheduledRequestBecomesDueAtItsTime`,
  `TestDEP13_DueAtStartWhenTheTimePassedWhileDown`, `TestDEP13_OverdueTenMinutesAfterDueWithNoStatus`,
  `TestDEP14_StatusIsShownToTheHolderAndToNoOtherUser`,
  `TestDEP14_ReportForAMissingOrEndedRequestHasItsOwnError`,
  `TestDEP15_ResolvedValueAndFailureReasonAreShown`, `TestDEP22_ServiceThatGetsNoEventStillCarriesOutADueRequest`,
  `TestDEP22_ReadLeavesOutBalancesLedgerSettingsAndAudit`, `TestDEP23_EachNewIntegrationRouteHasItsOwnScope`,
  `TestDEP10_LateAcceptStoresNothingAndItsReportIsNotFound`,
  `TestDEP12_AdminClosesARequestThatIsDueOrInProgress` (both need the status route).

### 12 VERIFY the secrets
- **Given.** DEP-5, design section F, the code as of task 11. Not the authors' results.
- **Do.** Run the DEP-5 tests and report the count. Then attack: a secret in every field type's place;
  a refusal, a 500 from the receiver, a timeout, a panic, a reply of 1 MiB, a reply that echoes the
  secret split across fields; a change; a test request; malformed JSON around a secret; a secret equal
  to a field key. After each, search the database file and its log, every read route as every principal,
  the process log and a second hook's deliveries. Remove the redaction and the stripping one at a time
  and confirm a test goes red; restore.
- **Done when.** Every place in the table of section F has a result, and any leak is a finding with its path.

### 13 Hold changes, undeploy with release, the charging pins
- **Closes.** DEP-17, DEP-19, DEP-20.
- **Do.** Design A6 and A7: the store function called in the four hold-end writers and at the start of
  a pending release, its events queued after the commit (before any `hold.released`) and built by
  `internal/deployform`; `completeRelease` gaining a second condition, a hold whose latest request is a
  succeeded undeploy with the option and whose setup this poll does not report, asked of the store
  inside the poll's write transaction; no Deploy or Undeploy between a
  success and the next successful poll; the prune of old calls, ended requests and id rows.
- **Tests added.** `TestDEP20_ARequestEndsWithItsHold` (holder release, forced release, service release,
  pending release completing, transfer accept, and a pending release starting; each with a scheduled, a
  due and an in-progress request; no `cancelled` when the transaction rolls back),
  `TestDEP19_ReleaseWhenDeletedReleasesAtThePollThatNoLongerSeesTheSetup` (nothing while still reported;
  nothing without `succeeded`; a later request withdraws it),
  `TestDEP19_AFailedUndeployNeverReleases`, `TestDEP19_OptionOffKeepsTheHoldAndOffersDeployAgain`,
  `TestDEP17_ARequestNeverChangesACharge`, `TestDEP17_RateRuleUntilReportedDeployedThenTheReportedWeight`.

### 14 What a user may do, and the whole permissions matrix
- **Closes.** DEP-1, DEP-7, DEP-16, DEP-23, DEP-24, DEP-27.
- **Do.** Design D1 to D3 and the last admin route: the `automation` object in `GET /api/v1/setups` (on a
  free setup and on the caller's own hold) and `open_request` in `GET /api/v1/me/holds`, both absent when
  they do not apply; availability only for an active SSO user who can acquire;
  `GET /api/v1/admin/automation/requests`; the gate on every route.
- **Tests added.** `TestDEP1_OffAfterInstallAndEveryRequestRouteAnswersNotConfigured`,
  `TestDEP1_OpenRequestsRunToAnEndAfterTheModeMovesBack`, `TestDEP27_NonTesterGetsExactlyWhatOffGives`,
  `TestDEP27_TestingToOnNeedsNothingElse`, `TestDEP16_AdminSeesOpenRequestsAndTheLastResultPerSetup`,
  `TestDEP7_HoldWithoutARequestIsUnchanged`, `TestDEP1_ReceiverRemovedMakesTheFeatureUnavailable`,
  the permissions matrix complete for all fourteen routes and every principal, with a service account
  that holds every other scope; no `automation` object for a manager-only user or the local admin. `TestDEP24_*` of task 05 still pass unedited.

### 15 VERIFY the permissions
- **Given.** DEP-1, DEP-6, DEP-14 (as amended by owner decision 7), DEP-23, DEP-27; design A2, D, G; the code.
- **Do.** Run the matrix and report the count. As each principal, in off, testing (tester and not) and
  on, call every new route and every changed route, and diff the non-tester's responses in testing
  against off. Try another user's request id, a released hold's, an admin submitting for a holder, a
  manager-only user, the local admin, a service token on a user route and a session on an integration
  route, each scope alone. Remove one gate at a time and confirm a test goes red; restore.

### 16 UI: admin
- **Closes.** The UI criteria of DEP-2, DEP-3, DEP-4, DEP-16, DEP-27, DEP-28, DEP-29.
- **Builds.** From the approved `UX.md`: the shared form renderer; the Automation page; the form editor
  and Preview; the test request dialog; the request table; the two scopes on Service accounts; the
  navigation entry.
- **Tests added**, beside each page, with `mockApi`: `DEP-2 fields in the admin's order`,
  `DEP-2 preview shows the unsaved form`, `DEP-3 text box only for a specific value`,
  `DEP-4 dependent fields appear and disappear without losing answers`,
  `DEP-16 overdue and failed stand out`, `DEP-29 each item says what to do`, and one each for the
  testers list (DEP-27) and the three outcomes of a test request (DEP-28).

### 17 UI: the row, Deploy, Acquire and deploy
- **Closes.** The UI criteria of DEP-1, DEP-5, DEP-6, DEP-8, DEP-9, DEP-10.
- **Builds.** From the approved `UX.md`: the row states of design section H; the Deploy dialog on the
  shared form renderer; Acquire and deploy; the form that changed under an open dialog.
- **Tests added.** `DEP-1 no automation field, no new action` (and the existing Setups tests pass
  unedited), `DEP-5 secret is masked and blank means the default`, `DEP-8 acquire and deploy acquires
  first, then shows the form`, `DEP-8 a failed acquire never shows the form`, `DEP-8 closing the form
  leaves the hold`, `DEP-9 zone is named and the button says which`, `DEP-10 field messages at their
  fields, answers kept`.

### 17b UI: details, Undeploy, Transfer
- **Closes.** The UI criteria of DEP-12, DEP-14, DEP-15, DEP-18, DEP-19, DEP-20.
- **Builds.** The details section for every phase, with Change (a replacing request, secrets typed
  again) and Cancel; the Undeploy dialog; the Transfer sentence on Setups and on My usage.
  `docs/ui-notes.md` gains the new screens.
- **Tests added.** `DEP-18 undeploy dialog`, `DEP-19 option is unticked and says what each choice costs`,
  `DEP-20 transfer dialog says the request is cancelled` (both pages), and one each for the details in
  every phase (DEP-14, DEP-15) and for Change and Cancel (DEP-12).

### 18 The whole path as one Go test
- **Closes.** DEP-25 inside `./ci.sh`; DEP-22.
- **Test added.** `TestDEP25_WholePathWithAScriptedService`, with a neutral form of the same shape as the
  owner's (two choices, two fields that depend on one, two text fields with a preset, two secrets): off,
  a developer sees nothing; the admin saves the form, sends a test request, names a tester, moves to
  testing; a second developer still sees nothing; on; acquire, then deploy at a set time with the
  dependent fields; the clock moves; due; in progress; reported deployed; undeploy with release; released.
  Then the three variants: a refused submit, a receiver that is down, a service that ignores the due event.

### 19 The whole path in a browser
- **Closes.** DEP-25, DEP-8.
- **Builds.** The scripted receiver in `e2e/browser/reporter/` (accept, refuse with field messages, go
  down, ignore `deployment_request.due`); `deployment_requests: true` and the two event types in
  `e2e/config.integration.yaml`; steps D1 to D14 in `integration.spec.ts` with the owner's sample form,
  through the UI. `e2e/run.sh integration` and `e2e/run.sh both` pass on the alternative ports.

### 20 VERIFY the end-to-end scenario and the whole
- **Given.** The requirements as revised on 2026-12-29 (their "Revisions" table), the design, the code.
  Not the authors' results.
- **Do.** `./ci.sh`, `e2e/run.sh both`, `e2e/run.sh integration`, with counts. Requirement by
  requirement: the named test exists, runs, and goes red when the behaviour is broken (one deliberate
  break for each of DEP-1, 5, 6, 10, 11, 13, 17, 19, 20, 27, 30). The upgrade with the real image once
  more. A hand walk of the UI against `UX.md` and against the clutter rule: no action shown to someone
  it cannot apply to. A search of the tree for customer names, for "connector", and for the sample
  form's names in core.
- **Done when.** A table of DEP-1 to DEP-30 with verdict and evidence, and a list of anything unverified.

### 21, 22 Documentation; 23 its check
- **Closes.** DEP-26.
- **21.** The sixth job in `docs/integrating.md` as listed in the design's Documentation deliverables,
  with the present "deploy on `hold.acquired`" and "held, not deployed: deploy it" rules replaced for a
  service that carries out requests;
  every example run against `e2e/integration-stack.sh` and pasted from the real output.
- **22.** `docs/extending.md`, `docs/deploying.md`, `README.md`, `docs/ui-notes.md`, `docs/progress.md`;
  in RESULT.md, the rows for `docs/decisions.md` and the final list of spec-source edits, which the
  orchestrator records.
- **23.** An agent that wrote neither: builds a minimal service from `docs/integrating.md` alone and
  carries out one request with it; re-runs each example; checks every list of events, scopes, settings,
  error codes and upgrade steps against the code.
