# Progress (task 19)
- 2026-12-07 D6: `tokensText` helper in ui/src/lib/format.ts; every "N tokens" string in notices, dialogs, top bar, cards switched to it. Done.
- 2026-12-07 D4: `formatMonthStart` (nearest UTC midnight) used on My team, Teams, Monthly dialog, and by `lastDayOf`. Done.
- 2026-12-07 D5: `ui/src/shell/meRefresh.ts` (notifyMeChanged / useOnMeChanged); TopBar reloads /me; called after Assign, Take back, admin Grant/Reset, monthly tokens. Done.
- 2026-12-07 Tests added; the four new tests fail with the fixes reverted (checked), pass with them. Full suite 494 pass, tsc clean.
- 2026-12-07 D7, D8 (e2e), D9, D10 done. PersonDialog `you()` fixed for the optional `actor_id` of the regenerated schema (tsc error from the other agent's contract change).
