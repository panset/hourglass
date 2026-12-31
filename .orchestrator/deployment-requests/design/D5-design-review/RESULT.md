# D5 result: independent review of `docs/design/deployment-requests.md`

**Verdict: approve with required changes.** The structure is right: a direct receiver call outside the
dispatcher, one additive migration, the read as authority. Three blockers concern the submit protocol and
one false claim about existing tests. All can be fixed in the text without a new architecture.

"Design:N" is a line of the design. Test and code claims are from reading; nothing was run.

## Blockers

**B1. A change can leave the service and Hourglass with different requests (A4, C1).**
C1 says a change "replaces what the service kept" (Design:234). A4 says a refused or undeliverable change leaves
the stored request untouched (Design:103). If the service accepts revision 2 but the reply is lost or takes over
30 s, Hourglass keeps revision 1 while the service has discarded revision 1's answers and secrets. The stated
rule ("real once the read lists it", Design:253) does not help, because the read does list id 41.
The same happens when:
- the request becomes `due` during the up-to-30 s call. "The hold checks run again" (Design:92) does not include
  "still `scheduled`, same revision";
- two changes run at once and both send the next revision;
- the post-accept check fails: queuing `deployment_request.cancelled` for that id (Design:253) would tell the
  service to drop a request that is still live.

Change: (a) the service keeps every accepted revision until the read shows which one is current, and acts only on
that one; (b) the storing transaction requires phase `scheduled` and the expected revision; (c) a failed change
never sends `cancelled` for the id; (d) say what the holder sees, and add a test for each case.

**B2. The request id is sent before any row exists, and the design does not say where it comes from (C1, E).**
The call carries `request.id: 41` (Design:222), nothing is stored on refusal or non-delivery (Design:250-251), and
the receiver call is outside a transaction. Ids in this store come from `INTEGER PRIMARY KEY AUTOINCREMENT`, that
is, from the insert (`internal/store/migrations/0001_init.sql:7`). An implementer who guesses "highest id + 1"
gives two concurrent submits one id, and reuses the id of a refused or timed-out submit whose secrets the service
may still hold.
Change: state an allocation that never reuses an id, for example a counter row advanced and committed before the
call, or a random id. Test two submits at once, and a submit after a timed-out one.

**B3. "Missing from the read means drop it" can drop a good request (C1, C3).**
Between the service's "accepted" and Hourglass's commit, a service that polls the read does not see the request.
By Design:253 and Design:293 it drops the request and its secrets; Hourglass then stores it. The opposite gap is
also wider than stated: shutdown allows 10 s in total and then closes the store (`internal/app/app.go:42`,
`:320-345`), while the call may take 30 s on a context that is not cancelled (Design:212). An ordinary restart
during a submit can therefore lose the row.
Change: give the service a grace period (for example, drop only if still missing 2 minutes after accepting). Say
what shutdown does with a call in flight, and where the due loop stops relative to the dispatcher and the store.

## Should fix

**S1. Existing upgrade tests will not pass unchanged (Compatibility Design:462, Tests Design:536).**
`internal/app/upgrade_v161_test.go:135` requires schema version `11`; `:139` and `:285` require exactly three added
migrations; `:306` requires the new tables to be exactly those of `0009`. Migration `0012` breaks all of them.
Also fixed today and not mentioned: the event table in `pkg/hourglass/hourglass_test.go:224-246`, the column and
table list in `internal/store/store_test.go:123-186`, and "5 scopes" in
`ui/src/pages/admin-service-accounts/admin-service-accounts.test.tsx:73,266`.
Change: list the tests to amend and why each amendment is safe. "Unchanged" holds, at most, for recorded responses.

**S2. The current guide tells a service to deploy every hold (DEP-1, DEP-12, DEP-19, docs item 1).**
`docs/integrating.md` says to start deploying on `hold.acquired`, and its Reconcile table says "Held, not deployed:
Deploy it". A service that adds this feature and keeps those rules deploys before the form is filled in, deploys
after a cancel, and redeploys after an undeploy that keeps the hold. The documentation list (Design:545) omits this.
Change: require the guide to replace both rules for a service that carries out requests, and to say what the service
does for users who do not have the feature during `testing`.

