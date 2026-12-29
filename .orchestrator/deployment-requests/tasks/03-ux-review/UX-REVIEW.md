# Review of the UX design for automated deployment requests

Task 03, 2026-12-29. Reviewed: `.orchestrator/deployment-requests/tasks/02-ux-design/UX.md` (1238 lines),
by a reviewer who did not write it. Checked against `docs/design/deployment-requests-requirements.md`
("the requirements", which win), `docs/design/deployment-requests.md` ("the design", treated as fallible),
`docs/ui-notes.md`, decisions D96, D101, D104, D105, D124, D132, D135, and the pages as they are in `ui/src/`.
Nothing was built, run or started. `UX.md` was not edited. Names in examples are invented.

## Verdict

**Approve with required changes.**

The design is complete, careful and buildable: every screen, state and sentence is there, and none of the
nine people walked through below ends in a dead end. It keeps the owner's taste: nothing new is shown to
anyone it cannot apply to, and today's page is untouched for everyone without the feature.

It is not ready to build from as it stands, for two reasons that are contract points and not screen defects:
one of its defaults goes against a requirement (B1), and one requirement has no screen (B2). Both need the
owner. Then there are 13 changes the designer should make in the revision (02b) and 14 small ones.

| Rank | Count | Meaning |
| --- | --- | --- |
| Blocker | 2 | Must be settled before any UI task starts |
| Should fix | 13 | A person hesitates, misreads or loses work; fix in 02b |
| Polish | 14 | Small; fix if cheap |

