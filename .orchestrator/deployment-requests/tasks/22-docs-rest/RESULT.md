# Task 22: the other documents, the decision rows and the spec-source edits

Status: **done**. Date: 2026-12-31. The five documents are written and checked against the code; the two lists below are ready to paste.

## Where each item is

| Item (design "Documentation deliverables", the amendment, the brief) | Place |
|---|---|
| Two event types, their data and order | `docs/extending.md`, "Events": two table rows, two notes |
| `DeploymentReceiver`, `ReceiverError` with `HTTPStatus`, the call is not an event and is never stored | `docs/extending.md`, "Receive deployment requests" |
| `deployment_requests` key of the webhook hook | `docs/extending.md`, "The webhook hook" and "Bundled extensions" |
| The fake and the conformance test | `docs/extending.md`, "Test an extension" |
| Shutdown order (corrected) | `docs/extending.md`, "`hourglass.Options`" |
| The setting, the receiver key, 30 seconds, one receiver, test request audited, refusal text not kept, a call cut short by a shutdown, a removed provider | `docs/deploying.md`, "Automated deployment requests" |
| Seven scopes, none granted by the upgrade | `docs/deploying.md`, "Service accounts" and the upgrade entry |
| Migration `0012`, backup first, newer database refused, receiver key removed before going back, off after the upgrade, "client went away" | `docs/deploying.md`, "Upgrading to automated deployment requests (migration 0012)" |
| What is kept and for how long, with the exception | `docs/deploying.md`, "Data retention" |
| The two known limits | `docs/deploying.md`, "Known limits" |
| One feature paragraph, the out-of-scope line, the document list | `README.md` |
| The admin page, the form editor, the two scopes; "Show", the Release question and the status text as a way into the details were there already (17b) | `docs/ui-notes.md`, the two "Automated deployment" sections |
| The record of the work | `docs/progress.md`, "Automated deployment requests" |

## Evidence

