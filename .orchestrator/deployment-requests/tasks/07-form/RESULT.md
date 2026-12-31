# 07 The form: result

Status: **done**. `./ci.sh` exits 0: "Executed 14 out of 42 tests: 42 tests pass" (Bazel targets; the rest were cached).
`go test ./... -count=1`: 908 top-level Go tests ran, 2253 with subtests; none failed or skipped. UI: 520 tests in 32 files.

## What was built
- **Definition** `internal/deployform/validate.go`: `Form.Validate`, all rules of design B1.
- **Answers** `internal/deployform/answers.go`: the wire type, "shown", the server's rules (B2), and what a request keeps (B3).
- **Routes** `internal/api/handlers_automation.go`: `GET` and `PUT /api/v1/admin/automation/form`. The revision is
  compared, the form saved and the audit row `automation.form_replace` written in one write transaction.
  `internal/store` did not change.
- **Error code** `form_changed` (409), in `apierr` and `api/openapi.yaml`.
- **Rule 5** of `tools/check_core_generic.sh`: the seven distinctive fields of the sample form, as key, label or Go name.
  Its pin is `TestCoreGenericRule5RefusesTheSampleForm`, which runs the script on small trees.

## What the form package exports for the next tasks
| Name | Use |
| --- | --- |
| `Form.Validate() (Form, error)` | The form to store, or a `*DefinitionError{Field, Message}` |
| `Answer` | A submitted or sent answer; one of `choice`, `text`, `preset`, `secret`, `checked`. Can hold a secret |
| `Form.Shown(answers) map[string]bool` | Every field key, shown or not |
| `Form.CheckAnswers(answers) (clean, problems)` | `clean` is what to send. `problems` is a message per field key, for `details.fields`; when it is not nil, `clean` is nil |
| `Form.Keep(clean) (Snapshot, map[string]StoredAnswer)` | What to store; pass it only what `CheckAnswers` returned |
| `TypeText` and so on, `MaxFields`, `MaxAnswer` and so on | Types and limits |

`LoadForm` reads the stored form. `deploymentFormOf` in `internal/api` turns the stored row into the route's answer; the
developer's `GET /deployment-form` (task 10) can reuse it and the `DeploymentForm` schema.

## Existing test lines changed
- `internal/api/router_test.go:56-57`: route count 61 to 63. It held 61 before this task, as the plan says.
- `internal/api/permissions_test.go`: both routes in `probeOps`, `probe` and `permExtraCover` (additions only).
- `internal/api/contract_test.go`: requests to both routes (additions only).

The `TestDEP30_*`, `TestDEP24_*` and `TestDEP23_*` tests pass unedited.

## Tests, and how each was seen to fail
The breaks ran through `go test -overlay`, so no repository file was altered.

| Test | Break that turned it red |
| --- | --- |
| `TestDEP2_FormSaveNamesTheInvalidField` (`internal/deployform`, `internal/api`) | One check removed at a time: duplicate key, no values, missing field, loop, on a secret, secret default; also the label left out of the message |
| `TestDEP2_FormChangeIsAuditedWithBeforeAndAfter` | Before left out; after left out |
| `TestDEP2_FormSavedMeanwhileIsNotOverwritten` | No comparison; missing revision read as 0; comparison made outside the transaction (caught by the saves at once) |
| `TestDEP3_PresetAndTypedTextAreDistinctOnTheWire` | A preset sent as text |
| `TestDEP4_HiddenFieldIsRefusedAndNeverRequired` | A hidden answer accepted; a hidden field required |
| `TestDEP4_ConditionOnItselfOrInALoopIsRefused` | Loop check removed; loop and self checks removed |
| `TestDEP4_ShownFollowsChainsOfConditions` (the table) | Chain ignored; only the first of `any_of` used |
| `TestDEP5_RequiredSecretIsRefusedAndNamed` (both packages) | Check removed |
| `TestDEP2_OnlyAnAdminReadsOrSavesTheForm` | Both routes opened to every role |
| `TestDEP5_AnswerMessagesNeverRepeatAValue`, `TestKeepStripsSecretsAndHiddenFields` | A value put in a message; a secret kept |

Removing only the self check turns nothing red: the loop check still refuses that form, with a less exact message.
`TestCheckAnswers`, `TestValidateNormalizesTheDefinition` and `TestDEP2_FormIsSavedWholeInTheAdminsOrder` are also new;
I made no break for these three.

Rule 5: a planted `internal/deployform/planted_t07.go` with `form_factor` gave
`internal/deployform/planted_t07.go:1: rule5: ...` and exit 1. It is removed and the script passes.
The pin test goes red on a copy of the script whose rule 5 matches nothing (run in the scratch directory).

## Decisions for the orchestrator
The design is silent on each of these.
1. **A shown checkbox with no answer counts as not ticked** in conditions, so a field shown for "not ticked" is shown and
   can be required. No answer is added for it: the service and the stored request see none. Task 22's guide should say so.
2. Blank text in an optional field counts as no answer. A secret is not trimmed; one of only spaces is blank.
3. A hidden field may carry no answer at all, not even a blank one.
4. Limits the design does not give: 50 presets per field, preset labels as field labels (1 to 80), a choice or a default
   text at most 500 characters (the limit of an answer), no blank choice.
5. `choices` on a field that is not a choice is refused, as presets are outside a text field.
6. Messages read "{label}: {problem}."; a field without a usable label is "Field 3". Only the first problem is reported.
7. In a loop, the field named is the first one in the list that is part of the loop.
8. The definition is checked before the revision, so an invalid form from an old revision gets 400, not 409.
9. The audit row holds `{"fields": [...]}` without the revision, target `automation:form`; before is null on the first save.
   Saving an unchanged form counts as a save.
10. `default: null` is read as no default.
11. Rule 5 looks for field names only. The sample's values (version numbers, sizes) are too common to search for.

## Files changed
- New: `internal/deployform/{validate,validate_test,answers,answers_test}.go`,
  `internal/api/{handlers_automation,deployment_form_test}.go`
- Changed: `internal/api/{admin_common,api,handlers_admin,routes}.go`, `internal/api/apierr/apierr.go`,
  `internal/api/{contract,permissions,router}_test.go`, `api/openapi.yaml`, `ui/src/api/schema.gen.ts` (regenerated),
  `tools/{check_core_generic.sh,ci_test.go,BUILD.bazel}`, and the `BUILD.bazel` of `internal/api` and `internal/deployform`

## Commands
`npm run gen:api`; `bazel run //:gazelle`; `tools/check_core_generic.sh`; `go test ./... -count=1 -v`; the breaks;
`./ci.sh`. All as reported above. No git writes; no port of the owner's instance used.

## Confidence and gaps
- `Answer`, `Shown`, `CheckAnswers` and `Keep` have no caller yet; tasks 08 and 10 use them first.
- That a hidden field is not sent, and that a developer sees a saved form, are proven only in the package here. The routes
  that show it end to end come with tasks 08 and 10.
- A form saved by a later release in an unknown format makes both routes answer 500, and it cannot be replaced from here.
