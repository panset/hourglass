# Manager roles — plan

Intent: INTENT.md. Decisions: DECISIONS.md.

## Phase A — design (stops at the owner's go-ahead)

| # | Task | Kind | Model | Depends on | Writes to | Status |
|---|---|---|---|---|---|---|
| 01 | Map the domain: roles, tokens, usage, storage | explore | sonnet | - | (read-only) | done |
| 02 | Map the UI, test and release machinery | explore | haiku | - | (read-only) | done |
| -- | Clarifying questions to the owner | orchestrator | - | 01, 02 | INTENT.md, RULES.md, DECISIONS.md | done |
| 03 | UX design: screens, flows, wording | design | opus | 01, 02, RULES | tasks/03-ux-design/ | done |
| 04 | Senior UX designer review of 03 (verdict: approve with required changes) | verify | opus | 03 | tasks/04-ux-review/ | done |
| 03b | Designer revises UX.md against the review and revised RULES | design | opus | 04 | tasks/03-ux-design/ | done |
| 05 | Backend design: data model, API, permissions, upgrade (parallel with 03) | design | opus | 01, 02, RULES | tasks/05-backend-design/ | done |
| 06 | Independent review of 05 (upgrade safety, permission holes, fit with reviewed UX) | verify | opus | 05b, 03b | tasks/06-backend-review/ | done (approve with required changes, 1 blocker R1) |
| 05b | Backend designer aligns BACKEND.md with revised RULES and the UX's API needs | design | opus | 05, 03b | tasks/05-backend-design/ | done |
| -- | CHECKPOINT: high-level summary to the owner, wait for go-ahead | orchestrator | - | 04, 06 | - | done: go-ahead given 2026-12-07 |

## Phase B — build (go-ahead given 2026-12-07; branch `manager-roles`)