**S3. A redaction gap lets part or all of a secret through (F, C1).**
The receiver's error is made inside `hooks/webhook`, but redaction is placed in `internal/deployments`
(Design:381, 482). Two failures:
- an excerpt cut to 200 bytes in the hook first can hold part of a secret, which no longer matches. The hook
  already guards its own signing secret against this (`hooks/webhook/webhook.go:148-160`);
- a non-2xx body that echoes the request holds the JSON-escaped form. Go encodes `&`, `<` and `>` as `\u0026` and
  so on, so a secret `a&b` does not match.

Change: never use a non-2xx or invalid body at all; report the status code only. Redact decoded `message` and
`fields` before any cut. Test a secret containing `&` and `"`, and one straddling the cut.

**S4. Ended requests while the feature is off: D2 and D3 disagree (DEP-1).**
D2 shows `automation` on `/setups` only for an **open** request (Design:328). D3 shows it when "that hold has a
request", open or ended (Design:338, 350). Under D3, a user sees a finished request's status while the setting is off,
which DEP-1 forbids.
Change: use D2's rule in both places, and say that `can_change` is false when the feature is unavailable.

**S5. "Available to a user" includes people who cannot hold a setup (D1, D3).**
The definition (Design:317) has no role test, so with the setting on, a manager-only user and the local admin get
`automation_available: true` and the form. DEP-1 wants actions only where they apply.
Change: require an active SSO user who can acquire, reusing `holds.AcquireRoleBlock` (`internal/holds/holds.go:291`).
This also covers a tester whose role is later removed.

**S6. `automation_available` is per list, not per setup (D3, DEP-1, DEP-8).**
A free setup can still be reported deployed (an orphan), and before the first good poll A2 refuses every deploy.
"Acquire and deploy" would then acquire, start charging, and always be refused.
Change: put the flag on each free setup, computed with A2's deployed check.

**S7. After "succeeded", the wrong action is offered until the next poll (A2, H).**
`can_deploy` follows the latest poll. The default interval is 5 minutes, so a setup just deployed shows "Acquired"
with Deploy, and one just undeployed shows Deployed with Undeploy. A second deploy of a finished setup is one click.
Change: offer neither until a successful poll later than the success, and add that row state to H.

**S8. DEP-19's trigger is changed without saying so (A6).**
The criterion is "when the setup is no longer reported deployed, the hold is released with no further action". A6
releases only after a `succeeded` status (Design:122). If the service tears the setup down and dies before
reporting, the hold is never released.
Change: have the poll that stops seeing the setup complete it too, or record the reading under "Found in the
requirements" and in the open points.

**S9. A6 needs a release path that does not exist.**
"In the same transaction … files the release the Release button files" cannot call `holds.Service.Release`: it reads
through the store and opens its own transaction (`internal/holds/holds.go:333-420`), and it refuses a user with no
role. Also silent: before the first good poll after a restart, today's code releases at once even if the setup is
still up (the `pv.OK()` test in `Release`).
Change: name a new `internal/holds` function that takes a `*store.Tx` and returns the events to queue. State the
no-poll case and the no-role case. Mark the request `succeeded` before the release, so A7 does not cancel it.

**S10. The transfer warning is missing on My usage (DEP-20, A7, H).**
`TransferDialog` also opens from My usage with a hold and no setup (`ui/src/pages/usage/index.tsx:305`). The design
puts the request only on `/setups` (Design:138, 350) and leaves My usage unchanged (Design:431), so that dialog cannot
warn. The text also covers only a *scheduled* deployment, while A7 cancels due and in-progress ones too.
Change: carry an open-request marker on the caller's own holds in `/me/holds`, shown only when present, and word the
sentence for every phase and for undeploy.

**S11. The receiver may never be told of `due` or `cancelled` (C2, DEP-12, DEP-13).**
The hook drops events not in `types` (`hooks/webhook/webhook.go:128`), and the guide's sample config lists explicit
types. Setting `deployment_requests: true` alone therefore gives submits but neither event.
Change: have the receiver always accept these two types, or warn at start and in the DEP-29 checklist.

