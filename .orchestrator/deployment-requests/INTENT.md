# Intent: automated deployment requests

Date: 2026-12-29. Branch: `main` at `5afd30c` (release `v1.9.0` is the latest tag). Job folder:
`.orchestrator/deployment-requests/`.

## Goal (the owner's words)

Design the "automated deployment requests" feature for Hourglass and build the plan for it with
/orchestrate. This run is design and planning only: write no product code, and do not commit, push or
open a pull request.

## Sources of truth

- `docs/design/deployment-requests-requirements.md` is the contract for what to design: a summary, the
  constraints from the existing system, requirements DEP-1 to DEP-30 with pass criteria, and 11
  assumptions. It is uncommitted in the working tree.
- Sample screens (intent, not final wording or layout): the canvas "Hourglass deployment requests:
  sample screens", https://claude.ai/artifact/UVXoHw4SJB544SGYiWm2JB. A screen-by-screen inventory is in
  `design/D1-screens/RESULT.md`.
- Read before designing: `docs/SPEC.md`, `docs/design/integration-api.md`, `docs/integrating.md`,
  `docs/extending.md`, `docs/decisions.md`, `CONTRIBUTING.md`, and `docs/design/reported-weights.md` as
  the model for a feature an admin turns on and an integration service then uses.
- The design this job writes: `docs/design/deployment-requests.md`. Once written it is the contract for
  the build tasks in `PLAN.md`.

## The three steps of this run

1. Settle the 11 assumptions with the owner in one batch, each with its default and its alternative.
   For any the owner does not answer, keep the default and record it as a decision marked REVIEW.
2. Write `docs/design/deployment-requests.md` in the form of the other documents in that directory:
   owner decisions, rules, data model and migration, routes and scopes, events and how the synchronous
   submit call is delivered, how secret answers stay out of `event_deliveries`, the audit log, logs and
   every response, the off / testing / on setting and how the API reports what a user may do, UI
   states, changes by area, and compatibility. For each DEP id, name the test that fails when it is
   broken. Say where the design departs from a sample screen and why. Where the requirements leave a
   detail open, choose the simplest option that meets the pass criteria.
3. Build the plan (`PLAN.md`). It must:
   - break the work into tasks a subagent can finish and verify alone, each naming the DEP ids it
     closes and the tests it adds;
   - record the v1.9.0 upgrade fixture from the released v1.9.0 binary before any schema change, as the
     first task (DEP-30);
   - put an independent verification pass after the permissions work, the secrets work, the migration
     and the end-to-end scenario;
   - give the user-facing pages to a UX design pass before they are built, as earlier jobs in
     `.orchestrator/` did;
   - end with the documentation tasks of DEP-26.

## Must stay true (the owner's rules)

- Do not edit `docs/SPEC.md`. Record decisions in `docs/decisions.md` from D124, with the edits the
  spec's source needs.
- The repository is public. No customer name, and no name of a customer's service, product, setups or
  attributes, in anything written to it. The product needs a neutral term for the integration service
  (assumption 8).
- The sample form's field names and values are admin data. They must not appear in `internal/`,
  `pkg/hourglass/` or `pkg/hourglasstest/`; `tools/check_core_generic.sh` enforces part of this.
- Keep pages uncluttered: no action shown to someone it cannot apply to.
- This run: no product code, no commit, no push, no pull request. The working tree holds untracked
  `.orchestrator` log files from earlier jobs; leave them alone.

## Done means (this run)

The design and the plan are written. The report to the owner gives: the owner's answers to the
assumptions, the decisions taken and which are marked REVIEW, the departures from the sample screens,
the task list with its order, and anything in the requirements found contradictory or untestable.

## Phase B: the build (added 2026-12-29, after the design run ended)

The design run above is finished: the design, the plan and decisions D124 to D137 are written, and the
requirements were revised to remove what the design found contradictory or untestable. The rule "no
product code, no commit" belonged to that run only.

The build is a separate run. Its goal, its git rules and its go-ahead come from the owner's kick-off
message; the orchestrator of that run copies the message here, word for word, before doing anything
else. Standing instruction from the owner for the build: all the work is done by Opus 5.6 and validated
by Fable 5.2 (see "Models" in `PLAN.md`). The other rules under "Must stay true" still hold.


### The owner's kick-off message (copied word for word, 2026-12-29)

The message arrived cut off after "nothing was pushe"; it is copied as received.

