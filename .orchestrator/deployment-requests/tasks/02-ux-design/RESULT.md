# Result: 02 UX design

Status: done. `UX.md` covers items 1 to 16 of the brief and ends with five open questions for the owner.

## Decisions for the orchestrator

Places where the design and the requirements disagree. Not settled here; the column says what `UX.md` assumes.

| # | Where | Disagreement | `UX.md` assumes |
| --- | --- | --- | --- |
| 1 | DEP-14 / design H, row table | DEP-14: the holder sees the phase, the message **and when it was last updated** on the Setups row. H puts only the message there. | All three, on two lines (2.2). The API already gives them. |
| 2 | DEP-7 / design D3, H, D132 | DEP-7: the holder's undeployed hold reads "Acquired" (stated for every page). My usage shows the same badge (`ui/src/pages/usage/index.tsx`, "Current holds"), and `/me/holds` gains only `open_request`. | My usage unchanged until the API says more. Open question 3. |
| 3 | DEP-5 / design B1, B2 | DEP-5: a blank secret means the service's default. B1 lets a secret be `required`, and B2 refuses a blank required field. | The editor never offers "Required" for a secret. Open question 5. The server rule is still to be decided (task 07). |

Silent in the design, and wanted by backend tasks that run **before** the UI (details in UX.md section 15):

| For task | Need |
| --- | --- |
| 09 | HTTP status code of a "not delivered" call; form save time and last test time; enabled accounts only; tester name and email; separate tester refusals |
| 10 | `end_reason` and `end_note` in the read of one request |
| 14 | `due_at`, `created_at`, `end_reason`, `end_note` in the `/setups` request object; the My usage flag (if question 3 is (a)); `due_at`, update time, release option and holder name in the admin list |
| 07 | Optional: a revision check on saving the form, so two admins cannot overwrite each other silently |

## Choices the reviewer should look at

- The status lines on the row are a button that opens the details (amends D104).
- Two sets of column widths; today's stay when no `automation` field arrives, because
  `ui/src/pages/setups/setups.test.tsx:873` pins them and that file must pass unedited (card 17).
- Details actions are in the footer, because `Modal` focuses the first control in the body
  (`ui/src/components/Modal.tsx`).
- After a lost connection the text does not claim that nothing was sent, since the design keeps the call going.
- `BrowserRouter` cannot block navigation (`ui/src/main.tsx`), so the form editor warns only on its own link and
  on closing the tab.

## Evidence

- Content width 1152 px: `--page-max: 1216px`, `--page-pad: 32px` and `box-sizing: border-box` in
  `ui/src/styles/tokens.css`.
- Three buttons need 314 px (Undeploy 98, Transfer 90, Release 86, gaps 16, padding 24); with "Transfer pending"
  371 px. Measured in the macOS system font.
- Admin routes ignore `nav` in `ui/src/shell/TopBar.tsx` (`adminRoutes`), so the editor's route would get an entry
  unless that filter changes.

## Files changed

`UX.md`, `PROGRESS.md`, `RESULT.md` in this folder. Nothing else.

## Commands run

Reads (`cat`, `sed`, `grep`) and one Swift script in the session scratchpad that measured text widths. No build, no
test, no git write.

## Confidence and gaps

- Widths were measured in the system font, not in a browser and not in Inter. Task 17 should check them at 1280 px.
- I did not open the sample-screen canvas; I used the inventory in `design/D1-screens/RESULT.md`.
- Which fields the read of one request returns is inferred from the design's text; no schema exists yet.
- The API's own refusal texts are not fixed in the design for every code; `UX.md` gives the wording it wants.
