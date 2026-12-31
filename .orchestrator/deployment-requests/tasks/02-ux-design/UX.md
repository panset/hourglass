# UX design: automated deployment requests

Tasks 02, 02b (after the review of task 03), 02c (after the owner's answers), 03e (after the check of task 03d and the owner's second round) and 03g (after the re-check of task 03f and the third round), 2026-12-29. Design only. The contract is `docs/design/deployment-requests-requirements.md`
(DEP-1 to DEP-30); the design is `docs/design/deployment-requests.md` ("the design", section H above all).
Everything here follows `docs/ui-notes.md` unless section 16 says otherwise.

How to read it: text in "double quotes" is the exact wording. `{brand}` is the product name from
`useBrand()`, never a literal. `{setup}`, `{time}` and so on are filled in. Names in examples are invented.
Wireframes show the 1280 px window.

Contents: 1 Vocabulary · 2 Setups row · 3 Deploy dialog · 4 Outcomes of a submit · 5 Acquire and deploy ·
6 Details · 7 Undeploy · 8 Transfer and Release · 9 Automation page · 10 Form editor · 11 Service accounts ·
12 States, focus, narrow widths, screen readers · 13 Wireframe index · 14 Traceability ·
15 What the UI needs from the API · 16 Departures · 17 Owner's answers

The owner has answered every open question (section 17). Nothing here is a default or an option any more. The
requirements and the design are being changed to match at exactly those points.

### Changes after the owner's answers (02c)

| Answer | What changed | Where |
| --- | --- | --- |
| 1a | The Setups row and the clickable status text stand as designed | 2.2 to 2.4 |
| 2a | Release asks first while a deploy is starting or in progress | 8.2, 12.3 |
| 3a | My usage follows the Setups badge rule; the other version is removed | 8.3, 15 |
| 4a | The holder sees an admin's reason in the details | 6.1, 9.5 |
| 5a | A secret is never required | 3.6, 10.3, 15 |
| 6a | Nothing under the badge once a poll has confirmed a success | 2.2, 2.6 |
| 7a | A "Show" button on every secret field | 3.3, 3.9 |
| 8b | The approved response fields; the editor when the form was saved by someone else | 15, 10.2, 9.5 |
| 9a | No screen changes | 17 |

### Changes after the second round (03e)

| Answer | What changed | Where |
| --- | --- | --- |
| 10c | One table decides the status lines, the same as in design H; it uses `confirmed`, which a poll sets once. The rows have new numbers | 2.2, 2.4, 6.1, 7, 15 |
| 11a | Release asks when the deploy is overdue too, as written | 8.2 |
| 12a | The row is cleared after a confirmed undeploy too, as written | 2.2 |
| 13b | The page reads the hold again before it releases, where answer 15b says | 8.2 |
| 14 | No change | 6.1 |

### Changes after the third round (03g)

| Answer | What changed | Where |
| --- | --- | --- |
| 15b | Release reads the hold again only when the page showed an open request for it; every other release is as today | 8.2 |
| 16a | No change: a failure stays on the row after a deployment by hand, as written | 2.2 |

### Changes after decision D147 (20b)

- D147: a refusal's text is not kept in the call log, so the checklist and the latest calls show "Refused" only; the admin who sends a test request still sees the text in the dialog (9.3, 9.6, 10.6).

### Changes after the owner's answers of 2026-12-31 (25)

- The admin's request table shows the service's message without "Automation:" before it, as built (1, 9.5).

### Changes after the review

| Finding | What changed | Where |
| --- | --- | --- |
| B1 | Put to the owner; now answer 2a | 8.2 |
| B2 | My usage specified; now answer 3a | 8.3, 15 |
| S1 | A long setup name is cut and no longer widens the table | 2.4 |
| S2 | After a success, until a poll confirms it, the row shows the time and the message | 2.2 |
| S3 | Starting and In progress say why there is no Cancel, and the way out | 6.1 |
| S4 | Deploy on the row, like "Deploy again", opens filled, with the warning about secrets | 3, 6.2, 6.3 |
| S5 | The Undeploy dialog says when a new request replaces a release | 7 |
| S6 | Card "Setup" is now "Checklist" | 9.1, 9.3, 9.7, 12.4 |
| S7 | One order of cards in every value of the setting, the checklist above the requests | 9.1, 9.7 |
| S8 | Each missing checklist item says what to do | 9.3 |
| S9 | A cancelled row says who or why; "Cancel request", "Close request" | 9.5, 15 |
| S10 | "Begins with" is now "Starts as" | 10.3 |
| S11 | The top bar's links ask before dropping form changes | 10.2 |
| S12 | No message for a required secret; the server refuses one | 3.6, 10.3, 15 |
| S13 | Radio groups, `aria-required`, names, focus while sending and on return, answers kept in view | 3.3, 3.6, 6.5, 12.3, 12.5 |
| P1 to P3, P5 to P14 | Applied; P3 for Deploy and Undeploy only | 5.1, 5.2, 4, 2.3, 1, 6.1, 9, 8.1, 3.5, 12, 10, 14 |
| P4 | The toasts applied; the line about paying declined (reason in `RESULT-02b.md`) | 4 |

---

## 1. Vocabulary

| Concept | The word in the UI | Notes |
| --- | --- | --- |
| The customer's integration service | **automation** ("Automation" at the start of a sentence) | No article, no other name. The builder's documents say "integration service"; the UI never does. |
| One ask to deploy or undeploy | **request**; **deployment request** where "request" alone is unclear | |
| Put something on the setup | **Deploy** (button, status); the noun is **deployment** | "Cancel deployment" |
| Take it off again | **Undeploy** (button, status and noun) | "Cancel undeploy" |
| Waiting for its time | **Scheduled** | Row: "Deploys {time}", "Undeploys {time}" |
| Its time has come, nothing reported yet | **Starting** | The API's `due`. "Due" is not used as a status word. |
| Starting for more than 10 minutes | **Overdue** | Replaces "Starting", never beside it |
| Automation reported it running | **In progress** | |
| The two ends | **Succeeded**, **Failed** | |
| Ended before it finished | **Cancelled** | Also for one an admin closed |
| An admin ends a scheduled request | **Cancel** | |
| An admin ends one that is starting or in progress | **Close** | A different word because it does not stop automation |
| A preset | shown by its label; the last choice is **"A specific value"** | |
| Blank secret | **"Automation's default"** | |
| Person who has the feature during testing | **tester** | Admin pages only |
| The configured hook that answers requests | **receiver** | Admin pages only |
| The setting | **Off**, **Testing**, **On for everyone** | |

Every time the feature shows has its zone: "Dec 30, 08:00 PST". The zone is the one in force **at that
time**, so a request in July made in December reads PDT. This needs one new formatter,
`formatDateTimeZone(iso)`, beside `formatDateTime` (today `zoneLabel()` gives the zone of today only). The
UTC value stays in the tooltip, as `Time` does. Durations use `formatDuration`: "in 13 h 20 m",
"1 min ago".

In banners, text written by automation is introduced as such: `Automation: {message}`. In the admin's request
table (9.5) it stands bare under the status badge, on the Setups row under its phase line, and in the details
beside "From automation". It is plain text, never a link or markup.

---

## 2. The Setups row

### 2.1 What decides the row

Only the response decides (UI-5). A row changes only when its setup carries `automation`. The page shows
Deploy when `can_deploy`, Undeploy when `can_undeploy`, and never works either out.

### 2.2 Every state of the holder's own row

The badge is in the State column. Under it are the **status lines**, 12 px text: at most two, and three only in R7
for an undeploy with release that has a message.

**This table alone decides the lines.** It is the table of design section H, with the wording. "Confirmed" is
`confirmed` in the response (section 15): a poll sets it once, when it first agrees with a success, and it stays.

| Row | The hold's latest request | Confirmed | Setup reported | Hold | Line 1 | Line 2 |
| --- | --- | --- | --- | --- | --- | --- |
| R1 | None, or cancelled by the holder or because a release was requested | - | either | either | | |
| R2 | Cancelled by an admin | - | either | either | "Deploy cancelled by an admin" | |
| R3 | Scheduled | - | either | active | "Deploys {time}" | Undeploy with release: "Then releases the setup" |
| R4 | Starting | - | either | active | "Deploy starting" | |
| R4 | Overdue | - | either | active | "Deploy overdue" (amber, 600) | "Was due {time}"; nothing for a request made for now |
| R5 | In progress | - | either | either | "Deploy in progress · 1 min ago" | the message |
| R6 | Failed | - | either | either | "Deploy failed · 2 h ago" (red, 600) | the reason |
| R7 | Succeeded | no | either | either | "Deployed by automation · 1 min ago" | the message, else "Checking the setup". Undeploy with release: the message if there is one, then "Releases when the setup is gone" |
| R8 | Succeeded | yes | either | either | | |

For an undeploy the words are "Undeploy cancelled by an admin", "Undeploys {time}", "Undeploy starting", "Undeploy
overdue", "Undeploy in progress", "Undeploy failed" and "Undeployed by automation".

The badge and the buttons follow the setup and the hold:

| | Setup not reported | Setup reported |
| --- | --- | --- |
| Badge | "Acquired · deploying" in R4 and R5 of a deploy; otherwise "Acquired" | "Deployed" |
| Buttons in R3, R4, R5 | Transfer, Release | Transfer, Release |
| Buttons in R7 before a poll has followed the report | Transfer, Release | Transfer, Release |
| Buttons in every other case | Deploy, Transfer, Release | Undeploy, Transfer, Release |
| Buttons on a hold pending release | none; the "Releasing" badge stands in their place, as today | the same |

