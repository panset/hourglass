# Task 15: independent verification of the permissions, and of tasks 12b, 13 and 14

**Verdict: pass.** Date: 2026-12-30. Verified state: the working tree on `feat/deployment-requests` over `3eaf099`
(tasks 12b, 13 and 14 uncommitted). I found no way for anyone to see, read, cancel, create or report on a
deployment request they should not, in any value of the setting, in the tests or against a real server.
Eight findings, **none blocking**; finding 1 needs the owner's word before task 16 builds the request list.

## Findings

1. **Not blocking; decide before task 16. DEP-16 is not met when a request was changed.** The requirement:
   "An admin can see every open request and the last result for each setup". The design (section G, the
   route table): "Every open request, and the last ended request per setup". The code follows the design.
   A change ends the old request as `cancelled`, reason `replaced`, and that row becomes "the last ended".
   Reproduced on the scratch server (`rows.txt`, "Item 13(a)"): the admin's list for lab-11 was
   `failed "No disk left."`; after the holder scheduled a new deploy and changed its time it was
   `scheduled` plus `cancelled (replaced)`, and the failure was gone from every route an admin has. A
   `replaced` row is not a result in any reading: the request lives on as the new one. For a request the
   holder cancelled, or one that ended with its hold, "last ended" is a fair reading of "last result".
   Task 14's author says the same (its decision 1). A fix is small (leave `replaced` out of the last ended
   request of the list; the same store query also feeds the deployed check, where `replaced` never matters).
2. **Not blocking. A thin inference about someone else's request.** For up to one poll interval after a
   request succeeded on a setup, the deployed state of that setup is "not known". If the hold ends in that
   window, every other user with the feature sees that free setup without `can_acquire_and_deploy` while
   other free setups have it, and the next holder is refused with "It is not known yet whether lab-07 is
   deployed." (`rows.txt`, "What another user can infer"). It tells them that some request succeeded there
   within the last poll interval, nothing more. DEP-14 says "Other users see nothing of the request". The
   design chose this on purpose (a new holder must not trust the old poll). Accept, or say so in the design.
3. **Not blocking. The MGR-10 guard exempts by substring.** See "Step 5" below.
4. **Not blocking. The `writeError` change (task 12b) is visible to operators on every route.** Acceptable
   under DEP-24 as worded; it wants one line in the upgrade notes. See "Task 12b".
5. **Not blocking. DEP-17 has no test of its own name through the status route.** `TestDEP17_*` live in
   `internal/collector` and write the status through the store. That a report of `succeeded` neither marks
   the hold deployed nor releases it is pinned in `internal/api` under DEP-14 names: breaks B1b and B1c went
   red only by `TestDEP14_StatusIsShownToTheHolderAndToNoOtherUser` (it compares the hold before and after)
   and by row R7 of `TestDEP14_SetupsCarryWhatEachRowNeeds`. The second then panics on an unchecked type
   assertion (`deployment_access_test.go:793`, `row["holder"].(ujobj)` on a row that has no holder), which
   ends the package run and would hide other failures in it.
6. **Not blocking. A request that fails after the setting moved to off is invisible to its holder.** While
   off, the holder of an open request sees it (DEP-1, last bullet; design D2); the moment it ends, the
   `automation` object leaves the row and the read answers `409 not_configured`, so the holder is never told
   it failed or why until the setting comes back (`rows.txt`, "DEP-1: a request made while on"). This follows
   from DEP-1 ("While it is off, no user sees ... a request's status") and D2 ("an open request"), which pull
   against DEP-14 and DEP-18 ("the holder sees the reason"). The admin's list shows it. A wording question
   for the requirements, not a code defect.
7. **Not blocking. Three places where the design is silent or looser than the requirement, all built the
   safe way.** (a) DEP-7 says a hold with no request behaves as today "in every page, route and event" bar
   the badge; D3 adds `automation` and `automation_available` to such a hold for a user the feature is
   available to. Needed for DEP-5 and DEP-8; the sentence in DEP-7 wants "while the feature is not available
   to the user". (b) The design does not say that `form_revision` is absent when the feature is not
   available (task 14, decision 3). (c) The design does not say what a removed provider means for DEP-19
   (task 13, decision 1).
8. **Not blocking, cosmetic.** A request whose hold is released in the same poll that first could have
   confirmed it stays `succeeded` and unconfirmed for good (task 13, decision 2). Only the admin's list
   shows such a row, and it does not show `confirmed`.

**Question for the owner:** in the admin's list, should a request that was only changed (`replaced`) count
as "the last result" of its setup? I recommend no (finding 1).

## Test counts (my own runs; nothing here is from an author's report)