| Statement | Code |
|---|---|
| Two event types, last in `EventTypes()`, not vetoable | `pkg/hourglass/events.go:23-24`, `:44-45`, `:51` |
| Event data: the request, no secret value; the reasons | `internal/deployform/request.go:19`, `:28-170`; `internal/store/deployments.go:43-48` |
| `cancelled` before `hold.released`; after `hold.releasing` | `internal/holds/holds.go:169-175`, `:522-528`; `internal/collector/collector.go:783-797` |
| The receiver's interface, types, reasons; `Detail` never used | `pkg/hourglass/deployment.go:12-112`; `internal/deployments/deployments.go:190-212` |
| At most one receiver, else no start | `internal/deployments/deployments.go:40-55`; `internal/app/app.go:89-91` |
| 30 seconds, not configurable; ends at shutdown and not with the browser | `internal/deployments/deployments.go:23`, `:74-77`, `:168`; `internal/deployments/requests.go:213` |
| 500 characters, default refusal text, unknown keys dropped, texts of an accept ignored | `internal/deployments/deployments.go:25`, `:29`, `:136-157` |
| A panic is `invalid_reply`; any other error `unreachable` or `timeout` | `internal/deployments/deployments.go:173-212` |
| The call's row and log line hold no text of the service | `internal/deployments/deployments.go:212-245` |
| Webhook: key, any 2xx, 64 KiB, signing, events past `types`, status only in their errors | `hooks/webhook/webhook.go:69`, `:139-141`, `:183-196`, `:204-260` |
| Conformance suite and fake | `pkg/hourglasstest/conformance.go:420-520`; `pkg/hourglasstest/fakes.go:239-307` |
| Shutdown order | `internal/app/app.go:336-370` |
| The setting: values, absent is off | `internal/settings/automation.go:17-33`, `:56` |
| Who has the feature; leaving off needs the form and the receiver; the start warning | `internal/deployments/availability.go:58-111`, `:245-255` |
| Seven scopes; an account with both is needed | `internal/auth/service.go:50-57`; `internal/deployments/availability.go:21-25` |
| Audit entries | `internal/api/admin_common.go:34-41`; `handlers_automation.go:110`, `:228`, `:387`, `:429`, `:458`; `internal/deployments/requests.go:504-517` |
| The schedule runs whatever the setting, every 10 seconds, first at start | `internal/deployments/schedule.go:13-33` |
| Release by the poll; no provider counts as gone; a failed poll releases nothing | `internal/collector/collector.go:436`, `:577-593`, `:765-797` |
| "Not known" until the next successful poll, by setup | `internal/deployments/requests.go:406-419` |
| Without the feature only an open request can be read | `internal/deployments/requests.go:427-450` |
| 90 days, and the exception | `internal/store/deployments.go:577-617`; `internal/collector/collector.go:222` |
| Migration: five tables, two indexes; one transaction; newer database refused | `internal/store/migrations/0012_deployment_requests.sql`; `internal/store/store.go:276`, `:284-296` |
| v1.9.0 refuses the unknown key | `git show v1.9.0:hooks/webhook/webhook.go`, line 82 (`DisallowUnknownFields`) |
| Fourteen routes (61 to 75 operations), eight codes | `api/openapi.yaml`; `internal/api/apierr/apierr.go:47-54` |
| `automation`, `open_request`, `automation_available` | `internal/api/handlers_user.go:898`; `user_views.go:70-71`; `handlers_deployments.go:254-317` |
| "client went away" at info | `internal/api/helpers.go:143-155` |
| The admin page and its cards | `ui/src/pages/admin-automation/index.tsx:57-67`, `:75-180`, `:188-262`; `RequestsCard.tsx:43`, `:68`, `:82-89`, `:111`, `:196` |
| The editor | `ui/src/pages/admin-automation/editor.tsx:93`, `:170-221`, `:249-260`; `FieldDialog.tsx:124`, `:204-222`; `ui/src/shell/leaveGuard.ts:1-30` |
| Navigation; 60 seconds | `ui/src/routes.tsx:28-30`; `index.tsx:31-32`; `ui/src/hooks/usePolling.ts:5` |
| Figures in `docs/progress.md` | `tasks/20-verify-whole/RESULT.md` and the job's `DECISIONS.md` entry for task 20; not run again by me |

## Rows for `docs/decisions.md`

Ten rows, all **REVIEW**: the owner has seen none of these points.