Rules:
- "· 1 min ago" is the time since `updated_at`. The hidden text for screen readers says "updated 1 min ago".
- The row follows DEP-14 to the letter: phase, message and last update until a poll has confirmed a success, then
  nothing. So R7 stays when a later poll says otherwise: the service called it done and the setup does not show it. And
  R8 stays empty when the holder later changes the setup by hand. The message stays in the details.
- A failure (R6) shows until the next request, whatever the setup reads: DEP-14 has no exception for it (answer 16a). After
  a failed deploy and a deployment by hand the row reads "Deployed", under it "Deploy failed · 2 h ago" and the reason.
- "Checking the setup" (R7) also stands after a poll that disagreed: every poll checks again.
- A hold pending release shows the same lines. R3 and R4 do not occur there: the start of the release cancels them.
- The page takes Deploy and Undeploy from `can_deploy` and `can_undeploy` (2.1). Neither is allowed for a few minutes
  after a restart of {brand}, before its first poll, in any row.
- The admin's reason (R2) is in the details.
- A setup deployed by hand while its deploy is still scheduled reads "Deployed" over "Deploys {time}".
- With an offered transfer the middle button reads "Transfer pending", as today; Deploy or Undeploy stays.
- Nothing explains a missing Deploy button when no poll has succeeded since the start. It is rare, short, and
  the admin sees it under Collector health.

Deploy and Undeploy are secondary buttons. The filled button on this page stays for Acquire and Review, so a
developer who deploys by hand is not pushed. They stand leftmost, so Transfer and Release keep their places
at the right edge in every state. Accessible names: "Deploy lab-03", "Undeploy lab-12".

### 2.3 The status lines open the details

The lines are one button, styled like the cost button: text colour, dotted underline on line 1, solid blue
on hover. It opens the details dialog with focus on "Deployment". The reason, the answers, Change and
Cancel are there, and nobody looks for them behind a price. No control is added: the text is there anyway.
Accessible name: "Deploy in progress, updated 1 min ago. Installing, step 3 of 5. Deployment details for
lab-03".

The message is cut to one line at 200 px with an ellipsis; the full text is its tooltip and is in the details.
Lines with a time wrap and are never cut. The button is at least 24 px high.

### 2.4 Column widths

The table is 1152 px wide (page 1216 px less two 32 px gutters). Two sets of widths:

| Column | Today; kept when no setup in the response has `automation` | When one has |
| --- | --- | --- |
| Setup | the rest (228) | the rest (168) |
| State | 176 | 224 |
| Held by | 296 | 264 |
| Cost | 176 | 176 |
| Action | 276 | 320 |

- Three buttons need 314 px: Undeploy 98, Transfer 90, Release 86, two gaps of 8, padding 24 (measured with
  the macOS system font; Inter may be a few pixels wider).
- State has 200 px for text, enough for "Deploy failed · 23 h 59 m ago". Longer lines, such as "Undeploy in progress
  · 23 h 59 m ago" or a zone like GMT+5:30, wrap onto one more line.
- Setup has 144 px for the name, in the wide set only: about 18 characters of bold text (an estimate). A longer name
  is cut there with an ellipsis and its full text in the tooltip, and does not widen the column, so the page does
  not scroll sideways at 1280 px (UI-20). The full name is also in the title of the details.
- Held by gives up 32 px. "Maximilian Featherstone · 12 d 23 h" still fits (253 px with padding).
- With "Transfer pending" beside Deploy or Undeploy the action needs 371 px. The table already lets wider
  content widen its column, and the browser takes the room from columns with some to spare; so the columns shift
  while that offer lasts, and with full columns the table may scroll in its own scroller. A permanent 376 px would take the
  room from every other row for a rare state.
- Once the wide set applies it stays until the page is left, so columns do not jump between refreshes.
- A row with one status line keeps today's height (64 px). A row with two is about 12 px taller, and a third or a wrapped
  line adds 17 px; only the holder's own row can grow.
- **Check first.** These widths come from one font measured by a script. Task 17 looks at the page at 1280 px in a
  browser, on a Mac and on Windows or Linux, with a 32-character name, a deployed own hold, a failed request and a
  pending transfer, before any width goes into a test.

### 2.5 Everyone else's rows

| Viewer | Why nothing changes |
| --- | --- |
| Setting off, or testing and not a tester | No setup has `automation`, so badges, buttons and widths take today's path. The test `UI-27 D105` in `setups.test.tsx:873` passes unedited. |
| A user with the feature, on someone else's hold | That setup has no `automation` (owner decision 7): today's badge, no line, no button. Only column widths differ, and names past 144 px are cut. |
| Manager only, local admin | Never have the feature; no action column, as today. |
| An admin, on someone else's hold | Same as any user. Requests are on the Automation page. |
| A holder whose feature was switched off with a request open | Status lines and Cancel deployment until it ends; no Deploy, Undeploy or Change. |

### 2.6 Wireframe

```
Setups                                                          9 of 11 setups deployed · 2 free
State            Label selector
[All states  v]  [Type or pick a label, e.g. tier=gold   v] [Filter]

Setup     State                            Held by               Cost (tokens / h)
----------------------------------------------------------------------------------------------------------
lab-03    (Acquired)                       You · 3 h             2.0 now · up to 6.0   [Deploy][Transfer][Release]
lab-04    (Acquired)                       You · 1 d 2 h         2.0 now · up to 6.0           [Transfer][Release]
          Deploys Dec 30, 08:00 PST
lab-05    (Acquired · deploying)           You · 40 min          2.0 now · up to 6.0           [Transfer][Release]
          Deploy in progress · 1 min ago
          Installing, step 3 of 5.
lab-07    (Acquired)                       You · 2 d             2.0 now · up to 6.0   [Deploy][Transfer][Release]
          Deploy failed · 2 h ago
          Build 12 could not be downlo…
lab-12    (Deployed)                       You · 5 d             8.0 now · up to 12.0 [Undeploy][Transfer][Release]
lab-13    (Deployed)                       You · 5 d             8.0 now · up to 12.0          [Transfer][Release]
          Undeploys Dec 30, 19:00 PST
          Then releases the setup
lab-14    (Acquired · deploying)           Bob Example · 20 min  2.0 now · up to 6.0
lab-15    (Free)                                                 2.0 now · up to 6.0                    [Acquire]
```

---

## 3. The Deploy dialog

One `Modal`, 520 px, a form dialog: the backdrop does not close it, × and Escape do (D101). Title
"Deploy lab-03". Opened by Deploy on the row, "Deploy again" in the details, "Acquire and deploy", and, as
"Change deployment of lab-03", by Change.

When the hold's last request is a deploy that failed or was cancelled, both Deploy and "Deploy again" open the form
filled with that request's answers that still fit, and "When" on Now. If one of its secrets was given, the banner and
hints of 6.3 show. If those answers cannot be loaded, the form opens as new with the info banner "Your earlier answers
could not be loaded."

### 3.1 Order

1. Banner: a refusal, or a notice (3.6, 4, 5).
2. The form's fields in the admin's order. A dependent field stands where the admin put it.
3. A rule, then "When".
4. Footer, always in view: submit button, "Cancel".

When the setup is offered to someone, an info line stands above the fields: "You have offered lab-03 to
{name}. If the transfer is accepted, this request is cancelled."

### 3.2 Labels, help, errors

- Label above the control (13 px, 600). A field that may stay empty has "(optional)" after its label, as
  "Expires (optional)" does today. Checkboxes and secrets do not get it.
- The admin's help is the hint under the control. The error is under the hint in red, tied with
  `aria-describedby`; the control has `aria-invalid`. This is the `Field` component.
- An error goes when its field is edited.
- Required controls have `aria-required`.

### 3.3 Field types

| Type | Control | Starts as |
| --- | --- | --- |
| Text | One-line input | The default, else empty |
| Text with presets | A `fieldset` with the label as legend; a radio per preset in the admin's order, then "A specific value". The text box shows only while "A specific value" is chosen, indented under it, with accessible name "{label}: specific value". | The default (a preset, or "A specific value" with the default text). Without a default: "A specific value", empty |
| Choice | Select. | The default. Without one: "Choose…" when required, "No answer" when optional. An optional choice always lists "No answer" first. |
| Secret | `type="password"`, `autocomplete="new-password"`, with a "Show" button | Always empty |
| Checkbox | Checkbox with its label at the right | The default, else unticked |

- A text field with presets is a `radiogroup` named by its legend, with help and error tied to the group by
  `aria-describedby`. The error stands under the text box when that is showing, else under the group. Focus on an
  error goes to the text box, else to the chosen radio.
- Changing a radio keeps the text typed in the box, in case the developer goes back.
- Choosing "A specific value" does not move focus; the box is next in Tab order.
- Every secret field has this hint after the admin's help: "Blank uses automation's default. {brand} does not
  keep what you type."
- **The "Show" button.** Every secret field has one, at the right of its input, also in Change, Preview and the test
  request.
  - It reads "Show" while the value is masked and "Hide" while it is visible. Accessible names: "Show Access code",
    "Hide Access code". The name says the state, so there is no `aria-pressed` as well.
  - Pressing it changes this field only. Focus stays on the button, so its new name is heard. It is the next Tab stop
    after the input, and a plain button that sends nothing.
  - Every field starts masked. A field is masked again when the request is sent, so also after a refusal; when the
    form is loaded again; when the field is hidden by another answer; and when the dialog closes. What was typed stays
    after a refusal, as every answer does.
  - While visible, the input keeps `autocomplete="new-password"` and has `spellcheck="false"` and
    `autocapitalize="none"`, so the browser does not check or change the value.
  - While sending it is disabled, with the fields.
- Inputs take at most 500 characters.

### 3.4 Dependent fields

