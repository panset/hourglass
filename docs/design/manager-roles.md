# Change request: manager roles, teams and team tokens

Status: designed and built on the branch `manager-roles` (2026-12-07, from `main` at `91982db`, which is v1.6.1), for release `v1.7.0` (the number is confirmed by the owner); merged and published only when the release steps have run. The decisions taken are D106 to D115 in `docs/decisions.md`. Owner-directed. The name Northwind and every person in the examples are invented.

This document is the contract for the feature: the owner's asks, the rules, the requirement ids (MGR-1 to MGR-13 and UPG-4) that tests cite, the data model in brief, the API, the take-back formula and the upgrade notes. It describes what the code does; a number in brackets such as (R2) refers to a rule in `.orchestrator/manager-roles/RULES.md`. `docs/SPEC.md` was not edited; D115 lists the edits its source needs.

## The asks

The owner's words, lettered as in the request:

- (a) A manager cannot deploy setups.
- (b) A manager can have extra tokens which they can assign to their reportees.
- (c) An admin creates a hierarchy, by adding reportees to a manager.
- (d) A manager can view usage (tokens left, burning now, projected run-out, tokens per day) for their reportees.
- (e) A manager can report to another manager. The senior manager sees the entire tree under them, and can assign their extra tokens to any member in the tree directly.
- (f) An admin can assign each manager's start-of-month tokens individually.

The owner's answers to four questions: "deploy" means acquire, and one person may be manager and developer; unassigned team tokens expire at month end and the pool then refills to the amount the admin set; reportees keep the normal monthly allowance, with team tokens on top; whether a manager can take tokens back is an admin setting (two values, below).

## Rules

