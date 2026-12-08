# Manager roles: senior UX review of `tasks/03-ux-design/UX.md`

Date: 2026-12-07. Reviewer did not write the design. Compared against `docs/ui-notes.md` and the built pages under `ui/src/`.

## 1. Verdict

**Approve with required changes.** The structure is right: one manager page (My team) with a tree and a flat "running out" view, one admin page (Teams), two small form dialogs, and a vocabulary table that is mostly clean. It does not need a rework. But one dead end (nobody can correct or top up team tokens within the month) is a blocker, and several wording and layout problems would make managers misread numbers or get stuck. The required changes are findings F1 to F13 below; F14 onward are polish.

---

## 2. Walkthroughs

### W1. Admin sets up a new organization

Cast: Carla (senior manager), Ana and Ben (managers under Carla), developers under Ana and Ben.

1. **Users page, give the role.** Tick "Manager" on Carla, Save roles; repeat for Ana and Ben (three separate row saves, as today). The success notice links to Teams (§5.1). Fine.
   - *Hesitation:* for Carla (manager only) the admin must also untick Developer if Carla had it. The design says nothing about what happens to Carla's own tokens and any setup she holds when Developer is removed and Manager stays (see F7).
2. **Teams page.** Carla, Ana and Ben all show as roots (managers with no manager), each "No team members yet". The 14 developers are in "Not in a team", first 10 shown.
3. **Build the tree.** Carla → "Add people" → tick Ana and Ben (status "No manager") → "Add 2 people". Ana → "Add people" → search, tick her developers → Add. Same for Ben. About 3 dialogs and 15 ticks for a 15-person org: acceptable.
   - *Hesitation:* the checklist lists every user with a role. A developer already in Ben's team shows "Now in Ben Lead's team" and is selectable; ticking moves them. Only the summary line under the list warns. An admin bulk-ticking from a search could move someone by accident (F15).
4. **Set each manager's monthly amount.** "Set monthly" on each manager row (the label is clipped jargon, F16). First amount is credited now; the live line says so. Good.
   - *Hesitation:* the admin sets Carla 800 and Ana 500 and wonders: does Ana's 500 come out of Carla's 800? The Teams card "Monthly team tokens 1,300 total" implies they are independent, but no screen says so (F11).
   - *Dead end:* the admin types 5000 instead of 500. It is credited immediately; a correction applies only from Dec 1; there is no way to remove the excess this month (F1, blocker).
5. **Move one developer to another manager.** Teams → developer row → "Move" → select "Ben Lead" → Move. Note explains tokens stay and Ana loses sight. Clean, two clicks plus a select.

### W2. Manager with 3 direct reports, Monday morning

1. Signs in, lands on My team (§2.2). Three cards, three rows, all expanded.
2. **Who is about to run out?** The Projected run-out column answers it at a glance; "Running out first" sorts it. Good.
3. **Give one of them 40 tokens.** Row "Assign" → dialog, focus in Amount → type 40 → live line "will have 101.0 tokens left" → "Assign 40 tokens". Toast. Three actions. Good.
4. **Take 20 back from another.** Row "Take back". Under the default setting (value 1), if this manager has not assigned that person anything this month, the button is disabled and the reason is only a tooltip "Nothing to take back from Sam Lee." while the row shows Sam has 230 tokens left. The manager does not know *why* (the explanation of the rule lives in the dialog, which cannot be opened) (F5).
   - When it is enabled, the dialog shows the maximum, the why-line, "Take back all", and the warning if the person holds a setup. Good.
   - *Hesitation:* the reason is optional; the developer will later see "Taken back · Ana Lead" with no why (F10).
5. On My team, the card reads "of 800 this month · 430 assigned · 50 taken back". If this manager also received tokens from Carla this month, the numbers no longer add up (F3).

### W3. Senior manager, 60 people across 3 levels