| D150 | 2026-12-30 | **REVIEW. Rules of the deployment form that the design does not give.** (a) At most 50 presets on a text field, a preset label of 1 to 80 characters, a choice or a default text of at most 500, and no blank choice. (b) A shown checkbox with no answer counts as not ticked, so a field shown for "not ticked" is shown and can be required; the service and the stored request get no answer for it. (c) Blank text in an optional field is no answer, a secret of only spaces is blank, and a hidden field may carry no answer at all. (d) An invalid form is refused as invalid (400) even when it was made from an old revision (409 otherwise). (e) Saving an unchanged form is a save: it advances the revision and writes an audit entry. | The design is silent on each. The limits equal those it gives for labels and answers. | agent |
| D151 | 2026-12-30 | **REVIEW. What counts as an answer of the integration service.** (a) The webhook hook reads the decision from the body of any answer from 200 to 299; the design names 200 in one sentence and any 2xx in the next. (b) A body over 64 KiB, or a receiver that panics, is `invalid_reply`; a call cut short by a shutdown is `timeout`; an error of a compiled-in receiver that names no known reason is `timeout` when the time is up and `unreachable` otherwise. (c) The message and fields of an accept are ignored, and a refusal without a message reads "Automation did not accept this request." (d) Each text shown is cut at 500 characters, a field key the form does not have is dropped, and a text that repeats the webhook's signing secret is replaced whole by `[redacted]`. | Five reasons were designed, and every way a call can end has to be one of them. A 2xx is what the hook counts as success for every event. | agent |
| D152 | 2026-12-30 | **REVIEW. The setting and the testers, where the design is silent.** (a) The form and the receiver are checked only when the setting leaves off; with the receiver gone, testing to on is accepted and nobody gets the feature. (b) Setting the value it already has answers 200 and writes no audit entry. (c) An email that two active people share cannot be made a tester. (d) A tester who can no longer acquire stays on the list, without the feature, until removed. (e) The testers' figures count every request made while the setting was testing. | (a) follows the design's words "leaving off". (c) is the rule for the transfer of a hold. | agent |
| D153 | 2026-12-30 | **REVIEW. Submit, change and cancel, where the design is silent.** (a) When the feature is turned off during the call, an accepted request is not stored and the service gets `deployment_request.cancelled` with `not_stored`. (b) `not_stored` is sent only when the row is known to be absent; if the database cannot be read nothing is sent, and the service finds the request missing from the read. (c) Why automation was unavailable (`details.reason`) is given to admins only. (d) An admin who holds the setup cancels as its holder unless they give a reason; a reason from anyone else is refused. (e) Change is offered only while the action still fits the setup, so not after a scheduled setup was deployed by hand; Cancel still is. | (a) and (b): the service must never be left with a request Hourglass does not have, nor told to drop one that stands. (e): the change would be refused. | agent |
| D154 | 2026-12-30 | **REVIEW. After a success, "not known yet" belongs to the setup and not to the hold.** Until the next successful poll neither Deploy nor Undeploy is offered or accepted for that setup, also for a new holder, who can therefore tell that a request of the holder before them has just succeeded. | What is not known is whether the setup is deployed, and that does not depend on who holds it. It lasts at most one poll interval while polls succeed. | agent |
| D155 | 2026-12-30 | **REVIEW. Rules for a status report.** (a) The answer to a report is only `id`, `phase`, `observed_at` and `received_at`. (b) `message` is optional, also for `failed`; a report without one clears the message before it. (c) `resolved` replaces the values reported earlier and keeps them when absent; a value has at most 500 characters. (d) The body is checked before the request is looked up, so a bad body for a missing request is a 400. | (a) Returning the request would show an account with only the write scope what the read scope guards. | agent |
| D156 | 2026-12-30 | **REVIEW. "Release when deleted" at the edges, and the order of events.** (a) With no provider configured no setup is seen, so a succeeded undeploy with the option releases at the next poll; this can happen only when the provider is removed from the config file after the undeploy was asked for. (b) A success reported while a poll runs can release in that poll; the request then ends unconfirmed. (c) `hold.releasing` comes before the `cancelled` of the request that a pending release ends. (d) An event that cannot be built is logged and left out, and the change stands. | (a) is how a pending release completes today. (c) `hold.releasing` is queued inside the transaction (D60) and `cancelled` after it (D133). | agent |
| D157 | 2026-12-30 | **REVIEW. A request that failed only because its client went away is logged as `client went away` at info, on every route.** It was `request failed` at error. A failure met after the client left is still an error, and the response is unchanged. | The submit waits up to 30 seconds, so people will close the page, and that is no fault of the server. One function writes the errors of every route. | agent |
| D158 | 2026-12-30 | **REVIEW. A request that ends while the feature is off is not shown to its holder.** The holder sees an open request and can cancel it; once it ends, a failure included, only the admins see it, on the Automation page. The same holds for someone who stops being a tester. | Follows from DEP-1 and DEP-27: without the feature nothing of it shows but an open request. Known limit in `docs/deploying.md`. | agent |
| D159 | 2026-12-30 | **REVIEW. Screens of automated deployment, where the UX document is silent or was departed from.** (a) While the setting is off, the admin's Requests card shows only when it has rows or an error. (b) That table shows the service's message without "Automation:" before it, unlike the holder's pages. (c) When the answer to a submit was lost, closing the dialog never says that nothing was requested. (d) "Deploy again, or release it" is left out when Deploy is not offered. (e) A refresh also announces "succeeded", "overdue" and "cancelled by an admin" for the viewer's own request. (f) A holder who lost the feature with a request open sees the new badge and column widths until it ends. (g) Changing an undeploy starts with the release option as the request has it; a new one starts unticked. | (c) and (d): the sentence could be false or advise what the page does not offer. (b) is open: the UX document gives the prefix as the rule for tables and leaves it out of this table's wireframe. | agent |