- They appear or disappear as soon as the controlling answer changes. Focus stays on the controlling field.
- An answer typed into a field that is then hidden is kept in the dialog's memory and comes back if the field
  does. It is not sent and not checked.
- A polite status line says "Added: Replicas, Region." or "Removed: Replicas, Region." (fields by label).

### 3.5 When

A `fieldset` with legend "When" and two radios: "Now" (selected) and "At a set time". The second shows a
`datetime-local` input under it, empty, with `min` set to now:

- Label: "Date and time ({zone})", the zone of the chosen time, or today's while the input is empty.
- Hint once a time is entered: "{time}, in 13 h 20 m". It confirms the day in the product's own format, and
  the duration catches a wrong month or year, which that format does not show.
- A past time: error "Choose a time in the future." under the input as soon as the field is left, and again at
  submit. The same text comes from the server (`run_at`).
- Nothing entered at submit: "Choose a date and time."

Under the group, one muted line: "You keep holding lab-03 while you wait." for a set time; nothing for Now.
It does not mention the price: the request never changes it (DEP-17).

### 3.6 Submitting

| Choice | Submit button |
| --- | --- |
| Now | "Deploy now" |
| At a set time | "Schedule deployment" |

- The button is enabled at all times except while loading or sending. A disabled button would not say what is
  missing.
- Enter in a field does not submit: with defaults filled in, a stray Enter could start a deployment. The
  buttons are plain buttons, not a form's submit.
- Checked in the browser first, with the same rules as the server (design B2):

| Problem | Message at the field |
| --- | --- |
| Empty required text or preset text | "Enter a value." |
| Empty required choice | "Choose a value." |
| Required checkbox not ticked | "Tick this to continue." |
| Too long | "Use 500 characters or fewer." |

  Focus goes to the first field in error. When there are two or more, the banner says "{n} fields need an
  answer. The first is {label}."
- While sending (up to 30 seconds): fields and Cancel are disabled. Focus stays on the submit button, which reads
  "Sending…" and is `aria-disabled`, not `disabled`, so focus is not lost; pressing it does nothing. A status line above the footer buttons says "Automation is checking your request. This can take up to 30
  seconds." ×, Escape and Cancel do nothing (D101, busy).

### 3.7 Loading

The form is fetched when the dialog opens. Until then the body reads "Loading the form…" (`role="status"`)
and the submit button is disabled. If it fails: error Alert with the API's message, and "Retry". When the form arrives, focus
moves to the first field if the user has not moved it. A form with no fields shows "When" only.

### 3.8 Two fields and twenty

The dialog grows to 90% of the window height; then its body scrolls and the title and footer stay. One column
at any length: dependent fields would jump between columns. Twenty fields are about 1500 px of scrolling; the
error focus and the banner's field name do the finding. No steps, no search, no collapsing.

### 3.9 Wireframes

Two fields:

```
+------------------------------------------------------+
| Deploy lab-03                                      × |
|------------------------------------------------------|
| Channel                                              |
| [stable                                          v]  |
| Which line to install.                               |
|                                                      |
| Access code                                          |
| [                                         ] [Show]   |
| Blank uses automation's default. Hourglass does not  |
| keep what you type.                                  |
|------------------------------------------------------|
| When                                                 |
| (•) Now                                              |
| ( ) At a set time                                    |
|------------------------------------------------------|
| [Deploy now] [Cancel]                                |
+------------------------------------------------------+
```

With presets, a dependent field, a set time and a refusal:

```
+------------------------------------------------------+
| Deploy lab-03                                      × |
|------------------------------------------------------|
| ! Automation did not accept this request. Nothing    |
|   was scheduled. See Build below.                    |
|                                                      |
| Channel                                              |
| [next                                            v]  |
|                                                      |
| Replicas                                             |
| [3                                               v]  |
|                                                      |
| Build                                                |
| ( ) Latest that passed checks                        |
| (•) A specific value                                 |
|     [12                                           ]  |
|     Build 12 has not passed checks.            (red) |
|                                                    ^ |
| Access code                                        # |
| [••••••••                                 ] [Show] v |
|------------------------------------------------------|
| When                                                 |
| ( ) Now                                              |
| (•) At a set time                                    |
|     Date and time (PST)                              |
|     [12/30/2026, 08:00 AM                         ]  |
|     Dec 30, 08:00 PST, in 13 h 20 m                  |
| You keep holding lab-03 while you wait.              |
|------------------------------------------------------|
| [Schedule deployment] [Cancel]                       |
+------------------------------------------------------+
```

---

## 4. Every outcome of a submit

This section covers Deploy, Undeploy and Change. "Dialog stays" means every answer is kept, secrets included,
and the list behind it reloads.

| Outcome | What the user sees |
| --- | --- |
| Accepted, now | Dialog closes. Toast "Deployment requested for lab-03." / "Undeploy requested for lab-12." The row shows "Deploy starting". |
| Accepted, later | Dialog closes. Toast "Deployment of lab-03 scheduled for {time}." / "Undeploy of lab-12 scheduled for {time}." |
| Undeploy accepted with the release ticked | The undeploy toast, now or later, ends with "It is released when it is deleted." |
| Change accepted | Dialog closes. Toast "Changed. lab-03 deploys {time}." / "Changed. Deployment requested for lab-03." Undeploy: "Changed. lab-12 undeploys {time}." / "Changed. Undeploy requested for lab-12." |
| Refused, general message (`deployment_refused`) | Dialog stays. Error banner: "Automation did not accept this request. {nothing}" and, on its own line, "Automation: {message}" |
| Refused, with field messages | Dialog stays. Banner: "Automation did not accept this request. {nothing} See {labels} below." Each message is at its field. Focus goes to the first of them. |
| Automation unavailable (`automation_unavailable`) | Dialog stays. Banner: "Automation is unavailable. {nothing} Try again later, or deploy lab-03 yourself." For an undeploy: "Automation is unavailable. {nothing} Try again later." |
| Form changed (`form_changed`) | Dialog stays, loads the form again and keeps the answers that still fit. Warning banner: "The form has changed. Check your answers, then send the request again." |
| Refused by {brand}'s own check (400) | Dialog stays. The API's message at its field (`answers.<key>`, `run_at`); without a field, in the banner. |
| No answer from {brand} (network) | Dialog stays. Banner: "Cannot reach the server. Your request may have been sent. You can send it again: if it was, you are told." For a change: "Cannot reach the server. Your change may have been made. Check lab-04 on the Setups page before you send it again." |
| Any other error (5xx) | Dialog stays. Banner: the API's message. |

`{nothing}` says what did not happen:

| Case | Text |
| --- | --- |
| Now | "Nothing was started." |
| At a set time | "Nothing was scheduled." |
| Change | "Your scheduled request is unchanged." |

Details of a refusal:
- When automation's general message is the API's own default sentence, or repeats one field's message, the
  "Automation:" line is left out, so nothing is said twice.
- A message for a field that is not showing goes in the banner as "{label}: {message}".
- The banner is an error `Alert` at the top of the body, scrolled into view.
- The browser can lose its connection while {brand} carries on, which is why the network text does not claim
  that nothing happened. A second Deploy is safe, because the server answers `request_open`. A second Change is not
  so clear: if the first was made, the server answers `request_ended`, as if it had failed.

**The hold or request changed meanwhile.** No answer can fix these, so the body is replaced by one sentence,
the title stays, the only button is "Close", and the list reloads.

| Code | Sentence |
| --- | --- |
| `hold_ended` | "Your hold on lab-03 has ended. Nothing was requested." |
| `setup_not_held` | "lab-03 is free now. Acquire it first." |
| `not_holder` | "You no longer hold lab-03. Nothing was requested." |
| `request_open` | "lab-03 already has an open request. Its status is on the Setups page." |
| `conflict` | The API's message, then "Nothing was requested." |
| `not_configured` | "Automated deployment is not turned on. Nothing was requested." |
| Change: `request_ended` | "The scheduled request has already ended. Your change was not made." |
| Change: `conflict` | "The scheduled request has already started. Your change was not made." |

A refresh never closes or changes an open Deploy, Change or Undeploy dialog. The submit finds out.

**The session expired.** A 401 sends the whole app to the sign-in page, as today, and the dialog's answers are
gone; they must not be stored, because they may hold secrets. When it was the submit that got the 401, a
warning toast shows over the sign-in page: "Your session ended. The request for lab-03 was not sent. Sign in
and fill in the form again." (`ToastProvider` is outside the gate, so the toast survives.) When a background
refresh got it, the sign-in page shows as today, without a message.

---

## 5. Acquire and deploy

### 5.1 The Acquire dialog

Only when the free setup's `automation.can_acquire_and_deploy` is true does the dialog gain one sentence and
one button. Otherwise it is as today.

```
+------------------------------------------------------+
| Acquire lab-15?                                    × |
|------------------------------------------------------|
| Cost now 2.0 tokens / h, up to 6.0 tokens / h at the |
| highest multiplier (3×).                             |
|                                                      |
| Automation can deploy lab-15 for you, now or at a    |
| set time. Acquire and deploy opens the form next.    |
| You can also ask later.                              |
|------------------------------------------------------|
| [Acquire] [Acquire and deploy] [Cancel]              |
+------------------------------------------------------+
```

"Acquire" stays the filled button and does what it does today. "Acquire and deploy" is secondary. Focus starts
on Cancel, as today. It is a confirmation, so the backdrop closes it. At narrow widths the buttons wrap.

### 5.2 Step by step

