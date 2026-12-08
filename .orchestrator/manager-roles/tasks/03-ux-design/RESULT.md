# Result: 03 UX design for manager roles (revision 2)

Status: done. Date: 2026-12-07. Revision 2 follows the senior UX review (`tasks/04-ux-review/UX-REVIEW.md`, "approve with required changes") and the revised `RULES.md` (T5, T6, T7, H5, B6 revised, B7, V4, V5).

## Outcome

`UX.md` is one current design (rewritten in place, not a patch list), covering brief items 1–11, plus:
- A "Summary for the owner" at the top (25 lines): vocabulary, pages added or changed, a table of what each role combination sees.
- A "Review response" table (§12) with one line per finding F1–F21 and the coverage note.

Main changes from revision 1:
- **Blocker F1 / T5:** the admin Grant panel can add to or correct team tokens ("Add to: own / team tokens"), also for manager-only people; negatives capped at team tokens left; reason required. The reviewer's extra "apply the difference now" checkbox in Monthly team tokens was rejected (two mechanisms for one job).
- **Vocabulary (F2):** a direction rule. Every label names the reader's side: "You assigned", "You took back", "Assigned to you", "Taken back from you" (pronoun swapped for third-person views). The same phrases are used on both ledgers and both cards. The team ledger column is "Balance".
- **My team:** a four-view switch (By manager, Running out first, Burning fastest, Managers; F4, F6). Team tokens breakdown that adds up (F3). Take back always enabled, with a read-only "nothing you can take back" state and reason codes (F5). Hidden level text and a status line for screen readers (F13). Self-assignment note (F8). "avg N / day" and the run-out basis stated (F19). The wireframe ledger sample is now consistent with the default setting, and widths are checked (F20).
- **Take back:** reason required (B7). A sub-manager's team tokens can only be taken back up to what the taker assigned into them (B6 revised).
- **Admin:**
  - T6 confirmation when the Manager role is removed.
  - T7 handling when Developer is removed (refused while holding a setup; otherwise follows today's behaviour).
  - H5 "No role" members stay in the team.
  - Teams: "Will move" marking (F15), "Monthly tokens" button (F16), independence hint and card (F11), and a Manager details dialog with the manager's ledger (F21).
  - Settings wording without names, reflecting B6 (F12).
- **Developer:** a 7-day take-back notice on My usage (V5, F9). A value-2 line (F12). Actor "(Ana Lead's manager)" / "(above Ana Lead)" in the ledger (F17).
- **Setups:** "Your role (manager) …" (F18). A manager + developer out of tokens is told team tokens cannot be used on their own setups (F8).
- **Landing (V4):** a manager + developer lands on My usage; manager-only lands on My team.
- **§10:** updated with reason codes, breakdown parts, latest take-back, admin grant to team tokens, T7 refusal, and the old-UI role-drop request. **§11:** cut to four owner questions.

## Evidence used (verified by reading)

- Today's role-clearing guard (refuse while holding, balance untouched): `internal/api/handlers_admin.go:172-180`.
- Grant button hidden for a null balance: `ui/src/pages/admin-users/index.tsx:304`.
- Acquire-block wording: `ui/src/pages/setups/index.tsx:43-54`.
- Ledger type label from the raw type, and the "{actor}: {reason}" detail: `ui/src/pages/usage/index.tsx:36-51`.
- Earlier evidence as in revision 1: `shell/TopBar.tsx:36-62`, `shell/Gate.tsx:43-44`, `routes.tsx:15-23`, `pages/admin-settings/index.tsx:333`, `docs/ui-notes.md` (Dialogs D101, Shared, Setups), `docs/SPEC.md:181-205`.

## Files changed

- `.orchestrator/manager-roles/tasks/03-ux-design/UX.md` (rewritten)
- `.orchestrator/manager-roles/tasks/03-ux-design/PROGRESS.md` (appended)
- `.orchestrator/manager-roles/tasks/03-ux-design/RESULT.md` (rewritten)

## Commands run

Read-only `cat`, `sed`, `grep`, `awk` (to count the summary's lines), plus `cat >>` to append to PROGRESS.md. No builds or tests. No writes outside this folder.

## Confidence and gaps

- **T7 reading is inference:** "as today" is taken to mean refused while holding a setup, with the balance kept in the ledger, not shown, and expiring at month end. The backend designer must confirm that the rollover can skip the personal allowance for manager-only role holders. This is open question 1 in UX.md §11.
- The API reason codes, breakdown parts and the "latest take-back" field in §10 are requests, not facts.
- The width arithmetic for My team (840 px fixed + 312 px Person at 1152 px content width) assumes the 1216 px max width with 32 px padding. Button widths are estimates, not measured with the real font.
- The "More" menu on Teams is a new component; the repo appears to have none (inference from `ui/src/components`).
- No instructions were found embedded in the files read.