### Not recorded, and why

- `replaced` left out of the last result, the refusal's text, the audited test request: D146, D147, D148.
- Call row per attempt, `created_at` at storing: D144. CHECK constraints: D142. Existing tests changed: D139, D145, D149.
- Order of the refusals in a loop, message wording, `default: null`, audit target names: detail inside one refusal or entry.
- `hold_id` that is not the caller's answers 400 with one message: part of the contract in `api/openapi.yaml`.
- Where the start warning is logged, how the service gets its events, helper duplicated in two packages, schema shape: code structure only.
- The write lock taken only with an open request; an unwritable call row is logged: no visible effect in normal use.
- 10 seconds plus one pass for a due request: D129 has the 10 seconds; the margin is a question for the owner below.
- Column width 256 px, a rule above "When", focus targets, singular forms, Preview without "You keep holding": cosmetic.
- Test tooling of tasks 18, 19 and 20b: no effect on the product.

## Spec-source edits

`docs/SPEC.md` is an export and stays as it is. D136 and D140 are complete with this list, which replaces both. It assumes the edits of D42 and D115 are made too (integration API, manager role). 17 edits.

1. **"Lifecycle of a hold", last paragraph** (D136(1)). Replace with: "Hourglass does not deploy anything itself. The developer deploys by hand, or, where an admin has turned on automated deployment, asks for it from the Setups page: Hourglass passes the request to the customer's own integration service, which does the work and reports how it goes (DEP-1 to DEP-30). Only the provider's report marks a hold deployed."
2. **Event table, two rows at the end** (D136(2), D133): "| `deployment_request.due` | A scheduled deployment request reaches its time | No |" and "| `deployment_request.cancelled` | An open deployment request is cancelled, replaced by a change, or ends with its hold | No |".
3. **"Extension points", after the bullet on the `webhook` hook's types** (D136(3), D125, D151). Add: "At most one hook may also implement the optional `DeploymentReceiver`. It gets each deployment request while the developer waits, and accepts or refuses it within 30 seconds. The call is not an event: no other hook sees it, and it is not stored as a delivery. The `webhook` hook is a receiver when its config says `deployment_requests: true`; the two `deployment_request.*` events then reach it whatever its list of types says." In the last bullet, replace "A future auto-deploy is a hook on `hold.acquired`; chat" with "Automated deployment goes through the deployment receiver; chat".
4. **EXT-1, add at the end** (D136(3)): "A hook may also implement the optional `DeploymentReceiver`; two configured hooks that do fail startup." **EXT-6, add at the end**: "The call to a deployment receiver is not an event and does not go through the queue."
5. **"Roles and permissions", two rows** (D136(4), D124), columns Unassigned, Developer, Admin, Manager: "| Ask for a setup one holds to be deployed or undeployed | No | Yes | Yes | No |" and "| Set up automated deployment, name testers, cancel anyone's request | No | No | Yes | No |". Add under Rules: "Only the holder can ask, an admin included, and only while automated deployment is available to them. The local `admin` cannot hold a setup, so it can only send test requests."
6. **HOLD-2, add at the end** (D140(1), D138(2), D141, D143): "While a deploy of the setup is starting (overdue included) or in progress, the page asks before it releases. Only when it showed an open request for that hold does it read the hold again first."
7. **"Dashboard pages", the Setups row** (D140(2), D138(1)). Add to Shows: "for the holder, where automated deployment is available, the state of their deployment request under the badge, which also opens the details". Add to Actions: "Acquire and deploy; Deploy, Undeploy, change and cancel a request".
8. **"Dashboard pages", two rows after Settings** (D135(g), D149): "| Automation | `/admin/automation` | Admin | Who can use automated deployment; what is still missing; open requests and the last result of each setup; testers; latest calls | Turn off, to testing or on; add and remove testers; send a test request; cancel or close a request with a reason |" and "| Deployment form | `/admin/automation/form` | Admin | The fields a developer fills in | Add, edit, reorder and delete fields; preview; send a test request; save |".
9. **"Behaviour worth pinning down", two bullets** (D140(2), D140(3), D132, D138(3)): "**The badge of one's own undeployed hold** reads "Acquired" on Setups and My usage for people who have automated deployment, and "Acquired · deploying" only while a deploy is starting or in progress. For everyone else it is unchanged." and "**The State and action columns** of Setups are wider for people who have automated deployment."
10. **"Data model", five rows** (D136(6), D127, D140(5), D141, D147):
    - "| `deployment_form` | `id` (always 1), `revision`, `format_version`, `definition_json`, `updated_by`, `updated_at` | One row; a save must name the revision it was made from |"
    - "| `deployment_request_ids` | `id` | Request ids, never used twice |"
    - "| `deployment_testers` | `user_id`, `added_by`, `added_at` | DEP-27 |"
    - "| `deployment_requests` | `id`, `replaces`, `hold_id`, `setup_id`, `user_id`, `action`, `phase`, `run_at`, `due_at`, `release_when_deleted`, `form_json`, `answers_json`, `status_message`, `resolved_json`, `confirmed_at`, `end_reason`, `ended_by`, `end_note`, `created_mode`, `created_at`, `updated_at`, `ended_at` | One open request per hold; `answers_json` holds no secret; `confirmed_at` is the first successful poll that agreed with a success; pruned 90 days after the request ended, except the latest request of an active hold |"
    - "| `deployment_calls` | `id`, `at`, `kind`, `action`, `request_id`, `setup_name`, `user_id`, `outcome`, `reason`, `message`, `duration_ms` | One row per call to the integration service, without what was sent; `message` holds only the HTTP status of a call that failed with one; pruned after 90 days |"