| Step | What the developer sees |
| --- | --- |
| Clicks "Acquire and deploy" | All buttons disabled while the setup is acquired. |
| Acquiring fails (balance, limit, veto) | The error in the Acquire dialog, as today. No form. |
| Acquired | No toast; the banner says it. The Acquire dialog closes and "Deploy lab-15" opens with an info banner: "You now hold lab-15. If you close this form you keep it, and can deploy it later." |
| Closes the form (Cancel, ×, Escape) | Toast "You still hold lab-15. No deployment was requested." The row reads You, Acquired, with Deploy. |
| Request refused | The banner of section 4 replaces the info banner. Its middle sentence reads "Nothing was started, and you still hold lab-15." ("Nothing was scheduled, and…"), before "See Build below." |
| Automation unavailable | "Automation is unavailable. Nothing was started, and you still hold lab-15. Try again later, or deploy it yourself." |
| Form cannot load, or feature just turned off | The text of 3.7 or 4, plus "You still hold lab-15." |
| Accepted | As section 4. |

Focus: on the first field of the Deploy dialog. When it closes, focus goes to the Deploy button of that row if
it is there, else to the page heading. The Acquire button that opened the chain is gone.

---

## 6. The details dialog

### 6.1 The Deployment section

A new h3 "Deployment", between Price and Holder, only when the setup carries `automation.request`. Price stays
first: it is three short lines, so both are in view, and the cost button still lands where it does today.

Opened from the status lines, focus is on the "Deployment" heading; from the cost button, on "Price".

A label and value list (`panelList`), in this order. Lines without a value are left out.

| Row | Shows in | Value |
| --- | --- | --- |
| Request | every phase | "Deploy" or "Undeploy" |
| Status | every phase | a badge, grey for all but Overdue (amber) and Failed (red), as on the Automation page |
| Starts | scheduled | "{time}, in 13 h 20 m" |
| Was due | starting (only when it had a set time), overdue | "{time}" |
| From automation | in progress, succeeded, failed | the message, then, muted, "updated 1 min ago" while in progress or "{time}" after the end. Without a message, the time only. |
| Cancelled | cancelled | who or why, see below |
| Requested | every phase | "{time}" |
| After it is deleted | undeploy, every phase | "Release lab-12" or "Keep holding lab-12" |

`Badge` has no red tone today: add one (`--color-red`). The word carries the meaning, not the colour.

**Answers** (deploy only): a muted caption "Answers", then one row per field under the label it was submitted
with:

| Field | Value |
| --- | --- |
| Text, choice | the text |
| Preset | its label: "Latest that passed checks" |
| Any field automation resolved | the resolved value, then the answer, muted: "5.0.4-207 (Latest that passed checks)". When both are equal, once. |
| Secret | "Given" or "Automation's default" |
| Checkbox | "Yes" or "No" |
| Not answered | "No answer" |

**A sentence under the list**, when there is something to say:

| Phase | Sentence |
| --- | --- |
| Scheduled, `can_change` false | "This request can no longer be changed. It still runs at its time." |
| Starting | "If automation does not start this within 10 minutes, it turns to Overdue and you can cancel it." |
| Overdue | "Automation has not started this. You can cancel it and ask again, or tell your admin." |
| In progress | "A request that automation has started cannot be cancelled. If it has stopped, ask an admin to close it." |
| Deploy failed | "You still hold lab-07. Deploy again, or release it on the Setups page." |
| Undeploy failed | "Nothing was released. You still hold lab-12." |
| Undeploy succeeded with release, not confirmed | "lab-12 is released when it is no longer reported deployed." |

**Cancelled row**, by reason: holder "By you"; admin "By an admin: {reason}"; `hold_releasing` "Because you
asked to release the setup". The other reasons end the hold, so the holder no longer sees them; a request that
was replaced is never the latest one.

### 6.2 Actions, in the footer

| Phase | Footer |
| --- | --- |
| Scheduled | "Change" · "Cancel deployment" (undeploy: "Cancel undeploy") · "Close" |
| Overdue | "Cancel deployment" / "Cancel undeploy" · "Close" |
| Starting, in progress, succeeded, cancelled | "Close" |
| Failed deploy, when `can_deploy` | "Deploy again" · "Close" |
| Failed undeploy, when `can_undeploy` | "Undeploy again" · "Close" |

Change shows only with `can_change`, Cancel only with `can_cancel`. They are in the footer because the body
scrolls, and because `Modal` puts focus on the first control in the body, which would skip the headings.
Release is not repeated here: it is on the row.

"Deploy again" opens the Deploy dialog as Deploy on that row does (section 3).

One dialog at a time: an action closes the details and opens its own dialog. Dismissing that dialog returns to
the details; finishing it returns to the page.

### 6.3 Change

The banner and hints below also apply to a deploy after a failed or cancelled one (section 3).

The Deploy dialog, titled "Change deployment of lab-04", filled with the current form, the old answers that
still fit, and the old time. When a secret was given before, a warning banner: "Type your secret answers again.
{brand} did not keep them, and a blank one now means automation's default." The hint of each such field reads
"You gave one before. Type it again, or leave it blank for automation's default."

Submit buttons: "Save and deploy now", "Save and schedule".

For an undeploy: the Undeploy dialog, titled "Change undeploy of lab-13", with "Save and undeploy now" and
"Save and schedule".

### 6.4 Cancel deployment

A confirmation, because the answers cannot be brought back:

- Title "Cancel the deployment of lab-04?" / "Cancel the undeploy of lab-13?"
- Body "It will not run on {time}. You keep holding lab-04, and can ask again at any time." Overdue: "Automation
  has not started it. You keep holding lab-04, and can ask again at any time."
- Buttons "Cancel deployment" (red; "Cancel undeploy") and "Keep it" (focused). The second is not "Cancel",
  which would mean two things here.
- Success: toast "Cancelled the deployment of lab-04." / "Cancelled the undeploy of lab-13."
- It started or ended meanwhile: the error in the dialog, "It has already started and cannot be cancelled." or
  "This request has already ended.", and the list reloads.

### 6.5 Loading and failure

The list gives phase, time and message at once. The answers come from the request's own route, read when the
dialog opens and again when the phase or update time changes. The first time: "Loading the answers…"
(`role="status"`). When they are read again, the earlier ones stay in view. On failure:
"Could not load the answers." and "Retry". The rest of the section stays.

### 6.6 Wireframes

```
+------------------------------------------------------+
| Details: lab-04                                    × |
|------------------------------------------------------|
| Price                                                |
| Cost now      2.0 tokens / h                         |
| Up to         6.0 tokens / h at the highest          |
|               multiplier (3×)                        |
|                                                      |
| Deployment                                           |
| Request       Deploy                                 |
| Status        (Scheduled)                            |
| Starts        Dec 30, 08:00 PST, in 13 h 20 m        |
| Requested     Dec 29, 18:40 PST                      |
| Answers                                              |
| Channel       next                                   |
| Replicas      3                                      |
| Build         Latest that passed checks              |
| Access code   Given                                  |
|                                                      |
| Holder ...                                           |
|------------------------------------------------------|
| [Change] [Cancel deployment] [Close]                 |
+------------------------------------------------------+

| Deployment                    (in progress)          |
| Request          Deploy                              |
| Status           (In progress)                       |
| From automation  Installing, step 3 of 5.            |
|                  updated 1 min ago                   |
| Requested        Dec 29, 18:40 PST                   |
| Answers                                              |
| Build            5.0.4-207 (Latest that passed       |
|                  checks)                             |
|------------------------------------------------------|
| [Close]                                              |

| Deployment                    (failed)               |
| Request          Deploy                              |
| Status           (Failed)                            |
| From automation  Build 12 could not be downloaded.   |
|                  Dec 30, 08:42 PST                   |
| Requested        Dec 29, 18:40 PST                   |
| Answers ...                                          |
| You still hold lab-07. Deploy again, or release it   |
| on the Setups page.                                  |
|------------------------------------------------------|
| [Deploy again] [Close]                               |
```

---

## 7. The Undeploy dialog

Title "Undeploy lab-12". A form dialog. Body: "Automation deletes what is deployed on lab-12.", "When" as in
3.5, then the checkbox, **not ticked** (owner decision 6), with the sentence for the current choice under it.

| Checkbox "Release lab-12 when it is deleted" | Sentence |
| --- | --- |
| Not ticked | "You keep holding lab-12 and keep paying for it until you release it." |
| Ticked | "lab-12 is released once automation has finished and it is no longer reported deployed. You stop paying then. If the undeploy fails, you keep holding it and keep paying." |

The sentence is a polite live region tied to the checkbox, so a change is heard. It gives no price: the price
after an undeploy depends on what is reported then, and the UI does not compute one (UI-1).

When the row reads "Releases when the setup is gone" (R7), an info line stands first: "lab-12 is set to be released
when it is gone. A new request replaces that. Tick the box to keep it." The box still starts unticked.

For a set time, the line under "When" reads: "Until then lab-12 stays deployed and you keep paying for it."

Submit buttons: "Undeploy now", "Schedule undeploy". Both red, as other actions that delete something are.
Focus starts on "Now"; Enter does not submit.

```
+------------------------------------------------------+
| Undeploy lab-12                                    × |
|------------------------------------------------------|
| Automation deletes what is deployed on lab-12.       |
|                                                      |
| When                                                 |
| (•) Now                                              |
| ( ) At a set time                                    |
|                                                      |
| [ ] Release lab-12 when it is deleted                |
|     You keep holding lab-12 and keep paying for it   |
|     until you release it.                            |
|------------------------------------------------------|
| [Undeploy now] [Cancel]                              |
+------------------------------------------------------+
```

---

## 8. Transfer and Release

### 8.1 Transfer

A warning Alert in the owner's dialog, above the buttons, on Setups and My usage alike, whenever the hold has
an open request. It shows both when offering and while waiting for an answer, because a request can be made
after the offer.

