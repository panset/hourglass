# 02b Revise UX.md against the senior designer's review
Repo root: /Users/tejaspanse/projects/hourglass
Job intent: .orchestrator/deployment-requests/INTENT.md
Contract for every task: .orchestrator/deployment-requests/tasks/CONTRACT.md (with its "Phase B additions")
Task folder: .orchestrator/deployment-requests/tasks/02-ux-design/

## Goal
`UX.md` revised so that every blocker and every "should fix" finding of
`.orchestrator/deployment-requests/tasks/03-ux-review/UX-REVIEW.md` is closed, and the document ends
with the final list of questions the orchestrator takes to the owner.

## What to do
1. Apply every blocker and "should fix" finding. Apply a "polish" finding when it costs nothing; say
   which you left and why. If you disagree with a finding, do not apply it silently: list it with your
   reason in RESULT.md.
2. Where a point depends on an answer the owner has not given, the requirements' reading is the default
   the UI tasks build, never the design's or your own preference. In particular the review's B1: the
   default for releasing during a deploy follows DEP-19 as the requirements state it. And B2: specify
   the My usage screen for both outcomes of the DEP-7 question, so no UI task has to invent it.
3. The three disagreements between the design and the requirements (DEP-14 and the row, DEP-7 and My
   usage, DEP-5 and a required secret) stay unsettled: `UX.md` shows the requirements' reading and marks
   each place "awaits the owner".
4. Replace the last section with "Questions for the owner": the review's eight, in the review's order and
   lettered options, each in two or three plain sentences, with the recommendation and the default the
   UI tasks follow. Where you and the reviewer recommend differently, give both in one line each.
5. Keep section 15 (what the UI needs from the API that the design does not name) current, per backend
   task (07, 08, 09, 10, 14), marking each field "needed" or "could do without" as the review judged.
   Note the review's point that the status code of a failed call has no column in `deployment_calls`.
6. Add a short change list at the top of `UX.md`: finding id, what changed, where.

## Scope
May read: the whole repo. May write: `UX.md`, `PROGRESS.md` (append) and `RESULT-02b.md` in your task
folder. Do not edit the review, the design, the requirements or any code. No builds, tests, servers or
git writes. No customer name, and not the sample screens' own name for the service; "automation",
never "connector".

## Done when
Every blocker and "should fix" id of the review appears in the change list as applied, or in
`RESULT-02b.md` as declined with a reason; the traceability table still covers every DEP with a UI
criterion; the questions section has the eight questions.

## Report
Reply once, at the end, in at most ten lines: status, counts of findings applied and declined, the
number of questions for the owner, files changed, and the path to `RESULT-02b.md`.
