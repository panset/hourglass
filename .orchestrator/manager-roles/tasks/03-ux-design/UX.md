# Manager roles: UX design

Date: 2026-12-07. Status: revision 3, final. Revision 2 followed the senior UX review (`tasks/04-ux-review/UX-REVIEW.md`, "approve with required changes") and the revised `RULES.md` (T5, T6, T7, H5, B6 revised, B7, V4, V5). Revision 3 applies the owner's go-ahead (all four open items settled) and the changes listed in `tasks/05-backend-design/BACKEND.md` revision 3, section 13, and brings sections 3 to 5 and 10 in line with that document's API (section 7). No open owner questions remain. No code changed.

## Summary for the owner

**Words.** A manager hands out **team tokens** (the pool). The people under a manager, at any depth, are their **team**; each is a **team member**; those directly under are **direct reports**. Managers **Assign** and **Take back**; admins still **Grant**. Each manager has **monthly team tokens** set by an admin. Every ledger and every breakdown names the direction from the reader's side: "You assigned", "You took back", "Assigned to you", "Taken back from you". The setting is "Managers can take back": **Only what they assigned, if still unspent** (default) or **Anything their team has left this month**.

**New pages.**
- **My team** (`/team`, managers): cards for team tokens, team burn and head count; one table of the whole team as a tree sorted by clicking a column header, tokens left, burning now, projected run-out and a tiny per-day bar strip per person; Assign and Take back on every row; a person details dialog with the full chart; the team tokens ledger.
- **Teams** (`/admin/teams`, admins): the whole hierarchy as a tree, "Not in a team" list, Add people, Move, Remove from team, Monthly team tokens, and each manager's team tokens ledger.

**Changed pages.**
- **Users**: a Manager role checkbox, a Team column ("Reports to …", "Manages 3 · 500 team tokens / month"), and Grant can add to or correct team tokens (also for manager-only people). Removing Manager or Developer is refused or confirmed with plain reasons.
- **Settings**: a "Managers" card with the take-back setting.
- **My usage**: "Your manager is …", "+ N assigned to you − N taken back from you" on the Tokens left card, ledger rows naming the manager and reason, a notice for 7 days after a take-back.
- **Setups**: a manager-only person sees the list read-only with one line explaining why.

**Who sees what.**

| Person | Nav | Lands on | Top-bar balance |
| --- | --- | --- | --- |
| Developer | My usage, Setups | My usage | `142 tokens` |
| Manager only | My team, Setups | My team | `420 team tokens` |
| Manager + developer | My usage, My team, Setups | My usage | `142 tokens · 420 team tokens` |
| Admin | My usage, Setups, Admin (with Teams) | Setups | `300 tokens` |
| Manager + admin | My usage, My team, Setups, Admin | Setups | `300 tokens · 420 team tokens` |

Owner decisions still open: none. All four items are settled (§11).

---

Inputs: `INTENT.md`, `RULES.md`, tasks 01, 02 and 04, `docs/ui-notes.md`, the pages under `ui/src/pages/` and `ui/src/shell/`.
All people and numbers are invented: the company is Northwind; Carla Senior (senior manager), Ana Lead and Ben Lead (managers under Carla), Priya N., Sam Lee, Dana Dev, Tom K. (developers), Riley Admin (admin).

Conventions kept from `docs/ui-notes.md`: tokens with one decimal on stat cards and `formatTokens` elsewhere; names by the people-display rule, cut at 32 ch in admin tables and 24 ch on developer-facing tables with the full name in `title`; "You" for the viewer in sentence-like cells; every dialog is a D101 `Modal`; action buttons right-aligned in the last column (D105); every number is an API field and the UI only formats it, never sums (UI-1); 60-second refresh (UI-6); overdrawn in words, not by colour alone.

---

## 1. Vocabulary

One term per concept, used on every screen, toast, ledger, error and accessible name.

| Concept (RULES.md word) | User-facing term | Examples | Never say |
| --- | --- | --- | --- |
| Manager role | **Manager** | checkbox "Manager"; "Ana Lead is a manager." | supervisor, lead (as a role) |
| Manager's pool | **team tokens** | "Team tokens left", "420 team tokens" | pool, budget, extra tokens, manager tokens |
| Personal balance | **tokens**; **own tokens** only where both kinds meet in one sentence or choice | "Tokens left", "Priya N.'s own tokens" | personal pool |
| A manager's tree | **team** | "My team", "Ana Lead's team" | tree, org, hierarchy, reportees |
| A person in the tree | **team member** | "9 team members" | reportee, subordinate |
| A person directly under | **direct report** | "3 direct reports" | |
| Whom one reports to | **manager** | "Reports to Ana Lead", "Your manager is Ana Lead." | parent, boss |
| A manager moving tokens to someone | **Assign** (button) | "Assign", "Assign 50 tokens" | give, transfer, grant |
| A manager moving tokens back | **Take back** (button) | "Take back", "Take back 30 tokens" | reclaim, revoke |
| An admin creating or correcting tokens | **Grant** (unchanged) | "Grant tokens to Ana Lead" | assign |
| Per-manager start-of-month amount | **monthly team tokens** | column "Monthly team tokens", button "Monthly tokens" | quota, start-of-month amount |
| Take-back setting | **Managers can take back** | Settings card "Managers" | |
| Setting value 1 (B1) | **Only what they assigned, if still unspent** | radio label | "assigned only" |
| Setting value 2 (B2) | **Anything their team has left this month** | radio label | "allowance too" |
| Global monthly allowance | **monthly allowance** (unchanged) | | |

**Direction rule** (review F2). An assignment or take-back is one event seen from two sides. Every label names the side of the person reading it:

| Event | The actor reads | The other person reads |
| --- | --- | --- |
| Manager moves tokens to someone | **You assigned** (minus, on team tokens) | **Assigned to you** (plus) |
| Manager moves tokens back | **You took back** (plus, on team tokens) | **Taken back from you** (minus) |
| Admin adds or corrects | (admin sees the audit log) | **Granted** (plus or minus) |

