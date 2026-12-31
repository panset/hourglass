# 03g Close the findings of 03f in the copies and in UX.md, with the owner's third-round answers
Repo root: /Users/tejaspanse/projects/hourglass
Contract for every task: .orchestrator/deployment-requests/tasks/CONTRACT.md
Task folder for your notes: .orchestrator/deployment-requests/tasks/03g-fix-release-read/

## Context
- The re-check that failed: `.orchestrator/deployment-requests/tasks/03f-recheck-answers/RESULT.md`
  (1 blocking finding, 6 wording findings, with line numbers).
- The owner's third-round answers (rows 15 and 16) in
  `.orchestrator/deployment-requests/tasks/OWNER-ANSWERS-UX.md`.
- The files to fix: `tasks/03c-owner-answers/requirements.new.md`, `design.new.md`, `decisions-rows.md`,
  `PLAN-amendments.md`, and `tasks/02-ux-design/UX.md`.

## What to do
1. Answer 15 (b): the page reads the hold again before releasing **only when it showed an open request
   for that hold**. Say so in every place the read is described (the re-check names four: the design
   copy near line 512, `UX.md` 8.2, card 17b, D140), and make sure no sentence anywhere still allows
   the wider reading. A hold with no request shown, and every hold of a user without the feature,
   releases exactly as today, with no extra read. DEP-7 keeps its original wording: remove any second
   exception that was added to it for the wider reading, and its "Revisions" row if one was added only
   for that.
2. Add the test case the re-check asks for (a release while the feature is off, and a release of a hold
   with no request shown, make no extra read), by name, in the design copy's Tests table and in the
   card that builds it.
3. Answer 16 (a): no change to DEP-14; make sure the row table and `UX.md` say plainly what the row
   reads after a deployment by hand following a failed deploy.
4. Close the six wording findings, or say in your RESULT.md why one stands.
5. `decisions-rows.md`: add the third round (to D141 or as its own row); add a row recording that a
   call row is written for every submit attempt, the request's creation time is set when it is stored,
   and why (the id prune and "latest request" depend on them; found in task 04, confirmed acceptable by
   both checks, in the cards of 08 and 10); keep D140 current.
6. Change nothing else. Do not edit the real documents in `docs/`. No builds, tests, servers or git
   writes. Another agent is editing Go files under `internal/store`; leave the Go tree alone.

## Done when
Each of 03f's seven findings is listed in `RESULT.md` in the task folder with where it was closed; a
`diff` of each copy against its original still shows only changes that trace to an answer.

## Report
Reply once, at the end, in at most ten lines: status, findings closed and any left standing, the name of
the new test case and its card, files changed, and the path to RESULT.md.
