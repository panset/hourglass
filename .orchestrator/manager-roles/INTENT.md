# Manager roles — intent

Date: 2026-12-07

## Goal (owner's words)

> We have the following asks for Hourglass
>
> Support Manager Roles
> a) Manager cannot deploy setups.
> b) They can have a extra tokens which they can assign to their reportees.
> c) Admin creates a heirarchy. (adding reportees to a manager)
> d) A manager can view usage (tokens left, burning now, projected run-out, token-per-day) for their reportees.
> e) A manager can report to another manager (e.g a manager reporting to a senior manager). In this case,
>    the senior manager gets to see the entire tree under them).
>    Senior manager will be able to assign their extra tokens to any member in the tree directly.
> f) Admin should be able to assign start-of-month tokens for very manager individually

## Process the owner asked for

Phase A — design, then stop:
1. Ask clarifying questions.
2. Design the UX and get it reviewed by a senior UX designer agent.
3. Design the backend changes.
4. Give the owner a high-level summary of how the change will be implemented. **Wait for the go-ahead.**

Phase B — after the go-ahead:
1. Implement the change.
2. Test the change locally.
3. Start a local instance with a dummy organization: a senior manager with 3 reportees, two of whom are
   managers; each of those 2 managers has 3 reportees. The owner tests by hand; tweaks follow.

Phase C — only once the owner says they are satisfied:
1. Merge the change to main (remote).
2. Publish images.

## Must stay true

- Upgrading from the currently published images must not break anything: existing data, config, users,
  roles, token balances and API clients keep working with no manual step.
- Nothing is committed, pushed, merged or published without the owner's explicit say-so for that step.
- The repo is public: no real customer names in anything committed (use an invented placeholder such as
  "Northwind").
- Follow the repo's existing conventions (SPEC ids, decision numbers in docs/decisions.md, wireframes,
  ci.sh, e2e).

## Done looks like

- Each of a) to f) is implemented, covered by tests, and demonstrable in the local dummy organization.
- ci.sh is green; an upgrade from the last published image's data to the new build is tested.
- The owner has tested by hand and said they are satisfied; then merged to main and images published.

## Owner's answers to clarifying questions

Asked and answered on 2026-12-07 (the full rule set built from these is in RULES.md):

1. "Manager cannot deploy setups" is read as "cannot acquire (hold) a setup". Can one person be both
   manager and developer? **Owner: manager + developer allowed.** (So a manager has a personal balance
   and a separate pool to hand out.)
2. Unassigned manager tokens at month end? **Owner: expire, then refill to the amount admin set.**
3. Do reportees keep the normal global monthly allowance, manager tokens on top? **Owner: yes.**
4. Can a manager take tokens back? **Owner, in their words:** "Lets keep this as an admin setting.
   Option 1) Allow managers to take back what they assigned (unspent). so if they assigned 50 tokens,
   they can take back unspent 50 tokens. Option 2) Allow managers to take back unspent tokens from a
   reportees 300 token initial quota as well."