Questions for the owner: 8 (the designer's five, reworded, and three added). They are at the end, each
answerable in one line.

---

## 1. Nine people, step by step

Findings are cited by id (B, S, P); the list is in "Findings".

### 1.1 A developer who holds a setup and wants it deployed at 8 am tomorrow, with one build number wrong

1. Setups, own row: (Acquired), `[Deploy][Transfer][Release]`. Deploy is leftmost and not filled. Clear.
2. "Deploy lab-03" opens on "Loading the form…", then the fields; focus moves to the first field. Fine.
   The loading line is not said to be a status for a screen reader (P13).
3. Build: picks "A specific value", types `12`. Access code: types it once, masked, with no way to look at
   what was typed (question 7).
4. When: "At a set time". The input is empty; the label names the zone; the hint repeats the time in the
   product's format with "in 13 h 20 m". This is the best part of the dialog: the duration catches a wrong day.
   Nothing stops a past date in the picker itself (P12).
5. "Schedule deployment". For up to 30 seconds the dialog is locked and says why. Good. Where keyboard focus
   sits for those 30 seconds is not said (S13).
6. Refused: "Automation did not accept this request. Nothing was scheduled. See Build below.", the message
   under the Build text box, focus there, every answer kept, the secret included. No hesitation. How the
   message is tied to a field that is a group of radios is not specified (S13).
7. Corrects the number, sends again, accepted. Toast with the time. Row: "Deploys Dec 30, 08:00 PST".
8. The other reading of "one build number wrong": they notice it after scheduling. The row has no Change
   button. The status text has a dotted underline, as the cost has, and opens the details at "Deployment",
   where Change is. **Hesitation:** a short one; people who know the cost button will try it. I accept this:
   a fourth button would cost more than it gives.
9. Change: the dialog is filled, the banner says to type the secrets again, each secret field says "You gave
   one before". Good. Accepted: "Changed. lab-03 deploys Dec 30, 08:00 PST."
10. Had they pressed "Deploy now" with the wrong number, the details show "Starting" and only Close, with no
    word on why there is no Cancel or when there will be one (S3).

Result: gets there. One real gap (S3), three small ones.

### 1.2 A developer who acquires and deploys in one go, and whose request is refused

1. Acquire on a free row. The dialog adds one sentence and "Acquire and deploy". "Acquire" stays the filled
   button. **Hesitation:** nothing says that a form follows; "Acquire and deploy" can be read as "deploys at
   once with whatever the defaults are" (P1).
2. Acquired: a toast "Acquired lab-15.", and the Deploy dialog under "You now hold lab-15. If you close this
   form you keep it, and can deploy it later." Clear. The toast and the banner say the same thing (P2).
3. Refused: the banner of section 4 plus "You still hold lab-15." Correct and required by DEP-8. The order
   of the sentences puts "See Build below." in the middle (P2).
4. Gives up with Cancel: toast "You still hold lab-15. No deployment was requested." The row reads You,
   Acquired, with Deploy, and focus lands on that Deploy button. Good.
5. Automation down instead: "…You still hold lab-15. Try again later, or deploy it yourself." Good.

Result: no dead end. The person always knows they hold the setup.

### 1.3 A developer whose scheduled deployment failed overnight

1. They open the product and land on **My usage**, not Setups (`ui/src/routes.tsx:2`: the Gate sends everyone
   but admins to `/usage`). My usage shows nothing of a request, and, unless question 3 is answered (a), the
   badge of that hold still reads "Acquired · deploying", hours after the deployment failed. **Misread.** (B2)
2. On Setups: "Deploy failed · 9 h 40 m ago" in red, the reason cut at 200 px, and Deploy back on the row.
   Clear. The cut reason has no tooltip (P5).
3. Clicks the status text: Status (Failed), the reason in full, when, the answers, "You still hold lab-07.
   Deploy again, or release it on the Setups page.", and "Deploy again".
4. "Deploy again" opens the form filled, with the secrets empty. **Misread risk:** unlike Change, nothing says
   that the access code given yesterday is gone; left blank it silently becomes automation's default (S4).
5. Had they pressed Deploy on the row instead, the same intent opens an empty form: with 20 fields, that is a
   reason to give up on the row button (S4).
6. Had the request never started, the row reads "Deploy overdue" / "Was due …" and the details offer "Cancel
   deployment" with "…or tell your admin." Good.

Result: recovers on Setups. Misled on the landing page (B2); can lose a secret without noticing (S4).

### 1.4 A developer undeploying, who does not know whether they will keep paying

1. Row of a deployed setup: `[Undeploy][Transfer][Release]`. Three buttons, by the owner's decision 6.
   **Hesitation:** Undeploy or Release? The row cannot say; the dialog does.
2. "Undeploy lab-12": "Automation deletes what is deployed on lab-12.", When, and the box, not ticked, with
   "You keep holding lab-12 and keep paying for it until you release it." That answers this person's question
   in the first screen they see. Ticking swaps the sentence: "…You stop paying then. If the undeploy fails, you
   keep holding it and keep paying." Both are plain and true, and neither quotes a price. Good.
3. Only one of the two sentences shows at a time. The requirement says the dialog "says what each choice
   means for charging" (line 238). The sample screen swaps too, and the test can tick the box; I accept it.
4. Ticks, "Undeploy now". Toast: "Undeploy requested for lab-12." Nothing confirms that the release was
   taken; the row does not say so until the undeploy has succeeded (P4).
5. Later the row reads "Releases when the setup is gone", with Undeploy offered again. If they press it and
   send the dialog as it opens, unticked, the release is withdrawn without a word (S5).

Result: the paying question is answered well. One silent trap (S5).

### 1.5 A developer offering a setup with a scheduled deployment to a colleague

1. Transfer on the row. Above the buttons: "lab-04 is scheduled to deploy Dec 30, 08:00 PST. That request is
   cancelled when the transfer is accepted." It is the last thing read before "Offer transfer". Good, and
   DEP-20 is met on both pages.
2. **Small hesitation:** if the colleague has not accepted by 08:00, does it still deploy? It does (design
   A7); the sentence implies it but does not say it (P10).
3. While waiting, the same dialog keeps the warning and changes it when the request starts. Good.
4. If they open Deploy while the offer is pending, the form says the request would be cancelled on accept.
   Good.
5. The colleague is told nothing (owner's decision 7). As decided.

Result: no problem.

### 1.6 A developer who is not a tester while the setting is testing

1. Setups: no setup carries `automation`, so the badges, buttons, widths and the Acquire dialog take today's
   path. The existing width test passes unedited (`ui/src/pages/setups/setups.test.tsx:873`). My usage: as
   today. Nothing in the top bar. A tester's hold reads as any hold.
2. A tester offers them a setup: the recipient's dialog says nothing. Good.
3. If they had the feature earlier and still have a scheduled request: status text and Cancel, no Change.
   Nothing says why Change is gone (P11).

Result: sees today's product. Nothing leaks.

### 1.7 An admin setting the feature up for the first time, with the receiver not yet configured

1. New entry "Automation" in the Admin group. The page has a title and no sentence saying what it is for
   (P8).
2. "Who can use it": Off chosen; Testing and On disabled over "Save a form and configure a receiver first."
   Then the list of what is needed. The order reads well: the instruction, then the way to follow it.
3. **Misread:** the card is titled "Setup". In this product a setup is a lab machine; the next table on the
   same page has a column "Setup" that means exactly that (S6).
4. Receiver: "(Needed) No hook is marked as the receiver. Set `deployment_requests: true` on one webhook in
   the config file and restart." Says what to do. "Restart" what? (S8)
5. Creates the form. The editor is clear: the key fills itself from the label; the "show only when" group is
   replaced by one sentence while no field can control another. **Misread:** "Begins with", for the value a
   field starts with, reads as a rule about how a typed value must begin (S10).
6. Adds eight fields. Each "Add field" changes the page only. If they now click "Automation" in the **top
   bar**, not the link above the title, all eight are gone without a question (S11).
7. Saves. Back on the page the test row still reads "Needs a form and a receiver." although only the
   receiver is missing (S8). Preview works without a receiver, so they can still see what developers will.
8. Receiver added, restarted: sends a test. Each way it can go has a sentence and advice. Very good.
9. Testing: applies at once; "No testers yet. Add one below."; adding themselves as the built-in admin is
   refused with "…Use Send a test request instead." Good.

Result: gets there. Two words mislead (S6, S10), one way to lose work (S11), two lines say less than they
should (S8).

### 1.8 An admin who must add a new release to a choice list while the feature is on

This is the admin's most frequent job: assumption 3 makes every new release an admin edit.

1. Automation page. While on, the order is: who can use it, Requests, the checklist (with "Edit form"), calls.
   Requests holds every open request and the last one per setup, so with 60 setups it is some 60 rows.
   **Hunt:** the only way to the form is below that table (S7).
2. Editor: finds the field, Edit, adds a line to "Choices", "Update field", "Save form". The line under the
   title says the change reaches everyone at once. No confirmation, which is right: decision 11 says so.
3. If another field shows only for some releases, nothing reminds them to tick the new value there (P14).
4. Back on the page the checklist says the last accepted test is older than the form. Good.

Result: five steps once the form is found. Finding it is the problem (S7).

### 1.9 An admin looking for the one request that is stuck

1. Requests is sorted so that Overdue and Failed come first, oldest first, and they are the only badges with a
   colour. Above 10 rows there is one filter box. This is right, and the owner's kind of table.
2. A request stuck **in progress** (automation died half-way) has a grey badge like any other and a date; how
   long ago that was has to be worked out (P9).
3. The row buttons are "Cancel" and "Close": the two words that every dialog in the product uses for "leave
   without doing anything" (S9).
4. Close: the dialog says "This does not stop automation." and asks for a reason. Good.
5. Afterwards the row reads (Cancelled) and nothing says who ended it or why, here or for a request that ended
   with its hold (S9).
6. The holder of a request stuck in progress is never told that an admin can close it (S3).

Result: finds it. The table does not explain its own endings (S9).

---

## 2. Wording

Checked every quoted string.

- **The banned word for the integration service:** 0 occurrences (`grep -ci` on `UX.md`). **Customer names:**
  none; every name is of the kind the contract allows (lab-03, Alice Example, Channel, Build, Replicas). The
  one literal product name is in a wireframe where `{brand}` is drawn filled in (3.9); the text rule in the
  header says it is never a literal.
- **"automation"** is used for the service everywhere, with no article. The page is "Automation" and the
  feature is "automated deployment": three near words, fixed by design H; they are used consistently.
- **One term per concept:** holds, with these exceptions.

| Where | Problem | Finding |
| --- | --- | --- |
| 9.3, 12.4 | "Setup" as a card title, in a product whose main noun is "setup" | S6 |
| 10.3 | "Begins with" for a starting value; 3.3 of the same document calls it "Starts as" | S10 |
| 9.5 | Row buttons "Cancel" and "Close" | S9 |
| 1, against 2.2 | "Text written by automation is always introduced as such", but the row shows it bare | P6 |
| 9.2 | "Who can use it": "it" has nothing to point at under the title "Automation" | P8 |
| 9.3 | "Hook webhook, from the config file." reads as a stutter when the hook is named webhook | P8 |
| 6.1, against 9.5 | The same status has a blue or green badge in the details and a grey one in the admin table | P7 |

- Consistent with the product: toasts follow "Release requested for lab-03." and "Released lab-03."; scope
  hints follow the five existing ones (`ui/src/pages/admin-service-accounts/api.ts:15-19`); "Held by", "You",
  "tokens / h" and the date format are today's. "Tick" is new to the product (no use in `ui/src` today) but
  is the requirements' own word (DEP-19) and is used the same way throughout.
- "Deploy failed", "Deploy starting" use the button's word as a noun where the vocabulary says the noun is
  "deployment". I accept the departure: action then phase is one pattern for both actions, and it fits.

## 3. Clutter, and the Setups row at its widths

**The rule, row by row and dialog by dialog.** I found no action shown to someone it cannot apply to.

| Place | Check |
| --- | --- |
| Setups row | Deploy only with `can_deploy`, Undeploy only with `can_undeploy`; two buttons while a request is open; nothing on other people's holds; no column for people who can act on nothing |
| Details | Change only with `can_change`, Cancel only with `can_cancel`, "Deploy again" only with `can_deploy`; Release not repeated |
| Acquire | The second button only with `can_acquire_and_deploy` |
| Transfer, Release | The added sentence only with an open request |
| Automation page | Requests and calls absent while empty and off; Testers absent while on; filter box only above 10 rows; test button only with a form and a receiver; row buttons only in the phases they apply to |
| Editor | "Show only when" replaced by a sentence while it cannot apply; fields that would loop left out |

Three places show a disabled control, each with its reason in view, which is the product's own pattern (rate
rules' Up and Down): Testing and On before the form and receiver exist; "Send a test request" with unsaved
changes; Up on the first row. I accept all three.

The status text as a second way into the details departs from D104 ("the cost button is the one way into the
panel"). It adds no control, and it puts Change and Cancel where a person looks for them. I agree with it
(question 1).

**The row with three buttons, at the stated widths.**

| Column | Stated | What I checked | Result |
| --- | --- | --- | --- |
| Action, 320 | 314 needed | Button padding is 16 + 16 and the border 1 + 1 (`Button.module.css`), gap 8 (`.ownerActions`), cell padding 12 + 12. The sum is right for the text widths given. | Fits with 6 px to spare, in one font |
| State, 224 | 200 of text | The longest line named is "Deploy failed · 23 h 59 m ago". "Undeploy in progress · 23 h 59 m ago" is seven characters longer and was not named. | Appears to exceed 200; it wraps, so the row grows, nothing is cut |
| Held by, 264 | 253 for one long name | Second lines ("overdrawn", "Transfer offered to you") are shorter | Fits |
| Setup, 168 | not checked by the designer | 144 px of bold 14 px text is about 18 characters (my estimate). Names are cut at 32 ch, and "wider content still widens its column" | **A name longer than about 18 characters makes the table scroll sideways at 1280, against UI-20** (S1) |
| Sum | 1152 | 168 + 224 + 264 + 176 + 320 | Right |

"Transfer pending" beside Deploy or Undeploy needs 371 and moves the columns while the offer lasts. D105
exists so that columns do not move. The state is rare, and the alternative takes 56 px from every row for it;
I agree with the designer, and the owner should know (question 1).

What is not proven in any of this is listed under "Unproven in the layout".

## 4. Accessibility

**Labels.** Every control has a visible label; groups are fieldsets with a legend; the text box under "A
specific value" has its own name; the status text and Deploy and Undeploy have names with the setup. Missing:
names for the admin row buttons and for Up, Down, Edit and Remove, which today's rate rules do have
(`ui/src/pages/admin-settings/index.tsx:503`), and `aria-required`, since a required field is marked only by
the absence of "(optional)" (S13).

**Focus order.** Stated for every dialog on opening, after a refusal and on closing, with a fallback. Three
gaps (S13): where focus is during the 30 seconds of sending, if the focused button is disabled; where it goes
when the dialog that Change opened is dismissed and the details come back; where it goes when a refresh
removes Change and Cancel from under it.

**Error association.** Right for single controls (`Field`: `aria-describedby`, `aria-invalid`). Not specified
for a field that is a group of radios, which is where the walkthrough's refused build number lands (S13).

**What changes on the 60-second refresh.**

| Screen | What changes | Assessment |
| --- | --- | --- |
| Setups | Status text, badge, buttons of the viewer's own rows; a phase change is announced, a new message is not; focus never moves | Right. Only own rows change height (12 px), so rows below can shift by that much under a pointer; Release is one click. The shift is smaller than the gap between buttons; acceptable. |
| Details, open | Status (a live region), message, footer buttons; answers are read again | The answers are replaced by "Loading the answers…" on every new message (S13) |
| Deploy, Change, Undeploy, open | Nothing; the submit finds out | Right |
| Automation page | Rows reorder; chosen radio, filter and email box are kept; nothing announced | Right. A button that moved opens a dialog that names the setup, so a slip is caught |
| Editor | Does not refresh | Right |

**Colour.** Overdue and Failed are words as well as colours. The status text is 12 px; one line of it is a
17 px target (P13).

## 5. Traceability

I went through DEP-1 to DEP-30 criterion by criterion. Every criterion a person can see has a screen, except:

| Criterion | Gap | Finding |
| --- | --- | --- |
| DEP-7, line 149: the badge reads "Acquired" | No screen on My usage; acknowledged by the designer | B2 |
| DEP-14, line 205: phase, message and last update on the row | Missing on the row after a success (R6, R11), and nothing on the row once a poll has confirmed it | S2, question 6 |
| DEP-19, line 242: Release in one action, as today | Open question 2's default adds a confirmation | B1 |
| DEP-29, line 297: each missing item says what to do | Two rows of the checklist do not | S8 |

The table in section 14 of `UX.md` also leaves out three things the document does cover (P14): DEP-20's
release toasts (8.2), DEP-2's "a user without the admin role cannot open the form's page" (the route is not
registered for them, as today), and DEP-12's "shows as cancelled" (6.1).

The design's Tests table names no UI test for DEP-14, so nothing pins the three elements on the row. That is
a point for the orchestrator (card 17b), not for `UX.md`.

---

## 6. The disagreements between the design and the requirements

### 6.1 DEP-14 and the Setups row: real, narrowly

- Requirements, line 205: "The holder sees the phase, the message and when it was last updated on the Setups
  row and in the setup's details, within one refresh of the page."
- Design, line 443: "| Deploy due or in progress | the service's message, or "Starting"; "Overdue" when
  overdue | Transfer, Release |". Line 448: "| Undeploy due or in progress | the service's message |
  Transfer, Release |". Line 450 puts "phase, time, message with "updated 1 min ago"" in the details only.

Once a message has arrived, the design's row shows the message alone: no phase word and no time. The
requirement asks for all three on the row. But the design's line 435 hands "the wording, layout" to this UX
pass and fixes only "what the pages must be able to show", and its response already carries `phase`,
`message` and `updated_at` (lines 359 to 362). So `UX.md` fills this within the design's own terms, and no
route or field changes.

**What the requirements' reading means for the screen:** line 1 is the phase and the age ("Deploy in
progress · 1 min ago"), line 2 the message. `UX.md` does this for in progress and failed. It does not for a
success that no poll has confirmed (S2), and it shows nothing once a poll has (question 6).

### 6.2 DEP-7 and the badge on My usage: real

- Requirements, line 149: "…with one exception: for a developer the feature is available to, the state badge
  of their own undeployed hold reads "Acquired" where today it reads "Acquired · deploying", because Deploy is
  offered beside it (DEP-19)."
- Design, line 451: "The state badge of the caller's own hold that is not deployed reads "Acquired" when the
  row has an `automation` field… Every other row keeps today's badge." Line 453: "My usage gains no action…
  Its Transfer dialog gains the same sentence as on Setups, from `open_request`." Line 368: the holds of
  `/me/holds` "gain an optional `open_request`… present only while the caller's hold has an open request".
  Line 370: "Nothing is added to… `/me`".

The badge is drawn in two places today: `ui/src/pages/setups/index.tsx:289` and
`ui/src/pages/usage/index.tsx:266`. The requirement names the hold's badge, not a page. The design's rule
turns on a field that only `/setups` carries, so My usage cannot follow it.

**What the requirements' reading means for the screen:** My usage uses the same rule as Setups: "Acquired"
when the person has the feature, "Acquired · deploying" only while a deploy is starting or in progress (the
phase is already in `open_request`). That needs one optional field on the caller's holds in `/me/holds`,
absent when the feature is not available, so the responses while off stay as in `v1.9.0`. It is a change to
design D3 and to D132(a): the owner's call. The other way out is to add "on Setups" to DEP-7. It matters more
than it looks: My usage is the page developers land on (1.3).

### 6.3 DEP-5 and a required secret: real, as a gap

- Requirements, line 132: "A blank secret means "use the service's default", and the form says so. Hourglass
  holds no default."
- Design, line 165: `{"key": "access_code", "label": "Access code", "type": "secret", "required": false}`.
  Line 175 lists what a secret may not have ("no default and no presets") and does not mention `required`.
  Line 196: "A shown, required field must have an answer". Line 199: "A blank or absent secret means "the
  service's default" and is not sent."

The design never says a secret may be required, but its format carries the key on a secret and nothing
refuses `true`. With `true`, lines 196 and 199 give opposite answers for a blank field. The tension starts in
the requirements (line 100 lets an admin set "whether it is required" on any field); DEP-5 is the specific
rule and has no exception.

**What the requirements' reading means for the screen:** a secret is never required. The editor does not offer
"Required" for a secret (`UX.md` 10.3 already says so), every secret field keeps the default hint, the row
"Empty required text, preset text or secret" in 3.6 loses "or secret" (S12), and the server refuses
`required: true` on a secret when the form is saved, naming the field (task 07).

### 6.4 Further disagreements I found

| # | Between | What | Where it goes |
| --- | --- | --- | --- |
| 4 | `UX.md` 8.2 and 17.2, and the requirements | Requirements, line 242: "Releasing a setup that is not deployed works as today. A developer can still release a deployed setup in one action." Open question 2 makes a confirmation the **default** while a deploy is starting or in progress. That is a second action, on a setup that may be in either state. | B1, question 2 |
| 5 | `UX.md` 2.2 and the requirements | Line 205 again: after a success the row shows neither the message nor the time. | S2, question 6 |
| 6 | The design and itself | Lines 254 and 262 say the status code of a failed call is reported to admins. The test result of line 426 (`{outcome, message, fields, reason, duration_ms}`) and the `deployment_calls` columns of line 382 have no place for it. | Section 7, item 4; for the orchestrator, since task 04 is creating that table now |
| 7 | The design, line 455, and D101 | "each has a form, so a backdrop click does not close it" is not true of the Acquire dialog, which stays a confirmation. `UX.md` 5.1 follows D101. | None needed; the design's sentence is loose |

I found no other place where the design and the requirements disagree about something a person sees.

---

## 7. The fields the UI asks of the API

"Needed" means a screen cannot say something true without it.

| # | The designer's ask | Used by | Needed? |
| --- | --- | --- | --- |
| 1 | `/me/holds`: whether the feature is available to the caller | My usage badge | **Yes, if question 3 is (a).** No screen can do without it: the page must not work it out (UI-5). |
| 2 | `/setups` request object: `due_at`, `created_at` | Row "Was due …" for an overdue request that was asked for now; details "Requested" | **No.** For a request with a set time, `run_at` is the due time. For one asked for now, leave "Was due" off the row, as 6.1 already does in the details for a starting request. Both times belong in the read of one request, which the details make anyway. |
| 3 | `end_reason`, `end_note` in `/setups` and in the read of one request | Row R16; details "Cancelled" | **`end_reason`: yes, in both.** Without it a request an admin cancelled vanishes from the row with no word. **`end_note`: only in the read of one request, and only if question 4 is (a).** The row can read "Deploy cancelled by an admin" and leave the reason to the details. |
| 4 | The HTTP status code of a "not delivered" call | Test result; latest calls | **Yes in the test result:** 401, 404 and 502 send an admin to three different places. The design already promises it (lines 254, 262) and names no field. In the latest calls it can travel in the stored `message` ("HTTP 502"), so the table needs no new column. |
| 5 | Admin list: `due_at`, last update, release option, holder's name | Requests table | **Name and the times: yes** (the people rule shows the API's value; the Time column needs a value on every row). **Release option: no,** DEP-16 does not ask for it; cheap and useful, so take it if the row is being built anyway. |
| 6 | Admin status: form saved time, last test time, enabled accounts only | Checklist | **The two times are already in the design** (line 422: "the form (saved, number of fields, when)", "the last test request"). **Enabled only: yes,** as a rule of that list; otherwise a disabled account reads "Ready". |
| 7 | Testers: display name and email | Testers table | **Yes.** A list of people must show who they are. |
| 8 | Tester refusals as separate messages with `field: "email"` | Add tester | **The messages: yes, as wording for task 09,** because the API decides who can be a tester. **The `field`: no,** there is one box and the message goes there. |
| 9 | A revision check when the form is saved | Editor | **No, optional.** Rate rules have none today. I would take it: the revision exists (design E) and so does the code `form_changed`. If it is taken, `UX.md` must add the screen, which it does not have: what the second admin sees. |

Missing from the designer's list:

- **Admin list: `end_reason`, and the admin's note.** A Cancelled row in the Requests table cannot say who
  ended it or why without them (S9).
- Nothing else. R6 and R11 are inferred from "succeeded, and neither action allowed"; the same reading
  appears for a few minutes after a restart, before the first poll. I accept the inference (P14).

---

## 8. The five open questions of `UX.md`

| # | A real choice? | Options fairly put? | Do I agree? |
| --- | --- | --- | --- |
| 1 Setups row | Partly. Three buttons are the owner's decision 6 and the status on the row is DEP-14, so only two things are open: the clickable status text, and the widths. | (c) is not an option, as the text itself says. The cost is not stated: the Setup column goes from 228 to 168 px. | **(a), yes,** with S1 fixed and the widths checked in a browser. |
| 2 Release while deploying | Yes. | **No.** It does not say that (a) goes against DEP-19, line 242, and it makes (a) the default. | (a) is the better screen: it is the one moment a release hands the next person a setup automation is still working on, and Transfer already warns. But it needs the owner to amend DEP-19. **The default must be (b).** |
| 3 My usage badge | Yes. | Fair. It understates (b): developers land on My usage, and (b) is a known miss of DEP-7. | **(a).** |
| 4 The admin's reason | Yes. | Fair. Both options still need `end_reason`, or the request vanishes silently; the text says so only under "default". | **(a),** with the hint in the admin's dialog. |
| 5 A required secret | Hardly: DEP-5 already answers it. | Fair. | **(a).** It only needs the owner's nod, and task 07 must refuse it on the server too. |

The questions are written out for the owner at the end of this document.

---

## Findings

Each has the screen, the problem and one concrete change.

### Blockers

**B1. Release while a deploy is starting or in progress (8.2, 17.2).** The default is a confirmation dialog.
Requirements, line 242, say release works as today and in one action. Under the owner's rule the requirements
win. *Change:* make (b) the default: Release stays one click, and the toast reads "Released lab-05. Its
request was closed. Automation may still finish it." Keep (a) as the option that needs the owner to amend
DEP-19, and say so in the question.

**B2. My usage (8.3, 15.1, 17.3).** DEP-7 has no screen there, the default builds a known miss, and `UX.md`
does not say what My usage shows if the owner chooses (a). *Change:* specify it: the State badge on My usage
follows the Setups rule (6.2 above), from the new field and `open_request.phase`; nothing else on the page
changes. State that task 17b cannot close DEP-7 without the field, and that there is no default: the owner
chooses between the field and rewording DEP-7.

### Should fix

**S1. Setups, the Setup column (2.4).** At 168 px a name longer than about 18 characters widens the column
and the table scrolls sideways at 1280 (UI-20). *Change:* the Setup cell cuts the name at the column's width
(ellipsis, full name in the tooltip, as `Clip` does today) and no longer widens; 2.4 states the longest name
that shows in full; task 17 checks a 32-character name in a browser before the widths go into a test.

**S2. Setups, R6 and R11 (2.2).** After a success and before the poll, the row shows neither automation's
message nor the time (DEP-14). *Change:* line 1 "Deployed by automation · 1 min ago"; line 2 the message
when there is one, else "Checking the setup".

**S3. Details, Starting and In progress (6.1, 6.2).** Only Close, and no word on why. A holder whose request
is stuck in progress is never told there is a way out. *Change:* one muted sentence under the list. Starting:
"Automation has been told. If it does not start, this request turns to Overdue and you can cancel it." In
progress: "A request that automation has started cannot be cancelled. If it has stopped, ask an admin to
close it."

**S4. "Deploy again", and Deploy on the row after a failed or cancelled deploy (2.2, 6.2).** The same intent
opens a filled form from the details and an empty one from the row, and neither says that a secret given
before is gone. *Change:* both open the form filled with the last request's answers that still fit, with the
banner and the per-field hint of 6.3 whenever a secret was given before.

**S5. Undeploy dialog while the row reads "Releases when the setup is gone" (7, R12).** A new request sent as
the dialog opens withdraws the release silently. *Change:* in that state an info line at the top: "lab-12 is
set to be released when it is gone. A new request replaces that. Tick the box to keep it."

**S6. Automation page, the card "Setup" (9.3, 9.7, 12.4).** One word, two meanings, on one page. *Change:*
call the card "Checklist", the design's own word for it.

**S7. Automation page, order (9.1).** Requests grows with the number of setups and stands above the only link
to the form, the admin's most frequent destination; and the order of the cards changes between the first
visit and later ones. *Change:* one order in every value of the setting: Who can use it, Checklist, Requests,
Testers, Latest calls. The checklist is four short rows; by my estimate Requests still starts on the first
screen at 1280 by 800 (not measured).

**S8. Checklist wording (9.3).** (a) The test row reads "Needs a form and a receiver." when only one is
missing: use three texts, as 9.2 does ("Save a form first.", "Configure a receiver first.", both). (b) The
"Deployment reports" row says what is wrong and not what to do: add "Configure a provider in the config file
and restart {brand}." (c) Receiver row: "…and restart {brand}."

**S9. Requests table (9.5).** (a) A Cancelled row does not say who ended it or why. *Change:* under the badge,
"By the holder", "By an admin: {reason}", "The hold was released" or "The hold was transferred"; add the two
fields to section 15. (b) The row buttons read "Cancel" and "Close". *Change:* "Cancel request" and "Close
request", with accessible names "Cancel request for lab-04" and "Close request for lab-05".

**S10. Field dialog, "Begins with" (10.3, 10.7).** Reads as a rule on the typed value. *Change:* "Starts
as", the header 3.3 already uses.

**S11. Editor, unsaved changes (10.2).** The top bar's links drop them without a question. Settings does the
same today, but an eight-field form is more work than a setting. *Change:* while the editor has unsaved
changes, the top bar's links ask the same "Leave without saving?" (a click handler on the links; no router
blocker is needed). Say that the browser's Back button stays unguarded.