```text
Build the "automated deployment requests" feature for Hourglass. The design and the plan
are written; this run is phase B of the job in .orchestrator/deployment-requests/. Resume that job; do
not start a new one.

READ FIRST, and nothing else yourself: INTENT.md, PLAN.md, DECISIONS.md and tasks/CONTRACT.md in the
job folder. Before anything else, copy this message word for word into INTENT.md under
"Phase B: the build".

SOURCES OF TRUTH
- Contract: docs/design/deployment-requests-requirements.md, as revised on 2026-12-29 (DEP-1 to DEP-30).
- Design: docs/design/deployment-requests.md. Decisions: docs/decisions.md, D124 to D137.
- If the design and the requirements disagree, the requirements win: stop and tell me. The last round
  of review fixes and the reworded requirements were not independently checked, so every verifier
  treats the design as fallible.

GO-AHEAD
- This message is the go-ahead for the plan's first checkpoint. Follow PLAN.md's order and task cards:
  01 the v1.9.0 fixture first, before any schema change.
- The REVIEW decisions D125, D129 to D132 and D134 stand as designed.
- The second checkpoint stays: when the UX pass (02, 03, 02b) is done, stop and bring me its open
  questions before any UI task starts. The backend tasks carry on meanwhile.

MODELS
- Every design, build and documentation task: a subagent on Opus 5.6 (model "opus").
- Every verification: a fresh subagent on Fable 5.2 (model "fable") that did not see the work. It runs
  the tests itself, reports how many ran, and makes the deliberate breaks its card names.
- No task on a smaller model. A build task is verified only when the Fable verification that covers it
  has passed (PLAN.md, "What each verification covers"). A failed verification goes back as a fix task
  on opus and is verified again on fable.
- If an opus task comes back partial because it was too hard, stop and ask me.

RULES
- Do not edit docs/SPEC.md. Record decisions in docs/decisions.md from D138, with the edits the spec's
  source needs.
- Do not change the requirements or the design without asking me. A task that finds the design wrong
  stops and reports it.
- The repository is public: no customer name, and no name of a customer's service, product, setups or
  attributes, in anything written to it. The UI says "automation"; never "connector".
- The sample form's field names and values are admin data: never in internal/, pkg/hourglass/ or
  pkg/hourglasstest/.
- Keep pages uncluttered: no action shown to someone it cannot apply to.
- Ports 8080 and 8081 belong to my running instance. Do not use or stop it.

GIT
- Work on branch feat/deployment-requests, cut from main. Only you run git writes; task agents never do.
- First commit: the design-run files (the two documents under docs/design/, docs/decisions.md, and the
  job folder's INTENT, PLAN, DECISIONS, CONTRACT, briefs and results).
- After that, commit locally each time a verification passes, naming paths; never a broad "git add".
  Leave the untracked log files of earlier jobs alone.
- Do not push, tag or open a pull request. Ask me first.

STOP AND ASK when: the UX checkpoint is reached; the migration or the upgrade from v1.9.0 behaves in a
way the design did not expect; a verification fails twice on the same point; anything needs a push, a
release or a change outside the plan.

WHEN DONE, report: a table of DEP-1 to DEP-30 with verdict and evidence from task 20; anything
unverified; the decisions added from D138 and which are marked REVIEW; the commits made; and that
nothing was pushe
```

### Added by the owner during the build (2026-12-29)

Word for word: "once we are done, please start a local server with dummy data. i want to test it out."

Read as: after the plan's last task, start a local Hourglass built from this branch, with invented
sample data and an automation receiver that answers, so the owner can try deployment requests in a
browser. It runs on ports other than 8080 and 8081, which are the owner's standing instance, and is
left running. It is not pushed or released.

## Phase C: fixes, instructions for a customer's AI agent, merge and release (added 2026-12-31)

The owner's message after the final report of phase B, word for word, except that the name the owner
gave for a customer's service is left out (the repository is public):

```text
I accept your recommendations.

After development and tests are complete, please merge to main (remote)
Write instructions for customers AI agent so they can integrate their automation([the customer's
service, name left out]) with their deploy/undeploy logic. Commit these to main (remote)
Publish new images on github.
```

What "your recommendations" were (the final report of 2026-12-31, "Waiting on your word"):

1. No "Automation:" prefix in the admin's request table; amend the UX document instead.
2. The due loop runs every 5 seconds, not 10 (a design change; this is the owner's yes).
3. The busy-timeout fix for the older start tests (test-only).
4. `e2e/integration-stack.sh` honours the port variables.
5. The small follow-ups of the documentation check: three wording gaps in the guide, links that land on
   the new section, a dead branch in the admin page, a validation message that shows a Go type name.

Read by the orchestrator: this is the owner's go-ahead to push `main` to the remote and to push a
release tag, which is what publishes the images (`.github/workflows/release.yml`). The version is
`v1.10.0` (main is `v1.9.0`; a feature with a migration has been a minor version each time). The
feature branch itself is not pushed, and no pull request is opened: the owner said merge.

Done means (phase C): the fixes and the instructions verified by a fresh agent on Fable; merged to
`main` and pushed; `v1.10.0` tagged and pushed; the three images present on ghcr.io for both
architectures; the owner told what was pushed.
