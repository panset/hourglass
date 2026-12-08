# Manager roles — job decisions

Job-level decisions for this orchestration (who decided, when, why). Product decisions that ship go into
`docs/decisions.md` with a D number as part of the build.

- 2026-12-07 — Scouts run as general-purpose agents (sonnet for the domain map, haiku for the UI/release
  map) rather than `Explore`, because they must write RESULT.md. Decided by the orchestrator.
- 2026-12-07 — Scout 02 finding: the upgrade tests use fixtures from d96a950 and v1.1.0 only; the latest
  published tag is v1.6.1 (= HEAD 91982db). The build plan will add a v1.6.1 fixture so the upgrade test
  covers the currently published images (the owner's stated constraint). Decided by the orchestrator.
- 2026-12-07 — Owner's clarifying answers recorded in INTENT.md; the full product rule set (owner rules
  and orchestrator defaults, each marked) is RULES.md. Decided by the owner (answers) and the
  orchestrator (defaults, to be confirmed at the go-ahead checkpoint).
- 2026-12-07 — UX design (03) and backend design (05) run in parallel from RULES.md to save time; the
  backend review (06) checks the backend against the reviewed UX so the two cannot drift. Decided by the
  orchestrator.
- 2026-12-07 — UX review (04) verdict: approve with required changes; one blocker (no way to correct or
  top up team tokens mid-month). Orchestrator defaults adopted in RULES.md pending the owner's
  confirmation at the checkpoint: T5 admin can grant/correct a manager's pool mid-month; B6 revised (a
  senior manager cannot empty a sub-manager's pool); B7 reason required for take-back; T6 pool expires
  when the manager role is removed; T7, H5, V4 (manager + developer lands on My usage), V5 (take-back
  shown on My usage, no notification system). Designer revises UX.md against UX-REVIEW.md and these.
- 2026-12-07 — Backend design (05) done: separate append-only pool ledger plus a transfers table; ledger
  and user_roles table rebuilds in migrations 0009–0011; 8 new routes; v1.6.1 upgrade recording. The
  dummy organization the owner described is 10 people, not 11 (1 senior manager + 3 + 2 x 3); the brief's
  "11" was the orchestrator's arithmetic slip. Alignment pass (05b) waits for the revised UX (03b).
- 2026-12-07 — UX revision 2 (03b) done: blocker and all should-fix findings addressed, one polish item
  rejected with a reason (UX.md §12). Backend alignment (05b) started with orchestrator working answers
  to the backend designer's questions: take-back may bring a burning person to 0 with a UI warning; first
  request served first; managers see name and email; manager + admin can acquire (R2); dummy org is 10
  people plus one unmanaged developer. Ledger table rebuild vs "transfers as grant rows" is left open for
  the reviewer (06) to rule on and the owner to decide.
- 2026-12-07 — Backend review (06) verdict: approve with required changes. Blocker R1: ship 0009–0011 as
  ONE migration so a failed upgrade leaves a database v1.6.1 can still start on. Reviewer's rulings: ship
  the ledger table rebuild (measured 1.4 s for 300k rows, all rows/ids/indexes/triggers kept), not the
  grant-rows fallback; drop the `known_roles` guard (the v1.6.1 Users page keeps roles it does not show).
  The review's fixes and the owner's checkpoint answers are folded into BACKEND.md in one pass (task 07)
  after the go-ahead, to avoid revising twice. Decided by the orchestrator.
- 2026-12-07 — Checkpoint summary given to the owner; nothing is built until they say go.
- 2026-12-07 — GO-AHEAD from the owner: "agree with your recommendations. go ahead." This settles:
  (1) ledger table copy, shipped as one migration with the rest (not the grant-rows fallback);
  (2) every [default] in RULES.md is confirmed as listed at the checkpoint (manager-only has no own
  tokens; senior manager takes back only what they assigned from a sub-manager; reason required for
  take-back only; take-back may bring a burning person to 0 with a warning; Manager role cannot be removed
  while the person has a team; manager + developer lands on My usage; the take-back setting has two
  values, default "only what they assigned");
  (3) the dummy organization is 10 people plus one developer with no manager, and its script is committed
  under deploy/dev-org/ with invented names;
  (4) the dummy organization runs on its own port; the standing local instance on 8080 is not touched.
  Also adopted, being the reviewer's recommendations the owner agreed to: drop the `known_roles` guard
  (O2), credit at once when a re-made manager gets an amount set (O3), T7 as designed (O5), team actions
  work in the minutes after midnight on the 1st by running rollover inline (O6). Decided by the owner.
