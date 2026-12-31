# 03f Re-check of the owner's fourteen answers in the copies and in UX.md

**Verdict: fail, narrowly.** The subject 03d failed on is closed: the Setups row is one rule, the table R1 to R8,
and the requirements copy, the design copy, `UX.md` 2.2, the `/setups` fields and the cards give one and the same
result for every combination that can occur. All fourteen answers are carried, every hunk of both copies traces to
an answer, and 03d's nine findings are closed or stand with a reason I accept. The fail is on one new subject, one
blocking finding: **the read before Release (answer 13) is written without a bound**, so for a user the feature is
not available to, the documents say two things, and one of them breaks DEP-24 and DEP-1. The fix is one sentence in
four places. The requirements copy has no finding of its own.

I formed this verdict before reading `tasks/03e-fix-answers/RESULT.md` (see `PROGRESS.md`); reading it changed nothing.

Paths: `REQ` = `tasks/03c-owner-answers/requirements.new.md`, `DES` = `tasks/03c-owner-answers/design.new.md`,
`UX` = `tasks/02-ux-design/UX.md`, `AMD` = `tasks/03c-owner-answers/PLAN-amendments.md`,
`ROWS` = `tasks/03c-owner-answers/decisions-rows.md`, all under `.orchestrator/deployment-requests/`.

## Findings

### Blocking (a fix task must close it before the copies are installed)