1. Lands on My team; above 25 members the tree opens at the first level only. The cards give the totals. Good default.
2. **Find the person burning fastest.** There is no sort by burn rate. "Running out first" sorts by run-out date, which mixes "low balance, slow burn" with "high burn". Column headers are not sortable. To find the top burner Carla must Expand all and scan 60 rows of the Burning now column (about 3,600 px) (F4).
3. **Give tokens to someone two levels down.** "Find a person" → type → the row appears with its managers above it → Assign. Good; this is the strongest part of the design.
   - *Hesitation:* Ana (the person's direct manager) later sees "50 assigned" in that developer's details but not that Carla gave them; "From you this month" only shows Ana's own (F14).
4. **How much each sub-manager has left to hand out.** Shown only as a small muted second line "Team 120 left" inside the *Tokens left* column, under the sub-manager's own tokens. With the tree collapsed, level-2 sub-managers are hidden; in the flat view managers are mixed in with 50 developers. There is no way to list sub-managers with their team tokens (F6).

### W4. A person who is both manager and developer

1. Top bar reads `142 tokens · 420 team tokens`. The word "team" separates them; the accessible name reads both. Good; this is clear.
2. On **My usage**, the Tokens left sub-line says "+ 50 assigned" meaning *received*. On **My team**, the card says "430 assigned" meaning *given out*. On the team ledger "Assigned" is a debit; on My usage ledger "Assigned" is a credit. Same word, opposite direction, on the two pages this person uses every day (F2).
3. The person is low on own tokens (or overdrawn) and has 420 team tokens. Setups says "Your balance is zero or below, so you cannot acquire setups." (`pages/setups/index.tsx:48`). Nothing tells them that team tokens cannot be moved to themselves and who can help. They will try to Assign to themselves and find they are not a row (F8).
4. The team tokens ledger type "Taken back by" is a dangling preposition in a Type column (F2).

### W5. Developer who was given tokens, then had some taken back

1. Nothing tells them when it happens; they find out on My usage or when Acquire is disabled (F9).
2. My usage card: "of 300 allowance + 40 granted + 50 assigned − 20 taken back · 12 carried over". Understandable, if long (wraps to 3 lines on a 220 px card; acceptable).
3. Ledger: "Assigned · Ana Lead: release week · +50.00"; "Taken back · Ana Lead · −20.00". Who did it is clear. Why is missing when the reason was left empty (F10).
4. If Carla (two levels up) did the take-back, the developer sees "Carla Senior" while the page says "Your manager is Ana Lead"; they may not know who Carla is to them (F17).
5. Under setting value 2 the developer's allowance itself can be taken, and nothing on their screens says this can happen (F12).

### W6. Manager-only user opens Setups

1. Nav shows My team, Setups (no My usage). Setups shows the table without the action column and an info alert "Managers do not acquire setups…" (§7). Clear, and consistent with the local admin (`pages/setups/index.tsx:310-311`).
2. Top bar still shows "420 team tokens" on this page; the info line is what stops them thinking those tokens buy setups. Adequate.
3. *Hesitation:* the alert says "Managers do not acquire setups", which is false for a manager + developer and reads as a policy about all managers. Prefer "Your role (manager) does not acquire setups…" (F18).
4. *Hesitation:* to see which setups *their team* holds, they must scan the Held by column; My team's Burning now already has this, so it is acceptable. No change needed.

---

## 3. Findings, ranked

### F1. Blocker. No way to correct or top up team tokens within the month
- **Where:** §5.6 Set monthly; §5.1 Grant panel "unchanged"; §11 Q4.
- **As the user experiences it:** (a) Admin mistypes a first amount (5000 for 500): credited immediately, cannot be undone this month. (b) Ana runs out on Nov 10; raising her monthly amount helps only from Dec 1; the admin's Grant is hidden for a manager-only person (`ui/src/pages/admin-users/index.tsx:304` hides it when `balance_tokens` is null), so there is no screen to help her for 20 days. Her whole team is stuck unless Carla happens to have spare team tokens. The existing Grant explicitly supports correcting mistakes with negative amounts (`ui-notes.md` Users, "Negative amounts correct mistakes"); the new kind of token has no equivalent.
- **Change:** bring Q4 into this release. In the Grant panel, for a person with the manager role, add a radio "Add to: ( ) own tokens ( ) team tokens" (no default when both apply; only "team tokens" for manager-only, and show the Grant button for them). Negative amounts allowed as today, capped at team tokens left; reason required as today. Ledger type on the team ledger: "Granted" with "{admin}: {reason}". Also add to the Set monthly dialog, when an amount already exists, a checkbox "Also change this month's team tokens by the difference (+300 now)", default off.

### F2. Should fix. "Assigned" and "Taken back" mean opposite directions on different screens
- **Where:** §1 vocabulary; §3.1 card sub-line; §3.6 ledger; §6.1, §6.2.
- **Problem:** for a manager + developer, "assigned" on My usage is money in and on My team is money out; the ledger Type "Assigned" is + on one ledger and − on the other. "Taken back by" as a Type cell is a broken phrase.
- **Change:** keep the verbs, make direction explicit in every label:
  - My usage card: "+ 50 from managers − 20 taken back by managers". My usage ledger: Type "Assigned to you" / "Taken back"; Detail "Ana Lead: release week".
  - My team card: "of 800 this month · 430 assigned to your team · 50 taken back".
  - Team tokens ledger types: "Monthly team tokens", "Assigned" (detail "to Sam Lee: soak test"), "Taken back" (detail "from Priya N.: rebalancing"), "Received" (detail "from Carla Senior: Q4 push"), "Taken by your manager" (detail "Carla Senior: rebalancing"), "Granted" (F1), "Expired".
  - Team ledger column "Left" → "Balance", matching My usage (`pages/usage/index.tsx:321`).

### F3. Should fix. The Team tokens left card does not add up for a sub-manager
- **Where:** §3.1 item 2, §3.7.
- **Problem:** the sub-line is "of {monthly} · {assigned} · {taken back}". Tokens a senior manager added ("Assigned to you"), took away ("Taken back by") or that the admin credited mid-month are missing, so 500 − 300 ≠ 400 on screen. Managers reconcile numbers; a sum that does not close reads as a bug.
- **Change:** the sub-line lists every non-zero part in a fixed order, from API fields: "of 500 monthly + 200 received − 300 assigned + 50 taken back". Leave out zero parts except "monthly". Ask the API for a received / taken-by-manager / granted total (§10 item 3).

### F4. Should fix. A senior manager cannot find who is burning fastest
- **Where:** §3.2 toolbar and row order.
- **Problem:** the only sorts are the fixed tree and run-out date. Brief walkthrough 3 cannot be done without scanning every row.
- **Change:** replace the two-button switch with three: **By manager**, **Running out first**, **Burning fastest** (flat list by burn per hour descending, then tokens left ascending). Same component, `aria-pressed`. Keep column headers non-sortable (one mechanism), but state the active order in a visually hidden status line: "Sorted by burn rate, highest first. 60 team members."

### F5. Should fix. Disabled "Take back" on most rows, unexplained
- **Where:** §3.2 Disabled actions; §3.4 wireframe; §4.2.
- **Problem:** under the default value 1, Take back is disabled for everyone the manager has not assigned to this month, which at month start is everyone. Up to 60 disabled buttons, reason only in a tooltip that a keyboard user cannot reach on a disabled button, and the rule itself lives only in the dialog. §7 rejects rows of disabled Acquire buttons for this very reason; the same reasoning applies here.
- **Change:** keep Take back enabled on every row of a person in the team. When the API's maximum is 0, the dialog opens in a read-only state: "There is nothing you can take back from Sam Lee now." plus the why-line for the setting (e.g. "You can take back only tokens you assigned this month that they have not spent. You have not assigned Sam Lee any tokens this month."), footer "Close" only. Keep "Assign" disabled only for 0 team tokens.

### F6. Should fix. Sub-managers' team tokens are hard to see
- **Where:** §3.2 Tokens left column ("Team 120 left" second line), V2.
- **Problem:** a senior manager's main budgeting question ("who has left to hand out?") is answered by a muted second line in a column about something else, with a number without its unit, hidden under collapsed nodes.
- **Change:** add a fourth view to the switch from F4, **Managers**: a flat list of every manager in the tree with columns Person (with "via" line), Team tokens left, Monthly team tokens, Assigned this month, Team members, Actions (Assign / Take back defaulting to "team tokens"). In the tree view, keep the second line but write it with its unit: "120 team tokens left".

### F7. Should fix (coverage gap). Removing Developer from a manager + developer
- **Where:** §5.1; RULES.md T1, R2; SPEC.md:201 (guard exists only for removing *all* roles).
- **Problem:** turning a manager + developer into manager-only: what happens to a setup they hold, their own balance and any debt? T1 says manager-only users have no own balance and are not shown one. The design shows no refusal, confirmation or result.
- **Change:** on the Users page, refuse removing Developer (when Admin is not kept) while the person holds a setup: "Carla Senior holds setup-04. Release it or force-release it before removing Developer." When they hold nothing, confirm: title "Remove Developer from Carla Senior?", body "Carla Senior will no longer have tokens of their own. Their 142 tokens left expire now. Their team tokens are not affected." Buttons "Cancel", "Remove Developer". Owner question O4.

### F8. Should fix. A manager + developer cannot use team tokens for themselves, and nothing says so
- **Where:** §2.1, §6.1, §7 (manager + developer case), RULES.md A2 "never to oneself".
- **Change:** (a) My team note, for a manager who also has own tokens: "You cannot assign team tokens to yourself. Your own tokens come from your monthly allowance{, Carla Senior} and admins." (b) On Setups, when the acquire block is `insufficient_tokens` and the person is a manager, append: "Team tokens cannot be used on your own setups; ask {manager name} or an admin."

### F9. Should fix. The developer is not told when tokens are taken back
- **Where:** §6.1, §11 Q11.
- **Problem:** a balance-reducing action by someone else is discovered later, often as a blocked Acquire.
- **Change:** on My usage, an info alert under the title for 7 days after the most recent take-back of the current month: "Ana Lead took back 20 tokens on Nov 18: rebalancing." (no reason: end after the date). One alert, the latest only; API field `last_taken_back`. Keep the hook event (Q11) as well.

### F10. Should fix (challenges RULES.md A3 default). Reason should be required for Take back
- **Where:** §4.2 item 4, §11 Q7.
- **Problem:** taking tokens away from a person is the one action here that reduces someone else's balance; "Taken back · Ana Lead" with no reason invites a support question every time.
- **Change:** Take back: "Reason (required)", hint "Priya N. sees this in their ledger.", error "Enter a reason. Priya N. sees it." Assign: keep optional (agree with Q7 for Assign).

### F11. Should fix. Admin cannot tell that each manager's monthly team tokens are independent
- **Where:** §5.6, §5.2 cards.
- **Change:** in Set monthly, hint second sentence: "They are new tokens each month; they do not come from Carla Senior's team tokens." (only when the manager has a manager). Teams card sub-line: "1,000 this month · 1,300 from Dec 1" instead of "total for December, all managers".

### F12. Should fix. The take-back setting is not understandable, and its effect is invisible to developers
- **Where:** §5.7, §1 rows for value 1 and 2, §6.3.
- **Problem:** option 2's label "Unspent tokens they assigned and the unspent monthly allowance" does not say whose allowance, and hides that it also reaches sub-managers' team tokens (B6). The examples use invented first names (Ana, Priya) inside product UI, which on a real deployment looks like data. Developers never learn their allowance can be taken (§6.3 hides the setting).
- **Change:** labels and help:
  - ( ) **Only what they assigned, if still unspent** — "A manager who assigned 50 tokens can take back up to 50 the person has not spent. The monthly allowance of 300 is counted as spent first, so it is never taken."
  - ( ) **Anything their team has left this month** — "A manager can take back any unspent tokens from people in their team, including the monthly allowance of 300, and unassigned team tokens from managers below them."
  - Keep "Applies to the next take-back." Under value 2 only, My usage Tokens left card adds a muted line for a person who has a manager: "Your manager can take back unspent tokens, including your allowance."

### F13. Should fix. Screen-reader structure of the tree table
- **Where:** §3.2, §5.2.
- **Problem:** depth is conveyed only by indentation; a screen-reader user hears a flat list and cannot tell who is under whom. Filtering gives no announcement.
- **Change:** in the Person cell, visually hidden text after the name: "level 2, in Ana Lead's team". A visually hidden status line (as Setups has, `ui-notes.md` Setups item 3): "{n} team members shown." after a search, a view change or Expand/Collapse all.

### F14. Polish. Who assigned what is invisible to the middle manager
- **Where:** §3.5 Tokens line.
- **Change:** "300 allowance + 50 assigned (30 by you, 20 by Carla Senior) − 20 taken back + 0 granted".

### F15. Polish. Add people moves people out of another team with only a summary line
- **Where:** §5.3.
- **Change:** ticking a "Now in Ben Lead's team" row turns its status note to bold "Will move from Ben Lead's team"; the primary becomes "Add 3 people (1 moves)".

### F16. Polish. Action label "Set monthly"
- **Where:** §5.2 Actions. **Change:** "Monthly tokens" (button) with accessible name "Set monthly team tokens for Ana Lead"; if width allows, "Set monthly tokens".

### F17. Polish. Naming a take-back by someone two levels up
- **Where:** §6.2. **Change:** when the actor is not the person's direct manager, Detail reads "Carla Senior (Ana Lead's manager): Q4 push".