| Run | Result |
| --- | --- |
| `./ci.sh`, once | exit 0. Bazel ran 0 of 43 test targets (all cached), so it proves nothing by itself; the counts below are from uncached runs. |
| `go test -count=1 -json ./...`, four times (once, then a loop of three) | each run: **1015 top-level tests, 2518 subtests, 38 packages with tests, 0 failed, 0 skipped**. No test failed in any of the four runs. |
| UI: `bazel test //ui/... --cache_test_results=no` | 3 targets pass; vitest: **32 files, 520 tests passed**; typecheck and the schema drift check pass. |
| The permissions tests by name, `-count=1 -v` (step 1) | 18 top-level tests, 931 subtests, all pass, none skipped. `TestDEP23_EveryNewRouteForEveryPrincipalInEveryMode`: **840 cases** (5 states of the setting and tester list x 14 routes x 12 principals; the test itself fails if the number is not 840). `TestPermissions_EveryRouteEveryActor`: 75 routes, each for the 12 principals. `TestDEP23_EachNewIntegrationRouteHasItsOwnScope` and `TestDEP23_UpgradedAccountsHoldNoNewScope` pass. |
| Upgrade tests by name (`TestDEP30_`, `TestDEP24_`, `TestDEP23_`, `TestUPG`) | 28 top-level, 844 subtests, all pass. Their files and fixtures are byte-equal to `HEAD` (`git status` lists none of them; the one new file with a `TestDEP23_` test is task 14's). |
| Race detector, `go test -race` on the DEP-6, 14, 17, 19, 20 tests of `holds`, `collector`, `api`, `store` | pass, no race reported. |
| Tests named by the cards, the amendments and the briefs of 12b, 13, 14, 15 | 81 names; 80 exist, ran and passed in the full run, none skipped. The other one, `TestDEP25_WholePathWithAScriptedService`, is task 18's. |

## Part A. The permissions

### Step 2. Every route, every principal, every value of the setting, against a real server

A server built from this tree ran on a scratch database at 127.0.0.1:18580 with the real webhook
receiver configured and my scripted far end at 127.0.0.1:18581. Ports 8080 and 8081 were never bound and
nothing of the owner's was stopped. Principals: no credentials, a cookie that names no session, an expired
session, una (active, no role), pen (pending), rej (rejected), otto (developer, no hold), tess (developer,
tester), nora (developer, holder, not a tester, the report of a manager), mona (manager and developer, the
manager of hank, holder), lead (manager only), hank (developer, holder, tester), ada (SSO admin, admin role
only), adev (SSO admin and developer, holder), the local admin, and twelve service tokens (each of the
seven scopes alone, every scope, none, all but `deployment_requests:read`, all but
`deployment_requests:write`, expired).

Six passes: off before any use; testing; on; testing with earlier requests open; off with earlier
requests open; off again with none open. **2804 calls; the full table is `matrix.tsv`** (pass, value of
the setting, principal, probe, method, path, expected by the requirements, observed, agrees).

- 2588 calls had an expectation I wrote from the requirements before calling: **2586 agree**. The other 2
  are `429 rate_limited` where I expected `401`: the sixth use of the expired token in one server lifetime
  met the existing limit on failed bearer tokens (SVC-7). Not a defect.
- 24 of the agreeing rows are marked: my first expectation named `forbidden` where a user with no role gets
  `403 no_role` on every admin route, as on the v1.9.0 admin routes (checked on `/admin/users` and
  `/admin/settings`). The status was as required; the mistake was mine.
- 216 calls had no expectation (guessed request ids); they were compared across the passes in step 3.
- No call answered 5xx. The server log of the whole attack has five error lines, all `poll failed`, all
  provoked by me.

Summary of what was observed (every cell is in `matrix.tsv`):

| Route | Principal | Off, none open | Testing | On | Off or testing, earlier requests open |
| --- | --- | --- | --- | --- | --- |
| The 4 user routes and the 8 admin routes | no session, bad cookie, expired session, any service token | 401 | 401 | 401 | 401 |
| The 4 user routes and the 8 admin routes | una, pen, rej | 403 `no_role` | same | same | same |
| The 8 admin routes (status, mode, form read and save, add and remove tester, test request, request list) | ada, adev, local admin | answer | answer | answer | answer |
| The 8 admin routes | every other signed-in user | 403 `forbidden` | same | same | same |
| `GET /deployment-form`, `POST /setups/{id}/deployment-requests` | lead (manager only), local admin | 409 `not_configured` | same | same | same |
| the same two | acquirers who are not testers (otto, nora, mona, ada, adev) | 409 `not_configured` | 409 `not_configured` | form 200; submit: 403 `not_holder` on someone else's hold, 409 `setup_not_held` on a free setup, 404 on no such setup | 409 `not_configured` |
| the same two | testers (hank, tess) | 409 `not_configured` | as "on" (hank on his own hold: 201, then 409 `request_open`) | as testing | testing: as testing; off: 409 `not_configured` |
| `GET /deployment-requests/{id}`, `POST .../cancel` | admins | 404 for no such request | 200 for any, 404 for none; cancel wants a reason (400 without) | same | same |
| the same two | the holder of the request | 409 `not_configured` | 200 own; 404 others' and none (tester) | 200 own; 404 others' and none | own open request: 200 in every value; ended, others', none: 409 where the feature is not available to them |
| the same two | another user with the feature | - | 404, the same bytes as for no such request | 404, the same | - |
| the same two | another user without the feature; lead | 409 `not_configured` | 409 | lead 409 | 409 |
| `GET /integration/deployment-requests` | a token with `deployment_requests:read` | 409 `not_configured` | 200 | 200 | 200, with `mode` as set |
| the same | any token without that scope (the other six alone, none, all but it) | 403 `forbidden` | same | same | same |
| `POST /integration/deployment-requests/{id}/status` | a token with `deployment_requests:write` | 409 `not_configured` | 404 no such request; 409 `conflict` not due yet; 409 `request_ended`; 200 on a due one | same | same |
| the same | any token without that scope | 403 `forbidden` | same | same | same |
| both integration routes | any session, expired token | 401 | 401 | 401 | 401 |
| `GET /setups`, `GET /me/holds` (changed) | anyone with a role | 200, no new member for anyone | new members for testers only | new members for acquirers | a holder with an open request and no feature: `automation.request` with Cancel only, `open_request`; nobody else anything |

Lead and the local admin never got a new member in any pass. An SSO admin with only the admin role can
acquire a setup (`store.IsAcquirer`), so the feature is available to her when on; I had modelled that wrongly
at first and corrected the model, not the data.

### Step 3. A non-tester in testing against off

Compared per principal and route, after this normalisation: values that are timestamps became `<time>`;
floats were rounded to six places (the smoothed pressure differed in the 17th digit between two passes);
request ids in paths were folded to `{id}`, because in "off before any use" no request exists and the probe
used ids that name nothing, while in testing the same probe used a tester's real requests, which is the
point of the comparison. Calls answered 429 were left out (none for these principals).

| Who | Testing against off, before any use | Testing against off, with earlier requests open |
| --- | --- | --- |
| The seven signed-in users who are neither testers nor admins (una, pen, rej, otto, nora, mona, lead) | 140 route-and-principal pairs, **140 identical** | 140 pairs, **140 identical** (nora had a request of her own open in both) |
| No session, bad cookie, expired session | 48 pairs, 48 identical | 48 pairs, 48 identical |
| Admins | differ only where they must: the admin routes answer and show what happened; a request that exists is read | the mode, the form and the call log only |
| Service tokens | differ only on the two integration routes, for tokens that hold the scope | the `mode` member of the read only |

Off before any use against off after everything ended, for everyone who is not an admin (testers
included): 228 pairs, 228 identical. The feature leaves nothing behind for them.

### Step 4. Crossings

Each line is in `crossings.txt` or `rows.txt` unless it names `matrix.tsv`. "Same as missing" means the
status and the whole body were byte-equal to the answer for a request id that names nothing, asked by the
same principal in the same call shape.

| Crossing | Refusal | Reveals that the request exists? |
| --- | --- | --- |
| Another user's request id on read (otto, mona the holder's manager, tess a tester) | 404 `not_found` | No: same as missing |
| The same on cancel: no body, with a reason, with a body that is not JSON | 404 `not_found` | No: same as missing for each shape. The request stayed scheduled. |
| Naming it as `replaces` on one's own hold | 404 `not_found` | No: same as missing |
| Naming someone's hold as `hold_id` on one's own setup | 400 `validation` | No: same as for a hold id that names nothing |
| A released hold's request, read, cancelled or changed by the next holder (tess after otto) | 404 `not_found` | No: same as missing |
| The request of a hold transferred to you (otto after hank), read, cancelled, changed | 404 `not_found`; the row of the hold shows `request: null` | No: same as missing. The earlier holder still reads his own. |
| An admin submitting for the holder (ada; adev; `matrix.tsv`) | 403 `not_holder` | It says who does not hold the setup, which the Setups page shows anyway |
| A manager for a report (mona for hank; lead for nora) | mona 404, lead 409 `not_configured` | No: same as missing for each |
| Manager only (lead), every user route, every value | 409 `not_configured` | No |
| The local admin: the two request-making routes | 409 `not_configured`; reads and cancels as an admin | - |
| A service token on a user or admin route (every scope, read only, expired) | 401 `unauthenticated` | No |
| A session on an integration route (every signed-in principal) | 401 `unauthenticated` | No |
| Each scope alone, no scope, all but the needed one | 403 `forbidden` on both routes, for a real id and a missing one alike | No |
| A guessed id (1, 2, 3, 999999, `abc`, `0`, `-1`, 20 digits, an injection string) | with the feature: 404, or 400 for a malformed id; without it: 409 for all | No |
| The status route for a request that ended (also after its hold was released, forced or transferred) | 409 `request_ended` | To a token with the write scope, yes: 404 for no such request, 409 for an ended one. Required ("its own error", DEP-14); the same token class reads requests anyway. |
| The request list as a non-admin | 403 `forbidden` (no role: 403 `no_role`; no session or a service token: 401) | No |
| The holder cancelling without the CSRF token | 403 `csrf`; the request stayed | - |
| The holder of an overdue request, and two others | the holder: 200 cancelled; otto and mona: 404 | No |
| A tester removed while a request of theirs is open | reads and cancels it; cannot change it or make another (409 `not_configured`); after it ended reads 409 | - |
| A holder with the setting moved to off, another user asking for that request | 409 `not_configured`, the same as for a missing one | No |

