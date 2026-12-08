# 11-ui PROGRESS

- 2026-12-07 Read BRIEF, INTENT, RULES, UX.md (rev 3), 10-api RESULT, schema.gen.ts types, existing pages and shell.
- Decisions: nav visibility from session roles alone (no new session field); admin Teams link and Manager checkbox/Managers card
  hidden when /me or /admin/users lack `has_own_tokens` (old API); ApiError gains `details`; AppLink works with or without a Router.
- Next: foundation (lib/team.ts, shell, routes), then pages team, admin-teams, then edits to users/settings/usage/setups, tests, docs, live check.
- 2026-12-07 Built: lib/team.ts, shell (routes nav, TopBar balance + Teams link, Gate landing), pages/team (table, dialogs, ledger, person details),
  pages/admin-teams (tree, dialogs, More menu), Users (Manager box, Team column, role confirmations, Grant kinds, ?grant=), Settings card,
  My usage, Setups, preapprovals. Existing 384 tests still pass. Local admin keeps skipping /me (Gate test), so its Teams link is always shown.
- Next: live check against a scratch local API, then unit tests, docs/ui-notes.md, wireframes, RESULT.md.
