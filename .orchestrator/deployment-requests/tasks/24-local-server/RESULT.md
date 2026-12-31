# Result, task 24: the local server

**Done.** A Hourglass built from `feat/deployment-requests` at `2467149` runs at http://hourglass-demo.localhost:18480 with invented data, a simulated lab and a scripted automation. The owner's page is `~/hourglass-demo/README.md` (sign-ins, passwords, what to try, start, stop, reset).

## What runs (all on 127.0.0.1)

| Part | Port | Process or container at hand-over |
| --- | --- | --- |
| Hourglass (host process, Bazel `//cmd/hourglassd`, bundled UI) | 18480 | pid 88682 |
| Sign-in (Keycloak) | 18481 | container `hourglass-tryout-signin-1`, network `hourglass-tryout_default` |
| Simulated lab (reports what is deployed) | 18482 | pid 88655 |
| Automation (accepts, refuses, does the work) | 18483 | pid 88698 |

The three processes have parent 1 and their own process groups. Pids change after `reset.sh` or `start.sh`; `~/hourglass-demo/run/*.pid` has the current ones.

Starting data: 12 setups; alice (tester), bob, dave developers; carol manager of alice and bob; admin. lab-03, 06, 08 held and deployed; lab-02, 05, 09 held and not deployed; dave offers lab-09 to alice; six free. Form of eight fields; one accepted test request; setting at testing. No failed poll or call on record.

Intervals: poll 1 minute (the minimum); the automation reads every 5 seconds; a deploy or undeploy takes 20 seconds.

## Tried in headless Chromium (screenshots/)

| Tried | Seen |
| --- | --- |
| Tester and non-tester | alice has Deploy and Undeploy, bob neither (02, 03) |
| Build `2.4.0-bad` | refused, the message at the field, answers kept (04) |
| Deploy now | in progress after 3 s, "Deployed by automation" after about 20 s, "Deployed" at the next poll (05 to 07) |
| Deploy at a set time, under two minutes ahead | "Deploys <time>"; due event 7 s after the time; "Deployed" (08, 09) |
| Undeploy with release | Free 67 s later (10, 11) |
| Build `2.4.0-fail` | "Deploy failed" with the reason, setup kept (12) |
| Automation stopped | "Automation is unavailable"; works again after start (13) |
| Admin, Automation | checklist, requests, latest calls; on for everyone: bob is offered Deploy (14, 15) |
| Release of a deployed setup by hand | Releasing, the lab deletes it, Free |

No page errors. The access code typed in the walk was searched for in the demo's logs and database files: not found.
`stop.sh` then `start.sh`: every setup, holder, state and call the same. `reset.sh` is what set up the final state; 75 seconds after it everything answered.

## The owner's things

The process on 8080 and the container on 8081 have the same pids as before; 8080 answers 200. The owner's 11 containers (3 running), unchanged, with the same start times. The raw lists are in `machine-before.txt` and `machine-after.txt`: **they hold names, do not commit them.**

## Decisions

- Server on the host and provider `reported` with a small simulated lab, not the images and the e2e simulator: loading the images would move local image tags that existing containers were made from.
- Two service accounts: `lab-automation` (`state:read` and the two deployment request scopes) and `lab-reporter` (deployments, pressure). Stopping the automation then does not stop the reports.
- Names under `hourglass-demo.localhost`: cookies ignore ports, so `localhost` could have signed the owner out of the standing instance.
- The automation keeps no answers and works from Hourglass's list, so a restart loses no request. A real service must keep the secrets (`docs/integrating.md`); the simulated lab needs none.
- `reset.sh` removes one failed poll from the demo's own new database: with provider `reported` the first poll of an empty database always comes before the first report.

## Files changed

In the repository only this folder. Outside it `~/hourglass-demo/`. No git writes.

## Confidence and gaps

- Tried in Chromium only, not Safari or Firefox. That Safari may drop the cookie (it is `Secure`, on http) is an inference.
- Accepting the offered transfer was not tried, only that it is shown.
- Not tried: a restart of the Mac. The demo does not start by itself after one; README says to run `start.sh`.
- "Sign out" does not end the SSO session, so the next SSO sign-in in the same window is the same person. Seen in the walk; README says how to change person.
