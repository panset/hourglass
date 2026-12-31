# Result: 02b revision of UX.md

Status: done. Of 29 findings, 27 are applied in full (2 blockers, 13 should fix, 12 polish) and 2 polish in part (P3, P4).
The change list at the top of `UX.md` gives the place of each. Eight questions for the owner in section 17.

## Declined or changed, with the reason

| Finding | What I did | Reason |
| --- | --- | --- |
| P4, second half | Not applied: "You keep holding lab-03, **and paying for it**, while you wait." The line stays "You keep holding lab-03 while you wait." | A held setup that is not deployed may not be charging yet; the page shows "Free for 1 h 20 m more" for it (`costCell` in `ui/src/pages/setups/index.tsx`). The sentence would then be untrue. |
| P3 | Applied for Deploy and Undeploy, not for Change | If a change went through and the answer was lost, sending it again gets `request_ended`, and the dialog would say the change was not made. |
| P10 | Applied in other words | "If the transfer is accepted first, that request is cancelled. If not, it still runs at its time." |

## For the orchestrator

1. **Question 6 has a different default from the review's.** The review proposes "nothing on the row after a confirmed
   success". The brief says a point that awaits the owner is built as the requirements read, and DEP-14 has no
   exception for a success, so the default is (b), the line stays. Both the reviewer and I recommend (a).
2. **Question 3 has no default.** The requirements' reading, (a), cannot be built without a field the design does not
   have. Task 17b needs the answer; task 14 adds the field.
3. **The three disagreements stay unsettled** and are marked "awaits the owner": DEP-14 (2.2), DEP-7 (8.3), DEP-5 (10.3).
4. **`deployment_calls` has no column for the HTTP status code.** The UI does not need one if task 08 writes "HTTP 502"
   into the stored `message`. The test result does need the code as a field.
5. **Needed fields** are in section 15, per task (07, 08, 09, 10, 14). Those tasks come before the UI, so question 8
   should be answered before the first of them that is still to be written.

## Files changed

`UX.md`, `PROGRESS.md` (appended), `RESULT-02b.md`. No build, test, server or git write.

## Confidence and gaps

- No width was measured in a browser. The widths of the Requests table are new and are arithmetic on estimated text
  widths. `UX.md` 2.4 and 9.5 say what tasks 17 and 16 check first.
- "About 18 characters" for a setup's name is an estimate.
- The sample-screen canvas is still unopened; the inventory of D1 was used.
- That the read of one request does not already carry `created_at`, `due_at` and `end_reason` is inferred: the design
  describes that response in words only.
