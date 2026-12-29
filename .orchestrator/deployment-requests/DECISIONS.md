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