| Open request | Sentence |
| --- | --- |
| Deploy, scheduled | "lab-04 is scheduled to deploy {time}. If the transfer is accepted first, that request is cancelled. If not, it still runs at its time." |
| Undeploy, scheduled | "lab-13 is scheduled to undeploy {time}. If the transfer is accepted first, that request is cancelled. If not, it still runs at its time." |
| Starting | "A deployment of lab-04 is starting. The request is cancelled when the transfer is accepted." ("An undeploy of…") |
| In progress | "Automation is deploying lab-05 now. The request is closed when the transfer is accepted, but automation may still finish it." ("is undeploying") |

The recipient's dialog says nothing about it (owner decision 7).

```
| Transfer lab-04                                    × |
|------------------------------------------------------|
| Recipient's sign-in email                            |
| [                                                 ]  |
| You keep the setup and its charges until the         |
| recipient accepts on the Setups page. No teardown is |
| needed.                                              |
| ! lab-04 is scheduled to deploy Dec 30, 08:00 PST.   |
|   If the transfer is accepted first, that request is |
|   cancelled. If not, it still runs at its time.      |
|------------------------------------------------------|
| [Offer transfer] [Close]                             |
```

### 8.2 Release

**Release asks first in one state: while a deploy is starting (overdue included) or in progress.** In every other
state it works in one click, as today. The same on Setups and on My usage.

**With no open request shown, Release is exactly as today:** it is sent at once, with no read before it and no new message.
That is every hold without an open request. It is also every hold of a user without the feature, who is shown no request,
unless one made earlier is still open (2.5).

**When the page showed an open request for the hold, Release reads the hold again first** (answer 15b), whatever the action
and the phase: `automation.request` in an open phase on Setups, `open_request` on My usage. Pressing Release loads the page's
own list again (`/setups` on Setups, `/me/holds` on My usage); the row's buttons are disabled meanwhile, as they are during a
release today. Then the page goes by `automation.request` or `open_request` in that answer:

| The answer says | What happens |
| --- | --- |
| A deploy is starting, overdue or in progress, also when the row showed it as scheduled | The question below, worded for that phase. |
| No such deploy, also when the row still showed one | The release, at once, with its toast. |
| The hold is already pending release | Nothing is sent. The row shows "Releasing". |
| The caller no longer holds the setup | Nothing is sent. Error banner of the page: "You no longer hold lab-05. Nothing was released." |
| No answer, or an error | Nothing is sent. Error banner of the page: "Could not check lab-05, so nothing was released. Try again." |

After such a read the list shows what was read. "Release" in the dialog sends the release without a further read: the holder
has said yes, whatever became of the deploy meanwhile.

| | |
| --- | --- |
| Title | "Release lab-05?" |
| Body, in progress | "Automation is deploying lab-05 now, and may still finish after you release it." |
| Body, starting or overdue | "Automation has been asked to deploy lab-05, and may still do so after you release it." |
| Buttons | "Release" (red), then "Keep it" |

- It is a confirmation (`ConfirmDialog`): Escape, × and a click on the backdrop all mean "Keep it".
- Focus starts on "Keep it", so a stray Enter releases nothing. Tab stays in the dialog.
- While the release runs, both buttons are disabled and Escape, × and the backdrop do nothing.
- If it fails, the API's message shows in the dialog, which stays open.
- After "Keep it", focus returns to the row's Release button and nothing has changed. After a release that button is
  gone, so focus goes to the page heading; `ConfirmDialog` needs `Modal`'s `fallbackFocus` for this.
- A refresh does not close the dialog or change its text.

The body does not say that the request is closed: when the setup is already reported deployed, the release may only be
requested, and a request in progress then runs on (design A7).

```
+------------------------------------------------------+
| Release lab-05?                                    × |
|------------------------------------------------------|
| Automation is deploying lab-05 now, and may still    |
| finish after you release it.                         |
|------------------------------------------------------|
| [Release] [Keep it]                                  |
+------------------------------------------------------+
```

The toast says what happened to an open request:

| Open request | Released at once | Release requested, still deployed |
| --- | --- | --- |
| Scheduled | "Released lab-04. Its request was cancelled." | "Release requested for lab-13. It completes when the setup is torn down. Its request was cancelled." |
| Starting | "Released lab-05. Its request was closed. Automation may still finish it." | as for scheduled |
| In progress | "Released lab-05. Its request was closed. Automation may still finish it." | "Release requested for lab-05. It completes when the setup is torn down.", as today: the request runs on |

### 8.3 My usage

No new action and no status text. The State badge of "Current holds" follows the Setups rule (DEP-7), from an optional
field on the caller's holds in `/me/holds` (section 15) and `open_request`:

| Hold, not deployed | Badge |
| --- | --- |
| The feature is not available and there is no open request | "Acquired · deploying", as today |
| The feature is available, or there is an open request, and no deploy is starting or in progress | "Acquired" |
| A deploy is starting or in progress (`open_request.phase`) | "Acquired · deploying" |

A deployed hold reads "Deployed", as today. Columns, buttons and everything else on the page stay as today, apart from
the Transfer sentence (8.1) and the question before Release (8.2).

```
Current holds · 2 of 3 allowed
Setup     State                    Cost now         Held for
lab-03    (Acquired)               2.0 tokens / h   3 h                 [Transfer][Release]
lab-05    (Acquired · deploying)   2.0 tokens / h   40 min              [Transfer][Release]
```

---

## 9. Admin: the Automation page

`/admin/automation`, title "Automation". One entry in the Admin group, between Settings and Service accounts.
The form editor (`/admin/automation/form`) is a route without an entry of its own; `TopBar` ignores `nav` for
admin routes today and must respect it.

### 9.1 What shows

Under the title: "Developers can ask automation to deploy and undeploy the setups they hold."

| Section | Off | Testing | On |
| --- | --- | --- | --- |
| Who can use automated deployment | yes | yes | yes |
| Checklist | yes | yes | yes |
| Requests | only when there are rows | yes | yes |
| Testers | yes, to name them before the switch | yes, with the counts | no: they have no effect. The list is kept. |
| Latest calls | only when there are rows | yes | yes |

One column of full-width cards, in this order in every value of the setting. The checklist is four short rows and
holds "Edit form", which an admin needs for every new choice; Requests grows with the number of setups, so it
stands below.

### 9.2 Who can use automated deployment

A radio group with a hint each. Choosing does not apply it: "Apply" appears beside the group when the choice
differs from the setting. Radios change with the arrow keys, so they must not act on their own.

| Choice | Hint |
| --- | --- |
| Off | "Nobody sees Deploy or Undeploy." |
| Testing | "Only testers see and use it. Their requests are real." |
| On for everyone | "Everyone who can acquire setups sees and uses it." |

**Confirmations.** Turning it on for everyone, and taking it away from everyone, ask first. Off to Testing and
Testing to Off apply at once.

| Change | Title | Body | Button |
| --- | --- | --- | --- |
| To On | "Turn on automated deployment for everyone?" | "Everyone who can acquire setups sees Deploy and Undeploy from their next page refresh." When the last test request was not accepted, or none was sent: "No test request has been accepted yet." | "Turn on for everyone" |
| On to Testing | "Go back to testing?" | "Everyone except the {n} testers loses Deploy and Undeploy. Requests already open run to their end." With no testers: "Nobody has Deploy and Undeploy until you add testers. Requests already open run to their end." | "Go back to testing" |
| On to Off | "Turn off automated deployment?" | "Nobody can ask for a deployment. Requests already open run to their end." | "Turn off" |

Success toasts: "Automated deployment is on for everyone.", "Automated deployment is in testing.",
"Automated deployment is off."

**Refusals and warnings.**

| Case | What shows |
| --- | --- |
| Off, form or receiver missing | Testing and On are disabled. Under them: "Save a form first.", "Configure a receiver first." or "Save a form and configure a receiver first." |
| The API refuses anyway (409) | Error Alert in the card with the API's message; the choice returns to the setting in force; the page reloads. |
| Not off, and the receiver is gone from the config file | Warning Alert at the top of the page: "No receiver is configured, so nobody can use automated deployment. Add it back to the config file and restart {brand}. Requests already open can still finish or be cancelled." Testing and On stay as they are; Off can be chosen. |
| Testing with no testers | Warning under the choice: "No testers yet. Add one below." |

### 9.3 Checklist

A list, one row per item: name, badge, what is known, what to do. The form and the receiver are the two items
without which the setting cannot leave Off; the card above says so.

| Item | Ready | Otherwise |
| --- | --- | --- |
| Form | (Ready) "8 fields, saved {time}." Link "Edit form" | (Missing) "No form is saved." Link "Create form" |
| Receiver | (Ready) "Hook: {name}, from the config file." | (Missing) "No hook is marked as the receiver. Set `deployment_requests: true` on one webhook in the config file and restart {brand}." |
| Service account | (Ready) "{names} can read requests and report on them." | (Missing) "No enabled account holds both `deployment_requests:read` and `deployment_requests:write`. Add them to automation's account." Link "Service accounts" |
| Test request | (Accepted) "{time}." Button "Send a test request" | None: (Not sent) "Send one to check that automation answers." · Refused: (Refused) "{time}." · Not delivered: (Not delivered) "{time}. {reason}" with the advice of 10.6. Same button. |
| Deployment reports | not shown | Only when no provider is configured: (Missing) "No provider is configured, so no setup is ever reported deployed and Undeploy is never offered. Configure a provider in the config file and restart {brand}." |

