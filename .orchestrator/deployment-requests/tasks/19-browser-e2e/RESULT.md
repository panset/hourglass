# 19 The whole path in a browser: result

Status: **done**. Steps D1 to D14 walk deployment requests through the built product, the real webhook hook and the UI. No product defect was found.

## Runs, all on ports 28080, 28081, 28990, 28091, 29100 (`run-e2e.sh`, `passes.sh`; logs and steps in `runs/`)

| Command | Outcome |
| --- | --- |
| `e2e/run.sh integration`, three in a row | passed; 1 test, 36 steps each (22 as before, 14 new); 1795, 1795, 1794 s |
| `e2e/run.sh both`, three in a row | passed; 4 tests, 56 steps each (18 acceptance and 10 managers, in each mode); 2370, 2361, 2363 s |
| `./ci.sh`, before the passes and after the last | exit 0; 43 of 43 targets, all from Bazel's cache |
| `npx tsc -p .` in `e2e/browser` | passes (`./ci.sh` does not check this code) |

The D steps take about 5 minutes. The due event came 0.5, 0.6 and 9.7 s after the set time.

**One full integration run failed and is not counted.** It was the first attempt at the three; the machine slept with its lid closed (`pmset -g log`) and the browser did not
launch in time. No step ran. Files in `runs/slept/`. The three counted passes started after that, with no failure between them.

## Deliberate breaks (`E2E_STEPS='^D'`, each a temporary edit, restored by hand, checksums equal: `orig.sha`)

| Break | Outcome |
| --- | --- |
| `hooks/webhook/webhook.go`: submits signed over a changed body | red: D3 fails, D4 to D14 skipped, 1 bad signature counted (`break1-steps.json`) |
| `internal/collector/collector.go`, `completeRelease`: releases after the undeploy while the setup is still reported | red: D10 fails at "held while the setup is still reported" (`break2-steps.json`) |

Break 2's first run was also spoiled by the sleeping machine (it failed at I2, not at the break), so it was run again. The table shows the second run.

## What was built

- `e2e/browser/reporter/reporter.ts`: `Receiver` decides on submits, can go down and come back, and can miss the due event; `Automation` reads open requests and reports status.
  The existing signature check covers submits too.
- `e2e/config.integration.yaml`: `deployment_requests: true` and the two event types.
- `e2e/browser/tests/integration.spec.ts`: D1 to D14, last in the scenario. What each step does is in `e2e/README.md`.
- `e2e/browser/playwright.config.ts`: the limit of one test is 60 minutes (was 40), because the scenario now takes 29.
- `e2e/README.md`: the steps, the new duration, `E2E_STEPS`.

No existing step or assertion was changed. Waits are for events: a webhook, a finished poll, a phase the service reads, a text on the page.

## Decisions for the orchestrator

1. **"D1 to D14" was only a name.** No document lists the steps; the list is mine, from DEP-25, the brief and the amendment.
2. The D steps come last, so all earlier steps run with the feature off. After a D step fails the rest are recorded as `skip`.
3. `E2E_STEPS=<regex>` is new: I0 to I2 and the matching steps only. The README says that it is not a run of the scenario.
4. The sample form gives no types for Node count and Storage profile, and no keys. I made both required text fields; the keys are those the editor derives from the labels.
5. In D11 the service repeats a password in its refusal, to see it taken out (`[redacted]`) and absent from the call log.
6. D14 also reads the server's log and database files, with `docker logs` and `docker cp` on the container this run started.

## Ports and other people's processes

- `before.txt` and `after.txt`: 8080 is still pid 12832 (started Dec 2), 8081 still pid 16038; containers, networks and volumes are the same. Nothing of mine is running.
- The runs were wrapped in `caffeinate -i`, which prevents idle sleep while they run. No system setting was changed.
- **The suite publishes its ports on all interfaces**, and its receiver listens on `0.0.0.0`. That was so before this task; I did not change it. While a run lasts, the stack with its
  development passwords can be reached from the local network.
- `deploy/load-images.sh`, which `run.sh` calls, replaces the local `hourglass*:dev` images. The last build is of the restored code.

## Confidence and gaps

- High that the path works in Chromium on this Mac, in the bundled stack. `both` does not include the D steps, so requests in split mode were not walked in a browser.
- Bob was looked at in every state from D6 to D13 except between a phase change and the next step; not on My usage.
- Not walked here: Change, Cancel, a failed request, an overdue one, an admin's Cancel or Close, Transfer, My usage. Tests of tasks 11 to 17b cover them.
- The page was loaded again to see a new status. That the 60-second refresh shows it by itself was not checked.
- The browser's clock is not the test clock, so ages such as "3 min ago" were matched by form, not by value.
- D14 searches what the browsers received, and does not look at the requests that carry the password to the server. A body the browser could no longer give is left out silently, but the
  answers to all five submits are asserted to be among those read. Its search was not itself tried with a deliberate leak; it does find each password in the submits the service got.
- If a run fails, the Playwright trace of alice and the admin holds what was typed, so also the random passwords of that run.