### Step 5. The one-prefix addition to `TestMGR10_DeveloperCannotReadAnotherDevelopersUsage`

The guard (`internal/api/manager_roles_test.go:222-226`) fails for any route of access level "role" that
takes `{id}` unless its pattern contains `/setups/`, `/holds/` or, new, `/deployment-requests/`. It stood
for one thing: no route lets a developer name another user and read their data. Two routes are exempted by
the new prefix: `GET /api/v1/deployment-requests/{id}` and `POST /api/v1/deployment-requests/{id}/cancel`.

- **Covered by tests that name those two routes:** `TestDEP6_OtherPeopleLearnNothingOfARequest` (another
  developer, the holder's manager who is a developer too, a manager only; read, and cancel in three body
  shapes; open and ended; each answer compared byte for byte with a missing id; the request unchanged),
  `TestDEP6_OnlyTheHolderAndAdminsSeeARequest`, and the 840-case matrix, which probes "someone else's open
  request" on both routes. Breaks G6 and G7 turned all three red. So every case the guard stood for is
  covered for these two routes.
- **What a reviewer should know:** the exemption is a substring, not the two patterns. Any later role-level
  route with `{id}` under `/deployment-requests/` is exempt without anyone deciding so, as is already true
  of `/setups/` and `/holds/`. The matrix test would still catch a new route (it counts fourteen and fails
  on a fifteenth), but only while its table is kept by hand. I would list the two exact patterns in the
  guard. Not blocking.

