# Decisions: deployment requests

Format: date, decision, why, who decided. Decisions that go to `docs/decisions.md` are numbered there
from D124; this file is the job's own log.

## 2026-12-29 The owner's answers to the 11 assumptions (asked in one batch, all answered)

| # | Assumption | Owner's answer | Same as the default? |
|---|---|---|---|
| 1 | Secrets | Pass through: Hourglass hands them to the service at submit and keeps nothing | yes |
| 2 | Transfer of a hold with a scheduled request | The request is cancelled; the transfer dialog says so | yes |
| 3 | Who writes the form | Admin only | yes |
| 4 | Cancelling a running request | Not possible | yes |
| 5 | Undeploy form | None: a time and the release option only | yes |
| 6 | "Release when deleted" default, and the row's buttons | **Unticked by default; the row of a deployed setup keeps Release beside Undeploy and Transfer** | no (default was ticked, Undeploy replacing Release) |
| 7 | What other users see of a request | **Nothing: only the holder and admins see anything about a request** | no (default was "that it exists and when") |
| 8 | The UI's term for the integration service | "Automation"; the documents keep "integration service" for the builder | yes (the recommended term) |
| 9 | Overdue threshold and scheduling horizon | 10 minutes; no limit on how far ahead | yes |
| 10 | Testers | People the admin names; admins are not testers automatically | yes |
| 11 | Form changes after going live | Reach every developer at once; no draft form | yes |

Who decided: the owner. Consequences the design must carry: answer 7 overrides the third criterion of
DEP-14 and the two rows of sample screen 1 that show another holder's request; answer 6 overrides
sample screens 1 and 9.

## 2026-12-29 Decisions taken in the design

