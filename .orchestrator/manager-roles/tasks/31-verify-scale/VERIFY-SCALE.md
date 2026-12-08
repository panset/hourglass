# VERIFY-SCALE (task 31), 2026-12-08
Independent check of the 85-person shape, the scale tooling and the manager pages. Look only: no writes through pages or APIs (only sign-ins and GETs). Ports 8080/8081 never used.

## 1. Shape (admin API, read-only; new person signed in once via SSO, GET /team)
| Check | Result |
|---|---|
| Directly under Carla | Ana Lead (developer+manager), Ben Lead (manager), Nuno Lead (manager), Orla Lead (manager), Dana Dev (developer) |
| Managers directly under Carla | exactly 4 |
| Direct reports per manager | Ana 20, Ben 20, Nuno 20, Orla 20; all role set exactly [developer]; none is a manager |
| Other people under Carla | Dana Dev only (a developer). Tom K. is under Ana (counts among her 20) |
| People in Carla's tree | 85 (4 managers + Dana + 80); 85 distinct ids; 87 users in all = tree + Carla + local admin |
| Duplicates | none (87 unique ids and emails) |
| New managers manager-only | Nuno Lead [manager], Orla Lead [manager] |
| Nuno's own /team | 20 members, all depth 1 |
| Not under anyone | admin, Carla only |
Cards vs rows on Carla's page: team members 85 = 85 rows; burning now 14.0 = Omar 4 + Marek 4 + Priya 2 + Nina 2 + Mei 1 + Theo 1; "6 people holding 6 setups" = 6 burning rows.