### F18. Polish. Setups info alert wording
- **Where:** §7. **Change:** "Your role (manager) does not acquire setups. You can see every setup and who holds it; the people in your team acquire their own."

### F19. Polish. Units and "as of"
- **Where:** §3.2, §3.3, §3.5.
- **Change:** "avg 12.4" → "avg 12.4 / day"; note under the table adds "Projected run-out is at the last 24 hours' rate." (My usage puts it on the card; the table loses it). Assign/Take back context line uses figures at open; keep, the server refusals cover staleness.

### F20. Polish. Wireframe and width checks
- §3.4 ledger sample: under the default value 1, Carla could not take back 50 from Priya, because Carla's ledger shows no assignment to Priya. Fix the sample (show an assignment to Priya first) so builders and testers are not misled.
- §3.2 Actions 208 px holds two 44 px buttons ("Assign" ~78 px, "Take back" ~96 px, 8 px gap) inside 24 px of cell padding: about 182 of 184 px. Verify with the real font or widen to 216 px.
- §5.1 the Users table gains a wide "Team" column next to the Grant side panel; at 1280 px it will scroll sideways. Cap it at 200 px with two lines, names cut at 24 ch.

### F21. Polish. Admin has no view of a manager's team tokens ledger
- **Where:** §5.2. **Change:** clicking a manager's name on Teams opens a read-only dialog with that manager's Team tokens ledger (same component as §3.6). Otherwise the admin's only trail is the Audit log by exact action name.

