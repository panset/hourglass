# 03e Close the findings of 03d in the copies and in UX.md, with the owner's second-round answers
Repo root: /Users/tejaspanse/projects/hourglass
Contract for every task: .orchestrator/deployment-requests/tasks/CONTRACT.md
Task folder for your notes: .orchestrator/deployment-requests/tasks/03e-fix-answers/

## Goal
The requirements copy, the design copy and `UX.md` say one and the same thing about the holder's Setups
row, with every finding of the independent check closed, so that the check passes when run again.

## Context
- The check that failed: `.orchestrator/deployment-requests/tasks/03d-verify-answers/RESULT.md`
  (3 blocking findings, 6 minor, all listed with line numbers).
- The owner's answers, both rounds; the second round (rows 10 to 14) is the new mandate:
  `.orchestrator/deployment-requests/tasks/OWNER-ANSWERS-UX.md`.
- The files to fix: `tasks/03c-owner-answers/requirements.new.md`, `design.new.md`, `decisions-rows.md`,
  `PLAN-amendments.md`, and `tasks/02-ux-design/UX.md` (you now edit this one too, so that one author
  states the row rule in all three places).

## What to do
1. Answer 10 (c): design the stored confirmation. One nullable column on the request in migration
   `0012` (name it; say its type and meaning), set inside the poll's own write transaction when a poll
   first agrees with a reported success, never cleared. State the row rule once, as a table over
   (latest request's phase, confirmed or not, the setup's reported state, the hold's state), and make
   design H, the `/setups` response, `UX.md` 2.2 and its row list (R1 onward), and DEP-14's criteria
   all follow that one table. Say which task sets the column and which test proves each row of the table.
2. Answers 11 and 12: make the wording of DEP-19 and DEP-14 name the overdue case and the undeploy case,
   with rows in the "Revisions" table. Answer 13: `UX.md` and design H say the page reads the hold again
   before it releases, and what it does when the phase has changed; no route changes. Answer 14: no change.
3. Close every finding of 03d, blocking and minor, or say in your RESULT.md why one stands.
4. `decisions-rows.md`: add the second round to D138 or as its own row, as reads best; add a row for the
   CHECK constraints of migration `0012` (finding 7 of `tasks/06-verify-migration/RESULT.md`: a later
   new value needs a table rebuild; accepted) and make D140 (the spec-source edits) current.
5. `PLAN-amendments.md`: add a card "04b": the column in migration `0012`, the store change, the tests
   of task 04 that move (schema columns, golden files, the migration tests), and what must stay
   untouched (the fixture, the upgrade tests' assertions other than column lists). Amend the cards of
   the tasks that set and read the column.
6. Do not edit the real documents in `docs/`. No builds, tests, servers or git writes.

## Done when
A `diff` of each copy against its original still shows only changes that trace to an answer (rounds one
and two); the three documents agree on every row case; `RESULT.md` in the task folder lists each finding
of 03d with where it was closed.

## Report
Reply once, at the end, in at most ten lines: status, the column's name and who sets it, findings closed
and any left standing, files changed, and the path to RESULT.md.
