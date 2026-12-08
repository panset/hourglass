# 07b Result: UX.md is revision 3

File changed: tasks/03-ux-design/UX.md only (plus this folder). Backup of rev 2 was kept outside the repo (scratchpad). No builds run.

## Changes (section: before -> after)
- Header status and Summary "Owner decisions still open: §11 (four items)": rev 2 / open -> rev 3 final, none open.
- §3.2 Find a person: placeholder "Name", name filter -> "Name or email", filters name or email (both wireframes too).
- §3.5 Person details: no email -> muted email under the title.
- §3.7: one "not set" state -> never set (`monthly_set` false) as before, plus "set to 0": sub-line "Your monthly team tokens are 0." and the toolbar alert.
- §4.1 and §4.2 refusal tables: situations now name the API code (`team_tokens_insufficient`, `kind_unavailable`, `not_found`, `forbidden`, `exceeds_max`, `nothing_to_take_back`, `setting_changed`). "Setting changed meanwhile" -> "(own tokens only)", a team-token take-back never shows it. "Maximum fell" / "Nothing left" take figures from `details.max_tokens`, `details.reason_code`, `details.mode`. Read-only reason sentences keyed to the five reason codes. Reason validation error shown from the server's `validation` message.
- §5.1 H4 refusal: "3 people in their team" -> "3 direct reports" (1: "1 direct report"), from `details.direct_report_count`.
- §5.1 T6: added that the monthly amount is deleted, so after re-granting Manager it shows as not set.
- §5.1 T7: removed "(The backend designer confirms; see §11.)"; added the negative-balance wording; figures from Users list; hold refusal is `has_active_hold`.
- §5.1 Team column line 2: figure is `team.monthly_next_tokens`; added "Manages 3 · monthly team tokens not set".
- §5.1 Grant panel: added the 409 `team_tokens_insufficient` refusal with `details.team_tokens_left`.
- §5.2 monthly column: "800 from Dec 1" shown when `monthly_set` and next differs from current.
- §5.3 Add people: request carries `expected_manager_id` per row; added stale-conflict alert, too-deep alert; codes on existing errors.
- §5.4 Move: request shape; added stale and too-deep messages.
- §5.5 Remove: "already gone" now shown on 409 `conflict`.
- §5.6: prefill empty when `monthly_set` false; live line chosen from `credits_now_if_saved`; toast chosen from `credited_now_tokens`, date from `applies_from`.
- §10: rewritten with final API names (endpoints, fields, error codes, request shapes, POST responses return the transfer only, no dry run for T6/T7). Compatibility paragraph replaced as specified; `known_roles` request and label-field request removed.
- §11 Open questions -> "Settled" (T7, 7-day notice, no backend guard, no month picker). "Deviations from ui-notes" kept.
- §12 "Coverage: Q8 old Users page": "Accepted as a backend request" -> "Withdrawn ... (backend review R2)"; F7 row notes T7 confirmed.
- Midnight on the 1st: no text added (as instructed). UX-REVIEW naming (`last_taken_back`, `roles_known`) does not occur in UX.md; nothing to change.

## UX-to-API gaps (not invented)
1. `TeamLedgerEntry` has no direction field. "You assigned" vs "Assigned to you" (and "Took back" vs "Taken back from you"), and on the admin Manager details ledger "Ana Lead assigned", must be derived from the sign of `amount_tokens` and `counterpart`/`actor_name`; BACKEND does not say which name is in `counterpart` for each case.
2. The team ledger has no field telling the two Expired details apart ("unassigned team tokens at month end" vs "manager role removed", §3.6); appears to need a reason string or code.
3. `TeamTokens.parts` includes `expired_tokens`, but the §3.1 breakdown has no phrase for it (only matters if a non-zero value can show for a current manager).
4. 409 `no_own_tokens` (own grant to a non-acquirer) has no UX text; the Grant panel hides "Own tokens" when `has_own_tokens` is false, so the API message is used if it ever appears.
5. §3.2 Find a person on Teams page and Add people use email from `/admin/teams` and `/admin/users`; present, no gap.

## Confidence and gaps
The edits are verified by re-reading the patched sections only through scripted exact-match replacements (each replaced exactly once). I did not re-read the full file end to end after patching; wireframe column alignment for the search box may be slightly off in the ASCII art. The T6 body still says monthly team tokens "are set to 0" while the backend deletes the amount; I kept it per the brief ("adds nothing new") and flag it as a possible wording nit.