---

## 4. Coverage check

- Asks a–f: all have screens (§9.1 holds up), with the gaps above: ask d "burning" view at scale (F4), ask e "see how much each sub-manager has" (F6), ask f correction path (F1).
- RULES.md: every rule has a screen, except the effect of removing **Developer** (not all roles) from a manager (T1 × R2, F7), and V3 "each person sees who their manager is" is met only on My usage and My team — a manager-only person with a manager sees it on My team, fine.
- Missing state: a sub-manager whose team tokens were taken by a senior under value 2 gets no explanation beyond a ledger row (covered by F2 wording "Taken by your manager" and F12).
- Q8 (old Users page dropping `manager`): H4 already blocks it for managers with team members (the API refuses), so the real loss is limited to managers without members — but with Q5 that loss expires their team tokens. Recommend the backend refuse a role set that drops `manager` unless the request names it explicitly (e.g. a `roles_known` field the new UI sends); otherwise the release note.

## 5. Questions only the owner can answer

- **O1. Correcting and topping up team tokens this month (F1).** *Recommend:* yes, via the existing Grant panel with an "own / team tokens" choice, negatives allowed, in this release.
- **O2. B6: under "anything left", can a senior manager take a sub-manager's unassigned monthly team tokens?** *Recommend: no.* The admin set that amount (ask f); letting a senior manager empty it on day 1 overrides an admin decision. Limit take-back from a sub-manager's team tokens to what the taker added, under both values. (Disagrees with the designer's Q3.)
- **O3. Reason required for Take back (F10)?** *Recommend:* required for Take back, optional for Assign.
- **O4. Removing Developer from a manager + developer (F7).** *Recommend:* refused while they hold a setup; otherwise confirmed, own tokens expire, team tokens untouched.
- **O5. Where a manager + developer lands (designer's Q1).** *Recommend: My usage.* Their own holds keep charging and Release lives there; a forgotten hold is the costly mistake, and My team is one click away with both balances in the top bar. Manager-only lands on My team as designed.
- **O6. Tell developers about take-backs in the app (F9)?** *Recommend:* yes, the 7-day info line; plus the hook event.
- **O7. Agree with the designer's Q5, Q6, Q9, Q10:** team tokens expire when the role is removed; a member who loses every role stays in the team marked "No role"; no month picker on the team table; under value 1 a senior cannot take back what a sub-manager assigned.

## 6. What is good and should not change

- The vocabulary choice "team tokens" vs "tokens", and "Assign" for managers vs "Grant" for admins.
- The two-figure top bar with the word "team" carrying the difference, one span, one accessible name.
- "Find a person" keeping the managers above a match visible; Assign on any row at any depth.
- Micro bar strips with an "avg" text and one full chart on demand in Person details; no 60 charts.
- Assign "Add to" radio with no default, so tokens never land in the wrong place; the live "will have" line; the primary button carrying the number.
- Take back showing its maximum, "Take back all", the why-line per setting, and the warning when the person holds a setup.
- Server-refusal tables that say what happened and what to do, keeping typed values.
- Manager-only Setups without an action column (same as the local admin) rather than rows of disabled buttons.
- Teams page as the single place to change the hierarchy, with "Not in a team" as the starting point, and cycle-causing choices disabled with the reason in words.
- Compatibility notes in §10 (old UI with new API, ledger type strings that capitalise cleanly).