- 2026-12-07 — Work happens on local branch `manager-roles` (created from main at 91982db = v1.6.1).
  Nothing is committed, pushed or merged until the owner says so. Decided by the orchestrator.
- 2026-12-07 — BACKEND.md revision 3 (07) done: single migration `0009_manager_roles.sql`, build split
  S1–S8. Finding to raise with the owner: the design assigns no task to edit `docs/SPEC.md`, because the
  repo treats it as a copy of an outside source (D2, D40, D79); the spec wording goes into a new decision
  (D115) for the owner to apply. Also: dry-run the migration on a copy of the largest real v1.6.1
  database before release.
- 2026-12-07 — S1 (09) done. Departures from BACKEND.md accepted by the orchestrator: team writes check
  inside their transaction that the month has rolled over (otherwise an own-token rollover could be
  skipped); removing the manager role writes a 0-token expiry row so a re-made manager gets the first
  credit again; own-token grants/resets refuse manager-only users (`ErrNoOwnTokens`). The verifier (16)
  is to examine each. Before any commit: SQLite `-shm`/`-wal` files beside the fixtures must not be
  committed; Gazelle and Bazel have not been run yet (16 runs ci.sh).
- 2026-12-07 — S4 (12) done: 136 of 136 recorded v1.6.1 responses reproduced by the new API with only
  additive fields (explicit allow-list); rollover identical; failed migration leaves schema 8. S5 (13)
  done: D106–D115 written. Still to prove with real images (task 16): a v1.6.1 container's data volume
  started under the new image, and that the old binary really starts again after an injected failure.
- 2026-12-07 — S3 (11) done. Open points for the owner's manual test: (1) the Assign / Take back dialogs
  show preview lines ("will have 111.0 …") computed in the browser, which bends the house rule that the
  UI never computes money; kept as display-only previews because UX.md specifies them; the owner can
  drop them. (2) The local admin always sees the Teams link. Manager pages were not seen in a browser
  yet (SSO needed): e2e (14) and the verifier (16) cover that.
- 2026-12-07 — e2e (14) came back blocked: the e2e stack binds host ports 8080 and 8081, both held by the
  owner's standing local instance and its Keycloak, and the suite has no port override. The owner was
  told that instance would be left untouched, so it is not stopped. Instead task 14 first adds an
  e2e-local port override (environment variables, defaults unchanged, nothing under deploy/ edited) and
  then runs on alternative ports. If that proves impossible without editing deploy/, the question goes
  to the owner (stop the standing instance for an hour, or allow a default-preserving change to the
  deploy compose files). The verifier (16) must use the same override. Decided by the orchestrator.

