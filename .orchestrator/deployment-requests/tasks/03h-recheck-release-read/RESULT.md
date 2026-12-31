# 03h Narrow re-check: the read before Release, and 03f's findings

**Verdict: pass.** Every sentence in the five files about the page reading the hold again before Release is now bounded
to "only when the page showed an open request for that hold". Nothing is left that changes Release for a hold with no
request shown, or while the feature is off and no request is open. DEP-7 has its original wording, the new test is named
where it must be and would fail on both wrong behaviours, answer 16 reads the same in three places, and 03f's findings
are closed or stand with a reason I accept. The fix changed nothing it had no answer for. The copies can be installed.

There is no blocking finding. Four notes follow, none of which needs a fix task before the install.

I formed this verdict before reading `tasks/03g-fix-release-read/RESULT.md` (see `PROGRESS.md`). Reading it afterwards
changed nothing: its four points for the orchestrator are my notes 1 to 3 and the remark under step 5.

Paths: `REQ` = `tasks/03c-owner-answers/requirements.new.md`, `DES` = `tasks/03c-owner-answers/design.new.md`,
`UX` = `tasks/02-ux-design/UX.md`, `AMD` = `tasks/03c-owner-answers/PLAN-amendments.md`,
`ROWS` = `tasks/03c-owner-answers/decisions-rows.md`, `ANS` = `tasks/OWNER-ANSWERS-UX.md`, all under
`.orchestrator/deployment-requests/`.

## Notes (not blocking)

1. **Card 17b states the bound for a user without the feature without its one exception.** AMD:129-130: "With no open
   request shown, Release is sent at once ... so also for a user without the feature." DES:519, UX:773-775 and ROWS D143
   all add "unless one made earlier is still open". The card cites `UX.md` 8.2, which governs, and the page appears
   unable to tell the two users apart on Setups (the row carries `automation` either way, DES:392-406), so a builder
   who follows the card builds the right thing. The test `DEP-19 release goes by the hold as read again` (DES:620,
   AMD:133) names no case for that user. A clause in the card and one case in the test would close it; it can be done
   when the amendments are merged into `PLAN.md`.
2. **The limit is recorded in D143 only.** "A request made in another tab since the page loaded is therefore not
   noticed when the page showed none" (ROWS:6). Neither DES:519 nor UX 8.2 says it, and DEP-19 (REQ:243) reads as
   absolute. Card 20 sends its verifier to D143 (AMD:147), so this is enough; see step 9 for my judgement of the limit.
3. **The "What it changes" cell of row 15 in `ANS` is wider than the documents.** ANS:45 says "every hold of a user
   without the feature, releases exactly as today"; the documents follow the Answer cell of the same row. This is the
   orchestrator's file, not one of the five. See step 9.
