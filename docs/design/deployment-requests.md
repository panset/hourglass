# Design: automated deployment requests

Status: built, and released in `v1.10.0`. Written 2026-12-29 against `main` at `5afd30c` (release `v1.9.0`, schema version 11). Owner-directed.

This document is the brief for the agents that build, test and document the work with the `/orchestrate` skill; the task plan is `.orchestrator/deployment-requests/PLAN.md`. The contract for what to build is [`deployment-requests-requirements.md`](deployment-requests-requirements.md): requirements DEP-1 to DEP-30 with pass criteria. This document says how. Where it leaves a detail open, choose the simplest option that meets the pass criteria and record it in `docs/decisions.md`. If something would contradict this document or an owner decision, stop and ask the owner.

Customers run `v1.9.0`. An upgraded installation must behave as before until an admin turns the feature on: [Compatibility](#compatibility) says what that means for each part.

## Goal

A developer who holds a setup can ask the customer's integration service to deploy it, now or at a set time, and later to undeploy it, optionally releasing it afterwards. An admin defines the form the developer fills in. Hourglass shows the form, checks it, hands the answers to the integration service in one synchronous call, keeps the schedule, and shows the status the service reports. Hourglass still deploys nothing and still does not know what an answer means.

| | Today | After this work |
| --- | --- | --- |
| A | Hourglass does not know what a deployment needs. | An admin defines one form: text, choice, secret and checkbox fields, presets, and fields that depend on another field. |
| B | The service learns of a hold from `hold.acquired` and has no input from the developer. | The holder submits a request; the service validates it inside the developer's request and can refuse it, with a message per field. |
| C | Nothing in Hourglass happens at a set time. | Hourglass keeps the schedule in the database, makes a request due at its time, and says when one is overdue. |
| D | The only status is "the provider reports the setup". | The service reports a request in progress, succeeded or failed, with a message and the values it resolved. |
| E | A feature is on or off. | One setting has three values: off, testing with named people, on. |

## Owner decisions

Made on 2026-12-29, in answer to the 11 assumptions of the requirements. Do not reopen them.

| # | Decision | Detail |
| --- | --- | --- |
| 1 | Secrets are passed through, never stored. | Hourglass hands a secret answer to the integration service at submit and keeps nothing. The service keeps it until the set time. Changing a scheduled request means typing the secrets again. |
| 2 | A transfer cancels the request. | The answers and secrets were the previous holder's. The transfer dialog says so before the holder confirms. |
| 3 | Only an admin writes the form. | The integration service cannot publish the form or its choice lists. |
| 4 | A running request cannot be cancelled. | The holder can change or cancel only while a request is scheduled. |
| 5 | Undeploy has no form. | It carries a time and the release option only. |
| 6 | "Release the setup when it is deleted" is **not ticked** by default, and the row of a deployed setup **keeps Release** beside Undeploy and Transfer. | This replaces the requirements' default (ticked, Undeploy taking the place of Release) and sample screens 1 and 9. |
| 7 | Other users see **nothing** about someone else's request. | Only the holder and admins see a request. The third criterion of DEP-14 now says the same. This replaces the two rows of sample screen 1 that show another holder's request. |
| 8 | The UI calls the integration service **automation**. | "Automation did not accept this request." The documents for the builder keep "integration service". The sample screens' own name for the service is not used anywhere. |
| 9 | Overdue after 10 minutes; no limit on how far ahead. | Both are constants, not settings. |
| 10 | Testers are people the admin names. | Admins are not testers automatically. There is no label selector for trial setups. |
| 11 | A form change reaches every developer at once. | There is no draft form. To change the form out of sight the admin moves the setting back to testing. |

The owner's answers at the UX checkpoint, also on 2026-12-29 (D138). Do not reopen them either.

| # | Decision | Detail |
| --- | --- | --- |
| U1 | The Setups row as the UX pass designed it. | Wider State and action columns for people who have the feature, and the status text under the badge opens the details. Amends D104: the cost is no longer the only way in. The widths are checked in a browser before the row is built. |
| U2 | Release asks first **while a deploy is starting or in progress**, and in no other state. | A confirmation in the page, "Release lab-05?". The API is unchanged. DEP-19 is reworded. |
| U3 | My usage uses the same badge rule as Setups. | One optional field on the caller's holds in `GET /api/v1/me/holds` ([D3](#d3-how-the-api-says-what-applies-dep-1-ui-5)). |
| U4 | The holder sees that an admin cancelled a request, and the admin's reason. | In the details. The admin is told so before typing. |
| U5 | A secret field is never required. | The editor does not offer it and the server refuses it. |
| U6 | Nothing under the badge once a poll has confirmed a success. | Until then the row shows the phase, the message and when it was last updated. DEP-14 is reworded. |
| U7 | Each secret field has a "Show" button. | Masked until it is pressed. DEP-5 is reworded. |
| U8 | The response fields the screens need, and a revision check on saving the form. | The fields are in [G](#g-routes-scopes-and-errors), by route. The status code of a failed call is kept in the existing `message` column. |
| U9 | The 90-day prune keeps the latest request of an active hold. | Otherwise a "release when deleted" could be lost ([E](#e-data-model-and-migration)). |

The owner's second round of answers, on the same day, after an independent check (D141):

| # | Decision | Detail |
| --- | --- | --- |
| U10 | Hourglass stores when a poll confirmed a success. | One nullable column, `deployment_requests.confirmed_at`, in migration `0012`, which is not released ([A5](#a5-status-dep-14-dep-15), [E](#e-data-model-and-migration)). The row follows DEP-14 to the letter ([H](#h-ui-states)). |
| U11 | Release asks first when the deploy is overdue too. | An overdue request is `due`. |
| U12 | The row is cleared after a confirmed undeploy too. | U6 covers both actions. |
| U13 | The page reads the hold again before it releases, where U15 says. | So the question of U2 goes by the request as it is now, not as the page last loaded it. No route changes. |
| U14 | A holder who no longer has the feature does not see an admin's reason. | As designed ([A4](#a4-change-and-cancel-dep-12)); DEP-1 and DEP-27 stand. |

The owner's third round, on the same day, after the re-check (D143):

| # | Decision | Detail |
| --- | --- | --- |
| U15 | The page reads the hold again before Release **only when it showed an open request for that hold**. | Every other release is sent at once, exactly as today, with no read before it. DEP-7 keeps its wording. |
| U16 | A failed deploy stays on the row after the holder deploys by hand. | DEP-14 as worded: "Deployed" above the failure, until the next request. |

## What the code does today

Checked on 2026-12-29; the three maps with `path:line` evidence are in `.orchestrator/deployment-requests/design/D2-events-integration/RESULT.md`, `D3-store-upgrade-holds/RESULT.md` and `D4-ui-e2e/RESULT.md`. The facts the design rests on:

- **A hook can only fail.** `Hook.Handle(ctx, Event) error` returns no reply. A webhook's 2xx body is thrown away and a non-2xx body becomes a 200-byte excerpt inside the error string.
- **Every event goes to every hook, and its whole payload is stored first.** `events.deliver` writes `event_deliveries.payload_json` before the hook runs, even when the webhook's `types` filter then drops the event. The vetoable `hold.acquiring` call goes the same way and is stored too.
- **The error envelope carries one `field`.** There is no list of per-field messages.
- **Nothing runs at a set time.** The only loop is the collector, which wakes once per `poll_interval` (minimum 1 minute).
- **A hold ends in four places**: `holds.Service.Release`, `ReleaseByService`, the collector's `completeRelease`, and transfer accept, which closes the old hold and creates a new hold id.
- **`deployed` on the Setups page is the latest poll's answer**, false until the first successful poll after a restart. `holds.deployed_at` is set once and never cleared, and metering never stops once started.
- **A reported weight applies by setup name whether or not the setup is deployed.**
- **The Setups response has no per-action fields.** The page works the buttons out from `state`, `holder.is_you` and friends; `/me` `can_acquire` is the one precedent for the API saying what applies.
- **Settings precedent.** `manager_take_back` is a setting kept outside the main `Settings` object, absent after an upgrade and read as its default.
- **One scope per integration route** is asserted by `TestSVC3_`.
- **Releases are container images only.** There is no downloadable `v1.9.0` binary; earlier upgrade fixtures were recorded from the source at the tag with an in-process recorder.

## Non-goals

As in the requirements' Out of scope: Hourglass deploying or resolving anything, reservations, recurring schedules, queued requests, a form per setup or label, the service publishing the form, and any change to charging. Also not built: a draft form, a label selector for trials, encrypted storage of secrets, cancelling a running request, an undeploy form, status events for other hooks.

## A. Rules

### A1. Terms and phases

A **deployment request** belongs to one hold and has an **action**, `deploy` or `undeploy`. Its **phase** is one of:

| Phase | Meaning | Open | Who moves it there |
| --- | --- | --- | --- |
| `scheduled` | Accepted by the service, waiting for `run_at`. | yes | Submit with a time |
| `due` | Its time has come, or it was submitted for now; no status has arrived yet. | yes | Hourglass |
| `in_progress` | The service reported it running. | yes | The service |
| `succeeded`, `failed` | The service reported the end. | no | The service |
| `cancelled` | Ended before it ran, or closed with its hold. | no | Holder, admin, or Hourglass when the hold changes |

**Overdue** is not a phase. A request is overdue while it is `due` and 10 minutes have passed since `due_at`. The API computes it on every read; nothing is stored.

### A2. Who may ask (DEP-6, DEP-11, DEP-18)

A request is created only when all of these hold. Each refusal has its own code.

| Check | Refusal |
| --- | --- |
| The feature is available to the caller ([D1](#d1-the-setting)) | 409 `not_configured` |
| The caller's own hold named by `hold_id` in the body has not ended. The UI always sends it; without it the check is skipped. | 409 `hold_ended`: "Your hold on lab-03 has ended." |
| The setup has an active hold | 409 `setup_not_held`: "lab-03 is free. Acquire it first." |
| The caller is that hold's user. An admin is not, for someone else's hold. | 403 `not_holder` |
| The hold is not pending release | 409 `conflict` |
| The hold has no open request other than the one named by `replaces` (a partial unique index settles a race) | 409 `request_open` |
| `replaces`, when given, names a request of this hold that is still `scheduled` | 409 `request_ended` when it has ended; 409 `conflict` when it is due or in progress; 404 `not_found` otherwise |
| `deploy`: the latest successful poll does not report the setup. `undeploy`: it does. Neither is allowed before the first successful poll since the start, nor after a request that succeeded until a successful poll later than that report: until then Hourglass does not know what the setup is. | 409 `conflict` |
| For a deploy, `form_revision` in the body is the saved form's ([B1](#b1-definition-dep-2-dep-3-dep-4)). An undeploy has no form and sends none. | 409 `form_changed`: "The form has changed. Check your answers." |
| `run_at` is absent (now) or later than the server's clock | 400 `validation`, `field: "run_at"`: "Choose a time in the future." |
| The answers fit the form ([B2](#b2-answers)) | 400 `validation`, `field: "answers.<key>"` |
| The integration service accepts ([C1](#c1-the-submit-call)) | 409 `deployment_refused` or 409 `automation_unavailable` |

The checks run in this order, so the service is never called for a request Hourglass would refuse (DEP-10). After the service accepts, the checks on the hold, "no open request" and, for a change, "the replaced request is still scheduled" run again inside the transaction that stores the request, as acquire re-checks after its veto hook.

### A3. Now, or at a set time (DEP-9, DEP-13)

- `run_at` is RFC 3339 in UTC, or absent for now. A request for now is stored as `due` with `due_at` set to the time of acceptance. A request with a time is stored as `scheduled`.
- A loop in the new `internal/deployments` service wakes every 5 seconds of real time, reads the product clock and moves every `scheduled` request whose `run_at` has passed to `due`, sets `due_at` to `run_at`, and queues `deployment_request.due` inside the same transaction, as `hold.releasing` is queued today, so that a cancel which commits later is never queued ahead of it. It runs once at startup before waiting, so a request whose time passed while Hourglass was down becomes due at the start. The schedule is rows in the database; nothing is held in memory.
- The loop stops at shutdown before the event dispatcher and the store close.
- The loop moves a request whatever the setting says, so a request made before the setting moved back still runs to an end (DEP-1).
- Hourglass does not look at the setup when a request becomes due. A scheduled deploy for a setup the developer has meanwhile deployed by hand is the service's to fail.

### A4. Change and cancel (DEP-12)

- **Holder, while `scheduled`:** cancel, or change. **A change is a new request that replaces the old one.** The dialog submits the complete request again with `replaces` naming the scheduled one. It goes through every check of [A2](#a2-who-may-ask-dep-6-dep-11-dep-18) against the form as it is now, gets a new id, and is sent to the service like any submit. Accepted: one transaction marks the old request `cancelled` with reason `replaced` and stores the new one; it requires the old one to be still `scheduled`. Refused, not delivered, or the old one became due meanwhile: nothing changes, the old request stands with the secrets the service already holds for it, and the holder is told the change was not made. There is no revision to keep in step. Secret answers are typed again; a blank one means the service's default, also when the first submit gave one. The dialog is prefilled with the old answers that still fit the form.
- **Holder, while `due` and overdue:** cancel. Without this, a service that never picks a request up leaves the hold unable to ask again. *Decision taken here, marked REVIEW.*
- **Holder, while `in_progress`:** nothing (owner decision 4).
- **Admin:** cancel any `scheduled` request with a reason of 1 to 500 characters (DEP-12). An admin can also **close** a `due` or `in_progress` request with a reason; it becomes `cancelled` with reason `admin`, and the service's later report is refused as ended. This does not stop a running deployment; it frees a hold whose service died mid-way. *Decision taken here, marked REVIEW.* Both are audited (`deployment_request.admin_cancel`). The holder sees that an admin ended the request, and the reason, in the details; the dialog tells the admin so before the reason is typed. A holder the feature is no longer available to cannot read a request that has ended ([D2](#d2-what-each-route-answers-when-the-feature-is-not-available-to-the-caller)), so sees neither.
- Every cancel queues `deployment_request.cancelled`, and the request leaves the service's read.

### A5. Status (DEP-14, DEP-15)

The service reports with `POST /api/v1/integration/deployment-requests/{id}/status` ([C3](#c3-what-the-service-reads-and-reports)).

- Accepted moves: `due` to `in_progress`, `succeeded` or `failed`; `in_progress` to `in_progress` (a new message), `succeeded` or `failed`.
- A report for a `scheduled` request is refused 409 `conflict` ("not due yet"). A report for a request that has ended or was cancelled is refused 409 `request_ended`. An unknown id is 404 `not_found`. An `observed_at` older than the last accepted report's is 409 `stale_report`.
- `observed_at` is optional and defaults to the time of receipt. It may equal the last accepted report's, and may be at most 2 minutes ahead of the server's clock, as for the other reports; beyond that it is 400 `validation`.
- While the setting is off and no request is open, a retried report answers 409 `not_configured`, not `request_ended`. The guide says both mean the same to a service that already reported the end.
- A report carries a `message` for a person (up to 500 characters, shown as plain text) and may carry `resolved`: a value per field key, which the details show beside the answer ("5.0.4-207, latest that passed"). Keys must be non-secret fields of the request.
- **A success is confirmed by a poll, once** (U10). In its own write transaction, a successful poll sets `confirmed_at` to its time on a request that is the latest one of an active hold (pending release included), has `succeeded`, is not confirmed yet, was reported before that poll started (`status_received_at` earlier than the poll's time, the same "later poll" as in [A2](#a2-who-may-ask-dep-6-dep-11-dep-18)), and whose setup is as the request wanted it: reported after a deploy, not reported after an undeploy. A poll that disagrees changes nothing, and the next one looks again. `confirmed_at` is never cleared, also not when the setup is changed by hand later, and setting it does not touch `updated_at`. It only decides what the holder's row shows ([H](#h-ui-states)).
- **A status never touches the hold.** It does not set `deployed_at`, start or stop metering, or change a weight (DEP-17). What a succeeded undeploy leads to is in [A6](#a6-undeploy-and-release-dep-18-dep-19), and there too it is the provider's report that acts.

### A6. Undeploy and release (DEP-18, DEP-19)

An undeploy request has no answers. It has `release_when_deleted`, false unless the developer ticks it (owner decision 6).

- **Ticked.** The hold is released by the poll, not by the status. In each successful poll, the collector releases an active hold whose latest request is an undeploy that `succeeded` with the option, and whose setup that poll does not report. `completeRelease`, which today acts only on a hold with a release requested, gains this as a second condition. The store is asked inside the poll's write transaction, by the hold's current id, so a request made while the poll was calling the provider is seen. The release happens exactly as a pending release completes today (HOLD-7): the last interval is metered, the hold is released as its owner, and `hold.released` is sent. While the setup is still reported, nothing happens and the row says the setup is released once it is gone.
- **Ticked, and the request fails, is cancelled, or never reports success:** nothing is released. The release needs both the service's `succeeded` and the provider no longer reporting the setup.
- A later request on the same hold replaces the undeploy as "the latest request", which withdraws the instruction.
- **Not ticked:** the developer keeps the hold. When the provider no longer reports the setup, the row shows Acquired and Deploy is offered again, because `can_deploy` follows the poll, not `deployed_at`. Metering continues as for any hold; the price is the rate-rule price as long as the service leaves the setup out of its weights report (see [Compatibility](#compatibility), "Weights").
- **The instruction does not expire.** The prune keeps the latest request of an active hold ([E](#e-data-model-and-migration)), so the hold is released also when the provider goes on reporting the setup for more than 90 days.
- Releasing by hand is unchanged in the API, for a deployed setup too. The page asks first while a deploy is starting or in progress ([H](#h-ui-states)).
- Nothing here calls `holds.Service.Release`, and `internal/deployments` releases nothing.

### A7. When the hold changes (DEP-20)

One store function, `CancelOpenDeploymentRequestsForHold`, runs inside the transaction of each of these and returns the rows it ended; the caller queues one `deployment_request.cancelled` per row after the commit, before any `hold.released` of the same change. A queued event cannot be taken back, so a cancel is announced only once it is certain; in the collector a later step of the poll's transaction can still fail. The event's `data.request` is built by `internal/deployform`, a leaf package that `internal/holds`, `internal/collector` and `internal/deployments` can all import.

| Change to the hold | Scheduled request | Due or in-progress request |
| --- | --- | --- |
| Released by the holder, by an admin (forced), by a service account, or by a pending release completing | cancelled, reason `hold_released` | cancelled, reason `hold_released` |
| Transfer accepted | cancelled, reason `hold_transferred` | cancelled, reason `hold_transferred` |
| Release requested while still deployed (pending release starts) | cancelled, reason `hold_releasing` | `due`: cancelled, reason `hold_releasing`, because it has not started. `in_progress`: left to run; the hold is still the holder's. |
| Transfer offered, declined or cancelled | unchanged | unchanged |

Closing a request that is already `in_progress` does not stop the service: it is told, and the guide says what it must do (stop if it can, otherwise finish and leave the setup as the report then shows it). *Decision taken here, marked REVIEW:* DEP-20 speaks only of scheduled requests, and owner decision 4 says a running request cannot be cancelled by its holder; the alternative is to refuse a release or a transfer while a request is in progress, which changes HOLD-2 and HOLD-10.

The transfer dialog opens from Setups and from My usage. On both it says, before the holder confirms, that the open request (named by its action and phase) is cancelled when the transfer is accepted. With the feature unused the function finds no row and nothing changes.

While a hold is active the prune never removes its latest request; once the hold has ended, that request is pruned like any other ([E](#e-data-model-and-migration)).

## B. The form

### B1. Definition (DEP-2, DEP-3, DEP-4)

One form serves the installation. It is a document replaced whole, as the rate rules are: `PUT /api/v1/admin/automation/form`. The body has `revision` beside `fields`; it is not part of the stored definition. Format version 1 of the definition:

```json
{
  "fields": [
    {"key": "channel", "label": "Channel", "type": "choice", "required": true,
     "choices": ["stable", "next"], "default": "stable", "help": "Which line to install."},
    {"key": "replicas", "label": "Replicas", "type": "choice", "required": true, "choices": ["1", "3"],
     "show_when": {"field": "channel", "any_of": ["next"]}},
    {"key": "build", "label": "Build", "type": "text", "required": true,
     "presets": [{"key": "latest_passed", "label": "Latest that passed checks"}],
     "default": {"preset": "latest_passed"}},
    {"key": "access_code", "label": "Access code", "type": "secret", "required": false},
    {"key": "keep_logs", "label": "Keep logs", "type": "checkbox", "default": false}
  ]
}
```

Rules checked on save; a refusal is 400 `validation` with one `field` such as `fields[2].show_when.field` and a message that names the field's label:

- `key` matches `^[a-z][a-z0-9_]{0,39}$` and is unique. `label` is 1 to 80 characters. `help` is up to 300. At most 50 fields.
- `type` is `text`, `choice`, `secret` or `checkbox`. A `choice` has 1 to 50 distinct values. Only `text` may have `presets`; preset keys follow the key pattern and are unique within the field.
- `default` fits the type: one of the choices; a string or `{"preset": key}` for text; a boolean for a checkbox. A `secret` has no default and no presets: Hourglass holds no secret (DEP-5).
- A `secret` with `required: true` is refused, with `field` such as `fields[3].required` and a message that names the field's label: a blank secret always means the service's default (DEP-5). The editor does not offer Required for a secret.
- `show_when` names one other field of type `choice` or `checkbox` and a non-empty `any_of` drawn from that field's values (`"true"` and `"false"` for a checkbox). It may not name its own field, a missing field, a `secret` or a `text` field, and the conditions may not form a loop.
- A form with no fields is valid and counts as saved.

A field is **shown** when it has no condition, or its controlling field is shown and its answer is one of `any_of`. A required checkbox must be ticked.

**Two admins cannot overwrite each other.** `GET /api/v1/admin/automation/form` and the answer to a save carry the saved form's `revision`, 0 when no form is saved. A save must send the `revision` it was made from; without one it is 400 `validation`, `field: "revision"`. When that is not the saved form's revision, nothing is saved and the answer is 409 `form_changed`: "The saved form has changed since you opened it." The comparison and the save are one write transaction, so of two saves made from the same revision one is refused.

The admin edits the list in the page and saves the whole form. Preview renders the unsaved list with the component the Deploy dialog uses, so the admin sees the form before developers do, also while the setting is on.

### B2. Answers

An answer says what kind of thing it is, so a preset can never be mistaken for typed text (DEP-3). `answers` is an object keyed by field key; each value has exactly one member:

```json
{"channel": {"choice": "next"}, "replicas": {"choice": "3"},
 "build": {"preset": "latest_passed"}, "access_code": {"secret": "..."}, "keep_logs": {"checked": true}}
```

`{"text": "latest_passed"}` is text that happens to equal a preset's key.

The server's rules, the same ones the dialog applies while the developer types (DEP-4):

- A shown, required field must have an answer; text is trimmed and must not be empty. A secret is never required ([B1](#b1-definition-dep-2-dep-3-dep-4)).
- A field that is not shown must have no answer. An unknown key is refused.
- The member must match the type; a choice must be in the list; a preset must exist.
- Text and secret answers are at most 500 characters. A blank or absent secret means "the service's default" and is not sent.
- A validation message never repeats a submitted value.

### B3. What a request keeps

A stored request keeps a snapshot of the form it was submitted with (`form_json`: each shown field's key, label, type, and the labels of its presets) and its answers with every secret replaced by `{"secret_given": true}` or `{"secret_given": false}`. Editing the form later changes neither (DEP-2). Both carry `format_version` 1 ([E](#e-data-model-and-migration)).

## C. The integration service

### C1. The submit call

**How it is delivered.** Hourglass still reaches the service only through a hook from the config file. A hook may now also implement one optional interface in `pkg/hourglass`:

```go
// DeploymentReceiver is implemented by a Hook that answers deployment requests.
type DeploymentReceiver interface {
    ReceiveDeploymentRequest(ctx context.Context, call DeploymentCall) (DeploymentAnswer, error)
}
```

- `DeploymentCall` holds `Test bool`, `Time`, the request, the user, the setup and the hold. `DeploymentAnswer` holds `Accepted bool`, `Message string`, `Fields map[string]string`. An error means the call was not delivered; a `*hourglass.ReceiverError{Reason, HTTPStatus, Detail}` gives the reason: `unreachable`, `timeout`, `certificate`, `status` or `invalid_reply`. `HTTPStatus` is set for `status` only.
- The bundled `webhook` hook implements it when its config says `deployment_requests: true`. At most one configured hook may be a receiver; two stop the start with an error that names both. With none, the setting cannot leave off.
- The call does **not** go through the event dispatcher. It is not an event type, the `types` filter does not apply to it, no other hook sees it, and nothing is written to `event_deliveries`. `internal/deployments` calls the receiver directly with a 30-second limit, on a context that a browser disconnect does not cancel.

**On the wire (webhook).** `POST` to the hook's `url`, signed with `X-Hourglass-Signature` as every webhook body is, with `X-Hourglass-Event: deployment_request.submit`:

```json
{
  "type": "deployment_request.submit",
  "time": "2026-12-29T18:40:00.000Z",
  "test": false,
  "request": {
    "id": 41, "replaces": null, "action": "deploy",
    "run_at": "2026-12-30T16:00:00.000Z",
    "release_when_deleted": false,
    "answers": {"channel": {"choice": "next"}, "replicas": {"choice": "3"},
                "build": {"preset": "latest_passed"}, "access_code": {"secret": "..."}}
  },
  "user": {"id": 2, "username": "alice", "email": "alice@example.com", "name": "Alice Example", "roles": ["developer"]},
  "setup": {"name": "lab-03", "labels": {"tier": "gold"}, "details": {"note": "sample"}},
  "hold": {"id": 7, "setup": "lab-03", "user_id": 2, "acquired_at": "..."}
}
```

`run_at` is `null` for now. A change is a new request whose `replaces` names the scheduled one it would replace; the service keeps both until the read shows which is open. A test request has `"test": true`, `request.id` 0, and `setup` and `hold` `null`.

**Where the id comes from.** The id is drawn before the call, because the service must be able to key what it keeps. It comes from `deployment_request_ids`, a table whose only column is an `AUTOINCREMENT` key: one committed insert per attempt. An id is therefore never reused, also not the id of a submit that was refused or timed out, and two submits at the same moment get different ids.

**The reply decides.** The service answers `200` with a JSON body:

```json
{"accepted": true}
{"accepted": false, "message": "Build 12 has not passed checks.", "fields": {"build": "Build 12 has not passed checks."}}
```

Anything else is "not delivered": a non-2xx status, no answer in 30 seconds, a connection or certificate failure, or a 2xx whose body is not this JSON. The body of such an answer is never read into a message: Hourglass reports the reason and the status code, nothing the far end wrote. *Decision taken here, marked REVIEW:* the decision is in the body, not in the status code, so a gateway's error page or a receiver written for the current guide, which answers 200 to everything, can never accept a request by accident.

**What the developer gets.**

| Outcome | Stored | Response |
| --- | --- | --- |
| Accepted | The request | 201 with the request |
| Refused | Nothing | 409 `deployment_refused`, `message` from the service (or "Automation did not accept this request."), `details.fields` with a message per field key. Keys that are not fields of the form are dropped. |
| Not delivered | Nothing | 409 `automation_unavailable`: "Automation is unavailable." For a deploy the dialog adds that the developer can deploy the setup themselves. The reason and status code are for admins: the test request's result (`http_status`) and the calls table, whose `message` for a call that ended with a status is Hourglass's own text, such as "HTTP 502". |

**The one gap, stated.** The service's "accepted" and Hourglass's stored row are two writes. If the 30 seconds pass after the service answered, or Hourglass stops between the two, the service has a request Hourglass does not. A shutdown cancels a call in flight (the call's context belongs to the process, not to the browser's request), and the submit ends as not delivered. The rules for the service, which the guide must state:

- **A request is real once the requests read lists it.** Before starting one, report it `in_progress` and start only if that report is accepted. A 404 within 2 minutes of accepting means "not stored yet": try again. A 404 after that means Hourglass does not have it.
- **Drop a request you accepted only when the read still does not list it 2 minutes after you accepted it.** Until then Hourglass may be about to store it.
- **Keep what you hold for a request, its secrets included, until the read no longer lists it** (after those 2 minutes) or you have reported its end.

When the checks fail after the service accepted, Hourglass queues `deployment_request.cancelled` for the new id, which was never open. It never sends one for a request that stands.

### C2. Events

Two new event types, on the ordinary background queue, delivered at most once like every other event, to every hook. `due` is queued inside the transaction that makes the request due, and `cancelled` after the commit of the change that cancels it. Write transactions are serialized, so `cancelled` can never be queued ahead of the `due` of the same request: a cancel that commits first leaves nothing to make due. A `due` whose transaction then failed is harmless, because the loop makes the request due again. A webhook marked `deployment_requests: true` always receives these two types, whatever its `types` filter says: a receiver that got the submit must be able to hear the rest.

| Type | When | `data` |
| --- | --- | --- |
| `deployment_request.due` | A scheduled request reaches its time. Not sent for a request submitted for now: the submit call said so. | `{"request": {...}}` |
| `deployment_request.cancelled` | A request is cancelled or closed ([A4](#a4-change-and-cancel-dep-12), [A7](#a7-when-the-hold-changes-dep-20)). | `{"request": {...}, "reason": "holder"}`; reasons `holder`, `admin`, `replaced`, `hold_released`, `hold_releasing`, `hold_transferred`, `not_stored` |

`data.request` is the request as the read of [C3](#c3-what-the-service-reads-and-reports) gives it: no secret, because Hourglass has none. The envelope's `user`, `setup` and `hold` are filled as for hold events. Neither event is sent while the feature has never been used, and none is sent for a test request. After the setting moves back to off they are still sent for requests made earlier, until the last of those ends. A service that misses either one loses nothing: the read is the authority.

### C3. What the service reads and reports

Two routes, each with its own scope (DEP-23). No existing account gains either.

**`GET /api/v1/integration/deployment-requests`**, scope `deployment_requests:read`.

```json
{
  "server_time": "2026-12-30T16:00:07.000Z",
  "mode": "on",
  "overdue_after_seconds": 600,
  "requests": [
    {
      "id": 41, "replaces": null, "action": "deploy", "phase": "due", "overdue": false,
      "run_at": "2026-12-30T16:00:00.000Z", "due_at": "2026-12-30T16:00:00.000Z",
      "created_at": "2026-12-29T18:40:00.000Z", "release_when_deleted": false,
      "answers": {"channel": {"choice": "next"}, "replicas": {"choice": "3"},
                  "build": {"preset": "latest_passed"}, "access_code": {"secret_given": true}},
      "status": null,
      "user": {"id": 2, "username": "alice", "email": "alice@example.com", "name": "Alice Example"},
      "setup": {"name": "lab-03", "labels": {"tier": "gold"}, "details": {"note": "sample"}},
      "hold": {"id": 7, "acquired_at": "..."}
    }
  ]
}
```

- `requests` is every open request and nothing else. A request the service holds that the read no longer lists has ended, subject to the 2 minutes of [C1](#c1-the-submit-call).
- `mode` is `testing` or `on`. While the setting is off the route answers 409 `not_configured`, which is how the service learns "off"; the one exception is that it keeps answering 200 with `"mode": "off"` while requests made earlier are still open, so they can run to an end (DEP-1, DEP-22).
- The response never includes balances, ledger entries, other settings or audit data. The query count is fixed whatever the number of requests.

**`POST /api/v1/integration/deployment-requests/{id}/status`**, scope `deployment_requests:write`.

```json
{"phase": "in_progress", "message": "Installing, step 3 of 5.", "observed_at": "2026-12-30T16:02:10Z",
 "resolved": {"build": "5.0.4-207"}}
```

Rules in [A5](#a5-status-dep-14-dep-15). Order of checks, as for the weights report (D53): token, scope, the setting, then the body. The stored status names the service account that sent it.

A service that receives no event at all can do the whole job: validate in the submit call, poll the read, report each `due` request `in_progress` (trying again on a 404 for 2 minutes), start it when that is accepted, and report the end (DEP-22).

## D. The setting, and what a user may do

### D1. The setting

`automated_deployment` is one key in the `settings` table with the values `off`, `testing` and `on`, kept outside the main `Settings` object as `manager_take_back` is. No row is written by an install or an upgrade, and an absent row reads as `off`. It is not part of `GET` or `PUT /api/v1/admin/settings`, so those two routes answer exactly as in `v1.9.0`.

- `PUT /api/v1/admin/automation/mode` changes it. Leaving `off` is refused with 409 `conflict` and a message that names what is missing: no saved form, no receiver in the config file, or both. Every change is audited (`automation.mode`, before and after).
- Testers are rows of `deployment_testers`. `POST /api/v1/admin/automation/testers` adds a person by sign-in email; `DELETE .../testers/{id}` removes one. Only an active SSO user with a role that can acquire can be a tester; anyone else is refused with the reason, because the feature could not apply to them. Each case has its own message: nobody with this email has signed in yet; the person cannot acquire setups; the built-in administrator cannot hold a setup; the person is already a tester. Each change is audited.

**Available to a user** means all of: a receiver is configured; a form is saved; the user is an active SSO user with a role that can acquire (the test `holds.AcquireRoleBlock` applies today), so never a manager-only user or the local admin; and the setting is `on`, or it is `testing` and the user is a tester. If the operator removes the receiver while the setting is not off, the feature is unavailable to everyone, the start logs a warning, and the admin page says what to do; requests already open still become due, can be read, reported on and cancelled, and cannot be changed.

### D2. What each route answers when the feature is not available to the caller

| Route | Not available to the caller |
| --- | --- |
| `GET /api/v1/deployment-form` | 409 `not_configured` |
| `POST /api/v1/setups/{id}/deployment-requests` | 409 `not_configured` |
| `GET /api/v1/deployment-requests/{id}`, `POST .../cancel` | 200 for the holder of an **open** request and for an admin; otherwise 409 `not_configured` |
| The two integration routes | 409 `not_configured` while the setting is off and no request is open |
| `GET /api/v1/setups`, `GET /api/v1/me/holds` | No new field anywhere, unless the caller's hold has an **open** request; then `can_change` is false and no new request can be made |
| Every `/api/v1/admin/automation/...` route | Works: these are the pages that set the feature up |

The refusal is the same message in off and in testing ("Automated deployment is not turned on."), so a developer who is not a tester cannot tell the two apart (DEP-27). A user with no role still gets 403 `no_role` first and learns nothing.

### D3. How the API says what applies (DEP-1, UI-5)

The UI shows a new action only where a response says it applies. `GET /api/v1/setups` gains one optional object per setup, `automation`, absent whenever it would be empty:

- On a **free** setup: `{"can_acquire_and_deploy": true}` when the feature is available to the caller and a deploy would pass the checks of [A2](#a2-who-may-ask-dep-6-dep-11-dep-18) on the setup's deployed state. The Acquire dialog offers "Acquire and deploy" only then, so nobody acquires a setup whose deployment is certain to be refused.
- On the caller's **own active hold**, when the feature is available to them or the hold has an open request:

```json
"automation": {
  "can_deploy": false, "can_undeploy": false, "form_revision": 7,
  "request": {"id": 41, "action": "deploy", "phase": "scheduled", "overdue": false,
              "run_at": "2026-12-30T16:00:00.000Z", "release_when_deleted": false,
              "message": null, "updated_at": "2026-12-29T18:40:00.000Z",
              "can_change": true, "can_cancel": true}
}
```

A request that succeeded and was confirmed ([A5](#a5-status-dep-14-dep-15)) also has `"confirmed": true`; the field is absent on every other request, never `false`.

`request` is the hold's latest request, open or ended, or `null`; when the feature is not available to the caller it is present only while open. A cancelled request also has `end_reason` (a reason of [C2](#c2-events)), so the row can say that an admin cancelled it; it is absent on every other request. The admin's text is not in this response: the details read it from the request's own route. `can_deploy` and `can_undeploy` are the checks of A2 short of the form and the service.

The holds of `GET /api/v1/me/holds`, which My usage and its Transfer dialog read, gain an optional `open_request` (`action`, `phase`, `run_at`), present only while the caller's hold has an open request, so that dialog can give the warning of [A7](#a7-when-the-hold-changes-dep-20). The same holds gain an optional `automation_available`, `true` on the caller's own active holds when the feature is available to the caller and absent otherwise, never `false`. With it and `open_request` My usage applies the badge rule of [H](#h-ui-states), and `open_request` tells it when Release must ask first.

Nothing is added to anyone else's hold (owner decision 7), to `/me`, to `/session` or to the integration state.

## E. Data model and migration

One migration file, `0012_deployment_requests.sql`, with five tables. One file because the runner is atomic per file: with two files, a failure in the second would leave a schema that `v1.9.0` refuses. It only creates tables and indexes: no existing table or column is dropped, renamed, rewritten or added to (DEP-30).

| Table | Columns |
| --- | --- |
| `deployment_form` | `id` (always 1), `revision` (one more on every save; a save names the one it was made from, [B1](#b1-definition-dep-2-dep-3-dep-4)), `format_version`, `definition_json`, `updated_by`, `updated_at`. No row means no form is saved. |
| `deployment_request_ids` | `id` (`AUTOINCREMENT`). One row per submit attempt; the source of request ids ([C1](#c1-the-submit-call)). |
| `deployment_testers` | `user_id` (primary key, references `users`), `added_by`, `added_at` |
| `deployment_requests` | `id` (from `deployment_request_ids`), `replaces`, `hold_id`, `setup_id`, `user_id`, `action`, `phase`, `run_at`, `due_at`, `release_when_deleted`, `format_version`, `form_json`, `answers_json`, `status_message`, `status_observed_at`, `status_received_at`, `status_service`, `resolved_json`, `confirmed_at`, `end_reason`, `ended_by`, `end_note`, `created_mode`, `created_at`, `updated_at`, `ended_at` |
| `deployment_calls` | `id`, `at`, `kind` (`submit`, `change`, `test`), `action`, `request_id`, `setup_name`, `user_id`, `outcome` (`accepted`, `refused`, `not_delivered`), `reason`, `message`, `duration_ms` |

- A partial unique index on `deployment_requests(hold_id)` where the phase is open enforces one open request per hold (DEP-11). A second index on `(phase, run_at)` serves the loop.
- `created_mode` records `testing` or `on`, for the counts of DEP-29.
- `confirmed_at` (`TEXT`, null, the store's time format) is the time of the first successful poll that agreed with a reported success ([A5](#a5-status-dep-14-dep-15)). Null means not confirmed, or not a success. The poll is its only writer, and it is never cleared.
- `deployment_calls` holds no payload and no answer; `message` is never the service's text: the row of a refused call says only that it was refused (D147, [F](#f-secret-answers)). For a call that ended with a status, `reason` is `status` and `message` is "HTTP 502" or the like, written by Hourglass; there is no column for the code. Rows older than 90 days, ended requests older than 90 days and id rows older than 90 days are removed by the daily prune that removes event deliveries (`deployment_requests.id` has no foreign key to the id table, and `AUTOINCREMENT` never hands a pruned number out again, so a request scheduled further ahead is unaffected); the admin page says that results and calls are kept for 90 days, which leaves out the one exception that follows.
- **The prune keeps the latest request of every active hold**, however long ago it ended: "release when deleted" is read from that row ([A6](#a6-undeploy-and-release-dep-18-dep-19)). "Latest" is by `created_at`, the time the request was stored, then `id`, as in the poll's own query, and a hold is active until it is released, pending release included. Once the hold has ended, or a later request exists, the next prune removes the row. Its call rows and id row are pruned as usual. A count or a "last result" can therefore include a request that ended more than 90 days ago.
- The setting is a row of the existing `settings` table.

**Format versions.** `deployment_form.format_version` covers `definition_json`; `deployment_requests.format_version` covers `form_json`, `answers_json` and `resolved_json`. Both are 1. `internal/deployform` decodes through one function per document that switches on the version, so a later release adds a case or converts at startup. A test loads a form and a request saved in format 1 from golden files.

**Failure.** The migration and its version row are one transaction. If it fails, the database is as it was at version 11, the process stops with `store: migration 0012_deployment_requests: ...`, and `v1.9.0` still starts on it. A second start applies nothing. A database newer than the binary is refused as today.

## F. Secret answers

A secret answer exists in three places only: the browser's memory while the dialog is open, the memory of the Hourglass process during one request, and the body of the one call to the receiver.

| Where it could leak | Why it does not |
| --- | --- |
| `event_deliveries` | The submit call is not an event and never reaches `events.deliver`. The two event types are built from the stored request, which has no secret. |
| Any hook that receives every event | Only the one hook marked `deployment_requests: true` gets the call. |
| `deployment_requests` | The answers are stored after secrets are replaced by `secret_given`. |
| `deployment_calls`, and every response | Only two things the service wrote are ever used: the decoded `message` and `fields` of a well-formed reply. In each, every secret value of that submission is replaced by `[redacted]` before the text is cut to length and shown to the person who typed the answers. Neither text is stored or logged: the row of a refused call says only that it was refused (D147). The body of a non-2xx or malformed answer is never used at all, and a receiver's panic is reported without its value, so a secret echoed there, whole, cut in half or JSON-escaped, has nowhere to go. |
| The audit log | Submitting, changing and cancelling one's own request are not audited. Admin entries (cancel, test request, form, mode, testers) carry no answers at all. A form definition holds no secret, because a secret field cannot have a default. |
| Logs | The request log records method, path, status and duration only. `internal/deployments` logs outcomes and ids, never a body or an answer. |
| Validation errors | A message never repeats a submitted value. |
| The UI | Secret inputs are `type="password"` with `autocomplete="new-password"`, live in component state only, and are cleared when the dialog closes. Each has a "Show" button: the value is readable on the developer's own screen from the press until it is pressed again, the request is sent or the dialog closes. It goes nowhere else. The details show "Given" or "Automation's default" per secret field. |

`TestDEP5_SecretValueAppearsNowhere` submits a deploy that is accepted, one that is refused by a receiver that echoes the secret in its message and in a field message, one answered with a non-2xx body that echoes the whole request, one that is not delivered, a change, and a test request, each with a known random value that contains `&`, `<` and `"`, and a second one long enough to straddle the cut. It then asserts the value is absent from every response body seen in the test and from every read route, from every column of every table and the raw bytes of the database file and its write-ahead log, from the captured log, and from everything a second hook that receives every event was given; and that the receiver did get it.

A status message the service sends later is outside this: Hourglass no longer knows the secret and cannot redact it. The guide tells the service never to put a secret in a message.

## G. Routes, scopes and errors

Fourteen new routes; the route table grows from 61 to 75.

| Route | Access | Purpose |
| --- | --- | --- |
| `GET /api/v1/deployment-form` | role | The form and its `revision`, for the Deploy dialog |
| `POST /api/v1/setups/{id}/deployment-requests` | role | Create, or change with `replaces`: `hold_id`, `form_revision`, `action`, `answers`, `run_at`, `release_when_deleted`, `replaces` |
| `GET /api/v1/deployment-requests/{id}` | role | The request with its snapshot, answers, status and resolved values, `created_at`, `due_at` once it is due, and for a cancelled one `end_reason` and, when an admin ended it, `end_note` (the admin's reason); holder or admin, anyone else 404 |
| `POST /api/v1/deployment-requests/{id}/cancel` | role | Holder; or admin with `reason` |
| `GET /api/v1/admin/automation` | admin | Everything for the setup page (DEP-29): the mode; the form (saved, number of fields, when); the receiver (configured, hook name); enabled service accounts holding both scopes (a disabled one does not count); whether a provider is configured; the last test request; testers, each with `name` and `email`; counts of testers' requests completed and failed; the latest 20 calls |
| `PUT /api/v1/admin/automation/mode` | admin | [D1](#d1-the-setting) |
| `GET`, `PUT /api/v1/admin/automation/form` | admin | [B1](#b1-definition-dep-2-dep-3-dep-4); audited `automation.form_replace` with before and after. Both answer with `revision`; a `PUT` sends the one it was made from and is 409 `form_changed` when another save came first |
| `POST /api/v1/admin/automation/testers`, `DELETE /api/v1/admin/automation/testers/{id}` | admin | Audited `automation.tester_add`, `automation.tester_remove`. Each refusal of [D1](#d1-the-setting) has its own message |
| `POST /api/v1/admin/automation/test-request` | admin, local admin included | Validates the answers, calls the receiver with `test: true`, stores a `deployment_calls` row, writes an audit entry (`automation.test_request`: who, when and the outcome, never an answer; D148) and stores nothing else. Always 200 with `{outcome, message, fields, reason, http_status, duration_ms}`, `http_status` only when `reason` is `status`: the outcome of a test is data, not an error. Needs a receiver and a saved form, in any value of the setting (DEP-28). |
| `GET /api/v1/admin/automation/requests` | admin | Every open request, and the last result per setup, which is its last ended request, leaving out one that was only changed (`replaced`, D146): setup, holder with display name, action, time, `due_at`, `updated_at`, phase, overdue, message, and for a cancelled one `end_reason` and `end_note` (DEP-16) |
| `GET /api/v1/integration/deployment-requests` | `deployment_requests:read` | [C3](#c3-what-the-service-reads-and-reports) |
| `POST /api/v1/integration/deployment-requests/{id}/status` | `deployment_requests:write` | [C3](#c3-what-the-service-reads-and-reports) |

New error codes, all additive: `setup_not_held` (409), `not_holder` (403), `hold_ended` (409), `request_open` (409), `form_changed` (409), `deployment_refused` (409), `automation_unavailable` (409), `request_ended` (409). `ErrorDetails` gains two documented keys: `fields` (an object of field key to message) and `reason`.

## H. UI states

The wording, layout and every empty, loading and failure state are set by the UX design pass (plan tasks 02 and 03) before any page is built. This section fixes what the pages must be able to show and where.

**Setups row, the caller's own hold, feature available.** This table is the one rule for what stands under the state badge; `UX.md` 2.2 gives its wording and has the same row numbers. "The status" is the phase, the service's message and when it was last updated (DEP-14). "Confirmed" is `confirmed` in the response, "Setup reported" its `deployed`. Neither the reported state nor a pending release changes the text: they decide the badge and the buttons.

| Row | The hold's latest request | Confirmed | Setup reported | Hold | Under the state badge |
| --- | --- | --- | --- | --- | --- |
| R1 | none, or cancelled by the holder or because a release was requested | - | either | either | nothing |
| R2 | cancelled by an admin | - | either | either | "Deploy cancelled by an admin" or "Undeploy cancelled by an admin" |
| R3 | scheduled | - | either | active | "Deploys Dec 30, 08:00 PST" or "Undeploys Dec 30, 19:00 PST"; for an undeploy with the release option also "Then releases the setup" |
| R4 | due | - | either | active | "Deploy starting" or "Undeploy starting"; when overdue, "Deploy overdue" or "Undeploy overdue", and "Was due Dec 30, 08:00 PST" for a request with a set time |
| R5 | in progress | - | either | either | the status |
| R6 | failed | - | either | either | the status |
| R7 | succeeded | no | either | either | the status, as "Deployed by automation" or "Undeployed by automation"; for an undeploy with the release option also "Releases when the setup is gone"; without a message and without that line, "Checking the setup", because every poll checks again |
| R8 | succeeded | yes | either | either | nothing |

A scheduled or due request never meets a hold that is pending release, because the start of the release cancels it ([A7](#a7-when-the-hold-changes-dep-20)). In R7 the status stays also when a later poll says otherwise; in R8 nothing comes back when the setup is changed by hand later. R6 stays until the next request, also when the holder has since deployed the setup by hand: the row then reads "Deployed" above "Deploy failed", its time and the reason (U16).

**Buttons of the same row:**

| Hold | Buttons |
| --- | --- |
| Pending release | none, as today |
| R3, R4, R5 | Transfer, Release |
| R7 with no successful poll since the report, and any row before the first successful poll since the start | Transfer, Release: neither Deploy nor Undeploy until the poll says what the setup is |
| Every other, setup not reported | Deploy, Transfer, Release |
| Every other, setup reported | Undeploy, Transfer, Release. After an undeploy with the release option, a new request withdraws the instruction. |

The page shows Deploy and Undeploy from `can_deploy` and `can_undeploy`, and works out neither.

- The status text under the badge is a button that opens the details, as the cost does (U1, amends D104).
- The State and action columns are wider when a setup in the response has `automation`, and Setup and Held by give up the room; every other user keeps today's widths (U1; these are widths D105 states). The widths are looked at in a browser before the row is built.
- Change and "Cancel deployment" are in the details dialog, not on the row; the status text and the cost both open it. The details gain a Deployment section for the holder: phase, time, message with "updated 1 min ago", the answers under the labels they were submitted with, resolved values, and "Given" or "Automation's default" for each secret. For a request an admin ended it says so, with the admin's reason (U4).
- The state badge of the caller's own hold that is not deployed reads "Acquired" when the row has an `automation` field, and "Acquired · deploying" only while a deploy request is due or in progress. My usage follows the same rule from `automation_available` or `open_request` on the hold (U3). Every other row keeps today's badge. *Decision taken here, marked REVIEW:* today every held, undeployed setup is labelled "Acquired · deploying", which is wrong beside a Deploy button and after an undeploy.
- Anyone else's hold, and every row for a user the feature is not available to, is exactly as today.
- My usage gains no action; Deploy and Undeploy are on Setups only. Its Transfer dialog gains the same sentence as on Setups, and its Release the same question, from `open_request`; its state badge follows the rule above.

**Dialogs** follow D101; each has a form, so a backdrop click does not close it.

- **Deploy**: the form in the admin's order; dependent fields appear and disappear as the controlling answer changes, keeping the other answers; a text field with presets is a radio group of the presets and "A specific value", and the text box shows only for the last; secret fields are masked, with the hint that blank means automation's default and a "Show" button that reveals that one field until it is pressed again (U7; also in Preview and the test request, which use the same component); "When": Now, or At a set time with a `datetime-local` input and the browser's zone named beside it. The submit button reads "Deploy now" or "Schedule deployment". A refusal shows the service's message at the top and each field message at its field, and keeps every answer.
- **Acquire**: when the free setup's `automation.can_acquire_and_deploy` is true the dialog adds one sentence and a second button, "Acquire and deploy". It acquires exactly as Acquire does; only on success does the Deploy dialog open for the new hold, under a line that says the developer now holds the setup whatever happens next. If acquiring fails, the error shows in the Acquire dialog as today and no form appears.
- **Undeploy**: "When", and the checkbox "Release lab-12 when it is deleted", unticked, with a sentence under it for each choice saying what the developer is charged afterwards.
- **Transfer**, from Setups and from My usage: one added sentence when the hold has an open request, worded for its action and phase ([A7](#a7-when-the-hold-changes-dep-20)).
- **Release**, from Setups and from My usage, asks "Release lab-05?" first, in a confirmation without a form, while the hold has a deploy that is due (overdue included, U11) or in progress, and says that automation may still finish it. Every other release stays one click (U2, DEP-19). **When the page showed an open request for the hold, it reads the hold again first** (U13, U15): `automation.request` in an open phase on Setups, `open_request` on My usage, whatever the action and the phase. Pressing Release then reads `GET /api/v1/setups` or `GET /api/v1/me/holds`, and the page goes by the answer. A deploy due or in progress: it asks. None: it releases without asking. The hold is already pending release: nothing is sent, and the row shows "Releasing". The hold has ended or is no longer the caller's, or the read fails: nothing is sent, and the page says so. **When the page showed no open request, Release is sent at once, exactly as today, with no read before it and no new message**; so is every release of a user the feature is not available to, who is shown no request, unless one made earlier is still open ([D2](#d2-what-each-route-answers-when-the-feature-is-not-available-to-the-caller)). The question is the page's; `POST /api/v1/holds/{id}/release` and every other route stay as they are.
- **A form that changed under an open dialog**: the submit answers `form_changed`; the dialog loads the form again, keeps the answers that still fit, and says so.

**Admin.** One new entry in the admin navigation, "Automation". The page has: who can use it (Off, Testing, On for everyone; moving to On asks for confirmation); the checklist of DEP-29 with what to do beside each item that is not ready; testers, with the counts; requests (DEP-16), where Overdue and Failed are badges and a scheduled or stuck request has Cancel with a required reason, as force release has, and the dialog says before the admin types that the holder sees the reason (U4); the latest calls. The form editor is a second page reached from the checklist, with Add field, Edit, reorder, Delete, Preview and "Send a test request". It offers no Required for a secret field (U5). When the form was saved by someone else since the editor loaded it, the save is refused, the changes stay on the page, and the admin can load the saved form (U8). The Service accounts page gains the two scopes with a hint each.

## Departures from the sample screens

| Screen | Departure | Why |
| --- | --- | --- |
| All | The screens' name for the service becomes "automation"; its "default" for a blank password becomes "automation's default". | Owner decision 8: nothing in the product names one customer's service. |
| 1 Setups | Rows for other people's holds show no request line ("deploying, step 3 of 5", "Undeploys today 7:00 PM, then releases"). | Owner decision 7. |
| 1 Setups | A deployed setup's row keeps Release: Undeploy, Transfer, Release. | Owner decision 6. The action column must take three buttons; the UX pass set the width (D105, U1). |
| 1 Setups | The status text under the badge is a button that opens the details. | U1: Change, Cancel and the reason are there, and nobody looks for them behind a price. Amends D104. |
| 3, 4, 5 Deploy | Each secret field has a "Show" button. | U7: a secret is typed once and never kept, so a slip would show only on the deployed setup. |
| 1, 6, 7, 8 | Times read "Dec 30, 08:00 PST", not "tomorrow 8:00 AM PST" or "today 6:42 PM". | The product has one date format, 24-hour and without relative days (`ui/src/lib/format.ts`). DEP-9's example wording is intent. |
| 3, 4, 5 Deploy | The hint under the secrets and the charging line are reworded; the placeholder of a secret field does not name whose default it is. | Owner decision 8. |
| 5 Refused | The banner says "Automation did not accept this request. Nothing was scheduled." and the service's own message. | Same. |
| 6 Scheduled | The single "Passwords" line becomes one line per secret field: "Given" or "Automation's default". | The form may have any number of secret fields, with any labels. |
| 8 Failed | As drawn. "Deploy again" is the Deploy dialog opened empty of secrets. | - |
| 9 Undeploy | The release checkbox starts unticked. | Owner decision 6. |
| 10, 11 Admin form | The column and the field that say where the key is sent are called "Key". "Is any of" is a set of checkboxes over the controlling field's values, not a text box; the controlling field can only be a choice or a checkbox. | Owner decision 8; a typed value that matches no choice would make a field that never shows. |
| 10, 12 Admin | One navigation entry, "Automation"; the form editor is a second page reached from it. | D96, D104: as few entries and controls as the work needs. |
| 12 Admin setup | "Service account · deploy-automation holds the scopes" lists every enabled account that holds both scopes. The page also has the requests table of DEP-16, which no sample screen shows. | Hourglass cannot know which account is the integration service. DEP-16 needs a place. |
| 13, 14 Test request | As drawn, plus "Not delivered" with its reason, which the samples show only in the calls table. | DEP-28. |

## Compatibility

- **Off after an upgrade.** No settings row is written. With the setting off, every existing route answers byte for byte as `v1.9.0` does: no field is added to `/setups`, `/me`, `/me/holds`, `/session`, `/admin/settings` or the integration state. The allow-list of added fields in the `v1.9.0` compatibility test is therefore empty, and every recorded-response assertion of the `d96a950`, `v1.1.0` and `v1.6.1` tests passes unchanged.
- **The fields added at the UX checkpoint, one by one** (U3, U4, U8, U10). Three are in a route `v1.9.0` has; all three are optional:

| Field | Route | While the setting is off |
| --- | --- | --- |
| `automation_available` | `GET /api/v1/me/holds` (in `v1.9.0`) | Absent: it is sent only when the feature is available to the caller. |
| `end_reason` in `automation.request` | `GET /api/v1/setups` (in `v1.9.0`) | Absent: while the feature is not available `request` is sent only while open, and an open request has no `end_reason`. |
| `confirmed` in `automation.request` | `GET /api/v1/setups` (in `v1.9.0`) | Absent, for the same reason: only a request that succeeded has it. |
| `created_at`, `due_at`, `end_reason`, `end_note` | `GET /api/v1/deployment-requests/{id}` (new) | No such route in `v1.9.0`. The holder gets 409 `not_configured`, except for a request that is still open. |
| `name`, `email` of testers; `revision` of the form; `http_status`; `due_at`, `updated_at`, `end_reason`, `end_note` and the holder's name in the request list | the admin routes (new) | No such routes in `v1.9.0`. They answer in every value of the setting, to admins only (DEP-1), so these fields are not absent while off. |

- **Existing tests that hold a fixed number, and are amended.** Each amendment only moves a count or a list forward and is safe for that reason: `internal/app/upgrade_v161_test.go` (schema version 11, "exactly three migrations after the fixture", "the new tables are those of `0009`"); `internal/app/upgrade_v110_test.go` ("exactly four migrations after the fixture", the list of new tables); `internal/store/store_test.go` (`TestSchemaColumnsMatchSpec`, `latestSchemaVersion`, the table count); `pkg/hourglass/hourglass_test.go` (the event table that mirrors the spec's); `internal/api/router_test.go` (61 routes); `internal/api/service_accounts_test.go` (`TestSVC3_`, `svcDesignRoutes`: seven scopes, seven routes); `ui/src/pages/admin-service-accounts/admin-service-accounts.test.tsx` (five scopes). No other existing assertion changes; a task that finds another stops and reports it.
- **Configuration.** One new optional key, `deployment_requests`, in the `webhook` hook's config. An existing config file starts the new version unchanged. Going back to `v1.9.0` means removing that key first, because an unknown key stops the start; `docs/deploying.md` says so.
- **Database.** Migration `0012` creates five tables and touches nothing else. There is no down migration; the way back is the backup taken before the upgrade.
- **API.** No route, parameter or response field is removed or renamed. Fourteen routes, eight error codes, two scopes and two `details` keys are added.
- **Events.** Two new event types. A webhook with no `types` filter receives them, but only once the feature is used; the guide already tells a receiver to ignore types it does not know. No existing payload changes.
- **Service accounts.** Two new scopes. Existing accounts and tokens hold neither.
- **Extensions.** `Hook` and the three other interfaces are unchanged. `DeploymentReceiver` is optional: a hook that does not implement it is never called for a request. The conformance suite gains `TestDeploymentReceiver`.
- **An integration service built against the current guide** keeps working in all three values of the setting. It is never called for a request unless the operator marks its hook as the receiver, and if they do so by mistake its plain 200 is "not delivered", not "accepted".
- **A hold with no request** (DEP-7) goes through no new code path except one query that finds no row when it ends.
- **Weights.** A reported weight applies whether or not a setup is deployed. "The acquired rate until deployed, the reported weight afterwards" (DEP-17) holds when the service reports a weight only while a setup is deployed. This is today's behaviour, not a change; the guide must say it where it describes undeploy.
- **The badge.** The one visible change for a user who has the feature and has made no request: their own undeployed hold reads "Acquired" instead of "Acquired · deploying", on Setups and on My usage ([H](#h-ui-states)). Nothing changes for a user without the feature.

## Changes by area

| Area | Change |
| --- | --- |
| `testdata/upgrade-v1.9.0/` | The fixture, recorded before anything else (DEP-30). |
| `internal/store/migrations` | `0012_deployment_requests.sql`. |
| `internal/store` | Queries for the five tables; `CancelOpenDeploymentRequestsForHold`; the holds awaiting release after an undeploy; the prune, which keeps the latest request of an active hold; the successes a poll can confirm, and setting `confirmed_at`. |
| `internal/deployform` (new, pure, a leaf) | The definition and its validation; who is shown; answer validation; stripping secrets; the snapshot; format versions; the request as events and the read give it. No database, no HTTP, and no import of `holds`, `collector` or `deployments`. |
| `internal/deployments` (new) | Availability; submit, change, cancel, test; the receiver call, redaction and the call log; the due loop (`Run`, `RunOnce`); status reports; the two events. It releases no hold. |
| `internal/settings` | `automation.go`: the mode, as `managers.go` holds `manager_take_back`. |
| `internal/holds`, `internal/collector` | The four hold-end writers and the start of a pending release call the store function inside their transaction and queue its events after the commit. The collector's poll confirms a reported success ([A5](#a5-status-dep-14-dep-15)) and releases a hold after a succeeded undeploy with the option ([A6](#a6-undeploy-and-release-dep-18-dep-19)); its prune removes old calls, ended requests and id rows. |
| `internal/auth` | The two scopes. |
| `pkg/hourglass` | `DeploymentReceiver`, `DeploymentCall`, `DeploymentAnswer`, `ReceiverError`; the two event types in `EventTypes()`. |
| `hooks/webhook` | `deployment_requests` in the config; the receiver: signing, the reply, the reasons, never a body in an error; the two event types pass its `types` filter. |
| `pkg/hourglasstest` | `FakeReceiver` (scripted answers, a gate for slowness, down); `TestDeploymentReceiver`. |
| `internal/app` | Find the receiver among the hooks and refuse two; start the loop; the runtime view. |
| `internal/api` | The fourteen routes; `automation` in `/setups`, `open_request` and `automation_available` in `/me/holds`; the error codes; the route table, contract, permissions and service-account tests. |
| `api/openapi.yaml`, `ui/src/api/schema.gen.ts` | All of the above. One task edits them at a time. |
| `ui/src/pages/setups`, `ui/src/pages/usage` | Row, Deploy and Undeploy dialogs, Acquire dialog, details section; the Transfer sentence, the question before Release, with the read before it where an open request is shown, and the badge rule on both pages. |
| `ui/src/pages/admin-automation` (new), `ui/src/components` | The Automation page, the form editor, the shared form renderer used by the Deploy dialog, Preview and the test request. |
| `ui/src/pages/admin-service-accounts`, `ui/src/shell` | Two scopes; one navigation entry. |
| `e2e/` | A scripted receiver that can accept, refuse, go down and ignore the due event; the scenario of DEP-25; the receiver flag in `config.integration.yaml`. |
| `tools/check_core_generic.sh` | A fifth rule: the distinctive keys of the owner's sample form may not appear in core. |
| `docs` | See [Documentation deliverables](#documentation-deliverables). |

Core tests, fixtures and golden files use neutral names (`channel`, `build`, `replicas`, `access_code`, `lab-03`, `tier=gold`). The owner's sample form appears only in the requirements document, in `e2e/` and in `docs/integrating.md`'s worked example.

## Tests

Every requirement has at least one test named after its id that fails when the requirement is broken. Go tests are `TestDEP<n>_...`; UI tests are `describe("DEP-<n> ...")` beside the page.

| Id | Test that fails when it is broken | Where |
| --- | --- | --- |
| DEP-1 | `TestDEP1_OffAfterInstallAndEveryRequestRouteAnswersNotConfigured` (calls each route directly as a developer and as a service account holding both scopes); `TestDEP1_ModeIsOffWithNoRow`; `TestDEP1_ModeChangeIsAudited`; `TestDEP1_ModeCannotLeaveOffWithoutFormAndReceiver`; `TestDEP1_OpenRequestsRunToAnEndAfterTheModeMovesBack`; `TestDEP1_ReceiverRemovedMakesTheFeatureUnavailable`; UI `DEP-1 no automation field, no new action` | `internal/api`, `ui/src/pages/setups` |
| DEP-2 | `TestDEP2_FormSaveNamesTheInvalidField`; `TestDEP2_FormChangeIsAuditedWithBeforeAndAfter`; `TestDEP2_RequestKeepsItsLabelsAndAnswersAfterAFormEdit`; `TestDEP2_FormSavedMeanwhileIsNotOverwritten` (two saves from one revision, a first save by two admins, a save without a revision); UI `DEP-2 fields in the admin's order`, `DEP-2 preview shows the unsaved form`, `DEP-2 a form saved meanwhile is not overwritten` | `internal/deployform`, `internal/api`, UI |
| DEP-3 | `TestDEP3_PresetAndTypedTextAreDistinctOnTheWire`; UI `DEP-3 text box only for a specific value` | `internal/deployform`, `hooks/webhook`, UI |
| DEP-4 | `TestDEP4_HiddenFieldIsRefusedAndNeverRequired`; `TestDEP4_ConditionOnItselfOrInALoopIsRefused`; UI `DEP-4 dependent fields appear and disappear without losing answers` | `internal/deployform`, UI |
| DEP-5 | `TestDEP5_SecretValueAppearsNowhere`; `TestDEP5_SecretReachesOnlyTheReceiver`; `TestDEP5_ReceiverEchoIsRedacted`; `TestDEP5_RequiredSecretIsRefusedAndNamed`; UI `DEP-5 secret is masked and blank means the default`, `DEP-5 Show reveals one secret until it is pressed again`, `DEP-5 the editor offers no Required for a secret` | `internal/api`, `internal/deployments`, UI |
| DEP-6 | `TestDEP6_OnlyTheHolderCanAsk` (free, someone else's, ended, an admin for the holder: four codes) | `internal/api` |
| DEP-7 | `TestDEP7_HoldWithoutARequestIsUnchanged` (the same hold lifecycle with the setting off and on gives the same events, and the same responses apart from the `automation` object on the caller's own row and `automation_available` on the caller's own holds); `TestDEP7_MyHoldsSayWhenTheFeatureIsAvailable` (absent while off, for a non-tester in testing, and on a released hold); UI `DEP-7 one badge rule on Setups and My usage` | `internal/api`, UI |
| DEP-8 | UI `DEP-8 acquire and deploy acquires first, then shows the form`, `DEP-8 a failed acquire never shows the form`, `DEP-8 closing the form leaves the hold` | UI |
| DEP-9 | `TestDEP9_PastTimeIsRefusedAtTheTimeField`; `TestDEP9_TimeIsStoredInUTC`; UI `DEP-9 zone is named and the button says which` | `internal/api`, UI |
| DEP-10 | `TestDEP10_FormIsCheckedBeforeTheReceiverIsCalled`; `TestDEP10_RefusalStoresNothingAndCarriesFieldMessages`; `TestDEP10_SlowOrUnreachableReceiverIsAutomationUnavailable`; `TestDEP10_LateAcceptStoresNothingAndItsReportIsNotFound` (the developer is refused, the id is never used again); UI `DEP-10 field messages at their fields, answers kept` | `internal/api`, UI |
| DEP-11 | `TestDEP11_OneOpenRequestPerHold` (two submits at once; a new one after each ending; `created_at` is the time of storing) | `internal/api`, `internal/store` |
| DEP-12 | `TestDEP12_HolderChangesAndCancelsOnlyWhileScheduled`; `TestDEP12_ChangeIsANewRequestValidatedAgain` (accepted, refused, not delivered, the old one due meanwhile, two changes at once: one request stands each time and the service is told which); `TestDEP12_CancelTellsTheService`; `TestDEP12_AdminCancelNeedsAReasonAndIsAudited`; `TestDEP12_HolderCancelsAnOverdueRequest`; `TestDEP12_AdminClosesARequestThatIsDueOrInProgress` (reason needed, audited, the service told); `TestDEP12_HolderReadsWhyAnAdminEndedTheRequest`; UI `DEP-12 the admin is told that the holder sees the reason`, `DEP-12 the details show the admin's reason` | `internal/api`, UI |
| DEP-13 | `TestDEP13_ScheduledRequestBecomesDueAtItsTime`; `TestDEP13_DueAtStartWhenTheTimePassedWhileDown`; `TestDEP13_OverdueTenMinutesAfterDueWithNoStatus` | `internal/deployments`, `internal/app` |
| DEP-14 | `TestDEP14_StatusIsShownToTheHolderAndToNoOtherUser`; `TestDEP14_ReportForAMissingOrEndedRequestHasItsOwnError`; `TestDEP14_ConfirmedAtIsSetOnceAndNeverCleared`; `TestDEP14_TheFirstPollThatAgreesConfirmsASuccess` (a deploy and an undeploy; not by a poll that disagrees, failed, or started before the report; also on a hold pending release; kept after the setup is changed by hand); `TestDEP14_SetupsSayWhyARequestEndedAndWhetherItIsConfirmed` (`end_reason` and `confirmed`, each absent where it does not apply); `TestDEP14_ReadOfOneRequestHasItsTimes` (`created_at`, `due_at`); UI `DEP-14 the row follows the table` (R1 to R8 of [H](#h-ui-states), each for a deploy and an undeploy, with the setup reported and not, on an active hold and, for all but R3 and R4, on one pending release), `DEP-14 the status text opens the details` | `internal/store`, `internal/collector`, `internal/api`, UI |
| DEP-15 | `TestDEP15_ResolvedValueAndFailureReasonAreShown` | `internal/api` |
| DEP-16 | `TestDEP16_AdminSeesOpenRequestsAndTheLastResultPerSetup`; `TestDEP16_ListNamesTheHolderTheTimesAndWhyARequestEnded`; UI `DEP-16 overdue and failed stand out` | `internal/api`, UI |
| DEP-17 | `TestDEP17_ARequestNeverChangesACharge` (two identical holds, one with a request that succeeds without any report: same samples, same ledger, same `deployed_at`); `TestDEP17_RateRuleUntilReportedDeployedThenTheReportedWeight` | `internal/collector` |
| DEP-18 | `TestDEP18_UndeployOnlyOnTheCallersDeployedHold`; UI `DEP-18 undeploy dialog` | `internal/api`, UI |
| DEP-19 | `TestDEP19_ReleaseWhenDeletedReleasesAtThePollThatNoLongerSeesTheSetup` (the setup shows Free, charging stops, `hold.released` is sent; nothing while still reported); `TestDEP19_AFailedUndeployNeverReleases`; `TestDEP19_OptionOffKeepsTheHoldAndOffersDeployAgain`; `TestDEP19_PruneKeepsTheLatestRequestOfAnActiveHold` (kept after 90 days and the hold still released once the setup is gone; an earlier request, and the latest one of an ended hold, are pruned); UI `DEP-19 option is unticked and says what each choice costs`, `DEP-19 release asks first only while a deploy is starting or in progress` (both pages, every phase of both actions, overdue included), `DEP-19 release goes by the hold as read again` (an open request is shown: a deploy that started or ended since the page loaded, a hold that ended, a failed read), `DEP-19 release with no request shown reads nothing first` (both pages: while the feature is off, and for a user with the feature on a hold with no open request; the release is the only call before the list is loaded again, as today) | `internal/api`, `internal/store`, `internal/collector`, UI |
| DEP-20 | `TestDEP20_ARequestEndsWithItsHold` (a table over the five ways a hold ends or moves, and the start of a pending release: scheduled and due cancelled, in progress left); UI `DEP-20 transfer dialog says the request is cancelled` | `internal/holds`, `internal/collector`, UI |
| DEP-21 | `TestDEP21_SubmitBodyAndSignature`; `TestDEP21_TestRequestIsMarked`; `TestDeploymentReceiver` (conformance) | `hooks/webhook`, `pkg/hourglasstest` |
| DEP-22 | `TestDEP22_ServiceThatGetsNoEventStillCarriesOutADueRequest` (including a first report that arrives before the request is stored and is tried again); `TestDEP22_ReadLeavesOutBalancesLedgerSettingsAndAudit` | `internal/api` |
| DEP-23 | `TestDEP23_EachNewIntegrationRouteHasItsOwnScope` (with the amended `TestSVC3_`); the permissions matrix with all fourteen routes for every principal; `TestDEP23_UpgradedAccountsHoldNoNewScope` | `internal/api` |
| DEP-24 | `TestDEP24_NothingOfTheV190ContractIsRemoved`; `TestDEP24_V190ResponsesAreUnchangedWhileOff` | `internal/api` |
| DEP-25 | `TestDEP25_WholePathWithAScriptedService` (Go, in `./ci.sh`, neutral form); steps D1 to D14 of `e2e/browser/tests/integration.spec.ts` (the owner's sample form, in a browser) | `internal/api`, `e2e/` |
| DEP-26 | No unit test: in plan task 23 an agent that wrote none of it builds a minimal service from `docs/integrating.md` alone and carries out one request against the real server, re-runs every example, and checks each list against the code. | plan |
| DEP-27 | `TestDEP27_NonTesterGetsExactlyWhatOffGives` (responses compared byte for byte); `TestDEP27_TesterChangesAreAudited`; `TestDEP27_TestersAreNamedAndEachRefusalSaysWhy`; `TestDEP27_TestingToOnNeedsNothingElse` | `internal/api` |
| DEP-28 | `TestDEP28_TestRequestStoresNothingAndNeedsNoHold`; `TestDEP28_OutcomesAcceptedRefusedAndEachNotDeliveredReason`; `TestDEP28_FailedCallCarriesItsStatusCode` (in the result, and as the `message` of the stored call); `TestDEP28_WorksForTheLocalAdminInEveryMode` | `internal/api`, `hooks/webhook` |
| DEP-29 | `TestDEP29_StatusNamesEachMissingItem`; `TestDEP29_DisabledAccountDoesNotCount`; UI `DEP-29 each item says what to do` | `internal/api`, UI |
| DEP-30 | `TestDEP30_V190DatabaseUpgradesAtStartAndKeepsEveryRow`; `TestDEP30_FailedMigration0012LeavesTheDatabaseAsItWas`; `TestDEP30_SecondStartAppliesNothing`; `TestDEP30_Migration0012OnlyAdds` (the schema of every `v1.9.0` object is unchanged); `TestDEP30_FormatOneFormAndRequestStillLoad`; the existing `TestUPG1_`, `TestUPG4_` and `v1.1.0` tests, unchanged apart from the counts listed under Compatibility | `internal/app`, `internal/store`, `internal/deployform` |

Criteria that the names above could miss, and the test that must assert each: no new event while off and unused (`TestDEP1_Off...`); refused while pending release, before the first good poll, and between a success and the next poll (`TestDEP6_`, `TestDEP18_`); two submits at once and a submit after a timed-out one get different ids (`TestDEP11_`); the service is told, with the right reason, on every cancel and at the due time, and `cancelled` is never queued ahead of `due`, and never for a change that rolled back (`TestDEP12_CancelTellsTheService`, `TestDEP13_`, `TestDEP20_`); a new request is accepted after a failure (`TestDEP15_`); a failed undeploy leaves the hold and shows the reason (`TestDEP18_`); a request whose hold ended is never in the read (`TestDEP20_`); the row and the details show the time (UI `DEP-9`); the counts, the latest calls and the accounts holding both scopes (`TestDEP29_`); a manager-only user and the local admin get no `automation` object with the setting on (`TestDEP1_`); a form changed under an open dialog (`TestDEP2_FormChangedIsItsOwnRefusal`).

How two of them work:

- **The failed migration.** `0012` only adds, so it cannot be made to fail by planting bad rows as the `0009` test does. The test plants, in a copy of the `v1.9.0` fixture, an index with the name of the last object `0012` creates. The migration fails at its last statement; the test asserts that the error names `0012_deployment_requests`, that none of the earlier tables of `0012` exist, and that `sqlite_master`, every row and the schema version are as before.
- **"The earlier release still starts"** cannot be a test in `./ci.sh`, which has no `v1.9.0` binary. The test above proves the database is untouched; the independent verification of the migration (plan task 06) starts the released image `ghcr.io/panset/hourglass:v1.9.0` on that database.

## Documentation deliverables

1. **`docs/integrating.md`.** A sixth job, "Carry out deployment requests": what an admin sets up first; the receiver flag; the submit call with its body, signature and the reply that decides; the two events; the read and the status report with every refusal; the two scopes; a worked example with the owner's sample form. It must say: a request is real once the read lists it; key everything by `id`, and keep a change (a new id with `replaces`) beside the request it replaces until the read shows which one is open; a request missing from the read has ended; keep a secret only until the request ends and never put one in a message; a plain 200 is not an acceptance; report a weight only while a setup is deployed; `not_configured` means the admin setting is off; report `in_progress` before starting and start only if it is accepted; drop an accepted request only when the read still lacks it after 2 minutes, and treat a 404 on a report within those 2 minutes as "try again"; `request_ended` after a retried final report means it arrived. **The guide's present rules "deploy on `hold.acquired`" and, in its Reconcile table, "held, not deployed: deploy it" are replaced for a service that carries out requests**: such a service deploys only a request, otherwise it would deploy before the form is filled in, again after a cancel, and again after an undeploy that keeps the hold. Every example is run against the real server. The file stays self-contained.
2. **`docs/extending.md`.** The two event types in the event table; `DeploymentReceiver`; the `deployment_requests` key of the webhook hook; that the submit call is not an event and is never stored.
3. **`docs/deploying.md`.** The setting and its three values; the receiver key; the two scopes; what is stored and for how long, with the one exception to the 90 days ([E](#e-data-model-and-migration)); the upgrade entry for the release that ships this work (migration `0012`), with the backup to take first, that a newer database is refused, and that the receiver key must be removed before going back.
4. **`README.md`.** One paragraph where it lists features; the "out of scope" line about automation now points at the feature.
5. **`docs/decisions.md`.** D124 onward: the owner's decisions, each decision taken during the work, and a last row listing the edits the source of `docs/SPEC.md` needs. `docs/SPEC.md` is not edited.
6. **`docs/ui-notes.md`, `docs/progress.md`.** As earlier work did.

Edits the spec's source needs, as known at design time (the last documentation task completes the list): the "Lifecycle of a hold" paragraph that says automated deployment is a hook; the event table (two types); EXT-1 and EXT-6 (the optional receiver, and a call that is not an event); the Roles and permissions table (ask for a deployment: holder only; set up automation: admin); the settings table; the data model (five tables); the HTTP API table (fourteen routes, two scopes); "Out of scope for v1" (reservations stay out; automation is no longer only a hook); requirements DEP-1 to DEP-30.

## Task order

The plan with its task cards is `.orchestrator/deployment-requests/PLAN.md`. In short: record the `v1.9.0` fixture; UX design and its review, in parallel with the backend; migration and store, then the upgrade tests, then an independent verification of the migration; the form; the receiver and the test request; the setting and testers; requests; schedule, events and the service's routes, then an independent verification of the secrets; hold changes and undeploy; what the API reports and the full permissions matrix, then an independent verification of the permissions; the admin pages and the developer pages; the Go scenario and the browser scenario, then an independent verification of the whole; the documentation of DEP-26 last. Two tasks never edit `api/openapi.yaml` or the generated types at the same time. Only the orchestrator commits.

## Release

The work is done on a branch, `deployment-requests`, cut from `main`. Before anything is merged: `./ci.sh`, `e2e/run.sh both` and `e2e/run.sh integration` pass; the independent verification of the whole (plan task 20) has no open finding; the documentation check (task 23) has passed. The plan stops there. The version number, the merge, the tag and the push are the owner's: the tag publishes the images customers pull as latest.

## Open points for the owner

Each has a default the build follows unless the owner says otherwise. The first seven are decisions taken in this design and marked REVIEW in `docs/decisions.md`. The design was reviewed independently before it was handed over (`.orchestrator/deployment-requests/design/D5-design-review/RESULT.md`); what the review changed is in `.orchestrator/deployment-requests/DECISIONS.md`.

| Point | Default |
| --- | --- |
| The service's decision is in the body of a 200, not in the status code. | Kept: a service that answers 200 to everything cannot accept by accident. Say if a 4xx should mean "refused". |
| The holder can cancel a request that is due and overdue. | Kept: otherwise a service that never starts a request blocks the hold. |
| An admin can close a request that is due or in progress, with a reason. | Kept: nothing else frees a hold whose service died mid-way. It does not stop the service. |
| The undeployed badge on the caller's own hold reads "Acquired" once they have the feature. | Kept, and closed for My usage: the owner chose one rule for both pages (U3). "Acquired · deploying" beside a Deploy button is wrong. Say if the badge should change for everyone, or for no one. |
| Releasing or transferring a hold closes a request that is already in progress, and the service is told. | Kept: a request cannot outlive its hold. The service may still be working on the setup when the next holder gets it. Say if a release or a transfer should instead be refused while a request is in progress. |
| "Release when deleted" needs both: the service's `succeeded`, and the provider no longer reporting the setup. | Kept, because DEP-19 also says a failed undeploy must not release. If the service deletes the setup and dies before reporting, the hold stays until the holder releases it or an admin closes the request. Say if the setup disappearing should be enough. |
| The `v1.9.0` fixture is recorded from the source at the tag with the in-process recorder, as every earlier fixture was, and then checked against the released image. | There is no released binary, only container images, and the image has no movable clock, so it cannot write several ledger periods or a reproducible file. Say if the database must be written by the image itself. |
| A receiver over plain `http` is accepted, as hooks are today. | `docs/deploying.md` says to use `https`. Say if a receiver with an `http` URL and a form with secret fields should be refused. |
| A service that today deploys every hold on `hold.acquired` cannot tell a tester's hold from anyone else's while the setting is testing. | The guide tells such a service to deploy only on request from the moment it becomes the receiver; during testing, people who are not testers deploy by hand. Say if the read should list the testers so the service can keep its old rule for everyone else. |
| An in-progress request has no time limit. | It stays open until the service reports, the hold ends, or an admin closes it. |
| Ended requests and the call log are kept 90 days. | Closed by the owner (U9): the same as event deliveries, except that the latest request of an active hold is kept. "The last result for each setup" is therefore empty for a setup untouched for 90 days, unless its hold is still active. |
| Deploy and Undeploy are on Setups only, not on My usage. | Fewer places to keep in step. |
| With no provider configured, nothing is ever "deployed", so Undeploy is never offered. | The admin page says so. The feature is meant for installations that report deployments. |

## Found in the requirements

Places where two criteria pulled against each other or could not be tested as written, and how the design reads them. **All are resolved:** on 2026-12-29 the owner asked for them to be settled, and each criterion was reworded in the requirements to the reading in the last column (the requirements' "Revisions" table; D137). The table is kept as the record of why.

| Where | Problem | Reading |
| --- | --- | --- |
| DEP-14, criterion 3 | Says other users see that a request exists and when. The owner's answer to assumption 7 is that they see nothing. | The owner's answer wins; the test asserts another user's response is unchanged. |
| DEP-1 against DEP-1 and DEP-22 | "Every route that reads a request answers `not_configured` while off", yet open requests "can still be cancelled" after the setting moves back, and the service's read "tells the service whether the feature is off". | Off with no open request: 409 for users and service accounts, and the 409 is how the service learns "off". Off with requests still open: those requests can be read, cancelled and reported on. Admin setup routes always work. |
| DEP-17 against DEP-19 | "A status of succeeded does not stop charging", yet with the release option the hold is released after the undeploy. | The status releases nothing. The poll that no longer sees the setup releases the hold, as it completes a pending release today. |
| DEP-19, criteria 2 and 4 | "When the setup is no longer reported deployed, the hold is released", and "with a failed undeploy, the hold is not released". The first alone would release a hold whose undeploy failed half-way. | Both conditions: `succeeded`, and no longer reported. |
| DEP-1, criterion 3 | "Every route that reads a request answers `not_configured`" would also stop an admin seeing the requests still open after moving the setting back. | An admin's read of one request and `GET /api/v1/admin/automation/requests` always answer. |
| DEP-1, criterion 3 | "No new event is sent" while off, yet requests made earlier must still run to an end and the service must be told. | `due` and `cancelled` are still sent for requests made before the setting moved back, and for no other. |
| DEP-20 with assumption 4 | A running request "cannot be cancelled", and DEP-20 names only scheduled requests, but a request cannot belong to a hold that has ended. | A due or in-progress request is closed with its hold and the service is told (REVIEW). |
| DEP-17, criterion 3 | Calls "rate-rule price until deployed, reported weight afterwards" today's behaviour. Today a reported weight applies by name whether or not the setup is deployed, and the guide tells a service to report every setup. | True only when the service reports a weight for deployed setups only. The test pins that case and the guide says it. |
| DEP-7 against DEP-19 and sample screen 1 | "A hold with no request behaves as today in every page", but today's badge for it is "Acquired · deploying", and DEP-19 wants "Acquired". | One stated exception: the caller's own badge, when they have the feature. |
| DEP-10 against DEP-14 | On accept the developer "sees it as in progress", but only the service's report makes a request in progress. | A request for now is `due` and reads "Starting" until the first report. |
| DEP-10 | "When the service accepts, the request is stored" cannot be made atomic across two systems. | C1 states the gap and the rule that closes it from the service's side. |
| DEP-5 | "Appears in no log line" can be tested for Hourglass's own log only. A service that sends a secret back later in a status message cannot be caught, because Hourglass no longer knows the value. | Echoes at submit are redacted and tested; the rest is a rule in the guide. |
| DEP-12 with assumption 4 | A request that is due or in progress and whose service has died has no way out. | The two REVIEW points on cancelling when overdue and closing by an admin. |
| DEP-13, DEP-25 | "At the set time" and "move the clock": nothing in the product runs at a time, and the end-to-end clock moves the product's clock but not its timers. | Due within 10 seconds of real time after the clock passes `run_at`. |
| DEP-28 | "Once a receiver is configured" leaves out that a test needs a saved form to fill in. | A receiver and a saved form, which may be empty. |
| DEP-29 | "Whether a service account holds the scopes" cannot say whether that account is the integration service. | Lists every enabled account that holds both. |
| DEP-30 | "The earlier release still starts" needs a `v1.9.0` binary, which `./ci.sh` does not have; "recorded by the latest release" assumes a binary that was never published. | See Tests and the fixture point above. |
| DEP-9 | The example "Deploys tomorrow 8:00 AM PST" matches no date format the product has. | The product's format, with the zone named. |
| DEP-26 | A document being good enough to build from is not a test. | A verification task builds a minimal service from the file alone, runs the examples and checks the lists. |
