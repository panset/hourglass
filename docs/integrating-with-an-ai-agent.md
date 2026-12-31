# Connect your deploy and undeploy logic to Hourglass: instructions for an AI coding agent

You are reading this because the person you work for (your human, below) runs Hourglass and wants their automation service to carry out deployment requests from it. You work in the repository of that service. This file is all you need for this job: every route, header, body, status, rule and limit it uses is here.

It is drawn from the integration guide, [Carry out deployment requests](https://github.com/panset/hourglass/blob/main/docs/integrating.md#carry-out-deployment-requests). That guide also covers installing Hourglass and the five other integration jobs: reporting what is deployed, lab pressure and weights, reacting to events, and reconciling. Go there if your human asks for more than this file covers.

Contents: [1 The job](#1-the-job) · [2 Before you write code](#2-before-you-write-code) · [3 The contract](#3-the-contract-with-hourglass) · [4 The form](#4-map-the-form-to-your-parameters) · [5 Build it](#5-build-it-step-by-step) · [6 Rules](#6-rules-that-must-hold) · [7 Tests](#7-tests) · [8 Your human](#8-what-to-tell-and-what-to-ask-your-human) · [9 Errors](#9-errors)

## 1 The job

Hourglass keeps track of shared lab environments, called **setups**. A developer who wants to use a setup acquires it; from then until its release they have a **hold** on it. Hourglass never touches the infrastructure. When automated deployment is on, a developer who holds a setup can ask in Hourglass for it to be deployed or undeployed, now or at a set time. For a deploy they fill in a form that an admin wrote. Hourglass passes the request to your service, which accepts or refuses it, does the work with the deploy and undeploy code it already has, and reports how it goes. The Hourglass pages call your service "automation".

When you are done, the service has:

1. **A receiver**: one HTTP endpoint that Hourglass posts to. It verifies the signature, accepts or refuses requests, and takes events.
2. **A store of accepted requests** that survives a restart.
3. **A reader**: a loop that reads the open requests from Hourglass every 10 to 60 seconds and starts what is due.
4. **A worker** that reports `in_progress`, calls the existing deploy or undeploy code, and reports the end.
5. **A report of what is deployed**, sent every 60 seconds, unless something else already sends it.
6. Tests for all of this, and a check against a real Hourglass.

You connect the existing deploy and undeploy logic. You do not rewrite it.

## 2 Before you write code

### Get these from your human

| What | Why, and what to do with it |
| --- | --- |
| The base URL of Hourglass, such as `https://hourglass.example.com` | Below it is `$HOURGLASS`, without a slash at the end. If its certificate is private, get the CA certificate too and make your HTTP client trust it. Do not switch certificate checking off |
| A service account token, `hgsa_...` | Below it is `$HOURGLASS_TOKEN`. An admin of Hourglass creates it (next heading) |
| The signing secret of the webhook | Your receiver verifies every call with it. The same value is in the Hourglass config file |
| The URL at which Hourglass will reach your receiver | You choose the path; your human knows the host name, the port and what is in between. Use `https`, because requests carry passwords. Hourglass must trust the certificate |
| The form: each field's key, type and allowed values, and each preset's key and meaning | [Section 4](#4-map-the-form-to-your-parameters) |
| The setups this service is responsible for, and how each Hourglass name maps to a name in the infrastructure | You must never deploy or delete anything else |
| Who tells Hourglass today what is deployed and how full the lab is | If nobody does, this service must ([below](#how-hourglass-learns-what-is-deployed)). Two senders would overwrite each other |
| Whether the service already listens to Hourglass and deploys when a setup is acquired | If it does, that must stop: [rule 1](#6-rules-that-must-hold) |

Take the token and the secret from wherever the service already keeps its secrets. Do not ask your human to paste them into a chat, and do not write them into the code, a test or a log.

### What an admin does in Hourglass

Pass this to your human. You need the token (item 2) to start; the rest can follow when the receiver exists.

1. **Version.** Hourglass must be `v1.10.0` or later: earlier releases do not have this feature.
2. **Service account.** In Admin, Service accounts, choose "Create service account", or "Edit" on the account the service already has. Tick `deployment_requests:read` and `deployment_requests:write`. Tick `state:read` as well, so that the service can see setups and holds, and, if this service sends the two reports, `deployments:write` and `pressure:write`. Then "Issue token". The token is shown once. Adding scopes to an existing account does not change its token.
3. **Receiver.** In the Hourglass config file, one webhook gets the key `deployment_requests: true`. Only one hook may have it. Hourglass reads the file only when it starts, so it must be restarted.

   ```yaml
   hooks:
     - type: webhook
       config:
         url: https://automation.example.com/hourglass
         secret: THE-SIGNING-SECRET
         deployment_requests: true
         types: [hold.releasing, hold.released, poll.failed]
   ```

   `types` lists the ordinary events you want. The deployment requests and their two events arrive whatever `types` says. Without `types` you get every event.
4. **Form.** In Admin, Automation, the admin creates and saves the form.
5. **The setting.** On the same page: Off, Testing (only the people the admin names) or On for everyone. It stays Off until your [end-to-end check](#check-it-against-a-real-hourglass), and only the admin changes it.

### Find these in the codebase

- **The entry points** that deploy a setup and undeploy it. Is each one synchronous, or does it start a job that you must follow?
- **The name of a setup** there, and the mapping from the Hourglass name.
- **How long they run**, and whether progress can be read while they do.
- **How they fail**: exceptions, exit codes, a job state. Can the reason be put in one sentence for a developer?
- **Their parameters**: which are required, which have defaults, what values are valid, and what can be checked in a few seconds without deploying.
- **What a second call does** while the first runs, on a setup that is already deployed, or on one that is already gone. Can a half-finished run be resumed, or stopped?
- **How to list what is deployed now**, from the infrastructure itself and not from memory.
- **What the service offers**: its HTTP framework and whether you can read the raw request body, its database or queue, its background jobs, how many copies of it run, what it logs of incoming requests.

### Check your access

```sh
curl -sS -i "$HOURGLASS/api/v1/integration/deployment-requests" -H "Authorization: Bearer $HOURGLASS_TOKEN"
```

| Answer | Meaning |
| --- | --- |
| `409` with the code `not_configured` | Good. The token and scope work, and the feature is off |
| `200` with a list | Good. The feature is already on for somebody, so be careful what you start |
| `401` | The token is wrong, expired or revoked, or its account is disabled |
| `403` | The account lacks `deployment_requests:read` |
| `404` with the message `not found` | This Hourglass is older than `v1.10.0`, or the base URL is wrong |

Then read the state. It needs the scope `state:read`:

```sh
curl -sS "$HOURGLASS/api/v1/integration/state" -H "Authorization: Bearer $HOURGLASS_TOKEN"
```

Trimmed to what this job uses:

```json
{
  "server_time": "2026-12-31T08:46:28.356Z",
  "poll": {"interval_seconds": 300, "last_ok_at": "2026-12-31T08:45:00.000Z"},
  "pressure": {"source": "reported", "reported": {"value": 0.4, "observed_at": "...", "expires_at": "..."}},
  "deployments": {"provider": "reported", "observed_at": "...", "expires_at": "..."},
  "setups": [
    {"name": "lab-03", "labels": {"size": "large"}, "details": {"note": "sample setup"}, "enabled": true,
     "reported_deployed": false,
     "hold": {"id": 1, "user": {"id": 2, "username": "", "email": "alice@example.com", "name": "Alice Example"},
              "acquired_at": "2026-12-31T08:46:28.131Z", "metering_started_at": null, "deployed_at": null,
              "release_requested_at": null}}
  ]
}
```

- `setups[].name` are the names you will receive. `hold` is `null` while nobody holds the setup.
- `deployments.provider` and `pressure.source` say where Hourglass gets the two facts. `reported` means that a service sends them. If `expires_at` is in the future, some service is sending them now; if `reported` or `expires_at` is `null`, or the time is past, none is.
- A **poll** is Hourglass looking at those two facts, every `interval_seconds`. `last_ok_at` is the latest one that succeeded since Hourglass started, or `null`. **While it is `null`, no developer can ask for anything.**

## 3 The contract with Hourglass

The submits, events, read and status answers in this section are from recorded runs, with the form's keys and answers replaced by invented ones (`channel`, `build`, `replicas`, `access_code`, `keep_logs`): yours will differ. The messages, and the values in the state and in the two reports, are samples. `{...}` marks something left out.

| Direction | Call | Purpose |
| --- | --- | --- |
| Hourglass to you | `POST` to your URL, `X-Hourglass-Event: deployment_request.submit` | Accept or refuse this request |
| Hourglass to you | `POST` to your URL, another `X-Hourglass-Event` | An event: something happened |
| You to Hourglass | `GET /api/v1/integration/deployment-requests` | The open requests. The authority |
| You to Hourglass | `POST /api/v1/integration/deployment-requests/{id}/status` | How a request goes |
| You to Hourglass | `PUT /api/v1/integration/deployments` | What is deployed |
| You to Hourglass | `PUT /api/v1/integration/pressure` | How full the lab is |
| You to Hourglass | `GET /api/v1/integration/state` | Setups, holds, the last poll |

**On your calls** send `Authorization: Bearer <token>`, and with a body `Content-Type: application/json`; without that content type the answer is 400. A body may be up to 1 MB. A member that Hourglass does not know is refused with 400, so do not add your own. Errors look like `{"error": {"code": "...", "message": "..."}}`, sometimes with a `field`. Decide by the status and `code`, not by the message.

**On what you receive,** ignore members and event types you do not know, because later versions can add them. Times are RFC 3339 in UTC, with fractional seconds of any length or none, so use a real parser.

**A request goes through these phases:** `scheduled` (waiting for its time), `due` (start it now), `in_progress` (you reported so), and one end: `succeeded`, `failed` or `cancelled`. A request made for now is `due` from the start. A request is **open** until it ends, and a hold has at most one open request.

### The request you are asked to accept

Hourglass sends this while the developer waits on the page:

```
POST /hourglass
Content-Type: application/json
X-Hourglass-Event: deployment_request.submit
X-Hourglass-Signature: sha256=<64 hex characters>
```

```json
{
  "type": "deployment_request.submit",
  "time": "2026-12-31T08:46:28.254Z",
  "test": false,
  "request": {
    "id": 1, "replaces": null, "action": "deploy", "run_at": "2026-12-31T10:46:28.000Z", "release_when_deleted": false,
    "answers": {"access_code": {"secret": "example-not-a-password"}, "build": {"preset": "latest_passed"},
                "channel": {"choice": "next"}, "keep_logs": {"checked": false}, "replicas": {"text": "3"}}
  },
  "user": {"id": 2, "username": "", "email": "alice@example.com", "name": "Alice Example", "roles": ["developer"]},
  "setup": {"name": "lab-03", "labels": {"size": "large"}, "details": {"note": "sample setup"}},
  "hold": {"id": 1, "setup": "lab-03", "user_id": 2, "acquired_at": "2026-12-31T08:46:28.131Z",
           "metering_started_at": null, "deployed_at": null, "release_requested_at": null, "released_at": null}
}
```

| Member | Meaning |
| --- | --- |
| `test` | `true` for a [test request](#test-requests) |
| `request.id` | The name of the request in everything that follows. Never used twice, except 0, which every test request has |
| `request.action` | `deploy` or `undeploy` |
| `request.run_at` | When to start, or `null` for now. There is no limit on how far ahead |
| `request.replaces` | The id of the scheduled request that this one would replace, or `null` |
| `request.release_when_deleted` | For an undeploy: the developer wants their hold to end once the setup is gone. [You do nothing for it](#undeploy-and-release) |
| `request.answers` | The form's answers by field key ([section 4](#4-map-the-form-to-your-parameters)). Always `{}` for an undeploy |
| `user` | The developer. `id` is stable. `username` is empty for people who sign in through single sign-on, and `email` can be empty |
| `setup`, `hold` | What it is about. `null` in a test request |

An undeploy for now, with the release option, has this `request`, and the same other members:

```json
{"id": 3, "replaces": null, "action": "undeploy", "run_at": null, "release_when_deleted": true, "answers": {}}
```

### Verify the signature

`X-Hourglass-Signature` is `sha256=` and the HMAC-SHA256 of the raw request body, in lower-case hex, with the signing secret as the key. Compute it over the bytes as they arrived, before any parsing. JSON that you parsed and wrote again has other bytes and will not match. Compare in constant time.

```python
import hashlib, hmac

def signature_ok(secret: bytes, raw_body: bytes, header) -> bool:
    want = "sha256=" + hmac.new(secret, raw_body, hashlib.sha256).hexdigest()
    return hmac.compare_digest(want.encode(), (header or "").encode())
```

Refuse a call with a wrong or missing signature with **401** and do nothing else with it. (The header is missing when the Hourglass config has no `secret`; ask for one.) Any status outside 200 to 299 counts as "not delivered". For a submit the developer then reads "Automation is unavailable.", and an admin who sends a test request sees that your service answered with HTTP 401, which points at a wrong secret.

To test your code: with the secret `example-signing-secret` and this body, one line of 461 bytes without a line break at the end,

```
{"type":"deployment_request.submit","time":"2026-12-31T08:46:28.254Z","test":true,"request":{"id":0,"replaces":null,"action":"deploy","run_at":null,"release_when_deleted":false,"answers":{"access_code":{"secret":"example-not-a-password"},"build":{"preset":"latest_passed"},"channel":{"choice":"next"},"keep_logs":{"checked":false},"replicas":{"text":"3"}}},"user":{"id":1,"username":"admin","email":"","name":"admin","roles":["admin"]},"setup":null,"hold":null}
```

the header is

```
X-Hourglass-Signature: sha256=546ce63fe5de1d13bac91ede898a133f0fe6a2384449b09b55cb8d6f6fcf16c8
```

### Accept or refuse

Answer a submit with a status from 200 to 299 and one of these JSON bodies:

```json
{"accepted": true}
```

```json
{"accepted": false, "message": "Check the build.", "fields": {"build": "Build 12 has not passed its checks. Choose a later one."}}
```

- **The decision is in the body.** A plain `200` or `{"status": "ok"}` is not an acceptance. The body must be JSON, have `accepted` as a boolean, and be at most 64 KiB.
- **You have 30 seconds**, until the complete answer has arrived. Aim for under 5. Do not deploy here.
- `message` and `fields` are optional. `message` is about the whole request; `fields` puts a text at each field, by its key. Each text is cut at 500 characters. A key that the form does not have is dropped, so for an undeploy, which has no form, use `message`.
- After a refusal Hourglass stores nothing. The developer keeps what they typed, corrects it and submits again. That is a new request with a new id.
- **Save the request before you answer** `{"accepted": true}`. Hourglass gives you the secrets only this once, and it can tell you about the request again right after your answer.

Anything else is "not delivered": the developer reads "Automation is unavailable.", nothing is stored, and Hourglass does not try again. The result of a test request tells an admin why:

| `reason` | What happened |
| --- | --- |
| `invalid_reply` | A 2xx answer whose body is not a decision |
| `status` | A status outside 200 to 299, redirects included. Its body is not read |
| `timeout` | No complete answer within 30 seconds, or Hourglass was stopped during the call |
| `unreachable` | No connection |
| `certificate` | Hourglass does not trust the receiver's certificate |

**Accepting is not a reason to start.** Hourglass may not have the request: your answer came too late, or the hold ended meanwhile. [Report `in_progress`](#report-how-it-goes) first; its answer tells you.

### The events

Events come to the same URL, signed the same way with the same secret. Answer 2xx at once and do the work elsewhere; the body of your answer is not used. `user`, `setup` and `hold` are at the top level, as in a submit. Hourglass delivers events one after another, so a slow answer delays the next one, and it gives up after 30 seconds. **Each event is sent at most once and never retried.** Use events to act sooner, and the read to be right.

| `type` | When | What to do |
| --- | --- | --- |
| `deployment_request.due` | A scheduled request has reached its time (within 10 seconds of it) | Start request `data.request.id`. **Not sent for a request made for now**: start that one yourself after you accept it |
| `deployment_request.cancelled` | An open request ended without a result from you. `data.reason` says why | Drop `data.request.id` and its secrets. If you had started, see below |
| `hold.releasing` | The user asked to release a setup that is still deployed. Hourglass waits until it is gone | Undeploy the setup `setup.name`, then report what is deployed |
| `hold.released` | The hold has ended | Make sure the setup is gone, then report what is deployed |
| `poll.failed` | Hourglass could not get what is deployed or the pressure. `data.error` says why; `user`, `setup` and `hold` are `null` | Alert |
| Any other | | Answer 2xx and ignore it. **On `hold.acquired`, do nothing** ([rule 1](#6-rules-that-must-hold)) |

A user can release a deployed setup without asking for an undeploy first. Then you get `hold.releasing` and no request, and the hold does not end until the setup is reported gone. (An admin can switch that waiting off, and it does not apply right after Hourglass starts; then the hold ends at once and you get only `hold.released`.) So the two hold events need your undeploy logic too, unless your human says that something else tears setups down.

A `due` event, shortened:

```json
{
  "type": "deployment_request.due", "time": "2026-12-31T09:46:35.55424459Z",
  "user": {...}, "setup": {"name": "lab-03", ...}, "hold": {"id": 1, ...},
  "data": {"request": {"id": 2, "replaces": 1, "action": "deploy", "phase": "due", "run_at": "2026-12-31T09:46:28.000Z",
                       "due_at": "2026-12-31T09:46:28.000Z", "answers": {"access_code": {"secret_given": true}, ...}, ...}}
}
```

`data.request` has the members of the read below. It never holds a secret: match it by `id` to what you saved. A `cancelled` event is the same with `"phase": "cancelled"` and `"reason"` beside `request`:

```json
{"type": "deployment_request.cancelled", "time": "2026-12-31T08:46:28.52923442Z", "user": {...}, "setup": {...}, "hold": {...},
 "data": {"reason": "replaced", "request": {"id": 1, "phase": "cancelled", ...}}}
```

| `data.reason` | What happened | If you had already started |
| --- | --- | --- |
| `holder` | The developer cancelled it. They can until it is due, and again when it is overdue | Does not happen: they cannot cancel after your `in_progress` |
| `admin` | An admin cancelled or closed it | Stop if you safely can, otherwise finish |
| `replaced` | The developer changed it. The new request names this one in `replaces` | Does not happen: only a scheduled request can be changed |
| `hold_releasing` | The user asked to release the setup. `hold.releasing` came just before | Does not happen: a request in progress runs on |
| `hold_released` | The hold has ended. `hold.released` follows | Stop if you safely can, then tear the setup down |
| `hold_transferred` | Another user took the setup over, under a new hold id. No `hold.released` is sent, and the setup stays | Finish. The new holder can ask for what they want afterwards |
| `not_stored` | You accepted it, but Hourglass could not keep it | Does not happen: your `in_progress` was not accepted |

After a request is closed, send no more status for it. What you leave behind shows in your report of what is deployed.

### Read the open requests

`GET /api/v1/integration/deployment-requests`, scope `deployment_requests:read`. Read it when the service starts and then every 10 to 60 seconds.

```json
{
  "server_time": "2026-12-31T08:46:28.356Z",
  "mode": "on",
  "overdue_after_seconds": 600,
  "requests": [
    {
      "id": 1, "replaces": null, "action": "deploy", "phase": "scheduled", "overdue": false,
      "run_at": "2026-12-31T10:46:28.000Z", "due_at": null,
      "created_at": "2026-12-31T08:46:28.258Z", "release_when_deleted": false,
      "answers": {"access_code": {"secret_given": true}, "build": {"preset": "latest_passed"},
                  "channel": {"choice": "next"}, "keep_logs": {"checked": false}, "replicas": {"text": "3"}},
      "status": null,
      "user": {"id": 2, "username": "", "email": "alice@example.com", "name": "Alice Example"},
      "setup": {"name": "lab-03", "labels": {"size": "large"}, "details": {"note": "sample setup"}},
      "hold": {"id": 1, "acquired_at": "2026-12-31T08:46:28.131Z"}
    }
  ]
}
```

- **This list is the authority.** It holds every open request and nothing else. A service that receives no event at all can do its whole job from it.
- `phase` is `scheduled`, `due` or `in_progress`. **Decide by `phase`, not by comparing `run_at` with your own clock.**
- `overdue` is `true` when a request has been `due` for `overdue_after_seconds` without a report from you. You can still start it; the developer can now cancel it.
- A secret shows only as `{"secret_given": true}`, or `false` when the developer left a field that was shown blank. **Hourglass does not keep the value and cannot send it again.**
- `status` is your latest report, or `null`: `{"message": ..., "observed_at": ..., "received_at": ..., "resolved": {...}}`.
- `mode` is `testing` or `on`. While the feature is off the answer is `409 not_configured`: there is nothing to do, so go on polling. If an admin turns it off while requests are open, the read goes on answering, with `"mode": "off"`, until the last one has ended. Finish those.

### Report how it goes

`POST /api/v1/integration/deployment-requests/{id}/status`, scope `deployment_requests:write`:

```sh
curl -sS -X POST "$HOURGLASS/api/v1/integration/deployment-requests/2/status" \
  -H "Authorization: Bearer $HOURGLASS_TOKEN" -H "Content-Type: application/json" \
  -d '{"phase": "in_progress", "message": "Installing, step 3 of 5."}'
```

```json
{"id": 2, "phase": "in_progress", "observed_at": "2026-12-31T09:46:35.820Z", "received_at": "2026-12-31T09:46:35.820Z"}
```

The end of a deploy is one of these bodies:

```json
{"phase": "succeeded", "message": "Deployed.", "resolved": {"build": "207"}}
```

```json
{"phase": "failed", "message": "The datastore is full. Ask the lab team to free space, then try again."}
```

| Field | Meaning |
| --- | --- |
| `phase` | Required: `in_progress`, `succeeded` or `failed`. The last two end the request |
| `message` | Optional, plain text for the developer, at most 500 characters. A longer one is refused, not cut. A report without one clears the previous one |
| `resolved` | Optional: the value you used for a field, by its key, at most 500 characters each. Use it to say what a preset stood for. A report without it keeps the earlier values. Only fields that this request had, and never a secret field |
| `observed_at` | Optional. Never send it, and Hourglass uses the time of receipt. If you do send it, a report older than your last one is refused |

The first `in_progress` is the question "may I start?". Start only on `200`. Further ones, as often as you have something to say, are for progress. The answers and what to do:

| Answer | Before you started | For a final report |
| --- | --- | --- |
| `200` | Start | Done |
| `404 not_found` | Within 2 minutes of accepting: Hourglass may still be storing it, so try again after a few seconds. Later: drop it | Drop it |
| `409 request_ended` | Drop it, do not start | Done. It was cancelled, or an earlier copy of this report arrived |
| `409 not_configured` | Drop it. The feature is off and no request is open | Done, for the same reason |
| `409 conflict` | It is not due yet. Leave it for the event or the read | Cannot happen after a `200` to `in_progress` |
| Network error, `5xx` | Try again after a few seconds, for as long as the read lists it as `due` or `in_progress` | Try again until you get one of the answers above. Wait longer each time, up to a minute |
| `400 validation` | A fault in your service. Do not start; alert | Alert, and send the same `phase` again with a short fixed message and no `resolved`, so that the request still ends |
| `401`, `403`, `429` | Do not start; keep the request; alert | Keep the report and try again once a minute; alert |

**A status changes only the request.** `succeeded` does not make Hourglass see the setup as deployed. The next heading does.

### How Hourglass learns what is deployed

If `deployments.provider` in the state is not `reported`, Hourglass looks at the infrastructure itself: do not send this list. The paragraphs on pressure and on polls below still apply. If it is `reported`, exactly one service sends the full list of what is deployed. If that is another service, make sure that it notices your deploys and undeploys within a minute or so. If nobody sends it, you do, every 60 seconds and right after each deploy or undeploy. Scope `deployments:write`:

```sh
curl -sS -X PUT "$HOURGLASS/api/v1/integration/deployments" \
  -H "Authorization: Bearer $HOURGLASS_TOKEN" -H "Content-Type: application/json" \
  -d '{"observed_at": "2026-12-31T09:46:50Z", "deployments": [{"setup": "lab-03"}, {"setup": "lab-07"}]}'
```

```json
{"observed_at": "2026-12-31T09:46:50.000Z", "received_at": "2026-12-31T09:46:50.412Z", "expires_at": "2026-12-31T09:56:50.000Z",
 "accepted": 2, "unknown": []}
```

- **Send the complete list every time**, setups that were deployed by hand included. A setup that is missing counts as gone, and a hold that waits for that is released. An empty list means that nothing is deployed.
- **If you cannot read the infrastructure, send nothing.** Never send an empty or partial list because a query failed.
- `setup` is the exact Hourglass name, each at most once. Names it does not know come back in `unknown` and are otherwise ignored.
- `observed_at` is the time just before you looked at the infrastructure. A list that was read earlier but arrives later is then refused with `409 stale_report` instead of undoing a newer one. Drop it. More than 2 minutes ahead of Hourglass's clock is refused with 400.
- List a setup once it is ready to use, not while you are still building it. In the usual configuration the charge to the developer starts at the poll that first sees it.

If `pressure.source` is `reported`, somebody must send the pressure as well, every 60 seconds, scope `pressure:write`: `PUT /api/v1/integration/pressure` with `{"value": 0.4}`, from 0 (the lab is empty) to 1 (full). It changes prices, so ask your human how to compute it; do not make a number up. If you cannot measure it, send nothing.

Each report expires, by default 10 minutes after its `observed_at`. **While one of the two has expired or was never sent, every poll fails, and Hourglass learns nothing about any setup.**

Hourglass acts on these reports only at its next poll, every 5 minutes by default. After you report `succeeded`, nobody can ask for a deploy or undeploy of that setup until a later poll has succeeded, and neither can anybody right after Hourglass starts, until its first successful poll. Hourglass refuses with "It is not known yet whether lab-03 is deployed. Try again in a few minutes."; your service is not asked.

### Undeploy and release

An undeploy is accepted, started and reported like a deploy. What happens to the hold afterwards is not your work:

- With `release_when_deleted` `true`, the first poll that finds both your `succeeded` and the setup gone ends the hold, and you get `hold.released`. If you report `failed`, or the setup is still reported, the hold stays.
- With `false`, the developer keeps the hold and can ask for a deploy again. Do not deploy by yourself.

An undeploy of a setup that is already gone is a success.

If this service also reports weights to Hourglass, read "Undeploy and release" in the [integration guide](https://github.com/panset/hourglass/blob/main/docs/integrating.md#undeploy-and-release): it says when a weight may be dropped. If you do not know what that is, it does not.

### Test requests

An admin can send a test request from Admin, Automation, also while the feature is off. It is a submit with `"test": true`, `request.id` 0, `setup` and `hold` `null`, the action `deploy`, and the admin as `user`. **Validate its answers like any other and answer honestly, then forget it:** store nothing, schedule nothing, start nothing, report nothing. The admin uses it to see whether your service answers and what a refusal looks like, so accepting without checking defeats its purpose. Validation that needs the setup is skipped, because there is none.

### Secrets

An answer of the kind `secret` is a password or the like, in clear text. Hourglass passes it on once and keeps only whether one was given. Your service is the only place that has it, so:

- Never log the body of a submit. Look also at what your framework, reverse proxy, error tracker and tracing record by themselves.
- Store it encrypted, or in the secret store the service already uses. Delete it when the request has ended, however it ended.
- Never put it in a `message`, a field message or `resolved`, whole or in part. In your answer to a submit, Hourglass replaces a secret that you repeat with `[redacted]`. It cannot recognise one that you shortened or re-encoded, and it cannot check later status messages at all. Raw error text from your deploy tool can hold one, so do not pass it on unfiltered.
- Do not hand it to the deploy tool on a command line that other users of the machine, or a job log, can show.

## 4 Map the form to your parameters

An admin defines the form in Hourglass, so the keys are not in any documentation. Ask your human for the list, or have the admin send a test request and log **only the keys and kinds** of its answers, never the values. A test request shows only the fields that were shown and answered, so prefer the list.

Each answer is an object with exactly one member, which says what kind it is:

| Answer | Kind |
| --- | --- |
| `{"choice": "next"}` | One of the field's fixed values |
| `{"text": "3"}` | Typed text, 1 to 500 characters, without spaces around it. Numbers arrive as text too |
| `{"preset": "latest_passed"}` | A preset that the form offers for a text field, by its key. What it stands for is yours to work out. `{"text": "latest_passed"}` is not a preset: the developer typed those words |
| `{"secret": "example-not-a-password"}` | A secret, exactly as typed |
| `{"checked": true}` | A checkbox, `true` or `false` |

**A missing key means that the developer gave no answer**: the field was not shown (a field can depend on another answer), was optional and left blank, or is a secret left blank. A missing secret means "use the service's default". Hourglass has already checked that required fields are answered and that a choice or preset is one the form offers.

Write the mapping down as one table in the code, and show it to your human before you go on. For example:

| Form key | Kind | Parameter of the deploy | Check at submit | If missing |
| --- | --- | --- | --- | --- |
| `channel` | choice | the release channel | known to the deploy | refuse: "Choose a channel." |
| `build` | text, or preset `latest_passed` | the build number | exists and belongs to the channel | refuse |
| `replicas` | text | an integer | a whole number, 1 to 5 | your default, 1 |
| `access_code` | secret | the access code | the length the product allows | your default from the secret store |
| `keep_logs` | checkbox | a flag | none | `false` |

- **Presets.** At submit, check that the preset can be worked out now. Work it out again when the request starts, because "latest" can be another build by then. Report the value you used in `resolved`: `{"build": "207"}`.
- **Unknown keys and values.** If an answer has a key, a choice or a preset that your mapping does not know, refuse the request and say so at that field: "The automation does not support this field yet. Tell your admin." If you ignored it, the developer would get something other than they asked for.
- **Word a refusal so that the developer can act on it.** Say what is wrong and what would be right: "Use a whole number from 1 to 5.", not "invalid input" and not a stack trace. Report all problems at once, one per field.
- **Refuse what you cannot do**: a setup that this service is not responsible for, or an action it does not support. Use `message` for that.
- **If a check cannot be made** because something it needs does not answer, give up after a few seconds and refuse with a `message` such as "The build list cannot be read right now. Try again in a few minutes." Do not run into the 30 seconds.

## 5 Build it, step by step

Do the steps in order. Do not go on while a check fails.

**Step 1: configuration.** Add the base URL, token, signing secret, read interval (default 15 seconds) and report interval (60 seconds) to the service's own configuration, and a switch that turns all of this off. Give your HTTP client a timeout, for example 20 seconds; a call that times out counts as a network error below. With the switch off the endpoint answers 404 and nothing is read, reported or started. (Open requests then wait, so an admin should set the feature to Off in Hourglass first and let them end.) *Check:* with the switch off the service behaves exactly as before, and its existing tests pass.

**Step 2: the receiver.** One `POST` endpoint. Read the raw body (allow at least 1 MB), verify the signature, parse, and branch on `type`. Exempt it from any login, CSRF check or redirect that the service applies to its other pages. *Check:* the example in [Verify the signature](#verify-the-signature) passes, and with one byte of the body changed it gets 401.

**Step 3: the store.** One durable record per accepted request, keyed on `request.id`: action, setup name, hold id, answers (secrets protected), `run_at`, `release_when_deleted`, the time of acceptance, and your own state:

| Your state | Meaning |
| --- | --- |
| `accepted` | Saved, not started |
| `claimed` | A worker has taken it and is asking Hourglass whether it may start |
| `started` | `in_progress` was answered 200, and the deploy or undeploy code has been or is about to be called |
| `finished` | The work ended. The final report is saved but not confirmed |
| `closed` | Nothing more to do. The secrets are deleted |

Keep closed records, without secrets, for some days, so that a late event or a repeated call finds the id and does nothing. *Check:* a record survives a restart; two workers that claim one id at the same time get it once.

**Step 4: accept and refuse.** Validate with the mapping of section 4. For a real request: save the record as `accepted`, then answer. If `run_at` is `null`, queue it for the worker, which must not depend on the response having been sent. If the id is already in the store, answer `{"accepted": true}` and change nothing. If saving fails, refuse. *Check:* a test request leaves the store empty; a refused one too.

**Step 5: the worker.** One job at a time per setup, so that a deploy and an undeploy of the same setup never overlap. Different setups can run side by side. Call `run` only when the setup is free for work, so that the question "may I start?" is asked right before the start and not while the request waits behind another job.

```
run(id):
    r = store.claim(id)                      # atomic, accepted -> claimed; nothing if it is in another state
    if r is nothing: return

    loop:                                    # may I start?
        answer = report(id, phase="in_progress", message="Starting.")
        if answer is 200: break
        if answer is a network error or 5xx,
           or 404 and r.accepted_at is less than 2 minutes ago:
            wait 5 seconds; continue
        if answer is 409 conflict:           # not due yet
            store.set(id, "accepted"); return
        if answer is 404, 409 request_ended or 409 not_configured:
            store.close(id); return          # deletes the secrets
        store.set(id, "accepted"); alert; return     # 400, 401, 403, 429: the next read tries again

    store.set(id, "started")                 # saved before the first change to the infrastructure
    result = check_again_and_do_the_work(r)  # your existing code; every error becomes a failed result
    store.finish(id, result)                 # saved before it is sent
    report_what_is_deployed()                # when this service sends that report
    report_end(id)                           # retried until 200, request_ended, not_configured or 404
    store.close(id)
```

`check_again_and_do_the_work` works out presets, and checks what may have changed since the submit: is the setup already deployed (for a deploy), or already gone (for an undeploy, which is then a success)? For a setup that was deployed by hand meanwhile, end with `failed` and say so; do not deploy over it. While the work runs, send `in_progress` with a new message at each step worth telling, at most every few seconds. If such a progress report fails, ignore it and go on, unless the answer is `request_ended`: then the request was closed, and you do as for `deployment_request.cancelled`. If your deploy code starts a job and returns, save the job's id in the record and follow the job to its end.

If several copies of the service run, "no worker is on it" in the next step must be true across all of them: let the worker renew a timestamp in the record, for example every 30 seconds, and treat a record as abandoned when that is older than 2 minutes.

*Why what is deployed goes before `succeeded`:* a poll that falls between the two would otherwise see a finished deploy of a setup that is not there, and offer the developer to deploy again. If the report of what is deployed fails, send the end all the same; the next regular report puts it right.

*Check:* with a fake Hourglass, the order of calls is `in_progress`, deploy, deployments report, `succeeded`; and when `in_progress` is answered with `request_ended`, the deploy code is never called.

**Step 6: the reader.** At startup and then at every interval, read the open requests and compare them with your store:

| The read shows | Your store has | Do |
| --- | --- | --- |
| `due` or `in_progress` | `accepted` | Queue it for the worker. (`in_progress` here means that the 200 to your question was lost. Nothing has been started) |
| `due` or `in_progress` | `claimed`, and no worker is on it (you restarted) | Set it to `accepted` and queue it. Nothing has been started yet |
| `in_progress` | `started`, and no worker is on it (you restarted) | Look at the infrastructure. Follow, resume or finish the work if your code can; otherwise clean up and end with `failed`. Do not start from the beginning as if nothing had happened |
| `due` or `in_progress` | `finished` | Send the final report again |
| `due` or `in_progress` | nothing | You lost it. For an undeploy, or a deploy in which no answer is `{"secret_given": true}`, you can make the record again from the read. Otherwise report `failed`: "The automation lost this request. Please submit it again." Do not deploy with a default in place of a secret the developer typed |
| `scheduled` | anything | Wait |
| not in the list | `accepted` or `claimed` with no worker on it, accepted more than 2 minutes ago | It ended or was never stored. Close it and delete its secrets |
| not in the list | `started`, since before you sent this read | It was closed. Do as for `deployment_request.cancelled` |
| not in the list | `finished` | Send the final report again; the answer closes it |
| anything | `closed` | Nothing |

The worker goes on while you read, so an answer can be older than your store. That is why the row for `started` compares times: a request accepted and started after the read was sent is missing from the answer and is not closed.

If the read answers `409 not_configured`, treat it as an empty list. If it fails in any other way, change nothing and try at the next interval. *Check:* with all events ignored, a scheduled request still runs.

**Step 7: the events.** Save or queue what each event asks for, and answer 2xx. `due` does the same as finding the request `due` in the read. For the two hold events, note with each deployed setup the hold id it was deployed under, and skip the teardown if that id is higher than the event's `hold.id`: hold ids only grow, so the event is then a late one about an earlier holder. If a request for the same setup is running, stop it or let it finish before you tear down. After `hold.releasing` that request is still open, so report its end; after `hold.released` it is closed. *Check:* sending an event twice does the work once.

**Step 8: what is deployed.** Build or extend the 60-second report, if this service sends it. *Check:* in the state, `deployments.expires_at` is in the future and `reported_deployed` is right for each setup; one poll later, `poll.last_ok_at` is set.

**Step 9: logs and alerts.** Log ids, setup names, phases, statuses and codes, never bodies. Alert on `401`, `403` and `400` from Hourglass, on a report of what is deployed that has not succeeded for 5 minutes, and on a final report that has not been accepted for 5 minutes.

## 6 Rules that must hold

If your service's design makes one of these hard, change the design or ask. Do not drop the rule.

1. **Deploy only what a request asks for.** Do not deploy because a setup was acquired, or because it is held and not deployed. The developer may not have filled in the form yet, may have cancelled, or may have undeployed on purpose. If the service deploys on `hold.acquired` today, that must stop in the same change that makes it the receiver, and everybody who does not have the feature yet deploys by hand from then on. So agree on the moment with your human.
2. **Start only after `in_progress` is answered 200.** An acceptance is only your side of it. The 200 says that Hourglass has the request, that it is due, and that it has not been cancelled. You need no read before it.
3. **Start each request at most once.** The event, the read and a restart can all point at the same request, and an event can arrive twice. `in_progress` is no lock: Hourglass answers 200 again for a request that is already in progress. So the lock is yours: the atomic claim of step 3, on the request id.
4. **Never start a cancelled or replaced request.** Rule 2 covers it, if you ask right before you start and not earlier. Keep an old request until the read, a `cancelled` event or an answer says that it ended. A new one that names it in `replaces` does not end it: if you refuse the new one, the old one stands.
5. **Never log a secret, and keep it no longer than the request.** Hourglass promises its users that it does not store what they type there. Your service must not break that promise for it.
6. **Verify the signature before you use the body.** The endpoint starts deployments and deletions, and the signature is the only proof that Hourglass asked.
7. **Answer in time, and do the work afterwards.** After 30 seconds the developer has been told that automation is unavailable and Hourglass has dropped the request, whatever you answer.
8. **Always report an end.** A request in progress has no time limit. Until you report `succeeded` or `failed`, the developer can neither cancel it nor ask for anything else, and only an admin can close it. Every path out of your worker, a crash included, must lead to a final report. Put a time limit on the work itself.
9. **Report a failure in words a developer can act on**: what went wrong and what to do now, in one or two sentences. They see your `message` and nothing else.
10. **Leave no half-built setup behind after a failure.** Clean up, or list the setup as deployed. While it is not listed the developer can ask for a deploy but not for an undeploy, and the next deploy would meet the leftovers.
11. **Survive a restart.** Events that were sent while you were down are gone. Save before you act, and find due work by reading.
12. **When unsure, do nothing to the infrastructure.** Do not touch a setup you are not responsible for, and do not delete a deployed setup that nobody holds unless your human has said so.

## 7 Tests

### In the service's own test suite

Use a fake Hourglass (a small HTTP server that records calls and gives the answers you set) and a fake in place of the deploy and undeploy code. Test at least:

1. **Signature:** the example passes; a changed body, a wrong secret and a missing header get 401 and store nothing.
2. **Accept:** the record exists when the answer is sent, and the deploy code has not been called.
3. **Refuse:** each check of your mapping gives its message at its field; an unknown key is refused; two problems give two messages.
4. **Presets:** `{"preset": "latest_passed"}` is worked out and reported in `resolved`; `{"text": "latest_passed"}` is treated as typed text.
5. **Test request:** answered by the same checks, with `setup` and `hold` `null`; nothing stored, nothing started.
6. **Order:** no deploy before the 200 to `in_progress`; the report of what is deployed before `succeeded`.
7. **Not allowed to start:** `request_ended`, `not_configured`, `conflict`, and `404` after 2 minutes: no deploy. `404` twice and then `200`: one deploy.
8. **Once only:** the `due` event twice, plus the read, plus a second worker: one deploy.
9. **No events:** a scheduled request that only the read shows as `due` is carried out.
10. **Cancelled:** a `cancelled` event, or an accepted request that is missing from the read for more than 2 minutes: never started, secrets gone.
11. **Changed:** a second submit with `replaces`: once the read lists only the new one, only the new one runs. If the new one is refused, the old one still runs.
12. **Failure:** an error from the deploy code gives `failed` with a readable message of at most 500 characters.
13. **Final report:** a network error, then `500`, then `200`: sent three times, the deploy called once. A `400` is followed by a plain report that ends the request.
14. **Restart** in each of the states `accepted`, `claimed`, `started` and `finished`: no second deploy, and the request ends.
15. **Secrets:** send a random value as a secret through an accept, a refusal, a success and a failure, then search the logs, the messages and the reports for it. Not found.
16. **Undeploy:** `answers` is `{}`; a setup that is already gone is a success.
17. **What is deployed:** a failed query of the infrastructure sends no report.

### Check it against a real Hourglass

Do this with your human and an admin, on a setup that may be deployed and deleted. Use a trial Hourglass if there is one. To bring one up on a workstation, clone the Hourglass repository and follow [e2e/README.md](https://github.com/panset/hourglass/blob/main/e2e/README.md), which names the script `e2e/integration-stack.sh` for a stack that you keep running, and the ports. You need: the receiver in the Hourglass config, both scopes, a saved form, the reports being sent, and `poll.last_ok_at` set. Polls run every 5 minutes by default; on a trial instance the admin can set the interval to 1 minute in Admin, Settings.

| | Who does what | What Hourglass shows | What your service shows |
| --- | --- | --- | --- |
| 1 | The admin opens Admin, Automation | In the checklist, Form, Receiver and Service account are "Ready" | The read answers `409 not_configured` |
| 2 | "Send a test request" with good answers | "Accepted by automation in ... Nothing was stored or deployed." | One submit with `test: true`; the store is empty |
| 3 | The same with a value you refuse | Your message at its field | A refusal; the store is empty |
| 4 | The admin adds the tester's sign-in email under Testers, chooses Testing and then Apply. The tester must have signed in once and be allowed to acquire setups; the built-in `admin` account cannot be one | "Automated deployment is in testing." | The read answers 200 with `"mode": "testing"` |
| 5 | The tester chooses Acquire on the Setups page, and in the dialog Acquire, not "Acquire and deploy" | The row has a Deploy button | **Nothing is deployed** |
| 6 | Deploy, for a few minutes ahead | "Deploys" and the time, under the setup's state | Accepted; the read shows it `scheduled` |
| 7 | Wait for the time | "Deploy starting", then "Deploy in progress" with your message | A `due` event; `in_progress` answered 200; the deploy runs |
| 8 | The deploy ends | "Deployed by automation"; after the next poll the badge "Deployed" | `succeeded` answered 200; the setup is in the report of what is deployed |
| 9 | Undeploy now, with "Release ... when it is deleted" ticked | "Undeploy in progress", then "Undeployed by automation"; after the next poll the setup is free | `succeeded`; a report without the setup; then `hold.released` |
| 10 | Acquire again, schedule a deploy, change it, then cancel it | The row no longer names a time | Two submits, the second with `replaces`; `cancelled` with `replaced`, then with `holder`; no deploy |
| 11 | Schedule a deploy, and restart your service before its time and again while it runs | It goes on to an end | One deploy, and one final report accepted |
| 12 | Make a deploy fail on purpose | "Deploy failed" with your message; the tester still holds the setup and has a Deploy button | `failed` answered 200 |
| 13 | Release a deployed setup without an undeploy | "Releasing", and free after the next poll that sees it gone | `hold.releasing`; the teardown; `hold.released` |

If a Deploy or Undeploy button is missing, wait for the next successful poll: Hourglass offers neither until it knows whether the setup is deployed. If it stays missing, look at `poll.last_ok_at` and the two `expires_at` in the state. Search your logs for the passwords that were typed in these steps; there must be none.

## 8 What to tell and what to ask your human

**Ask, and do not decide yourself:**

- Anything that changes what a deploy or undeploy does: new defaults, sizes, versions, skipped steps, deploying over an existing setup.
- What "deployed" means for a setup, when the codebase does not say it.
- Whether this service tears down a setup when its holder releases it, and what happens to a deployed setup that nobody holds.
- When to stop deploying on `hold.acquired`, if the service does that.
- Where secrets are stored, new credentials, new scopes, opening a port or publishing the receiver's URL.
- Which fields the form has and what a preset means. Propose; the admin saves it.
- Turning the feature to Testing or On. Never do this yourself, even if you were given an admin's access.
- How lab pressure is computed, if this service has to report it.

**Tell them at the end:**

1. What you built, in a few sentences, with the files you changed and how to switch it off.
2. The mapping from form keys to parameters, with every default you use.
3. What the admin still has to do: the scopes, the receiver key and restart, the form, testers.
4. Which tests ran and how they ended, and which steps of the check against a real Hourglass were done, by number. Say plainly what was not tested.
5. What changes for people: what no longer deploys by itself, and from when.
6. What the service does when it is restarted during a deploy, and what it cannot recover from.
7. Where secrets are kept, and when they are deleted.

## 9 Errors

| Where | What you see | Meaning | Do |
| --- | --- | --- | --- |
| Any call to Hourglass | `401 unauthenticated` | Token missing, wrong, expired or revoked, or the account is disabled | Alert. Do not retry in a tight loop |
| | `403 forbidden` | The account lacks the scope for this route | Ask the admin to add it. The token stays |
| | `429 rate_limited` | 5 failed attempts to authenticate from your address within 15 minutes; further ones get this. A valid token is never refused for this | Wait for the seconds in `Retry-After`, then check the token |
| | `400 validation` | The body is wrong: the content type, an unknown member, a text over its limit, a time more than 2 minutes ahead. `message` says which | Fix the service. Do not repeat it unchanged |
| | `5xx`, no connection | Hourglass is restarting or unhealthy | Try again |
| The read, a status | `409 not_configured` | The feature is off and no request is open | Go on polling |
| | `404` with the message `not found` | The route does not exist: an older Hourglass, or a wrong URL | Check the version and the base URL |
| A status | `404 not_found`, "Request not found." | Not stored yet, never stored, or forgotten 90 days after its end | Within 2 minutes of accepting, try again. Later, drop it |
| | `409 request_ended` | Cancelled, or already ended by your own report | Stop and drop it |
| | `409 conflict` | Not due yet | Wait for `due` |
| | `409 stale_report` | You sent an `observed_at` older than your last one | Leave `observed_at` out |
| What is deployed, pressure | `409 stale_report` | Hourglass has a newer report | Drop this one |
| | `409 not_configured` | Hourglass is not configured to take this report; the message names the key | Do not send it, or ask the operator |
| The developer's page | "Automation is unavailable." | Your answer to a submit was not a decision in time | Have the admin send a test request: it shows the reason |
| | "It is not known yet whether ... is deployed." | No successful poll since Hourglass started or since the last success | Wait for a poll. Check that both reports arrive |