11. **"Configuration", settings table, one row, and the Hooks row** (D136(5), D127): "| Automated deployment (`automated_deployment`) | Admin UI (Automation) | Off | `off`, `testing` or `on`; cannot leave off without a saved form and a receiver (DEP-1) |". In the Hooks row, replace the note with "`webhook` takes a URL and a shared secret, and `deployment_requests: true` on at most one".
12. **"HTTP API", fourteen routes** (D136(7), D128, D148):
    - "| `GET /api/v1/deployment-form` | Anyone the feature is available to | DEP-2 |"
    - "| `POST /api/v1/setups/{id}/deployment-requests` | The holder | Ask for a deploy or an undeploy, or change a scheduled request (DEP-6, DEP-12) |"
    - "| `GET /api/v1/deployment-requests/{id}` | The holder or an admin | One request, with whether a secret was given and never its value |"
    - "| `POST /api/v1/deployment-requests/{id}/cancel` | The holder, or an admin with a reason | DEP-12 |"
    - "| `GET /api/v1/admin/automation` | Admin | The setting, what is missing, testers, latest calls (DEP-29) |"
    - "| `PUT /api/v1/admin/automation/mode` | Admin | DEP-1, DEP-27 |"
    - "| `POST /api/v1/admin/automation/testers`, `DELETE .../testers/{id}` | Admin | DEP-27 |"
    - "| `GET`, `PUT /api/v1/admin/automation/form` | Admin | DEP-2; `PUT` names the revision it was made from and can be refused with `form_changed` |"
    - "| `POST /api/v1/admin/automation/test-request` | Admin | DEP-28 |"
    - "| `GET /api/v1/admin/automation/requests` | Admin | DEP-16 |"
    - "| `GET /api/v1/integration/deployment-requests` | Service account with `deployment_requests:read` | Every open request (DEP-22) |"
    - "| `POST /api/v1/integration/deployment-requests/{id}/status` | Service account with `deployment_requests:write` | DEP-14, DEP-15 |"
