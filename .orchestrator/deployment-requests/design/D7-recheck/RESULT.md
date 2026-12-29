# D7 result: re-check of the revised design, first check of the plan

**Verdict: approve with required changes.** No blockers. B1 and B2 are resolved and B3 is resolved apart from one
gap (R1). The revision left some contradictions, and the plan has two tasks that cannot pass as written (P1, P2).
All fixes are small text edits. Nothing was built or run; code claims are from reading.

`Design` is `docs/design/deployment-requests.md`; `Plan` is `.orchestrator/deployment-requests/PLAN.md`.

## The D5 findings

| Id | State | Where, and what remains |
| --- | --- | --- |
| B1 | resolved | A4, C1: a change is a new id with `replaces`. A2 still refuses it if read literally (R2) |
| B2 | resolved | C1, E: committed `AUTOINCREMENT` row per attempt |
| B3 | partly | C1: 2-minute rule; shutdown cancels the call. The 404 rule reopens the race (R1) |
| S1 | partly | Compatibility lists the tests but misses one file (R3); the DEP-30 test row still says "unchanged" |
| S2 | resolved | Documentation deliverables 1; the testing period is an open point |
| S3 | resolved | C1, F |
| S4 | resolved | D2, D3 |
| S5 | resolved | D1 |
| S6 | resolved | D3: flag on each free setup |
| S7 | resolved | A2, H |
| S8 | resolved | A6, open points, "Found in the requirements" |
| S9 | partly | A6 is sound; "Changes by area" still gives the release to `internal/deployments` (R6), and `completeRelease` needs a change (R5) |
| S10 | resolved | A7, D3 (`open_request`), H |
| S11 | resolved | C2. H keeps a warning for a case that can no longer occur (R7) |
| S12 | partly | Ordering is right, but `cancelled` can now be sent for a change that rolls back (R4) |
| S13 | resolved | A7, open points, D130 |
| S14 | resolved | A2, A4, H. Undeploy is unclear (R10) |
| S15 | resolved | A7, Changes by area: `internal/deployform` is a leaf |
| M1 to M9 | resolved | A2; Tests (DEP-7); "Found" (M3, M4); A5 (M5, M6); C1; E; Release |

### The B1 to B3 cases, walked again

| Case | Outcome |
| --- | --- |
| Change accepted by the service, not stored | Sound: old request stands with its secrets; the new id is told `not_stored`, or dropped after 2 minutes |
| Change racing the due time | Sound: the storing transaction needs the old one `scheduled`; the old one runs |
| Two changes at once | Sound: the second finds the old one cancelled, and the unique index backs it up |
| Submit times out after the service accepted | Sound: nothing stored; the id is never reused; dropped after 2 minutes |
| Restart during a submit | Sound if the call's context derives from the signal context, which ends before the 10 s shutdown (`internal/app/app.go`, `Run`) |
| Service polls between "accepted" and the commit | Read: sound. Status report: R1 |

## Findings on the design

### Should fix

**R1. A 404 on the first `in_progress` report can drop a good request (C1).** C1 says "a 404 means Hourglass does not
have it". For a request for now, the service accepts and starts at once, so its report can arrive before Hourglass
commits. No `due` event follows a request for now, so a service that gives up on the 404 never starts it, and the
request goes overdue. *Change:* in C1, C3 and documentation item 1, say that a 404 within 2 minutes of accepting means
"not yet: retry". Add this case to `TestDEP22_`.

**R2. A2 refuses every change (A2, A4).** A2 requires "the hold has no open request", and A4 sends a change through
"every check of A2". The request being replaced is open. No refusal is given for a `replaces` that is not scheduled or
belongs to another hold. *Change:* in A2, except the request named by `replaces`; add a row for a `replaces` that is
not this hold's scheduled request, with its code.

**R3. The list of tests to amend is incomplete (Compatibility, Tests, D127).** `internal/app/upgrade_v110_test.go:325`
requires exactly four added migrations and `:236` the exact list of new tables. Both fail with `0012`. The design says
"no other existing assertion changes", so a task agent would stop here. The DEP-30 row also says the `TestUPG4_` and
`v1.1.0` tests pass "unchanged". *Change:* add the file to Compatibility, D127 ("six") and the plan's note; in the
DEP-30 row say "unchanged apart from the counts listed under Compatibility".

