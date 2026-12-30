# Task 12b: findings 4, 6 and 7 of verification 12

**Status: done.** Date: 2026-12-30. One product file changed (`internal/api/helpers.go`); the rest is tests.

## What changed

**Finding 4** (`internal/deployform/validate_test.go:125-137`). Both refusals name the same member
(`show_when.field`), so the test now also asserts each whole message: "a field cannot depend on itself"
against "the conditions form a loop (A, B, A)". `wantRefused` and `validate.go` are unchanged.

**Finding 6** (`internal/api/contract_test.go`, `callBearer`). Each path gets its own address in
10.0.0.0/16 from a counter kept per path in `contract.addrs`. The struct has one new field and
`newContract` initialises it. No assertion changed; `TestSVC7_LimiterPerAddress` is untouched and passes.

**Finding 7** (`internal/api/helpers.go`, `writeError`). When the error is `context.Canceled` and the
request's own context has ended, the server logs `client went away` at info level, with method and path
only. Everything else is still `request failed` at error level, including a real failure met after the
client left. The response is unchanged.
- Convention: the server had none for a client disconnect in a request handler. The nearest one is
  `internal/app/app.go:309` and `:318`, where `context.Canceled` is not logged as an error. Info is the
  level of the per-request line (`internal/api/middleware.go`).
- `writeError` serves every route, so the change covers a client leaving any of them, not only a submit.
- Test: `TestDEP10_ABrowserThatLeavesIsNotLoggedAsAnError` (`internal/api/deployment_requests_test.go`).
  It submits a secret answer and leaves during the call. Case 1: the request is stored, there is no
  error-level line, and the info line is there. Case 2: the store fails (a trigger), and the error line
  is there. The secret is searched for in the whole log of both.

## Deliberate breaks (in a scratch copy, not the repository)

| Finding | Break | Result |
| --- | --- | --- |
| 4 | self-condition check disabled | `TestDEP4_ConditionOnItselfOrInALoopIsRefused` red, on the message |
| 4 | loop check disabled | same test red, form accepted |
| 6 | one address for every path | `TestUI2_ContractResponsesMatchSchemas` red (429, want 401) |
| 6 | old helper, 9 paths of equal length (scratch test, not kept) | red (429, want 401); green with the new helper |
| 7 | the case logged as an error again | new test red |
| 7 | every failure of a client that left made quiet | new test red (store failure not logged as an error) |
| 7 | submit no longer detached from the browser (`requests.go:213`) | new test red (request not stored) |
| 7 | the test's secret written into the info line | new test red |

## Commands
- `./ci.sh`: exit 0, 43 of 43 Bazel test targets pass (7 executed, 36 cached).
- `go test -count=1 -json ./...`: exit 0; 986 top-level tests and 1,548 subtests passed, 0 failed, 0 skipped.
  That is one top-level test more than verification 12 counted.
- UI: `//ui:test` passed from the Bazel cache, 520 tests in its log; no UI file changed.
- `go test -race -count=5 ./internal/api -run 'DEP10_ABrowser|DEP10_AnAccepted'`: pass.

## Files changed
`internal/api/helpers.go`, `internal/api/contract_test.go`, `internal/api/deployment_requests_test.go`,
`internal/deployform/validate_test.go`, and this task folder. No git writes; no server started.

## Confidence and gaps
- No permanent test guards finding 6 against a return to path length: today's paths all differ in
  length, and the scope allowed the helper only.
- The access-log line of such a request still says status 500, which nobody receives. Left as it was.
- Finding 7 was tested through the handler with a cancelled request context, not with a real browser or
  socket. A change (`replaces`) was not tested apart; it uses the same handler and `writeError`.
