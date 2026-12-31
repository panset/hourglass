# 03g Closing the findings of 03f: result

Status: **done**. The blocking finding and five of the six wording findings are closed. Of finding 7, two clauses stand as
03f accepted them and the third has its decision row.

## Findings of 03f
`DES`, `ROWS` and `AMD` are `design.new.md`, `decisions-rows.md` and `PLAN-amendments.md` in `03c-owner-answers/`; `UX` is
`02-ux-design/UX.md`.

| # | State | Where |
| --- | --- | --- |
| 1 The read before Release has no bound | closed | DES 60 (U13), 67 (U15), 519 (H), 587; UX 8.2 (773-790), 40, 47, 1434; AMD card 17b (127-130); ROWS D140 (1), D141 (4), D143 |
| 1 No test would catch it | closed | `DEP-19 release with no request shown reads nothing first`: DES 620, card 17b (134); card 20 breaks it on purpose |
| 2 Two lines the design's table lacked | closed | DES 486 ("Was due") and 489 ("Checking the setup"); the stale "· checking" departure is removed from UX section 16 |
| 3 "badge only" can be misread | closed | UX 146: "Buttons on a hold pending release: none" |
| 4 Pending release found by the read | closed | DES 519 now says what UX 786 says: nothing is sent, and the row shows "Releasing" |
| 5 Leftover "every account" | closed | DES 700 |
| 6 D140 (4) | closed | "in `automation.request`" |
| 7 (i) "Pressing it again masks the value" | stands | 03f did not ask for a change; it is how the button works |
| 7 (ii) `created_at` is the time of storing | stands, now recorded | DES E; D144 |
| 7 (iii) A call row for every attempt | closed as a decision | D144 |

## The owner's answers
- **15 (b):** with no open request shown, Release is sent at once with no read before it, exactly as today. With one shown,
  whatever its action and phase, the page reads first.
- **DEP-7** has its original wording. The requirements copy never had a second exception, so it is unchanged by this task.
- **16 (a):** DEP-14 is unchanged. DES 68 and 492 and UX 153 say what the row reads: "Deployed", under it "Deploy failed",
  its time and the reason, until the next request.

## For the orchestrator
1. **One edge of answer 15.** A user who lost the feature while a request was open is still shown that request until it ends
   (DEP-1). Row 15 says both "only when the page showed an open request" and "every hold of a user without the feature ...
   exactly as today". For that one user I followed the first: the page showed an open request, so it reads first. Every
   other user without the feature is shown none.
2. **What answer 15 leaves open.** If a deploy was started in another tab and the page has not refreshed, it shows no request
   and Release does not ask, although DEP-19 has no exception for that. D143 says so. Verifier 20 should judge DEP-19 by what
   the page showed.
3. **The test is in card 17b, not in card 15** as 03f suggested: 15 runs before the UI tasks. Card 20 has the deliberate break.
4. Other rows of UX section 16 also list as departures things the design copy now says. I removed only the one 03f named.

## Files changed
`03c-owner-answers/{design.new.md,decisions-rows.md,PLAN-amendments.md}`, `02-ux-design/UX.md`,
`03g-fix-release-read/{PROGRESS.md,RESULT.md}`. `requirements.new.md` is byte for byte as 03f saw it. Nothing in `docs/`, no Go
file, no build, test, server or git write. The files as they were before this task are in
`/private/tmp/claude-501/s/289471984867/scratchpad/03g/bak/`.

## Confidence and gaps
- Checked: a search for every sentence about the read in all five files; every internal link in the design copy; five columns in
  each decision row.
- Not run: the new test is a proposal, like the others; no page code exists yet.
