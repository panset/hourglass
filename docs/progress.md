# Progress

Last updated: 2026-12-31

Status of Hourglass v1 against the spec in [SPEC.md](SPEC.md). Decisions are
in [decisions.md](decisions.md). The task-by-task record (briefs, results,
verification reports) is under `.orchestrator/hourglass-v1/`.

## Summary

All ten milestones are built, verified by agents that did not write the
code, and pushed. The four "done" criteria hold:

| Criterion | Status | Evidence |
|---|---|---|
| From a clean checkout, `bazel build //...` and `bazel test //...` pass, and plain `go build ./...` gives an API-only binary | Yes | Fresh clone of the pushed repository: 254 targets built, 35 of 35 test targets pass; the `go build` binary answers `/healthz` and serves no UI. `./ci.sh` passes without `node_modules`. |
| The spec's acceptance path passes end to end in bundled and split mode | Yes | `e2e/run.sh both`: all eight acceptance steps pass through the real UI in a headless browser in each mode (about 12 minutes per mode). |
| HTTP tests cover every cell of the permissions table, including that a user with no role gets no data from any route | Yes | `internal/api/permissions_test.go`: every v1 cell of the table, and all 30 routes for each of 8 kinds of caller (240 combinations). A deliberately seeded leak turned the suite red. |
| Everything is pushed and this file is current | Yes | `main` equals `origin/main` on `github.com/panset/hourglass`. |

Nothing has been run against a real vCenter. See "First run against a real
vCenter" below.

## Changes to the spec made at the owner's direction (2026-11-20)

These two changes were requested after v1 was complete. They are built,
independently verified and pushed. `./ci.sh` passes on them (35 of 35 Bazel
test targets) and the end-to-end acceptance test passes on them in both
bundled and split mode.

- **D40:** the core no longer has a resource-name template or a per-setup
  override (supersedes SET-4). A provider's allocation belongs to a setup
  when its reported name equals the setup's name. The `vsphere` extension
  takes `pool_name_prefix` and `pool_name_suffix` in its own config; the
  reference scenario uses suffix `_RP`. Migration 0004 drops the column.
  Renaming a setup while it is held is refused.
- **D41:** admins land on Setups after sign-in; My usage moves from `/` to
  `/usage`.

`docs/SPEC.md` is a copy of the source document and still shows the old
text for both; the source needs the same edits.

## The integration API (owner-directed, 2026-11-20)

Built to [design/integration-api.md](design/integration-api.md) (D42 to D63). The task record is under `.orchestrator/integration-api/`. `docs/SPEC.md` is not edited; D42 lists the edits the spec's source needs.

**Finished**

- Service accounts: admin routes and UI page, scoped bearer tokens (`hgsa_<id>_<secret>`, hash stored, shown once), expiry, revoke, audit, a failed-attempt rate limit per client address (SVC-1 to SVC-8).
- `PUT /api/v1/integration/deployments` and `/pressure`, `GET /api/v1/integration/state`, `POST /api/v1/integration/holds/{id}/release`, in `api/openapi.yaml` (INT-1 to INT-4, INT-8, HOLD-8).
- The `reported` provider and pressure source, with `max_age`, and the public `pkg/storedreports` they read through (INT-5 to INT-7). `check-provider` prints report ages.
- Pending release: a user's release of a still-reported setup is accepted, marked Releasing, fires `hold.releasing`, and completes at the first poll where the setup is gone (HOLD-6, HOLD-7, HOLD-9, CMP-1, CMP-2). `still_deployed` is gone (D43, D59).
- UI: Service accounts page, Releasing state, last report times on Settings.
- An end-to-end scenario with a scripted reporter and webhook receiver (`e2e/run.sh integration`, 10 of 10 steps, about 13 minutes) and the acceptance path updated for the new release.
- Documentation: `docs/integrating.md` was run example by example against a live `reported` stack and corrected; `extending.md`, `deploying.md` (config, `max_age`, service accounts, proxy note, upgrade entry for migration 0005), the README and `ui-notes.md` describe what was built. Three verification tasks (after service accounts, after the release changes, after the end-to-end scenario) each found issues that were fixed and re-checked.

**Not finished, not verified, or left as is**

- Nothing in this work has been run against a real vCenter, and the `reported` extensions have only been driven by scripted reporters.
- The rate limit counts failures per connection address and does not read `X-Forwarded-For`, so behind a proxy all callers share one failure budget; valid tokens are never refused (D47).
- Events stay at most once and in memory: a receiver that is down misses `hold.acquired` and `hold.releasing` for good. The state route is how a service catches up (documented in the guide).
- If no poll has succeeded since the process started, a user's release is immediate even when the setup is deployed (D61).
- OIDC users have an empty `username` in event JSON and in the state response; the email is the stable key.
- The integration end-to-end scenario is not part of `bazel test //...` (D63).
- `docs/SPEC.md` and the spec's source still describe the old HOLD-2 and lack the integration requirements (D42).

## Ledger roll-up, labels, greeting, pre-approved users (owner-directed, 2026-11-23)

Built on the branch `ledger-labels-onboarding`, cut from `main` at `d96a950`, to [design/ledger-labels-onboarding.md](design/ledger-labels-onboarding.md) (D69 to D79). The task record is under `.orchestrator/ledger-labels-onboarding/`. Nothing here is merged to `main`, tagged or released: that waits for the owner's go-ahead and version number. `docs/SPEC.md` is not edited; the edits its source needs are listed in D79.

**Built**