**R4. `cancelled` queued inside the transaction can report a cancel that never happened (A4, A7, C2, D130, D133).**
`Emit` cannot be undone. In the poll, `writeOrphans` and `FinishCollectorRun` run after `completeRelease` in the same
transaction (`internal/collector/collector.go`, `poll`); if either fails, the poll rolls back but the service has been
told to drop a live request and its secrets. That breaks C1's "it never sends one for a request that stands".
Today's code queues `hold.releasing` inside and `hold.released` only after the commit, for ordering
(`internal/holds/holds.go`, comment on `requestRelease`). *Change:* queue `due` inside its transaction and `cancelled`
after the commit. Order still holds, because write transactions are serialized: a cancel that follows `due` commits
later, and a cancel that commits first leaves nothing to make due. A false `due` is harmless; the loop repeats it. In
the collector, add `cancelled` to `res.events` before `hold.released`.

**R5. A6 says "its own `completeRelease`", which does nothing for these holds, and does not say when the store is asked.**
The function returns early when `ReleaseRequestedAt` is null. If the "one query per poll" runs with the poll's first
reads, the provider, pressure and policy calls (up to 30 s each) come between it and the write, so a later request that
withdraws the instruction is missed. *Change:* say `completeRelease` gains a second condition, and that the query runs
inside the poll's write transaction, on the hold's current id.

**R6. "Changes by area" contradicts A6.** The `internal/deployments` row still lists "the release of A6"; A6 and the
`internal/holds`, `internal/collector` row give it to the collector. *Change:* delete it from the first row.

### Minor

- **R7.** H, Admin: the checklist warning "when the receiver's hook would not deliver the two events" is a leftover; C2
  makes a receiver always get both. Delete it.
- **R8.** H against A2, D3 and A6: once a later poll still reports the setup, `can_undeploy` is true, but H's row
  "Undeploy with the release option succeeded, setup still reported" has no Undeploy button. Without it the holder
  cannot use A6's withdrawal by a later request. Add Undeploy, or make `can_undeploy` false and say so.
- **R9.** Tests, DEP-26 names "plan task 24"; the plan ends at 23.
- **R10.** A2 checks `form_revision` for both actions, but an undeploy has no form. Say it applies to deploy only.
- **R11.** A7 also cancels when a pending release *starts*. `TestDEP20_ARequestEndsWithItsHold` covers only "the five
  ways a hold ends or moves". Add that case: scheduled and due cancelled, in-progress left.
- **R12.** E prunes id rows after 90 days, while a request may be scheduled further ahead (owner decision 9). Say
  `deployment_requests.id` has no foreign key to the id table, or keep ids still in use.

## The poll-driven release against the collector as it is

| Case | Result |
| --- | --- |
| Holder has lost their role | Works: `poll` takes every active hold and `completeRelease` tests no role |
| Disabled setup | Works: `ListSetups(ctx, false)` includes disabled setups |
| Before the first successful poll | Works: the release happens inside a successful poll; a failed one writes nothing |
| Holder releases by hand first | Works: a released hold is read again and skipped; a pending one completes as today |
| Transfer offered or accepted meanwhile | Works: `ReleaseHold` clears an offer; the new hold id has no request, so it is kept |
| As written | Needs R5 |

## Plan checks (item 4 of the brief)

| Check | Result |
| --- | --- |
| DEP-1 to DEP-30 each closed by a task | Yes |
| Every Go test of the Tests table in a card | Yes. UI tests are not named in cards 16 and 17 (P5) |
| Cards name only the design's tests | No: `TestDEP1_ModeChangeIsAudited` and `TestDEP1_ModeIsOffWithNoRow` are not in the design (P5) |
| Route counts | Add up: 2, 1, 4, 4, 2, 1 make 14; 61 to 75; `router_test.go:56` has 61 |
| Fixture first, no schema change before it | Yes (04 depends on 01) |
| Verification after migration, secrets, permissions, end-to-end | Yes: 06, 12, 15, 20 |
| UX pass before the UI | Yes: 02, 03, 02b and a checkpoint before 16 |
| Ends with documentation | Yes: 21, 22, then its check 23 |
| Parallel tasks write different paths | Yes by path, but they share one working tree (P4) |
| Each task finishable and verifiable alone | Not 04 (P1) or 10 (P2); 13 needs a wider scope (P3); 17 is very large (P6) |