- Badges: Ready and Accepted green; Missing, Refused and Not delivered amber; Not sent grey.
- The test button shows only when a form is saved and a receiver configured (DEP-28). Until then the row says
  what is missing: "Save a form first.", "Configure a receiver first." or "Save a form and configure a receiver first."
- An accepted test older than the form's last save adds "The form was changed after that. Send another."
- Under the list, muted: "Results and calls are kept for 90 days."

### 9.4 Testers

Line in Testing: "Testers' requests so far: 3 completed, 1 failed." Table "Testers": Person (name, with "(you)"
for the viewer, email below), and Remove at the right, named "Remove Alice Example from testers". Empty: "No testers yet." Below it "Sign-in email" and "Add".

| Case | Text |
| --- | --- |
| Added | Toast "{name} is now a tester." The box is cleared and keeps focus. |
| Removed | At once; toast "{name} is no longer a tester." Focus goes to the email box. |
| Blank | "Enter a sign-in email." |
| Unknown | "Nobody with this email has signed in yet." |
| Cannot acquire (manager only, no role, disabled) | "{name} cannot acquire setups, so there is nothing for them to test." |
| The local admin | "The built-in administrator cannot hold a setup. Use Send a test request instead." |
| Already a tester | "{name} is already a tester." |

These show at the box. The API decides and supplies the text; this is the wording asked of it.

### 9.5 Requests

Table "Requests": every open request, and the last ended one per setup (DEP-16).

| Column | Content | Sorts |
| --- | --- | --- |
| Setup | name | yes |
| Held by | the holder's name | yes |
| Request | "Deploy", "Undeploy" | no |
| Status | badge; below it the message in full, wrapping. Cancelled: who or why, see below | yes, by the order below |
| Time | with its zone. Scheduled: its time; starting and overdue: when it was due; otherwise the last update. After it the age, except for scheduled and cancelled: "Dec 30, 08:00 PST · 16 h ago" | yes |
| (action) | "Cancel request" (scheduled) or "Close request" (starting, overdue, in progress); named "Cancel request for lab-04", "Close request for lab-05" | |

Under a Cancelled badge: "By the holder", "By an admin: {reason}", "The hold was released", "The hold was
transferred" or, for `hold_releasing`, "A release was requested".


- First order: Overdue, Failed, In progress, Starting, Scheduled, Succeeded, Cancelled; the oldest first within
  a status. What needs an admin is at the top.
- Overdue is an amber badge, Failed a red one. All others are grey, so these two stand out.
- Stated widths: Setup takes the rest (about 200 inside the card), Held by 160, Request 104, Status 256, Time 232, action 160. Not seen in a
  browser; task 16 checks them at 1280 px.
- With more than 10 rows, one box above the table: "Filter by setup, person or status". It filters as you type,
  announces "{n} requests shown.", and has "No requests match the filter." for none.
- Empty: "No requests yet."

**Cancel or Close**, a form dialog with a required reason, as force release has:

| | Cancel (scheduled) | Close (starting, overdue, in progress) |
| --- | --- | --- |
| Title | "Cancel the deployment of lab-04?" | "Close the deployment of lab-05?" |
| Body | "It will not run on {time}. Alice Example keeps holding lab-04." | "This does not stop automation. Alice Example keeps holding lab-05 and can ask again." |
| Field | "Reason (required)", hint "The holder sees it, and it is in the audit log." | the same |
| Buttons | "Cancel deployment" (red), "Keep it" | "Close request" (red), "Keep it" |
| Toast | "Cancelled the deployment of lab-04." | "Closed the deployment of lab-05." |

Undeploy uses "the undeploy of". Errors: "Enter a reason."; "Use 500 characters or fewer."; ended meanwhile:
"This request has already ended."

### 9.6 Latest calls

Table "Latest calls", the last 20, newest first, no sorting: Time, each with its zone | Call | Setup | By | Outcome.

- Call: "Deploy", "Undeploy", "Change deploy", "Change undeploy", "Test".
- Outcome: "Accepted in 0.4 s" · "Refused" · "Not delivered: {reason}" (red words; reasons in 10.6).
- Setup is blank for a test. Empty: "No calls yet."

### 9.7 Wireframe (testing)

```
Automation
Developers can ask automation to deploy and undeploy the setups they hold.

+ Who can use automated deployment --------------------------------------------------------------+
| ( ) Off                Nobody sees Deploy or Undeploy.                                          |
| (•) Testing            Only testers see and use it. Their requests are real.                    |
| ( ) On for everyone    Everyone who can acquire setups sees and uses it.                        |
+------------------------------------------------------------------------------------------------+

+ Checklist --------------------------------------------------------------------------------------+
| Form              (Ready)     5 fields, saved Dec 29, 15:02 PST.              Edit form          |
| Receiver          (Ready)     Hook: webhook, from the config file.                              |
| Service account   (Missing)   No enabled account holds both ...               Service accounts   |
| Test request      (Accepted)  Dec 29, 17:12 PST.                              [Send a test request] |
| Results and calls are kept for 90 days.                                                         |
+------------------------------------------------------------------------------------------------+

+ Requests ---------------------------------------------------------------------------------------+
| Setup     Held by        Request                  Status                      Time              |
| lab-05    Alice Example  Deploy                   (Overdue)                   Dec 30, 08:00 PST · 16 h ago  [Close request]  |
| lab-07    Bob Example    Deploy                   (Failed)                    Dec 29, 16:10 PST · 1 d 8 h ago                |
|                                                   Build 12 could not be                         |
|                                                   downloaded.                                   |
| lab-13    Alice Example  Undeploy                 (Scheduled)                 Dec 30, 19:00 PST             [Cancel request] |
+------------------------------------------------------------------------------------------------+

+ Testers ----------------------------------------------------------------------------------------+
| Testers' requests so far: 3 completed, 1 failed.                                                |
| Alice Example                                                                       [Remove]    |
| alice@example.com                                                                               |
| Sign-in email                                                                                   |
| [                              ] [Add]                                                          |
+------------------------------------------------------------------------------------------------+

+ Latest calls -----------------------------------------------------------------------------------+
| Time                Call      Setup    By              Outcome                                  |
| Dec 29, 17:12 PST   Test               Riley Admin     Accepted in 0.4 s                        |
| Dec 29, 16:02 PST   Deploy    lab-07   Bob Example     Not delivered: no answer within 30 s…    |
+------------------------------------------------------------------------------------------------+
```

First visit, off:

```
+ Who can use automated deployment --------------------------------------------------------------+
| (•) Off                Nobody sees Deploy or Undeploy.                                          |
| ( ) Testing            (disabled)                                                               |
| ( ) On for everyone    (disabled)                                                               |
| Save a form and configure a receiver first.                                                     |
+------------------------------------------------------------------------------------------------+
+ Checklist --------------------------------------------------------------------------------------+
| Form              (Missing)   No form is saved.                               Create form        |
| Receiver          (Missing)   No hook is marked as the receiver. Set ...                        |
| Service account   (Missing)   No enabled account holds both ...               Service accounts   |
| Test request      (Not sent)  Save a form and configure a receiver first.                       |
+------------------------------------------------------------------------------------------------+
```

---

## 10. Admin: the form editor

### 10.1 The list

`/admin/automation/form`. Above the title, a link "Automation". Title "Deployment form"; at the right "Unsaved
changes" when there are any, then "Preview", "Send a test request", "Save form" (filled, enabled only with
changes, or when no form is saved yet).

Under the title: "Developers fill this in to ask for a deployment." When the setting is On, or Testing:
"Saved changes reach everyone who has the feature at once."

Table "Fields":

| Column | Content |
| --- | --- |
| Field | label, bold; below it the key, monospace |
| Type | "Choice: stable, next" (cut at 40 characters, "+3 more") · "Text" · "Text, or Latest that passed checks" · "Secret" · "Checkbox" |
| Required | "Yes" or blank |
| Shown | "Always" · "Channel is next" · "Channel is next or beta" |
| (actions) | "Up", "Down", "Edit". Up is disabled on the first row and Down on the last, as for rate rules. |

"Add field" is below the table. At 50 fields it is replaced by "A form has at most 50 fields." Delete is in the
field dialog, so a row keeps three buttons. The row buttons are named "Move Channel up", "Move Channel
down" and "Edit Channel". After Up or Down, focus stays on the pressed button (or the other
one at an end) and a status line says "Channel moved to position 2 of 5."

Empty: "No fields yet. You can save an empty form: developers then choose only when to deploy."

Saving: toast "Form saved." An API refusal shows as an error Alert under the title with its message, which names
the field; that row is marked with a red "Check this field" and its dialog shows the message at its place.

### 10.2 Unsaved changes

"Add field" and "Update field" change the page only; "Save form" sends the whole form. Leaving by the
"Automation" link asks: "Leave without saving?", "Your changes to the form are lost.", buttons "Leave" (red) and
"Stay" (focused). The top bar's links ask the same while the editor has unsaved
changes: a click handler on the links, no router blocker. Closing or reloading the tab gives the browser's own
warning. The browser's Back button and Sign out do not ask.

**When someone else saved the form meanwhile.** "Save form" sends the revision the editor loaded, and the server refuses
the save when that is not the latest one. This includes a form created while this admin was writing the first one.
Then:

- Nothing is saved, and every change stays on the page. Error banner under the title: "The saved form has changed since
  you opened it. Your changes are not saved. Load the saved form and make them again.", with the button "Load the saved
  form". Focus goes to the banner.
- "Save form" is disabled from then on, because it would be refused again. There is no way to overwrite. Fields can still
  be opened and Preview still works, so the admin can note the changes first.
- The button asks: title "Load the saved form?", body "Your changes to the form are lost.", buttons "Load the saved form"
  (red) and "Stay" (focused).