- Ledger roll-up: migration `0006` (a `rollup_count` column, a marker table, a delete trigger that allows only the compaction of debit rows, two partial indexes) and a bounded daily compaction step run by the collector: per-poll debits of days earlier than seven days before today become one row per user, hold and day, with the same total, id order and balances (LED-7 to LED-10, LED-15; D70, D71).
- `GET /api/v1/me/ledger`: `rollup=day`, `limit`, `cursor`, `entry_count`, `next_cursor`; without the new parameters it answers as before (LED-11 to LED-14; D72). My usage pages the ledger 20 rows at a time, By day or Every poll (UI-8; D73).
- Label discovery: `label_index` on `GET /api/v1/setups` and "Available labels" chips on Setups (SET-8, UI-9; D74). (History: the chips were replaced in v1.3.0 by the Label selector box's suggestions, D96.)
- Greeting: name fallback claims at sign-in, `display_name` in the session and "Hello, {name}" in the top bar (AUTH-9, UI-10; D75).
- Pre-approved SSO users: migration `0007`, the sign-in step, three admin routes, the optional `preapproved_users_file`, and the Pre-approved users section on Users (PRE-1 to PRE-8, UI-11; D76, D77).
- Compatibility tests against fixtures recorded from the previous release (`testdata/upgrade-d96a950/`) (UPG-1 to UPG-3; D78).
- Independent verification ran after milestones 3, 5 and 7 and its findings were fixed in their own commits.
- Documentation: `docs/deploying.md` (upgrade entry for migrations 0006 and 0007, data retention and disk space, the timezone note, the configuration reference, the "Pre-approving SSO users" section), `docs/ui-notes.md`, `README.md`, `deploy/README.md` (a fourth development user, `dave`) and `CONTRIBUTING.md` (the compaction scale test and the upgrade fixtures).

**Not finished, not verified, or left as is**

- The commands in "Pre-approving SSO users" in `docs/deploying.md` were run against the bundled stack built from this branch and corrected where they failed (the first-run password change, blank lines in a pasted list).
- The new end-to-end steps (A2g, A2f, A2p, A7g, A8p, A8c) have run in a browser: `e2e/run.sh both` passed 16 of 16 steps in bundled mode and 16 of 16 in split mode, and `e2e/run.sh integration` passed 11 of 11, on 2026-11-23.
- The roll-up window (seven days) is fixed. Compacted rows cannot be expanded again, and an older binary refuses the upgraded database; the way back is the backup taken before the upgrade.
- Disk: the file stops growing at the old rate but does not shrink until an offline `VACUUM`.
- The release itself (merge, version number, tag, image workflow) has not been done. No version tag exists yet, and `internal/version` has not been checked for what the released binary reports.
- `docs/SPEC.md` and the spec's source still lack the new requirements and table rows; D79 lists the edits they need.

## Reported weights (owner-directed, 2026-11-23)

Built on the branch `reported-weights`, cut from `main` at `753cc50` (release `v1.1.0`), to [design/reported-weights.md](design/reported-weights.md) (D80 to D88, and the entries after them). The task record is under `.orchestrator/reported-weights/`. Nothing here is merged to `main`, tagged or released: that waits for the owner's go-ahead and version number. `docs/SPEC.md` is not edited; the edits its source needs are listed in D90, the last decision of this work.

**Built**

- A customer's service reports a weight per setup on `PUT /api/v1/integration/weights` under the new scope `weights:write`, stored whole and replaced atomically (migration `0008`; WGT-7 to WGT-11, WGT-21). An invalid entry refuses the whole report with a message that gives its position, counted from 0, and its setup name; the last refusal is kept in memory for admins.
- One resolver (`internal/weights`) gives every reader the same weight and its source: override, usable reported weight, first matching rate rule, default (WGT-2, WGT-3, WGT-12, WGT-14). The collector charges the resolved weight, records the source on every usage sample (`weight_source`) and hands the pressure source and the policy the base weight, so a report cannot move pressure or the multiplier (WGT-1, WGT-4 to WGT-6).
- Admin controls: the `reported_weights` setting (switch, minimum, maximum, `max_age`; off by default; audited; optional on `PUT`) and the per-setup `weight_override` (WGT-17, WGT-18).
- Reading back: the weight fields on the state route, the Setups list, the admin setup views, holds and burn figures, ledger entries (`weight_min`, `weight_max`, `weight_sources`), and the collector view with the last accepted and last refused report (WGT-13, WGT-15, WGT-16, WGT-22, WGT-23).
- UI: weight tag and attributes on Setups and the acquire dialog, weight on holds and ledger debits in My usage, weight and override on Setup inventory, the "Reported weights" section of Settings, and the fifth scope on Service accounts (UI-12 to UI-14).
- Compatibility with `v1.1.0`: fixtures recorded from the tag (`testdata/upgrade-v1.1.0/`) and tests that a database from that release upgrades, charges and answers the same with the feature off, apart from the added fields and the two deliberate changes (WGT-19, WGT-20; D81, D88). The `d96a950` fixtures and their tests are unchanged except for the schema version number (D82) and, in `TestUPG2_...`, the requirement that the added setups, hold and ledger fields are present and are stripped before the unchanged whole-body comparison (D85(l)).
- Documentation: `docs/integrating.md` has a fifth job, "Report weights", written from the code as built; every command and response in it was run against a real `hourglassd` built from this tree (transcript in `.orchestrator/reported-weights/tasks/11-m7c-docs/examples.log`). `docs/deploying.md` has the setting, what tightening the limits does, the override, the `max_age` advice and the upgrade entry for migration `0008`; `docs/extending.md`, the README and `docs/ui-notes.md` are current.

**Not finished, not verified, or left as is**

- The examples in the guide were run against a host process on 127.0.0.1, not the bundled compose stack, and with the local admin only: a charge at a reported weight, and the Setups page and acquire dialog, were not exercised there. Those are covered by the unit tests named after WGT-1, WGT-4, WGT-14 and UI-12 to UI-14 and by the end-to-end integration scenario, whose run belongs to the milestone's verification task.
- The last refused report is kept in memory and is lost at a restart (D20).
- A Go metering policy and a pressure source cannot see a reported weight. A field can be added later without breaking anything.
- The ledger weight fields depend on `usage_samples`, kept 13 months; older entries show the weight as unknown.
- The top-level keys of a weights report are matched without regard to case, as in the other two reports (D86).
- Between the upgrade and the first poll, a hold priced by a Go metering policy shows its rate-rule weight on screens; charges are not affected (D86).
- The release itself (merge, version number, tag, image workflow) has not been done.
- `docs/SPEC.md` and the spec's source still lack the new requirements and table rows.

## A Setups page that leads with cost (owner-directed, 2026-11-24)

Built on the branch `setups-declutter`, cut from `main` at `f1a05c2`, to the change request [design/setups-declutter.md](design/setups-declutter.md) (D93 to D95) and its [amendment](design/setups-declutter.md#amendment-2026-11-24), made by the owner the same day after the first screenshots (D96 to D99), for release `v1.3.0`. A senior UX designer specified the revised page (D99). The task record, with the design plans, their review and the UX specification, is under `.orchestrator/setups-declutter/`. `docs/SPEC.md` is not edited; D98 (which replaces D95) lists the edits its source needs.

**What changes**

- The Setups table's columns are Setup, State, Held by (`You · 3 h`, "overdrawn" in words), Cost (tokens / h) (`2.0 now · up to 6.0`, with the `reported` or `override` tag beside it) and actions. There is no Weight, Holder's tokens, Held for or label column (D96(a)).
- A details panel, opened from the cost cell or "Details", explains the price (Cost now, Up to, Charging, then weight and source, attributes, pressure and multiplier) and shows the holder's balance, every label (the only place labels are shown, D96(b)) and the details JSON. It takes its multipliers from the new additive `pricing` object on `GET /api/v1/setups` and shows no equation with an equals sign (D94(a), (b)).
- The per-key label dropdowns and the "Available labels" chips are gone. The Label selector box is a combobox that suggests label keys, operators and values from `label_index` as you type (D97). A label value with no selector term is suggested after `key=` and, when picked, becomes an exact-match token, applied in the browser, which replaces the first build's dashed chip (D96(d), D97(f) to (h)). A line under the filter row shows the tokens, "{n} setups shown" and "Clear filters" while a filter is in force (D99(f)).
- The "Display label keys" field has left Admin, Settings. The setting stays in the API and the database, unread; the page sends the stored value back unchanged (D96(e), D97(i), (j)). The quick start, the seed and the deploy notes no longer ask an admin to set it.
- Unchanged: the acquire dialog, My usage, every admin page other than Settings (Setup inventory keeps its Weight column), and the API's existing fields.

**Requirements and their tests**

Unit tests are in `ui/src/pages/setups/setups.test.tsx` unless another file is named; end-to-end steps are in `e2e/browser/tests/integration.spec.ts` (`e2e/run.sh integration`) or, for A-steps, `e2e/browser/tests/acceptance.spec.ts` (`e2e/run.sh both`).

| Id | Requirement | Tests |
|---|---|---|
| UI-15 (amended, D96) | The Setups table's columns are Setup, State, Held by, Cost and actions. It has no Weight column, no Holder's tokens column and no label column. | `UI-15 the table's columns are Setup, State, Held by, Cost and actions, whatever display_label_keys holds`; end-to-end U20 (the five headers, as a developer and as an admin) |
| UI-16 | The cost cell shows `cost_per_hour_tokens.now` and `.at_peak` with their unit, one value when they are equal, and the source tag when `weight_source` is `reported` or `override`, and none for `rule` or `default`. | `UI-16 the cost cell shows now and at_peak with the unit, and one value when now is not below at_peak`; `UI-16 the cost cell carries the source tag for reported and override, and none for rule or default`; Go `TestUI18_SetupsListCarriesTheMultipliersOfItsCosts` (case `now > at_peak`); end-to-end S1, S2 |
| UI-17 | The Held by cell shows the holder, how long, and an overdrawn marker in words when `holder.overdrawn` is true. | `UI-17 the Held by cell shows the holder or You, how long, and "overdrawn" in words`; end-to-end U20 |
| UI-18 | The details panel opens from the cost cell and from Details, and shows the weight, its source, its attributes, the current pressure and multiplier, both costs, when charging starts, the holder's balance when held, every label, and the details JSON. It shows the price-change sentence whenever `reported_weights_enabled` is true. | `UI-18 the panel opens from the cost cell and from Details, with focus on Price, and returns focus on close`; `UI-18 the panel shows weight, source, attributes, pressure and multiplier, both costs, charging, the holder, every label and the details JSON`; `UI-18 the panel shows the price-change sentence whenever reported_weights_enabled is true`; `UI-18 the multiplier and pressure in the panel are those of the setups response`; `UI-18 the panel opens without pricing in the response`; `UI-18 the panel does not show a highest-band cost below the cost now`; `UI-18 an open panel follows a refresh; when its setup is no longer listed it keeps one response's values and focus returns to the heading`; Go `TestUI18_SetupsListCarriesTheMultipliersOfItsCosts`; end-to-end W2, U20 |
| UI-19 (amended, D96) | The page has no per-label dropdown and no label chips. Labels are filtered with the selector box (UI-21) and with exact-match tokens (UI-22). The State filter works as before. | `UI-19 the page has no per-label dropdown and no label chips; the State filter and the selector box work`; end-to-end A2f (no "Available labels" heading) |
| UI-20 (amended, D96) | At 1280 px the Setups table does not scroll horizontally. | `UI-20 every column of the Setups table is one line` (mechanism only); end-to-end U20 (the real test, Chromium, with a 32-character setup name) |
| UI-21 (new, D96) | The Label selector box is a combobox that suggests, for the caret's position, label keys, operators, or the values of the key being written, all taken from `label_index`. Picking a suggestion replaces the token under the caret; picking a value after `=`, `==` or `!=` applies the filter. It is operable with the keyboard and by touch, and names itself to assistive technology. A selector typed by hand is sent as typed and an invalid one shows the API's message, as before. | `ui/src/pages/setups/selectorSuggest.test.ts`: `UI-21 suggests keys at the start of a requirement, after a comma and after !`; `UI-21 suggests the values of the key after =, == and !=, and nothing for a key that is not in the index`; `UI-21 suggests operators after a key and a space`; `UI-21 inside an in or notin list suggests values that have a term, are not empty and are not in the list yet`; `UI-21 a comma inside parentheses does not start a new requirement`; `UI-21 matches ignore case; prefix matches come before contains matches, each in the index's order`; `UI-21 renders at most 50 options and reports how many more match`; `UI-21 a pick replaces the whole token under the caret, also from the middle, and puts the caret after it`; `UI-21 a key that is a prefix of another key is completed only when picked`; `UI-21 the empty value is offered as (empty) and leaves key=`. `setups.test.tsx`: `UI-21 the selector box is a combobox: typing opens the list, Arrow Down and Enter pick, and a picked value filters through the API`; `UI-21 Enter with no active option submits the typed text; Escape closes the list and keeps the text; Tab picks nothing`; `UI-21 the list opens on click and on Arrow Down in an empty box, and not on focus alone`; `UI-21 aria-activedescendant follows the active option and the status line announces the count`; `UI-21 with an empty index or no label_index the box is a plain text box with no placeholder`; `UI-21 keys pressed during composition are left to the input method`; `RULE-2 the label selector goes to the API as selector= and a parse error is shown` (unedited); end-to-end A2f, U22 |
| UI-22 (new, D96) | A label value that cannot be written in a selector is suggested after `key=` and, when picked, becomes an exact-match token. The token filters the fetched list in the browser, combines with the selector and the State filter, holds one value per key, never reaches the API, and is removed with its own button. | `selectorSuggest.test.ts`: `UI-22 a value with no term is offered only after = and ==, and its pick removes the requirement from the text`. `setups.test.tsx`: `UI-22 picking a value with no selector term adds an exact-match token, filters the rows in the browser and sends nothing to the API`; `UI-22 a token combines with the selector and the State filter; another value of the same key replaces it; the same value again changes nothing`; `UI-22 removing a token restores the rows and returns focus to the selector box`; `UI-22 a token whose value is no longer in label_index stays shown and removable`; end-to-end U22 |
| UI-23 (new, D96) | The Settings page has no display label keys field. Saving settings sends the stored `display_label_keys` back unchanged. | `ui/src/pages/admin-settings/admin-settings.test.tsx`: `UI-23 Settings has no display label keys field and saves the stored keys unchanged`; `UI-23 every other setting saves as before, with the stored keys alongside`; `UI-23 a server error for display_label_keys, which has no field now, shows in the page`; end-to-end A0 (no "Display label keys" step) |
| UI-9 (replaced by UI-21 and UI-22) | The placeholder is taken from `label_index`. | `selectorSuggest.test.ts`: `UI-9 the placeholder is the first term of the index that is at most 16 characters, after the words Type or pick a label` (moved from `setups.test.tsx`; the UX specification words the placeholder "Type or pick a label, e.g. {term}", the term at most 16 characters, so the test's wording follows the built name); end-to-end A2f (placeholder) |
| UI-12 (amended) | The Setups page shows the source tag on the cost cell and the weight, source and attributes in the details panel; the acquire dialog clause is unchanged. | `UI-12 the cost cell carries a tag for reported and override, and none for rule or default`; `UI-12 the panel shows the weight, its source and the attributes; the row shows none of them`; the `UI-12 the acquire dialog …` tests (unchanged); Go `TestUI12_SetupsListReportsWhetherReportedWeightsAreOn` (unchanged); end-to-end W2 |
| SET-6 (retired, D96) | `display_label_keys` is stored, validated and returned by the API for compatibility. No page reads it and the Settings page does not edit it. | `the populated table shows holder, overdrawn word and costs, and no label column` (was `SET-6 populated …`); Go `TestSET6_SetupsListForDeveloper` and the settings tests (unchanged; they pin the kept API) |
| WGT-14 | Still met: the Setups list's weight and source equal what a poll records, read from the panel. | `UI-12 the panel shows the weight …`; Go `TestWGT14_EveryReaderShowsTheWeightThePollCharges` (unchanged); end-to-end A3 (reads the label from the panel), W2 |

Also: `ui/src/components/components.test.tsx` `Modal keeps Shift+Tab inside when a heading has focus` and `Modal returns focus to the fallback when the opener is gone`; `ui/src/lib/format.test.ts` `formatRate`.

**Not finished, not verified, or left as is**

- UI-20 is checked in a real browser only by the integration scenario, in Chromium. Firefox and Safari were not measured. On a window narrower than the table, the table scrolls sideways inside its own scroller, as every Hourglass table does; stacked rows for phones are proposed for later (D99).
- A free setup has no "Charging starts" line, because the server never sends `metering_description` (D94(e)).
- The top bar and the acquire dialog read `GET /api/v1/pressure` and can differ from the panel for up to one poll (D94(c)).
- A stored `display_label_keys` value stays in the database and in `GET /api/v1/setups`, unread; it can be changed only through the API (D97(j)).
- Filters, tokens included, are lost on reload (D97(h)).
- The wireframes `docs/wireframes/project/Setups.dc.html` and `AdminSettings.dc.html` were not redrawn; `docs/ui-notes.md` says they are behind.

## Configurable branding (owner-directed, 2026-12-01)

A deployment can show its own product name, logo, tab icon and home-screen icon, set in the `branding` block of the config file or the environment (D102, design `docs/design/branding.md`). With nothing set it is Hourglass with the built-in icons, as before.

| Requirement | What was built | Tests |
|---|---|---|
| BRAND-1 | Default name `Hourglass`, the built-in mark and the D68 icon set, now embedded in the Go binary (`internal/branding/assets/`) | Go `TestBRAND1_DefaultIsTheBuiltInSet`, `TestBRAND1_DefaultBrandingIsHourglass`, `TestBRAND1_ServerWithoutBrandingIsHourglass`; UI `BRAND-1 with no custom branding it is Hourglass and the built-in mark` |
| BRAND-2 | `branding.name`, `logo`, `favicon`, `apple_touch_icon` and their `HOURGLASS_BRANDING_*` variables; files read and checked at start | Go `TestBRAND2_BrandingBlock`, `TestBRAND2_LoadReplacesOnlyWhatIsSet`, `TestBRAND2_LoadRefusesABadFile`, `TestBRAND2_ConfiguredBrandingIsServed`, `TestBRAND2_BadBrandingFileStopsTheStartBeforeTheDatabaseIsCreated`, `TestBRAND2_BrandingSurvivesAnUpgradeAndARestart` (the v1.1.0 database, then a restart) |
| BRAND-3 | `GET /api/v1/branding` | Go `TestBRAND3_CustomBrandingIsServed`, the contract test |
| BRAND-4 | The four image routes, one favicon on both tab icon routes, `ETag` revalidation, the inert content security policy | Go `TestBRAND4_ACustomFaviconFillsBothTabIconSlots`, `TestBRAND4_ImagesRevalidateAndAreInert`, the contract test |
| BRAND-5 | The routes are public and the same for every caller | Go `TestBRAND5_BrandingIsPublicAndTheSameForEveryone`, the permissions matrix and the every-route-every-actor test |
| BRAND-6 | The UI's name, logo and title come from the API; the static page names no product; nothing is drawn before the branding is known | UI `ui/src/shell/brand.test.tsx` (eight tests under `BRAND-6`) |

Checked by hand: the bundled binary started with a name, an SVG logo and PNG icons, opened in Chrome: the tab title, the sign-in page's name and logo were the custom ones and the page did not contain the word Hourglass. `./ci.sh` passes, and `e2e/run.sh both` passes: every acceptance step in bundled and in split mode (about 12 minutes each), so the UI container's proxy carries the branding and icon routes. A local instance was also restarted and had its binary replaced twice with the branding block in place: the name, the images and their `ETag` values were the same each time.

**Not finished, not verified, or left as is**

- Not checked in Safari or Firefox. The tab icon in particular relies on each browser's handling of the two icon links; only Chrome was looked at, and only the page, not the tab strip.
- A deployment that sets only some of the four settings shows a mix of its own and the built-in branding. Nothing warns about it beyond the `custom branding` log line.
- The static page title is `Loading…` for every deployment until the app has read the branding (D102, marked REVIEW).

## The split sign-in page (owner-directed, 2026-12-01)

The sign-in page is two columns from 960 px wide: the sign-in controls on the left, one large picture on a light grey panel on the right. A deployment sets the picture with `branding.login_image`; without it the panel shows the deployment's logo drawn large, or the built-in mark (D103). A senior UX designer wrote the specification (`docs/design/login-page-ux.md`) and did the acceptance pass on the build.

| Requirement | What was built | Tests |
|---|---|---|
| BRAND-7 | `branding.login_image` and `HOURGLASS_BRANDING_LOGIN_IMAGE`; `GET /api/v1/branding/login-image`; `login_image_url`, `login_image_type` and `logo_type` in `GET /api/v1/branding`; a warning at start for an SVG that cannot scale; "save a photo as JPEG or WebP" on the oversize error | Go `TestBRAND7_SignInImageIsIndependentOfTheLogo`, `TestBRAND7_AnSVGThatCannotScaleIsAWarningNotAnError`, the extended `TestBRAND1_` to `TestBRAND5_` tests, `TestBRAND2_BrandingSurvivesAnUpgradeAndARestart`, the contract and permissions tests |
| UI-24 | The right side: the sign-in image, else the logo in the mark's square, else the built-in mark; a vector fills its space and a bitmap is never enlarged; a failed image leaves the panel empty | `ui/src/pages/login/login-split.test.tsx`, eight tests under `UI-24` |
| UI-25 | Below 960 px the operator's image is not in the page and is not downloaded; it follows the window when it is resized | the same file, three tests under `UI-25` |
| UI-26 | One main region, one level-1 heading, the panel hidden from assistive technology, the tab order, and "Sign in as admin" primary when it is the only way in | the same file, five tests under `UI-26` |
| AUTH-6 | Unchanged: every control, label, error and route | `login.test.tsx`, `brand.test.tsx` and `Gate.test.tsx` pass with no edit |

UX acceptance: the designer measured all 36 checks of the specification's section 8 in headless Chromium against ten running instances of the bundled binary (plain, logo only as SVG and as a 64 px PNG, a wide, a tall, a square SVG and a small sign-in image, a 40-character name) at 320 to 1920 px wide, and intercepted the sign-in options call for the states a real instance could not show. All 36 pass. `./ci.sh` passes, and `e2e/run.sh both` passes every acceptance step in bundled and in split mode through the new page (about 12 minutes each).

**Not finished, not verified, or left as is**

- Chromium only. Firefox and Safari were not measured; the built-in mark's size uses container query units, with a fixed 320 px size as the fallback.
- The change-password and not-authorized pages keep the centred single column; the designer recommends moving them to the split layout in a follow-up.
- A deployment that sets a name and no logo shows the built-in mark beside its name, and large on the sign-in page, by the rule that each branding setting is independent. The designer lists it as a decision for the owner.
- Focus rings and screen-reader output were checked through the accessibility tree and computed styles, not with a screen reader.

## Manager roles, teams and team tokens (owner-directed, 2026-12-07; release v1.7.0)

Built on the branch `manager-roles`, cut from `main` at `91982db` (release `v1.6.1`), to [design/manager-roles.md](design/manager-roles.md) (D106 to D122; requirements MGR-1 to MGR-13 and UPG-4). The task record is under `.orchestrator/manager-roles/`. The owner tested it by hand, asked for four rounds of changes to My team (D118 to D120) and on 2026-12-08 approved the merge and the release as `v1.7.0`. When this entry was written nothing was committed, merged or tagged; the final run on the frozen tree and the release steps came after it. `docs/SPEC.md` is not edited; the edits its source needs are listed in D115.

**Built**

- The `manager` role, in the same per-person set as `developer` and `admin`. Only `developer` and `admin` can acquire a setup, so a manager-only user cannot, has no own tokens and no monthly allowance (MGR-1, MGR-12; D110).
- Teams: an admin builds the hierarchy (one manager per person, no cycles, chains of at most 63 lines, a stale dialog refused with nothing written); a senior manager sees the whole tree below them (MGR-2, MGR-10; D112). The manager role cannot be removed while the person has reportees, and removing it expires their unassigned team tokens (MGR-3).
- Team tokens: an admin sets each manager's start-of-month amount (the first one is credited at once); the unassigned part expires at month end and the pool refills to the admin's amount; an admin can also grant to a manager's team tokens (MGR-4, MGR-5, MGR-11; D107, D111). They live in their own append-only ledger, and every assignment and take-back is one row in `transfers` (MGR-8).
- A manager assigns team tokens to anyone in their team, at any depth, and takes them back under the admin setting `manager_take_back` (`assigned_only` by default, or `anything_left`); a take-back needs a reason, and transfers before an in-period expiry or reset do not count (MGR-6, MGR-7; D109, D117).
- A manager sees, for each person in their team, tokens left, what is burning, projected run-out and tokens per day, and for anyone with people under them what that team burns (`team_burn`, D119); a person sees who their manager is, and the ledger names each assignment and take-back; a manager outside the viewer's view is shown as "Another manager" (MGR-9, MGR-10; D116).
- One migration, `0009_manager_roles`, copying `user_roles` and `ledger` in one transaction (D108); nine new routes and additive changes to `GET /me`, `GET /me/ledger`, the admin users and the settings, all in `api/openapi.yaml` and the generated UI types.
- UI: My team (one name-or-email box, Expand all / Collapse all, sorting by column header inside the tree, a per-manager expand button, a header row pinned at 1228 px and wider; D118 to D120) and Teams pages, the Manager role on Users and pre-approvals, the Managers card on Settings, team tokens on My usage and in the top bar, and wireframes (`docs/wireframes/project/MyTeam.dc.html`, `AdminTeams.dc.html`).
- Upgrade tests against a database recorded from the published `v1.6.1` (`testdata/upgrade-v1.6.1/`): the application starts on a copy and migrates it in one step, every row, balance and setting is kept, 136 recorded responses are reproduced with only the named additions, the month rollover gives what v1.6.1 gave, and a failed migration leaves a database v1.6.1 still opens (UPG-4; D113).
- A local dummy organization for hand testing, `deploy/dev-org/dev-org.sh` (eleven people in the invented Northwind: a senior manager with three direct reports, two of them managers with three reports each, and one developer with no manager; `scale` grows it to four managers with 20 developers each, about 85 people), on ports 8090 and 8095 (D114, D121).
- Documentation: `docs/design/manager-roles.md`, D106 to D122, the upgrade section "Upgrading to v1.7.0" in `docs/deploying.md`, the notes in `docs/integrating.md`, "Manager roles" in `docs/ui-notes.md`, and the section on the dummy organization in `deploy/README.md`.

Checked so far: independent verification (tasks 16, 20, 22, 36 and 38) found no blockers; its defects were fixed (D116, D117) and `./ci.sh` was green (41 targets) after the last tweak. The new end-to-end `managers` spec exists (`e2e/browser/tests/managers.spec.ts`). The final run on the frozen tree (task 23, 2026-12-08) passed with nothing skipped: `./ci.sh` (41 targets), 858 Go tests and 513 UI tests; the 16 upgrade tests on the recorded v1.6.1 database (136 responses reproduced, 11 added fields); the published `v1.6.1` images upgraded to images built from this tree, bundled and split, on real volumes (58 responses per stack with only the 11 added fields, every row kept, schema 8 to 9, an active hold keeps burning, the v1.6.1 UI works on the new API); both end-to-end modes (18 acceptance and 10 manager steps each) and the integration mode (22 steps); and the dummy organization built from scratch in both shapes.

**Not finished, not verified, or left as is**

- After a failed migration the database is unchanged at schema 8 and the published `v1.6.1` image serves it again (run in the final run, on a clone with a planted bad row). The v1.6.1 API refuses a database that has been migrated ("schema version 9 is newer"), so going back after a successful upgrade needs the backup. The month rollover on a really upgraded database was run on the bundled deployment only; the split one shares the binary and is covered by the Go test.
- The migration copies the whole ledger: about 1.4 s for 300 000 rows on a copy, and the file stays about one ledger copy larger until an offline `VACUUM` (D108). The figures come from a synthetic ledger.
- The owner used My team and the transfer dialogs by hand in the dummy organization. A 390 px viewport was checked in emulated Chromium only (no sideways page scroll, controls usable), never on a phone; the pinned header was seen in Chrome at 1300 px and emulated at other widths.
- Kept as built, by the owner's go-ahead (D122): an amount set after a month at 0 is credited at once; manager-only users see setup holders on Setups; a v1.6.1 Users page can drop the manager role during split-deployment skew; the dialog preview lines; month-start dates are exact only from UTC-11 to UTC+12 (an exact date needs a new API field).
- Known and left: the pinned header on admin Teams starts at the shared 1228 px although that table is narrower; `setups.test.tsx` reports an unhandled error under shuffled order, and `brand.test.tsx` once timed out under three parallel Bazel runs (both unrelated to this feature).
- Going back to `v1.6.1` after a successful upgrade needs the pre-upgrade backup. In split mode both images should be upgraded before anyone edits roles (D112(d)). That a v1.6.1 binary refuses a `manager` entry in a pre-approved users file appears to be so but was not run.
- A manager's projected run-out in the dummy organization shows "not this month" until the holds have burned for about an hour (inference).
- `docs/SPEC.md` and the spec's source still lack the manager requirements and table rows; D115 lists the edits they need.

## Automated deployment requests (owner-directed, 2026-12-31; release v1.10.0)

Built on the branch `feat/deployment-requests`, cut after release `v1.9.0`, to [design/deployment-requests.md](design/deployment-requests.md) and [its requirements](design/deployment-requests-requirements.md) (DEP-1 to DEP-30; decisions from D124 on). The task record is under `.orchestrator/deployment-requests/`. When this entry was written nothing was merged or tagged. `docs/SPEC.md` is not edited; D136 and D140 list the edits its source needs.

**Built**

- A holder asks from the Setups page for a deploy or an undeploy, now or at a set time, and can change or cancel it until it starts. The customer's own integration service accepts or refuses each request while the developer waits, and reports how it goes. Hourglass itself still deploys nothing.
- A form that an admin writes (text with presets, choice, secret, checkbox; fields shown by another field's value). Secret answers go to the service once and are never stored or logged (D126, D147).
- The setting off, testing with named testers, or on for everyone; a checklist, a test request, the open requests and the latest calls on the admin's Automation page. Off after install and after an upgrade.
- "Release the setup when it is deleted", carried out by the poll that no longer sees the setup (D131). A request ends with its hold (D130).
- The optional `DeploymentReceiver` interface with a fake and a conformance suite, the `deployment_requests` key of the `webhook` hook, two event types, fourteen routes and two service account scopes.
- One migration, `0012_deployment_requests`: five new tables, nothing existing changed (D127).

| Requirement | Tests (examples) |
|---|---|
| DEP-1, DEP-27 | Go `TestDEP1_OffAfterInstallAndEveryRequestRouteAnswersNotConfigured`, `TestDEP27_NonTesterGetsExactlyWhatOffGives` |
| DEP-2 to DEP-4 | Go tests in `internal/deployform/` and `internal/api/deployment_form_test.go`; UI tests of the editor |
| DEP-5 | Go `TestDEP5_SecretValueAppearsNowhere`, `TestDEP5_NothingTheServiceRepeatsLeavesTheCallPath` |
| DEP-6 to DEP-12 | Go `TestDEP6_OnlyTheHolderCanAsk`, `TestDEP10_RefusalStoresNothingAndCarriesFieldMessages`, `TestDEP11_OneOpenRequestPerHold`; UI `ui/src/pages/setups/deployments.test.tsx` |
| DEP-13 to DEP-17 | Go `TestDEP13_ScheduledRequestBecomesDueAtItsTime`, `TestDEP14_TheFirstPollThatAgreesConfirmsASuccess`, `TestDEP17_AReportedStatusChangesNoCharge` |
| DEP-18 to DEP-20 | Go `TestDEP18_UndeployOnlyOnTheCallersDeployedHold`, `TestDEP19_ReleaseWhenDeletedReleasesAtThePollThatNoLongerSeesTheSetup`, `TestDEP20_ARequestEndsWithItsHold`; UI `ui/src/pages/setups/release.test.tsx` |
| DEP-21 to DEP-23 | Go `hooks/webhook/deployment_test.go`, `internal/api/deployment_status_test.go`, `internal/api/deployment_list_test.go` |
| DEP-24, DEP-30 | Go `TestDEP24_V190ResponsesAreUnchangedWhileOff`, `TestDEP30_V190DatabaseUpgradesAtStartAndKeepsEveryRow`, on a database recorded from the `v1.9.0` source and checked against the released image (D134) |
| DEP-25 | Go `TestDEP25_WholePathWithAScriptedService`; steps D1 to D14 of `e2e/run.sh integration` |
| DEP-26 | This page and the guides: `docs/deploying.md`, `docs/extending.md`, `docs/ui-notes.md`, `README.md` |
| DEP-28, DEP-29 | Go `internal/api/test_request_test.go`, `internal/api/automation_test.go` |

Checked on 2026-12-30 by an agent that did not write the code, before the documents were written: `./ci.sh` (43 test targets), 1020 Go tests, 895 UI tests, `e2e/run.sh integration` (36 steps) and `e2e/run.sh both` (56 steps), all passed with nothing skipped. 29 of the 30 requirements were met; DEP-26, the documents, was not built yet. The same agent went through the feature by hand in a browser, searched every table, log and response for typed secrets and found none, and upgraded the recorded `v1.9.0` database with the real image.

**Not finished, not verified, or left as is**

- No real integration service has used it: every run had a scripted one.
- Chromium only. Firefox, Safari and a screen reader were not tried.
- Not in the browser scenario, but in unit tests and checked by hand: split mode, Change, Cancel, a failed and an overdue request, and Transfer.
- The schedule is looked at every 5 seconds, so a request can become due up to 5 seconds, plus the time of one pass, after its set time. The requirement allows 10.
- After a success nobody can ask for a deploy or undeploy of that setup until the next successful poll, and a request that ends while the feature is off is not shown to its holder. Both are in the known limits of `docs/deploying.md`.
- The events sent with the feature off were not compared with those of `v1.9.0`.
- `TestUPG4_ApplicationStartsOnV161DatabaseMigratesAndRestartsClean` failed with "database is locked" in 3 of 1350 runs under load, and in 1 of 1350 on `main`: the test's own read had no busy timeout. It has one since 2026-12-31. UI tests can time out when several suites run at once.

## Milestones

| # | Milestone | Status |
|---|---|---|
| 0 | Repository: license, README stub, .gitignore, spec copy | Done |
| - | Spike: govmomi simulator resource pools and cluster figures | Done (D5 to D8) |
| 1 | Build skeleton: Go module, Bazel bzlmod, rules_go, Gazelle, CI script | Verified |
| 2 | Pure core logic: selectors and rate rules, bands and smoothing, debits, ledger and rollover | Verified |
| 3 | SQLite store and migrations | Verified |
| 4 | Extension API, fakes, conformance suites, `inventory`, `default`, `static`, `webhook` | Verified |
| 5 | Collector and event queue (plus settings, ledger service, hold rules) | Verified |
| 6 | Auth and JSON API, `api/openapi.yaml`, contract test | Verified |
| 7 | React + TypeScript UI | Verified |
| 8 | vSphere provider and pressure source, `check-provider` | Verified |
| 9 | Images, compose stacks, end-to-end acceptance path in both modes | Verified |
| 10 | README quick start, `docs/extending.md`, `docs/deploying.md`, `CONTRIBUTING.md`, `examples/custom` | Verified |

## What verification found and what was done about it

Each milestone was checked by a separate agent working in a clean clone.
The findings that mattered:

- **Store:** ledger rows could be rewritten with `INSERT OR REPLACE`; a
  panic inside a transaction left the write lock held. Both fixed.
- **Metering:** a clock stepping backwards could double-charge; a poll at
  exactly midnight on the 1st could run ahead of the rollover. Both fixed.
- **Security:** an admin could save a resource-name template that hung the
  collector (the template has since been removed, D40); a route registered outside the route table would have escaped
  the permissions tests; rule changes were audited without before and after
  values; deleting every setup would re-apply the seed. All fixed. No
  critical or high findings; a user with no role got no data from any
  route under attack, and planted secrets never appeared in logs, responses
  or the database.
- **Performance:** the admin Users list took about 0.6 s at spec scale
  (200 users, 100 setups, 18 days of 5-minute polls) against the 0.5 s
  limit. Fixed: every route now answers in under 0.5 s on that data (the
  Users list in about 0.15 s) and a poll takes about 0.2 s. A scale test
  guards it.
- **Balance cache:** the first version of that performance fix let the
  cached balance drift after a rollover that closed two or more months.
  Verification caught it before it was pushed. Fixed and re-verified with
  200 randomised operation sequences: the cached balance equalled the
  ledger after every step. The ledger itself was never wrong.
- **UI:** a failed page load left a blank page; side panels did not take
  keyboard focus. Both fixed. The pages were viewed in a real browser at
  two desktop widths with no clipped, overlapping or missing content.

## Not finished, not verified, or left as is

- **Real vCenter:** nothing has been run against one. All vSphere code is
  tested against a hand-written fake and the govmomi simulator only.
- **Stray binary in history:** a compiled 32 MB `simulator` binary was
  committed by mistake in `b349a63` and removed in `74c76ba`. It is still in
  the pushed history; removing it needs a history rewrite (D39).
- **Commit size:** several commits are milestone-sized (thousands of lines)
  rather than small.
- **Admin lockout:** the local admin sign-in limit is per account, so
  anyone who can reach the sign-in route can keep it locked out (D31).
- **Debt and role removal:** debt is not carried for a user who has no role
  at the moment of a rollover (D23).
- **Two processes on one database:** two rollovers running at the same
  instant could write a carry-over twice. The spec is single-instance and
  the process serialises its own rollovers, so this needs two processes on
  one database file, which `docs/deploying.md` says not to do.
- **Reference scenario settings:** the `size` display column is an admin
  setting, set once in Settings after first start; the seed file covers
  setups and rate rules only (D33).
- **Not covered:** mobile screen widths; accessibility beyond keyboard
  focus in dialogs and panels; a browser download quirk on this machine
  (Playwright's Chromium install can hang; `e2e/README.md` has the
  workaround).
- **Out of scope by the spec:** deploying or tearing down anything, the
  manager role and team budgets, notifications, token transfers.

## First run against a real vCenter

Mocks cannot settle these (from the spec, with what was learned):

- [ ] The read-only vCenter role has every privilege the provider needs
      (the built-in Read-only role appears sufficient; inferred, not run).
- [ ] The real resource pool names match `pool_name_prefix` /
      `pool_name_suffix` in the vsphere config. Clusters inside
      host sub-folders are not discovered (D27).
- [ ] The pressure source's cluster numbers agree with what vCenter shows.
      They are read as reservations, not live usage (D6).
- [ ] TLS and certificate settings work against the real endpoint with
      `insecure_skip_verify: false`.
- [ ] A poll finishes well inside the poll interval at real inventory size.

`hourglassd check-provider` supports that run.

## Decisions to review

All decisions are in [decisions.md](decisions.md). The ones marked
**REVIEW** there:

| Decision | In one line |
|---|---|
| D3 | Orchestration files (`.orchestrator/`) are tracked in this public repository. |
| D6 | vSphere "allocation" is read as reservations. |
| D8 | The local stacks use a simulator image built from this repository. |
| D10 | An `outages` table was added to the spec's 15 tables. |
| D11 | Band lower bounds are inclusive (exactly 50% gives 1x). |
| D12 | A gap longer than twice the poll interval is not charged at all. |
| D13 | Label values with spaces or punctuation cannot be named in a rule. |
| D19 | Charging starts at the poll after metering starts; time between the last poll and a release is not charged. |
| D22 | A debit is booked in the month of its poll. |
| D23 | Debt is not carried for a user with no role at rollover. |
| D27 | Clusters inside vCenter folders are not discovered. |
| D28 | Third-party builds import `pkg/hourglass/server` as well as `pkg/hourglass`. |
| D29 | The end-to-end run uses a test main with a movable clock. |
| D30 | Three build- or test-only npm packages with licenses outside the spec's list are allowlisted. |
| D31 | The local admin sign-in limit is per account. |
| D39 | The stray binary stays in history unless you ask for a rewrite. |
| D40 | Owner-directed: resource naming moved out of the core into the provider. |
| D41 | Owner-directed: admins land on Setups; My usage is at `/usage`. |
| D43 | Owner-directed: a user's release of a still-deployed setup is accepted and pending, not refused (`still_deployed` is gone). |
| D60 | `hold.releasing` is queued inside the transaction; three residual cases (failed commit, webhook before the state shows it, owner lookup failure) are covered by idempotent handlers and reconciliation. |
| D47 | Failed service-token attempts are limited per connection address; a valid token is never refused; behind a proxy all callers share one failure budget. |
| D61 | A release made with no successful poll since start-up is immediate even if the setup is deployed; release is decided from the last poll, not the stored report. |

Also worth a look, though not marked: D33 (reference-scenario settings are
not seedable), D34 and D38 (what the end-to-end test does outside the UI),
D35 (the OIDC callback always redirects to `/`), D36 (how the balance
cache is kept), D42 (the integration API and the spec-source edits it needs), D47 (the rate limit behind a proxy), D44 to D46 (the stored-report rules), D48 (service-account
naming and token format), D50 (a deleted account's name can be reused), D51
to D55 (how the core learns about `reported` and how the extension reads the
reports), D57 and D58 (repeat release clicks; the completing poll is still
charged), D60 (`hold.releasing` is queued inside the transaction).