### Should fix

**P1. Task 04 cannot meet its "Done when".** It adds `0012` and must pass `./ci.sh`, but the fixed numbers in
`internal/app/upgrade_v161_test.go` are reserved for 05 "and by no other" (Notes, card 05). Those tests, and the one in
R3, fail as soon as `0012` exists. *Change:* move these amendments to 04 and add the two test files to its Writes.

**P2. Task 10 needs an event type that task 11 creates.** Card 10 queues `deployment_request.cancelled` and adds
`TestDEP12_CancelTellsTheService`; card 11 adds both types to `EventTypes()`, and `pkg/hourglass` is not in 10's
Writes. *Change:* move the two types, their test table and the payload builder to 10 (or 08), with the paths.

**P3. Task 13's tests fall outside its Writes and partly before their subject.** The design puts `TestDEP7_` and some
`TestDEP19_` tests in `internal/api`, which 13 does not list. `TestDEP7_` also excludes the `automation` object, which
14 adds. *Change:* add `internal/api` tests to 13, and move `TestDEP7_HoldWithoutARequestIsUnchanged` to 14.

### Minor

- **P4.** 18 runs beside 16 and 17 in one working tree, and `./ci.sh` covers the UI, so 18 can fail on a half-written
  page. Give 18 its own worktree or run it before 16. Likewise, brief 01's "`git status` shows only the new directory
  and the one `BUILD.bazel` edit" cannot hold: the tree is already dirty and 02 writes beside it. Limit it to paths
  outside `.orchestrator/` and `docs/`.
- **P5.** List the UI test names in cards 16 and 17; add the two extra `TestDEP1_` names to the design's table.
- **P6.** 17 closes twelve ids across two pages and four dialogs in one sonnet task. Consider splitting it: Deploy,
  Acquire and the row; then details, Undeploy and Transfer.

## Decisions D124 to D136

They agree with the design, with these exceptions:
- D127 says "six existing tests"; at least one more file is affected (R3).
- D130 and D133 state the in-transaction queuing of `cancelled` (R4).
- D133 gives the 2-minute rule for the read but not for a 404 (R1).

## Names

- No customer, product, setup or attribute name that I could recognise. I was given no list to search against.
- **N1 (should fix).** The sample screens' name for the service, which the requirements (assumption 8) say names one
  customer's thing, is still quoted in full in `design/D1-screens/RESULT.md` (screens 6 and 13, lines 36-37 and 61-62) and in
  `docs/design/deployment-requests-requirements.md:339`. That D1 file says it was replaced throughout. Part of the name
  is quoted in the design's Departures (screens 10, 11), D135(f), and D1 (screen 10). *Change:* reword these
  before any commit. The requirements file is the owner's, so ask. The public documents also link to the canvas that
  uses the name; ask the owner whether that link should stay.
- The plan keeps the sample form out of the three core directories (card 07 rule, `tasks/CONTRACT.md`, card 20 search).

## Files changed, commands, confidence and gaps

Changed: `PROGRESS.md` and `RESULT.md` in this folder. Commands: read-only shell (`sed`, `grep`, `git status`,
`git ls-files`, a name comparison); all exited normally apart from a few searches I rewrote. No builds, tests or commits.

- R3 and P1 are certain for the cited lines. I did not search every test for other fixed counts.
- R1 and R4 are inferred from the order of operations, not reproduced.
- Not opened: the canvas itself. "Departures" was compared only with part of the D1 inventory (screens 1 to 12).
- `openapi.yaml`, the e2e harness and most UI code were taken from the D2 to D4 maps as the design cites them.