**S12. Event order and starting safely (A3, C2, DEP-20).**
If events are queued after the commit, a cancel or release that commits just after the due loop can queue
`cancelled` before `due`, and the service then starts a cancelled request. `requestRelease` queues inside the
transaction for this reason (comment above it in `internal/holds/holds.go`).
Change: queue both inside the transaction. Have the guide say: report `in_progress` first, and start only if that is
accepted.

**S13. Ending a running request with its hold is not marked as a decision (A7).**
Owner decision 4 says a running request cannot be cancelled, and DEP-20 speaks only of scheduled ones. A7 marks
in-progress requests `cancelled` on release and transfer, so the next holder can be offered Deploy while the service
is still working on that setup. A deploy that is `due` when a release becomes pending is also "left to run" and may
start after the holder asked to leave.
Change: mark it REVIEW, list it in the open points, say what the service must do, and cancel a not-yet-started
deploy when a release becomes pending.

**S14. Changing a request after the form was edited is not covered (A4, B3, DEP-2).**
The design does not say whether a change is checked against the snapshot or the current form, or how old answers
map to removed or retyped fields. A dialog left open across a form edit can also get an error for a field it does not
show.
Change: say "the current form"; prefill only answers that still fit; send a form revision with each submit and answer
a mismatch with its own message.

**S15. The cancel event's payload needs a home outside `internal/deployments` (A7, Changes by area).**
`internal/holds` and `internal/collector` must build `data.request`, and `internal/deployments` will need
`internal/holds` for A6, so a builder in `internal/deployments` makes an import cycle.
Change: put the builder in a leaf package and name it. The store function itself is fine.

## Minor

- **M1.** A2's order makes `hold_ended` nearly unreachable: an ended hold on a free setup answers `setup_not_held`,
  and on a re-acquired one `not_holder`. Check `hold_id` first if DEP-6's "says which" should cover it.
- **M2.** `TestDEP7_` expects "the same responses" with the setting off and on (Design:513), but D3 adds `automation`
  to the caller's hold when on. Exclude that field or compare for a user without the feature.
- **M3.** D2 answers 200 to an admin's read, and `/admin/automation/requests` works, while off. DEP-1 says every read
  answers 409. The "Found" table mentions only "admin setup routes"; name these two.
- **M4.** `due` and `cancelled` events still go out while off if requests are open. DEP-1 says no new event; add it to
  the table.
- **M5.** With the setting off, a retried report for the last request answers `not_configured`, not `request_ended`.
  Say so, and that `request_ended` after a retried `succeeded` counts as success.
- **M6.** `observed_at`: state the default, equal times, and the 2-minute future limit the other reports use
  (`internal/reported/reported.go:100-112`). Without the limit, one future time blocks later reports.
