# Result: 03 Senior UX designer's review of the UX design

Status: done. The review is `UX-REVIEW.md` in this folder (654 lines). `UX.md` was not edited.

## Verdict

**Approve with required changes.** 2 blockers, 13 should fix, 14 polish. 8 questions for the owner.

The screens are complete and none of the nine people walked through ends in a dead end. The two blockers are
contract points, not screen defects: one default goes against a requirement, and one requirement has no screen.

## What I did

1. Read the brief, `INTENT.md`, `tasks/CONTRACT.md` with its Phase B additions, the requirements and the design
   in full, then `UX.md` in full.
2. Read the product as it is: `docs/ui-notes.md` (Setups, Settings, Shared, Dialogs), the Setups, My usage and
   Settings pages, `Modal`, `Field`, `Badge`, `Table`, `format.ts`, `TopBar.tsx`, `App.tsx`, `routes.tsx`,
   `design/D1-screens/RESULT.md`, `design/D4-ui-e2e/RESULT.md`, decisions D96, D101, D104, D105, D124, D132, D135.
3. Walked the nine people of the brief through the wireframes, checked every quoted string, the clutter rule
   on every row and dialog, the row's arithmetic, accessibility, and every DEP criterion a person can see.
4. Logged my own view in `PROGRESS.md`, and only then read the designer's `RESULT.md`. (One caveat under
   "Confidence and gaps".)
5. Wrote sections 6 to 8, the findings and the questions.

## The blockers

| Id | Where | Problem | Change |
| --- | --- | --- | --- |
| B1 | `UX.md` 8.2, 17.2 | Open question 2 makes a confirmation before Release the default while a deploy is starting or in progress. Requirements line 242: "Releasing a setup that is not deployed works as today. A developer can still release a deployed setup in one action." | Default (b): one click, and the toast says automation may still finish. (a) only if the owner amends DEP-19. |
| B2 | `UX.md` 8.3, 15.1, 17.3 | DEP-7 (requirements line 149) has no screen on My usage, the default builds a known miss, and `UX.md` does not say what My usage shows if the owner chooses the API field. | Specify the My usage badge rule (the Setups rule, from the new field and `open_request.phase`); no default; the owner chooses the field or rewords DEP-7. |