**S12. Deploy dialog, required secret (3.6).** The table of messages lists a required secret; 10.3 does not
offer one; DEP-5 does not allow one. *Change:* remove "or secret" from 3.6, and state in 10.3 that the server
refuses it as well.

**S13. Accessibility, to specify.** (a) A field drawn as a group of radios: `role="radiogroup"` with
`aria-describedby` for help and error, the error under the group or under the text box when that is shown,
focus to the text box or the chosen radio. (b) `aria-required` on required controls. (c) Accessible names:
"Move Channel up", "Move Channel down", "Edit Channel", "Remove Alice Example from testers", and S9's. (d)
While sending, focus stays on the submit button, which is `aria-disabled` and not `disabled`. (e) When
dismissing Change returns to the details, focus goes to Change; when a refresh removes Change or Cancel from
under the focus, it goes to Close. (f) While the answers are read again, the earlier ones stay in view.

### Polish

- **P1. Acquire dialog (5.1).** Say that a form follows: "Automation can deploy lab-15 for you, now or at a
  set time. Acquire and deploy opens the form next. You can also ask later."
- **P2. Acquire and deploy (5.2).** Drop the "Acquired lab-15." toast in this chain; the banner says it. Order
  the refusal as "…Nothing was started, and you still hold lab-15. See Build below."