- Loaded: the banner and "Unsaved changes" go, a status line says "The saved form is loaded.", and focus goes to the page
  title. If loading fails, the banner becomes the API's message with "Retry", and the changes are still there.

The banner does not say "another admin": the same refusal follows when this admin's own save went through but the answer
was lost, or when the form was saved in a second tab. After a normal save the editor goes on with the new revision.

### 10.3 The field dialog

Title "Add field" or "Edit field: Replicas". A form dialog. Fields, in order:

1. **Label.** 1 to 80 characters.
2. **Key.** Filled from the label while adding, until edited: "Access code" gives `access_code`. Hint
   "Automation receives the answer under this key." When the key of a saved field is changed, the hint becomes
   "Automation must expect the new key too."
3. **Type.** Select: Text, Choice, Secret, Checkbox. Settings of another type are kept until the dialog closes.
4. **Settings of the type:**
   - Text: "Presets (optional)", hint "Named choices a developer can pick instead of typing. Automation decides
     what they mean." Rows of "Label" and "Key" with "Remove"; "Add preset". Then "Starts as": Select of
     "Nothing", each preset, "A specific value"; the last shows an input "Value".
   - Choice: "Choices", a text area, hint "One per line, in the order developers see them." Then "Starts as":
     "Nothing" or a choice. When the starting choice is removed, it returns to "Nothing".
   - Secret: the note "Masked, and never kept by {brand}. Blank always means automation's default."
   - Checkbox: checkbox "Ticked to begin with".
5. **Required.** Checkbox "Required". For a checkbox field: "Must be ticked". Never shown for a secret, and
   the server refuses a secret marked required, naming the field (DEP-5).
6. **Help (optional).** Up to 300 characters, hint "Shown under the field."
7. **Show this field.** Radios "Always" and "Only when another field has a value". The second shows "Field", a
   Select of the choice and checkbox fields that can control this one, and a checkbox per value of that field
   ("Ticked" and "Not ticked" for a checkbox) under "Is any of". Note: "While hidden it is not sent and not
   required." With no field that can control it, the group is replaced by "To show this field only for some
   answers, add a choice or checkbox field first."

Fields that would make a loop are left out of the Select.

Footer: "Add field" / "Update field", "Cancel" and, when editing, "Delete field" (red).

```
+------------------------------------------------------+
| Edit field: Replicas                               × |
|------------------------------------------------------|
| Label                                                |
| [Replicas                                         ]  |
| Key                                                  |
| [replicas                                         ]  |
| Automation receives the answer under this key.       |
| Type                                                 |
| [Choice                                          v]  |
| Choices                                              |
| [1                                                ]  |
| [3                                                ]  |
| One per line, in the order developers see them.      |
| Starts as                                            |
| [1                                               v]  |
| [x] Required                                         |
| Help (optional)                                      |
| [                                                 ]  |
| Show this field                                      |
| ( ) Always                                           |
| (•) Only when another field has a value              |
|     Field        [Channel                        v]  |
|     Is any of    [ ] stable   [x] next               |
|     While hidden it is not sent and not required.    |
|------------------------------------------------------|
| [Update field] [Cancel] [Delete field]               |
+------------------------------------------------------+
```

### 10.4 Validation messages

Checked when the dialog's button is pressed, and by the server on save.

| Problem | Message |
| --- | --- |
| No label | "Enter a label." |
| Label too long | "Use 80 characters or fewer." |
| No key | "Enter a key." |
| Bad key | "Use lower-case letters, digits and underscores, starting with a letter, up to 40 characters." |
| Key in use | "{label} already uses this key." |
| No choices | "Enter at least one choice." |
| More than 50 | "Use 50 choices or fewer." |
| Repeated choice | "{value} is listed twice." |
| Preset without label or key | "Enter a label." / "Enter a key." |
| Preset key repeated | "Another preset uses this key." |
| Help too long | "Use 300 characters or fewer." |
| Condition without a field | "Choose a field." |
| Condition without a value | "Tick at least one value." |
| Removed a value others depend on | "{labels} show only when {label} is {value}. Change them first, or keep the value." |
| Type changed so that others cannot depend on it | "{labels} depend on this field, so it must stay a choice or a checkbox." |

Adding a value to a choice that other fields depend on is not an error. After "Update field" a status line above the
table, also visible, says "Replicas shows only when Channel is next. Edit it if a new value should show it too."

Changing a key updates the conditions that name it. Nothing needs saying: the list still reads "Channel is
next".

### 10.5 Deleting, and Preview

**Delete field** closes the dialog and removes the row from the unsaved list, with the toast "Replicas removed.
Save the form to apply." There is no confirmation, because nothing is saved yet. When other fields depend on it,
nothing is removed and the dialog shows: "{labels} show only for some answers to {label}. Change or delete them
first."

**Preview** is a read-only dialog "Preview: Deploy" with the same form component as the Deploy dialog, "When"
included, drawn from the unsaved list. Fields can be tried out. The first line reads "This is what a developer
sees. Nothing is sent." Footer: "Close" only.

### 10.6 The test request

Dialog "Send a test request", from the Automation page and from the editor. In the editor with unsaved changes
the button is disabled with the visible reason "Save the form to test it", because the test uses the saved form.
With no receiver configured or no form saved the editor does not show the button (DEP-28).

First line: "Fill in the form as a developer would. Automation checks the answers and deploys nothing." Then the
fields, without "When". Buttons "Send test request" and "Close". While sending, as in 3.6. The result shows as a
banner at the top; the answers stay, so the admin can correct one and send again.

| Outcome | Banner |
| --- | --- |
| Accepted | Green: "Accepted by automation in 0.4 s. Nothing was stored or deployed." |
| Refused | Amber: "Refused by automation in 0.4 s. A developer would see these messages." then "Automation: {message}"; field messages at their fields |
| Not delivered | Red: "Not delivered. {reason} {advice}" |
| Refused by {brand}'s own check | Messages at the fields. Automation was not called. |

| `reason` | Text | Advice |
| --- | --- | --- |
| `unreachable` | "Could not connect." | "Check the URL in the config file and that automation is running." |
| `timeout` | "No answer within 30 seconds." | "Automation must answer first and do the work afterwards." |
| `certificate` | "The certificate was not accepted." | "Check the certificate at the receiver's URL." |
| `status` | "It answered with HTTP 502." | "Check automation's log." |
| `invalid_reply` | "It answered, but not with a decision." | "The answer must be the JSON in the integration guide." |

In the table of latest calls the same reasons are lower-case after "Not delivered:". A refusal there and in the
checklist is "Refused" only: its message is shown in this dialog and not kept (D147).

### 10.7 Wireframe

```
< Automation
Deployment form            Unsaved changes  [Preview] [Send a test request] [Save form]
Developers fill this in to ask for a deployment. Saved changes reach everyone who has the
feature at once.

Field             Type                                 Required   Shown
-----------------------------------------------------------------------------------------------
Channel           Choice: stable, next                 Yes        Always            [Up][Down][Edit]
channel
Replicas          Choice: 1, 3                         Yes        Channel is next   [Up][Down][Edit]
replicas
Build             Text, or Latest that passed checks   Yes        Always            [Up][Down][Edit]
build
Access code       Secret                                          Always            [Up][Down][Edit]
access_code
Keep logs         Checkbox                                        Always            [Up][Down][Edit]
keep_logs

[Add field]
```

---

## 11. Service accounts

Two more scopes, after the five of today:

| Scope | Hint |
| --- | --- |
| `deployment_requests:read` | "read the open deployment requests" |
| `deployment_requests:write` | "report how a deployment request is going" |

---

## 12. States, focus, narrow widths, screen readers

### 12.1 Loading, empty and failure

| Screen | Loading | Empty | Failure |
| --- | --- | --- | --- |
| Setups row | as today | as today | as today; the last rows stay |
| Deploy, Change, test request | "Loading the form…" | "When" only; the test request has no fields and can be sent | message and "Retry" |
| Details, answers | "Loading the answers…" | "Answers" left out for a form with no fields | "Could not load the answers." and "Retry" |
| Automation page | "Loading automation…" | per section, 9 | message and "Retry" for the page |
| Requests, separate call | "Loading requests…" | "No requests yet." | message in that card; the rest of the page works |
| Form editor | "Loading the form…" | 10.1 | message and "Retry"; no editing, so a saved form is not replaced by an empty one |

The Automation page refreshes every 60 seconds. A refresh does not reset a chosen radio, the filter or the email
box. The form editor does not refresh.

### 12.2 Toasts

Success toasts as given, 6 seconds, polite. Errors are never toasts, except the ended session (section 4).

### 12.3 Focus and keyboard

- Focus on opening: Deploy and Change, first field; Undeploy, "Now"; Cancel confirmations and Release (8.2), "Keep it"; admin
  Cancel and Close, the reason; field dialog, Label; details, the heading in 6.1.
- After a refusal, focus goes to the first field in error, or to the banner when there is none.
- While sending, focus stays on the submit button (3.6).
- When Change or a cancel confirmation is dismissed and the details come back, focus goes to the button that opened
  it. When a refresh removes the focused Change or Cancel, focus goes to Close.
- On closing, focus returns to the control that opened the dialog; if it is gone, to the row's status lines,
  else to the page heading (`fallbackFocus`).
- Tab order is the visual order. Radio groups use the arrow keys.
- A field that is hidden while it has focus cannot happen: only the controlling field changes it.

### 12.4 Narrow widths

- Dialogs fill the window less 16 px; footers wrap; the condition's "Field" and "Is any of" stack.
- The Setups table scrolls in its own scroller, as today. Admin tables do too.
- Checklist rows on the Automation page stack below 640 px: name and badge, text, action.
- Label and value lists follow `panelList` (narrower first column below 480 px).
- The top bar already wraps. One more admin entry adds about 95 px and may start a second line for an admin.