The 13 should-fix and 14 polish items are in `UX-REVIEW.md`, "Findings", each with its screen and one change.
The ones a builder would most regret missing: S1 (the Setup column at 168 px scrolls the table sideways for
names over about 18 characters), S4 (a secret given before is lost silently on "Deploy again"), S5 (a new
undeploy withdraws a pending release silently), S6 ("Setup" as a card title), S9 (a Cancelled row in the
admin's table does not say who ended it or why).

## The designer's three disagreements

| # | Real? | Texts | What the requirements' reading means |
| --- | --- | --- | --- |
| 1 DEP-14 and the Setups row | Yes, narrowly | Requirements 205; design 443, 448, 450 | Phase and age on line 1, message on line 2. The design's line 435 hands layout to the UX pass and its response already carries the three values (359 to 362), so nothing in the API changes. Left over: the row after a success (S2, question 6). |
| 2 DEP-7 and My usage | Yes | Requirements 149; design 368, 370, 451, 453; the badge is drawn at `ui/src/pages/setups/index.tsx:289` and `ui/src/pages/usage/index.tsx:266` | My usage follows the Setups rule. Needs one optional field on the caller's holds in `/me/holds`: a change to design D3 and D132(a). Developers land on My usage (`ui/src/routes.tsx:2`), so this is the first badge they see. |
| 3 DEP-5 and a required secret | Yes, as a gap | Requirements 132 (and 100); design 165, 175, 196, 199 | A secret is never required: not offered in the editor, refused by the server on save (task 07), and "or secret" leaves `UX.md` 3.6. |

Further disagreements found: B1 above (`UX.md` against DEP-19); the row after a success against DEP-14; and
two inside the design (below).

## The designer's API fields (for tasks 07, 09, 10, 14)

| Ask | Verdict |
| --- | --- |
| `/me/holds`: feature available | Needed if question 3 is (a) |
| `/setups` request: `due_at`, `created_at` | Not needed; the row can do without, and the details read the request itself |
| `end_reason` in `/setups` and in the read of one request | Needed |
| `end_note` | Only in the read of one request, and only if question 4 is (a) |
| HTTP status code of a failed call | Needed in the test result; in the latest calls it can travel in the stored `message` |
| Admin list: holder's name, the times | Needed. Release option: not needed, cheap |
| Admin status: form saved time, last test time | Already in the design (line 422) |
| Admin status: enabled accounts only | Needed, as a rule of that list |
| Testers: name and email | Needed |
| Tester refusals with `field: "email"` | The messages are wording for task 09; the `field` is not needed |
| Revision check on saving the form | Optional; I would take it, and `UX.md` then needs the screen for it |
| **Missing from the designer's list:** `end_reason` and the admin's note in the admin's list of requests | Needed (S9) |

## Decisions for the orchestrator

1. **Requirements against `UX.md`, not settled here:** B1. Until the owner answers question 2, the UI tasks
   must build (b).
2. **Design silent, time-sensitive:** design lines 254 and 262 promise the status code of a failed call to
   admins, but the test result (line 426) and the `deployment_calls` columns (line 382) have no place for it.
   Task 04 is creating that table now. Simplest option that meets DEP-28: no new column; store "HTTP 502" in
   the row's `message`, and give the test result a named field (task 08).
3. **Design silent:** the design's Tests table names no UI test for DEP-14, so nothing pins phase, message and
   time on the row. Add `describe("DEP-14 …")` to card 17 or 17b.
4. **For card 17:** before any width goes into a test, open the page at 1280 in a browser, on a Mac and on
   Windows or Linux, with a 32-character setup name, a deployed own hold, a failed request and a pending
   transfer. The product does not ship Inter (`ui/src/styles/tokens.css:23`, no `@font-face`), so the font
   depends on the viewer's machine.
5. **For task 07:** if question 5 is (a), the server refuses `required: true` on a secret.
6. **For 02b:** the revision should answer B1, B2 and S1 to S13, and may take the polish items.
7. The design's line 455 ("each has a form, so a backdrop click does not close it") is not true of the
   Acquire dialog. `UX.md` follows D101. No action; noted so that a verifier does not trip on it.

## Questions for the owner

Eight, written out at the end of `UX-REVIEW.md`, each answerable with a letter:
1 the Setups row (widths, clickable status); 2 a confirmation before Release while deploying (changes
DEP-19); 3 the badge on My usage; 4 whether the holder sees an admin's reason; 5 a required secret; 6 the row
after a confirmed success; 7 a "Show" button on secret fields; 8 the response fields the design does not
name. Questions 1 to 5 are the designer's, reworded; all five are real choices, though 5 is already answered
by DEP-5, and 2 was not fairly put: it did not say that its default goes against DEP-19.

## Evidence

- Requirements and design line numbers as cited above and in `UX-REVIEW.md` section 6, read on 2026-12-29 in
  the working tree of branch `feat/deployment-requests`.
- Developers land on My usage: `ui/src/routes.tsx:2`.
- The badge in two pages: `ui/src/pages/setups/index.tsx:289`, `ui/src/pages/usage/index.tsx:266`.
- Stated widths and the test that pins them: `ui/src/pages/setups/index.tsx:280-299`,
  `ui/src/pages/setups/setups.test.tsx:873`.
- Button and gap sizes behind the 314 px: `ui/src/components/Button.module.css` (padding 0 16px, border 1px),
  `ui/src/pages/setups/setups.module.css:57` and `:72` (gap 8px), `ui/src/components/Table.module.css`
  (cell padding 10px 12px).
- Names are cut at 32 ch and still widen the column: `ui/src/pages/setups/index.tsx:275`, `Clip` in
  `ui/src/components/Table.tsx:97-99`.
- Inter is named and not shipped: `ui/src/styles/tokens.css:23`; no `@font-face` under `ui/src/styles`, in
  `ui/index.html` or `ui/package.json`.
- The designer's code claims, checked and true: admin routes ignore `nav` (`ui/src/shell/TopBar.tsx:45`);
  `ToastProvider` wraps the Gate (`ui/src/App.tsx:15-17`); `BrowserRouter` (`ui/src/main.tsx:10`).
- Row buttons have accessible names today: `ui/src/pages/admin-settings/index.tsx:503`.
- Scope hints' style: `ui/src/pages/admin-service-accounts/api.ts:14-19`.
- The banned word for the service: 0 matches in `UX.md` and in `UX-REVIEW.md`. No customer name in either.

## Files changed

`UX-REVIEW.md`, `PROGRESS.md`, `RESULT.md` in `.orchestrator/deployment-requests/tasks/03-ux-review/`.
Nothing else.

## Commands run

Reads only (`cat`, `sed`, `grep`, `wc`, `ls`) and two short `python3` text replacements on my own
`UX-REVIEW.md` and `PROGRESS.md`. No build, test, server or git write. All ended normally.

## Confidence and gaps

- **Widths are not measured.** I checked the designer's arithmetic against the CSS, and it is right; the text
  widths under it are the designer's, from one font. "About 18 characters" for the Setup column and
  "Undeploy in progress · 23 h 59 m ago appears to exceed 200 px" are my estimates from average character
  widths, not measurements. `UX-REVIEW.md`, "Unproven in the layout", lists ten such points.
- **I did not open the sample-screen canvas**, as the designer did not. I used the inventory in
  `design/D1-screens/RESULT.md`. Anything the inventory left out is unchecked.
- **Order of reading.** My view was logged before I opened the designer's `RESULT.md`. Two things reached me
  earlier: my own brief names the three disagreements, and a `grep` of the job's `DECISIONS.md` showed its
  three-line summary of them. My reading of each rests on the quoted lines, not on the designer's wording.
- **No field schema exists yet** for the new routes, so section 7 judges need, not shape.
- **Behaviour I inferred from the design and did not see run:** that a second submit after a lost connection
  is refused with `request_open` (P3, from design A2 and C1); that R6 and R11 also show after a restart until
  the first poll (from design A2, line 88).
- **Not checked:** the designer's claim that the API's own refusal texts match the wording `UX.md` wants; the
  test request and Preview dialogs against a real form; anything under `internal/`, which another agent is
  changing.
- The verdict does not depend on any of these gaps. S1 does depend on the estimate: if a browser shows that
  long names fit, S1 falls to polish.
