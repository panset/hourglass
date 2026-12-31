# 18 The whole path as one Go test: result

**Status: done.** `TestDEP25_WholePathWithAScriptedService` (`internal/api/deployment_walk_test.go:419`) passes with four subtests. The walk
found no product defect. No product code, existing assertion, fixture, `ui/` or `docs/` file changed.

## What it walks
| Subtest | Steps |
| --- | --- |
| the whole path | off; form saved with the revision read (0); test request; tester named (still off for both developers); testing (Alice has it, Bob's reads are byte for byte as in off); on (both); acquire; deploy in one hour; one second early; due; told by the event; in progress; succeeded; confirmed by a poll; undeploy with release; gone before the service says so (not released); succeeded; still reported (not released); gone: released |
| a refused submit | message and field message, nothing stored, then the corrected request is accepted under a new id |
| a receiver that is down | the service's server is closed; `automation_unavailable`, nothing stored, Alice still holds the setup |
| a service that ignores the due event | it answers 500 to every event; the request goes overdue; the service finds it in its read, uses the answers kept from the submit, and carries it out (DEP-22) |

`walk.row` (`:295`) asserts each step while the setup is held as five readers see it: Alice's whole `automation` object (rows R1, R3, R4, R5, R7,
R8 of design H), Bob (nothing; 404 on the request), the admin's list, the service's read, and state and deployed for both developers.
The admin's list is read by request id only, never after a change, so the owner's open point does not matter to it.

## How the service is scripted
- It is a real HTTP server, and it calls Hourglass over HTTP with a token issued through the admin API.
- **Not the real webhook hook:** `tools/check_core_generic.sh` rule 1 forbids `internal/` to import `hooks/webhook`, tests included. The submit goes
  through `hourglasstest.FakeReceiver`, scripted with the HTTP client `farEnd.ask` that `deployment_secret_test.go` already had; events go through a
  small hook in the test. Signature and header stay covered by the webhook's own tests.
- The real loop (`deployments.Service.Run`) runs, with its wait replaced, so nothing sleeps. The test fails if it asks to wait over 10 seconds.
- Afterwards every six-character run of each secret is searched for in every response given to anyone (recorded around the router), every table row,
  the database file and its `-wal`, the log, and every event sent.

## Files changed
- New: `internal/api/deployment_walk_test.go`
- `internal/api/testenv_test.go`: two optional settings, `hooks` and `dueAfter`; without them it behaves as before
- `internal/api/BUILD.bazel`: one line, by Gazelle

## Deliberate breaks (`go test -overlay`, so no repository file was touched)
| Break | Red |
| --- | --- |
| 1. `Run` makes no pass; also `RunOnce` does nothing | whole path at "due" (Alice, admin, service, 0 due events); the DEP-22 variant |
| 2. A non-tester is given the feature in testing (`Available` returns true) | whole path at "testing": Bob's reads change, `automation` on his row, form 200 instead of 409 |
| 3. Released while still reported (`completeRelease`) | whole path at "still reported": state free, `hold.released` sent |
| 4. Extra: `Submit` logs the secrets | the secret search, in all four subtests |

## Commands
| Command | Outcome |
| --- | --- |
| `./ci.sh` on the final files | exit 0; 43 of 43 Bazel test targets pass, `//internal/api:api_test` executed, the other 42 cached |
| `go test ./... -count=1 -v` | 1016 Go tests, 3538 with subtests; 0 failed, 0 skipped |
| This test alone | 0.46 s |
| `-count=200`, run alone | pass, 94 s |
| `-race -count=50`, run alone | pass, 314 s |

An earlier `-race` loop overlapped with `./ci.sh`; it passed too, but it is not the one counted.

## Decisions for the orchestrator
1. The conformance fake plus HTTP instead of the real webhook hook (above). Task 19 is where the real hook meets the whole server.
2. Alice, the tester, is also the one who deploys once the setting is on; that Bob has the feature then is asserted from his reads, not by a request of his.

## For the next tasks
- **21:** the design's examples show `"username": "alice"` for an SSO user. The service is really sent `"username": ""` (as in hold events since
  before this feature; `docs/integrating.md:625` shows it empty, `:565` does not). The guide should tell a service to go by `id` or `email`.

## Confidence and gaps
- High for the server path, on a fake clock and a fake provider. Not covered: the real 10-second wait, the real webhook hook, a browser.
- Charging is not asserted here; DEP-17 has its own tests in `internal/collector`.
- The secret search finds escaped and cut copies, not an encoded one such as base64.
- Users and sessions are created through the store, because sign-in is through an identity provider. The setup, service account, token, form,
  tester and setting all go through the API.
