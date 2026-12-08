# Manager roles — product rules (single source for designers and builders)

**2026-12-07: the owner confirmed every [default] below at the go-ahead checkpoint. All rules are now
fixed. Builders do not reopen them; a rule that proves unworkable is reported as `blocked`.**

Status of each rule: **[owner]** = the owner said so (ask a–f or a clarifying answer on 2026-12-07);
**[default]** = the orchestrator's working assumption, to be confirmed at the go-ahead checkpoint. A
designer who finds a default unworkable says so in "Open questions" rather than silently changing it.

Background facts are in `tasks/01-map-domain/RESULT.md` and `tasks/02-map-ui-release/RESULT.md`.

## Roles
- R1 [owner] New role `manager`. Roles stay a set per user: one person may be manager + developer, and
  manager + admin.
- R2 [owner] The manager role does not let anyone acquire ("deploy") a setup. [default] Acquiring needs
  the `developer` or `admin` role, i.e. exactly the people who can acquire today; a manager-only user
  cannot acquire and the UI does not offer it.

## Two kinds of tokens for a manager
- T1 [owner] Because a manager may also be a developer, a manager has two separate balances:
  - **personal tokens**: what exists today (global monthly allowance, burned by holds). [default] Only
    users who can acquire (developer or admin) get the personal allowance; a manager-only user has no
    personal balance and is not shown one.
  - **manager's pool** (working name; the UX designer picks the user-facing word): tokens the manager
    can hand out. Never burned by holds.
- T2 [owner] Admin sets the pool's start-of-month amount for each manager individually (ask f).
  [default] It is 0 until the admin sets it. [default] A change applies from the next month start, as
  the global allowance does today; the first amount set for a manager who has none yet is credited
  immediately.
- T3 [owner] At month end the unassigned part of the pool expires and the pool refills to exactly the
  amount the admin set. Tokens assigned to a reportee live in the reportee's balance and expire with it.
- T4 [owner] Reportees keep their normal global monthly allowance. Manager tokens are a top-up on top.
  Nothing changes for existing users.

- T5 [default, added after the UX review, which found no way to fix a mistyped amount or top up a
  manager mid-month] An admin can add to or correct a manager's pool in the current month, with a
  required reason, the same way an admin grants or corrects personal tokens today. This must work for a
  manager-only user too.
- T6 [default] When the manager role is removed (allowed only once they have no reportees, H4), the
  unassigned pool expires at once and the start-of-month amount goes to 0.
- T7 [default] When the developer role is removed from someone who is manager + developer, their
  personal balance is treated exactly as it is today for any user who stops being able to acquire; the
  pool and team are untouched.

## Hierarchy
- H1 [owner] The admin builds the hierarchy by adding reportees to a manager. Only admins change it.
- H2 [default] Each user reports to at most one manager; the manager must hold the manager role; no
  cycles; a user need not have a manager.
- H3 [owner] A manager can report to another manager. A manager's **tree** is everyone below them, at
  any depth.
- H4 [default] Removing the manager role from someone who still has reportees is refused with a clear
  message (the admin moves or detaches the reportees first), in the spirit of today's "cannot clear
  roles while holding a setup" guard.

- H5 [default] A team member who loses all roles stays in the team and is shown as having no role, until
  an admin removes them from it.

## Assigning
- A1 [owner] A manager can assign tokens from their own pool to anyone in their tree, at any depth,
  directly.
- A2 [default] The target is a person. If the target is a developer, tokens land in their personal
  balance. If the target is a manager, the assigner can add to that manager's pool. If the target is
  both, the assigner chooses which. Never to oneself.
- A3 [default] An assignment cannot exceed what is left in the assigner's pool. A reason is optional
  (the admin grant today requires one; the designer may argue for required).

## Taking back (an admin setting with two values) [owner]
- B1 Value 1, "assigned only": a manager can take back the unspent part of what they assigned. Example
  from the owner: assigned 50, can take back the unspent 50.
- B2 Value 2, "allowance too": a manager can also take back unspent tokens from a reportee's start-of-
  month allowance (the 300).
- B3 [default] The setting has exactly these two values; the default after upgrade is value 1.
- B4 [default] Accounting rule for "unspent of what I assigned": the reportee's own allowance is counted
  as spent first. So under value 1 the amount a manager can take back from a person is
  min(what this manager assigned to them this month, net of earlier take-backs; that person's current
  balance, floor 0). Under value 2 it is that person's current positive balance.
- B5 [default] Taken-back tokens return to the pool of the manager who takes them. Take-back reaches the
  same people as assigning (the whole tree). Under value 1 a senior manager can take back only what
  they themselves assigned, not what a sub-manager assigned. Only the current month's tokens can be
  taken back.
- B6 [default, revised 2026-12-07 after the UX review; both the designer and the reviewer objected to
  the first version] A sub-manager's team tokens are never treated as "allowance" for take-back. Under
  both setting values a manager can take back from a sub-manager's pool only the unassigned part of what
  they themselves assigned into it. Value 2 widens take-back for personal balances only.
- B7 [default, added after the UX review] A reason is required for a take-back (it lowers someone's
  balance and they will read it in their ledger). A reason stays optional for an assignment.

## Visibility
- V1 [owner] A manager sees, for each person in their tree: tokens left, burning now, projected
  run-out, tokens per day.
- V2 [default] "Burning now" names the setups the person holds, as My usage does for oneself. For a
  sub-manager the manager also sees that sub-manager's pool left. The tree structure is visible (who
  reports to whom).
- V4 [default, added after the UX review] Someone who is manager + developer lands on My usage after
  sign-in, as every non-admin does today; the top bar keeps showing their personal balance.
- V5 [default] A take-back is visible to the person it was taken from on My usage (who, how much, the
  reason). No new notification system is built for it.
- V3 [default] Each person sees who their manager is, and their ledger names assignments and take-backs
  with the manager's name. A manager cannot see anyone outside their tree. Admins see everything.

## Admin
- D1 [owner] Admin gives the manager role, builds the hierarchy, sets each manager's start-of-month
  amount, and chooses the take-back setting.
- D2 [default] Every hierarchy change, amount change, assignment and take-back is written to the audit
  log, as grants are today.

## Upgrade (hard constraint) [owner]
- U1 Upgrading from the published v1.6.1 images needs no manual step and changes nothing for existing
  users, balances, roles, settings or API clients. New API fields and enum values are additive.
- U2 [default] The upgrade test gains a fixture written by v1.6.1.
- U3 Deployments run either the bundled image or split api + ui images; a short period of old UI with
  new API (or the reverse) during an upgrade must not break sign-in or existing pages.