### Step 6. One gate removed at a time

Each break was one edit from a copy, the named tests run uncached, the file copied back and compared with
`cmp`. All 42 breaks of this report are in the table under "Part B, step 9"; the gates are G1 to G9:
the holder check on submit (G1), the tester check in testing (G2), the mode check on a request route (G3a
the form, G3b read and cancel, G3c in `Available`, G3d the integration read, G3e the integration status),
the scope check on each integration route (G4a, G4b), the admin check on the request list (G5), the hiding
of a request from a non-holder (G6 on the request routes, G7 a refusal that differs from "missing", G8 and
G9 in `GET /setups`). **Every one went red by a named test.**

Two things the breaks showed:
- G5 (the list given to any role in the route table) is caught by the hand-written table of
  `TestDEP23_EveryNewRouteForEveryPrincipalInEveryMode`, not by `TestPermissions_EveryRouteEveryActor`,
  which takes its expectation from the route table. That is why the first exists.
- G8 alone (the `automation` object built for anyone's hold) leaks only `can_deploy` flags, not the
  request: the latest requests are read per user. It took G9 (both layers removed) to show someone else's
  request, and `TestDEP14_StatusIsShownToTheHolderAndToNoOtherUser` went red.

## Part B. Tasks 13, 14 and 12b

### Step 8. The named tests, and the existing test files

Every test the cards and amendments name for 12b, 13 and 14 exists, ran in each of the four full runs and
was not skipped (table above). New test files, untracked: `internal/api/deployment_access_test.go`,
`deployment_holds_test.go`, `deployment_list_test.go`, `internal/collector/deployment_test.go`,
`internal/holds/deployment_test.go`. Existing test files changed since `HEAD`, read line by line:

| File | What moved | Judgement |
| --- | --- | --- |
| `internal/api/router_test.go` | the route count, 74 to 75 | as allowed |
| `internal/api/permissions_test.go` | `listAutomationRequests` joined the three lists a new route joins | as allowed |
| `internal/api/contract_test.go` | `callBearer`'s address (12b); additions for the new list, a second setup and a confirmed request (14). 2 lines removed, both the old address | no assertion changed |
| `internal/deployform/validate_test.go` | the four `wantRefused` calls of `TestDEP4_ConditionOnItselfOrInALoopIsRefused` now also compare the whole message | stricter; `wantRefused` is still called for each |
| `internal/api/deployment_requests_test.go` | one test added (`TestDEP10_ABrowserThatLeavesIsNotLoggedAsAnError`); nothing removed | - |
| `internal/store/deployments_test.go` | two tests added; nothing removed | - |

No existing assertion was weakened. The upgrade test files (`upgrade_v190_compat_test.go`,
`internal/app/upgrade_v190_test.go`, `internal/store/migrate0012_test.go`, the v1.6.1 ones) and their
fixtures are unchanged since `HEAD`, and pass.

### Step 9 (and step 6, and the amendment). The deliberate breaks

42 breaks, one at a time. For each: the file copied first, one exact replacement (asserted to match once),
the tests run with `go test -count=1`, the file copied back, `cmp` equal. A break that did not build was
not counted (G3a's first try; redone). **All 42 went red by the test named here.** The record with every
red test is `breaks.jsonl`.

| Break | What was changed (one file unless said) | Red: the test I name, then how many others | Restored, `cmp` equal |
| --- | --- | --- | --- |
| G1 | the holder check on submit removed (anyone with the feature may ask for someone else's hold) (`internal/deployments/requests.go`) | `TestDEP6_OnlyTheHolderCanAsk`; and 1 more top-level tests (2 failing tests and subtests) | yes |
| G2 | the tester check in testing removed (testing behaves as on) (`internal/deployments/availability.go`) | `TestDEP27_NonTesterGetsExactlyWhatOffGives`; and 6 more top-level tests (18 failing tests and subtests) | yes |
| G3a | the mode check on GET /deployment-form removed (`internal/api/handlers_deployments.go`) | `TestDEP1_OffAfterInstallAndEveryRequestRouteAnswersNotConfigured`; and 4 more top-level tests (25 failing tests and subtests) | yes |
| G3b | the mode check on the read and the cancel of a request removed (readable) (`internal/deployments/requests.go`) | `TestDEP1_OffAfterInstallAndEveryRequestRouteAnswersNotConfigured`; and 6 more top-level tests (33 failing tests and subtests) | yes |
| G3c | the mode check in Available removed (off behaves as on) (`internal/deployments/availability.go`) | `TestDEP1_OffAfterInstallAndEveryRequestRouteAnswersNotConfigured`; and 3 more top-level tests (14 failing tests and subtests) | yes |
| G3d | the mode check on the integration read removed (off with nothing open answers 200) (`internal/deployments/status.go`) | `TestDEP1_OffAfterInstallAndEveryRequestRouteAnswersNotConfigured`; and 2 more top-level tests (4 failing tests and subtests) | yes |
| G3e | the mode check on the integration status route removed (`internal/api/handlers_integration.go`) | `TestDEP1_OffAfterInstallAndEveryRequestRouteAnswersNotConfigured`; and 2 more top-level tests (4 failing tests and subtests) | yes |
| G4a | the scope check on GET /integration/deployment-requests removed (`internal/auth/service.go`) | `TestDEP23_EachNewIntegrationRouteHasItsOwnScope`; and 7 more top-level tests (15 failing tests and subtests) | yes |
| G4b | the scope check on POST /integration/deployment-requests/{id}/status removed (`internal/auth/service.go`) | `TestDEP23_EachNewIntegrationRouteHasItsOwnScope`; and 7 more top-level tests (15 failing tests and subtests) | yes |
| G5 | the admin check on GET /admin/automation/requests removed (any role) (`internal/api/routes.go`) | `TestDEP23_EveryNewRouteForEveryPrincipalInEveryMode`; and 1 more top-level tests (17 failing tests and subtests) | yes |
| G6 | the hiding of a request from a non-holder removed (anyone with the feature reads any request) (`internal/deployments/requests.go`) | `TestDEP6_OnlyTheHolderAndAdminsSeeARequest`; and 4 more top-level tests (13 failing tests and subtests) | yes |
| G7 | a refusal that tells someone else's request from a missing one (403 not_holder against 404) (`internal/deployments/requests.go`) | `TestDEP6_OtherPeopleLearnNothingOfARequest`; and 4 more top-level tests (13 failing tests and subtests) | yes |
| G8 | the automation object shown on anyone's hold in GET /setups (`internal/api/handlers_user.go`) | `TestDEP7_HoldWithoutARequestIsUnchanged`; and 3 more top-level tests (4 failing tests and subtests) | yes |
| G9 | someone else's request shown in `GET /setups`: the row built for anyone's hold and the latest requests read for every user's holds (`internal/api/handlers_user.go`, `internal/store/deployments.go`) | `TestDEP14_StatusIsShownToTheHolderAndToNoOtherUser`; and 4 more top-level tests (5 failing tests and subtests) | yes |
| B1a | DEP-17: a hold with a request is charged at twice the weight (collector) (`internal/collector/collector.go`) | `TestDEP17_ARequestNeverChangesACharge`; and 1 more top-level tests (4 failing tests and subtests) | yes |
| B1b | DEP-17: a status of succeeded marks the hold deployed (the report route) (`internal/deployments/status.go`) | `TestDEP14_StatusIsShownToTheHolderAndToNoOtherUser` (1 failing tests and subtests) | yes |
| B1c | DEP-17: a status of succeeded on an undeploy with the option releases the hold at once (the report route) (`internal/deployments/status.go`) | `TestDEP14_SetupsCarryWhatEachRowNeeds` (2 failing tests and subtests) | yes |
| B2 | DEP-19: a failed undeploy with the option releases (`internal/store/deployments.go`) | `TestDEP19_AFailedUndeployNeverReleases`; and 1 more top-level tests (3 failing tests and subtests) | yes |
| B3 | DEP-19: the release happens while the setup is still reported (`internal/collector/collector.go`) | `TestDEP19_ReleaseWhenDeletedReleasesAtThePollThatNoLongerSeesTheSetup`; and 1 more top-level tests (5 failing tests and subtests) | yes |
| B4 | DEP-19: the prune drops the latest request of an active hold (`internal/store/deployments.go`) | `TestDEP19_PruneKeepsTheLatestRequestOfAnActiveHold`; and 1 more top-level tests (12 failing tests and subtests) | yes |
| B5a | DEP-20: a request survives a release by its holder or a forced one (`internal/holds/holds.go`) | `TestDEP20_ARequestEndsWithItsHold`; and 3 more top-level tests (20 failing tests and subtests) | yes |
| B5b | DEP-20: a request survives a release by a service account (`internal/holds/holds.go`) | `TestDEP20_ARequestEndsWithItsHold` (5 failing tests and subtests) | yes |
| B5c | DEP-20: a request survives a transfer (`internal/holds/transfer.go`) | `TestDEP20_ARequestEndsWithItsHold`; and 1 more top-level tests (9 failing tests and subtests) | yes |
| B5d | DEP-20: a request survives a pending release that completes (and a release when deleted) (`internal/collector/collector.go`) | `TestDEP20_ARequestEndsWithItsHold` (5 failing tests and subtests) | yes |
| B5e | DEP-20: a request that has not started survives the start of a pending release (`internal/holds/holds.go`) | `TestDEP20_ARequestEndsWithItsHold` (4 failing tests and subtests) | yes |
| B6a | DEP-20: cancelled is queued inside the transaction (sent though it rolls back), in internal/holds (`internal/holds/holds.go`) | `TestDEP20_ARequestEndsWithItsHold` (8 failing tests and subtests) | yes |
| B6b | DEP-20: cancelled is sent from inside the poll's transaction (sent though it rolls back) (`internal/collector/collector.go`) | `TestDEP20_ARequestEndsWithItsHold` (2 failing tests and subtests) | yes |
| B7 | DEP-14: a poll confirms a success without looking at the setup (`internal/collector/collector.go`) | `TestDEP14_TheFirstPollThatAgreesConfirmsASuccess`; and 2 more top-level tests (8 failing tests and subtests) | yes |
| B8a | DEP-14: the setter overwrites confirmed_at (its own guard removed) (`internal/store/deployments.go`) | `TestDEP14_ConfirmedAtIsSetOnceAndNeverCleared` (2 failing tests and subtests) | yes |
| B8b | DEP-14: a second poll overwrites confirmed_at (the query's guard and the setter's both removed) (`internal/store/deployments.go`) | `TestDEP14_ConfirmedAtIsSetOnceAndNeverCleared`; and 1 more top-level tests (6 failing tests and subtests) | yes |
| B8c | DEP-14: the query offers an already confirmed request again (only the query's guard removed) (`internal/store/deployments.go`) | `TestDEP14_ConfirmedAtIsSetOnceAndNeverCleared` (2 failing tests and subtests) | yes |
| B8d | DEP-14: a poll confirms a success reported while it was running (status_received_at < poll time removed) (`internal/store/deployments.go`) | `TestDEP14_TheFirstPollThatAgreesConfirmsASuccess`; and 1 more top-level tests (8 failing tests and subtests) | yes |
| B9 | DEP-7: a hold with no request gains the automation object for a user without the feature (`internal/deployments/access.go`) | `TestDEP7_HoldWithoutARequestIsUnchanged`; and 8 more top-level tests (12 failing tests and subtests) | yes |
| B10a | DEP-24: automation_available appears (false) on every hold of GET /me/holds, also while off (`internal/api/user_views.go`) | `TestDEP24_V190ResponsesAreUnchangedWhileOff`; and 7 more top-level tests (10 failing tests and subtests) | yes |
| B10b | DEP-24: automation appears (null) on every setup of GET /setups, also while off (`internal/api/handlers_user.go`) | `TestDEP24_V190ResponsesAreUnchangedWhileOff`; and 11 more top-level tests (15 failing tests and subtests) | yes |
| B10c | DEP-14/24: confirmed appears as false on every request of GET /setups (`internal/api/handlers_deployments.go`) | `TestDEP14_SetupsSayWhyARequestEndedAndWhetherItIsConfirmed`; and 2 more top-level tests (47 failing tests and subtests) | yes |
| B10d | end_note (the admin's reason) put into the row of GET /setups (`internal/api/handlers_deployments.go`) | `TestDEP14_SetupsSayWhyARequestEndedAndWhetherItIsConfirmed`; and 1 more top-level tests (8 failing tests and subtests) | yes |
| C1 | 12b: the self-condition check disabled alone (`internal/deployform/validate.go`) | `TestDEP4_ConditionOnItselfOrInALoopIsRefused` (1 failing tests and subtests) | yes |
| C2 | 12b: the loop check disabled alone (`internal/deployform/validate.go`) | `TestDEP4_ConditionOnItselfOrInALoopIsRefused`; and 1 more top-level tests (3 failing tests and subtests) | yes |
| C3a | 12b: a client that leaves is logged as an error again (`internal/api/helpers.go`) | `TestDEP10_ABrowserThatLeavesIsNotLoggedAsAnError` (1 failing tests and subtests) | yes |
| C3b | 12b: every internal error is logged at info as 'client went away' (`internal/api/helpers.go`) | `TestDEP10_ABrowserThatLeavesIsNotLoggedAsAnError` (1 failing tests and subtests) | yes |
| C3c | 12b: any failure is logged at info once the client has left (the error is not looked at) (`internal/api/helpers.go`) | `TestDEP10_ABrowserThatLeavesIsNotLoggedAsAnError` (1 failing tests and subtests) | yes |

What the brief asked for, by item: DEP-17 a request changes a charge (B1a; B1b and B1c for the status
route); DEP-19 a failed undeploy releases (B2), release while still reported (B3), the prune drops the
latest request of an active hold (B4); DEP-20 a request survives its hold's release (B5a to B5e, one per
path), `cancelled` sent though the transaction rolled back (B6a in `holds`, B6b in the collector); DEP-14
a poll that disagrees confirms (B7), a second poll overwrites `confirmed_at` (B8a to B8c), a report during
the poll is confirmed by it (B8d); DEP-7 a hold with no request gains a field (B9); DEP-24 a new field in
a v1.9.0 response while off (B10a, B10b; B10c for `confirmed`, B10d for `end_note` in the row). The
amendment's two (a poll that confirms without looking at the setup; the prune taking a hold's latest
request) are B7 and B4.

### Step 10. The row rule, R1 to R8, for real

All eight rows of design section H were produced on the scratch server and read through
`GET /api/v1/setups` as the holder (`rows.txt`):

| Row | Produced | `automation` as read |
| --- | --- | --- |
| R1 | no request; cancelled by the holder; cancelled `hold_releasing` on a hold pending release | `can_deploy` or `can_undeploy` by the deployed state; `end_reason` on the cancelled one |
| R2 | cancelled by an admin with a note | `end_reason: admin`; the holder reads `end_note` on the request route, not in the row |
| R3 | scheduled deploy; scheduled undeploy with the option | `can_change`, `can_cancel` true; `release_when_deleted` |
| R4 | due; and overdue, read ten minutes after `due_at` | due: nothing offered; overdue: `overdue: true`, `can_cancel: true`; the admin's list and the service's read say overdue too |
| R5 | in progress, also on a hold pending release | nothing offered |
| R6 | failed with a message | the message; `can_deploy` again |
| R7 | succeeded, not yet confirmed | neither `can_deploy` nor `can_undeploy` until a later poll; stays unconfirmed when that poll disagrees |
| R8 | succeeded and confirmed | `confirmed: true` |

Other users (otto, lead, ada) saw no `automation` on any of these held rows.

### Step 11. Task 12b (findings 4, 6 and 7 of verification 12)

- **Finding 4.** With the self-condition check alone disabled (C1) and with the loop check alone disabled
  (C2), `TestDEP4_ConditionOnItselfOrInALoopIsRefused` went red each time. Closed.
- **Finding 6.** `callBearer` now numbers paths with a counter kept per path (`c.addrs[path] = len(c.addrs) + 1`,
  set only when the path is new) and writes it as `10.0.x.y`. Two paths cannot share an address below 65536
  paths. No assertion changed (the two removed lines are the old address). **A permanent test is not
  needed:** if two paths ever shared an address the limiter would answer 429 where the contract test wants
  401 or 403, so the failure is loud, not a silent pass. Closed.
- **Finding 7.** By test: C3a (the old behaviour), C3b (everything logged as "client went away") and C3c
  (any failure logged at info once the client has left) each turned
  `TestDEP10_ABrowserThatLeavesIsNotLoggedAsAnError` red, so the test holds both halves: no error line for
  a client that leaves, and an error line for a real failure met after it left. Live: with my far end
  answering after two seconds, a raw socket sent a submit with a secret answer and closed after half a
  second. The request was stored (`due`), the log has `client went away` at info for that path and no
  `request failed`, and the secret is nowhere in the server log. A real store failure I produced only
  through the test, not live. Closed.
- **The `writeError` change against DEP-24.** It serves every route, so with the feature off a v1.9.0
  route whose client disconnects now logs `client went away` at info where v1.9.0 logged `request failed`
  at error. DEP-24 as worded: "No route, parameter or response field is removed or renamed" and "every
  page, route and event behaves as in the release before". A log line is none of these, and the response
  is unchanged. **Acceptable as it stands; do not narrow it.** Narrowing it to the new routes would keep a
  false error on the old ones and make two rules for one helper. The condition is tight (the error is
  `context.Canceled` and the request's own context has ended). It is a change an operator who alerts on
  error lines will notice, so it wants one line in the upgrade notes (task 22). The access-log line of
  such a request still says 500, which nobody received; the author left it and so would I. Finding 4.

### Step 12. Task 13's decisions

1. **A provider removed from the configuration: the next poll releases a hold whose undeploy with the
   option succeeded.** Tried: after the restart with no provider the first poll released that hold and
   confirmed its request, and completed two pending releases, as it does today. **Accepted.** DEP-19 says
   "no longer reported deployed"; with no provider nothing is reported, and Hourglass already treats a
   pending release that way. It needs a restart with a changed configuration, which is an admin's act.
   One sentence in `docs/deploying.md` (task 22).
   **A provider that is briefly unreachable cannot release a hold.** Tried twice: a report older than
   `max_age` made the poll fail (`poll.failed` was sent), the hold stayed, the request stayed unconfirmed,
   and the row offered nothing because the deployed state was not known. The release came only at the
   first good poll that no longer saw the setup. The test's "a failed poll sees nothing" case holds it.
2. **A success reported while a poll is running can release in that poll, and is not confirmed by it.**
   **Accepted.** Undeploy is offered only for a setup the last poll saw; if this poll's snapshot no longer
   has it and the service has said it is done, both halves of DEP-19 hold when the poll writes. The cost is
   finding 8. Break B8d shows the confirmation rule itself is held by tests.
3. An event that cannot be built is logged at error and left out; the change of the hold stands.
   **Accepted:** the other choice is to refuse a release because a stored request is unreadable.
4. At the start of a pending release `hold.releasing` comes before the request's `cancelled`. Seen live
   and pinned by the test. **Accepted:** the design asks only for "before any `hold.released` of the same
   change". The integration guide should say so (task 21).
5. The event-building lines stand twice. **Accepted;** a cleanup for later.

**No path that ends a hold leaves an open request.** The four writers of a hold's end (`Release` with and
without force, `ReleaseByService`, the transfer accept, the collector's `completeRelease` for a pending
release and for a release when deleted) each call the one store function; breaks B5a to B5d removed the
call from each in turn and `TestDEP20_ARequestEndsWithItsHold` went red each time, and B5e did the same for
the start of a pending release. Live, with the events read at my far end: the holder's release with a
scheduled request, a forced release with one in progress, a transfer accepted with one scheduled and one
in progress, a service account's release with one due, a pending release completing with one in progress.
Each time the request ended with the right reason, `deployment_request.cancelled` came before the hold's
own end, and a later report from the service got `409 request_ended`. At the end the scratch database had
36 requests and 12 ended holds, and **no open request of an ended hold**.

### Step 13. Task 14's decisions

1. **"The last result" hidden by a change.** Reproduced; the requirement is not met in that case. Finding 1.
2. **Change is not offered when the server would refuse it.** Tried both ways (`rows.txt`, "Item 13(b)"):
   a scheduled deploy of a setup then deployed by hand: `can_change` false, and the change sent all the
   same got `409 conflict` "lab-08 is already deployed."; a scheduled undeploy of a setup then removed by
   hand: false, and 409 "lab-08 is not deployed."; a provider that cannot be read: false, and 409 "It is
   not known yet"; in each case Cancel stayed. Whenever `can_change` was true the change was accepted
   (201). **Accepted.**
3. **`form_revision` is absent when the feature is not available.** Seen for a tester removed while a
   request was open and for a holder after the setting moved to off. **Accepted;** the design should say it
   (finding 7b).
4. **Someone who became manager-only while holding a setup.** I could not make this happen: the role
   change is refused with `409 has_active_hold` ("release it first or keep Developer or Admin"), and I
   found no other writer of roles for an existing user. The rule is sound; the case has no test and, as
   far as I can see, no way to arise.
5. One schema with optional members, and 6, the order of the list: **accepted**.

### The amendment for task 15

- With the setting off, after an admin had cancelled one request with a note and the holder another: 232
  reads of v1.9.0 GET routes by 11 principals, and the integration state, **none with
  `automation_available`, `end_reason`, `confirmed` or any other new member**. Breaks B10a and B10b show
  `TestDEP24_V190ResponsesAreUnchangedWhileOff` holds this.
- **Another user cannot read `end_note`.** Only admins and the request's holder (on the request route,
  while the feature is available to them) read it; it is never in a `/setups` row (B10d red). While off the
  holder gets 409; the note is in the admin's audit log.
- A poll that confirms without looking at the setup (B7) and a prune that takes a hold's latest request
  (B4): a named test went red each time.

## Where the design and the requirements disagree, or the design with itself

- DEP-16 "the last result for each setup" against "the last ended request per setup" (finding 1).
- DEP-14 "Other users see nothing of the request" against the deployed check being the setup's, not the
  hold's (finding 2).
- DEP-1 "no user sees ... a request's status" while off, against DEP-14 and DEP-18 "the holder sees the
  reason" (finding 6).
- DEP-7 "every page, route and event" against D3's members for an available user's hold with no request
  (finding 7a).
- Silent: `form_revision` when not available; a removed provider (findings 7b, 7c).
- No disagreement found on: who the feature is available to (D1), the refusals of D2, the table of A7,
  the confirmation rule of A5, the prune rule of section E.

## What I could not verify

- Any page: the UI tasks have not run. The sentence in the transfer dialog (DEP-20) and the Release
  question (DEP-19) are theirs.
- A real store failure after the client left, live (by test only). A real browser leaving (I used a raw
  socket).
- The 90-day prune live (by test and break B4 only).
- Task 14's decision 4, which I could not reach.
- The browser e2e suite: `./ci.sh` does not run it and neither did I.
- Whether Bazel's cached `./ci.sh` result matches an uncached one, beyond the Go and UI runs I made.

## Confidence and gaps

- **High** for the permissions: three independent lines agree (the 840-case test and its neighbours, 2804
  calls against a real server, and 13 removed gates each caught by a named test). The refusal for someone
  else's request was byte-equal to the one for a missing request in every shape I tried.
- **High** for DEP-19, DEP-20 and DEP-14's confirmation: tests, breaks on every path, and the same paths
  live with the events read at the far end.
- **Medium** for DEP-17 through the status route: held, but under other names (finding 5).
- The scratch server ran in real time with one poll per restart; I did not run it for hours, and timing
  races were exercised by the tests (and once under the race detector), not live.
- One mistake of mine during the attack: a first try at the failed poll did not wait for the report to go
  stale, the poll succeeded, and my probe created a real request on lab-12. I reran it correctly; the
  stray request served the overdue check.
- I expected `forbidden` where a user with no role gets `no_role` on 24 rows; the table marks them.

## Housekeeping

- No git writes. `git status --porcelain` outside `.orchestrator/` at the end equals the start (30
  lines); the diff of tracked files against `HEAD` has the same SHA-256 before the first break and after
  the last, the six untracked product files have the same bytes, and every file I had copied compares equal
  with `cmp`. Inside `.orchestrator/` one entry appeared that is not mine: `tasks/18-whole-path-go/`.
- I started one server (127.0.0.1:18580) and one far end (127.0.0.1:18581) and stopped both by pid. The
  listeners on 8080 and 8081 were there before and are there now.
- Files of this task: `RESULT.md`, `PROGRESS.md`, `matrix.tsv` (the step-2 table), `crossings.txt`,
  `rows.txt`, `breaks.jsonl`, `git_status_start.txt`. Scripts, logs and the scratch database are under
  `/private/tmp/claude-501/s/289471984867/scratchpad/t15/`.