Where the reader looks at a third person (Person details, the admin's Manager details) the same phrases swap the pronoun only: "assigned to them", "taken back from them", "Ana Lead assigned", "Assigned to Ana Lead". These exact phrases are the ledger Type cells and the card breakdown parts on both My usage and My team. The bare words "assigned", "taken back" and "received" are not used as labels on their own. Toasts are sentences and use the verb normally ("Assigned 50 tokens to Priya N.").

---

## 2. Navigation by role combination

### 2.1 Top bar

Main nav order: **My usage**, **My team**, **Setups**, then the Admin group.
- **My usage**: shown when the person has own tokens, i.e. holds `developer` or `admin` (T1, R2). Hidden for manager-only.
- **My team**: shown when the person holds `manager`.
- **Setups**: everyone with a role (unchanged).
- **Admin group**: Users · N pending, **Teams** (new, after Users), Setup inventory, Settings, Service accounts, Audit log.

Right group order unchanged (pressure pill, balance, greeting, Sign out). The balance is one span with one or two bold figures joined by a middle dot; accessible name "142 tokens, 420 team tokens"; no new colour; an overdrawn own balance reads `−12 tokens` as today.

| Person | Balance text |
| --- | --- |
| Developer | `142 tokens` (unchanged) |
| Manager only | `420 team tokens` |
| Manager + developer | `142 tokens · 420 team tokens` |
| Admin | `300 tokens` (unchanged) |
| Manager + admin | `300 tokens · 420 team tokens` |
| Local admin | nothing (unchanged) |

### 2.2 Landing and nav per combination

Landing rule (V4): admin → Setups; else anyone with own tokens → My usage; else (manager only) → My team. Nobody who can sign in today lands somewhere new (U1).

| Combination | Nav | Lands on (`/`) |
| --- | --- | --- |
| Developer | My usage, Setups | `/usage` (unchanged) |
| Manager only | My team, Setups | `/team` |
| Manager + developer | My usage, My team, Setups | `/usage` (V4: own holds keep charging and Release is there) |
| Admin | My usage, Setups, Admin | `/setups` (unchanged) |
| Manager + admin (with or without developer) | My usage, My team, Setups, Admin | `/setups` |

Direct URLs to a page the person cannot use:
- Manager-only at `/usage`: h1 "My usage", the Lab pressure card, and the info alert (local-admin pattern, `pages/usage/index.tsx:211-212`): "You have no tokens of your own: your role (manager) does not acquire setups. Your team tokens are on My team." with a link "Go to My team".
- Non-manager at `/team`: h1 "My team" and info alert "You are not a manager, so you have no team. An admin gives the manager role on the Users page." No data request.
- Non-admin at `/admin/teams`: the existing behaviour for admin routes (`shell/Layout.tsx:22-26`).

---

## 3. My team (`/team`), the manager's screen

### 3.1 Layout

Top bar, "My team" active. Page frame as My usage: max width 1216 px, 32 px padding, 28 px between regions.

1. **Title row.** h1 "My team". Under it, muted, when the viewer has a manager: "Your manager is Carla Senior." (V3; same sentence as on My usage). No month picker: the table is always the current month, because assigning and taking back act only on it (B5). Past months are in the ledger (item 5).
2. **Three stat cards.**
   - **Team tokens left**: `420.0`. Sub-line: the breakdown from API fields, every non-zero part in this fixed order, "monthly" always shown, so the parts add up to the value (review F3):
     "500 monthly + 200 assigned to you + 100 granted − 330 you assigned + 50 you took back − 100 taken back from you".
     Typical case: "800 monthly − 430 you assigned + 50 you took back". The card may wrap to three lines; it is the one card whose sub-line can.
   - **Team burning now**: `14.0 tokens / h`. Sub-line "4 people holding 5 setups", or "Nobody in your team is holding a setup".
   - **Team members**: `9`. Sub-line "3 direct reports · 6 in Ana Lead's and Ben Lead's teams" (at most two names, then "and 1 more"); with no sub-managers: "all direct reports".
3. **Team section.** h2 "Team"; toolbar; table (3.2).
4. **Notes** under the table (13 px muted), each on its own line:
   - "Tokens you assign come out of your team tokens and are added to the person's tokens. Unassigned team tokens expire at the end of the month; on Dec 1 your team tokens refill to 800." (figures and date from the API)
   - For a viewer who also has own tokens (review F8): "You cannot assign team tokens to yourself. Your own tokens come from your monthly allowance, your manager and admins." ("your manager" left out when the viewer has none.)
   - "Projected run-out is at the last 24 hours' rate. Each Tokens per day strip is scaled to that person's busiest day."
5. **Team tokens ledger** (h2 "Team tokens ledger"; 3.6).

### 3.2 The team table

**Pinned header** (2026-12-08, owner tweak 4a). At 1228 px and wider (the 1164 px table plus two 32 px page gutters) the header row (column names and their sort buttons) stays at the top of the viewport while the page scrolls through a long team; below 1228 px the table scrolls sideways with the Person column pinned and the header scrolls away as before.

**Team burn on a manager's row** (2026-12-08, owner tweak 4b). In Burning now, a person with people under them gets a line "Team: 4.0 tokens / h · 1 person" (open or closed), from the API's `team_burn`; nothing is summed in the browser. A manager who is also a developer keeps their own burn on the first line and the team line under it, and shows no team line when the team is idle. A manager-only person shows only the team line, or "Team not burning". Sorting by Burning now keeps the tree and orders managers among siblings by own plus team burn (`total_burn_per_hour_tokens`); rows with no burn stay last either way.

**Toolbar** (revised after the owner's manual test, 2026-12-08: less clutter). There is no view switch; the tree is the only view, and sorting is by column header (below). The toolbar holds:
- One text box, "Find a person" (260 px, `aria-label` "Find a person", placeholder "Name or email"). Filters as you type, case-insensitive substring, on name and email only, not role (revised 2026-12-08 after the owner's manual test: no role filter), so typing `manager` matches only a name or email containing it. The managers above a match stay visible (muted when they do not match themselves), so the path shows. No match: "No team member matches "{typed}" by name or email."
- Link-style buttons "Expand all", "Collapse all", only when at least one person in the viewer's tree has reports of their own. A manager whose reports are all non-managers does not see them, and no gap is left.
- A visually hidden status line (`role="status"`) announces after a search, a sort or Expand/Collapse all: "Default order. 9 team members shown." / "Sorted by tokens left, ascending. 9 team members shown."

**Sorting by column header** (revised 2026-12-08). Person, Tokens left, Burning now, Projected run-out and Tokens per day have a header that is a button with `aria-sort` on the `th` and a small arrow on the sorted column. First click: Person A to Z, Tokens left lowest first, Burning now fastest first, Projected run-out soonest first (overdrawn is soonest of all), Tokens per day highest first. Second click reverses; third returns to the default (API) order. Rows with no value (a dash, "Not burning", "None this month") go last in both directions. The tree is kept: people are ordered among their siblings under each manager at every level. Sorting uses the API values and computes nothing. The removed views (Running out first, Burning fastest, the managers list) and their columns are gone.

**Columns, people views** (the tree). Stated widths so columns do not move with the data (as D105 does for Setups):

| Column | Header | Width | Cell |
| --- | --- | --- | --- |
| Person | Person | rest (min 240 px) | Indent 20 px per level below the viewer's direct reports (always), capped at 3 steps. For a manager with direct reports, one expander button right after the name (revised 2026-12-08 after the owner's manual test: the small arrow before the name was missed): a 28 x 28 px box (1 px `--color-control-border`, `--color-panel` fill, 16 px chevron, right when closed, down when open) plus the muted text "3 direct reports" ("1 direct report"), shown open and closed, all one button with `aria-expanded`, accessible name and `title` "Show Ana Lead's team" / "Hide Ana Lead's team". People with nobody under them have no control. The same component is on Teams. Name bold, cut at 32 ch, a link-style button that opens Person details (3.5). Muted second line: for a manager "Manager", in flat views "in Ana Lead's team"; level 4 and deeper add "· level 4". A grey badge "No role" for a member with no role (H5). Visually hidden text after the name: "level 2, in Ana Lead's team" (review F13). |
| Tokens left | Tokens left | 136 px, right | Own tokens `61.0`. Overdrawn: amber bold `−12.0` and a second line "overdrawn". Manager-only: "—". For a manager, a muted second line "120 team tokens left" (V2; unit written out, review F6). |
| Burning now | Burning now | 176 px | `4.0 tokens / h`; muted second line with the setup names ("setup-02", comma-joined, cut at 24 ch, full list in `title`). Nothing held: "Not burning" muted. |
| Projected run-out | Projected run-out | 136 px | `Nov 21`, "not this month", "not burning" (My usage words); "run out" when the person is overdrawn (display of the `overdrawn` flag, not a calculation). Manager-only: "—". |
| Tokens per day | Tokens per day | 176 px | Micro bar strip (3.3) and "avg 12.4 / day". No debits this month: "None this month" muted. |
| Actions | (blank, announced "Actions") | 216 px, right | Secondary buttons "Assign" and "Take back"; accessible names "Assign tokens to Priya N.", "Take back tokens from Priya N.". |

**Columns, Managers view (removed 2026-12-08, kept for history)**: Person (with "in Carla Senior's team" line) · Team tokens left (136 px, right) · Monthly team tokens (136 px, right) · You assigned this month (152 px, right; what the viewer added to this manager's team tokens, net of what the viewer took back) · Team members (112 px, right) · Actions (216 px): "Assign" and "Take back", whose dialogs open with "team tokens" already chosen when the person also has own tokens.

**Button states** (review F5):
- **Assign** is disabled only when the viewer's team tokens left are 0, and on a "No role" member. The reason is shown as visible text in the toolbar, not only in a tooltip: an info alert above the table "You have no team tokens left this month. They refill to 800 on Dec 1." On a "No role" row the button is replaced by nothing and the badge explains.
- **Take back** is enabled on every row of a member with a role. When the most that can be taken back is 0, the dialog opens read-only and says why (4.2). This replaces rows of disabled buttons, for the same reason Setups does not show disabled Acquire buttons to a manager-only person (§7).

**Default expansion**: all levels expanded up to 25 members; above 25 only the viewer's direct reports, sub-teams collapsed. Expansion is kept across refreshes while the page is open, and in `localStorage` as a per-viewer convenience (wrapped in try/catch; the page works without it).

**Scale.**
- Team of 3: three rows, expanded; the toolbar is the same.
- Team of 60 over 3 levels: collapsed below level 1 by default; sorting by Tokens left, Burning now or Projected run-out answers a question in the first rows; Find a person reaches anyone in two keystrokes. No pagination: 60 two-line rows are about 3,600 px of plain HTML. Above 200 members the page still renders every row; that is noted for the backend, not designed for.
- Depth: designed to 4 levels and beyond; indent capped at 60 px, deeper rows add "· level N" so the name column does not shrink.

Rows are a fixed two lines; cells never wrap further (cut with `title`). At 1280 px the people views do not scroll sideways: fixed columns total 136 + 176 + 136 + 176 + 216 = 840 px, leaving 312 px for Person inside the 1152 px content width.

### 3.3 Tokens per day without 60 charts

Each row has a **micro bar strip**: inline SVG 112 × 24 px, one bar per day of the current month so far, no axis, grey `#9CA3AF` bars, today in accent blue, zero days as 1 px stubs (the drawing rules of `pages/usage/BarChart.tsx`, smaller). Beside it "avg 12.4 / day" (average from the API). `role="img"`, accessible name "Tokens per day for Priya N.: average 12.4, highest 31.0 on Nov 12, today 4.0". Each strip is scaled to its own busiest day (the purpose is the person's pattern; "avg" is the comparable number; the note under the table says so). The full chart for one person is in Person details. All strips come in the one team response (§10).

### 3.4 Wireframe: My team, desktop 1280 px

```
+------------------------------------------------------------------------------------------------------+
| Hourglass   My usage  [My team]  Setups           (Lab 82% · 2×)  142 tokens · 420 team tokens        |
|                                                                    Hello, Carla Senior   Sign out     |
+------------------------------------------------------------------------------------------------------+
| My team                                                                                              |
| Your manager is Dina Director.                                                                       |
|                                                                                                      |
| +-------------------------------+ +-------------------------------+ +-------------------------------+ |
| | Team tokens left              | | Team burning now              | | Team members                  | |
| | 420.0                         | | 14.0 tokens / h               | | 9                             | |
| | 800 monthly − 430 you assigned| | 4 people holding 5 setups     | | 3 direct reports · 6 in Ana   | |
| | + 50 you took back            | |                               | | Lead's and Ben Lead's teams   | |
| +-------------------------------+ +-------------------------------+ +-------------------------------+ |
|                                                                                                      |
| Team                                                                                                 |
| Find a person [Name or email]  Expand all · Collapse all (only when someone has reports) |
| Person                  | Tokens left       | Burning now    | Projected run-out | Tokens per day        |          |
|-------------------------+-------------------+----------------+-------------------+-----------------------+----------|
| v Ana Lead              |             210.0 | 2.0 tokens / h | Nov 28            | ▂▃▁▅▂▇▃ avg 8.1 / day | [Assign] [Take back] |
|   Manager · 3 direct    | 120 team tokens left | setup-04    |                   |                       |          |
|     Priya N.            |             −12.0 | 4.0 tokens / h | run out           | ▅▆▇▅▆▇█ avg 21.0 / day| [Assign] [Take back] |
|                         |         overdrawn | setup-02       |                   |                       |          |
|     Sam Lee             |              61.0 | 8.0 tokens / h | Nov 21            | ▃▂▅▃▆▄▅ avg 14.2 / day| [Assign] [Take back] |
|     Tom K.   [No role]  |             230.0 | Not burning    | not burning       | ▁▁▂▁▁▁▁ avg 2.3 / day |          |
| > Ben Lead              |                 — | Not burning    | —                 | None this month       | [Assign] [Take back] |
|   Manager · 3 direct    |  0 team tokens left |              |                   |                       |          |
|   Dana Dev              |             142.0 | 2.0 tokens / h | not this month    | ▂▂▃▂▁▂▂ avg 6.0 / day | [Assign] [Take back] |
|                                                                                                      |
| Tokens you assign come out of your team tokens and are added to the person's tokens. Unassigned      |
| team tokens expire at the end of the month; on Dec 1 your team tokens refill to 800.                |
| You cannot assign team tokens to yourself. Your own tokens come from your monthly allowance, your    |
| manager and admins.                                                                                  |
| Projected run-out is at the last 24 hours' rate. Each Tokens per day strip is scaled to that         |
| person's busiest day.                                                                                |
|                                                                                                      |
| Team tokens ledger                                          Month [November 2026 v]                  |
| [By day][Every entry]                                                                                |
| When (PST)     | Type              | Detail                              | Amount   | Balance          |
| Nov 18, 10:02  | You took back     | from Priya N.: rebalancing          |   +50.00 | 420.0            |
| Nov 12, 09:30  | You assigned      | to Ana Lead (team tokens): sprint   |  −200.00 | 370.0            |
| Nov 5, 11:15   | You assigned      | to Priya N.: release week           |   −80.00 | 570.0            |
| Nov 3, 14:10   | You assigned      | to Sam Lee: soak test               |  −150.00 | 650.0            |
| Nov 1, 00:00   | Monthly team tokens |                                   |  +800.00 | 800.0            |
| [Newer] [Older]                                                                                      |
+------------------------------------------------------------------------------------------------------+
```
`v` / `>` = expanded / collapsed. Tom K. has no role (H5), so his row has no actions. The ledger sample is consistent with the default setting: the 50 taken back from Priya is within the 80 Carla assigned her (review F20). Under value 1 the Take back maximum for Priya here would be min(80 − 50, her balance floored at 0) = 0, because she is overdrawn; her Take back opens read-only (4.2).

### 3.5 Person details (dialog)

Opened from a member's name. Read-only D101 dialog (×, Escape, backdrop, Close). Title "Priya N."; under the title, muted, the person's email (`TeamMember.email`). Follows the 60-second refresh. Sections (h3):

- **Tokens.** Tokens left `−12.0, overdrawn`. "This month: 300 allowance + 100 assigned to them (80 by you, 20 by Ana Lead) − 50 taken back from them (50 by you) + 0 granted" (review F14; per-actor split from the API, parts left out when zero except allowance). For a manager: "120 team tokens left of 500 monthly".
- **Burning now.** "setup-02 · 4.0 tokens / h"; Projected run-out with "at the last 24 hours' rate".
- **Tokens per day.** The full 150 px bar chart for the month, first and last day under it, "{total} tokens debited".
- **You and Priya N. this month.** "You assigned 80 · You took back 50 · You can take back 0 now" (maximum from the API, per setting; for a both-kinds person, two figures "own tokens 0, team tokens 0").
- **Manager.** "Ana Lead" (or "You").
- Footer: "Assign", "Take back", "Close". Assign and Take back close this dialog and open theirs; focus then returns to the row's name button.

If the person leaves the team while open: last values stay, info line "Priya N. is no longer in your team. These are the last values loaded.", Assign and Take back removed (the Setups details panel pattern).

### 3.6 Team tokens ledger

Same table and paging as My usage's ledger (UI-8): Month select, switch "By day" / "Every entry" (By day merges entries of the same type, counterpart and day), 20 rows, Newer / Older. Columns: When ({zone}), Type, Detail, Amount, Balance (review F2: "Balance" as on My usage).

| Type | Detail | Amount |
| --- | --- | --- |
| Monthly team tokens | blank; for a first amount credited at once (T2): "first amount, set by Riley Admin" | + |
| Granted | "Riley Admin: {reason}" (T5) | + or − |
| You assigned | "to Sam Lee: soak test"; to a manager's team tokens "to Ana Lead (team tokens): sprint"; reason left out when empty | − |
| You took back | "from Priya N.: rebalancing" | + |
| Assigned to you | "Carla Senior: Q4 push" (a manager above added to the viewer's team tokens) | + |
| Taken back from you | "Carla Senior: rebalancing" | − |
| Expired | "unassigned team tokens at month end" or "manager role removed" (T6) | − |

Empty: "No team token entries for this month." Loading and failure as My usage's ledger.

### 3.7 States

- **Loading** (first load): h1 and "Loading your team…" (`role="status"`); refreshes keep the last data.
- **Failure** (first load): h1, error alert with the API message, "Retry" (Users page pattern). A failed refresh keeps the data and shows a warning alert above the table: "Could not refresh. These are the values from {time}." Cleared by the next success.
- **No team members**: cards as usual (Team members `0`, "Nobody reports to you yet"); table area: "Nobody is in your team yet. An admin adds people to your team on the Teams page." Toolbar hidden.
- **No monthly team tokens set** (`team_tokens.monthly_set` false, never set; T2 default 0): Team tokens left `0.0`, sub-line "An admin has not set your monthly team tokens yet."; the toolbar alert reads "You have no team tokens to assign. An admin sets your monthly team tokens." Take back still works.
- **Monthly team tokens set to 0** (`monthly_set` true, amount 0; R5): Team tokens left `0.0`, card sub-line "Your monthly team tokens are 0."; toolbar alert "You have no team tokens to assign. An admin sets your monthly team tokens." Take back still works.
- **Team tokens spent**: `0.0`, sub-line "800 monthly − 800 you assigned"; toolbar alert "You have no team tokens left this month. They refill to 800 on Dec 1."
- **Ledger request fails**: the ledger shows its own error and Retry; the rest is unaffected.

---

## 4. Assign and Take back dialogs (manager)

Both are D101 form dialogs: the backdrop does not close them; × and Escape do, except while busy. Focus goes to the first control (the radio group when shown, else Amount) and returns to the opener (or the row's name button, or the h1 when the row is gone). Figures in the context line are those at opening; server refusals cover staleness.

### 4.1 Assign

Title: "Assign tokens to Priya N."

1. Context line (muted): "Priya N. has 61.0 tokens left. You have 420.0 team tokens left."
2. **Add to** radio group, only when the person has own tokens and is a manager (A2):
   - ( ) "Priya N.'s own tokens, to use on setups"
   - ( ) "Priya N.'s team tokens, to assign to their team"
   No default, except when opened from the Managers view (team tokens chosen). Manager-only person: the line "Adds to Ben Lead's team tokens, to assign to their team." Own tokens only: no line.
3. **Amount (tokens)**, `inputMode="decimal"`. Hint "Up to 420.0, what you have left."
4. **Reason (optional)** (A3, B7). Hint "Priya N. sees this in their ledger."
5. Live line (`aria-live="polite"`) once the amount is valid: "Priya N. will have 111.0 tokens left. Unused tokens expire Nov 30." / "Ben Lead will have 50.0 team tokens left. Unassigned team tokens expire Nov 30."

Footer: primary "Assign 50 tokens" ("Assign tokens" while empty or invalid), secondary "Cancel".

Validation (under the field, red border):

| Case | Message |
| --- | --- |
| Empty or not a number | "Enter a number of tokens." |
| 0 or negative | "Enter more than 0. To lower someone's tokens, use Take back." |
| More than three decimals | "Use at most three decimals." |
| More than team tokens left | "You have 420.0 team tokens left. Enter 420.0 or less." |
| Both kinds, nothing chosen | under the group: "Choose where to add the tokens." |
| Reason over the server limit | the server's message under Reason |

Server refusals (alert at the top of the body; values kept):

| Situation | Alert | Dialog after |
| --- | --- | --- |
| Not enough team tokens now (409 `team_tokens_insufficient`, `details.team_tokens_left`) | "You have 300.0 team tokens left now. Enter 300.0 or less." | editable; context line updated |
| Person left the team (404 `not_found`) | "Priya N. is no longer in your team, so you cannot assign tokens to them. The team list has been refreshed." | primary removed; Cancel reads "Close" |
| Person lost the role that receives this kind (409 `kind_unavailable`) | "Priya N. no longer has a role that can receive these tokens. The team list has been refreshed." | as above |
| Viewer no longer a manager (403 `forbidden`) | "You are no longer a manager. Reload the page to see your current access." | as above, plus "Reload page" |
| Self (defensive; 400 `validation`) | "You cannot assign tokens to yourself." | as above |
| Other | API message, else "Assign failed. Try again." | unchanged |

Success: toast "Assigned 50 tokens to Priya N." / "Assigned 50 team tokens to Ben Lead."; team, cards and ledger refetch.

```
+--------------------------------------------------------------+
| Assign tokens to Ana Lead                                [×] |
|--------------------------------------------------------------|
| Ana Lead has 210.0 tokens left. You have 420.0 team tokens   |
| left.                                                        |
| Add to                                                       |
| ( ) Ana Lead's own tokens, to use on setups                  |
| (•) Ana Lead's team tokens, to assign to their team          |
| Amount (tokens)                                              |
| [ 200                              ]                         |
| Up to 420.0, what you have left.                             |
| Reason (optional)                                            |
| [ Sprint 48 soak tests             ]                         |
| Ana Lead sees this in their ledger.                          |
| Ana Lead will have 320.0 team tokens left. Unassigned team   |
| tokens expire Nov 30.                                        |
|--------------------------------------------------------------|
|                              [Cancel] [Assign 200 tokens]    |
+--------------------------------------------------------------+
```

### 4.2 Take back

Title: "Take back tokens from Priya N."

**When something can be taken back:**
1. **Take from** radio group, only for a person with both kinds; each option shows its maximum; an option at 0 is disabled with "(nothing you can take back)":
   - ( ) "Priya N.'s own tokens: up to 30.0"
   - ( ) "Priya N.'s team tokens: up to 0.0 (nothing you can take back)"
   One kind: the line "You can take back up to 30.0 tokens." (or "team tokens").
2. **Why this much** (muted; figure from the API, the UI only words it):
   - Own tokens, value 1 (B1, B4): "You can take back what you assigned to Priya N. this month and they have not spent. Their monthly allowance counts as spent first, and tokens other managers assigned are theirs to take back."
   - Own tokens, value 2 (B2): "You can take back anything Priya N. has left this month, including their monthly allowance."
   - Team tokens, either value (B6 revised): "You can take back what you assigned to Ben Lead's team tokens this month and they have not assigned on. Their monthly team tokens are never taken back."
3. **Amount (tokens)**, with a link-style button "Take back all (30.0)".
4. **Reason (required)** (B7). Hint "Priya N. sees this in their ledger."
5. Live line: "Priya N. will have 31.0 tokens left. Your team tokens will be 450.0."
6. Amber warning when the person holds a setup, the amount would leave them at 0 or below, and "Block acquiring at zero tokens" is on: "Priya N. is holding setup-02. With 0 tokens left they cannot acquire another setup; the setup they hold keeps charging."

Footer: primary "Take back 30 tokens" ("Take back tokens" while invalid), secondary "Cancel". Not red: assigning again reverses it.

**When nothing can be taken back** (maximum 0 for every kind; review F5): read-only. The sentence is chosen by `take_back.{own,team}.reason_code` (or `details.reason_code` on a refusal): `never_assigned`, `already_taken_back`, `assigned_spent`, `no_balance`, `team_tokens_not_from_you`. Body: "There is nothing you can take back from Sam Lee now." then one reason sentence from the API's reason code:
- value 1, never assigned this month: "You can take back only tokens you assigned this month that they have not spent. You have not assigned Sam Lee any tokens this month."
- value 1, assigned but spent: "You assigned Sam Lee 80 tokens this month; their monthly allowance counts as spent first, and they have used all of what you assigned."
- value 1, already taken back: "You have already taken back everything you assigned Sam Lee this month."
- value 2, balance at or below 0: "Sam Lee has no tokens left this month."
- team tokens: "You have not assigned Ben Lead any team tokens this month that they still have."
Footer: "Close" only.

Validation (the server's 400 `validation` with field `reason` shows under Reason with the server's message):

| Case | Message |
| --- | --- |
| Empty or not a number | "Enter a number of tokens." |
| 0 or negative | "Enter more than 0." |
| More than three decimals | "Use at most three decimals." |
| Over the maximum | "You can take back at most 30.0 tokens from Priya N." |
| Both kinds, nothing chosen | "Choose which tokens to take back." |
| Reason empty | "Enter a reason. Priya N. sees it in their ledger." |

Server refusals:

| Situation | Alert | Dialog after |
| --- | --- | --- |
| Maximum fell since opening (409 `exceeds_max`; figure is `details.max_tokens`) | "You can take back at most 12.0 tokens from Priya N. now. They have used some since you opened this." For team tokens, the same row says "…from Ben Lead's team tokens now. They have assigned some on since you opened this." | editable; maximum updated |
| Nothing left (409 `nothing_to_take_back`; the reason sentence follows `details.reason_code`, the why-line follows `details.mode`) | the read-only state above, with "They may have spent it since you opened this." added | Close only |
| Person left the team (404 `not_found`) | "Priya N. is no longer in your team, so you cannot take tokens back from them. The team list has been refreshed." | Close only |
| Setting changed meanwhile (own tokens only; 409 `setting_changed`, `details.max_tokens`, `details.mode`) | "The take-back setting changed. You can now take back up to 30.0 tokens from Priya N." A team-token take-back never shows this row; a changed maximum there is the "Maximum fell since opening" row. | why-line and maximum updated |
| Viewer no longer a manager (403 `forbidden`) | as Assign | as Assign |
| Other | API message, else "Take back failed. Try again." | unchanged |

Success: toast "Took back 30 tokens from Priya N. They are back in your team tokens." / "Took back 30 team tokens from Ben Lead. They are back in your team tokens."

```
+--------------------------------------------------------------+
| Take back tokens from Priya N.                           [×] |
|--------------------------------------------------------------|
| You can take back up to 30.0 tokens.                         |
| You can take back what you assigned to Priya N. this month   |
| and they have not spent. Their monthly allowance counts as   |
| spent first, and tokens other managers assigned are theirs   |
| to take back.                                                |
| Amount (tokens)                                              |
| [ 30                    ]  Take back all (30.0)              |
| Reason (required)                                            |
| [ Rebalancing for the release week ]                         |
| Priya N. sees this in their ledger.                          |
| Priya N. will have 31.0 tokens left. Your team tokens will   |
| be 450.0.                                                    |
|--------------------------------------------------------------|
|                             [Cancel] [Take back 30 tokens]   |
+--------------------------------------------------------------+

+--------------------------------------------------------------+
| Take back tokens from Sam Lee                            [×] |
|--------------------------------------------------------------|
| There is nothing you can take back from Sam Lee now.         |
| You can take back only tokens you assigned this month that   |
| they have not spent. You have not assigned Sam Lee any       |
| tokens this month.                                           |
|--------------------------------------------------------------|
|                                                   [Close]    |
+--------------------------------------------------------------+
```

---

## 5. Admin screens

### 5.1 Users page (`/admin/users`)

- **Role checkboxes** gain "Manager" after Developer and Admin (appended; existing positions unchanged): `[ ] Developer  [ ] Admin  [ ] Manager`. Same in Pending access requests. "Save roles" as today.
- After saving a set that adds Manager, the page notice: "Ana Lead is now a manager. Set their monthly team tokens and add people to their team on the Teams page." ("Teams page" is a link.)
- **Removing Manager from someone with team members** (H4): the API refuses; under the role cell (409 `has_team_members`, count from `details.direct_report_count`): "Ana Lead still has 3 direct reports. Move them to another manager or remove them from the team on the Teams page first." (One: "1 direct report".) The checkboxes reset to the saved roles.
- **Removing Manager from someone with no team members** (T6): confirmation before saving. Title "Remove the manager role from Ana Lead?" Body "Ana Lead has 120 team tokens left. They expire now, and Ana Lead's monthly team tokens are set to 0. Tokens Ana Lead assigned stay with the people who have them." (First sentence left out at 0 team tokens; the figure is `team.left_tokens` from the Users list.) Buttons "Cancel", destructive "Remove manager role". The monthly amount is deleted, not kept as 0: if Manager is given again, the Teams page and Monthly team tokens show the amount as not set.
- **Removing Developer from a manager + developer who keeps no Admin** (T7, review F7). Same handling as clearing all roles today (`internal/api/handlers_admin.go:172-180`):
  - Holding a setup: refused (409 `has_active_hold`, naming the setup), under the role cell: "Carla Senior holds setup-04. Release or force-release it before removing Developer."
  - Holding nothing: confirmation. Title "Remove Developer from Carla Senior?" Body "Carla Senior will no longer acquire setups and gets no monthly allowance from next month. Their 142 tokens are no longer shown and expire at the end of the month as usual. Their team and team tokens do not change." Buttons "Cancel", destructive "Remove Developer". For a negative balance the body reads: "Carla Senior will no longer acquire setups and gets no monthly allowance from next month. Their balance of −12 tokens is no longer shown and carries into each new month until an admin grants it away. Their team and team tokens do not change." The figures come from the Users list (`balance_tokens`); a debt keeps carrying (R11).
- **Removing every role from a team member** is allowed as today (holding guard unchanged); they stay in the team shown as "No role" (H5).
- **New column "Team"** after Role, 200 px, two lines, names cut at 24 ch with the full name in `title` (review F20): line 1 "Reports to Ana Lead" or "No manager" (muted); for a manager line 2 "Manages 3 · 500 team tokens / month", where 500 is `team.monthly_next_tokens` (what each month starts with); not set (`monthly_set` false): "Manages 3 · monthly team tokens not set". The local admin row: "—".
- **Grant panel** (T5, review F1). The Grant button shows for anyone with own tokens **or** the manager role (so a manager-only person gets one; today it is hidden when the balance is null, `pages/admin-users/index.tsx:304`). In the panel:
  - Sub-line per kind: "Balance 142 · burning 2.0 tokens / h on setup-04" (own) and "Team tokens 120 left of 500 monthly" (manager).
  - **Add to** radio group when the person has both kinds, no default: "( ) Own tokens  ( ) Team tokens". Manager-only: the line "Adds to Ana Lead's team tokens." Own only: nothing (as today).
  - Amount, hint "Negative amounts correct mistakes." (unchanged). For team tokens a negative amount is capped at team tokens left: "Ana Lead has 120 team tokens left. A correction can remove at most 120."
  - Reason (required), as today.
  - "Reset to 300" applies to own tokens only; it is hidden while "Team tokens" is chosen and for a manager-only person.
  - A negative team grant above team tokens left is refused (409 `team_tokens_insufficient`) with the line above, using `details.team_tokens_left`.
  - Notice: "Granted +300 team tokens to Ana Lead." / "Granted +100 tokens to Ana Lead." (existing). The manager sees "Granted" with "Riley Admin: {reason}" in their team tokens ledger.
- **Pre-approved users**: the Role select gains "Manager" and "Manager and developer" (`["manager"]`, `["manager","developer"]`); the Roles column reads "Manager", "Developer, Manager".

```
| User                    | Role                                | Team                       | Tokens left | Burned | Holding  |         |
| Ana Lead                | [x] Developer [ ] Admin [x] Manager | Reports to Carla Senior    |       210   |    90  | setup-04 | [Grant] |
| ana@northwind.example   |                                     | Manages 3 · 500 team tok…  |             |        |          |         |
| Carla Senior            | [ ] Developer [ ] Admin [x] Manager | No manager                 |         —   |     —  |          | [Grant] |
|                         |                                     | Manages 2 · 800 team tok…  |             |        |          |         |

Grant panel, manager + developer:
| Grant tokens to Ana Lead                                  |
| Balance 210 · burning 2.0 tokens / h on setup-04          |
| Team tokens 120 left of 500 monthly                       |
| Add to  ( ) Own tokens  (•) Team tokens                   |
| Amount [ -4500      ]  Negative amounts correct mistakes. |
| Reason (required) [ Mistyped first amount ]               |
| [Grant tokens] [Cancel]                                   |
```

### 5.2 Teams page (`/admin/teams`, new)

**Pinned header** (2026-12-08, owner tweak 4a). The Teams tree pins its header row the same way as My team (§3.2): at 1228 px and wider, not below.

Nav and h1 "Teams". Builds the hierarchy (H1, ask c), sets monthly team tokens (ask f), shows every team.

1. Title row: h1 "Teams"; right, muted: "Only admins change teams. Every change is written to the audit log." (D2)
2. Cards: "Managers" `3` ("2 with team members"); "Monthly team tokens" `1,000` ("this month · 1,300 from Dec 1", review F11); "Not in a team" `14` ("people with a role and no manager").
3. **Teams table** (`aria-label` "Teams"), a tree with the same indent, expander button (2026-12-08, same component as My team), hidden level text, status line, Find a person and Expand/Collapse all as My team. Roots are managers with no manager. Columns:

| Column | Width | Cell |
| --- | --- | --- |
| Person | rest | name (a link-style button for managers: opens Manager details, 5.7); muted line with role words "Manager, Developer"; "No role" badge (H5); "No team members yet" for a manager without any |
| Monthly team tokens | 176 px, right | managers: `500`; a waiting change as a muted second line "800 from Dec 1", shown when `monthly_set` and `monthly_next_tokens` ≠ `monthly_tokens`; others blank |
| Team tokens left | 136 px, right | managers: `120.0` |
| Tokens left | 120 px, right | own tokens, overdrawn in words; "—" for manager-only |
| Actions | 312 px, right | Manager rows: "Add people", "Monthly tokens" (accessible name "Set monthly team tokens for Ana Lead", review F16). Rows with a manager: "Move", "Remove". A manager who also reports to someone: "Add people", "Monthly tokens", and a "More" menu button with "Move" and "Remove from team" (a small keyboard-operable popover; Escape closes; focus returns to the button). |

4. **Not in a team** (h2 "Not in a team · 14"): first 10 rows, then "Show all 14". Columns Person, Role, action "Add to a team". People with a role and no manager who are not managers.

Empty: no managers: "Nobody has the manager role yet. Give it on the Users page, then add people to their team here." ("Users page" linked).

```
+------------------------------------------------------------------------------------------------------+
| Hourglass  My usage  Setups | Admin  Users  [Teams]  Setup inventory  Settings  ...    300 tokens    |
+------------------------------------------------------------------------------------------------------+
| Teams                                 Only admins change teams. Every change is written to the audit |
|                                       log.                                                           |
| [Managers 3]  [Monthly team tokens 1,000 · 1,300 from Dec 1]  [Not in a team 14]                     |
| Find a person [Name or email]   Expand all · Collapse all                                              |
| Person                 | Monthly team tokens | Team tokens left | Tokens left | Actions                |
| v Carla Senior         |                 800 |            420.0 |           — | [Add people] [Monthly tokens] |
|   Manager              |                     |                  |             |                        |
|   v Ana Lead           |                 500 |            120.0 |       210.0 | [Add people] [Monthly tokens] [More v] |
|     Manager, Developer |     800 from Dec 1  |                  |             |                        |
|       Priya N.         |                     |                  |       −12.0 | [Move] [Remove]        |
|       Sam Lee          |                     |                  |        61.0 | [Move] [Remove]        |
|   > Ben Lead           |                   0 |              0.0 |           — | [Add people] [Monthly tokens] [More v] |
|   Dana Dev             |                     |                  |       142.0 | [Move] [Remove]        |
|                                                                                                      |
| Not in a team · 14                                                                                   |
| Person             | Role        |                                          [Add to a team]          |
+------------------------------------------------------------------------------------------------------+
```

### 5.3 Add people (dialog, form kind)

Title "Add people to Ana Lead's team".
- "Find people" search over a scrolling checklist (8 rows tall) of every user with a role except the local admin. Row: checkbox, name (bold), email (muted), status note:
  - "No manager" (muted): selectable.
  - "Now in Ben Lead's team": selectable; when ticked the note becomes bold "Will move from Ben Lead's team" (review F15).
  - "Already in Ana Lead's team": checked and disabled.
  - "Ana Lead reports to them": disabled (cycle, H2). Ana Lead herself: disabled, "This is Ana Lead".
- Summary under the list: "3 people selected. 1 will move from Ben Lead's team." A ticked manager adds "Tom K. is a manager; their team of 4 moves with them."
- Note: "Tokens people already have stay with them. Their previous manager can no longer see them or take tokens back from them."
- Footer: primary "Add 3 people (1 moves)" ("Add 3 people" with no move; "Add people", disabled, at 0), secondary "Cancel".

The request is `{people: [{user_id, expected_manager_id}]}`: each ticked row carries the manager the row showed (null for "No manager").

Errors (alert; selections kept): stale (409 `conflict`, field `people[i].expected_manager_id`): "Prisha R. was moved to another team since you opened this. Nobody was added. The list has been refreshed." (the row's note updates; selections kept); too deep (409 `hierarchy_too_deep`): "Teams can be at most 63 levels deep. Nobody was added."; cycle (409 `hierarchy_cycle`, `details.user_id`, `details.manager_id`) "Carla Senior cannot be in Ana Lead's team, because Ana Lead reports to Carla Senior." (that row becomes disabled); "Ana Lead is no longer a manager, so nobody can be added to their team." (409 `not_a_manager`; primary removed, "Close"); "Priya N. no longer has a role and was not added. Nobody else was added." (409 `conflict`, field `people[i].user_id`; all or nothing; the row leaves the list); other: API message, else "Could not add people. Try again."
Success: toast "Added 3 people to Ana Lead's team." (one: "Added Priya N. to Ana Lead's team."); refetch; Ana Lead's row expanded and scrolled into view.

```
+--------------------------------------------------------------+
| Add people to Ana Lead's team                            [×] |
|--------------------------------------------------------------|
| Find people [pri.......................]                     |
| | [x] Priya N.     priya@northwind.example  No manager      | |
| | [x] Prisha R.    prisha@northwind.example **Will move     | |
| |                                           from Ben Lead's | |
| |                                           team**          | |
| | [~] Carla Senior carla@northwind.example  Ana Lead        | |
| |                                           reports to them | |
| 2 people selected. 1 will move from Ben Lead's team.         |
| Tokens people already have stay with them. Their previous    |
| manager can no longer see them or take tokens back from them.|
|--------------------------------------------------------------|
|                          [Cancel] [Add 2 people (1 moves)]   |
+--------------------------------------------------------------+
```

"Add to a team" (from Not in a team) opens the mirror dialog: title "Add Priya N. to a team", select "Manager" (managers by display name; duplicates read "{name} · {email}"), primary "Add to team". Same errors and toast.

### 5.4 Move (dialog, form kind)

Title "Move Priya N. to another manager". Body "Now in Ana Lead's team." Select "New manager": every manager except the person; the current manager disabled as "Ana Lead (current)"; anyone in the person's own team disabled as "{name} (in Priya N.'s team)"; last option "No manager". Note: "Tokens Priya N. already has stay with them. Ana Lead can no longer see them or take tokens back from them." For a manager: "Their team of 4 moves with them." Footer "Move" / "Cancel". The request is `{manager_id, expected_manager_id}` (the manager the dialog showed). Cycle error (409 `hierarchy_cycle`): "Priya N. cannot report to Tom K., because Tom K. is in Priya N.'s team." Stale (409 `conflict`): "Priya N. has been moved since you opened this. They are now in Ben Lead's team. The list has been refreshed." (or "They now have no manager."); the primary is removed and the button reads "Close". Too deep (409 `hierarchy_too_deep`): "Priya N. cannot report to Tom K.: teams can be at most 63 levels deep." Toast "Moved Priya N. to Ben Lead's team." / "Priya N. now has no manager."

### 5.5 Remove from team (confirmation)

ConfirmDialog (backdrop closes like Cancel). Title "Remove Priya N. from Ana Lead's team?" Body "Priya N. will have no manager. Tokens they already have stay with them, and Ana Lead can no longer see them or take tokens back from them." For a manager: "Their own team stays with them." Buttons "Cancel", destructive "Remove from team". The request is `{manager_id: null, expected_manager_id}`. Toast "Removed Priya N. from Ana Lead's team." If already gone (409 `conflict`, field `expected_manager_id`): "Priya N. is no longer in Ana Lead's team. The list has been refreshed." and "Close" only.

### 5.6 Monthly team tokens (dialog, form kind; ask f)

Title "Monthly team tokens for Ana Lead".
- Field "Team tokens each month", `inputMode="decimal"`, prefilled: empty when `monthly_set` is false (never set, also after T6 and a re-grant of Manager), else the stored amount (`monthly_tokens`). Hint: "Unassigned team tokens expire at the end of each month and refill to this amount." plus, when Ana Lead has a manager (review F11): "They are new tokens each month; they do not come out of Carla Senior's team tokens."
- Live line by case (T2), chosen from `credits_now_if_saved` (the API's answer, R5, O3):
  - `credits_now_if_saved` true and the amount above 0 (a first amount, also for a re-made manager): "Ana Lead gets 500 team tokens now, and 500 at the start of each month."
  - False (an amount exists): "From Dec 1. This month Ana Lead keeps the 120 team tokens they have left."
  - Change already waiting (muted, above the field): "800 from Dec 1 is waiting. Saving replaces it."
  - Setting 0: "From Dec 1 Ana Lead gets no team tokens. This month's 120 stay until the month ends."
- Muted note, always: "To add or remove team tokens this month, use Grant on the Users page." ("Grant on the Users page" links to Users with the panel open for this person.) Review F1 also proposed a checkbox here to apply the difference now; not adopted (one mechanism, see Review response).
- Footer "Save" / "Cancel".
- Validation: empty "Enter a number of tokens. Enter 0 for none."; negative "Enter 0 or more."; more than three decimals "Use at most three decimals."; server limit: server's message. Error "Ana Lead is no longer a manager." (primary removed).
- Toast, chosen from the response: `credited_now_tokens` above 0 → "Ana Lead now has 500 team tokens, and gets 500 each month."; otherwise "Ana Lead's monthly team tokens change to 800 from Dec 1." (the date is `applies_from`). The "no longer a manager" error is 409 `not_a_manager`.

```
+--------------------------------------------------------------+
| Monthly team tokens for Ana Lead                         [×] |
|--------------------------------------------------------------|
| Team tokens each month                                       |
| [ 800                      ]                                 |
| Unassigned team tokens expire at the end of each month and   |
| refill to this amount. They are new tokens each month; they  |
| do not come out of Carla Senior's team tokens.               |
| From Dec 1. This month Ana Lead keeps the 120 team tokens    |
| they have left.                                              |
| To add or remove team tokens this month, use Grant on the    |
| Users page.                                                  |
|--------------------------------------------------------------|
|                                         [Cancel] [Save]      |
+--------------------------------------------------------------+
```

### 5.7 Manager details (admin, read-only dialog; review F21)

Opened from a manager's name on Teams. Title "Ana Lead". Shows the Team tokens left card figures and breakdown (as §3.1), "Reports to Carla Senior", "3 direct reports · 5 team members", and the manager's Team tokens ledger (the §3.6 component, with Month select and paging; Type cells read from the manager's side, e.g. "Assigned to Ana Lead" instead of "Assigned to you", "Ana Lead assigned" instead of "You assigned"). Footer "Grant…" (goes to Users with the panel open) and "Close".

### 5.8 Settings: take-back setting

New card **"Managers"** in the left column, after "Allowance and timing" (`pages/admin-settings/index.tsx:333`), saved with "Save changes". Labels and help per review F12, with B6 revised (team tokens are never treated as allowance); no personal names (review F12); the 300 is the deployment's own allowance from the settings response.

```
+---------------------------------------------------------+
| Managers                                                |
| Managers can take back                                  |
| (•) Only what they assigned, if still unspent           |
|     A manager who assigned 50 tokens can take back up   |
|     to 50 the person has not spent. The monthly         |
|     allowance of 300 counts as spent first, so it is    |
|     never taken.                                        |
| ( ) Anything their team has left this month             |
|     A manager can take back any unspent tokens from     |
|     people in their team, including the monthly        |
|     allowance of 300.                                   |
| Either way, a manager takes back from another manager's |
| team tokens only what they assigned into them.          |
| Applies to the next take-back.                          |
+---------------------------------------------------------+
```

Radio group with legend "Managers can take back"; default after upgrade the first option (B3). The page's title note "Changes apply from the next poll, never retroactively" stays; the card's own last line states its timing. The saved notice is unchanged.

### 5.9 Audit log

No page change. New action names (backend's choice) appear in the action column and work in the existing exact-name filter.

---

## 6. Developer's view (a team member)

### 6.1 My usage

- Under h1, muted, when the person has a manager: "Your manager is Ana Lead." (V3)
- **Tokens left** sub-line keeps its existing parts and adds two, only when non-zero (direction rule, §1): "of 300 allowance + 40 granted + 50 assigned to you − 20 taken back from you · 12 carried over". "+ N granted" stays always shown (unchanged).
- Under value 2 only, for a person with a manager, a muted line in the same card (review F12): "Your manager can take back unspent tokens, including your allowance."
- **Take-back notice** (V5, review F9): an info alert under the title row while the latest take-back from this person in the current month is less than 7 days old: "Ana Lead took back 20 tokens on Nov 18: rebalancing." One alert, the latest only; nothing to dismiss; it ends after 7 days or at month end. This is the only notice; no email or hook is added for it (V5).

### 6.2 Ledger rows (My usage)

| Type | Detail | Amount |
| --- | --- | --- |
| Assigned to you | "Ana Lead: release week" (reason left out when empty) | + |
| Taken back from you | "Ana Lead: rebalancing" (reason always present, B7) | − |

The Detail follows the existing "{actor}: {reason}" of Grant (`pages/usage/index.tsx:47-51`). When the actor is not the person's direct manager (review F17): "Carla Senior (Ana Lead's manager): Q4 push"; two or more levels up: "Carla Senior (above Ana Lead): Q4 push", one short phrase at any depth.

### 6.3 What a team member never sees

Other members' figures, their manager's team tokens, or which take-back value is set (beyond the value-2 line in 6.1). A person who is not a manager has no "My team" item.

### 6.4 Setups for a manager + developer who is out of tokens (review F8)

When the acquire block is `insufficient_tokens` and the person is also a manager, the existing reason ("Your balance is zero or below, so you cannot acquire setups.", `pages/setups/index.tsx:48`) gains: " Team tokens cannot be used on your own setups; ask Carla Senior or an admin." (with no manager: "ask an admin").

---

## 7. Setups page for a manager-only person (ask a)

- The page is shown (nav "Setups"): a manager sees what is held, by whom, and the cost, as every role can today (SPEC roles table).
- **No action column**, exactly as for the local admin (`pages/setups/index.tsx:312-313`): no Acquire, no Release (a manager-only person holds nothing).
- An info alert under the title row, before the filters (review F18): "Your role (manager) does not acquire setups. You can see every setup and who holds it; the people in your team acquire their own."
- Why no disabled Acquire buttons: a disabled primary button on every free row reads as "blocked for now" (the zero-balance case); this is permanent. Removing the column matches the local admin and keeps the stated widths.
- Manager + developer, manager + admin: the page is exactly as for a developer / admin (R2), plus 6.4.

```
| Setups                                            9 of 11 setups deployed · 2 free |
| (i) Your role (manager) does not acquire setups. You can see every setup and who    |
|     holds it; the people in your team acquire their own.                          |
| State [All states v]  Label selector [....................] [Filter]               |
| Setup          | State     | Held by            | Cost (tokens / h)                 |
| setup-01       | Deployed  | Sam Lee · 5 d 2 h  | 8.0 now · up to 12.0              |
| setup-05       | Free      |                    | 2.0 now · up to 3.0               |
```

---

## 8. Narrow widths

- **Top bar**: wraps as today. The balance wraps as one unit; below 480 px it shows two lines "142 tokens" / "420 team tokens".
- **Stat cards**: the existing auto-fit grid (min 220 px) stacks them; the Team tokens left breakdown wraps.
- **My team and Teams tables**: below their natural width the table scrolls inside its own scroller, never the page (the UI-20 rule). The Person column is sticky on the left inside the scroller. Indent drops to 12 px per level below 720 px.
- **Toolbar**: the four-button switch wraps to two rows below 600 px; the search box is full width below 480 px.
- **Dialogs**: D101 Modal, full width minus 16 px gutters; radio options and checklist rows wrap; the footer stays in view.
- **Micro bar strip**: fixed 112 × 24 px at every width (inside the scroller).

---

## 9. Traceability

### 9.1 Asks a–f

| Ask | Satisfied by |
| --- | --- |
| a) Manager cannot deploy setups | §7 (no action column, info line); §2 (manager-only has no My usage); §6.4 |
| b) Extra tokens assigned to reportees | §3.1 Team tokens left card; §4.1 Assign; §4.2 Take back; §3.6 team tokens ledger; §6.1–6.2; §5.1 Grant to team tokens (T5) |
| c) Admin creates the hierarchy | §5.2 Teams; §5.3 Add people; §5.4 Move; §5.5 Remove; §5.1 Team column |
| d) Manager sees tokens left, burning now, projected run-out, tokens per day | §3.2 columns, sorted by clicking a column header; §3.3 strips; §3.5 Person details |
| e) Manager under manager; senior sees whole tree, assigns anywhere in it | §3.2 nested tree at any depth, flat views with "in X's team", Managers view; Assign on every row; §5.2 |
| f) Admin sets start-of-month tokens per manager | §5.6; §5.2 column and card; §5.1 notice after giving the role |

### 9.2 RULES.md

| Rule | Screen |
| --- | --- |
| R1 roles as a set | §5.1 Manager checkbox; §2.2 |
| R2 manager does not acquire | §7; §2.1; §6.4 |
| T1 two balances; manager-only none shown | §2.1 top bar; §3.2 "—"; §2.2 `/usage` alert |
| T2 monthly amount, 0 until set, next-month change, first credited now | §5.6 live lines; §3.7 "not set" state; §5.2 "800 from Dec 1"; §3.6 "first amount" row |
| T3 expire and refill | §3.1 note; §3.6 Expired, Monthly team tokens |
| T4 allowance kept, top-up | §6.1 sub-line |
| T5 admin adds to or corrects team tokens mid-month, reason required, manager-only too | §5.1 Grant panel; §5.6 note; §3.6 Granted row |
| T6 team tokens expire when the role is removed, monthly amount to 0 | §5.1 confirmation; §3.6 Expired "manager role removed" |
| T7 removing Developer from manager + developer | §5.1 refusal and confirmation |
| H1 only admins change the hierarchy | §5.2–5.5; §3.7 empty state points to admin |
| H2 one manager, a manager, no cycles, optional | §5.3 disabled rows and cycle message; §5.4 |
| H3 tree at any depth | §3.2, §5.2 |
| H4 manager role removal refused with members | §5.1 |
| H5 no-role member stays in the team | §3.2 "No role" badge, no actions; §5.2 badge; §5.1 |
| A1 assign anywhere in the tree | §3.2 Assign on every row |
| A2 own vs team tokens, choose when both, never self | §4.1 Add to; §3.1 note; §6.4 |
| A3 cannot exceed; reason optional | §4.1 |
| B1 / B2 values | §5.8; §4.2 why-lines |
| B3 two values, default 1 | §5.8 |
| B4 allowance counted as spent first | §4.2; §5.8 |
| B5 returns to taker; whole tree; own assignments only under value 1; current month | §4.2 toast and why-lines; §3.1 no month picker |
| B6 (revised) team tokens never treated as allowance | §4.2 team tokens why-line; §5.8 last line |
| B7 reason required for take-back | §4.2 Reason (required) and error |
| V1 four figures | §3.2, §3.3 |
| V2 burning names setups; sub-manager team tokens; structure visible | §3.2 columns, "120 team tokens left", Managers view |
| V3 manager named; no view outside the tree; admin sees all | §3.1, §6.1, §6.2; §5.2, §5.7 |
| V4 manager + developer lands on My usage | §2.2 |
| V5 take-back visible on My usage, no new notification system | §6.1 notice; §6.2 ledger |
| D1 admin powers | §5.1–5.8 |
| D2 audit | §5.2 note; §5.9 |
| U1 nothing changes for existing users | §2.2 landing unchanged; §6.1 existing parts kept; checkboxes appended |
| U2 v1.6.1 fixture | backend; no screen |
| U3 mixed old/new UI and API | §10 compatibility |

---

## 10. What the UI needs from the API

Names are those of `tasks/05-backend-design/BACKEND.md` section 7 (its section 7.5 maps each screen to endpoint and fields). The UI formats and never sums (UI-1).

**Reads.**
1. **Session** (`GET /session`): `roles` may include `manager`. No new field.
2. **Me** (`GET /me`): `balance_tokens` (null for manager-only and for the local admin) with `has_own_tokens`; `team_tokens.left_tokens` (null for non-managers); `assigned_to_you_tokens` and `taken_back_from_you_tokens` (this month); `manager` (`{id, display_name}` or null); `can_acquire` false with `cannot_acquire_reason` `no_acquire_role` for manager-only; `latest_takeback` (`actor_name`, `actor_relation`, `amount_tokens`, `at`, `reason`; the 7-day window is the API's) for the notice; `manager_can_take_back_allowance` for the value-2 line.
3. **My team** (`GET /team`, one request, polled every 60 s):
   - `viewer` (`manager`, `has_own_tokens`), `period`, `period_ends_at`, `dates[]`, `take_back_mode`.
   - `team_tokens`: `left_tokens`, `monthly_set`, `monthly_next_tokens`, `refill_at`, and `parts` (monthly, granted, assigned to you, taken back from you, assigned by you, taken back by you) for the breakdown.
   - `cards`: `burn_per_hour_tokens`, `people_holding`, `setups_held`, `member_count`, `direct_report_count`, `sub_teams` (names for the sub-line).
   - `members[]` in By manager order: id, `display_name`, `email`, `manager_id`, `depth`, `roles`, `has_own_tokens`, `is_manager`, `has_no_role`, `tokens_left`, `overdrawn`, `burn_per_hour_tokens`, `burning[]`, `projection`, `projected_runout_at`, `days` (per-day debits, average, highest, total), `team` for managers (`left_tokens`, `monthly_set`, `monthly_tokens`, `monthly_next_tokens`, `direct_report_count`, `member_count`, `you_assigned_net_tokens`), `this_month` (allowance, granted, `assigned_to_them` and `taken_back_from_them` split by actor, `you_assigned_tokens`, `you_took_back_tokens`), `take_back.{own,team}` (`max_tokens`, `reason_code`).
4. **Person details**: the same `members[]` entry; there is no separate request.
5. **Team tokens ledger** (`GET /team/ledger`, and `GET /admin/teams/{id}/ledger` for an admin): paged like `/me/ledger`; `entries` with `type` (`monthly`, `grant`, `assignment`, `takeback`, `expiry`), `counterpart`, `kind`, `actor_name`, `reason`, `amount_tokens`, `balance_after_tokens`, `first_amount`; `available_periods`.
6. **Teams (admin)** (`GET /admin/teams`): `cards`, `people[]` (every manager and everyone with a manager: id, name, email, roles, `manager_id`, `has_no_role`, `tokens_left`, `overdrawn`, `team` with `monthly_set`, `monthly_tokens`, `monthly_next_tokens`, `credits_now_if_saved`, counts and `team_tokens`), `not_in_team[]`.
7. **Users list (admin)** (`GET /admin/users`): per user `has_own_tokens`, `manager`, and for managers `team` (direct-report count, monthly amounts, `left_tokens`); the Add people checklist walks ancestors from `manager` in the browser.
8. **Settings**: `manager_take_back` (`assigned_only`, `anything_left`).
9. **Pre-approvals**: `manager` accepted in roles.

**Actions.**
1. **Assign** (`POST /team/assignments`): `{user_id, kind, amount_tokens, reason?}`. Errors: 409 `team_tokens_insufficient` (`details.team_tokens_left`), `kind_unavailable`; 404 `not_found` (not in the team); 403 `forbidden` (no longer a manager); 400 `validation` (self, reason too long). The response is the transfer only; the UI refetches `/team`.
2. **Take back** (`POST /team/takebacks`): `{user_id, kind, amount_tokens, reason, seen_mode?}`; `seen_mode` is the `take_back_mode` the dialog showed and applies to own tokens only. Errors: 409 `exceeds_max` (`details.max_tokens`, `mode`), `nothing_to_take_back` (`details.reason_code`, `mode`), `setting_changed` (own tokens only; `details.max_tokens`, `mode`, `reason_code`), `kind_unavailable`; 404; 403; 400 `validation` (reason missing). The response is the transfer only.
3. **Admin grant** (`POST /admin/users/{id}/grants` with `kind`: `own` or `team`): negative team amounts capped at team tokens left (409 `team_tokens_insufficient`); reason required; works for a manager-only person.
4. **Add people** (`POST /admin/teams/{id}/members`): `{people: [{user_id, expected_manager_id}]}`, all or nothing. Errors: 409 `hierarchy_cycle` (`details.user_id`, `manager_id`), `hierarchy_too_deep` (`details.max_depth`), `not_a_manager`, `conflict` (field `people[i].expected_manager_id`: moved meanwhile; `people[i].user_id`: no role). Response `{added, moved}`.
5. **Move and Remove** (`PUT /admin/users/{id}/manager`): `{manager_id, expected_manager_id}`; Remove sends `manager_id: null`. Errors: 409 `hierarchy_cycle`, `hierarchy_too_deep`, `not_a_manager`, `conflict` (field `expected_manager_id`: moved meanwhile, `details.current_manager_id`), `local_admin_protected`.
6. **Set monthly team tokens** (`PUT /admin/teams/{id}/monthly-tokens`): the response carries `credited_now_tokens`, `applies_from`, `monthly_set`, `monthly_tokens`, `monthly_next_tokens`.
7. **Set roles** (`PUT /admin/users/{id}/roles`): accepts `manager`; refuses removing it while the person has direct reports (409 `has_team_members`, `details.direct_report_count`); refuses removing Developer from a manager + developer without Admin who holds a setup (409 `has_active_hold`, naming the setup). There is no dry run: the T6 and T7 confirmations read their figures (`team.left_tokens`, `balance_tokens`) from the Users list.
8. **Save settings**: includes `manager_take_back`; absent keeps the stored value.

**Compatibility (U3).**
- **Old UI, new API.** A manager-only person landing on the old My usage: `/me` answers (not 403) with a null balance and `has_own_tokens` false; the old page already hides cards then (`pages/usage/index.tsx:156`). The old Setups page disables Acquire from `can_acquire`, which is false with a reason.
- **Old Users page.** The v1.6.1 Users page keeps roles it does not show, so it cannot drop `manager` unless its data is stale. No backend guard; the release note says to finish upgrading both images before editing roles.
- Old My usage builds the ledger Type cell by capitalising the raw type (`pages/usage/index.tsx:36-37`); the new types `assignment` and `takeback` read acceptably ("Assignment", "Takeback"). The new UI builds the direction phrases of §1 itself from `type`, the sign of the amount and `actor_relation`; there is no display-label field.
- **New UI, old API**: missing fields hide the new items (no My team without `manager`; no Team column; no Managers card in Settings; Grant panel as today).

---

## 11. Settled

The owner settled all four open items at the go-ahead (`DECISIONS.md`). Nothing is open.

1. **Removing Developer from a manager + developer (T7).** Confirmed as designed in §5.1: refused while a setup is held; otherwise own tokens are no longer shown, no allowance from next month; a positive balance expires at month end as usual and a debt keeps carrying into each new month until an admin grants it away.
2. **Take-back notice on My usage (V5).** 7 days, latest take-back only (§6.1).
3. **Old Users page during an upgrade (U3).** No backend guard; the release note says to finish upgrading both images before editing roles (§10).
4. **Past months on My team.** No month picker; past team tokens are in the ledger's month select (§3.1).

### Deviations from `docs/ui-notes.md`, stated

1. New dialogs use the D101 `Modal`; the existing Grant flow stays a side panel (`ui-notes.md` "Side panel"). D101 is the newer rule, and a side panel beside a 6-column tree table would squeeze it below 1280 px.
2. The team tables have a sticky Person column inside the scroller at narrow widths; no existing table does. With indentation and six columns, names would otherwise scroll away from the actions.
3. Micro bar strips are a new chart size, following the existing chart's colours and drawing rules, with an accessible name carrying the numbers.
4. The top bar can show two balance figures; `ui-notes.md` Shared item 4 describes one. Same weight, no new colour.
5. The Settings title note says changes apply from the next poll; the Managers card states its own timing.
6. The Teams page "More" menu is a new small component (no existing menu button); used only where a row has four actions, so the action column keeps its width.

---

## 12. Review response

| Finding | Decision | What changed |
| --- | --- | --- |
| F1 blocker: no mid-month correction or top-up | Accepted (T5) in part | §5.1 Grant panel adds "Add to: own / team tokens", shows Grant for manager-only, negatives capped at team tokens left, reason required; §3.6 "Granted" row; §5.6 note links to Grant. **Rejected** the extra checkbox in Monthly team tokens ("also change this month by the difference"): two mechanisms for one job, and the Grant reason would be skipped. |
| F2 "Assigned" in both directions | Accepted | §1 direction rule; phrases "You assigned", "You took back", "Assigned to you", "Taken back from you" everywhere; ledger column "Balance". The reviewer's "Received" / "Taken by your manager" were replaced by the same rule so the two ledgers share one set of words. |
| F3 card does not add up | Accepted | §3.1 full breakdown from API fields; §10 item 3 |
| F4 no burn-rate sort | Accepted | §3.2 sort by the Burning now column header, and hidden status line |
| F5 disabled Take back everywhere | Accepted | §3.2 Take back always enabled; §4.2 read-only state with reason codes; §10 reason codes |
| F6 sub-managers' team tokens hard to see | Accepted | §3.2 "Managers" view; "120 team tokens left" with unit |
| F7 removing Developer | Accepted, adjusted to T7 | §5.1 refusal while holding; confirmation wording follows today's behaviour, not "expire now"; §11 item 1 (confirmed; a debt keeps carrying) |
| F8 own vs team tokens for a manager + developer | Accepted | §3.1 note; §6.4 Setups reason addition |
| F9 developer not told of take-back | Accepted (V5) | §6.1 7-day notice; hook event dropped (V5: no new notification system) |
| F10 reason required for take-back | Accepted (B7) | §4.2 field and error |
| F11 independence of monthly amounts | Accepted | §5.6 hint; §5.2 card sub-line |
| F12 setting wording and effect | Accepted | §5.8 labels and help without names, B6 line; §6.1 value-2 line |
| F13 screen-reader structure | Accepted | §3.2 hidden level text and status line; also on Teams |
| F14 who assigned what | Accepted | §3.5 per-actor split |
| F15 accidental moves | Accepted | §5.3 bold "Will move…", "(1 moves)" in the button |
| F16 "Set monthly" label | Accepted | "Monthly tokens" with a full accessible name |
| F17 actor above the direct manager | Accepted, simplified | §6.2 "(Ana Lead's manager)" one level up, "(above Ana Lead)" deeper |
| F18 Setups alert wording | Accepted | §7 |
| F19 units and run-out basis | Accepted | "avg 12.4 / day"; note on the 24-hour rate |
| F20 wireframe and widths | Accepted | §3.4 ledger sample consistent with value 1; actions 216 px; Users Team column 200 px |
| F21 admin view of a manager's ledger | Accepted | §5.7 Manager details |
| Coverage: Q8 old Users page | Withdrawn: the v1.6.1 page keeps roles it does not show (backend review R2) | §10 compatibility; §11 item 3 |
| O1–O6 | Settled by RULES.md T5, B6, B7, T7, V4, V5 | applied as above |
