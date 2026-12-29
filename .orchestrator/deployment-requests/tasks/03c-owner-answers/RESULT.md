# 03c The owner's nine answers in the requirements and the design: result

Status: **done**. All nine answers are carried and none needs a change to migration `0012`. Three edges and one gap need
the orchestrator (below). Nothing outside this folder was edited.

## Answer by answer
Requirement lines are those of `requirements.new.md`; each requirement change also has a "Revisions" row (378 to 380).

| Answer | Requirement lines | Design sections changed |
| --- | --- | --- |
| 1 Setups row | none | Owner decisions; H; Departures; Tests (DEP-14) |
| 2 Release asks first | DEP-19 (243) | Owner decisions; A6; D3; H; Changes by area; Tests (DEP-19) |
| 3 My usage badge | none (DEP-7 kept) | Owner decisions; D3; H; Compatibility; Changes by area; Tests (DEP-7); Open points |
| 4 Admin's reason | none | Owner decisions; A4; G; H; Compatibility; Tests (DEP-12) |
| 5 Secret never required | none (DEP-5's blank rule kept) | Owner decisions; B1; B2; H; Tests (DEP-5) |
| 6 Nothing after a confirmed success | DEP-14 (206) | Owner decisions; H; Tests (DEP-14) |
| 7 "Show" button | DEP-5 (129) | Owner decisions; F; H; Departures; Tests (DEP-5) |
| 8 Fields and revision check | none | Owner decisions; B1; C1; D1; D3; E; G; H; Compatibility; Tests (DEP-2, 12, 16, 27, 28, 29) |
| 9 Prune | none | Owner decisions; A6; A7; E; Changes by area; Tests (DEP-19); Documentation deliverables; Open points |

Three requirement ids changed. 19 design sections changed, counting each subsection such as B1 once. Line 355 of the
requirements copy gained one sentence that points to the three new rows.

## "Optional and absent while off", field by field
- **True for both fields added to a `v1.9.0` route.** `automation_available` in `/me/holds` is sent only when the feature is
  available to the caller. `end_reason` in `/setups` is only on a cancelled request, and while the feature is unavailable
  only an open request is sent.
- **Not literally true for the new routes.** Admin routes answer in every mode (DEP-1), so their fields are present while
  off. The read of one request answers while off for a request that is still open. Neither route is in `v1.9.0`, so no
  recorded response changes. The design's Compatibility section has the table.
- As designed before: `automation` and `open_request` stay for a request still open after the setting moves back.

## Decisions for the orchestrator
1. **An edge of answer 6 that the schema cannot settle.** Nothing stored says that a success was once confirmed. If a deploy
   was confirmed and the setup is later undeployed by hand, the response looks the same as for a success that was never
   confirmed. The design shows the status line again in that case, because hiding it would also hide a deploy that automation
   called successful and that never appeared. The new DEP-14 text, read strictly, wants nothing there. Accept it, or ask the owner.
2. **`UX.md` 2.2 differs from the design copy in three rows**, for the designer to align:
   - R12 shows only "Releases when the setup is gone". That success is not confirmed yet, so DEP-14 asks for the phase, the
     message and the time too.
   - No row covers a success that a later poll contradicts (a deploy that succeeded, setup not reported).
   - R6 applies when "neither action is allowed". That is also so on a hold that is pending release, so a confirmed success would
     come back there as "Deployed by automation". The design uses the deployed state for that case.
3. **Answer 4 has a limit from DEP-1.** When an admin ends a request while the feature is not available to its holder, the
   holder sees neither the cancellation nor the reason: ended requests are not readable then. I did not bend DEP-1.
4. **Readings to confirm**, the same as 02c took: an overdue deploy counts as "starting", so Release asks; answer 6 covers an
   undeploy too, since DEP-18 applies DEP-14's rules to it.
5. **The Release question goes by what the page last loaded**, up to about 60 seconds old. The API does not check it.
6. **Choices where the answers were silent:** the name `automation_available`; `revision` is required in a form save, 0 for the
   first; the refusal reuses `form_changed`; `HTTPStatus` on `ReceiverError` and `http_status` in the test result.
7. **Not changed, because no answer covers it:**
   - The design's Compatibility list still misses `internal/store/migrate0009_test.go` (D139 records it).
   - DEP-2 lets an admin set "whether it is required" on any field; answer 5 makes a secret the exception, stated in the design only.
   - The release option in the admin request list and `field: "email"` were "could do without", so they are not in the design.
8. `UX.md` 9.3 says results are kept 90 days. With answer 9 the latest request of an active hold is kept longer.

## Files written
In `.orchestrator/deployment-requests/tasks/03c-owner-answers/`: `requirements.new.md`, `design.new.md`, `decisions-rows.md`
(D138 to D140), `PLAN-amendments.md`, `PROGRESS.md`, `RESULT.md`. The route count per task does not change.

## Evidence and commands
- Prune as built removes any ended request: `internal/store/deployments.go:546`. The release after an undeploy reads the
  latest request of an active hold: `internal/store/deployments.go:438`.
- Form saves already advance `revision` (`internal/store/deployments.go:74`), so the check needs no schema change.
- `diff` of each copy against its original, read hunk by hunk; a script found no broken internal link in the design copy.
  No build, test, server or git write.

## Confidence and gaps
- Task 04's `TestDeploymentCallsAndPrune` appears to pass unedited after the prune changes, from reading it; not run.
- The new test names are proposals; no test exists yet.
- No column width has been checked in a browser (answer 1); card 17 does that first.