1. **The read before Release has no stated bound, and for a user without the feature the documents disagree.**
   - Unbounded: DES:512 ("pressing Release reads `GET /api/v1/setups` on Setups, `GET /api/v1/me/holds` on My usage,
     and goes by the answer ... The read fails: nothing is released, and the page says so"), UX:765-775, AMD:127-128
     (card 17b), and ROWS D140 (1), which tells the spec's source that Release as such now reads first.
   - Bounded: DES:503 ("every row for a user the feature is not available to, is exactly as today"), DES:560 (the
     badge is "the one visible change" for a user who has the feature and made no request), UX:207 (with the setting
     off the row takes "today's path").
   - The requirements, which win: DEP-24 (REQ:306, "every page, route and event behaves as in the release before"
     while off), DEP-1 (REQ:90, nothing of this work is visible while off), DEP-7 (REQ:149).
   - The case with two results: the setting is off, or the user is not a tester; they press Release; the extra read
     fails, or shows the hold gone. Unbounded reading: nothing is released and a new message shows. Bounded reading:
     the release is sent as in `v1.9.0` (`ui/src/pages/setups/index.tsx:208-222` posts at once today).
   - No answer asks for a change to Release for people without the feature: answer 13 is about the question of
     answer 2, which only they can meet. So the unbounded text is also a change that traces to no answer.
   - No planned test would catch it: the DEP-24 tests compare API responses, and `DEP-19 release goes by the hold as
     read again` (DES:613) has no case for a user without the feature.
   - **To close:** say in DES:512, UX 8.2, card 17b and D140 (1) that the read, and what follows from it, apply only
     where the row carries `automation` (Setups) or the hold carries `automation_available` or `open_request` (My
     usage), and that every other Release is sent at once, exactly as today; add that case to the UI test of DES:613
     and to card 15's check. For people who have the feature, see question 1.

### Not blocking (close in the same fix task, or accept)

2. **Two lines in `UX.md` 2.2 that the design's "one rule" table does not have.** UX:125 adds "Checking the setup"
   in R7 when automation sent no message; UX:122 adds "Was due {time}" under "Deploy overdue". DES:472 calls its table
   the one rule for what stands under the badge. Both are wording for the same row, so no combination changes row;
   but after a poll has disagreed, "Checking the setup" stays for as long as R7 does. UX:1383 still lists
   "'· checking' on its own line" as a departure from text the design copy no longer has.
3. **A phrase in UX:139 that can be misread.** "Hold pending release | the 'Releasing' badge only" stands in the
   table of badge and buttons and means "no buttons"; read alone it says "no status lines", which UX:148 and
   DES:472 contradict. One word fixes it.
4. **Pending release found by the read.** DES:512 says the page "says so and shows the new state"; UX:773 shows the
   "Releasing" row and says nothing. Same outcome (nothing sent), different text.
5. **A leftover in the design copy's record table.** DES:693 ("Found in the requirements", DEP-29) still reads
   "Lists every account that holds both"; DES:457 and DES:534 say enabled accounts only. It is the table kept "as
   the record of why", so it may stand.
6. **D140 (4)** puts `end_reason` and `confirmed` "in the `automation` object"; they are in `automation.request`
   (DES:397-399).
7. **Clauses that go past the letter of an answer.** (i) REQ:129 "Pressing it again masks the value" (answer 7 says
   "masked until it is pressed"). (ii) DES:421 and the DEP-11 test at DES:605: `created_at` is the time the request
   was stored; it comes from task 04's note, and I accept it as part of answers 9 and 10, because "the latest
   request" has no meaning without it. (iii) AMD:50-51 and AMD:64-65, "a call row for every submit attempt", is in
   the cards only: see point (c) below. I put none of the three to the owner.

## Step 2: the fourteen answers

"Carried" means the answer is the rule there and I found no place still saying the old thing, except as a finding says.

| # | Requirements copy | Design copy | UX.md | Cards (AMD) |
| --- | --- | --- | --- | --- |
| 1 Setups row, text opens details | none needed | 43, 499-500, 523-524; tests 608 | 2.2 to 2.4 (108-201), 16 (1387-1388) | 17 (116-122) |
| 2 Release asks first | DEP-19 243; Revisions 380 | 44, 157, 512; tests 613 | 8.2 (760-796), 12.3 (1282), 14 (1346) | 17b (124-131), 19 (136-139) |
| 3 My usage badge | none (DEP-7 kept) | 45, 401, 502, 504, 544, 560, 578; tests 601; 661 | 8.3 (817-838), 15 (1369) | 14 (89-100), 15, 17b |
| 4 Holder sees the admin's reason | none | 46, 133, 399, 455, 462, 501, 515; tests 606 | 6.1 (576-578), 9.5 (943-945, 962), R2 (119, 151) | 10 (61-68), 14, 16, 17b |
| 5 Secret never required | none (DEP-5's blank rule kept) | 47, 204, 227, 515; tests 599 | 10.3 (1113-1115), 15 (1361) | 07 (36-44), 12 (70-72), 16 |
| 6 Nothing after a confirmed success | DEP-14 206; Revisions 379 | 48, 474-485; tests 608 | 2.2 (116-126, 143-145), 6.1 (574), 14 (1341) | 17, 19 |
| 7 "Show" button | DEP-5 129; Revisions 378 | 49, 441, 508, 525; tests 599 | 3.3 (278, 288-300) | 16 (108-114), 12 |
| 8 Fields; revision check | none | 50, 181, 210, 250, 293, 363, 411, 420, 455-462, 515, 540-548; tests 596, 606, 610, 621-623 | 15 (1355-1376), 10.2 (1078-1094), 9.4, 9.5 | 07, 08, 09, 10, 14, 16, 18 |
| 9 The prune | none | 51, 156, 175, 420-421, 568; tests 613; 637, 668 | 17 (1415); no screen (911 kept, see 03d's finding 6) | 13 (79-85), 22 (148) |
| 10 `confirmed_at` | DEP-14 206 (wording kept, as the answer says) | 57, 145, 397, 414, 419, 472-485, 546, 568, 572; tests 608 | 33-37, 2.2 (113-126), 15 (1371) | 04b (10-34), 13 (75-78, 86-87), 14 (92-93), 15 (103-106), 17 (119-122), 19, 20 |
| 11 Overdue asks too | DEP-19 243 "(due, overdue included)"; Revisions 382 | 58, 512; tests 613 | 8.2 (762, 771, 784) | 17b (126-127, 130-131) |
| 12 Cleared after an undeploy too | DEP-14 206 "of an undeploy as of a deploy"; Revisions 381 | 59, 482-483 | 2.2 (126, 128-129), 14 (1341) | 17 (121) |
| 13 Reads the hold again | none (DEP-19 keeps "asks first") | 60, 512, 580; tests 613; **finding 1** | 8.2 (765-778); **finding 1** | 17b (127-128); **finding 1** |
| 14 As designed | none | 61, 133 | 2.5 (211); no change | none (AMD:8) |

Leftovers searched for in both copies and `UX.md`: "one action", "one click", "Deployment failed", "· checking",
"only way", "every account", "90 days", "just succeeded", old row numbers R9 to R16, "allows neither". Found only
what findings 2 and 5 name, and the 90-day sentence that 03d's finding 6 covers.

## Step 3: the Setups row, every combination

What can occur, checked against the code where the documents rest on it: a transfer ends the hold and makes a new
one with a new id (`internal/holds/transfer.go:164-171`), so a request cancelled as `hold_transferred` or
`hold_released` is never on the caller's row; a pending release is never undone
(`internal/store/holds.go:166-169` sets `release_requested_at` once and nothing clears it); a replaced request is
never the latest (DES:421, "latest" by `created_at` then `id`); `not_stored` was never a row; a scheduled or due
request never meets a pending release (DES:109 refuses a new one, DES:168 cancels the old).

"Y/N" = the setup is reported or not; "A/P" = the hold is active or pending release. Each line stands for a deploy
and an undeploy. The four right-hand columns give the result in each place.

| Latest request of the hold | Confirmed | Setup | Hold | Row | Design H (DES:474-485) | UX 2.2 (UX:116-126) | `/setups` tells it by | DEP-14 (REQ:205-206) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| none | - | Y, N | A, P | R1 | nothing | nothing | `request: null` | nothing to show |
| cancelled by the holder | - | Y, N | A, P | R1 | nothing | nothing | `end_reason: holder` | no report exists; in the details |
| cancelled, release requested | - | Y | P only | R1 | nothing | nothing | `end_reason: hold_releasing` | the same |
| cancelled by an admin | - | Y, N | A, P | R2 | "Deploy cancelled by an admin" | the same | `end_reason: admin` | the same; reason in the details |
| scheduled | - | Y, N | A only | R3 | "Deploys {time}" (+ "Then releases the setup") | the same | `phase`, `run_at`, `release_when_deleted` | no report yet (DEP-9) |
| due, not overdue | - | Y, N | A only | R4 | "Deploy starting" | the same | `phase`, `overdue: false` | no report yet (DEP-10) |
| due, overdue | - | Y, N | A only | R4 | "Deploy overdue" | the same, + "Was due {time}" (finding 2) | `overdue: true`, `run_at` | no report yet (DEP-13) |
| in progress | - | Y, N | A, P | R5 | the status | phase · time, message | `phase`, `message`, `updated_at` | criterion 2: shown |
| failed | - | Y, N | A, P | R6 | the status | phase · time, reason | the same | criterion 2: shown |
| succeeded | no | Y, N | A, P | R7 | the status (+ "Releases when the setup is gone") | the same (+ filler, finding 2) | `phase`, no `confirmed` | criterion 2: shown |
| succeeded | yes | Y, N | A, P | R8 | nothing | nothing | `confirmed: true` | criterion 3: nothing |
| cancelled as replaced, `hold_released`, `hold_transferred`, `not_stored` | | | | cannot occur | | | | |
| scheduled or due on a hold pending release | | | | cannot occur | | | | |

- **Every combination that can occur falls in exactly one row, and all four places agree on it.** None has two
  results or none. The response has a field for every distinction the table makes (DES:385-399).
- The setup's reported state and the hold's state change no text in any of the three documents (DES:472, UX:148);
  they decide the badge and the buttons, which design H (DES:487-497) and UX:133-139 give alike, both from
  `can_deploy` and `can_undeploy`.
- The two cases 03d found: a success no poll bears out stays in R7, and a confirmed success later changed by hand
  stays in R8 (DES:485, UX:143-145). They now give different responses (`confirmed`).
- A confirmed undeploy with the release option does not reach the page: the poll that confirms it releases the hold
  in the same transaction (DES:152, AMD:76).
- A holder without the feature who still has an open request gets R3 to R5 (DES:385, UX:211); once it ends, the
  response has no `automation` and the row is today's. Design H's heading says "feature available" and does not
  name this; it predates the answers.
- The UI test of DES:608 and AMD:121-122 covers exactly this grid: R1 to R8, both actions, reported and not, active
  and, except R3 and R4, pending release.

## Step 4: `confirmed_at`

- **Who and when:** the poll, in its own write transaction (DES:145; card 13, AMD:75-78, "before it completes any
  release"). Conditions: latest request of an active hold, pending release included; `succeeded`; not yet
  confirmed; `status_received_at` earlier than the poll's time; the setup as the request wanted it. The poll's time
  is taken before the provider is asked (`internal/collector/collector.go:278`), so "earlier" means what it should.
- **Nothing clears it:** DES:145, DES:419, D141; card 04b's setter writes only where it is null and the phase is
  `succeeded`, and no other write touches it (AMD:18-19). A succeeded request takes no further report (DES:141).
- **The response field:** `confirmed: true`, absent on every other request, never `false` (DES:397); absent while
  the feature is off, because `request` is then sent only while open (DES:546). Optional, in a `v1.9.0` route.
- **The cards agree:** 04b adds the column and the two queries (AMD:10-34), 13 sets it, 14 reports it (AMD:92-93),
  17 builds the row (AMD:119-120), 15 and 20 break it on purpose (AMD:105, 143-144). Column order in DES:414
  matches AMD:14. The committed migration has no such column yet
  (`internal/store/migrations/0012_deployment_requests.sql:35-60`), as the brief says.

## Step 5: the three reworded requirements

- **DEP-5 (REQ:129):** the owner's choice plus the clause of finding 7 (i). Testable in a page test.
- **DEP-14 (REQ:206):** the owner's choice (answers 6, 10, 12) and no more. Testable: the poll test and the row test.
- **DEP-19 (REQ:243):** the owner's choice (answers 2, 11). It does not mention the read of answer 13, as the answer
  says. Testable as a page test; see point (b).
- **Revisions (REQ:355, 378-382):** five rows, old and new wording, each marked with the round.
- **Other requirements:** none contradicts the three as worded. DEP-24, DEP-1 and DEP-7 are contradicted by the
  unbounded reading of the design copy and `UX.md` in finding 1, not by the requirements copy.

## Step 6: 03d's nine findings

| # | State | Evidence |
| --- | --- | --- |
| 1 | closed | `confirmed_at`; one table in DES:474-485 and UX:116-126 |
| 2 | closed | R7 with the release option: status and "Releases when the setup is gone" in both (DES:482, UX:125) |
| 3 | closed | the hold's state changes no text; the edge is closed by "reported before that poll started" (DES:145) |
| 4 | closed | R2 is "either" in both |
| 5 | closed | DES:534 (a like leftover at DES:693, finding 5) |
| 6 | stands, accepted | DES:420 now says the page's sentence leaves out the exception; UX:911 kept, answer 9 changes no screen |
| 7 | closed | DES:605, 608; AMD:66-68, 97-98 |
| 8 | half closed, half stands, accepted | `created_at` in DES:421; the call row in the cards only (point (c)) |
| 9 | closed | D138 names D104 as amended and D105 only for the widths |

## Step 7: the decision rows

- **D138** matches answers 1 to 9. **D141** matches 10 to 14.
- **D139** matches `DECISIONS.md:151-159` and `internal/store/migrate0009_test.go:274-275, 437-438` (`+4`), and
  opens with "REVIEW." as D125 and D129 to D134 do.
- **D142** says what finding 7 of `tasks/06-verify-migration/RESULT.md:23` found; the columns it names have the
  CHECKs in the migration (lines 40-41, 56, 66-67, 71), and `end_reason` and `reason` have none (lines 53, 72).
- **D140** lists the spec-source edits; its item (1) carries finding 1 and its item (4) finding 6.
- All five rows have the five columns of `docs/decisions.md` and end in "owner" or "agent".

## Step 8: the author's three points

- **(a) A failed request stays on the row after a deployment by hand.** Acceptable as written: it is DEP-14 to the
  letter (answer 10), and the three documents agree (DES:481, UX:146-147). Offered to the owner as question 2,
  because the owner may not have had this picture in mind; it blocks nothing.
- **(b) A deploy can start between the read and the release.** Acceptable: the owner had the server check before
  them as option (c) of 03d's question 4 and chose (b). DEP-19 reads as absolute, so verifier 20 should judge it by
  what the page does after the read.
- **(c) "A call row for every submit attempt" is in the cards only.** Acceptable: no answer covers it, the design
  already lists refused and undelivered calls (DES:415, DEP-29), and the cards say where it comes from. The
  orchestrator should record it as a decision, as the contract asks for a detail the design is silent on.

## Step 9: wording rules

The banned word for the integration service occurs in none of the five files, nor in the owner's answers file. The
sample form's field names occur only in the requirements copy, where they were. I searched for one brand name known
from local notes and found none.

## Hunks that trace to no answer

**None as a whole hunk.** Requirements copy: 5 hunks (REQ:129, 206, 243, 355, 378-382). Design copy: 45 hunks, all
sorted by answer. Clauses that go past the letter are in finding 7. The one text that changes something no answer
asks for is the unbounded read of finding 1.

## Questions for the owner

1. **Should Release check first on every hold of someone who has the feature?** With answer 13, Release reads the
   hold before releasing; if that read fails, nothing is released and a new message shows, also on a hold with no
   request, which DEP-7 says behaves as today. (a) Yes, for everyone who has the feature, and DEP-7 names it as a
   second exception (what the documents say now; it also catches a request made in another tab). (b) Only when the
   page showed an open request on that hold; DEP-7 stays as written.
   People without the feature are not part of this question: for them DEP-24 decides, and Release stays as today.
2. **A failed deploy stays on the row until the next request, also after you deploy by hand** ("Deployed" above
   "Deploy failed · 2 h ago"). (a) Keep it: DEP-14 as worded, and what the documents say now. (b) Clear it once the
   setup's reported state has changed since the failure; DEP-14 is reworded, and it needs a stored mark like the one
   for a success. Not blocking.

## Could not verify

- No test, build or server was run (the brief forbids it). That existing Release tests pass with an extra read, and
  which of task 04's tests move in 04b, are from reading only.
- No column width was seen in a browser. The test names are proposals; none exists yet.
- Whether a status report may come without a message is not stated in the design (DES:144); `UX.md` allows for it.
- Customer names: I can only search for names I know of.
- The sample-screen canvas was not opened.
- `INTENT.md` changed while I worked (the owner's note about a local server after the last task). It does not
  touch this check.

## Files changed, commands

Written: `tasks/03f-recheck-answers/PROGRESS.md`, `tasks/03f-recheck-answers/RESULT.md`. Scratch:
`/private/tmp/claude-501/s/289471984867/scratchpad/03f/req.diff` and `design.diff`. Commands: `diff` of each copy
against its original, `grep`, `sed`, `wc`, `git status`, `git diff` and `git log` (reads only) on the documents, the
migration and five source files. No build, test, server or git write.

## Confidence and gaps

- High: the hunk sorting; the enumeration of the row and the agreement of the four places; `confirmed_at`; the
  decision rows; that finding 1's two readings both stand in the text.
- Medium: whether finding 1 is blocking is a judgement. I hold it blocking because the requirements win, the
  compatibility promise is the owner's rule, and no planned test would catch the wrong reading; the fix is small.
- Medium: line numbers in the step 2 table are from one read of each file and may be off by a line or two in ranges.
- Inference, not verified: that the extra read would be invisible when it succeeds; no page code for it exists yet.