13. **"HTTP API", existing rows** (D140(4), D132, D138(3), D141). `GET /api/v1/setups`, add: "; for the caller's own hold, or a free setup they could deploy, an optional `automation` object with what they may do and the latest request (`end_reason` when cancelled, `confirmed` once a poll agreed with a success)". `GET /api/v1/me/holds`, add: "; an active hold can carry `automation_available` and `open_request`".
14. **"HTTP API", after the error shape** (D128(c), D153): "Automated deployment adds the codes `setup_not_held`, `not_holder` (403), `hold_ended`, `request_open`, `form_changed`, `deployment_refused`, `automation_unavailable` and `request_ended` (409 but for the one named). `details` can carry `fields`, a message per form field, and, for admins only, `reason`, why the integration service was not reached."
15. **Service account scopes** (the list that D42 adds; D128(b)). Add `deployment_requests:read` and `deployment_requests:write`, and: "No existing account gains them by an upgrade."
16. **"Out of scope for v1", first bullet** (D136(8)). Replace "automation belongs in a hook" with "it passes a developer's deployment request to the customer's own integration service, which does the work". Reservations stay out of scope.
17. **New section "Automated deployment requests" after "Extensibility"** (D136(9), D137, D140(6), D146, D148). Each requirement in one line, with the pass criteria in `docs/design/deployment-requests-requirements.md`:
    - "**DEP-1** Automated deployment is off, in testing or on, set by an admin and audited; off after an install and an upgrade. While it is off nothing of it shows to users and its routes answer 409 `not_configured`, except that a request still open runs to its end."
    - "**DEP-2** An admin defines the form: text, choice, secret and checkbox fields, in order, with help and defaults. An invalid form is refused naming the field, and every save is audited."
    - "**DEP-3** A text field can offer presets, which reach the service as presets and never as typed text."
    - "**DEP-4** A field can show only while another field has one of given values. A hidden field is not sent and never required; the server applies the same rule."
    - "**DEP-5** A secret answer goes to the integration service and is never stored, logged or returned. It is masked until the developer presses Show. A secret field cannot be required: blank means the service's default."
    - "**DEP-6** Only the holder can ask for a setup to be deployed, and only while they hold it, it is not deployed and no request is open."
    - "**DEP-7** Deploying by hand works as before; a hold with no request changes only in the holder's badge."
    - "**DEP-8** The Acquire dialog offers "Acquire and deploy", which acquires first and then shows the form."
    - "**DEP-9** A request is for now or for a set time, entered and shown in the user's time zone with the zone named."
    - "**DEP-10** The integration service accepts or refuses each request within 30 seconds. A request that is refused or not delivered is not stored."
    - "**DEP-11** A hold has at most one open request."
    - "**DEP-12** The holder can change or cancel a scheduled request and cancel an overdue one. An admin can cancel or close any open request, with a reason that is audited and shown to the holder."
    - "**DEP-13** A scheduled request becomes due within 10 seconds of its time and survives a restart. With no report 10 minutes after that it shows as overdue."
    - "**DEP-14** The service reports in progress, succeeded or failed, with a message. The holder's row shows it until a successful poll has confirmed a success; the details keep it. Other users see nothing of it."
    - "**DEP-15** A request shows the values the service resolved and why it failed."
    - "**DEP-16** Admins see every open request and the last result of each setup. A request that was only changed is not a result."
    - "**DEP-17** A request or its status never changes what anyone is charged; only the provider's report marks a setup deployed."
    - "**DEP-18** The holder can ask for a deployed setup to be undeployed, now or at a set time. There is no form."
    - "**DEP-19** An undeploy can release the setup once it is gone; the option is not ticked to begin with. The release is made by the first successful poll that no longer sees the setup after the service reported success. Release asks first while a deploy is starting, overdue or in progress."
    - "**DEP-20** An open request ends when its hold is released or transferred, and the service is told. When a release becomes pending, a request in progress runs on."
    - "**DEP-21** The service receives the request, the answers by field key, the user, the setup and the hold, signed as webhooks are; a test request is marked as one."
    - "**DEP-22** The service can read every open request, so it loses nothing by missing an event."
    - "**DEP-23** Each integration route has its own scope, and no existing account gains one."
    - "**DEP-24** While the feature is off, an upgraded installation answers as before."
    - "**DEP-25** One end-to-end scenario covers the whole path."
    - "**DEP-26** The guides for the integrator, the operator and the extension author cover the feature."
    - "**DEP-27** In testing only named testers have the feature, on real holds."
    - "**DEP-28** An admin can send a test request without holding a setup. It is audited and stores no request."
    - "**DEP-29** The admin sees what is missing before the feature can be used."
    - "**DEP-30** A database written by an earlier release is migrated by adding tables only."