- **P3. Lost connection (4).** A second submit is safe, because the server answers `request_open`: "Cannot
  reach the server. Your request may have been sent. You can send it again: if it was, you are told."
- **P4. Deploy and Undeploy, toasts and lines (3.5, 4, 7).** With the box ticked: "Undeploy requested for
  lab-12. It is released when it is deleted." Under a set time for a deploy, say what Undeploy says: "You
  keep holding lab-03, and paying for it, while you wait."
- **P5. Row message (2.3).** The cut message gets the full text as its tooltip.
- **P6. Vocabulary (1).** Narrow the rule "always introduced as Automation:" to banners and tables; the row
  shows the message bare under its phase line.
- **P7. Status badges (6.1, 9.5).** One set of tones on both screens: grey, except Overdue amber and Failed
  red.
- **P8. Automation page (9.2, 9.3).** A line under the title: "Developers can ask automation to deploy and
  undeploy the setups they hold." Card title "Who can use automated deployment". "Hook: {name}, from the
  config file." One amber word for "not ready" would do where there are now two (Needed, Missing).
- **P9. Requests table (9.5).** Header "Time", each value with its own zone (the header's zone is today's; a
  time in July is not), and for open rows the age after it ("· 16 h ago"), so a stale request stands out.
- **P10. Transfer (8.1).** For a scheduled request add "Until then it still runs at its time."
- **P11. Testers, and people who lost the feature (9.2, 9.4, 6.2).** Mark the viewer "(you)" in the Testers
  table, as the people rule has it. With no testers, the "Go back to testing?" text reads "the 0 testers":
  "Nobody has Deploy and Undeploy until you add testers." A scheduled request with `can_change` false:
  "This request can no longer be changed. It still runs at its time."
