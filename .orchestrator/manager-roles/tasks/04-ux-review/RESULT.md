# 04 UX review: result

Status: done. Date: 2026-12-07.

## Outcome

Review written to `.orchestrator/manager-roles/tasks/04-ux-review/UX-REVIEW.md`. Verdict: **approve with required changes** (1 blocker, 12 should-fix, 8 polish; each with a concrete proposed change). All six walkthroughs are written up (W1 to W6), plus a coverage check against asks a–f and RULES.md, seven owner questions with recommendations, and a keep-list.

Top findings:
- F1 (blocker): no way to correct or top up team tokens within the month; a mistyped first amount is credited immediately and only changeable from next month, and the admin Grant panel is hidden for manager-only users.
- F2: "Assigned" / "Taken back" mean money in on My usage and money out on My team; proposed direction-explicit labels.
- F3: Team tokens left sub-line does not add up for a sub-manager (received / taken-by-manager / granted missing).
- F4, F6: a senior manager cannot sort by burn rate or list sub-managers' team tokens; proposed "Burning fastest" and "Managers" views.
- F5: Take back disabled on most rows under the default setting with the reason only in a tooltip.
- F7: coverage gap, removing Developer from a manager + developer (setup held, own tokens) is undesigned.
- Rule challenges: A3 (reason should be required for Take back), B6 (a senior should not be able to empty a sub-manager's admin-set monthly team tokens).

## Evidence (verified by reading)

- Grant button hidden when balance is null: `ui/src/pages/admin-users/index.tsx:304`.
- Existing Grant allows negative amounts to correct mistakes: `docs/ui-notes.md:134`.
- Role guard covers only removing all roles: `docs/SPEC.md:201`.
- My usage ledger column is "Balance": `ui/src/pages/usage/index.tsx:321`; Type label capitalises the raw type: `ui/src/pages/usage/index.tsx:36-37`.
- Setups acquire-block wording: `ui/src/pages/setups/index.tsx:48`; local admin has no action column: `ui/src/pages/setups/index.tsx:310-311`.
- Top bar shows one balance figure: `ui/src/shell/TopBar.tsx:59-61`.
- Landing rule (admins → /setups, else /usage): `ui/src/routes.ts` header comment (D41).

## Files changed

- Created: `UX-REVIEW.md`, `PROGRESS.md`, `RESULT.md` in `.orchestrator/manager-roles/tasks/04-ux-review/`. Nothing else edited.

## Commands run

Read-only only: `cat`, `wc`, `ls`, `grep`, `sed -n` over the design, rules, docs and UI sources. No builds, no tests.

## Confidence and gaps

- Button-width estimate in F20 (Actions column 208 px) is inference from 14 px Inter, not measured.
- I did not read the backend or tasks 01/02 RESULT.md; claims about what the API can supply (e.g. `last_taken_back`, received totals) are requests, not verified feasibility.
- The landing recommendation (O5, My usage for manager + developer) is a judgement call that disagrees with the designer's Q1; either is defensible.
- Users-table overflow at 1280 px with the new Team column (F20) appears likely from the stated min widths in `docs/ui-notes.md:122`; not rendered.
