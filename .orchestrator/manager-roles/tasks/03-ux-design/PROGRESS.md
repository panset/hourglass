# Progress: 03 UX design for manager roles

- 2026-12-07 Read BRIEF.md, INTENT.md, RULES.md, tasks 01 and 02 RESULT.md, docs/ui-notes.md.
- 2026-12-07 Read ui/src/shell/TopBar.tsx, Gate.tsx, routes.tsx, pages/usage/index.tsx, pages/admin-users/index.tsx, admin-settings (structure), setups (acquire block wording), components list, lib/format.ts, SPEC roles table.
- 2026-12-07 Decision: vocabulary "team tokens" (pool), "team" (tree), "direct report"/"team member", "Assign", "Take back", "Monthly team tokens". Why: plain, pairs with existing "Monthly allowance (tokens)" and "Grant"; owner's own verbs.
- 2026-12-07 Decision: new manager page "My team" (/team); new admin page "Teams" (/admin/teams) for the hierarchy and monthly team tokens, so the crowded Users table only gains a Manager checkbox and a read-only "Team" column. Why: hierarchy editing needs a tree; Users is a flat list.
- 2026-12-07 Decision: tokens per day per person as a 30-day micro bar strip plus "avg N / day" in the row; the full chart is in a person details dialog. Why: one request, no 60 full charts.
- 2026-12-07 Decision: new actions use the D101 Modal (form kind, ignores backdrop), not the older Grant side panel.
- 2026-12-07 Next: write UX.md sections 1-11, then RESULT.md.
- 2026-12-07 Wrote UX.md (sections 1-11). Wrote RESULT.md. Task done.
- 2026-12-07 Read 04-ux-review/UX-REVIEW.md (F1-F21, O1-O7) and revised RULES.md (T5, T6, T7, H5, B6 revised, B7, V4, V5).
- 2026-12-07 Decision: direction rule for vocabulary ("You assigned" / "Assigned to you" / "You took back" / "Taken back from you") on both ledgers and cards, instead of the reviewer's "Received" / "Taken by your manager", so one phrase set serves both sides (F2).
- 2026-12-07 Decision: T5 via the existing Grant panel (own / team tokens); rejected F1's extra checkbox in Monthly team tokens (two mechanisms for one job).
- 2026-12-07 Decision: T7 read as today's role-clearing behaviour (refuse while holding; balance not shown, expires at month end), not F7's "expire now"; left as owner question.
- 2026-12-07 Rewrote UX.md in place (revision 2): owner summary, four-view team table, read-only take-back state, Grant to team tokens, Manager details, settings wording, 7-day take-back notice, landing per V4, Review response table; §10 and §11 updated. Updated RESULT.md. Done.
