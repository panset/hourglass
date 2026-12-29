# 03e Closing the findings of 03d: result

Status: **done**. The three blocking findings and five of the six minor ones are closed. Of finding 8, one half is closed and
one stands. This replaces what `03c-owner-answers/RESULT.md` says about migration `0012` and in its decisions 1, 2, 4 and 5.

## The column and the rule
- **Column:** `deployment_requests.confirmed_at`, `TEXT`, nullable, in migration `0012`: the time of the first successful poll
  that agreed with a reported success. Never cleared.
- **Who:** card 04b adds it, **card 13 (the poll) sets it**, card 14 reads it as the optional `confirmed` in `/setups`, card
  17 builds the row from it.
- **When:** in the poll's own write transaction, on the latest request of an active hold, when the report arrived before the
  poll started and the setup is as the request wanted it.
- **The rule:** one table, R1 to R8, in design H. `UX.md` 2.2 repeats it with the wording and the same row numbers. The setup's
  reported state and a pending release change only the badge and the buttons, never the text. `UX.md`'s old R1 to R16 are gone.

| Row of the table | Test that proves it |
| --- | --- |
| R1 to R8, each case | UI `DEP-14 the row follows the table` (17) |
| R2, the field behind it | `TestDEP14_SetupsSayWhyARequestEndedAndWhetherItIsConfirmed` (14) |
| R7 and R8, the field | the same test (14) |
| R7 and R8, the poll | `TestDEP14_TheFirstPollThatAgreesConfirmsASuccess` (13) |
| R7 and R8, the column | `TestDEP14_ConfirmedAtIsSetOnceAndNeverCleared` (04b) |

## Findings of 03d
Line numbers are those of the files now: `REQ` and `DES` in `03c-owner-answers/`, `UX` in `02-ux-design/`.

| # | Closed | Where |
| --- | --- | --- |
| 1 Success not borne out, or changed later | yes | DES 145 (A5), 397 (D3), 419 (E), 476-483 (H); UX 2.2, 118-126; REQ 206 |
| 2 R12 | yes | R7 shows the status and "Releases when the setup is gone"; up to three lines in that one case (UX 2.2, 2.4) |
| 3 Pending release | yes | the same table applies; its "edge" is closed by "the report arrived before the poll started" |
| 4 Ended by an admin, other setup state | yes | R2 shows in either state, in both documents |
| 5 "every account" | yes | DES 534: "every enabled account" |
| 6 The 90-day sentence | yes in the design copy, which now says the sentence leaves out the exception; `UX.md` keeps its text (911, 994), because answer 9 changes no screen | DES E |
| 7 Rules without a test | yes | the tests above; `TestDEP14_ReadOfOneRequestHasItsTimes`; the extension of `TestDEP11_OneOpenRequestPerHold` is now in the design's table |
| 8 Two notes from task 04 | one half | `created_at` is the time of storing: now in DES E, since "latest" (answer 9) depends on it. **Standing:** "a call row for every attempt" is only in the cards. No answer covers it, so I did not add it to the design |
| 9 D138 and D105 | yes | D138 now says answer 1 amends D104, and names D105 only for the widths |

## The other answers
- **11 and 12:** named in DEP-19 and DEP-14, with two more "Revisions" rows.
- **13:** DES H ("Release") and UX 8.2, with what happens for each answer of the read. No route changes.
- **14:** recorded as U14 and in D141; nothing else changes.
- `decisions-rows.md`: D141 is the second round, D142 the CHECK constraints; D138 and D140 are updated.
- `PLAN-amendments.md`: card 04b; cards 10, 13, 14, 15, 17, 17b, 19 and 20 amended for this round.

## Decisions for the orchestrator
1. **A failed request now shows whatever the setup reads.** `UX.md` had hidden "Deploy failed" once the setup was deployed by
   hand. DEP-14 has no exception for a failure, and answer 10 says "to the letter", so the line stays until the next
   request: "Deployed" over "Deploy failed · 2 h ago". 03d did not raise this. Say if the owner should be asked.
2. **A small gap remains in answer 13.** A deploy can still start between the read and the release, normally well under a
   second. Only a check in the server would close it, and the owner did not choose that.
3. **The golden files do not appear to move in 04b.** The brief expected them to. They hold the form and the answers, not the
   row; the only existing assertion I expect to change is the column list in `TestSchemaColumnsMatchSpec`.
4. **A database that already ran the committed `0012` lacks the column** and will not be migrated again. Card 04b says to make
   scratch databases anew.
5. The design's Compatibility list still misses `migrate0009_test.go`, as before: no answer covers it, and D139 records it.

## Files changed
In `tasks/`: `03c-owner-answers/{requirements.new.md,design.new.md,decisions-rows.md,PLAN-amendments.md}`,
`02-ux-design/UX.md`, `03e-fix-answers/{PROGRESS.md,RESULT.md}`. Nothing in `docs/`, no Go file, no build, test, server or git
write. Copies of the five files as they were before this task are in
`/private/tmp/claude-501/s/289471984867/scratchpad/03e/bak/`, for a diff.

## Confidence and gaps
- Checked: the two tables row by row; every internal link in the design copy; the requirements diff (5 hunks).
- The poll's time is taken before it calls the provider (`internal/collector/collector.go`, `RunOnce`), which the "later poll" rule rests on.
- Not run: which tests of task 04 pass unedited is from reading them. The new tests do not exist yet.
- The height of a row with three lines and all widths still need a browser (card 17).
