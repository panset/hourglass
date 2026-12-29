# Result: 02c, the owner's answers applied to UX.md

Status: done. All nine answers are the specification; no alternative branch and no "awaits the owner" mark is left.
Nothing had to be left out because it contradicted another requirement.

| Answer | In `UX.md` |
| --- | --- |
| 1a | 2.2 to 2.4 stand as designed |
| 2a | 8.2: the question before Release, with wording, buttons, focus, keyboard, failure and toasts |
| 3a | 8.3: one badge rule for both pages; the other version removed |
| 4a | 6.1 and 9.5: the holder reads the reason; the admin is told so |
| 5a | 10.3 and 15: never offered, refused by the server |
| 6a | 2.2: nothing under the badge after a confirmed success |
| 7a | 3.3 and 3.9: the "Show" button |
| 8b | 15: the approved fields per task; 10.2: what the editor does when the form was saved meanwhile |
| 9a | 17 only |

## Readings I took, for the orchestrator to confirm or correct

1. **Overdue counts as starting for answer 2.** An overdue deploy is the same phase (`due`), and automation may still pick
   it up. So Release asks there too.
2. **Answer 6 covers an undeploy as well as a deployment.** The question's title names a deployment; its option (a) said
   "after a confirmed success", and 02b had listed both rows under it.
3. **The Release question does not say that the request is closed.** When the setup is already reported deployed, the
   release may only be requested and an in-progress request runs on (design A7), so that sentence could be untrue.
4. **The page asks from the phase it last loaded**, at most about 60 seconds old. A deploy that started since then is
   released without the question. Closing that gap would need a check on the server, which nobody asked for.
5. **Two fields marked "could do without" are gone**, as only "needed" ones were approved: the release option in the admin
   list, so its Request column reads "Undeploy" and not "Undeploy, then release"; and `field: "email"` on tester refusals.
6. **Task 07 must return `revision`** in the admin's read of the form and in the answer to a save; the check cannot work
   without it. I listed it with the approved check. The refusal needs its own code; `form_changed` exists already.
7. **One sentence is now slightly inexact.** The checklist says "Results and calls are kept for 90 days." With answer 9 the
   latest request of an active hold is kept longer. I left it, since that answer was not to touch the screens.

## Files changed

`UX.md`, `PROGRESS.md` (appended), `RESULT-02c.md`. No build, test, server or git write.

## Confidence and gaps

- No width has been seen in a browser. Task 17 checks the Setups row first (2.4), task 16 the Requests table (9.5),
  whose widths I recalculated after the shorter Request column.
- The new wording for DEP-5, DEP-14 and DEP-19 was not in the requirements file when I looked; the traceability table
  describes it from the owner's answers.