- **M7.** "You can deploy lab-03 yourself" (Design:251) is wrong for an undeploy and for a test request.
- **M8.** DEP-29's last test and tester counts come from tables pruned at 90 days; say so on the page.
- **M9.** The model document has a Release section; this one has none (branch, version, gates, owner's go-ahead).

## Per-criterion check

Criteria are numbered in the order of each id's list.

| Id | Result | Comment |
| --- | --- | --- |
| DEP-3, 4, 11, 15, 21, 23, 27 | every criterion met | B1, B2, A5, H; A2, E; A5; C1; C3, G; D1, D2 |
| DEP-1 | 1, 5, 6, 7 met (D1, C1); 2, 3, 4 partly | 2: S4. 3: M3, M4. 4: S5, S6. On 7 see M5 |
| DEP-2 | 1-6 met (B1, G); 7 partly | S14 |
| DEP-5 | 1, 3, 4, 5 met (F, H); 2 partly | S3 |
| DEP-6 | 1, 3, 4 met (A2, A7); 2 partly | M1 |
| DEP-7 | 2 met; 1 partly | The badge exception is recorded |
| DEP-8 | 2-5 met (H); 1 partly | S6 |
| DEP-9 | met (A3, H) | Date format change is recorded |
| DEP-10 | 1, 3, 4, 5 met (A2, C1); 2 partly | B1 to B3; "in progress" reading is recorded. M7 on wording |
| DEP-12 | 3, 4 met (A4); 1, 2 partly | 1: S11. 2: B1 |
| DEP-13 | 2, 3, 4 met (A3); 1 partly | S11, S12 |
| DEP-14 | 1, 2, 4 met (A5, D3); 3 overridden | Owner answer 7, recorded. M5 on 4 |
| DEP-16 | met (G, H) | 90-day limit is recorded |
| DEP-17 | met (A5, A6) | Reading of 3 is recorded |
| DEP-18 | 2, 3 met; 1 partly | S7 |
| DEP-19 | 1, 4, 5 met; 2, 3 partly | 2: S8, S9. 3: S2, S7 |
| DEP-20 | 1 met (A7); 2, 3 partly | 2: S10. 3: S12, S13 |
| DEP-22 | 1, 3, 4 met (C3); 2 partly | B1, B3 |
| DEP-24 | 1, 2 met; 3 partly | S1 |
| DEP-25 | met by plan (Tests) | Steps D1 to D14 are not listed in the design |
| DEP-26 | partly | S2 |
| DEP-28 | met (G) | Saved-form condition is recorded |
| DEP-29 | met (G, H) | S11 adds a checklist item; M8 |
| DEP-30 | met (E, Tests) except "existing tests still passing" | S1. Fixture method is an open point |

## Criteria with no named test that clearly catches them

Judged from test names and the notes beside them. Extend the named test or add one.

- DEP-1: no new event while off.
- DEP-9: the row and the details show the time.
- DEP-6 and DEP-18: refused while pending release; refused before the first good poll.
- DEP-12, DEP-13, DEP-20: the service is actually told (event sent, right reason).
- DEP-12: a change racing the due time or another change (B1).
- DEP-15: a new request is accepted after a failure.
- DEP-18: a failed undeploy leaves the hold and shows the reason.
- DEP-19: setup shows Free and `hold.released` is sent; pending-release and no-poll paths.
- DEP-20: a request due while its hold ends is never offered in the read.
- DEP-29: counts for testers, latest calls, and accounts holding both scopes.

## Lifecycle walk

| Case | Finding |
| --- | --- |
| Request for now | B2 and B3, else sound |
| Scheduled across a restart | Sound; a restart during the submit is B3 |
| Change refused by the service | Sound; a change that is not delivered is B1 |
| Cancel racing the due time; report after a cancel | Settled by the phase, but event order is S12; `request_ended` is sound, while off see M5 |
| Release, forced or service release | Sound for scheduled and due; in progress is S13 |
| Pending release | Scheduled is sound; a due deploy is S13 |
| Transfer | Rows are right; dialog is S10, in progress is S13 |
| Undeploy, with and without release | S7, S8, S9; a failed one is sound |
| Setting off with requests open | S4, M4, M5 |
| Receiver removed with requests open | Loop, read, status and cancel go on; change is refused. Say so in D1 |
| Form edited, then the request changed | S14 |

## What is sound

- Keeping the submit call out of the dispatcher. `deliver` stores the payload before the hook runs
  (`internal/events/events.go`, `deliver`), so any event-based design would store secrets.
- The decision in the body of a 200: an existing receiver that answers 200 to everything cannot accept by accident.
- Existing paths checked for secrets: `writeDecodeError` returns field names and types, not values
  (`internal/api/helpers.go`); the 500 path logs only the error, so wrapped errors must stay free of answers.
- One scope per new route fits `TestSVC3_`; the token, scope, setting, body order tells an unscoped account nothing.
- The same refusal in off and testing, and nothing on other people's holds.
- One additive migration file, and the planted-index method for failing it.
- The "Found in the requirements" table is candid; the unrecorded readings are S8, S13, M3 and M4.

## Files changed, commands, confidence and gaps

Changed: `PROGRESS.md` and `RESULT.md` here. Commands: read-only shell; no builds, tests, servers or git writes.

- S1 is certain for the cited lines. I did not search every test for other fixed counts.
- S12's ordering is inference: the design says "after the commit" for A7 and does not say for the due loop.
- S15 assumes `internal/deployments` imports `internal/holds`, which A6 appears to need.
- Unchecked: "Departures" against the sample screens, and the plan task numbers (`PLAN.md` did not exist).
- `openapi.yaml`, the e2e specs and the `v1.1.0` and `d96a950` API tests were taken from the D2 to D4 maps.
