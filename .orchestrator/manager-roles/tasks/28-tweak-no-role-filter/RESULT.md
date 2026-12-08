# Result: done
- ui/src/pages/team/teamModel.ts: matchesTeamPerson matches name or email only; roleText removed (unused elsewhere).
- ui/src/pages/team/index.tsx: placeholder "Name or email"; no-match text `... by name or email.`
- ui/src/pages/team/team.test.tsx: placeholder and wording updated; the two role-filter tests replaced by one asserting "manager" and "no role" match nobody (names/emails lack them).
- Docs: tasks/03-ux-design/UX.md (line 137 dated revision, wireframe sketch line), docs/ui-notes.md, docs/wireframes/project/MyTeam.dc.html.
- Commands (cd ui): `pnpm@9 exec tsc --noEmit` exit 0; `pnpm@9 exec vitest run` exit 0, 31 files, 506 tests passed.
- Grep for "email or role"/"role filter" in ui/src/pages, ui/src/lib, docs, e2e, UX.md: only the intended dated "no role filter" note remains. Other hits (docs/deploying.md, docs/design/ledger-labels-onboarding.md, api schema) are about pre-approval email/role validation, unrelated.
## Confidence and gaps
Pre-task-24 wording was recovered from the 24 RESULT ("Name or email"); the no-match sentence is inferred as "by name or email". e2e not run (out of scope).