- **P12. Date and time input (3.5).** Set `min` to now, so the picker does not offer the past.
- **P13. Small accessibility points.** "Loading the form…" and "Loading the answers…" are `role="status"`.
  The status text has a minimum height of 24 px.
- **P14. Editor and tables.** After adding a value to a choice that other fields depend on, a status line:
  "Replicas shows only when Channel is next. Edit it if the new value should show it too." When the starting
  choice is removed, "Starts as" returns to "Nothing". In 2.2, say that R6 and R11 also show for a few minutes
  after a restart. Add the three missing rows to the table in section 14.

---

## Unproven in the layout

The designer measured text in the macOS system font with a script, not in a browser, and did not open the
sample-screen canvas. I did not open it either; I used the inventory in `design/D1-screens/RESULT.md`. I
started no server and measured nothing. So:

1. **The font is not what was assumed.** The product names Inter first but does not ship it
   (`ui/src/styles/tokens.css:23`; there is no `@font-face` in `ui/src/styles`). A viewer sees Inter only if
   it is installed, else the system font: San Francisco on a Mac, Segoe UI on Windows, something else on
   Linux. The designer's numbers hold for the Mac case only.
2. **Three buttons in 320 px:** 6 px to spare in one font. If they need more, the column widens by a few
   pixels and nothing breaks, but the stated width is then not the real one.