ADM-3 needs no edit: a test request is an admin action and is audited (D148).

## Files changed

`docs/extending.md`, `docs/deploying.md`, `README.md`, `docs/ui-notes.md`, `docs/progress.md`; in this folder `PROGRESS.md` and `RESULT.md`.

## Commands run

- `./ci.sh`, twice on 2026-12-31, the second time on the final text: exit 0, 43 of 43 test targets (the second time all from the cache). Task 20b's uncommitted test edits were in the tree.
- A script over the links and anchors of the five files, on the final text: none broken.
- A search of the added lines for the banned word and for names of the sample form or a local instance: none.
- No server started, no git write.

## Findings

1. `docs/decisions.md`, rows D145 to D149 have three cells where the table has five: "Why" and "By" are missing.
2. `docs/design/deployment-requests.md:285` says the service answers `200`; line 292 speaks of any 2xx, and the webhook hook takes any 2xx (`hooks/webhook/webhook.go:223`, `:237`). Documented as built, D151. Task 21 should say the same.
3. `docs/deploying.md` has no upgrade entry for v1.8.0 or v1.9.0 (migrations `0010`, `0011`, transfer of a hold). Older than this job; not written.
4. `README.md`, "Out of scope for v1" still lists the manager role and token transfers, although manager roles shipped in v1.7.0. Older than this job; only the deployment part was changed.
5. The upgrade entry has no version number in its title, because the release has none yet. It and the heading in `docs/progress.md` ("not released") need it at the release.
6. The headers of the design and the requirements say the feature is not built.
7. `ui/src/pages/admin-automation/index.tsx:256` can show a refusal's text in the checklist, but the server no longer sends one (D147): code that never runs, harmless.
8. `docs/extending.md` and `docs/deploying.md` link to `docs/integrating.md` without an anchor, because task 21 writes its section after this one.

## Questions for the owner

1. The ten REVIEW rows above.
2. Should the admin's request table say "Automation:" before the service's message (D159(b))?
3. A due request can be up to 10 seconds plus one pass late. Is that within "within 10 seconds", or should the server look every 5?

## Confidence and gaps

- High for the server and the extension API: each statement was read in the code. High for the admin page: read in its source, not looked at in a browser by me.
- That v1.9.0 starts on the database after a failed migration rests on task 05's and 06's tests, not on a run of mine.
- The figures in `docs/progress.md` are verifier 20's. If 20b changes the test counts, they stay right as a record of 2026-12-30.
- Whether the spec's source already has the edits of D42 and D115 cannot be seen from here.