- 2026-12-07 Task 14 (e2e) done. Port variables `E2E_HTTP_PORT`, `E2E_KEYCLOAK_PORT`, `E2E_SIM_PORT`,
  `E2E_CLOCK_PORT`, `E2E_RECEIVER_PORT` added through overlays under `e2e/`; with none set the resolved
  compose config is identical to before (builder's claim, verifier re-checks). Accepted departure from
  BACKEND.md 12.7: manager scenarios live in their own spec `managers.spec.ts` on a fresh stack rather
  than after A9, because the clock and balances are shifted there. `integration` mode was not run on
  alternative ports; the verifier runs it. Decided by the orchestrator.

- 2026-12-07 Task 16 (verify) done: ready for manual test, 0 blockers. Orchestrator's rulings on its
  findings, each to be confirmed with the owner at hand-over:
  - D1: fix. An actor is named to a manager only if it is the viewer, in the viewer's tree, or above
    the viewer in their own chain; otherwise "Another manager" with no id (the verifier's suggestion).
  - D2: fix. Transfers before an in-period expiry of the sub-manager's team tokens do not count
    towards take-back.
  - D3 (amount set after a month at 0 is credited at once): kept as built. The admin is shown the
    credit before saving and can grant team tokens at any time anyway (T5).
  - Manager-only users see setup holders on Setups: kept, same as developers today.
  - v1.6.1 Users page dropping `manager` during split-deployment skew: kept, documented in
    docs/deploying.md; only a split deployment mid-upgrade can hit it.
  - Dialog preview lines: kept.
  - Acquire role check outside its transaction (same pattern as v1.6.1): not changed in this job.
  The dummy organization is started for the owner once 18 and 19 report, in parallel with the
  re-verification (20), so the owner is not kept waiting for a second e2e run.

- 2026-12-07 Task 19 done. D4 accepted as built: the API sends only UTC instants for month starts, so
  the UI shows the nearest UTC midnight's date, which is the deployment's calendar date for any zone
  from UTC-12 to UTC+12. An exact fix needs a new API field (deployment zone or a month-start date);
  not done in this job, listed as a follow-up for the owner. Decided by the orchestrator.

- 2026-12-07 Task 20 (re-verify) done. Tasks 18 and 19 verified except: N1 (a leftover of D2, fixed in
  task 21 without asking the owner because it breaks the confirmed rule B6) and N2 (month-start date
  wrong for deployments at UTC+13/+14 and UTC-12; exact fix needs an additive API field; left as an
  owner call, the existing My usage page has the same kind of limit). Admin names on admin-written
  rows in a manager's team ledger: kept. The dummy organization the owner is testing does not have
  the N1 fix; it is rebuilt together with the owner's first tweak or on request, not unannounced.
  A final full run (task 23) happens on the release tree before any merge. Decided by the orchestrator.

- 2026-12-07 Task 22: N1 verified fixed. All build work is now verified. Not yet re-run on the final
  tree: e2e (last full run was before the N1 fix, a Go-only change in role removal); task 23 does the
  final full run after the owner's tweaks. O1 (cosmetic empty month in a period list) left as is
  unless the owner asks. The running dummy organization is still the build without the N1 fix.

- 2026-12-08 Owner tweak 1 (verbatim in tasks/24-tweak-team-controls/BRIEF.md): My team toolbar keeps
  only the text box and Expand all / Collapse all; sorting by column header; Expand/Collapse only for
  managers who have managers reporting to them. Owner asked whether the text box can filter to
  managers. Orchestrator's choices, told to the owner: the box matches name, email or role, so
  `manager` shows managers; header sort keeps the tree and orders siblings at each level; third
  click returns to the default order; rows with no value sort last. Admin Teams page not changed.

- 2026-12-08 Tweak 1 verified (task 25). Dummy organization rebuilt and restarted with tweak 1 and the
  N1 fix (data kept). UX.md line 483 is the admin Teams page, which was not changed, so it stays
  "Name or email"; the two mapping-table lines that named removed views were corrected. Open with the
  owner: whether the role filter should also match "developer", and whether admin Teams should match
  role too.

- 2026-12-08 Owner tweak 2 (verbatim in tasks/26-tweak-expander/BRIEF.md): the per-manager expander
  on My team is too small to notice. Orchestrator's choices: a bordered chevron button with a
  28 px hit area, a direct-report count beside the name as part of the click target, "Show/Hide
  <name>'s team" as accessible name and tooltip; the admin Teams page gets the same control if it has
  the same kind of expander, so the two pages match.

- 2026-12-08 Tweak 2 verified (task 27); dummy organization rebuilt with it (data kept). Orchestrator
  looked at one screenshot (carla-closed.jpg) to judge the look. Two minor points put to the owner,
  not changed: tree total gone from admin Teams; row control state while a text filter is active.
  True phone-width media queries (under 480 px) have not been exercised in a real browser for either
  tweak; task 23 (final run) should include a real 390 px check.

- 2026-12-08 Owner tweak 3: "Lets avoid role filtering." Role matching in the My team text box
  (the orchestrator's answer to the owner's earlier question in tweak 1) is removed; the box is
  "Name or email" again. This closes the open questions about matching `developer` and about role
  matching on admin Teams. Decided by the owner.

- 2026-12-08 Owner asked for a scale test: Carla with 4 managers, 20 people under each. Orchestrator's
  choices: a new idempotent `dev-org.sh scale` subcommand that grows the running organization in
  place (no wipe, so the owner's manual changes stay) and gives the same shape after a reset; Ana and
  Ben are kept and two managers added; Dana (Carla's direct non-manager report), Tom and the admin
  are left as found; only real API calls; committed with the rest of the dev-org tooling.

- 2026-12-08 Task 30 done: scale shape applied to the running dummy organization. Gap accepted for
  now: `scale` after a `reset` is untested, because resetting would wipe the stack the owner is
  testing on; to be run once the owner has finished manual testing, before the tooling is committed
  (add to task 23).

- 2026-12-08 Task 31 (scale check) done. Tooling defect (stale `status` table) fixed in task 32 without
  asking. Three page findings at 85 people are put to the owner as choices, not changed: (a) table
  header scrolls away, (b) a collapsed manager row shows only the manager's own burn, not the team's,
  (c) header sorting stays inside each team, so the lowest balances across the tree are not listed
  together. Orchestrator's recommendations: do (a) and (b); for (c) keep the tree as the owner asked
  for clean header sorting, unless they want a flat order when a value column is sorted.

- 2026-12-08 Owner on the scale findings: "do 1 and 2, keep the tree for sorting" (pin the header row;
  show the team's burn on a manager's row; sorting stays inside each team). Orchestrator's choices:
  the team burn comes from the API as a new additive field on `GET /team` (the UI never sums token
  figures); a manager-only row shows only the team line ("Team not burning" when idle); a
  manager+developer keeps their own line with the team line under it when the team burns; the
  Burning now sort orders sibling managers by own plus team; the pinned header also goes on admin
  Teams (same tree page), not on Users.

- 2026-12-08 Task 36: tweak 4 verified in substance, two defects, fixed in task 37 without asking the
  owner (a red ci.sh and a layout overflow are plain defects). Edge case left as built and told to
  the owner: a manager with nobody under them shows plain "Not burning".

- 2026-12-08 Task 38: tweak 4 and its fixes verified, ci.sh green (41 targets). Left as is: the pinned
  header on admin Teams also starts at 1228 px although that table is only 954 px wide (one shared
  breakpoint); a pre-existing unhandled error in setups.test.tsx under shuffled order; a timing flake
  in brand.test.tsx seen only under three parallel Bazel runs. Still not seen in a real browser: any
  viewport under 500 px, and the pinned header between 1228 px and the widest window (emulated only).

- 2026-12-08 OWNER: "Lets merge. Run final tests (including upgrade tests). Release v1.7.0". This is
  the owner's yes for Phase C: merge to main on the remote and publish the images, as v1.7.0, after
  the final tests pass. Order chosen by the orchestrator: final docs pass (39) -> final run on the
  frozen tree (23: ci.sh, e2e both + integration, fixture upgrade tests, real v1.6.1 images upgraded
  to images built from this tree, dev-org reset/seed/scale/status) -> commit on `manager-roles` ->
  secret check (/haiku-sec-check, required by the owner's standing instructions before anything
  leaves the machine) -> fast-forward `main`, push -> tag `v1.7.0` (lightweight, like v1.6.1), push
  the tag, which runs `.github/workflows/release.yml` and publishes the three images and `latest`.
  If any step fails, stop and report; nothing is pushed on a red result. Unanswered small points are
  shipped as built (tree total not shown on admin Teams; per-row controls stay visible while the
  name filter is active; no extra API field for month-start dates). The unrelated uncommitted
  changes under `.orchestrator/ext-feedback-names-modal` and `.orchestrator/setups-declutter` are
  not part of this commit.

- 2026-12-08 (orchestrator, after task 23 returned GO): what goes into the release commit. Product,
  test, doc and fixture files: all of them. From `.orchestrator/manager-roles/`: the Markdown files
  only (intent, rules, plan, decisions, briefs, results). Logs, test output, screenshots, patches
  and scratch databases stay on this machine, untracked: the screenshots cannot be searched for
  names before they go to a public repo, and five test-output files are about 1.9 MB each. Other
  jobs' untracked or modified files under `.orchestrator/` are not touched. The name of the
  standing local instance was replaced with neutral wording in 14 of these Markdown files before
  staging, because the repo is public and that name must not be in it. `docs/progress.md` was
  updated with the final run's result (the one edit made after the frozen-tree run; documentation
  only).

- 2026-12-08 (owner): the secret check on the staged release commit returned ISSUES FOUND with no
  live credential: test-only service-token secrets and an admin password hash in the v1.6.1 upgrade
  fixture (the same pattern as the v1.1.0 fixture already published), the vCenter simulator's
  default password (already published), and the local checkout path in these notes (as in earlier
  jobs' notes). The owner chose "Release as is". Nothing was changed for these findings.
