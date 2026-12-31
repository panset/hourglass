# The owner's answers at the UX checkpoint (2026-12-29)

The orchestrator put nine questions to the owner: the eight of `tasks/02-ux-design/UX.md` section 17 and
one from task 04. The owner's reply, word for word: "I accept your recommendations". The recommended
option of each question was:

| # | Question | Answer | What it changes |
|---|---|---|---|
| 1 | The Setups row for people with the feature | (a) As designed: wider State and action columns, the status text opens the details | Amends D104 (the cost is no longer the only way into the details). Widths are checked in a browser before the row is built. |
| 2 | Releasing while automation is deploying | (a) Ask "Release <setup>?" first, only while a deploy is starting or in progress | **Changes DEP-19** (Release was "one action" in every state). |
| 3 | The badge on My usage | (a) One optional field on the caller's holds in `GET /api/v1/me/holds`, absent while the feature is off; both pages use one rule | Design change (D3, G, H, D132). DEP-7 stays as written. |
| 4 | Does the holder see an admin's reason? | (a) Yes: that an admin cancelled it, and the reason, in the details; the admin is told so before typing | Design: the holder's read of a request carries the end reason and note. |
| 5 | Can a secret field be required? | (a) Never: the editor does not offer it and the server refuses it | Design change (B1, B2): saving a form with a required secret is refused, naming the field. DEP-5 stays as written. |
| 6 | The row after a deployment has succeeded | (a) Nothing under the "Deployed" badge once a poll has confirmed the success; the message stays in the details | **Narrows DEP-14.** Until then the holder's row shows the phase, the message and when it was last updated, as DEP-14 says (the design's section H showed only the message). |
| 7 | A "Show" button on secret fields | (a) Each secret field gets one; the value stays masked until it is pressed | Small design change; DEP-5's "masked as it is typed" is reworded to allow it. |
| 8 | Response fields the design does not name | (b) Approve every field marked "needed" in `UX.md` section 15, and add a check that stops two admins overwriting each other's form | Design change (G, B): the fields, per route; a revision check on saving the form. The status code of a failed call is kept in the existing `message` column of `deployment_calls`; no new column. |
| 9 | The 90-day prune against DEP-19 | (a) The prune keeps the latest request of an active hold | Design change (A7, E). |

Who decided: the owner. These answers are the owner's leave to change the requirements and the design
at exactly these points, and nowhere else.

## Second round (2026-12-29), after the independent check 03d

The orchestrator put the five questions of `tasks/03d-verify-answers/RESULT.md` ("Questions for the
owner") to the owner with a recommendation each. The owner's reply, word for word: "I accept your
recommendation."

| # | Question | Answer | What it changes |
|---|---|---|---|
| 10 | The row after a success the poll does not bear out | (c) Store when a success was confirmed by a poll: one more column in migration `0012`, which is not released; the row follows DEP-14 to the letter | Design E (the column), the poll that sets it, H, the `/setups` response; migration `0012` and task 04's tests are reopened (task 04b) and verified again. DEP-14 keeps its wording. |
| 11 | Release when a deploy is overdue | (a) Release asks first when the deploy is overdue too | Confirms what the three documents say; DEP-19's wording names it. |
| 12 | Answer 6 for undeploys | (a) The row is cleared after a confirmed undeploy too | Confirms what the three documents say; DEP-14's wording names it. |
| 13 | The Release question goes by what the page last loaded | (b) The page reads the hold again before it releases | UI behaviour (UX.md, design H); no route changes. DEP-19 keeps "asks first" without an exception. |
| 14 | A holder who no longer has the feature cannot see an admin's reason | Acceptable as designed | Nothing; DEP-1 and DEP-27 stand. |

Who decided: the owner.

## Third round (2026-12-29), after the re-check 03f

The orchestrator put the two questions of `tasks/03f-recheck-answers/RESULT.md` to the owner with a
recommendation each. The owner's reply, word for word: "I accept your recommendations".

| # | Question | Answer | What it changes |
|---|---|---|---|
| 15 | For someone who has the feature, when does Release read the hold again first? | (b) Only when the page showed an open request for that hold | Bounds answer 13: design H, `UX.md` 8.2, card 17b, D140. A hold with no request shown releases exactly as today, for a user with or without the feature. (The cell first said "every hold of a user without the feature", which was wider than the answer; corrected on the re-check's note: a user who lost the feature while a request of theirs is still open is shown it, so the read happens for them.) DEP-7 keeps its wording (no second exception). |
| 16 | A failed deploy stays on the row after the holder deploys by hand | (a) Keep it, as DEP-14 is worded | Nothing; the row reads "Deployed" above "Deploy failed" until the next request. |

Who decided: the owner. Not decided, and so not done: adding a busy timeout to the read helpers of the
older start tests (the orchestrator made no recommendation; the owner's reply does not cover it).

## Fourth round, 2026-12-30 (after verifications 12 and 15)

The owner's words: "I accept your recommendations".

| # | Question | Answer | Follows |
| --- | --- | --- | --- |
| 17 | DEP-16: does a request that was only changed count as a setup's last result in the admin's list? | No: leave `replaced` out | D146; design G; task 15b |
| 18 | What does the call log keep when the service refuses? | Only that it was refused; the holder still sees the text | D147; task 15b |
| 19 | Is a test request audited? | Yes: who, when, the outcome, never an answer | D148; design F and G; task 15b |