4. **Two older general sentences do not carry the exception either:** DES:510 ("every row for a user the feature is not
   available to, is exactly as today") and DES:567 ("Nothing changes for a user without the feature"). Neither was
   touched by the fix; 03f read both and passed them, and DES:382 (D2) and UX:219 state the exception. No action asked.

## Step 1: every sentence about reading the hold again, or asking before Release

"Bounded" means: the sentence itself, or the sentence it points to by name, limits the read to a hold for which the page
showed an open request. "Ask only" means the sentence is about the question of answer 2 and speaks of no read; the
question needs a deploy that is due or in progress, so it cannot occur on a hold with no request.

| File:line | Sentence (short) | Result |
| --- | --- | --- |
| REQ:243 | DEP-19: Release first asks while a deploy is starting (overdue included) or in progress; in every other state it does not ask | ask only; no read is mentioned anywhere in REQ |
| REQ:380, 382 | Revisions rows for DEP-19 | ask only |
| DES:44 | U2: asks first while a deploy is starting or in progress, in no other state | ask only |
| DES:58 | U11: asks when overdue too | ask only |
| DES:60 | U13: "reads the hold again before it releases, where U15 says" | bounded (by U15) |
| DES:67 | U15: reads again "only when it showed an open request for that hold"; every other release at once, as today | bounded |
| DES:164 | A6: the page asks first while a deploy is starting or in progress | ask only |
| DES:408 | D3: `open_request` tells My usage when Release must ask first | ask only; the field exists only with an open request |
| DES:511 | H: My usage's Release has the same question, from `open_request` | ask only |
| DES:519 | H, Release: "When the page showed an open request for the hold, it reads the hold again first"; what follows from the read; "When the page showed no open request, Release is sent at once, exactly as today, with no read before it and no new message"; so for a user without the feature, "unless one made earlier is still open" | bounded, all sentences |
| DES:587 | Changes by area: "the question before Release, with the read before it where an open request is shown" | bounded |
| DES:620 | Tests: `release asks first only while...`; `release goes by the hold as read again` "(an open request is shown: ...)"; `release with no request shown reads nothing first` | bounded |
| UX:24, 38 | Answers 2a, 11a in the change tables | ask only |
| UX:40 | 13b: "reads the hold again before it releases, where answer 15b says" | bounded (by 15b) |
| UX:47 | 15b: reads again only when the page showed an open request; every other release as today | bounded |
| UX:770-771 | 8.2: asks first in one state; in every other state one click, as today | ask only |
| UX:773-775 | 8.2: "With no open request shown, Release is exactly as today"; every hold of a user without the feature, "unless one made earlier is still open (2.5)" | bounded |
| UX:777-780 | 8.2: "When the page showed an open request for the hold, Release reads the hold again first" | bounded |
| UX:782-788 | 8.2: the table of what the read's answer leads to (question, release, "Releasing", two error banners) | bounded: it is the table of "that answer" |
| UX:790-791 | 8.2: "After such a read the list shows what was read"; no further read after "Release" in the dialog | bounded |
| UX:841-842 | 8.3: My usage as today apart from the Transfer sentence and "the question before Release (8.2)" | ask only, by reference |
| UX:1295 | 12.3: focus starts on "Keep it" in the Release question | ask only |
| UX:1359, 1401 | Traceability and Departures: the question in one state | ask only |
| UX:1420, 1432 | Section 17, answers 2 and 11 | ask only |
| UX:1434 | Section 17, answer 13: "(bounded by 15)" | bounded |
| UX:1439 | Section 17, answer 15 | bounded |
| AMD:126-130 | Card 17b: "Only when the page showed an open request for that hold does pressing Release first read the page's list again"; with none shown, at once, as today | bounded (note 1 on its last clause) |
| AMD:132-135 | Card 17b's tests, the new one included | bounded |
| AMD:143 | Card 19: in the scenario Release asks while a deploy is in progress | ask only |
| AMD:147-149 | Card 20: "Make Release read first on every hold" as a deliberate break that must turn the new test red | not a rule; it tests the bound |
| ROWS:1 | D138 (2): asks first while a deploy is starting or in progress, in no other state | ask only |
| ROWS:3 | D140 (1): "only when it showed an open request for that hold does it read the hold again before it releases, and every other release is as today" | bounded |
| ROWS:4 | D141 (4): reads again before it releases; "D143 says for which holds" | bounded (by D143) |
| ROWS:6 | D143 (1): only when it showed an open request; every other release as in `v1.9.0`, no read, no new message | bounded |

**Not bounded: none.**

- **A hold with no request shown:** no sentence allows a read. DES:519, UX:773 and ROWS:6 each say "no read before it".
- **The feature off, or a user without it, and no request open:** `/setups` and `/me/holds` then carry no new field
  (DES:382), so the page shows no request and the release is sent as today
  (`ui/src/pages/setups/index.tsx:208-222`, `ui/src/pages/usage/index.tsx:126-141`: the release call, then the list).
- **A user without the feature whose earlier request is still open:** the read applies, and all three say so in the
  same words (DES:519, UX:775, ROWS:6). This is the case of step 9.
- **DEP-24 and DEP-1:** nothing now contradicts them. DEP-24 (REQ:306) speaks of the state after an upgrade, where no
  request exists. DEP-1's "exactly as today" side (REQ:90-91) holds wherever no request is open; its last bullet
  (REQ:95) is what lets an open request, and so the question and the read, outlast the setting.
- **DEP-7** (REQ:149): a hold with no request goes through no read.

## Step 2: DEP-7

REQ:146-150 is not in the diff against the original, so its wording is the original's, with the one exception (the
badge) it always had. The "Revisions" row for DEP-7 (REQ:363) is the original's too. No second exception exists in
either place, and no round-one answer changed DEP-7 (answer 3 says "DEP-7 stays as written"). The requirements copy is
byte for byte what 03f saw.

## Step 3: the new test

