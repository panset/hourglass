# Requirements: automated deployment requests

Status: requirements, settled with the owner and designed in [`deployment-requests.md`](deployment-requests.md); built, and released in `v1.10.0`. Written 2026-12-29 against `main` at `5afd30c`. Owner-directed. Revised the same day: the assumptions were answered, and the criteria the design found contradictory or untestable were reworded. [Revisions](#revisions-of-2026-12-29) lists every change.

This document is the input for the agent that designs the feature. It says what the owner asked for and how to tell that each ask is met. It does not choose a data model, route names, event names or a task order: those are the design's job. Where the owner has not decided something, the document assumed an answer; the owner has since settled each one under [Assumptions](#assumptions-settled-with-the-owner).

Sample screens for every user-facing requirement are on the canvas [Hourglass deployment requests: sample screens](https://claude.ai/artifact/UVXoHw4SJB544SGYiWm2JB). They show intent, not final wording or layout. Every name, build number and person in this document and on the canvas is invented.

## Summary of the work

Today a developer acquires a setup in Hourglass and deploys it by hand, or the customer's integration service deploys it on `hold.acquired` with no input from the developer. Hourglass does not know what a deployment needs.

The work adds a **deployment request**: a developer who holds a setup can ask the customer's integration service to deploy it, now or at a set time, and later to undeploy it, now or at a set time, optionally releasing the setup once it is deleted. What a deployment needs differs per customer, so an admin defines the form the developer fills in. Hourglass shows the form, checks it, passes the answers to the integration service, keeps the schedule, and shows the status the service reports back.

Hourglass still deploys nothing and still knows nothing about builds, sizes or installers. The integration service validates a request, carries it out and says how it went.

The pieces:

1. An admin-defined deployment form, with conditional fields, presets and secret fields.
2. A Deploy action on a held setup: fill in the form, choose now or a time, submit.
3. Validation by the integration service at submit, with its errors shown to the developer.
4. A schedule that Hourglass keeps, shows, lets the holder change or cancel, and that survives a restart.
5. Status reported by the integration service and shown on the setup.
6. An Undeploy action, now or at a time, with "release the setup when it is deleted".
7. The Acquire dialog offering a deployment.
8. The integration-service side: what it receives, what it can read to recover, what it may call.
9. A staged switch: off, testing with people the admin names, on for everyone; and a test request an admin can send to check the integration service.

## Terms

| Term | Meaning |
| --- | --- |
| Integration service | The customer's own service that talks to Hourglass as a service account (`docs/integrating.md`) |
| Deployment form | The list of fields an admin defines for a deployment request |
| Deployment request | One developer's request to deploy or undeploy the setup of one hold, with its answers, its time and its status |
| Open request | A request that is scheduled, due or in progress |
| Acquired rate | What a held setup that is not deployed costs today: the rate-rule price |

## The owner's sample form

The design and its tests must be able to express this form. None of these field names or values may appear in core code, tests or fixtures (`tools/check_core_generic.sh`); they are admin data.

| Field | Kind |
| --- | --- |
| Release | One of a fixed list, for example `5.0.4`, `5.1.0`, `5.1.1` |
| Installer build | Typed text, or "latest that has passed smoke tests" |
| Product build | Typed text, or "latest that has passed smoke tests" |
| Form factor | One of `small`, `medium`, `large`, `xlarge` |
| Installer password | Secret; blank means the service's default |
| Product password | Secret; blank means the service's default |
| Node count, Storage profile | Shown only when Release is `5.1.1` |

## Out of scope

- Hourglass deploying, validating builds, or resolving "latest" itself.
- Reservations: a deployment request never exists without an active hold, so nobody can be promised a free setup at a future time.
- Recurring schedules, and queuing one request behind another.
- A different form per setup or per label. One form serves the whole installation.
- The integration service publishing or changing the form.
- Any change to how charging works. See DEP-17.

## Constraints from the existing system

The design must respect these. Each is how the product works today.

- **Hourglass never touches the infrastructure** (`docs/SPEC.md`, Out of scope).
- **The integration service calls Hourglass; Hourglass reaches it only through hooks** (`docs/design/integration-api.md`, Owner decisions). The one synchronous call that exists is the vetoable `hold.acquiring` event: delivered inside the user's request, 30-second timeout, a non-2xx reply refuses the action and its first 200 bytes are shown to the user.
- **Events are delivered at most once, are not retried, and the queue is in memory** (EXT-7). A design that is correct only when every event arrives is not acceptable; the state read is the authority.
- **Every event payload is stored** in `event_deliveries` for 90 days (`internal/events/events.go:295`), the webhook hook sends every event type unless `types` is set (`hooks/webhook/webhook.go`), and the audit log stores before and after values (ADM-3). These three facts bear on DEP-5.
- **Only the provider's report marks a hold deployed and starts or stops charging** (INT-7, MET-7, HOLD-7).
- **A service token works only under `/api/v1/integration/`, by scope** (SVC-1 to SVC-8). Existing accounts gain no new scope.
- **The UI talks only to the routes in `api/openapi.yaml`** and refreshes every 60 seconds (UI-2, UI-6). Dialogs follow D101.
- **The owner wants uncluttered pages** (D96, D104). Read here as: an action is not shown to someone it cannot apply to, and a row carries as few buttons as it can.
- **Schema changes are numbered SQL migrations applied at startup, each in a transaction, with no down migrations** (`CONTRIBUTING.md`, "Add a migration"). Earlier work pinned its upgrades with fixtures recorded from a release (`testdata/upgrade-v1.1.0`, `testdata/upgrade-d96a950`, `testdata/upgrade-v1.6.1`) and requirement ids UPG-1 to UPG-4. DEP-30 follows that pattern.
- **`docs/SPEC.md` is not edited.** Decisions go in `docs/decisions.md` from D124, with the list of edits the spec's source needs.
- **Admin switches already exist and set the pattern**: `enforcement` (off is shadow mode, used to try metering before anyone is blocked) and `reported_weights`, whose integration route answers `409 not_configured` while the setting is off. Hooks live in the config file and are shown read-only on the Settings page.
- **The local `admin` account cannot acquire or hold a setup** (`docs/SPEC.md`, Roles and permissions). It cannot test anything that needs a hold.
- **Holds can be transferred** (HOLD-10) and can be pending release (HOLD-6, HOLD-7). The design must say what happens to an open request in both cases.

## Requirements

Each requirement has an id that commits and tests cite, the ask, and its pass criteria. A requirement is met when every criterion holds and at least one test fails when it is broken.

### The deployment form (admin)

**DEP-1. The feature shows only where an admin has turned it on.**
Ask: nothing of this work is visible unless an admin has set up automated deployment.

- One admin setting has three values: off, testing and on. It is off after an install and after an upgrade. Every change of it is audited.
- While it is off, no user sees Deploy, Undeploy, "Acquire and deploy" or a request's status, and the Acquire dialog is as it is today. The admin pages that set the feature up are the only new thing visible, and only to admins.
- While it is off and no request made earlier is still open, every route that creates, changes or reads a request answers `409 not_configured`, for users and for service accounts alike, and no new event is sent. A test calls those routes directly and is refused: hiding the buttons is not enough. The admin's own pages and routes always answer, the list of requests included.
- The UI shows the new actions only where the API's response says they apply to that user and that setup. It never works this out for itself (UI-5).
- The setting cannot leave off until a form is saved and a receiver for deployment requests is configured. The refusal names what is missing. A form with no fields is allowed. If the receiver is later taken out of the configuration, the feature is unavailable to everyone until it is back, and the admin page says so.
- An integration service built against the current guide keeps working unchanged in all three values.
- When the setting moves back toward off while requests are open, the open requests still run to an end: their holder and admins can still read and cancel them, the integration service can still read them and report on them, and it is still told when one becomes due or is cancelled. Nobody who can no longer see the feature can create or change one.

**DEP-2. An admin defines the deployment form.**
Ask: an admin can add, edit, reorder and delete the fields a developer fills in.

- An admin can create a field with a label, a key, a type, whether it is required, an optional default and optional help text. The types are text, choice from a fixed list, secret and checkbox.
- When an admin saves a field, a developer who opens the Deploy dialog afterwards sees it, in the admin's order.
- When a definition is invalid (two fields with one key, a choice with no values, a condition that names a missing field), saving is refused with a message that names the field.
- A user without the `admin` role cannot open the form's definition page or change the form, and the API refuses them. A developer the feature is available to reads the form in order to fill it in; nobody else can read it.
- Every change to the form is in the audit log with before and after values.
- An admin can see the form as a developer will see it, before developers do.
- A request keeps the labels and answers it was submitted with. Editing the form later does not change an open request.

**DEP-3. A text field can offer presets.**
Ask: a field such as "Installer build" lets the developer type a value or choose a named alternative such as "Latest that passed smoke tests".

- An admin can add one or more presets to a text field, each with a label and a key.
- A developer sees the presets and "a specific value"; the text box shows only when "a specific value" is chosen.
- When a preset is chosen, the integration service receives the preset's key in a form it cannot confuse with typed text. A developer who types text equal to a preset's key has sent text.
- Hourglass never turns a preset into a value. The value the service resolved is shown once the service reports it (DEP-15).

**DEP-4. A field can depend on another field's answer.**
Ask: selecting a value in one field makes more fields appear. The owner's example: choosing Release `5.1.1` shows additional fields.

- An admin can set a field to show only when one other field has one of a list of values.
- When a developer selects a value that satisfies the condition, the dependent fields appear at once, with no reload and without losing the other answers.
- When the developer changes the answer so the condition no longer holds, the dependent fields disappear.
- A hidden field is not sent to the integration service and is never required.
- The server applies the same rule: a request that leaves out a visible required field, or carries a value for a hidden field, is refused.
- A condition that names its own field, or a set of conditions that forms a loop, is refused when the admin saves.

**DEP-5. Secret answers are never kept or shown by Hourglass.**
Ask: passwords on the form reach the integration service and nothing else.

- A secret field is masked as the developer types, and stays masked until the developer presses that field's "Show" button. Pressing it again masks the value.
- After submit, the value appears in no API response, no database table (the event delivery records included), no audit entry and no line of Hourglass's own log, also when the integration service repeats the value in its answer to the submit. A test searches all four for a known value.
- What the integration service writes into a later status message is outside this requirement, because Hourglass no longer has the value to look for. The guide tells the service never to put a secret in a message (DEP-26).
- A blank secret means "use the service's default", and the form says so. Hourglass holds no default.
- The request's details show only whether a secret was given or left to the default.
- The value is delivered only to a receiver the operator configured for deployment requests, never to a hook that merely receives every event.

### Asking for a deployment (developer)

**DEP-6. Only the holder of a setup can ask for it to be deployed.**
Ask: only an acquired setup can be deployed by automation, now or later. Otherwise a developer could ask for a deployment at 8 am and someone else could acquire the setup before then.

- A developer sees Deploy only on a setup they hold that is not deployed, has no open request and is not pending release. After a request has succeeded, neither Deploy nor Undeploy is offered until the next successful poll has said what the setup now is.
- The API refuses a request for a free setup, for a setup held by someone else, and for a hold that has ended, with an error that says which.
- No request can exist without an active hold. A setup with a scheduled deployment is therefore never offered to another user.
- Nobody else can submit a request for the holder, an admin included.

**DEP-7. Deploying by hand still works.**
Ask: a developer can acquire a setup and deploy it themselves, as today.

- A hold with no request behaves as it does today in every page, route and event, with one exception: for a developer the feature is available to, the state badge of their own undeployed hold reads "Acquired" where today it reads "Acquired · deploying", because Deploy is offered beside it (DEP-19).
- A setup that is reported deployed and has no request shows as Deployed, as today.

**DEP-8. The Acquire dialog offers a deployment.**
Ask: when acquiring, the developer learns the setup can be deployed for them and can go straight on to ask for it.

- When the feature is available to the developer and the setup could be deployed, the Acquire dialog says a deployment can be requested and offers "Acquire" and "Acquire and deploy".
- "Acquire" does what it does today.
- "Acquire and deploy" acquires first, with every check of today (balance, hold limit, veto hooks), and only then shows the deployment form for the new hold.
- When the developer closes the form, or the request is refused, they still hold the setup and the page says so.
- When acquiring fails, the form is never shown.

**DEP-9. A deployment can be asked for now or at a set time.**
Ask: the developer chooses "now" or a date and time, such as 8 am.

- The time is entered and shown in the developer's own time zone, with the zone named, and stored in UTC.
- A time in the past is refused with a message on the time field.
- The submit button says which of the two will happen.
- After a scheduled submit, the setup's row and its details show the time in the product's date format, with the zone named ("Deploys Dec 30, 08:00 PST").

**DEP-10. The integration service validates a request when it is submitted.**
Ask: on submit, the service can check the request and fail it.

- Hourglass checks the form first (required fields, choice values, conditions). When that fails, the service is not called.
- When the service accepts, the request is stored and the developer sees it as starting or scheduled. It shows as in progress once the service reports so (DEP-14).
- When the service refuses, nothing is stored or scheduled, and the developer sees the service's message. When the service names a field, the message is shown at that field. The other answers stay in the form.
- When the service cannot be reached or does not answer in time, the request is not accepted, and the developer is told that automation is unavailable and that they can deploy by hand.
- The service's acceptance and Hourglass's record are two writes. When the service accepts but its answer arrives after the time limit, or Hourglass stops before storing, nothing is stored, the developer is told the request was not accepted, the request's id is never used again, and the service's later report for that id is answered "no such request". A test makes the service answer late and asserts all four.
- A scheduled request is validated at submit, so the developer hears of a bad answer while they are there. The service may still fail it when the time comes (DEP-15).

**DEP-11. A hold has at most one open request.**

- While a request is scheduled, due or in progress, the Deploy and Undeploy actions are not offered for that hold, and the API refuses a second request.
- After a request ends (succeeded, failed or cancelled), a new one can be submitted.

**DEP-12. The holder can change or cancel a scheduled request.**

- Before the set time, the holder can cancel. The request shows as cancelled, the service is told, and the developer still holds the setup.
- Before the set time, the holder can change the answers or the time. The changed request goes through DEP-10 again. Secret answers must be typed again, because Hourglass did not keep them. A change that is refused or not delivered leaves the scheduled request as it was.
- Once a request is in progress, Change and Cancel are not offered to its holder.
- An admin can cancel any scheduled request, with a reason, and the cancellation is audited.
- A request never leaves a hold stuck. The holder can cancel a request that became due and is overdue (DEP-13). An admin can close a request that is due or in progress, with a reason, and this is audited; closing tells the service and does not stop a deployment that is running.

**DEP-13. A scheduled request starts at its time.**

- Within 10 seconds of the set time the request becomes due and the integration service is told.
- A service that missed that message still finds the due request by reading the state, and can carry it out (DEP-22).
- A schedule survives a restart of Hourglass. A request whose time passed while Hourglass was down becomes due when it starts.
- When no status has arrived some minutes after a request became due, the holder and the admins see it as overdue.

### Status

**DEP-14. The integration service reports status, and Hourglass shows it.**
Ask: after submit, the service can show "deployment in progress" or any status of its own.

- The service can report a request as in progress, succeeded or failed, with a message for a person and the time.
- The holder sees the phase, the message and when it was last updated on the Setups row and in the setup's details, within one refresh of the page.
- Once a successful poll has confirmed a success, of an undeploy as of a deploy (the setup is reported deployed after a deploy, or no longer reported after an undeploy), the row shows nothing of the request under the state badge from then on. The details keep the phase, the message and the time.
- Other users see nothing of the request: for them the setup's row and details are as they are today. Admins see requests on the admin page (DEP-16).
- A report for a request that does not exist, has ended or was cancelled is refused with an error the service can tell apart from the others.

**DEP-15. A request shows what was actually deployed, and why it failed.**

- The service can report the value it resolved for a preset, and the details show it ("5.0.4-207, latest that passed smoke tests").
- When a request fails, the holder sees the service's reason, still holds the setup, and can submit again.
- When the service fails a scheduled request at its time, the holder sees the same as for any failure.

**DEP-16. Admins can see requests.**

- An admin can see every open request and the last result for each setup: the setup, the holder, the action, the time and the status.
- Overdue and failed requests are distinguishable from the rest without opening each one.

**DEP-17. Requests never change what anyone is charged.**
Ask: developers hold setups at the acquired rate and are charged for usage once deployed. The owner's scenario: every developer already holds a setup, and deployment is what adds pressure, so deployment is what costs more.

- A hold with a scheduled request is charged exactly as the same hold without one.
- A status of "succeeded" does not mark a hold deployed, does not release it, and does not start, stop or change charging. Only the provider's report does.
- With a rate rule as the acquired rate, reported weights on, and an integration service that reports a weight only for setups that are deployed, a held setup is charged at the rate-rule price until it is reported deployed and at the reported weight afterwards. This is today's behaviour and a test pins it for a hold with a request. A weight reported for a setup that is not deployed applies as it does today; the guide tells the service to leave such setups out (DEP-26).

### Undeploy and release

**DEP-18. The holder can ask for a setup to be undeployed, now or at a set time.**

- A developer sees Undeploy only on a setup they hold that is deployed, has no open request and is not pending release.
- The time rules of DEP-9, the validation of DEP-10, the cancel and change rules of DEP-12 and the status rules of DEP-14 apply.
- When an undeploy fails, the hold stays as it was and the holder sees the reason.

**DEP-19. The holder can choose to release the setup once it is deleted.**
Ask: an option, "Release the setup after automation deletes it".

- The Undeploy dialog has the option, not ticked to begin with, and says what each choice means for charging.
- With the option on: once the service has reported the undeploy succeeded and the setup is no longer reported deployed, the hold is released by the poll that no longer sees it, with no further action from the developer, charging stops, the setup shows as Free, and `hold.released` is sent as for any release.
- With the option off: when the setup is no longer reported deployed, the developer still holds it, it shows as Acquired at the acquired rate, and Deploy is offered again.
- With the option on and an undeploy that failed, was cancelled or never reported success, the hold is not released.
- Releasing a setup that is not deployed works as today, and a developer can still release a deployed setup in one action, with one exception: while a deploy of the setup is starting (due, overdue included) or in progress, Release on Setups and on My usage first asks "Release lab-05?" and releases only when the holder confirms. In every other state, a scheduled deploy and an open undeploy included, it does not ask.

### When the hold changes

**DEP-20. An open request ends with its hold.**

- When a hold is released by its holder, by an admin or by a service account, or a pending release completes, every open request for it is ended and the service is told: a scheduled or due one is cancelled, and one in progress is closed.
- When a hold is transferred, every open request for it is ended in the same way, and the dialog that offers the transfer says so before the holder confirms.
- When the holder asks to release a setup that is still deployed, a request that has not started is cancelled; one in progress runs on, because the hold is still theirs.
- No request is ever started for a user who no longer holds the setup.

### The integration service

**DEP-21. The service receives what it needs to act.**

- For each request the service receives its id, the action, the hold, the setup with its labels and details, the user, the answers by field key, which answers are presets, and the time.
- A service can refuse a request with a message, and with a message per field.
- Message bodies are signed as webhook bodies are today.
- A test request (DEP-28) is marked as one, so the service validates it and does nothing else.

**DEP-22. The service can recover without any event.**

- Every open request, with its non-secret answers, its time and its status, is readable by the service under a scope.
- A scripted service that receives no event at all still carries out a due request and reports its status, using only what it reads.
- The service can tell whether the feature is off, in testing or on: the read says testing or on, and answers `409 not_configured` while it is off (DEP-1).
- The read never includes balances, ledger entries, other settings or audit data, as today.

**DEP-23. Permissions.**

- Each new integration route needs its own scope, and an account without it gets `403` and learns nothing else.
- No existing service account gains a new scope by upgrading.
- The permissions matrix test covers every new route for every principal (SVC-8): anonymous, unassigned, developer, manager, admin, local admin, and a service account with and without the scope.

### Rollout (admin)

**DEP-27. An admin can try the feature before developers see it.**
Ask: the admin sets up the form, changes their integration service, makes sure the two work together, and only then makes the feature public.

- While the setting is testing, only the people the admin has named as testers see and can use the feature. Every other user sees exactly what they see when it is off, and the API refuses them as it does when it is off.
- An admin can add and remove testers. Each change is audited.
- A tester uses the real thing, on a real hold: acquire, deploy now and at a set time, status, change and cancel, undeploy with release. Nothing is simulated, and the hold is charged as any hold is.
- Moving from testing to on is one confirmed action. From the next page refresh every developer sees the feature. The admin can move back at any time (DEP-1).
- A request made during testing is carried out the same way as one made when the setting is on.

**DEP-28. An admin can check the integration service without holding a setup.**

- From the form's page an admin can fill in the form as a developer would and send a test request.
- The test request reaches the integration service the way a real submit does, marked as a test. Hourglass stores and schedules nothing, and no hold is needed.
- The admin sees the outcome: accepted; refused, with the service's messages at the fields they name; or not delivered, with the reason (not reachable, timed out, certificate, a non-2xx status).
- It works for the local `admin`, and in every value of the setting once a receiver is configured and a form is saved.
- Secret answers in a test request are treated as DEP-5 requires.

**DEP-29. The admin can see whether the setup is complete.**

- One place shows: whether a form is saved; whether a receiver is configured (read-only, as hooks are today); which service accounts hold the scopes the feature needs (Hourglass cannot know which of them is the integration service); when the last test request was sent and how it ended; and the latest calls to the integration service with their outcomes.
- Each item that is missing or failing says what to do about it.
- While the setting is testing, the same place shows how many requests testers have completed and how many failed.

### Compatibility, tests and documents

**DEP-24. Upgrading changes nothing until the feature is used.**

- No route, parameter or response field is removed or renamed. The contract test passes.
- After an upgrade the setting of DEP-1 is off, and every page, route and event behaves as in the release before.
- `./ci.sh` passes, the genericity check included.

**DEP-25. One end-to-end scenario covers the whole path.**

- With a scripted integration service: with the setting off, a developer sees no new action; an admin defines the owner's sample form, sends a test request, names one tester and moves the setting to testing; a second developer still sees no new action; the admin moves the setting to on. Then: acquire and deploy with Release `5.1.1` at a set time; move the clock; within 10 seconds the request becomes due; the service reports progress, then reports the setup deployed; undeploy with release; the hold is released.
- The same scenario covers a refused submit, a service that is down at submit, and a service that misses the due message.

**DEP-26. The documents a customer builds from are updated.**

- `docs/integrating.md` describes the feature well enough that a reader with only that file can build the service side. This is checked as part of the work, not by a unit test: an agent given only that file builds a minimal service that carries out one request against the real server. Every example in it was run against the real server.
- `docs/extending.md`, `docs/deploying.md` and `README.md` are updated where they list events, scopes, settings and upgrade steps.
- `docs/decisions.md` records each decision and the edits the source of `docs/SPEC.md` needs.

**DEP-30. A database written by an earlier release keeps working.**
Ask: the work is backward compatible with old data schemas, or migrates them at startup where it must, and this is tested.

- A database written by the latest release (`v1.9.0` today) opens with the new binary and the same configuration. Whatever the schema needs is applied at startup, with no manual step.
- A database written by each older release that has a recorded fixture (`testdata/upgrade-*`) also opens with the new binary, through every migration in between.
- After the upgrade nothing that was stored has changed: every user, role, setup, hold in any state (active, pending release, offered for transfer, released), ledger entry, balance, setting, service account and token reads back as before. The responses recorded from the earlier release are answered the same, apart from fields this work adds.
- The migration is additive: no existing table or column is dropped, renamed or rewritten. Where a rewrite cannot be avoided, the design says so and why.
- A migration that fails part-way leaves the database as it was, the process stops with an error that names the migration, and the earlier release still starts on that database. A test proves the database is unchanged in schema, rows and version; the independent verification of the migration starts the released `v1.9.0` image on it, because `./ci.sh` has no earlier release to run.
- Starting the new binary a second time applies nothing.
- A database that is newer than the binary is refused at startup, as today. `docs/deploying.md` says so under Upgrade, with the backup to take first.
- What this work itself stores carries a format version: the form's definition and a request's saved answers. A later release can read every earlier version or converts it at startup, so a future change to the form's shape does not strand a saved form or an open request. A test loads a form and a request saved in the first format.
- These are tests that run in `./ci.sh`, not manual checks: an upgrade test from a new fixture with holds in every state, the existing upgrade tests still passing with only their fixed counts of migrations and tables moved forward, and the failed-migration case. The fixture is recorded from the release's source at tag `v1.9.0`, as the earlier fixtures were, because a release is published as container images only; it is then checked against the released image.

## Assumptions, settled with the owner

The first version of this document assumed an answer to each of these. The owner answered all 11 on 2026-12-29 (`docs/decisions.md`, D124). Two answers differ from what was assumed, 6 and 7, and the requirements above were reworded to match.

1. **Secrets are passed through, not stored** (DEP-5, DEP-12). The integration service keeps a password from submit until the set time. Hourglass does not encrypt and keep them.
2. **A transfer cancels a scheduled request** (DEP-20), because the answers and passwords were the previous holder's.
3. **Only an admin writes the form.** The release list therefore needs an admin edit for every new release. The integration service does not publish the form or its choice lists.
4. **A running request cannot be cancelled** by its holder (DEP-12).
5. **Undeploy has no form** of its own: it carries a time and the release option only.
6. **"Release when deleted" is not ticked by default, and the Setups row of a deployed setup keeps Release** beside Undeploy and Transfer. (Assumed before: ticked, with Undeploy taking the place of Release.)
7. **Other users see nothing of someone else's request** (DEP-14). Only the holder and admins do. (Assumed before: that it exists and when.)
8. **The UI calls the integration service "automation".** The sample screens use a name of their own for it, which the product does not use; `docs/design/reported-weights.md` section E says nothing in the product may name the first client's service. The documents for the builder keep "integration service".
9. **The overdue threshold** (DEP-13) is 10 minutes, and there is no limit on how far ahead a request can be scheduled.
10. **Testers are people the admin names** (DEP-27). Admins are not testers automatically, because the local `admin` cannot hold a setup. There is no label selector for trial setups.
11. **A change to the form after going live reaches every developer at once.** To change it out of sight the admin moves the setting back to testing, and developers lose the feature for that time. There is no draft form.

## What the design should deliver

A design document, `docs/design/deployment-requests.md`, in the form of the other documents in this directory: the rules, the data model, the routes and scopes, the events, the UI states, the changes by area, a task order, and for each DEP id the test that pins it. It should say where it departs from a sample screen and why.

## Revisions of 2026-12-29

The design found places where two criteria pulled against each other or could not be tested as written (`deployment-requests.md`, "Found in the requirements"). The owner asked for them to be resolved, and the criteria were reworded as below (`docs/decisions.md`, D137). Nothing else changed. The last five rows are the owner's answers at the UX checkpoint of the same day, in two rounds (D138, D141).

| Requirement | Was | Now |
| --- | --- | --- |
| DEP-1 | Every request route answers `not_configured` while off, yet open requests could still be cancelled, and no new event is sent. | `not_configured` while off and no earlier request is still open. Requests made earlier can be read, reported on and cancelled, and the service is told of them. Admin routes always answer. A receiver removed later makes the feature unavailable. |
| DEP-2 | Nobody without the `admin` role can read the form's definition. | A developer who has the feature reads the form to fill it in. |
| DEP-5 | The value appears in no log line. | In no line of Hourglass's own log, also when the service repeats the value at submit. A later status message is outside the requirement. |
| DEP-6, DEP-18 | Deploy and Undeploy depend on deployed, open request and pending release. | Also: neither is offered between a success and the next successful poll; Undeploy is not offered while pending release. |
| DEP-7 | A hold with no request is as today in every page. | One exception: the badge of the developer's own undeployed hold reads "Acquired" when they have the feature. |
| DEP-8 | "When a form is defined". | When the feature is available to the developer and the setup could be deployed. |
| DEP-9 | "Deploys tomorrow 8:00 AM PST". | The product's date format with the zone named. |
| DEP-10 | On accept the developer sees it as in progress. | As starting; in progress once the service reports so. A new criterion covers a service that accepts too late to be recorded. |
| DEP-12 | Nothing for a request whose service never starts or finishes it. | The holder can cancel an overdue request; an admin can close one that is due or in progress. A failed change leaves the request as it was. |
| DEP-13, DEP-25 | Due "at the set time". | Within 10 seconds of it. |
| DEP-14 | Other users see that a request exists, and when. | They see nothing (the owner's answer to assumption 7). |
| DEP-17 | A status does not stop charging; the rate-rule price until deployed is "today's behaviour". | A status does not release a hold either. The price claim holds when the service reports a weight only for deployed setups, and says so. |
| DEP-19 | Released "when the setup is no longer reported deployed"; not released after a failed undeploy. | Released once the undeploy has succeeded and the setup is no longer reported, by the poll. Unticked by default (assumption 6). |
| DEP-20 | A scheduled request is cancelled when its hold ends or moves. | Every open request is ended; one in progress is closed and the service told. A release requested while still deployed cancels a request that has not started. |
| DEP-22 | The read tells the service the feature is off. | `not_configured` tells it. |
| DEP-26 | "Well enough to build from" with no check. | An agent builds a minimal service from the file alone, as part of the work. |
| DEP-28 | Works once a receiver is configured. | And a form is saved. |
| DEP-29 | Whether a service account holds the scopes. | Which accounts hold them. |
| DEP-30 | "The earlier release still starts" and "recorded by the latest release", both as tests in `./ci.sh`. | The test proves the database unchanged and the verification starts the released image. The fixture comes from the source at the tag and is checked against the image. Existing upgrade tests keep passing with their fixed counts moved forward. |
| DEP-5 | "A secret field is masked as the developer types." | Masked as the developer types, and until the developer presses that field's "Show" button; pressing it again masks the value. (owner, 2026-12-29, UX checkpoint) |
| DEP-14 | "The holder sees the phase, the message and when it was last updated on the Setups row and in the setup's details", with no exception for a success. | The same, until a successful poll has confirmed a success. From then on the row shows nothing of the request under the state badge, and the details keep it. (owner, 2026-12-29, UX checkpoint) |
| DEP-19 | "Releasing a setup that is not deployed works as today. A developer can still release a deployed setup in one action." | The same, with one exception: while a deploy is starting or in progress, Release first asks "Release lab-05?". (owner, 2026-12-29, UX checkpoint) |
| DEP-14 | The owner's first answer named the "Deployed" badge, and left open whether the row is cleared after an undeploy too. | "of an undeploy as of a deploy": the row is cleared after a confirmed undeploy too. (owner, 2026-12-29, UX checkpoint, second round) |
| DEP-19 | The owner's first answer said "starting or in progress", and left open whether an overdue deploy counts. | "starting (due, overdue included)": Release asks first when the deploy is overdue too. (owner, 2026-12-29, UX checkpoint, second round) |