| # | Task | Kind | Model | Depends on | Writes to | Status |
|---|---|---|---|---|---|---|
| 07 | BACKEND.md revision 3: fold in review R1–R13 and the owner's checkpoint answers; fix the build split (R4) | design | opus | go-ahead | tasks/05-backend-design/ | done |
| 07b | UX.md revision 3: apply the backend's "changes the UX must reflect" | design | sonnet | 07 | tasks/03-ux-design/ | done |
| 08 | B0 record the v1.6.1 upgrade fixture | build | sonnet | go-ahead | testdata/upgrade-v1.6.1/ | done (to be verified in task 16) |
| 09 | S1 store, single migration 0009, ledger, rollover, holds | build | opus | 07 | internal/store, internal/ledger, internal/holds, internal/settings | done (391 tests pass; to be verified in 16) |
| 10 | S2 API, OpenAPI, settings, generated schema | build | opus | 09 | internal/api, internal/auth, api/, ui/src/api/schema.gen.ts | done (go + 384 UI tests pass; to be verified in 16) |
| 11 | S3 UI: My team, Teams, Users, Settings, My usage, Setups | build | sonnet | 10 | ui/src, docs/ui-notes.md, docs/wireframes | done (480 UI tests; manager pages not seen live; to be verified in 16) |
| 12 | S4 upgrade tests on the v1.6.1 fixture | build | sonnet | 08, 10 | internal/app, internal/api upgrade tests | done (9 tests; 136/136 recorded responses reproduced; to be verified in 16) |
| 13 | S5 decisions D106+, design doc, deploying/integrating docs (SPEC.md not edited: outside source) | build | sonnet | 10 | docs/, pkg/hourglass (comment) | done (to be verified in 16) |
| 14 | S6 e2e, bundled and split; first an e2e-local port override (8080/8081 are held by the owner's standing instance, which is not touched) | build | sonnet | 11 | e2e/ | done (port variables added, defaults unchanged; `both` passed on alternative ports; `integration` mode not run; to be verified in 16) |
| 15 | S7 dummy organization tooling (own ports, own compose project) | build | sonnet | 10, 11 | deploy/dev-org/, deploy/README.md | done (stack left stopped; 127.0.0.1:8090 + Keycloak 8095; to be verified in 16) |
| 13b | Docs follow-up: progress.md; decisions and docs checked against what was built | build | sonnet | 12, 13, 15 | docs/ | done |
| 16 | B9 independent verify: ci.sh, e2e, deliberate breaks, real v1.6.1 image -> new image upgrade | verify | opus | 09–15 | (read-only) | done: 0 blockers, 2 should-fix (D1, D2), 8 minor; upgrade constraint holds. Tasks 09–15 verified except the defects below |
| 18 | Fix D1 (names outside a manager's view), D2 (take-back after role removed and restored), Go test gaps | build | sonnet | 16 | internal/, api/openapi.yaml + generated schema if needed | done (7 new tests, 2092 Go tests pass; own-token take-back after a reset had the same fault and is fixed; to be verified in 20) |
| 19 | Fix D4–D10: month-start date zone, top-bar refresh, singular, ignore rules, e2e assertion, doc, run.sh | build | sonnet | 16 | ui/src (not schema.gen.ts), e2e/, docs/design, .gitignore | done (494 UI tests; e2e assertion changed but not run; D4 uses nearest-UTC-midnight, exact for UTC-12..+12; to be verified in 20) |
| 20 | Re-verify 18 and 19: ci.sh, e2e both, D1/D2 reproductions, recorded-response upgrade tests | verify | opus | 18, 19 | (read-only) | done: ci.sh 41/41, Go 2092, UI 494, e2e both green; D1, D4–D10 verified fixed; D2 partly (N1); N2 = D4 wrong at UTC+13/+14 and UTC-12 (owner call) |
| 21 | Fix N1 (D2 leftover: no expiry marker when a manager role is removed with nothing left) | build | sonnet | 20 | internal/ | verified (22) |
| 22 | Verify the N1 fix (variants, side effects, ci.sh, one deliberate break) | verify | opus | 21 | (read-only) | done: N1 verified fixed (9 variants, ci.sh 41/41, Go 2094, same 11 additive fields). Cosmetic O1 noted: empty month in a team ledger period list for a manager made and removed in one month with no rows |
| 23 | Final full run on the release tree after the owner's tweaks: ci.sh, e2e both + integration, upgrade tests; dev-org reset + seed + scale + status once the owner has finished; a real 390 px look at My team | verify | opus | owner's tweaks | (read-only) | done: GO (tasks/23-final-run/FINAL.md). ci.sh 41/41, 858 Go + 513 UI tests, 16 upgrade tests, real v1.6.1 images upgraded bundled + split + skew + failed migration, e2e both 18+10 each, integration 22, dev-org from scratch in both shapes. 390 px look emulated only |
| 24 | Owner tweak 1: My team toolbar reduced to text box (name, email or role) + Expand/Collapse all (only when a report has reports); sorting by column header | build | sonnet | owner's request 2026-12-08 | ui/src/pages/team, shared Table component (optional sort), UX.md, ui-notes, wireframe | verified (25) |
| 25 | Verify tweak 1 (tests, against the owner's words, browser look on the rebuilt dummy organization, e2e bundled if the spec changed) | verify | sonnet | 24 | (read-only) | done: PASS, every point of the owner's request met in the browser as Carla and Ana (Ben by unit test only; phone width checked at 500 px, not 390; admin pages by unit test). Two stale UX.md lines fixed by the orchestrator |
| 26 | Owner tweak 2: per-manager expand/collapse control on My team made obvious (bigger bordered chevron button, direct-report count, clear accessible name); same control on admin Teams if it has one | build | sonnet | owner's request 2026-12-08 | ui/src/pages/team, admin-teams (expander only), new shared TeamToggle component, UX.md, ui-notes, wireframes | verified (27) |
| 27 | Verify tweak 2 in the browser on the rebuilt dummy organization, with screenshots | verify | sonnet | 26 | (read-only) | done: PASS (28x28 box, 16 px chevron, border contrast 3.45:1; Carla, Ana, Ben and admin Teams seen in the browser; 390 px only emulated at a 500 px viewport). Minor, with the owner: admin Teams no longer shows a manager's tree total; with a text filter active the control reads "Hide" though no child rows show |
| 28 | Owner tweak 3: My team text box matches name or email only (role matching from task 24 removed) | build | sonnet | owner's request 2026-12-08 | ui/src/pages/team, UX.md, ui-notes, wireframe | verified (29) |
| 29 | Verify tweak 3 (tests, browser look, grep) | verify | sonnet | 28 | (read-only) | done: PASS, no defects (506 UI tests; seen in the browser as Carla) |
| 30 | Owner request: scale shape for the dummy organization (`dev-org.sh scale`: Carla with 4 managers, 20 developers under each), applied in place to the running stack, with API timings | build | sonnet | owner's request 2026-12-08 | deploy/dev-org/ (new scale.py), deploy/README.md, docs/decisions.md D114, running dev-org data | done (85 people in Carla's tree; second run 0 changes; /team 7 ms median, 61 KB; `scale` after `reset` not tested; to be verified in 31) |
| 31 | Verify the scale shape and look at My team and admin Teams at scale in a browser (usability, timings, screenshots) | verify | sonnet | 30, 29 | (read-only) | done: shape right (85, 4 x 20), pages fast (usable in 130 ms, Expand all 34 ms, sorts under 100 ms, 60 fps). Findings: headers scroll away; collapsed manager row hides team burn; sort stays inside each team; `status` prints a stale table (task 32). Gaps: new manager's page and narrow width not seen in a browser |
| 32 | Fix `dev-org.sh status` printing a stale 11-person table | build | sonnet | 31 | deploy/dev-org/, deploy/README.md | done (list now read live from the API; small-organization path and end-of-run output of seed/scale checked by reading only; to be verified in 23 with reset + seed + scale) |
| 33 | Owner tweak 4, backend: per-manager team burn in `GET /team` (additive, new endpoint only) | build | sonnet | owner's choice 2026-12-08 | internal/, api/openapi.yaml, schema.gen.ts | verified (36) |
| 34 | Owner tweak 4a: pinned table header on My team and admin Teams (opt-in on the shared table) | build | sonnet | owner's choice 2026-12-08 | ui/src/components/Table*, team and admin-teams pages (header only), UX.md, ui-notes | verified (36, 38; breakpoint moved to 1228 px by task 37) |
| 35 | Owner tweak 4b: manager rows on My team show their team's burn; Burning now sort uses own + team | build | sonnet | 33, 34 | ui/src/pages/team, fixtures, UX.md, ui-notes, wireframe | verified (36) |
| 36 | Verify tweaks 4a and 4b at scale in the browser, Go and UI tests, ci.sh | verify | sonnet | 33–35 | (read-only) | done: NOT READY. Team burn (API, cells, sort) and the wide-screen pinned header verified. Defects: `bazel test //ui:test` fails 3 of 513 so ci.sh exits 3 (test-order / shared localStorage, inferred); pinned-header layout scrolls sideways between 1100 and about 1195 px. Narrow side and two cell variants covered by unit tests only |
| 37 | Fix tweak 4 defects: Bazel UI test failures at the root cause; pinned-header breakpoint derived from the table width | build | sonnet | 36 | ui/src tests and setup, Table css, ui-notes, UX.md | verified (38) |
| 38 | Verify 37: ci.sh, UI test stability under Bazel, breakpoint in the browser | verify | sonnet | 37 | (read-only) | done: READY. ci.sh exit 0 (41 targets); 513 UI tests; three sequential Bazel UI runs pass; breakpoint 1228 px served, checked at a real 1120 px viewport and by emulation above it. Low: `brand.test.tsx` failed 1 of 3 only under three parallel Bazel runs (timing, looks pre-existing, not checked at HEAD); setups test unhandled error exists at HEAD too |
| 39 | Final docs pass: docs and decisions match what ships in v1.7.0 (fixes 18–21, tweaks 24–37, dev-org scale) | build | sonnet | owner's go for release 2026-12-08 | docs/ (not SPEC, not wireframes), openapi descriptions, deploy/README.md | done (D116–D122 added; D109, D114, D115 amended; contract test and type check pass; checked by task 23's runs) |
| 17 | Start the local dummy organization for the owner (not on the standing local instance) | run | sonnet | 16 | outside the repo | done 2026-12-07: stack up and seeded from the tree with fixes 18+19, http://localhost:8090; handed to the owner for manual testing |

## Phase C — ship (only when the owner says they are satisfied)

Merge to remote main; publish images. Each is its own explicit yes.

## Notes

- Docs follow-up after 12 and 15 land (small, sonnet): update `docs/progress.md` (named in BACKEND.md S5,
  missed in brief 13) and check D113/D114 against what was actually built.
- Ask the owner at ship time: release number. Docs say v1.7.0 (from BACKEND.md), not yet confirmed.
- Before any commit: no SQLite `-shm`/`-wal` files (present beside the v1.6.1 and v1.1.0 fixtures); no
  `deploy/dev-org/__pycache__`; run Gazelle; grep the staged tree for customer names.
- The release number v1.7.0 is written in docs, `api/openapi.yaml`, the generated UI schema, five UI files
  and five Go tests (line list in tasks/13b-docs-followup/RESULT.md). Owner to confirm before tagging.

- `.orchestrator/` is already tracked in this repo (earlier jobs are committed); this job follows suit.
