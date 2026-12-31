# 03d Verdict on the owner's nine answers in the copies and in UX.md

**Verdict: fail, narrowly.** Every one of the nine answers is carried into the requirements copy, the design
copy, `UX.md` and the card amendments, no hunk of either copy traces to no answer, every new field can be
served from migration `0012` as built, and the route count per task is unchanged. The fail is on one subject
only: **what the holder's Setups row shows after a reported success that the poll does not bear out, or no
longer bears out.** There the requirements copy, the design copy and `UX.md` say three different things
(findings 1 to 3). Finding 1 needs the owner before a fix task can close it; 2 and 3 are edits to `UX.md` 2.2.

The requirements copy has no finding of its own; it can be installed as it is once the owner has confirmed the
two readings in "Questions for the owner" (2 and 3), which all three documents share.

Paths below: `REQ` = `tasks/03c-owner-answers/requirements.new.md`, `DES` = `tasks/03c-owner-answers/design.new.md`,
`UX` = `tasks/02-ux-design/UX.md`, `AMD` = `tasks/03c-owner-answers/PLAN-amendments.md`, all under
`.orchestrator/deployment-requests/`.

## Findings

### Blocking (a fix task must close these)

1. **A success the poll contradicts, and a confirmed success later changed by hand, are one and the same
   response, and the three documents treat it three ways.**
   - REQ:205-206 and REQ:379 (DEP-14 as reworded): the row shows phase, message and last update until a
     successful poll has confirmed the success; "from then on" nothing.
   - DES:472: "confirmed" is worked out from the present state (after a deploy: reads deployed and
     `can_undeploy`), and "also when a later poll contradicts the success, the row keeps the status". So after a
     deploy was confirmed and the holder undeploys by hand, "Deployed by automation · 3 d ago" comes back under
     an "Acquired" badge. That fails DEP-14's third criterion as reworded. This is a failure against a
     requirement, not only a gap (brief 10b): the sequence is ordinary, and the design copy's rule cannot avoid it.
   - UX:127 lets R6 and R11 apply only while "the response allows neither action", and the table (UX:104-119)
     has no row for a succeeded deploy whose setup is not reported, or a succeeded undeploy without release
     whose setup still is. By elimination the row shows nothing, which fails DEP-14's second criterion for a
     success that was never confirmed, and contradicts `UX.md`'s own rule at UX:125.
   - Nothing in `0012` records that a success was once confirmed, and the two cases give the same
     `/setups` response, so neither document can meet both criteria as written. The owner must choose
     (question 1); then DES H and UX 2.2 take the same rule, and DEP-14 is worded to match if the choice is not
     the literal one.
2. **R12.** UX:115 shows only "Releases when the setup is gone" after an undeploy with release has succeeded
   and a later poll still reports the setup. DES:468 shows "the status, and 'Releases when the setup is gone'".
   That success is not confirmed, so DEP-14 (REQ:205) supports the design copy. `UX.md` allows two status
   lines (UX:100); this state needs phase with time, message, and the release line.
3. **A hold pending release.** By UX:127 a succeeded request on a hold that is pending release stays in R6 or
   R11 for good, because neither action is ever allowed there; a confirmed success would read "Deployed by
   automation" until the hold ends. DES:472 goes by the deployed state alone for that hold. DEP-14 supports the
   design copy once a poll has confirmed. (The design copy's rule has a small edge of its own: a deploy that
   succeeds on a hold already pending release, whose setup already reads deployed, counts as confirmed before
   any poll has followed. Settle it with finding 1.)

### Not blocking (close in the same fix task, or accept)

4. **A request an admin ended, when the setup's state is the other one.** UX:119 (R16) shows "Deploy cancelled
   by an admin" whatever the deployed state; DES:462 and DES:467 show it only on a setup that is not deployed
   (and the undeploy line only on a deployed one). No requirement decides it; the two should say the same.
5. **Leftover in the design copy.** DES:508 (Departures, screen 12) still says the page "lists every account
   that holds both scopes"; DES:443 now says only enabled accounts count.
6. **Answer 9 is not carried to the sentence about 90 days.** DES:406 still has "the admin page says its counts
   and 'last result' cover 90 days", one line above DES:407, which says a count can include an older request.
   UX:876 and UX:959 keep "Results and calls are kept for 90 days." Both authors reported this. Answer 9 said
   "no screen changes", so this may stand; the design copy should then not call the sentence exact.