`DEP-19 release with no request shown reads nothing first` is in the Tests table (DES:620: "both pages: while the
feature is off, and for a user with the feature on a hold with no open request; the release is the only call before the
list is loaded again, as today"), in card 17b (AMD:134-135) and, as a deliberate break, in card 20 (AMD:148-149).

- A page that reads on every Release sends a read before the release in both cases: the assertion "the release is the
  only call before the list is loaded again" fails.
- A page that reads while the feature is off fails the first case.
- A user in testing who is not a tester gets what off gives (DEP-27), so the first case stands for them.
- 03f asked for the case in card 15's check; it is in card 20 instead. Correct: card 15 runs before any page exists.
- The card's wording leaves out the clause "the release is the only call ..."; the test name carries it. No finding.

## Step 4: answer 16

The same in all three: the row table (DES:488, R6: failed, any setup state, any hold state, "the status"; DES:492:
"R6 stays until the next request, also when the holder has since deployed the setup by hand: the row then reads
'Deployed' above 'Deploy failed', its time and the reason"), `UX.md` 2.2 (UX:131, R6; UX:153-154: "Deployed", under it
"Deploy failed · 2 h ago" and the reason), and DEP-14 (REQ:205-206: the only exception is a confirmed success). The
badge and the buttons agree as well (DES:501-502, UX:142-145: "Deployed"; Undeploy, Transfer, Release).

## Step 5: 03f's six wording findings

| # | State | Evidence |
| --- | --- | --- |
| 2 Two lines the design's table lacked | closed | DES:486 ("Was due ..." for a request with a set time) and DES:489 ("Checking the setup" without a message and without the release line) now match UX:129, 132; UX:155 says why it stays after a poll that disagreed; the stale "· checking" departure row is gone from UX section 16 |
| 3 "the Releasing badge only" | closed | UX:146: "Buttons on a hold pending release: none; the 'Releasing' badge stands in their place" |
| 4 Pending release found by the read | closed | DES:519 and UX:786 both: nothing is sent, the row shows "Releasing" |
| 5 "Lists every account" | closed | DES:700: "every enabled account" |
| 6 D140 (4) | closed | ROWS:3: "in `automation.request`" |
| 7 (i) "Pressing it again masks the value" (REQ:129) | stands, accepted | it describes how a "Show" button works and narrows what is shown; 03f did not put it to the owner |
| 7 (ii) `created_at` is the time of storing | stands, now recorded | D144 |
| 7 (iii) a call row for every attempt | closed as a decision | D144 |

Remark: other rows of UX section 16 (UX:1395-1402) still list as departures things the design copy now says (the two
status lines, R2, the question before Release, the "Show" button). Each names the answer that settled it, so they read
as the record of where the design changed, not as a contradiction. No action asked.

## Step 6: hunks

- **Requirements copy:** 5 hunks (REQ:129, 206, 243, 355, 378-382), identical to the diff 03f sorted. All trace to
  answers 2, 6, 7, 10, 11, 12.
- **Design copy:** 48 hunks. 47 are those 03f sorted (its kept diff has 47; it reported 45), and the fix changed text
  in nine places, which I read one by one: DES:60 (answers 13, 15), DES:63-69 (15, 16), DES:486 and 489 (answers 1 and
  10: the design's one table takes the wording of the row the owner approved), DES:492 (16), DES:519 (13, 15),
  DES:587 (15), DES:620 (15), DES:700 (answer 8, enabled accounts only; the one new hunk).
- **Hunks that trace to no answer: none.**
- How I know what the fix changed: 03f's kept diff applied to the original gives the design copy as 03f saw it, and it
  is byte for byte the fix task's backup. The same backups show 9 changed places in `UX.md` and 6 in the cards; all are
  answers 15 and 16, 03f's findings 2 to 4, or the count of rounds.

## Step 7: the decision rows (D138 to D144)

- **D138** (answers 1 to 9) and **D142** are unchanged since 03f passed them. **D141** matches answers 10 to 14; its
  item (4) now points to D143. **D143** matches answers 15 and 16, and records the limit.
- **D144**, "a call row for every submit attempt": it says what card 08 (AMD:50-51: a row for every attempt that drew
  an id, whatever its outcome) and card 10 (AMD:64-65: every submit attempt, a change included; `CreatedAt` set when the
  request is stored) say. Its heading says "every submit attempt" and its body "each attempt that drew a request id";
  the body is the exact one (DES:283: the id is drawn before the call).
- **D139** opens with "REVIEW.".
- **D140** lists the spec-source edits for D138, D141 and D143; item (1) has the read bounded; item (4) is corrected.
  Its item (6), "in both rounds", is right: the third round reworded no requirement.
- **Format:** seven rows, five columns each, ending "owner" or "agent", as `docs/decisions.md:7` has them;
  `docs/decisions.md` ends at D137.

## Step 8: wording rules

The banned word for the integration service occurs in none of the five files nor in `ANS` (case-insensitive search).
One brand name known from local notes occurs in none of them. I can only search for names I know of.

## Step 9: the user who lost the feature while a request was open, and the limit

**The case.** Such a user is still shown the request until it ends (REQ:95; DES:382, 406; UX:219). So the page showed
an open request, and Release reads first; when a deploy is due or in progress, it asks.

- **Is that what answer 15 gives?** Yes, by its Answer cell: "Only when the page showed an open request for that hold"
  (ANS:45). The "What it changes" cell of the same row says more widely "every hold of a user without the feature,
  releases exactly as today", and 03f's question told the owner that people without the feature were not part of it.
  The two cells disagree for this one user. The documents follow the Answer cell.
- **Is it consistent with the requirements copy?** Yes. DEP-19 (REQ:243) makes the question depend on the deploy, not
  on the feature, so this user is asked in any case (answer 2); the read only makes that question go by the present
  state (answer 13). DEP-1 lets the open request run on (REQ:95). DEP-24 speaks of the state after an upgrade.
- **Do the design copy and `UX.md` say the same?** Yes: DES:519 and UX:775, and ROWS:6. Card 17b does not (note 1).
- **Settled or a question?** Settled by the answers, in my judgement: answer 15 narrowed the read and widened nothing,
  and the other reading would leave this user with a question that goes by what the page last loaded, which answer 13
  ruled out. Because the owner was told something wider, I would tell the owner in one line; it blocks nothing. If the
  orchestrator prefers to ask, the question is under "For the owner".

**The limit (D143).** A deploy started in another tab is not noticed when the page showed no request, so Release does
not ask. Acceptable, and correctly recorded:

- It is the stated cost of the option the owner chose: 03f's option (a) was described as the one that "also catches a
  request made in another tab", and the owner took (b).
- The window is short: the pages refresh every 60 seconds (REQ:72), after which the request is shown and the read
  applies. Within it, the person pressing Release is the one who made the request.
- What then happens is what a release does to an open request in any case (REQ:251).
- DEP-19 is worded without this exception. I agree with leaving it so: verifier 20 judges DEP-19 by what the page
  showed, and D143 says why. One clause in DES:519 or UX 8.2 would save that verifier a search (note 2).

## For the owner (optional, not blocking)

1. **Someone whose access to the feature was taken away while their deploy request was still open** still sees that
   request, so Release checks first and asks, as for anyone with an open request. (a) Keep it so: it is what the three
   documents say and what "only when the page showed an open request" gives. (b) Never check first for them: Release
   then asks from what the page last loaded, and the documents change in four places. I recommend (a).

## Could not verify

- No test, build or server was run (the brief forbids it). The new test is a name and a description; no page code for
  the read exists yet, so "would fail" is from the test's stated assertion.
- That the page cannot tell, on Setups, a user who lost the feature from one who has it is inferred from DES:392-406;
  no response of the new field exists to look at.
- The 47 hunks of the design copy that the fix did not touch were not sorted again; I rely on 03f's table for them,
  having confirmed they are byte for byte unchanged.
- `PLAN.md`, `DECISIONS.md` and the originals under `docs/design/` were not checked beyond the diff.
- Customer names: only names I know of.

## Files changed, commands

Written: `tasks/03h-recheck-release-read/PROGRESS.md`, `tasks/03h-recheck-release-read/RESULT.md`. Scratch, outside the
repo: `/private/tmp/claude-501/s/289471984867/scratchpad/03h/` (`req.diff`, `design.diff`, `design.at03f.md`,
`design.fix.diff`). Commands: `grep`, `sed`, `diff`, `cmp`, `wc`, `ls`, and `patch -o` writing only to the scratch
folder. No build, test, server or git write. Nothing outside the task folder and the scratch folder was written.

## Confidence and gaps

- High: the list of step 1 (two search passes with different words, then each place read in context); DEP-7; what the
  fix changed, which is known exactly from the backups; steps 4, 5 and 7.
- Medium: that step 9's case is settled and not a question. It is a judgement between two cells of one row of the
  answers table; I give the reasons and the question, should the orchestrator want to put it.
- Medium: line numbers in ranges may be off by a line.
- Inference, marked as such above: what a builder makes of card 17b, and what the page can tell from the response.