### 12.5 What a screen reader hears

- The Setups page has one status line, and today a refresh announces nothing. New exception: when a refresh
  changes the **phase** of the viewer's own request (or makes it overdue), it says "lab-05: deploy in
  progress.", "lab-07: deploy failed.", "lab-04: deploy starting." Several are joined. A new message or time
  alone is not announced. Focus never moves.
- In an open details dialog the Status value is a polite live region, because a line outside a modal may not be
  read.
- On the Automation page a refresh announces nothing; the table is there to be read.
- Banners: errors `role="alert"`, the rest `role="status"` (the `Alert` component).
- Badges are words; Overdue and Failed do not rely on colour.

---

## 13. Wireframe index

Setups 2.6 · Deploy 3.9 · Acquire 5.1 · Details 6.6 · Undeploy 7 · Transfer 8.1 · Release 8.2 · My usage 8.3 · Automation 9.7 · Field dialog
10.3 · Form editor 10.7. The rest are standard dialogs whose whole content is in their tables: Cancel (6.4), mode change (9.2), admin Cancel and Close (9.5), Preview (10.5) and test request (10.6).

---

## 14. Traceability

Criteria a person can see. The rest (routes, storage, events, tests, documents) are not UX.

| Id | What must be seen | Where |
| --- | --- | --- |
| DEP-1 | Nothing new while off; three-way setting; refusal names what is missing; receiver removed; open requests run on | 2.1, 2.5, 5.1, 9.1, 9.2 |
| DEP-2 | Add, edit, reorder, delete; admin's order; refusal names the field; preview; old labels kept; the page exists for admins only, as every admin route | 3.1, 6.1, 9, 10.1 to 10.5 |
| DEP-3 | Presets and "A specific value"; text box only then; resolved value | 3.3, 6.1, 10.3 |
| DEP-4 | Dependent fields appear, disappear, keep other answers; loops and missing fields refused | 3.4, 10.3, 10.4 |
| DEP-5 | Masked until the developer presses "Show" (reworded, answer 7a); blank means the default, said on the form; never required; details show only given or default | 3.3, 6.1, 6.3, 10.3 |
| DEP-6 | Deploy only on the holder's row, only when allowed; errors say which | 2.2, 4 |
| DEP-7 | A hold with no request as today, except the one badge | 2.2 (R1), 2.5; My usage: 8.3 |
| DEP-8 | The offer, both buttons, acquire first, still hold on close or refusal | 5 |
| DEP-9 | Own zone, named; past refused at the field; button says which; time on row and in details | 2.2, 3.5, 3.6, 6.1 |
| DEP-10 | Starting or scheduled on accept; service's message, at its field; answers kept; unavailable, deploy by hand | 2.2, 4 |
| DEP-11 | No Deploy or Undeploy with an open request; again after it ends | 2.2 |
| DEP-12 | Change, Cancel, secrets again; neither while in progress; shows as cancelled; overdue can be cancelled; admin cancel and close with reason | 6.1 to 6.4, 9.5 |
| DEP-13 | Overdue, to the holder and to admins | 2.2 (R4), 6.1, 9.5 |
| DEP-14 | Phase, message and last update on the row until a poll confirms a success, of a deploy or an undeploy (reworded, answers 6a, 10c, 12a), and in the details; nothing for others | 2.2, 2.5, 6.1 |
| DEP-15 | Resolved value; failure reason; still held; submit again | 2.2 (R6), 6.1, 6.2 |
| DEP-16 | Admin's list; overdue and failed stand out | 9.5 |
| DEP-17 | No text ties a status to a charge | 3.5, 7 |
| DEP-18 | Undeploy only when allowed; same time, change, cancel and status rules; failure leaves the hold | 2.2, 6, 7 |
| DEP-19 | The option, unticked, and what each choice costs; after it, Free, or Acquired with Deploy; Release in one action, except the question while a deploy is starting, overdue or in progress (reworded, answers 2a, 11a) | 2.2 (R3, R7, R8), 7, 8.2 |
| DEP-20 | The transfer dialog's warning, on both pages; the release toasts | 8.1, 8.2 |
| DEP-23 | The two scopes | 11 |
| DEP-27 | Non-testers see nothing; add and remove testers; one confirmed step to On | 2.5, 9.2, 9.4 |
| DEP-28 | Test request; three outcomes and the reasons; from the form's page | 9.3, 10.6 |
| DEP-29 | The checklist with advice; accounts; last test; latest calls; testers' counts | 9.3, 9.4, 9.6 |

---

## 15. What the UI needs from the API

What the design did not name and the owner approved (answers 3a, 5a, 8b, 10c). All of it is needed.

| Task | Field or rule | Used by |
| --- | --- | --- |
| 07 | Saving a form refuses `required: true` on a secret and names the field | 10.3 |
| 07 | The admin's read of the form and the answer to a save carry `revision`; a save sends the one it was made from, and is refused with `form_changed` when that is not the latest | 10.2 |
| 08 | Test result: the HTTP status code of a "not delivered: status" outcome | 10.6 |
| 08 | The stored `message` of such a call says "HTTP 502"; `deployment_calls` gets no new column | Latest calls, 9.6 |
| 09 | Testers: display name and email | 9.4 |
| 09 | A separate message for each tester refusal, in the words of 9.4 | 9.4 |
| 09 | Only enabled accounts count as holding both scopes | Checklist, 9.3 |
| 10 | Read of one request: `created_at`, `due_at`, `end_reason`, `end_note` | Details, 6.1 |
| 14 | `/me/holds`: an optional field that says the feature is available to the caller, absent when it is not | My usage badge, 8.3 |
| 14 | `/setups` request object: `end_reason`, only on a cancelled request | Row R2, 2.2 |
| 14 | `/setups` request object: `confirmed`, `true` once a poll has agreed with a success, absent otherwise | Rows R7 and R8, 2.2 |
| 14 | Admin list: holder's display name, `due_at`, last update time, `end_reason`, `end_note` | 9.5 |

In the latest calls, a call that failed with a status reads "Not delivered: it answered with HTTP 502".

---

## 16. Departures

| From | Departure | Why |
| --- | --- | --- |
| Design H, row | Phase and time of the last update as well as the message, on two lines, until a poll confirms a success | DEP-14; answers 1a and 6a |
| Design H, row | A line for a request an admin cancelled (R2) | Otherwise a scheduled deployment vanishes with no word |
| Design H, buttons | Change is labelled "Save and schedule" or "Save and deploy now" | Says it replaces something and still says which will happen |
| Design H, admin | Test request on the Automation page too; confirmation also when leaving On; Testers hidden while On | Sample 12 has it there; leaving On takes the feature from everyone; the list has no effect while On |
| D104, UI-18 | The status lines are a second way into the details | 2.3; answer 1a |
| D105, UI-27 | Other widths when the feature applies; the holder's row can be 12 px taller | Three buttons and DEP-14; answer 1a |
| Design H and DEP-19 | A question before Release in one state | Answer 2a |
| Design F and H | A "Show" button on secrets | Answer 7a |
| UI-18 | The details dialog can have actions in its footer | Change and Cancel need a place that is not the row |
| ui-notes, refresh | A phase change is announced | It is news the viewer waits for |
| ui-notes, dates | Zone after each time, and "in 13 h", "1 min ago" | DEP-9; the format has no year |
| Sample 3 | No example text inside empty boxes | The form's definition has no such field; help text serves |
| Sample 6, 7 | Price stays above Deployment | It keeps the place it has today and is short |
| Sample 8 | No Release in the details | It is on the row |
| Sample 9 | Two submit labels, not one per combination | The sentence under the checkbox already says what follows |
| Sample 10 | Keys under the labels, not in a column | Room for three buttons |
| Sample 12 | "Apply" beside the radios | Arrow keys must not switch a feature |

---

## 17. Owner's answers (2026-12-29)

The owner accepted the recommended option of every question (`tasks/OWNER-ANSWERS-UX.md`).

1. **(a)** The Setups row as designed: wider State and action columns, and the status text opens the details (amends D104).
2. **(a)** Release asks first, only while a deploy is starting or in progress (DEP-19 is reworded).
3. **(a)** My usage uses the same badge rule as Setups, from one optional field in `/me/holds`.
4. **(a)** The holder sees that an admin cancelled a request, and the reason; the admin is told so before typing.
5. **(a)** A secret field is never required: the editor does not offer it and the server refuses it.
6. **(a)** Nothing under the badge once a poll has confirmed a success; the message stays in the details (DEP-14 is reworded).
7. **(a)** Every secret field has a "Show" button and stays masked until it is pressed (DEP-5 is reworded).
8. **(b)** The fields of section 15 are approved, and a save of the form is refused when someone saved it meanwhile.
9. **(a)** The 90-day prune keeps the latest request of an active hold. No screen changes.

The second round, after the check of task 03d:

10. **(c)** Hourglass stores when a poll confirmed a success, and the row follows DEP-14 to the letter.
11. **(a)** Release asks first when the deploy is overdue too.
12. **(a)** The row is cleared after a confirmed undeploy too.
13. **(b)** The page reads the hold again before it releases (bounded by 15).
14. A holder who no longer has the feature does not see an admin's reason: as designed.

The third round, after the re-check of task 03f:

15. **(b)** It does so only when the page showed an open request for that hold. Every other release is as today.
16. **(a)** A failed deploy stays on the row after the holder deploys by hand, until the next request.

Still to check: no width in this document has been seen in a browser. Task 17 checks the Setups row first (2.4), and
task 16 the Requests table (9.5).