Recorded in `docs/decisions.md` as D125 to D136 (D124 is the owner's answers above). REVIEW marks the
ones the owner should look at: D125 (the service's decision is in the body of a 200), D129 (the holder
can cancel an overdue request; an admin can close a stuck one), D130 (a request in progress is closed
with its hold), D131 ("release when deleted" needs the service's success and the setup gone, and the
poll carries it out), D132 (the badge of the caller's own undeployed hold), D134 (the fixture is
recorded from the source at the tag and checked against the released image). Who decided: the
orchestrator, as the design's author; each has a default the build follows unless the owner says otherwise.

## 2026-12-29 The independent design review (D5) and what it changed

Verdict: approve with required changes. 3 blockers, 15 should-fix, 9 minor; all blockers and should-fix
items were applied to the design the same day. Who decided: the orchestrator, on the reviewer's evidence.

| Finding | Change to the design |
| --- | --- |
| B1 a change could leave the two sides on different revisions | A change is now a new request with `replaces`, stored in the transaction that cancels the old one. No revisions. One route fewer (14). |
| B2 the request id had no source | Ids come from an `AUTOINCREMENT` table, one committed row per attempt; never reused. A fifth table. |
| B3 "missing from the read means drop it" could drop a good request | The service reports `in_progress` before starting, and drops an accepted request only when the read still lacks it after 2 minutes. A shutdown cancels a call in flight. |
| S1 existing tests with fixed counts | Compatibility lists the six tests that are moved forward; "unchanged" now claims only the recorded responses. |
| S2 the guide tells a service to deploy every hold | The documentation deliverable replaces those two rules; an open point covers services during testing. |
| S3 redaction gaps (cut or JSON-escaped secrets) | A non-2xx or malformed body and a panic value are never used; `message` and `fields` are redacted before the cut. |
| S4, S5, S6 who sees what | Ended requests are hidden when the feature is not available; available needs a user who can acquire; the flag is per free setup, not per list. |
| S7 wrong action offered until the next poll | Neither Deploy nor Undeploy between a success and the next successful poll. |
| S8, S9 the release path | The poll releases the hold (success and setup gone), through the collector's own `completeRelease`. No status releases anything. |
| S10 no transfer warning on My usage | `open_request` on the caller's holds in `/me/holds`. |
| S11, S12 events | The receiver always gets the two types; both are queued inside the transaction. |
| S13 a running request ending with its hold | Marked REVIEW (D130); a due deploy is cancelled when a release becomes pending. |
| S14 a change after the form was edited | The current form; a form revision with `form_changed`. |
| S15 import cycle | The payload builder is in `internal/deployform`, a leaf. |
| M1 to M9 | `hold_id` checked first; the DEP-7 test excludes `automation`; the admin reads and the late events named under "Found in the requirements"; `not_configured` on a retried report; `observed_at` rules; wording per action; the 90-day note; a Release section. |

Two questions the reviewer raised for the owner are open points in the design: whether a release or a
transfer should end a request already in progress, and whether the setup disappearing should be enough
to release when the service never reports success.

Brief lesson for the next spawn: none of the four agents broke the reporting contract.

## 2026-12-29 The re-check (D7) and what it changed

Verdict: approve with required changes, no blockers. Of the D5 findings it found B1, B2 and all but four
others resolved; B3, S1, S9 and S12 partly. Everything it raised was applied the same day; the result
was not checked a third time. Who decided: the orchestrator, on the reviewer's evidence.

| Finding | Change |
| --- | --- |
| R1 a 404 on an early `in_progress` report could drop a good request for now | A 404 within 2 minutes of accepting means "not stored yet, try again" (design C1, C3, the guide, D133). |
| R2 A2 read literally refused every change | The open-request check excepts the request named by `replaces`; a `replaces` that is not this hold's scheduled request has its own refusals. |
| R3 one more test file holds a fixed count | `internal/app/upgrade_v110_test.go` added to Compatibility, D127 and the plan. |
| R4 `cancelled` queued inside a transaction could announce a cancel that rolled back | `due` is queued inside its transaction, `cancelled` after the commit; write transactions are serialized, so the order still holds (design A7, C2; D130, D133). |
| R5, R6 the poll-driven release | `completeRelease` gains a second condition and asks the store inside the poll's write transaction; `internal/deployments` releases nothing. |
| R7 to R12 | A leftover checklist warning removed; Undeploy offered again once a later poll still reports the setup; `form_revision` for deploy only; the pending-release start in the DEP-20 test; id rows and pruning; a task number. |
| P1 task 04 could not pass `./ci.sh` | The fixed counts of the two existing upgrade test files move with the migration, in task 04. |
| P2 task 10 needed an event type task 11 added | The two event types, their test table and the payload builder move to task 10. |
| P3 task 13's tests outside its scope | `internal/api` tests added to 13; the DEP-7 test moves to 14, which adds the field it excludes. |
| P4 to P6 | 18 runs before 16, not beside it; the UI test names are in cards 16, 17 and 17b; the developer UI is split in two tasks (17, 17b). |
| N1 the sample screens' name for the service | Removed from everything this job wrote. It remains in `docs/design/deployment-requests-requirements.md` line 339, which is the owner's file and was not edited, and on the canvas the documents link to. For the owner to decide before any commit. |

## 2026-12-29 The owner asked for the contradictory and untestable items to be resolved

Decided by the owner (direction), worded by the orchestrator. Each criterion the design had listed under
"Found in the requirements" was reworded in `docs/design/deployment-requests-requirements.md` to the
reading the design took; the old and new wording are in that file's "Revisions" table, and the
assumptions section now records the owner's 11 answers. Recorded as D137. Four tests were added to the
design and to cards 10, 11 and 14 for criteria that had none. The requirements file no longer quotes the
sample screens' name for the service (finding N1); the link to the canvas is still in `INTENT.md` and in
the requirements, for the owner to keep or drop.

## 2026-12-29 Models for the build

Decided by the owner: all the work is done by Opus 5.6 and validated by Fable 5.2. The plan's Model
column, its "Models" note and a new note on what each verification covers were changed to match. This
replaces the skill's "cheapest tier that will do" for this job.


## 2026-12-29 Phase B: the owner's go-ahead for the build

Decided by the owner, in the kick-off message copied into `INTENT.md`:

- The message is the go-ahead for the plan's first checkpoint. Order and cards as in `PLAN.md`; 01 first.
- The REVIEW decisions D125, D129 to D132 and D134 stand as designed.
- The UX checkpoint stays: after 02, 03 and 02b, stop and bring the owner the open questions before any
  UI task; the backend tasks carry on meanwhile.
- Build decisions go to `docs/decisions.md` from D138. Requirements win over the design; a disagreement
  stops the work. Every verifier treats the design as fallible.
- Git: branch `feat/deployment-requests` from `main`; only the orchestrator runs git writes; first commit
  the design-run files, then one local commit per passed verification, naming paths; no push, tag or
  pull request without asking.

Decided by the orchestrator, to keep the owner's "task agents never run git writes": the detached
worktree at `v1.9.0` that task 01 needs is created and removed by the orchestrator, not by the agent.
The first commit holds the files the owner listed (INTENT, PLAN, DECISIONS, CONTRACT, briefs, results);
the design tasks' `PROGRESS.md` files and `_footer.md` are left untracked.

## 2026-12-29 Task 01 (the v1.9.0 fixture): done, to be verified by 06

- The released image started on a copy of the fixture without migrating. All 30 reads that need no SSO
  session returned the recorded status; 24 bodies were identical and 6 differed only in fields the check
  itself moves (session token, last sign-in, server time, poll age, the collector's first poll).
- Finding, not a stop: at first start the image added one settings row, `seed_state`, which the fixture
  lacks because the recorder does not go through the application's start. It is the release's documented
  start-up marker (SET-7), not a migration. Judged by the orchestrator not to be "the upgrade behaving
  in a way the design did not expect"; told to the owner. Task 05's row-for-row test and verifier 06
  must account for the row: every fixture row kept, and this one row added by any first start.
- The image check depends on the date (the stored weights report expires 24 hours after
  2026-12-29T15:50Z; from January the first start closes December). Verifier 06 is told.
- The detached `v1.9.0` worktree stays in the scratchpad until 06 has passed.

## 2026-12-29 Task 02 (UX design): done, with three design/requirements disagreements for the owner

The designer reports, and did not settle (tasks/02-ux-design/RESULT.md, "Decisions for the orchestrator"):
1. DEP-14 asks for phase, message and last-updated time on the holder's Setups row; design H puts only
   the message there.
2. DEP-7 says the holder's undeployed hold reads "Acquired" on every page; the design changes the badge
   on Setups only (D132), and `/me/holds` gains only `open_request`, so My usage cannot follow.
3. DEP-5 says a blank secret means the service's default; design B1 lets a secret be required and B2
   refuses a blank required field.
The owner's rule: the requirements win, stop and tell the owner. Told to the owner the same turn. The
review (03, fable) is asked to confirm or refute each. Work that does not touch these points carries on
(04, 05, 06: storage and upgrade). Task 07 (the form's validation, point 3) does not start until the
owner has answered. The designer also lists API fields the UI needs that the design does not name, for
tasks 07, 09, 10 and 14 (UX.md section 15): adding them changes the design, so they go to the owner at
the UX checkpoint with the five open questions.

## 2026-12-29 Task 04 stopped on a fixed count the plan did not list; allowed, REVIEW

Task 04 wrote migration `0012` and stopped, as its card says, because two existing assertions outside
its list fail with any new migration: the two `schema_migrations` row counts (`len(want)+3`) in
`internal/store/migrate0009_test.go`. Decided by the orchestrator: 04 may move both to `+4` and change
nothing else in that file. Why: they count migrations applied after schema 8, the same kind of count the
plan already moves with the migration; `./ci.sh` cannot pass otherwise. The design's Compatibility list
and D127 name six tests and miss this one; the design is not edited (that needs the owner). To be
recorded in `docs/decisions.md` as a REVIEW decision, told to the owner, and checked by verifier 06.
The same agent was resumed with its context. Its migration choices where the design is silent (CHECK
constraints on five columns; no foreign key on `replaces` and `deployment_calls.request_id`; null
`request_id` and `setup_name` for a test call) stand as "simplest option" until 06 has checked them.

## 2026-12-29 Task 04 (migration 0012, store, formats, mode): done, to be verified by 06

`./ci.sh` passes; the agent reports 885 top-level Go tests (2138 with subtests), none failed or skipped.
Only the plan's counts and lists moved, plus the two lines allowed above. Carried forward:
- **For the owner, before task 13 (possible design/requirements disagreement).** The design prunes ended
  requests after 90 days. If an undeploy succeeded with "release when deleted" and the provider still
  reports the setup 90 days later, the prune would remove the request and the hold would never be
  released; DEP-19 sets no such limit. The agent recommends that the prune keep the latest request of an
  active hold. The store's prune follows the design for now and nothing calls it yet. Not settled.
- **For the briefs of 08 and 10.** Log a call row for every submit attempt, and set `CreatedAt` when the
  request is stored: the id prune and "latest request" depend on both.

## 2026-12-29 Task 05 (upgrade tests): done, to be verified by 06

The agent reports the upgrade from `v1.9.0` behaved as the design expects: every row kept, all 361
recorded responses equal with an empty allow-list, no product code, fixture or existing assertion
changed; `./ci.sh` exit 0, 890 top-level Go tests (2143 with subtests). Its stated gaps, passed to 06 to
judge: rows a start may add (the migration's row, `seed_state`, one collector run per start); responses
compared as decoded JSON, not byte for byte; events not compared.

## 2026-12-29 Task 03 (UX review, fable): approve with required changes

2 blockers, 13 should fix, 14 polish; none of the nine walkthroughs ends in a dead end. Both blockers
are contract points for the owner: B1, the designer's default for open question 2 (a confirmation before
Release during a deploy) goes against DEP-19, so the UI tasks build the requirements' reading until the
owner says otherwise; B2, DEP-7 has no screen on My usage. The reviewer finds all three reported
disagreements real: DEP-14 narrowly (no API change needed); DEP-7 needs one optional field on
`/me/holds` or a reworded DEP-7; DEP-5 is a gap the design never closes. Eight questions for the owner.
Also: the design promises admins the status code of a failed call, and `deployment_calls` has no column
for it; the reviewer suggests keeping it in `message`. For the owner with the other unnamed fields.
Unproven: no width measured in a browser; nobody opened the sample-screen canvas. 02b: the same designer
is resumed with `tasks/02-ux-design/BRIEF-02b.md`.

## 2026-12-29 Task 02b done; the UX checkpoint is reached

The designer applied 27 of the review's 29 findings in full and two polish items in part; none declined.
`UX.md` section 17 holds eight questions for the owner. Put to the owner the same turn, with the 90-day
prune against DEP-19 (from task 04). What waits on which answer: task 07 on question 5 (a required
secret) and question 8 (fields the design does not name; also 08, 09, 10, 14); task 13 on the prune;
task 14 and 17b on question 3 (My usage); every UI task on all of them. The UX pass is committed after
06 has finished, so that the verifier's before-and-after `git status` is not disturbed.

## 2026-12-29 The owner's answers at the UX checkpoint

The owner: "I accept your recommendations". Read as the recommended option of each of the nine
questions: 1a 2a 3a 4a 5a 6a 7a 8b 9a; the table is in `tasks/OWNER-ANSWERS-UX.md`, and the reading was
stated back to the owner. Two answers change requirements (2: DEP-19 gains a confirmation before Release
while a deploy is starting or in progress; 6: DEP-14 shows nothing on the row after a confirmed
success); 7 rewords DEP-5 to allow a Show button; the rest change the design only.

Decided by the orchestrator, added to the plan (not in the original task list, needed to carry the
answers): 03c, an opus task that writes revised copies of the requirements and the design, the decision
rows D138 to D140 and the card amendments; 02c, the designer applies the answers to `UX.md`; 03d, a fable
check of both before anything is installed. The copies are written in the task folder, not in place,
because verifier 06 is running tests in the tree; the orchestrator installs them after 06 and 03d.

## 2026-12-29 Task 02c (answers applied to UX.md): done, to be checked by 03d

All nine answers are in `UX.md` as the specification. Two places go past the letter of an answer and
are put to the owner: Release also asks first when a deploy is overdue (answer 2 named "starting or in
progress"); answer 6 is applied to undeploys as well as deploys. Note for task 07: the admin form's read
and save must return `revision`, or the overwrite check of answer 8(b) cannot work.

## 2026-12-29 Task 03c (answers folded into copies): done, to be checked by 03d

Three requirement ids (DEP-5, DEP-14, DEP-19) and 19 design sections changed in the copies; no change
to migration `0012`; the route count per task is unchanged. Reported as not fully carried: nothing
stored says a success was once confirmed, so after a manual undeploy the row could show the old deploy
status again; and a holder who no longer has the feature cannot see an admin's reason. `UX.md` 2.2 and
the design copy differ in three row cases. All passed to 03d to judge. Nothing is installed yet.

## 2026-12-29 Task 06 (VERIFY the migration, fable): pass; 01, 04, 05 verified and committed (87d66f5)

Run uncached by the verifier: 899 top-level Go tests (2152 with subtests) and 520 UI tests, none failed
or skipped. Four named breaks and four more each turned a named test red and were restored. The new
image took a fixture copy and a live `v1.9.0` database to schema 12 once; a forced failure named `0012`
and left the file unchanged; `v1.9.0` then started on it; `v1.9.0` refuses an upgraded database.
Seven findings, none blocking:
1. The app-level `TestDEP30_FailedMigration0012LeavesTheDatabaseAsItWas` failed once in about 475 runs
   with SQLITE_BUSY (a test timing defect). Fix task 06b (opus), re-check 06c (fable), before 07.
2. Gap in proof: the design says "byte for byte"; responses are compared as decoded JSON. Reported to
   the owner as unverified; the fixture holds decoded JSON, so it cannot prove bytes.
3. Gap in proof: no event is compared with `v1.9.0` (the fixture recorded none).
4. The 90-day prune against DEP-19: answered by the owner (9a).
5. The design's Compatibility list omits `migrate0009_test.go`: recorded as D139 (REVIEW).
6. Pre-existing `-shm` and `-wal` files in `testdata/upgrade-v1.1.0/`, ignored by `.gitignore`; left alone.
7. The CHECK constraints mean a later new value needs a table rebuild; nothing designed is made
   impossible. To be recorded as a decision in `docs/decisions.md`.
Not verified by 06: byte equality for SSO users' reads and for writes; the forced failure on the live
database; the three older fixtures against an image. The scratch worktree at `v1.9.0` was removed.

## 2026-12-29 Task 03d (VERIFY the answers carried, fable): fail, narrowly; the copies are not installed

All nine answers are carried into the requirements copy, the design copy, `UX.md` and the card
amendments; no hunk traces to no answer; every new field is served from `0012` with no new column; the
route counts are unchanged; D138 to D140 are sound. The fail is on one subject, the holder's Setups row
after a reported success: B1, a success the poll contradicts and a confirmed success later changed by
hand give the same response, and the three documents treat it three ways (needs the owner); B2,
`UX.md` R12 shows only "Releases when the setup is gone" where DEP-14 and the design copy want the
status too; B3, on a hold pending release `UX.md` keeps "Deployed by automation" for good. Six minor.
Five questions put to the owner (RESULT.md, "Questions for the owner"), with the orchestrator's
recommendations 1c, 2a, 3a, 4b and 5 as designed. After the answers: 03e (opus) fixes the copies and
`UX.md`, 03f (fable) re-checks, then the orchestrator installs and commits.
Decided by the orchestrator: task 07 (the form) does not wait for this. Its subject, answers 5 and 8(b),
was checked as carried and lies outside the failing subject; its brief cites the design copy's form
sections and the card amendment. It still waits for 06c.

## 2026-12-29 The owner's second-round answers (after 03d)

The owner: "I accept your recommendation." Read as 1c, 2a, 3a, 4b and 5 as designed, numbered 10 to 14
in `tasks/OWNER-ANSWERS-UX.md`: a column in migration `0012` records when a poll confirmed a success;
Release asks first when a deploy is overdue too; the row is cleared after a confirmed undeploy too; the
page reads the hold again before it releases; a holder without the feature not seeing an admin's reason
is accepted. Decided by the orchestrator, to carry them: 03e (the author of the copies, resumed, now
also editing `UX.md` so one author states the row rule in all three places), 03f (fable re-check), then
04b (opus: the column, reopening task 04's migration, which is committed locally and not released) and
06c (fable) widened to re-check 04b with 06b. Order in the tree: 06b, 04b, 06c, then 07.

## 2026-12-29 Task 03e (findings of 03d closed): done, to be re-checked by 03f

The column is `deployment_requests.confirmed_at` (nullable, in `0012`): card 04b adds it, card 13 (the
poll) sets it, card 14 reports it as the optional `confirmed` in `/setups`, card 17 builds the row from
it. The row rule is one table, R1 to R8, in design H. The author raises: a failed request stays on the
row after a manual deploy (DEP-14 to the letter); a deploy can still start between the page's second
read and the release; "a call row for every attempt" stays in the cards only. For 04b: databases that
already ran the committed `0012` must be made anew (none is released). Decision rows now D138 to D142.

## 2026-12-29 Task 03f (re-check, fable): fail, narrowly, on a new point; the copies are still not installed

The subject 03d failed on is closed: every combination falls in exactly one of R1 to R8 and the three
documents, the `/setups` fields and the cards agree. All 14 answers are carried; all 50 hunks trace to
an answer; `confirmed_at` is consistent across cards 04b, 13, 14 and 17. One blocking finding, new with
answer 13: the read before Release is written without a bound in the design copy (line 512), `UX.md`
8.2, card 17b and D140, while the design copy (line 503) promises a user without the feature "exactly
as today"; unbounded, it changes Release while off, against DEP-24 and DEP-1, with no test to catch it.
Six wording findings. The author's three points are judged acceptable; "a call row for every submit
attempt" is to be recorded as a decision. Not the same point as 03d's failure, so not the owner's
"fails twice on the same point" stop. Two questions put to the owner: whether Release checks first on
every hold of someone with the feature or only when the page showed an open request (orchestrator
recommends the latter); whether a failed deploy stays on the row after a deployment by hand
(recommends keeping DEP-14 as worded). Then 03g (opus fix) and 03h (fable, the seven findings only).
Decided by the orchestrator: 04b does not wait; the `confirmed_at` design and card 04b passed this
check, and 04b is briefed from the copy's verified sections.

## 2026-12-29 Task 06b (the SQLITE_BUSY test fix): done, to be re-checked by 06c

Confirmed a test defect: the test's last, successful start is stopped during its first poll, and the
cancelled transaction is rolled back on its own goroutine, so SQLite can still hold the file after
`Run` returns. Only `internal/app/upgrade_v190_test.go` changed: the two final reads share one handle
with a 10-second busy timeout; no assertion dropped. Before: 9 failures in 8040 runs under load; after:
6000 of 6000, and 1000 of 1000 with `-race` run alone (an earlier `-race` loop overlapped with other
load had 3 failures on the 10-second start deadline, not SQLITE_BUSY; 06c is told). Four breaks went
red. Open, for the owner: the row-for-row `v1.9.0` test and the older start tests (`v1.1.0`, `v1.6.1`,
branding) appear open to the same race, far more rarely and not observed; adding the timeout to their
shared read helpers would edit existing tests outside this plan. Not done.

## 2026-12-29 The owner's third-round answers (after 03f)

The owner: "I accept your recommendations". Read as: Release reads the hold again first only when the
page showed an open request for that hold (15b); a failed deploy stays on the row after a deployment by
hand, as DEP-14 is worded (16a). The follow-up on the older start tests' read helpers carried no
recommendation and is not covered by the reply; not done. 03g (the same author, resumed) fixes; 03h
(fable, fresh, narrow) re-checks; then the copies are installed.

## 2026-12-29 Task 04b (the confirmed_at column): done, to be re-checked by 06c

Migration `0012` has the nullable `confirmed_at`; the store has `DeploymentRequest.ConfirmedAt`, the
query `DeploymentRequestsToConfirm` and the setter `Tx.ConfirmDeploymentRequests`; nothing calls them
yet. One existing test line changed (`internal/store/store_test.go`, the column list). The agent
reports `./ci.sh` passing and 891 top-level Go tests (2160 with subtests). For task 13's brief: run the
query and the setter in one transaction with the same poll time; the setter checks only "not yet
confirmed" and "succeeded".

## 2026-12-29 Task 03g (findings of 03f closed): done, to be re-checked by 03h

The read before Release happens only when the page showed an open request for that hold; DEP-7 has its
original wording. New test `DEP-19 release with no request shown reads nothing first` (design Tests
table, card 17b; card 20 breaks it on purpose). Decision rows are now D138 to D144 (D143: the limit that
a deploy started in another tab is not noticed when the page showed no request; D144: a call row for
every submit attempt). Raised for confirmation: a user who lost the feature while a request was open is
still shown it, so the page reads first for them. Passed to 03h to judge.

## 2026-12-29 Task 03h (narrow re-check, fable): pass; the copies can be installed

Every sentence about the read before Release, in all five files, is bounded; DEP-7 has its original
wording; the new test is in the Tests table and in cards 17b and 20; no hunk lacks an answer. Four
notes, none blocking: (1) card 17b lacked the exception for a user who lost the feature with a request
still open: clause and test case added by the orchestrator in `PLAN-AMENDMENTS.md`; (2) the other-tab
limit is recorded in D143 only; (3) row 15 of `OWNER-ANSWERS-UX.md` was worded wider than the answer:
corrected; (4) two older general sentences in the design copy (lines 510 and 567) lack the same
exception: left as they are, since an edit after the pass would be unchecked; noted for the
documentation tasks. The user who lost the feature with a request still open gets the read: judged
settled by answers 2, 13 and 15 with DEP-1; offered to the owner as an optional question. Installing
waits for 06c to end, so that no document changes under its test runs.

## 2026-12-29 Task 06c (re-check of 06b and 04b, fable): pass; documents installed; two commits

06c: pass for both. 900 top-level Go tests (2169 with subtests) run uncached, none failed or skipped;
the test looped 4300 times with no failure (the pre-fix test failed 9 of 3000 in a scratch copy); five
breaks went red and were restored. Findings, none blocking: (1) no test pins "latest by `created_at`,
then `id`" in the confirm query (the code is right): given to task 13, which first calls it; (2)
`go test ./internal/app/ -count=N` in one process fails two `TestEXT*` tests from the second iteration,
on `v1.9.0` too, so it predates this job; (3) the other read-only test helpers have no busy timeout.
Not verified: UI targets uncached; whether any long-lived database ran the first `0012`.
The orchestrator then installed the checked copies over the two documents in `docs/design/`, appended
D138 to D144 to `docs/decisions.md`, ran `./ci.sh` (exit 0, 42 of 42), and committed: `4adf406` (the UX
pass, the answers, the documents, the decisions) and `d2b0f95` (`confirmed_at`, the test fix). The
`.new` copies in `tasks/03c-owner-answers/` are left untracked; they equal the installed documents.
Task 07 started.

## 2026-12-29 Task 07 (the form, server side): done, to be verified by 12

Two routes (the count went 61 to 63); `./ci.sh` passes; the agent reports 908 top-level Go tests (2253
with subtests) and 520 UI tests. `internal/store` unchanged. The only existing assertion changed is the
route count, plus rows added to the permissions and contract tests. Eleven small decisions where the
design is silent are in its RESULT.md, for verifier 12 to check; the one later tasks need: an unanswered
checkbox counts as not ticked in conditions, and no answer is sent for it. A limit it states: removing
only the "condition on itself" check turns nothing red, because the loop check refuses the same form.
Task 08 started.

## 2026-12-29 Task 08 (the receiver and the test request): done, to be verified by 12

One route (count 64); `./ci.sh` passes, 43 targets; the agent reports 936 top-level Go tests (2402 with
subtests) and 520 UI tests, uncached. The only existing assertion changed is the route count.
- The design disagrees with itself: section F lists a test request among the audited admin entries;
  section G and DEP-28 say nothing but the call is stored. The agent followed G and DEP-28 (the
  requirements win), so a test request is not audited. For verifier 12 to judge; told to the owner.
- Known limit, for verifier 12: the redaction finds a secret as sent and in its JSON-, HTML- and
  URL-escaped forms; it does not find one the service splits across messages, shortens or encodes
  another way (base64).
- Eleven smaller decisions in its RESULT.md. Task 09 started.

## 2026-12-29 Task 09 (the setting, testers, availability, the admin status): done, to be verified by 12

Four routes (count 68); `./ci.sh` passes; the agent reports 946 top-level Go tests (2468 with subtests)
and 520 UI tests. Only the route count moved among existing assertions; the router test's `seed` helper
gained a tester so that the DELETE route finds id 1 (for verifier 12 to check that nothing was weakened).
`Available` has no caller until 10 and 14. `deployments.New` logs the "receiver removed" start warning,
because `internal/app` was outside the task's scope. No admin can grant the two deployment-request
scopes until task 11 adds them. Nine small decisions where the design is silent, among them a refusal
`UX.md` lacks (an email that two active people share): for task 16 and the owner's UX notes. Task 10 started.

## 2026-12-30 Task 10 came back partial on one existing guard test; allowed, REVIEW

Task 10 built everything on its card and amendment, and `./ci.sh` failed on one existing test it may not
edit: `TestMGR10_DeveloperCannotReadAnotherDevelopersUsage` (`internal/api/manager_roles_test.go`)
refuses any developer route with `{id}` outside `/setups/` and `/holds/`, as a tripwire for ids that
could name another user. The design's two routes `/deployment-requests/{id}` trip it. Not "partial
because it was too hard", so not that stop. Decided by the orchestrator: the task may add the one
prefix `/deployment-requests/` to that loop's condition and nothing else in the file; it must show that
its own tests refuse another developer, a non-holder manager and a manager-only user on both routes.
Why: the id names a request, as the two prefixes already let through name resources; the design fixes
the paths; the guard keeps every other route. The design's Compatibility list misses this test too. To
be recorded in `docs/decisions.md` as a REVIEW decision, told to the owner, and checked by verifiers 12
and 15. The same agent was resumed.
Also from task 10, for verifier 12: `perf_scale_test.go` gained seed data and one path, no assertion
changed (outside the card); task 10 fixed task 08's test-request route, which repeated an unknown body
member's name in its refusal and could have echoed a secret; the secret test uses its own HTTP
receiver, so the real webhook was not run together with these routes.

## 2026-12-30 Task 10 (requests: submit, read, change, cancel): done, to be verified by 12

Four routes (count 72); `./ci.sh` passes, 43 targets; the agent reports 972 top-level Go tests (2516
with subtests) and 520 UI tests. The one allowed line in `TestMGR10_...` was changed and nothing else
in that file. New `TestDEP6_OtherPeopleLearnNothingOfARequest`: another developer and the holder's own
manager get 404, a manager-only user 409 `not_configured`, each identical to the answer for a request
that does not exist. The unknown-member refusal of the test request is now covered in
`TestDEP5_SecretValueAppearsNowhere`. Seven small decisions in its RESULT.md. Task 11 started.

## 2026-12-30 Task 11 came back partial on two existing tests; both allowed, REVIEW; one flaky test to fix

Task 11 built its card; `./ci.sh` failed on two existing tests outside its list. Not "too hard". Decided
by the orchestrator, as for the two earlier cases, and for the same reason (a fixed list the design's
Compatibility section missed):
1. `TestWGT11_ScopeAddedLastAndNotGrantedToExistingAccounts` (`internal/api/weights_report_test.go`)
   pins the list of five scopes: the two new scopes are appended to its `want` list; nothing else.
2. `TestUI2_ContractResponsesMatchSchemas` (`internal/api/contract_test.go`) sends a refused token to
   every integration route from one address; with seven routes the sixth is answered 429 by the
   failed-attempt limit. One line in the helper `callBearer` gives each path its own client address; no
   assertion changes; allowed only if an untouched test still asserts the limit itself.
Both to be recorded in `docs/decisions.md` as REVIEW with the MGR10 line, told to the owner, checked by 12.
Also: task 11 found task 08's `TestDEP28_ShutdownCancelsACallInFlight` failing 5 of 60 runs. The same
agent is to find the cause (test or product) and fix it, with `hooks/webhook` added to its scope for
that only, and prove it with 1000 runs and a deliberate break. Note for task 13: a request whose hold
was released stays open in the database until requests end with their holds (the read leaves it out).

## 2026-12-30 Task 11 (schedule and status): done, to be verified by 12

Two integration routes (count 74) and two scopes; `./ci.sh` passes, 43 targets; the agent reports 985
top-level Go tests (2533 with subtests) and 520 UI tests. The two allowed edits were made as allowed;
the failed-attempt limit is still asserted by the untouched `TestSVC7_LimiterPerAddress`
(`internal/auth/service_test.go`). The flaky `TestDEP28_ShutdownCancelsACallInFlight` was the test's
fault: its client could open a second connection it never used, and `Shutdown` waits over five seconds
for one; the client now opens one connection per request (`internal/app/receiver_test.go`), no
assertion changed; 1000 runs and 300 under `-race` without failure; red with the cancel removed.
Verification 12 started.

## 2026-12-30 Task 12 (VERIFY the secrets, fable): pass; 07 to 11 verified and committed (3eaf099)

A secret as given, and its JSON-, HTML- and URL-escaped forms, reached only the receiver in 259 attack
requests against a real server with the real webhook receiver. 985 top-level Go tests uncached, six full
runs without a failure; 520 UI tests; a named test red for each of DEP-2, 6, 10, 11, 12, 13, 23 and the
shutdown; removing the redaction or the stripping turns named DEP-5 tests red. The three allowed
existing-test edits were judged sound; recorded as D145 (REVIEW) in `docs/decisions.md`. Nine findings,
none blocking:
1. For the owner: a secret the service repeats in a changed form (shortened, split, re-encoded) inside
   a refusal is not redacted; the text goes to the holder's own response and is stored in the admins'
   call log for 90 days. Within DEP-5 as worded. The verifier recommends storing only "refused" for
   submit and change calls. Put to the owner.
2. The redaction mark shows where a weak secret sat. No code; a note for the guide (task 21).
3. A test request writes no audit entry; design F against G, and `docs/SPEC.md` ADM-3 says every admin
   action is audited. Put to the owner.
4. No test of its own for the "condition on itself" check. 12b.
5. No test pins "latest by `created_at` first". Task 13.
6. `callBearer` picks its address by path length. 12b.
7. An ERROR log line when a browser leaves mid-submit. 12b.
8. A shutdown-cancelled call is recorded as `timeout`. Accepted; a note for the admin page (task 16).
9. Six untracked files of the earlier manager-roles job hold the owner's local instance name; they
   must not be committed. The orchestrator stages by path and has not touched them.
Not verified by 12: the UI row of section F; the lints in `./ci.sh` other than the core-generic check.
The small "design is silent" decisions of tasks 07 to 11 stay in their RESULT.md files; task 22 drafts
their rows for `docs/decisions.md`. 12b started; verifier 15 covers it.

## 2026-12-30 Task 12b (three small findings of 12): done, to be verified by 15

Finding 4: the test asserts each refusal's full message; either check disabled alone turns it red.
Finding 6: `callBearer` gives each path an address from a counter. Finding 7: `writeError` logs a
cancelled request whose client has left as "client went away" at info, with method and path only; real
failures still log at error; a new test covers it. Noted for verifier 15: `writeError` serves every
route, so the log level changes for client disconnects on routes that existed in `v1.9.0` too.
`./ci.sh` exit 0; 986 top-level Go tests uncached. Task 13 started.

## 2026-12-30 Task 13 (hold changes, release on undeploy, the prune): done, to be verified by 15

A request ends with its hold in the four hold-end writers and at the start of a pending release; a
poll confirms successes, releases after an undeploy with the option, and the daily prune keeps each
active hold's latest request. No existing assertion moved. `./ci.sh` exit 0; the agent reports 1001
top-level Go tests (2625 with subtests), 520 UI tests, 33 deliberate breaks red, `-race` clean. Not
tried: a running server or the real webhook. Five decisions in its RESULT.md, two passed to 15: a
provider removed from the config after a succeeded undeploy with the option leads to a release at the
next poll; a success reported during a poll can release in that poll but is not confirmed by it.
Task 14 started.

## 2026-12-30 Task 14 (what a user may do, the permissions matrix): done, to be verified by 15

One route (count 75). `/setups`, `/me/holds` and the admin request list tell each user what applies;
nothing added while off or for a non-tester. All 14 new routes tested for 12 principals in 5 states;
R1 to R8 each checked against the response; 42 breaks red. `./ci.sh` exit 0; the agent reports 1015
top-level Go tests and 520 UI tests. Only the route count and route lists moved. Not checked: a running
server or a browser.
- For the owner (design against requirements): DEP-16 asks for "the last result for each setup"; the
  design says "the last ended request"; a replaced request becomes the last ended and hides an earlier
  "Failed". Built as the design says; the agent suggests leaving replaced requests out of that list.
  Put to the owner; verifier 15 reproduces it.
- Smaller: Change is not offered when the server would refuse it; `form_revision` is absent when the
  feature is not available. Verification 15 started.

## 2026-12-30 Task 15 (VERIFY the permissions, fable): pass; 12b, 13, 14 verified and committed (521e1ce)

Run by the verifier, uncached: 1015 top-level Go tests (2518 subtests), four full runs with no failure;
520 UI tests; 840 matrix cases. On a real server: 2804 calls, 2586 of 2588 expectations met (the two
are the existing failed-token limiter answering 429); a non-tester in testing got exactly what off
gives (140 of 140 pairs); every refusal for someone else's request was byte-equal to the one for a
missing id. 42 breaks red. No existing assertion weakened. Task 13's and 14's decisions accepted (a
removed provider releases at the next poll, a failed poll never does). Eight findings, none blocking:
1. DEP-16 is not met after a change: the `replaced` row becomes the last ended request and hides an
   earlier Failed in the admin's list. To close before task 16; the design's wording is with the owner.
2. A thin inference about a recent success on a freed setup, for one poll interval.
3. The MGR-10 guard exempts by substring. 4. The `writeError` log change is acceptable under DEP-24 and
   wants a line in the upgrade notes (task 22). 5. DEP-17 through the status route is pinned only under
   DEP-14 names, and one of those tests panics after a failed check. 6. A request that fails while off
   is invisible to its holder. 7. Three design silences. 8. One cosmetic.
Not verified: any UI page; the browser e2e suite; a real store failure after a client left; the 90-day
prune live; task 14's manager-only case (unreachable). `matrix.tsv` (the step-2 table, 417 KB) is left
untracked. Task 18 started; 15b waits for the owner's three answers.

## 2026-12-30 Task 18 (the whole path as one Go test): done, to be verified by 20

`TestDEP25_WholePathWithAScriptedService` walks off to released and the three variants through the
real handlers with a scripted HTTP service (the conformance fake over real HTTP; core tests may not
import the webhook hook, which is left to task 19). `./ci.sh` passes; 1016 Go tests; three breaks red;
200 runs and 50 under `-race` clean. No product defect found. For task 21: an SSO user reaches the
service with an empty `username`, as in today's hold events; the guide should point to `id` or `email`.
Decided by the orchestrator: task 16 starts without waiting for 15b. The owner's three open points do
not change what 16 builds: the request table renders the rows the server sends, and a `replaced` row
gets the Cancelled badge and no wording of its own until the owner has answered.

## 2026-12-30 The owner's three answers after verifications 12 and 15 ("I accept your recommendations")

17: a `replaced` request is not a setup's last result (D146). 18: the call log keeps only that a call
was refused (D147); the orchestrator applied it to a test request's call row too, for the same reason,
and told the owner. 19: a test request is audited (D148). Recorded in `docs/decisions.md` and in
`tasks/OWNER-ANSWERS-UX.md`, fourth round. The requirements are not edited: DEP-28's "stores and
schedules nothing" is read as "no request"; pointed out to the owner. Task 15b started beside 16 (Go
only against UI only); it edits the design at the three points; verification 20 covers it. Not taken
into 15b, left for the final report: findings 2 (a thin inference for one poll interval), 6 (a request
that fails while the feature is off is invisible to its holder) and 7 (design silences, for task 22).

## 2026-12-30 Task 16 (admin UI): partial on a brief conflict, resumed

Built and tested (594 UI tests, 520 before; 20 breaks red; seen in Chromium at 1280 and 400 px), but
the navigation entry was left hidden: showing it changes two exact link lists in the existing
`ui/src/shell/manager-shell.test.tsx`, which the brief forbade. Not "too hard": a conflict in the
brief. Decided by the orchestrator, REVIEW for the owner (to be added to D145's kind in
`docs/decisions.md`): the two lists may gain the one entry, provided they are an admin's lists; the
agent adds its own test that a manager-only user and a developer get no entry. Its `./ci.sh` failed on
`//hooks/webhook:webhook_test` (`TestDEP5_NothingTheServiceRepeatsLeavesTheCallPath/a_refusal`), which
is 15b's work in progress (D147); that test is outside 15b's write scope, so expect 15b to report it.
Departures from `UX.md` for verifier 20 to judge: Time column 256 px, not 232; no "Automation:" prefix
in the request table; Preview omits "You keep holding"; singular forms for a count of one.

## 2026-12-30 Task 16 (admin UI): done, to be verified by 20

The entry shows to admins only; both edited lists are an admin's (D149, REVIEW). 596 UI tests on the
UI targets; the whole `./ci.sh` waits for 15b. Task 17 started beside 15b (UI only against Go only).

## 2026-12-30 Task 15b: partial on the brief's scope, resumed

D146, D147, findings 3 and 5 and the design edits were in the tree; D148 only as a patch, because it
changes `TestDEP28_TestRequestStoresNothingAndNeedsNoHold` (which allowed only a call row) and D147
changes one assertion in `hooks/webhook`, outside the brief's scope. Not "too hard". Decided by the
orchestrator, following the owner's D147 and D148: both edits allowed (the DEP-28 test still asserts
no request, schedule or hold, and no answer in the audit entry); three out-of-date descriptions in
`api/openapi.yaml` brought into line, text only, with the schema regenerated (comments only). These
tests were written in this job (tasks 08 and 10), not before it; no REVIEW row needed beyond D147/D148.

## 2026-12-30 Task 15b: done, to be verified by 20

All six points and four design edits in the tree; `./ci.sh` exit 0, 43 of 43. Its "909 Go tests" was
a narrower run (four trees, 25 packages); by task 18's command, `go test -count=1 ./...`, 1020
top-level tests in 38 packages pass: 1016 plus four new (`TestDEP16_AChangedRequestIsNotTheLastResult`,
`TestDEP5_RefusalTextIsNotStored`, `TestDEP17_AReportedStatusChangesNoCharge`,
`TestDEP28_ATestRequestIsAudited`). Five existing assertions of this job's own tests edited, listed in
its RESULT.md. `api/openapi.yaml`: three descriptions, text only; the schema regenerated, comments only.
Seen once and not caused by this task: `TestUPG4_ApplicationStartsOnV161DatabaseMigratesAndRestartsClean`
failed with "database is locked" (`internal/app/upgrade_v161_test.go:196`), then passed 8 repeats: the
older start tests' read helpers lack the busy timeout (06c's finding). The owner was asked whether to
fix it as an extra task. For verifier 20: check 15b's five edited assertions and the RESULT's count.

## 2026-12-30 Task 17 (the Setups row, Deploy, Acquire and deploy): done, to be verified by 20

Built on 16's renderer; `./ci.sh` exit 0 (43 of 43); 744 UI tests (596 before), no existing test
edited; 1020 Go tests; 39 breaks red. Widths of `UX.md` 2.4 hold on a Mac at 1280 and 1265 px
(168/224/264/176/320); with "Transfer pending" and a long holder name the table is 1181 px and
scrolls, which 2.4 accepts. Not done: a real Linux or Windows browser (a container command through a
forwarder on all interfaces was refused by the permission system; not retried, and not to be worked
round; told to the owner). A pulled Playwright image is left on the machine, unused. Left for 17b: the
Undeploy button is inert; the status text opens the details at "Price". `BRAND-1` failed once under
load and in none of 9 later runs; not investigated (for verifier 20). Task 17b started.

## 2026-12-30 Task 17b (details, Undeploy, Transfer and Release): done, to be verified by 20

`./ci.sh` exit 0; 895 UI tests (744 before), 1020 Go tests; no existing test edited; 41 breaks red;
seen in Chromium on a Mac through a request's whole life. Departures from `UX.md` for 20 to judge:
"Deploy again, or release it..." left out when Deploy is not offered; Release says "Could not check..."
when a label selector hides the setup; a Change refused with `conflict` shows the API's reason; a rule
above "When" in the Undeploy dialog. Not checked: Linux or Windows browsers, a screen reader. Ten
small decisions in its RESULT.md. Task 19 started.

## 2026-12-30 Task 19 (the whole path in a browser): done, to be verified by 20

Steps D1 to D14 in `integration.spec.ts` through the real UI, the real webhook hook and a scripted
service; `e2e/run.sh integration` three in a row (36 steps, about 30 minutes each) and `both` three in
a row (4 tests, 56 steps, about 40 minutes each), on the alternative ports; `./ci.sh` exit 0. Two
breaks red (D3, D10). No product defect. Two runs were lost to the laptop sleeping (lid closed); not
counted. The author made the D1 to D14 list itself (no document lists it), raised Playwright's test
limit from 40 to 60 minutes and added `E2E_STEPS`. Not covered in a browser: split mode, Change,
Cancel, failed, overdue, Transfer; the leak search was not tried against a deliberate leak. All passed
to verifier 20. Verification 20 started.

## 2026-12-30 Task 20 (VERIFY the whole, fable): pass; 15b to 19 verified and committed (7521cfc)

Run by the verifier: `./ci.sh` exit 0; `go test -count=1 ./...` 1020 pass; UI 895 pass uncached;
`bazel test //... --cache_test_results=no` 43 of 43; e2e on the alternative ports: integration 36
steps, both 56 steps, none failed or skipped. 29 requirements met (DEP-1 to 25, 27 to 30); DEP-26 not
verified because the documents are not written yet (tasks 21 to 23, as planned; not a failure of
this verification). 16 breaks, all red but one the verifier added (finding 2). The owner's 19 answers,
the secrets (0 hits outside the receiver), the real-image upgrade and a hand walk of 42 browser
sessions in five roles, feature off and split mode: as required. No product defect. The nine known
departures from `UX.md`: all acceptable. Twelve findings, none blocking:
1. Three untracked files of task 19 held the owner's instance name: the two lists deleted and the
   PROGRESS line reworded by the orchestrator, the same day.
2. No UI unit test pins Deploy to `can_deploy`. 3. `E2E_STEPS` can give a green part run unnoticed.
4. Step D1 asserts less than it records. 9. `UX.md` is behind D147. 12. A sample-like example build
   value. All five, and the new v190 test of finding 7, go to task 20b; verifier 23 covers it.
5. DEP-8's criteria 2 and 5 and several paths are not in the browser scenario (in unit tests, and
   seen by hand). Accepted; in the final report.
6. No margin on "within 10 seconds" (the loop waits 10 s; measured 0.46 s late at most). Owner's call.
7. `TestUPG4_...` "database is locked": 3 of 1350 runs here, 1 of 1350 on a copy of `main`; older
   than this job. The owner has been asked twice whether to fix the older tests; not done.
8. UI tests time out under heavy load (old files and new alike). In the final report.
10. Weak spots the verifier closed by hand; three still open (events not compared with v1.9.0; a
    weight reported for an undeployed setup with a request; "a newer database is refused" rests on
    the older store test). In the final report.
11. "Automation:" before the service's message in the admin's request table: owner's call.
Not verified: Linux or Windows browsers, Firefox or Safari, a real screen reader, events against
v1.9.0. Tasks 20b and 22 started side by side; 21 follows 20b (both use the e2e stack's ports).

## 2026-12-31 Task 22 (the other documents): done, to be verified by 23

Five documents written, with `path:line` evidence; `./ci.sh` exit 0. The orchestrator recorded its ten
rows as D150 to D159 (all REVIEW: the owner has seen none), and the 17 spec-source edits as D160,
which points to the exact text in the task's RESULT.md. Its finding 1 was right: the orchestrator's
rows D145 to D149 had three cells where the table has five; repaired (the same content, split into
Decision, Why and By). Other findings: the design says `200` where the hook takes any 2xx (to task
21); older gaps left alone (`docs/deploying.md` has no upgrade entries for v1.8.0 and v1.9.0; the
README's out-of-scope list still names the manager role); the upgrade entry and `docs/progress.md`
need the version number at release; the headers of the design and the requirements still say the
feature is not built; one branch of the admin page can no longer run after D147 (harmless).

## 2026-12-31 Task 20b (six small findings of 20): done, to be verified by 23

No product code changed. `./ci.sh` exit 0; 1020 Go tests, 897 UI tests (two new). Finding 2: two UI
cases pin Deploy to `can_deploy`, red under the verifier's break. 3: `E2E_STEPS` alone ends non-zero
and says why; with `E2E_PART_RUN=1` it passes and prints "PART RUN"; `steps.json` records it. 4: D1
asserts the button texts (only free rows are exercised in a D1-only run). 7: the v190 test's read has
the busy timeout; 1400 runs clean, 1 SQLITE_BUSY in 1200 without it. 9: `UX.md` 9.3, 9.6 and the
calls line of 10.6 amended; the test dialog still shows the refusal's text to the admin who sent it,
as D147 says. 12: the example build value is `1.2.3`; the same shape remains in the e2e sample-form
scenario and two design documents, which carry the owner's sample by design. Left: `e2e/README.md:77`
needs `E2E_PART_RUN=1` in its example; given to task 21. Task 21 started.

## 2026-12-31 Task 21 (the integration guide): done, to be verified by 23

`docs/integrating.md` has a sixth job, "Carry out deployment requests" (`#carry-out-deployment-requests`;
`#the-five-jobs` became `#the-six-jobs`, linked from nowhere else); the old rules for a service that
deploys on `hold.acquired` are replaced. 19 examples run on a fresh stack on the alternative ports,
commands and raw output in `examples/`. The one example in `e2e/README.md` corrected. `./ci.sh` exit 0.
Findings: (1) `e2e/integration-stack.sh` ignores the `E2E_*_PORT` variables and, run directly, would
bind 8080 and 8081 and sign in to whatever answers on 8080; older than this job; the agent ran a copy
with the ports overridden (`examples/stack.sh`). Briefs 23 and 24 now forbid running the script
directly. A fix to the script is outside the plan: put to the owner. (2) The design says `200` where
the code takes any 2xx, and shows a shorter `hold` than the code sends. (3) A status report whose
body is not a JSON object gets an error that shows a Go type name (cosmetic; for verifier 23).
Verification 23 started; 24 follows it (23 makes temporary breaks in the tree, and 24 builds from it).

## 2026-12-31: verification 23 passed; 20b, 21 and 22 verified and committed; 24 started

Verification 23 (fable, fresh): **DEP-26 met; 20b pass.** A service it wrote from `docs/integrating.md`
alone, before reading any code, carried a deploy request to "succeeded" twice (by the due event, by the
read) and handled a change, a cancel, a test request and an undeploy with release. Every list in the six
documents and every lettered point of D150 to D159 is true of the code. Run by it: `./ci.sh` exit 0
(43 targets); bazel uncached 43 of 43; Go 1020 tests, 2526 subtests; UI 897 tests; `e2e/run.sh
integration` on the alternative ports 36 steps ok; the 19 examples all match. Both deliberate breaks red.
Nine findings, none blocking: the guide is silent on the answer to a bad signature, the heading of
rule 1 is looser than its body, the 409 "not known yet" before the first poll is not mentioned; the
other documents link to the guide's file and not to `#carry-out-deployment-requests`; no document warns
that `e2e/integration-stack.sh` ignores the port variables; a `due` event appears sendable twice after a
failed commit (inference, read only; harmless to a service that follows the guide); the Go type name in
a validation text is cosmetic and older than this job; the design's `200` and four-field `hold` are
shorter than the code. Not verified by 23: v1.9.0 refusing the upgraded database (read only); the cases
task 21 read and did not run; `e2e/run.sh both`. None of the nine is fixed: they go to the owner in the
final report as small follow-ups, since each is a wording change to a verified document or outside the
plan. Decided by the orchestrator: commit 20b, 21, 22 and the decision rows D145 to D160 now; the
examples and the verifier's service stay untracked as evidence, as with earlier tasks. Task 24 (the
owner's local server) started on opus.

## 2026-12-31: task 24 done; the job's work is finished, nothing pushed

Task 24 (opus): the owner's local server runs from commit `2467149` in `~/hourglass-demo/`, at
`http://hourglass-demo.localhost:18480`, on 127.0.0.1 ports 18480 to 18483 with one sign-in container.
Invented data; the setting at testing with one tester; a scripted automation that accepts, refuses on a
documented value, fails on another, and can be stopped. The agent tried a refusal, deploy now, deploy at
a set time, undeploy with release, a failed deploy, the automation stopped, and the admin page in
headless Chromium, then reset the data. Not tried: Safari, Firefox, a Mac restart, accepting the offered
transfer. The orchestrator checked once that the address answers 200, that every demo port listens on
127.0.0.1 only, and that 8080 and 8081 still listen. No fable verification covers 24 (the plan has
none; it changes nothing in the repository). `machine-before.txt` and `machine-after.txt` in the task
folder hold the owner's container names and are never to be committed. Final report sent to the owner
with the open questions; no push, tag or pull request.

## 2026-12-31: phase C opened by the owner

The owner accepted the five recommendations of the final report and asked for three things: merge to
`main` on the remote once development and tests are complete; instructions for a customer's AI agent to
connect their automation's deploy and undeploy logic, committed to `main`; new images published. Copied
into INTENT.md ("Phase C"), with the customer's service name left out. Decided by the orchestrator:
- Tasks 25 (fixes, opus) and 26 (the instructions, opus) run side by side; 26 starts no stack and runs
  no build, because 25 uses bazel and the e2e ports. 27 (fable, fresh) verifies both. 28 is the release.
- Version `v1.10.0`: main is `v1.9.0`, and each feature with a migration has been a minor version.
- The merge is a merge commit on `main` (as the earlier feature merges are), pushed directly; no pull
  request, since the owner said merge. The feature branch is not pushed.
- The canvas link: it is already on `main` in `docs/SPEC.md` and `docs/ui-notes.md`, so the push
  publishes nothing new about it. Left as it is.
- The DEP-28 wording stays; D148 records how it is read. The requirements change only in their status
  header (the feature is built).
- The validation text changes only if no recorded v1.9.0 response and no existing test pins it;
  otherwise it stays (cosmetic, and DEP-24 comes first).
- The owner's tryout server keeps running the build of `2467149`; it is not rebuilt unless asked.

## 2026-12-31: task 26 done (awaits 27)

`docs/integrating-with-an-ai-agent.md` written (opus): nine sections, standing alone; sections 3 and 6
traced statement by statement to code or a recorded run; the agent read it once as its reader and closed
12 places where it would have guessed, 23's three among them. One link line each in
`docs/integrating.md` and `README.md`. Nothing was run on a stack; its RESULT.md lists six things that
need one (the 13-row end-to-end table, the 401 case, the restart cases) and separates its own advice
from Hourglass behaviour. For the release order: the document says `v1.10.0` or later and links to
GitHub `main`, so both are true only after the push and the tag. 27 starts when 25 has reported.

## 2026-12-31: task 25 done (awaits 27); D161 to D164 recorded; verification 27 started

Task 25 (opus): items A to I all done. The due loop runs every 5 s (two tests red at 10); the start
tests' reads have a busy timeout (0 "database is locked" in 1200 runs of each `internal/app` upgrade
test, 11 on the committed tree); `e2e/integration-stack.sh` honours the port variables (shown from the
rendered configuration only); the guide's three wording gaps, the links, the dead branch, the UX rule,
the status lines and the `v1.10.0` upgrade entry. `./ci.sh` exit 0, Go 1021 tests (one new), UI 897,
`e2e/run.sh integration` 36 of 36 on the alternative ports. Five assertions edited, all in tests written
in this job. The validation text changed (item H): no recorded v1.9.0 response and no older test held
the old one. Left alone, for the final report: `ui/src/pages/admin-automation/wording.ts:39` holds the
twin of the dead branch (pinned by a test of this job); a member of the wrong type still shows a Go
type name; `docs/deploying.md` still lacks entries for v1.8.0 and v1.9.0; the documents say "released
in v1.10.0", true once the tag is pushed.
Recorded in `docs/decisions.md` by the orchestrator: D161 (the owner's answers; the version taken out of
it), D162 and D163 (REVIEW, agent), D164 (the release number is the orchestrator's; the document for a
customer's AI agent). Verification 27 (fable, fresh) started; the names it must search for were given in
its message only and are written to no file.

## 2026-12-31: verification 27 passed; release 28 started

Verification 27 (fable, fresh): **26 pass, 25 pass, ready to release: yes.** From the new document alone
it connected a stand-in automation to a real stack on the alternative ports and carried 16 cases and 58
probe answers through, all as the document says; 21 typed secrets in no log. Run by it: `./ci.sh` exit
0 (43 of 43); `go test -count=1 ./...` 1021 tests; UI 897; bazel uncached 43 of 43; `e2e/run.sh both`
56 of 56; `e2e/run.sh integration` 36 of 36. Breaks red and restored: the loop at 10 s and at 30 s (two
tests), the busy timeout removed (3 of 1200 runs locked, 0 with it), one port variable ignored. Sweep of
276 files and the added lines of the nine commits: 0 hits for the names, 0 tokens or keys. The upgrade
note holds against the released v1.9.0 image; the release workflow needs only the tag.
Seven findings, none blocking, none fixed before the release (each is a sentence in a document or
older behaviour; they go to the owner as a follow-up): (1) the trial stack's sign-in, secret and test
users are in neither document; (2) the document does not warn that a webhook without `types` also gets
`hold.acquiring`, where an answer outside 2xx refuses the acquire (its own example lists `types`
without it, so an agent following it builds nothing wrong); (3) `docs/design/deployment-requests.md:57`
still says migration 0012 "is not released"; (4) the stack script reuses old test images after a pull;
(5) one write in a start test has no busy timeout; (6) the twin of the dead branch and the Go type name
for a wrongly typed member remain; (7) for the owner, not part of this push: a singular spelling of the
service's name is already on public `main` in 10 files of earlier jobs.
Not verified by 27: the pages in a browser during its own walk (the D steps cover them); several cases
by code only; `https` for the receiver; the images before the tag.
Decided by the orchestrator: release now, as the owner asked and the verifier found ready. Commit the
work of 25, 26, 27 by path; the owner's secret check on the whole branch; merge commit on `main`; push
`main`; tag and push `v1.10.0`; confirm the images. The four `machine-*.txt` files are never staged.

## 2026-12-31: released as v1.10.0

- Commit `78601f0` on the feature branch holds the work of 25, 26 and 27.
- The owner's secret check on the whole branch (the pattern scan, then a read by the secret-check
  agent): no credential; the pattern scan's 16 lines are documentation examples and test probes; the
  v1.9.0 fixture holds only invented names and addresses. One finding: the link to the owner's canvas of
  sample screens is new to `main` with this push. **The orchestrator had told the owner it was already
  on `main`; that was wrong**: `main` held two links to other canvases of the first job, not this one.
  Checked before pushing: the canvas is private to the owner and the link fails for everyone else, so
  the push publishes an identifier and no content, as the two earlier links do. The owner had been told
  where the link is ("Before any push") and then asked for the merge. Pushed with the link; the owner is
  told of the correction and can have it removed in a later commit (history would keep it).
- `main` had not moved on the remote. Merge commit `cf43f80` ("Merge automated deployment requests
  (DEP-1 to DEP-30)"); its tree is equal to the verified tree of `78601f0`. Pushed `5afd30c..cf43f80`.
- Tag `v1.10.0` (a plain tag, as the earlier ones) on `cf43f80`, pushed. The release run succeeded.
  `ghcr.io/panset/hourglass`, `hourglass-api` and `hourglass-ui` answer at `v1.10.0` and at `latest`
  with the same digest each, for linux/amd64 and linux/arm64.
- The feature branch is not pushed. No pull request. No GitHub release page (none was made for earlier
  versions).
- Open, for the owner: the seven findings of 27 (a docs follow-up of a few sentences is recommended:
  the `hold.acquiring` warning, the trial stack's sign-in values, the design's "is not released"); the
  REVIEW rows D139, D145, D149 to D159, D162, D163; the singular spelling of a customer's service name
  already on `main` in 10 files of earlier jobs; the tryout server still runs the build of `2467149`.