3. **State at 224 px:** no room to spare for the longest line named, and a longer one exists (section 3). Zone
   names such as "GMT+5:30" are longer than "PST". Lines wrap; rows then have three lines under the badge.
4. **Setup at 168 px:** never measured with any name (S1).
5. **"Transfer pending" at 371 px:** which column gives way was not looked at.
6. **Row height plus 12 px:** computed from line heights, not seen.
7. **The top bar with a seventh admin entry at 1280:** the designer says it "may" wrap. Not seen.
8. **The admin tables:** no column widths are given at all for Requests, Latest calls or Fields.
9. **`datetime-local`:** drawn by the browser in its own format (12-hour in the wireframe, beside the
   product's 24-hour hint) and differently in Safari and Firefox. Not seen in any of them.
10. **The sample screens:** anything the inventory left out (spacing, the weight of the buttons, where the
    status sits under the badge) is unchecked by both of us.

Task 17 should open the page at 1280 in a browser, on a Mac and on Windows or Linux, with a 32-character
setup name, a deployed own hold, a failed request and a pending transfer, before any width goes into a test.

---

## What is good and should not be changed

- Only the response decides. With no `automation` field the page takes today's path, and an existing test
  proves it unedited.
- Deploy and Undeploy stand leftmost and are not filled, so Transfer and Release never move and nobody is
  pushed toward automation.
- The status text reuses the cost button's look. No new control on the row.
- The submit button is never disabled for a missing answer; the messages are at the fields; Enter does not
  start a deployment.
- Every refusal says what did not happen ("Nothing was scheduled.", "Your scheduled request is unchanged.").
- The text for a lost connection does not claim that nothing was sent.
- When the hold or the request changed meanwhile, the form is replaced by one sentence and Close.
- The session-ended toast, and never storing answers because they may hold secrets.
- "Keep it" in place of a second "Cancel".
- Change: the banner and the per-field hint about secrets.
- The Undeploy sentences speak of paying, never of a price.
- The Transfer warning is worded by action and phase and stays while the offer waits.
- "Apply" beside the radios; confirmations only when everyone gains or loses the feature; "No test request
  has been accepted yet."
- The tester refusals, above all the built-in administrator's, which points to the test request.
- Requests sorted by what needs an admin, with colour on two statuses only, and a filter box only above 10
  rows.
- The editor: the key filled from the label; conditions as boxes over real values; fields that would loop left
  out; a delete that is refused while others depend on it; the test disabled, with its reason, while changes
  are unsaved.
- Each "not delivered" reason with its advice.
- On a refresh only a change of phase is announced, and focus never moves.

---

## Questions for the owner

Each can be answered with a letter. "Default" is what the UI tasks do without an answer.

**1. The Setups row for people who have the feature.** Their table gets a wider State and action column, paid
for by the setup's name (228 to 168 px); a row with a running or failed request is 12 px taller; and the
status text under the badge can be clicked to open the details, where Change and Cancel are. Until now only
the cost opened the details (D104). People without the feature see today's table.
(a) As designed. (b) Status text not clickable: Change and Cancel are then found only through the cost.
*Recommendation and default: (a),* with long names cut instead of widening the table, and the widths checked
in a browser first.

**2. Releasing while automation is deploying.** Release is one click today, and DEP-19 says it stays one
action. In this one state a release closes the request, but automation may still be working on the setup when
the next person acquires it.
(a) Ask "Release lab-05?" first, only while a deploy is starting or in progress. This changes DEP-19.
(b) Never ask; the toast says "Automation may still finish it."
*Recommendation: (a), if you accept the change to DEP-19. Default: (b),* because the requirements win.

**3. The badge on My usage.** With the feature, your undeployed hold reads "Acquired" on Setups. On My usage,
the page developers land on, it would still read "Acquired · deploying", also after a deployment failed. DEP-7
is not limited to one page.
(a) The API tells My usage that you have the feature (one optional field on your holds, absent while off; a
change to design D3), and both pages use one rule. (b) Leave My usage as it is, and add "on Setups" to DEP-7.
*Recommendation: (a). No default:* (b) is a miss of DEP-7 as written.

**4. Does the holder see an admin's reason?** An admin who cancels or closes a request must give a reason.
(a) The holder sees "Deploy cancelled by an admin" and the reason, and the admin is told so before typing.
(b) The holder sees only that an admin cancelled it; the reason stays in the audit log.
*Recommendation and default: (a).*

**5. Can a secret field be required?** DEP-5 says a blank secret always means automation's default.
(a) Never: the editor does not offer it and the server refuses it. (b) Allowed, which changes DEP-5.
*Recommendation and default: (a).* This is what the requirements already say.

**6. The row after a deployment has succeeded.** DEP-14 puts the status on the Setups row. Once a request has
succeeded and the next poll has confirmed it, `UX.md` shows nothing under the badge: "Deployed" says it, and
automation's last message stays in the details. A failed request keeps its line.
(a) Nothing on the row after a confirmed success. (b) Keep a line, "Deployed by automation · 2 h ago", until
the next request.
*Recommendation and default: (a).*

**7. A "Show" button on secret fields.** A secret is typed once, masked, and never kept, so a slip of the
finger shows only when the deployed product's password does not work.
(a) Each secret field gets a small "Show" button; it stays masked until pressed. A small change to design F.
(b) No button, as designed.
*Recommendation: (a). Default: (b).*

**8. Response fields the design does not name.** The screens need these: why a request ended (and, with 4(a),
the admin's reason); each tester's name and email; in the admin's list, the holder's name, the times, and why
a request ended; the status code of a failed call in the test result; only enabled accounts counted as ready;
and, with 3(a), the field for My usage. All are additions to new routes or optional fields that are absent
while the feature is off. Not needed, and dropped: `due_at` and `created_at` in the Setups list. Optional: a
check that stops two admins overwriting each other's form.
(a) Approve the list. (b) Approve it with the form check as well. (c) No additions; the screens say less.
*Recommendation: (b). Default: (a).*