- **Roles.** `manager` is a third role, in the same per-person set as `developer` and `admin`. Only `developer` and `admin` can acquire a setup, so a manager-only user cannot (`internal/store/users.go:32`, `internal/holds/holds.go:185`). A manager-only user has no own tokens and no monthly allowance.
- **Two kinds of tokens.** A person's own tokens are what exist today: the monthly allowance, burned by holds. A manager's team tokens are a separate pool that holds never burn. The API calls them `team_tokens`.
- **Teams.** Only an admin changes the hierarchy. A person reports to at most one manager, who holds the role. There are no cycles and a chain is at most 63 lines long. A manager's team is everyone below them at any depth. A person need not have a manager.
- **Role changes.** The manager role cannot be removed from someone who still has direct reports. Removing it expires their unassigned team tokens at once and deletes their monthly amount. A team member who loses all roles stays in the team, shown as having no role, until an admin removes them.
- **Monthly team tokens.** An admin sets each manager's start-of-month amount. Never set counts as 0. The first amount set for a manager is credited at once; a later change applies from the next month start. An admin can also add to or correct a manager's team tokens in the current month, with a reason, for a manager-only user too.
- **Month end.** The unassigned part of a manager's team tokens expires and the pool refills to the admin's amount. Tokens already assigned live in the person's own balance and expire with it.
- **Assigning.** A manager assigns from their team tokens to anyone in their team, at any depth, directly, never to themselves, and never more than they have left. If the person is a developer the tokens go to their own tokens; if a manager, to that manager's team tokens; if both, the manager chooses. A reason is optional.
- **Taking back.** An admin setting, `manager_take_back`, has two values; see [The take-back formula](#the-take-back-formula). A take-back needs a reason, and returns the tokens to the team tokens of the manager who takes them back. Transfers made before an in-period expiry of the sub-manager's team tokens (the manager role removed) or an in-period reset of a person's own tokens do not count (D117).
- **Seeing.** For each person in their team a manager sees tokens left, burning now (the setups held), projected run-out and tokens per day, and for a sub-manager their team tokens left, and for anyone with people under them what that team burns (`team_burn`, D119). A manager sees nobody outside their team, and another manager who is not the viewer, in the viewer's tree or above the viewer is shown only as "Another manager", with no id (D116). A person sees who their manager is, and their ledger names assignments and take-backs with the manager's name. A person sees the latest take-back on My usage until 7 days have passed or the month ends, whichever comes first.
- **Audit.** Hierarchy changes, amounts, assignments, take-backs and grants are written to the audit log.

## Requirements

- **MGR-1** The `manager` role; roles stay a set; acquiring needs `developer` or `admin`.
- **MGR-2** Teams: admins only; one manager each; the manager holds the role; no cycles; chains at most 63 lines; placed people are active and have a role; a member without a role stays; a stale dialog (the expected current manager no longer matches) is refused with nothing written.
- **MGR-3** Role-change guards: the manager role stays while anyone reports to the person; removing it expires the team tokens and deletes the amount; a hold blocks removing the roles that let the person hold it.
- **MGR-4** Monthly team tokens: never set against set to 0; a change applies next month; the first amount is credited at once, also after the role was removed and given back.
- **MGR-5** Month end for team tokens: expiry and refill; idempotent; missed months replayed; run inline on team actions.
- **MGR-6** Assign.
- **MGR-7** Take back: the setting, the formula, reason codes, a reason required; transfers before an in-period expiry or reset do not count.
- **MGR-8** Transfers are atomic, conserve tokens and are append-only; the ledger entry types `assignment` and `takeback`.
- **MGR-9** The team view reads its figures in a fixed number of statements, however large the team.
- **MGR-10** Visibility: the tree only; other managers outside the viewer's view are "Another manager" with no id; the manager line; the take-back notice; `team_burn` per member.
- **MGR-11** An admin grant to a manager's team tokens.
- **MGR-12** Manager-only users have no own tokens and no allowance.
- **MGR-13** Audit actions.
- **UPG-4** A database written by v1.6.1 upgrades with no manual step and nothing changes for existing users; a failed upgrade leaves a database v1.6.1 starts on.

## Data model in brief

One migration, `internal/store/migrations/0009_manager_roles.sql` (D108).

- `user_roles` is copied so that its CHECK accepts `manager`; every row is kept.
- `reporting_lines (user_id PRIMARY KEY, manager_id, created_by, created_at)`: one row per person who has a manager.
- `manager_monthly_tokens (user_id PRIMARY KEY, amount_mt, ...)`: a row exists once an admin has set an amount, even 0.
- `transfers`: one row per assignment or take-back (period, direction, kind `own` or `team`, manager, member, amount, reason). Append-only.
- `team_token_ledger`: a manager's team tokens, entry types `monthly`, `grant`, `assignment`, `takeback`, `expiry`. Append-only. A manager's tokens left is the sum for the month.
- `ledger` is copied to add `transfer_id` and the two new entry types; every row, id, index and trigger is kept.

Amounts are stored in milli-tokens and shown in tokens. A person's own tokens use the existing `ledger` and `users.balance_mt`.

## API

All additive. Routes marked manager need an active user with the manager role; an admin without that role gets 403 `forbidden`.

| Route | Who | What it does |
| --- | --- | --- |
| `GET /api/v1/team` | manager | The team: cards, each person's figures (including `team_burn`, what the people below them burn), sub-teams |
| `GET /api/v1/team/ledger` | manager | The manager's team token ledger |
| `POST /api/v1/team/assignments` | manager | Assign `amount_tokens` to `user_id`, `kind` `own` or `team`, optional `reason` |
| `POST /api/v1/team/takebacks` | manager | Take back; `reason` required; optional `seen_mode` (own tokens) |
| `PUT /api/v1/admin/users/{id}/manager` | admin | Set or clear a person's manager (`manager_id`, `expected_manager_id`) |
| `GET /api/v1/admin/teams` | admin | Every manager's team tokens and the people in no team |
| `GET /api/v1/admin/teams/{id}/ledger` | admin | One manager's team token ledger |
| `POST /api/v1/admin/teams/{id}/members` | admin | Add people (`people[].user_id`, `expected_manager_id`) |
| `PUT /api/v1/admin/teams/{id}/monthly-tokens` | admin | Set the start-of-month amount |

Changed routes, additive only. `GET /me` gains `has_own_tokens`, `assigned_to_you_tokens`, `taken_back_from_you_tokens`, `manager`, `team_tokens`, `latest_takeback` and `manager_can_take_back_allowance`, and `cannot_acquire_reason` may be `no_acquire_role`. `GET /me/ledger` entries may be `assignment` or `takeback`, with `actor_relation`. `AdminUser` gains `has_own_tokens`, `manager` and `team`. `POST /admin/users/{id}/grants` takes an optional `kind` (`own` or `team`); `.../reset` answers 409 `no_own_tokens` for a manager-only user; `PUT .../roles` accepts `manager`; `GET` and `PUT /admin/settings` carry `manager_take_back`; pre-approvals and the users file accept `manager`. New 409 error codes: `team_tokens_insufficient`, `exceeds_max`, `nothing_to_take_back`, `setting_changed`, `kind_unavailable`, `has_team_members`, `hierarchy_cycle`, `hierarchy_too_deep`, `not_a_manager`, `no_own_tokens`. `api/openapi.yaml` is the reference for every shape.

## The take-back formula

All amounts for the current month. `bal(U)` is the person's own balance; `left(N)` is a sub-manager's team tokens left; `net(M, U, kind)` is what manager M assigned to U of that kind this month minus what M took back.

| Kind | `assigned_only` (default) | `anything_left` |
| --- | --- | --- |
| Own tokens | `max(0, min(net, bal(U)))` | `max(0, bal(U))` |
| Team tokens of a sub-manager | `max(0, min(net, left(N)))` | the same |

The person's own allowance counts as spent first, so what remains of M's assignment is the balance left, capped by `net`. A negative balance gives 0. A senior manager takes back only what they assigned themselves; a sub-manager's monthly team tokens and admin grants are never reachable (`internal/ledger/team.go:168`).

**Example 1, the owner's case.** The allowance is 300. Carla Senior assigns 50 to Sam Lee, who has spent nothing: `bal` is 350 and `net` is 50, so under either value Carla can take back 50. She takes back 50 with the reason "rebalancing". Sam has 300 again, Carla's team tokens rise by 50, and her next maximum is 0 (`already_taken_back`). If Sam had spent 320 first, `bal` is 30, and the maximum is `min(50, 30) = 30` under `assigned_only`, and 30 under `anything_left`.

**Example 2, a chain.** Carla Senior manages Ana Lead, who manages Priya N. Carla assigned 50 and Ana assigned 30 to Priya, who has spent 310, so `bal` is 70. Under `assigned_only` Carla's maximum is 50 and Ana's is 30; if Carla takes 50 first, Ana's becomes 20 (first request served first). Had Carla assigned nothing, her maximum is 0 (`never_assigned`). Under `anything_left` both maximums are 70, because the whole balance is reachable.

## Upgrade notes

Upgrading from the published v1.6.1 images needs no manual step and changes nothing for existing users, balances, roles, settings or API clients (UPG-4). The steps an operator takes are in `docs/deploying.md`, "Upgrading to v1.7.0".

- **Nothing changes until an admin acts.** Until someone is given the Manager role, a team is built and monthly team tokens are set, nobody can reach the manager routes (they answer 403 to anyone without the role), the admin team routes list no teams, and every existing response differs only by added fields.
- **Rolling back after a successful upgrade needs the pre-upgrade backup.** An older binary refuses schema version 9. Remove `manager` from a pre-approved users file first: a v1.6.1 binary appears to refuse an entry with a role it does not know at start (inference from the design review; not run).
- **`period.closed`.** Its `users` count is the number of people for whom a row was written. On v1.6.1 data every role holder gets one, so the count does not change; a manager-only user with no team tokens adds nothing.
- **Mixed images.** In split mode a v1.6.1 UI against the new API, and the reverse, are meant to keep working (the new fields are optional in the UI's types; an older Users page keeps roles it does not show). Upgrade both images before editing roles.