## 2. Tooling (read, plus `bash -n` and `status`)
- `bash -n dev-org.sh`: OK.
- Guards: `cmd_scale` calls `own_container` then `own_keycloak` (dev-org.sh:120-121) before the simulator calls and before scale.py. They check the compose project label and that the container publishes 127.0.0.1:8090 / 8095. Nothing is written before them.
- Ports 8080/8081: no reference to them in dev-org.sh, scale.py or seed.py except the container-internal port 8080 in the guard and a comment. seed's `Browser.raw` connects to 127.0.0.1 and the port of the URL it is given, which dev-org.sh fixes to 8090 and 8095. Caveat (design): scale.py run directly with another URL has no guard of its own; only dev-org.sh provides it.
- Idempotent and additive: yes by reading. Each step looks at current state first (users by email, manager id, KC lookup, tagged ledger reasons, free setups, active holds); only places people with no manager and role [developer]; never moves anyone; a manager with more than 20 is left alone. Second run reported 0 changes (builder's log). Small weaknesses: ledger de-duplication reads only the first page of a ledger (fine now, could repeat a grant/top-up if a ledger ever exceeded one page); `scale` re-sets simulator pressure to 0.7 and re-creates pools on every run (overwrites a pressure the owner set by hand); it signs in every candidate user via SSO each run (about 14 s).
- Names: two fixed lists (98 first, 44 last names), asserted free of "manager/admin/lead", no randomness, all invented; email domain northwind.example. No real-looking company name found (Northwind is the repo's placeholder). Two person-ish names (Cleo, Odile etc.) are ordinary given names.
- After `reset` (inference from code): Keycloak users are created on demand by the admin API (`kc_ensure`), pre-approval before first SSO sign-in, so it should work on a fresh stack. Needs `seed` first (it dies with a clear message otherwise). Things that could fail: (1) `reset` does not recreate the Keycloak volume in some setups, then `kc_ensure` finds the users and skips, fine; (2) the admin password: seed's `local_admin` expects the post-change password, fine after seed; (3) Ana would get 17 new people, others 17/20 per her base people; (4) Nuno's top-ups: Carla gives 120 team tokens but the cycle sums to 155, so some top-ups are skipped by the "only N left" note (not an error) unless the monthly 400 is available at once; (5) vcsim pool creation `curl -fsS` fails the whole command if a pool already exists and the simulator answers an error (it worked on the running stack, so it appears to be tolerant). Not run.
- `status`: works and is read-only. The compact list is usable (managers in full, one line per team). Defect: the top of `status` still prints the old hard-coded 11-person table, in which Tom K. "reports to nobody" and Nuno/Orla are missing; the real hierarchy is Tom under Ana. It is followed by the correct compact list, so the output contradicts itself.

## 3. Measurements (Chrome, window 1200 x 771 viewport, localhost, one machine)
| Item | Measurement |
|---|---|
| Carla My team, navigation to usable (collapsed) | DOMContentLoaded 30 ms; /team response ends 133 ms, ledger 157 ms after navigation start; first paint 44 ms. Practically instant |
| Expand all (85 rows) | 34 ms to two animation frames; DOM 279 nodes collapsed, 1777 expanded; page 6,611 px tall; row height 65 px (manager rows 66) |
| Density | about 8 rows fit under the toolbar on first screen; 11 rows per 771 px screen when scrolled (65 px each) |
| Scrolling | 84 frames over 5000 px, median 16.7 ms, worst 17.6 ms: smooth |
| Sort by each header (everything expanded) | 27 to 96 ms; cycle ascending, descending, off; order correct inside each team; rows with no value last (tokens per day: "None this month" after the averages; tokens left ascending puts 3, 4, 8, 9 first in each team) |
| Filter "haddad" | 18 matches shown (14 developers + their 4 managers kept as headers), correct, immediate |
| Filter "xavier@north" (email) | Xavier Haddad under Nuno Lead, immediate |
| Collapse Nuno (middle) | 91 to 71 rows, 21 ms; cards unchanged (they count the whole team) |
| Person details (Zane Costa, Orla's team) | opens, shows email, tokens, burning, per-day bars, assigned/took back/can take back, manager "Orla Lead"; Escape closes |
| Assign dialog (Zane Costa) | opens, says Zane has 110.0 and "You have 390.0 team tokens left"; closed with Escape, nothing submitted |
| Admin Teams | API 80 ms; 87 rows, 1,598 nodes, 6,203 px; opens fully expanded; collapse 25 ms, expand 34 ms; no horizontal overflow; has "Find a person" and Expand/Collapse all |
| Admin Users | 87 users + a second table of 86 pre-approval rows ("Added here"), 173 rows, 3,048 nodes, 12,821 px tall; rows 62 to 75 px; no search box, no sorting; no horizontal overflow |
| Console | no errors or warnings on Carla expand/sort/collapse (hooked console), nor via the console tool on admin Teams, Users, Carla My team. Note: React production builds do not emit key warnings, so this does not prove keys are right |
| New manager's My team (browser) | NOT viewed. The browser shares one Keycloak SSO session, so signing in as Nuno would have replaced the owner's Carla session. Checked by API (20 members, depth 1) and code: the expand/collapse links render only when `hasNestedTeams(members)` (ui/src/pages/team/index.tsx:331). Alignment unverified visually |
| Narrow width | NOT achieved. `resize_window` to 400 x 800 had no effect (viewport stayed 1200 x 771) and the app cannot be framed. Only CSS reading: media queries at 479 px (filter full width) and 719 px (indent step 12 px) in team.module.css; the table sits in an overflow-x:auto box with the Person column pinned left (min-width 240 px) |
I used http://127.0.0.1:8090 (separate cookie jar) for the admin pages with the local admin form, and signed that session out. On localhost I only clicked view controls on the owner's Carla page (collapse/expand, sort, filter, closed dialogs) and left Ana expanded, others collapsed; any saved expand choices there changed accordingly.

## 4. Findings, ranked
### Defects
1. Column header and toolbar are not sticky; deep in the list the page has no header and no manager name. At scroll 3200 px the header row and filter are 2,800+ px above the viewport (screenshot 3 shows Nuno's developers with no column titles and Nuno's own row cut off). Only the Person column is pinned to the left (team.module.css:24); there is no top stickiness, and a manager row scrolls away. Evidence: thead top -2790 px, filter -2846 px. Change: make the table header sticky (the table scroller is overflow-x:auto, which blocks vertical sticky; switch it so only narrow screens scroll sideways, or give the page a sticky header via a wrapper without overflow).
2. Collapsed manager rows say "Not burning" and "—" although people in their team are burning (Nuno's collapsed row shows "Not burning"; Theo under him burns 1.0/h; Orla's Marek burns 4.0/h). Cards say 14.0 tokens/h. A manager with 4 teams cannot tell from the collapsed view where the burning is. Change: on a manager row, show the team's burning total and run-out earliest (e.g. "3 burning, 6.0/h") instead of the manager's own state, or at least not "Not burning".
3. Status output (`dev-org.sh status`) still prints the old 11-person table with Tom K. under nobody and no Nuno/Orla, then the correct compact list: contradictory.
4. Possibly wrong, needs the owner's eye: Theo and Marek show "1.0 / 4.0 tokens / h" but "Projected run-out: not burning" while Omar with 4.0/h shows Dec 11. Likely the pressure smoothing for fresh holds (builder said the new holds start burning after it), but the cell contradicts its neighbour.
### Design suggestions
5. Sorting is confined to each team, so "who is lowest" or "who burns most" across 80 people needs a scroll through four teams (lowest balances Uma 3, Arjun 4, Kofi 8, Nadia 9 sit in four different teams, 21 rows apart). Change: when sorted by a value column, list all people in one flat order, with the manager name as a small second line (this also solves the "which manager" problem in finding 1) rather than adding a control.
6. Density: 65 px rows give about 11 people per screen, 85 people is about 8 screens. Change: tighten developer rows (Assign / Take back buttons are 44 px high and set the height) to about 48 px, which fits 14 to 15 rows.
7. Expand all shifts the columns (Tokens left header moved from x 375 to 326 px). Fixed column widths would stop the jump.
8. Admin Users has no search or sort at 87 people and a 12.8k px page with a second 86-row pre-approval table that repeats the same people. Change: the same "Find a person" as Teams, and fold or cap the pre-approval list ("Added here") when it only repeats existing users. Admin Teams is fine at this size.
9. Tooling: `scale` resets pressure and pools every run; and scale.py has no guard of its own if run directly.
Worked well: load and sort speed, filter keeping manager headers, cards matching rows, no console noise, dialogs.

## 5. Screenshots (task folder)
- /Users/tejaspanse/projects/hourglass/.orchestrator/manager-roles/tasks/31-verify-scale/shot-1-carla-collapsed.jpg
- /Users/tejaspanse/projects/hourglass/.orchestrator/manager-roles/tasks/31-verify-scale/shot-2-carla-expanded-top.jpg
- /Users/tejaspanse/projects/hourglass/.orchestrator/manager-roles/tasks/31-verify-scale/shot-3-carla-expanded-middle.jpg
- /Users/tejaspanse/projects/hourglass/.orchestrator/manager-roles/tasks/31-verify-scale/shot-4-carla-sorted-tokens-left.jpg
- /Users/tejaspanse/projects/hourglass/.orchestrator/manager-roles/tasks/31-verify-scale/shot-5-admin-teams.jpg
- /Users/tejaspanse/projects/hourglass/.orchestrator/manager-roles/tasks/31-verify-scale/shot-6-admin-users.jpg