7. **Two new rules have no named test.** `end_reason` in `automation.request` of `/setups`, and the row line
   it feeds (R16), appear in no test name of DES:562-597 or of AMD (card 14, AMD:57-66, builds the field;
   card 15 only checks it absent while off). `created_at` and `due_at` of the read of one request are covered
   only by an extension of `TestDEP11_OneOpenRequestPerHold` in AMD:40-42, which the design copy's Tests table
   does not mention.
8. **Two card amendments come from task 04's notes, not from an answer** (AMD:24-25, AMD:38-39: a call row for
   every attempt that drew an id; `CreatedAt` set when the request is stored). 03c's brief asked for them, and
   they change neither document. The second says more than the design copy does (DES:407 only says "latest" is
   by `created_at`, then `id`). Step 5 of my brief asked that the cards ask for nothing the design copy does not
   say; this is the one place they do.
9. **D138 says answer 1 "amends D104 and D105".** The owner's table names D104 only. The wider columns do
   change D105's stated widths (DES:474 says so too), so the row is accurate, but it is wider than the answer's
   own words.

## The nine answers

"Carried" means the answer is the rule there and I found no place still saying the old thing, except as noted.

| # | Requirements copy | Design copy | UX.md | Cards (AMD) |
| --- | --- | --- | --- | --- |
| 1 Setups row | not touched, none needed | carried: 43, 473-475, 497-498, tests 581 | carried: 2.2 to 2.4 (98-180), 16 (1352-1353) | carried: 17 (80-88) |
| 2 Release asks first | carried: DEP-19 243, Revisions 380 | carried: 44, 146, 388, 478, 486, 553, tests 586 | carried: 8.2 (739-764), 12.3 (1247), 14 (1311) | carried: 17b (89-96), 19 (100-102) |
| 3 My usage badge | not touched (DEP-7 kept, as the answer says) | carried: 45, 388, 476, 478, 518, 533, 551, 553, tests 574, 634 | carried: 8.3 (782-801), 15 (1334) | carried: 14 (57-66), 15 (68-70), 17b |
| 4 Admin's reason | not touched | carried: 46, 123, 386, 441, 448, 462, 467, 475, 489, 519-521, tests 579, 583 | carried: 6.1 (555-557), 9.5 (908-909, 927), R16 (119, 129) | carried: 10 (35-43), 14, 15, 16, 17, 17b; see finding 7 |
| 5 Secret never required | not touched (DEP-5's blank rule kept) | carried: 47, 193, 216, 489, tests 572 | carried: 10.3 (1078-1079), 15 (1326); no message for it in 3.6 | carried: 07 (10-18), 12 (44-46), 16 |
| 6 Nothing after a confirmed success | carried: DEP-14 206, Revisions 379 | carried: 48, 458-472, tests 581; **finding 1** | carried: 2.2 (109-116, 125-126); **findings 1 to 3** | carried: 17 (80-88), 19 (100-102) |
| 7 "Show" button | carried: DEP-5 129, Revisions 378 | carried: 49, 427, 482, 499, tests 572 | carried: 3.3 (257, 267-278), 3.9 | carried: 16 (72-78), 12 |
| 8 Fields and the revision check | not touched | carried: 50, 170, 199-200, 239, 282, 352, 386, 398, 406, 441-448, 489, 514-521, tests 569, 579, 583, 594-596 | carried: 15 (1320-1338), 10.2 (1044-1059), 9.4, 9.5, 10.6 | carried: 07, 08, 09, 10, 14, 16, 18 |
| 9 The prune | not touched | carried: 51, 145, 164, 407, 541, tests 586, 610, 641; finding 6 | carried: 17 (1379), no screen; finding 6 | carried: 13 (48-55), 20, 22 |

Leftovers searched for in both copies: "one action", "one click", "masked", "required" beside "secret", "90
days", "prune", "Deployment failed", "· checking", "only way", D104, D105, "My usage". The only stale lines are
those of findings 5 and 6.

## Hunks that trace to no answer

**None, in either copy.**

- Requirements copy: 5 hunks. REQ:129 (answer 7), REQ:206 (answer 6), REQ:243 (answer 2), REQ:355 (one sentence
  pointing at the new rows), REQ:378-380 (the three "Revisions" rows, each with the old and the new wording and
  "owner, 2026-12-29, UX checkpoint"). No other requirement was touched, and I found none that now contradicts
  the three. DEP-2's "whether it is required" for any field is narrowed for secrets by the design only; the
  answer said DEP-5 stays as written, so that is as the owner chose.
- Design copy: 45 hunks, all sorted. The U1 to U9 table (all nine); A4 (4); A6 (9, 2); A7 (9); B1 and B2 (5, 8);
  C1 `HTTPStatus` and the "not delivered" row (8); D1 tester messages (8); D3 (3, 4); E (8, 9); F (7); G (4, 8);
  H rows and bullets (1, 3, 4, 6), dialogs (2, 7), admin (4, 5, 8); Departures (1, 7); Compatibility (3, 4, 8);
  Changes by area (2, 3, 9); Tests (every answer but 1's widths); Documentation (9); Open points (3, 9).
- Three places go **past the letter** of an answer while tracing to it; they are questions 2 and 3 below, and
  "Pressing it again masks the value" in DEP-5 (REQ:129), where answer 7 says only "masked until it is pressed".
  The last is how any such button works and I do not put it to the owner.
- Outside the copies: the two task-04 notes in the card amendments (finding 8).

## Brief steps 3 to 7, in short

- **Step 3, the reworded requirements.** DEP-5 and DEP-19 say what the owner chose plus the one stretch each
  (question 2; the toggle). DEP-14 says it plus undeploys (question 3). Each criterion is testable from a page
  test with a mocked response; DEP-19's is testable only as "from the phase the page last loaded" (question 4).
  The "Revisions" table gives old and new for all three; its DEP-19 row is shorter than the criterion (it does
  not repeat "overdue included"), as the older rows also summarise.
- **Step 4, the fields.** In routes `v1.9.0` has: `automation_available` (`/me/holds`) and `end_reason` in
  `automation.request` (`/setups`); both optional and absent while off (DES:518-519, DES:386-388). In new routes:
  `created_at`, `due_at`, `end_reason`, `end_note` (read of one request); testers' `name` and `email`; the form's
  `revision`; `http_status`; the request list's holder name, `due_at`, `updated_at`, `end_reason`, `end_note`.
  Author's point (d) is right: the admin routes' fields are present while off, because DEP-1 makes those routes
  always answer; no recorded `v1.9.0` response can change, since those routes do not exist there. All can be
  served from `0012` with no new column: `deployment_requests` has `created_at`, `due_at`, `updated_at`,
  `end_reason`, `end_note`, `ended_by` (`internal/store/migrations/0012_deployment_requests.sql:34-59`);
  `deployment_form.revision` (line 12); `users.name` and `users.email` exist; `http_status` is not stored and
  comes from the live call, with "HTTP 502" in `deployment_calls.message` (line 72). **The one thing `0012`
  cannot serve is not a field: "this success was once confirmed"** (finding 1).
- **Step 5, tests and cards.** Each new test name of DES:569-596 is in a card amendment and the reverse, except
  as finding 7 says. Route counts: AMD:5-6 gives 61, 63, 64, 68, 72, 74, 75, the same as `PLAN.md:72`. No error
  code is added: the save's refusal reuses `form_changed`, one of the eight (DES:452). `UX.md` 15 asks for "a code
  of its own" (UX:1327); the designer's result accepts `form_changed`.
- **Step 6, the decision rows.** D138 matches the nine answers (see finding 9). D139 matches
  `DECISIONS.md:151-159` and the file (`internal/store/migrate0009_test.go:274-275, 437-438` read `+4`), and
  opens with "REVIEW." as D125 and D129 to D134 do. D140 lists six groups of spec-source edits in D136's
  manner. All three rows have the five columns of `docs/decisions.md`, with "owner" or "agent" last.
- **Step 7, UX.md.** Each answer is the specification; I found no alternative branch, no "awaits the owner"
  and no default left (UX:16, UX:1367-1379). Section 15 (UX:1324-1336) agrees with DES:441-448 and DES:386-388
  field by field: 11 lines, 11 matches. The banned word for the integration service does not occur in `UX.md`,
  either copy, the rows or the amendments; nor do the sample form's names outside the requirements copy.
  Section 16 lists as "departures from design H" several things the design copy now says itself; after the
  install they are no longer departures. Not a fault of the answers.

## Questions for the owner

1. **The row after a success the poll does not bear out (finding 1).** After automation reports a success the
   row shows it until a poll agrees. If the poll never agrees, or the setup is later changed by hand, the page
   cannot tell the two apart. (a) The line goes as soon as any poll has followed the success, whatever it found
   (simplest; `UX.md`'s rule). (b) The line stays whenever the setup's state does not match the success (the
   design copy's rule; an old "Deployed by automation" can come back after an undeploy by hand). (c) Store when
   a success was confirmed, one more column in migration `0012`, which is not released yet, and follow DEP-14 to
   the letter.
2. **Release when a deploy is overdue.** The answer said "starting or in progress". REQ:243, DES:486 and UX:741
   all make Release ask when the deploy is overdue too (the two agree; overdue is the same phase, `due`). Read
   literally, an overdue deploy would be released in one click. (a) Ask when overdue too. (b) Only Starting and
   In progress.
3. **Answer 6 for undeploys.** The answer named the "Deployed" badge. REQ:206, DES:472 and UX:116 (R13) also
   clear the row after a confirmed undeploy (they agree). Read literally, "Undeployed by automation" and its
   message would stay under "Acquired" until the next request. (a) Clear it for undeploys too. (b) Deploys only.
4. **The question before Release goes by what the page last loaded.** UX:742 says so; DES:486 and DES:388 say
   the question is the page's and the route is unchanged (they agree). A deploy that became due in the last 60
   seconds or so is released without the question, which DEP-19 as worded does not allow for. (a) Accept, and
   say so in DEP-19. (b) The page reads the hold again before it releases. (c) The server refuses a release
   during a deploy unless the page says the holder confirmed (changes the release route).
5. **A holder who no longer has the feature cannot see why an admin ended their request** (brief 10c; DES:123).
   DEP-1 and DEP-27 hide ended requests from them, and neither was reworded, so I judge this acceptable as
   designed, not a failure. Say if the reason should be shown to them anyway, which would change DEP-1.

## What the authors reported, checked (brief 10)

- (a) The three row cases are findings 2, the contradicted success in finding 1, and finding 3. I found a
  fourth, finding 4. DEP-14 supports the design copy in 2 and 3 and, for a success never confirmed, in 1.
- (b) Finding 1: a failure against DEP-14's third criterion, which only the owner can resolve.
- (c) Question 5: acceptable as designed.
- (d) Confirmed (step 4).

## Could not verify

- `UX.md` before 02c is not kept, so "only fields marked needed were approved" is checked against section 7 of
  `tasks/03-ux-review/UX-REVIEW.md` (lines 382-400), not against the marks `UX.md` once had. By that table the
  design copy adds what was needed and leaves out what was not (the release option in the admin list, `field`
  on tester refusals, `due_at` and `created_at` in `/setups`).
- No test was run (the brief forbids it). That `TestDeploymentCallsAndPrune` passes unedited after the prune
  change (AMD:51-52), and that the compare-and-save of the form needs no store change (AMD:14-15), appear to
  hold from reading `internal/store/deployments.go:74-83, 537-547` and the test; neither is proven.
- No column width was seen in a browser; the test names are proposals, no such test exists yet.
- Customer names: I searched for the sample form's names and for one brand name known from local notes and
  found none. I cannot know every name that would count.
- The sample-screen canvas was not opened.

## Files changed, commands

Written: `tasks/03d-verify-answers/PROGRESS.md`, `tasks/03d-verify-answers/RESULT.md`. Scratch:
`/private/tmp/claude-501/s/289471984867/scratchpad/design.diff`. Commands: `diff` of each copy against its
original (5 and 45 hunks), `grep`, `sed`, `awk`, `wc` on the documents and on three source files. No build,
test, server or git write. I read 03c's `RESULT.md` and `RESULT-02c.md` only after the verdict was written to
`PROGRESS.md`.

## Confidence and gaps

- High: the hunk sorting, the nine-answer table, the field-by-field comparison with `0012`, the route counts,
  the decision rows.
- Medium: line numbers in the table are from one read of each file and may be off by a line or two where a
  range is given.
- Finding 1's claim that the two cases give the same response is inference from DES:386 (the fields of
  `automation.request`) and A2 (DES:102); no code for `/setups` exists yet to check it against.
