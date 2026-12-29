# D1 The sample screens, screen by screen

Source: the canvas "Hourglass deployment requests: sample screens",
https://claude.ai/artifact/UVXoHw4SJB544SGYiWm2JB, read by the orchestrator on 2026-12-29 (version
`1798572081-5cdd`, 14 artboards). The screens show intent, not final wording or layout. Every name and
number on them is invented. The screens have their own name for the integration service; this inventory writes
"automation" in its place throughout, as the product will (owner decision 8). The design's "Departures from the sample screens" lists what changes.

Canvas groups: "Developer: request a deployment" (1 to 5), "After submit: status, and undeploy" (6 to 9),
"Admin: define the form" (10, 11), "Admin: turn it on and test" (12 to 14).

1. **Setups: Deploy and Undeploy on your own holds** (1280 wide). Columns Setup, State, Held by, Cost
   (tokens / h), actions. Rows: own hold, Acquired: Deploy, Transfer, Release. Own hold, Acquired, second
   line "Deploys tomorrow 8:00 AM PST": Transfer, Release. Another person's hold, "Acquired · deploying",
   second line "Installing product build, step 3 of 5": no buttons. Own hold, Deployed: Undeploy,
   Transfer (no Release). Another person's hold, Deployed, second line "Undeploys today 7:00 PM, then
   releases". Free: Acquire.
2. **Acquire: offers a deployment** (dialog). "Acquire lab-15?", the cost lines, "Charging starts: ...",
   then a boxed note "This setup can be deployed for you. Ask for a deployment now or at a set time, or
   acquire it and deploy it yourself. If a deployment request is not accepted, you still hold lab-15."
   Buttons: Acquire, "Acquire and deploy…", Cancel.
3. **Deploy dialog.** "Deploy lab-03". Fields in order: Release (select of three versions), Form factor
   (select of four sizes), Installer build and Product build (each a radio pair "Latest that passed smoke
   tests" / "A specific build", with a text box and an example placeholder for the second), Installer
   password and Product password (masked, placeholder "default"), the hint "Leave a password blank to
   use the default. Hourglass passes passwords to automation and does not keep them." Then
   "When": Now / At a set time with a date-time input, and "Your time zone (PST). You keep lab-03 at the
   acquired rate until it is deployed." Submit label changes with the choice; Cancel.
4. **Release 5.1.1 selected: two more fields.** The same dialog; choosing the third release shows Node
   count (1, 3, 5) and Storage profile (standard, encrypted) directly under Form factor.
5. **Refused.** The same dialog with a banner "automation did not accept this request. Nothing
   was scheduled." and a message under the Product build text box: "Build 5.1.0-4411 has not passed smoke
   tests." The other answers are still filled in.
6. **Scheduled** (details dialog "Details: lab-07"). Section Deployment: "Scheduled", "Tomorrow 8:00 AM
   PST (in 13 h)", the answers as label and value rows ("Installer build: Latest that passed smoke tests
   (chosen at 8:00 AM)", "Passwords: Automation's default"), "Requested: Today 6:40 PM, accepted by automation", buttons Change and "Cancel deployment". Then the existing Price section. Close.
7. **In progress** (details). "In progress", "Started today 6:42 PM", the service's message "Installing
   product build 5.0.4-4388, step 3 of 5.", "From automation · updated 1 min ago", the answers with
   resolved values ("Installer build: 5.0.4-207 (latest that passed smoke tests)"). No buttons but Close.
8. **Failed** (details). "Failed", the time, the service's reason, "From automation", "You still
   hold lab-07 at the acquired rate. Deploy again, or release it." Buttons "Deploy again", Release, Close.
9. **Undeploy, with release** (dialog "Undeploy lab-12"). "automation deletes what is deployed on
   lab-12." "When": Now / At a set time, zone named. Checkbox "Release lab-12 when it is deleted" with a
   hint that changes with the tick. Submit label changes with the choices; Cancel.
10. **Admin: the deployment form** (page "Deployment form", buttons Preview and "Add field"). Intro
    sentence, then a table: Field, Key, Type ("Choice: a, b, c", "Text, or the
    preset “…”", "Secret"), Required, Shown ("Always" or "Release is 5.1.1"), Edit. Eight rows.
11. **Admin: show a field only when** (dialog "Edit field: Node count"). Label, Key, Type (Text, Choice,
    Secret, Checkbox), Choices (one per line; "The first is selected to begin with."), Required, "Show
    this field": Always / "Only when another field has a value" with a Field select and "Is any of", and
    "A hidden field is not sent, and is not required." Save, Cancel, "Delete field".
12. **Admin: off, testing, on** (page "Automated deployment"). "Who can use it": Off / Testing / On for
    everyone, with a hint per choice. "Setup" checklist, each "Ready": Form · 8 fields (Edit form);
    Receiver · set in the config file; Service account · holds the scopes this needs; Test request ·
    accepted today 5:12 PM (Send a test request). "Testers": "Only these people see Deploy and Undeploy.
    So far: 3 requests completed, 1 failed.", two people with Remove, an "Add a person by sign-in email"
    box with Add. "Latest calls": Time, What, Setup, By, Outcome ("Accepted, scheduled for …",
    "Refused: …", "Accepted in 0.4 s", "Not delivered: no answer within 30 s").
13. **Test request: accepted** (dialog). "Fill in the form as a developer would. automation checks
    the answers and deploys nothing." The form without "When". Result banner "Accepted by automation in 0.4 s. Nothing was stored or deployed." Buttons "Send test request", Close.
14. **Test request: refused.** The same with "Refused by automation. A developer would see these
    messages." and the message at its field.

No screen shows: the admin's list of requests (DEP-16), an overdue request, a cancelled request, the
transfer dialog's warning (DEP-20), a "not delivered" test result inside the dialog, or the Service
accounts page with the new scopes.
