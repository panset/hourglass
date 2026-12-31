// SPDX-License-Identifier: MIT

package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/panset/hourglass/internal/api/apierr"
	"github.com/panset/hourglass/internal/deployform"
	"github.com/panset/hourglass/internal/deployments"
	"github.com/panset/hourglass/internal/settings"
	"github.com/panset/hourglass/internal/store"
	"github.com/panset/hourglass/pkg/hourglass"
)

// The admin routes of automated deployment requests
// (docs/design/deployment-requests.md, section G). The form's rules live in
// internal/deployform, the call to the integration service in
// internal/deployments.

// deploymentForm is the answer of both form routes. Revision is 0 when no
// form is saved.
type deploymentForm struct {
	Revision int64              `json:"revision"`
	Fields   []deployform.Field `json:"fields"`
}

func deploymentFormOf(row store.DeploymentForm) (deploymentForm, error) {
	f, err := deployform.LoadForm(row.FormatVersion, row.DefinitionJSON)
	return deploymentForm{Revision: row.Revision, Fields: f.Fields}, err
}

// getAutomationForm is GET /api/v1/admin/automation/form (DEP-2).
func (a *API) getAutomationForm(w http.ResponseWriter, r *http.Request) {
	out := deploymentForm{Fields: []deployform.Field{}}
	row, err := a.d.Store.GetDeploymentForm(r.Context())
	if err == nil {
		out, err = deploymentFormOf(row)
	} else if isNotFound(err) {
		err = nil
	}
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// replaceAutomationForm is PUT /api/v1/admin/automation/form (DEP-2). The
// revision is compared and the form saved in one write transaction, so of two
// saves made from one revision the later is refused.
func (a *API) replaceAutomationForm(w http.ResponseWriter, r *http.Request) {
	caller, ok := adminCaller(w, r)
	if !ok {
		return
	}
	var body struct {
		Revision *int64              `json:"revision"`
		Fields   *[]deployform.Field `json:"fields"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	if body.Revision == nil {
		apierr.WriteField(w, http.StatusBadRequest, apierr.Validation, "revision is required", "revision")
		return
	}
	if body.Fields == nil {
		apierr.WriteField(w, http.StatusBadRequest, apierr.Validation, "fields is required", "fields")
		return
	}
	form, err := deployform.Form{Fields: *body.Fields}.Validate()
	if err != nil {
		var de *deployform.DefinitionError
		if errors.As(err, &de) {
			err = adminInvalid(de.Field, "%s", de.Message)
		}
		a.adminFail(w, r, err)
		return
	}
	doc, err := json.Marshal(form)
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	ctx := r.Context()
	now := a.d.Clock.Now()
	var saved store.DeploymentForm
	err = a.d.Store.Tx(ctx, func(tx *store.Tx) error {
		var before any // null in the audit log when no form was saved
		old, err := tx.GetDeploymentForm(ctx)
		switch {
		case err == nil:
			if before, err = deployform.LoadForm(old.FormatVersion, old.DefinitionJSON); err != nil {
				return err
			}
		case !isNotFound(err):
			return err
		}
		if old.Revision != *body.Revision {
			return adminRefuse(apierr.FormChanged, "The saved form has changed since you opened it.")
		}
		if saved, err = tx.SaveDeploymentForm(ctx, deployform.FormFormat, string(doc), &caller.ID, now); err != nil {
			return err
		}
		return putAudit(ctx, tx, caller.ID, auditAutomationFormReplace, "automation:form", before, form, now)
	})
	if err != nil {
		a.adminFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, deploymentForm{Revision: saved.Revision, Fields: form.Fields})
}

// decodeSecretJSON is decodeJSON for a body that can hold a secret: a refusal
// names no member the route does not know, because that could be one.
func decodeSecretJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	var raw json.RawMessage
	if !decodeJSON(w, r, &raw) { // the content type, the size and the syntax
		return false
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	err := dec.Decode(v)
	var te *json.UnmarshalTypeError
	switch {
	case err == nil:
		return true
	case errors.As(err, &te) && te.Field != "": // a member v has
		apierr.WriteField(w, http.StatusBadRequest, apierr.Validation, te.Field+" is not of the right type", te.Field)
	default:
		apierr.Write(w, http.StatusBadRequest, apierr.Validation, "the request body has a member this route does not know, or is not an object")
	}
	return false
}

// decodeAnswers reads submitted answers. The body can hold a secret anywhere,
// also as a misplaced key, so the refusal never quotes it: ok false means the
// answer is already written.
func decodeAnswers(w http.ResponseWriter, raw json.RawMessage) (answers map[string]deployform.Answer, ok bool) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if len(raw) == 0 || dec.Decode(&answers) != nil || answers == nil {
		apierr.WriteField(w, http.StatusBadRequest, apierr.Validation,
			"answers must be an object with one answer per field key", "answers")
		return nil, false
	}
	return answers, true
}

// answersRefused turns answers the form refuses into 400 validation: the first
// problem in the form's order, and all of them in details.fields. A key the
// form does not have is not repeated.
func answersRefused(e *deployments.AnswersError) error {
	var first error
	fields := map[string]string{}
	for _, fd := range e.Form.Fields {
		p, refused := e.Problems[fd.Key]
		if !refused {
			continue
		}
		fields[fd.Key] = p
		if first == nil {
			first = adminRefuseWith(apierr.Validation, fd.Label+": "+p, "answers."+fd.Key, map[string]any{"fields": fields})
		}
	}
	if first == nil {
		return adminInvalid("answers", "The form has no field for one of the answers.")
	}
	return first
}

// testResult is the answer of a test request. How the test ended is data, not
// an error, so the status is always 200.
type testResult struct {
	Outcome    string            `json:"outcome"`
	Message    *string           `json:"message"`
	Fields     map[string]string `json:"fields"`
	Reason     *string           `json:"reason"`
	HTTPStatus int               `json:"http_status,omitempty"`
	DurationMS int64             `json:"duration_ms"`
}

// testAudit is the audit snapshot of a test request: how it ended, and no
// answer or text of the service.
type testAudit struct {
	Outcome string `json:"outcome"`
	Reason  string `json:"reason,omitempty"` // only when not delivered
}

// sendTestRequest is POST /api/v1/admin/automation/test-request (DEP-28).
func (a *API) sendTestRequest(w http.ResponseWriter, r *http.Request) {
	caller, ok := adminCaller(w, r)
	if !ok {
		return
	}
	var body struct {
		Answers json.RawMessage `json:"answers"`
	}
	if !decodeSecretJSON(w, r, &body) {
		return
	}
	answers, ok := decodeAnswers(w, body.Answers)
	if !ok {
		return
	}
	res, err := a.d.Deployments.Test(r.Context(), hourglass.User{ID: caller.ID, Username: caller.Username,
		Email: caller.Email, Name: caller.Name, Roles: caller.Roles}, answers)
	if err != nil {
		var ne *deployments.NotReadyError
		var ae *deployments.AnswersError
		switch {
		case errors.As(err, &ne):
			err = adminRefuse(apierr.NotConfigured, "A test request cannot be sent: "+ne.Error()+".")
		case errors.As(err, &ae):
			err = answersRefused(ae)
		}
		a.adminFail(w, r, err)
		return
	}
	// The request was sent, so it is audited also when the browser has gone.
	ctx := context.WithoutCancel(r.Context())
	if err := a.d.Store.Tx(ctx, func(tx *store.Tx) error {
		return putAudit(ctx, tx, caller.ID, auditAutomationTestRequest, "automation:test_request", nil, testAudit{res.Outcome, res.Reason}, a.d.Clock.Now())
	}); err != nil {
		a.writeError(w, r, err)
		return
	}
	out := testResult{Outcome: res.Outcome, Message: nullIfEmpty(res.Message), Fields: res.Fields, Reason: nullIfEmpty(res.Reason),
		HTTPStatus: res.HTTPStatus, DurationMS: res.Duration.Milliseconds()}
	if out.Fields == nil {
		out.Fields = map[string]string{}
	}
	writeJSON(w, http.StatusOK, out)
}

// automationStatus is the answer of GET /api/v1/admin/automation: each item of
// the setup, so the page can say which is missing (DEP-29).
type automationStatus struct {
	Mode               settings.AutomationMode `json:"mode"`
	Form               automationFormState     `json:"form"`
	Receiver           automationReceiver      `json:"receiver"`
	ServiceAccounts    []automationAccount     `json:"service_accounts"`
	ProviderConfigured bool                    `json:"provider_configured"`
	LastTest           *automationCall         `json:"last_test"`
	Testers            []automationTester      `json:"testers"`
	TesterRequests     testerRequests          `json:"tester_requests"`
	Calls              []automationCall        `json:"calls"`
}

type automationFormState struct {
	Saved      bool    `json:"saved"`
	FieldCount int     `json:"field_count"`
	UpdatedAt  *string `json:"updated_at"`
}

type automationReceiver struct {
	Configured bool    `json:"configured"`
	Name       *string `json:"name"`
}

type automationAccount struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type automationTester struct {
	ID    int64  `json:"id"` // the user's
	Name  string `json:"name"`
	Email string `json:"email"`
}

type testerRequests struct {
	Completed int `json:"completed"`
	Failed    int `json:"failed"`
}

// automationCall is one call to the integration service. Its message is
// Hourglass's own, such as "HTTP 502"; a refusal has none (D147).
type automationCall struct {
	ID         int64   `json:"id"`
	At         string  `json:"at"`
	Kind       string  `json:"kind"`
	Action     string  `json:"action"`
	Setup      *string `json:"setup"`
	By         *string `json:"by"`
	Outcome    string  `json:"outcome"`
	Reason     *string `json:"reason"`
	Message    *string `json:"message"`
	DurationMS int64   `json:"duration_ms"`
}

func testerOf(u store.User) automationTester {
	return automationTester{ID: u.ID, Name: userDisplayName(u), Email: u.Email}
}

// getAutomation is GET /api/v1/admin/automation (DEP-29). It answers in every
// mode.
func (a *API) getAutomation(w http.ResponseWriter, r *http.Request) {
	out, err := a.automationView(r)
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (a *API) automationView(r *http.Request) (automationStatus, error) {
	s, err := a.d.Deployments.Status(r.Context())
	if err != nil {
		return automationStatus{}, err
	}
	list, err := a.d.Store.ListUsers(r.Context(), "")
	if err != nil {
		return automationStatus{}, err
	}
	users := make(map[int64]store.User, len(list))
	for _, u := range list {
		users[u.ID] = u
	}
	callOf := func(c store.DeploymentCall) automationCall {
		v := automationCall{ID: c.ID, At: ts(c.At), Kind: c.Kind, Action: c.Action, Setup: nullIfEmpty(c.SetupName),
			Outcome: c.Outcome, Reason: nullIfEmpty(c.Reason), Message: nullIfEmpty(c.Message), DurationMS: c.DurationMS}
		if c.UserID != nil {
			v.By = nullIfEmpty(userDisplayName(users[*c.UserID]))
		}
		return v
	}
	out := automationStatus{Mode: s.Mode,
		Receiver:           automationReceiver{Configured: s.Receiver != "", Name: nullIfEmpty(s.Receiver)},
		ProviderConfigured: a.d.Runtime.Provider != "",
		TesterRequests:     testerRequests{Completed: s.Completed, Failed: s.Failed},
		ServiceAccounts:    []automationAccount{}, Testers: []automationTester{}, Calls: []automationCall{}}
	if s.Form != nil {
		out.Form = automationFormState{Saved: true, FieldCount: s.FormFields, UpdatedAt: tsPtr(&s.Form.UpdatedAt)}
	}
	for _, x := range s.ServiceAccounts {
		out.ServiceAccounts = append(out.ServiceAccounts, automationAccount{ID: x.ID, Name: x.Name})
	}
	if s.LastTest != nil {
		c := callOf(*s.LastTest)
		out.LastTest = &c
	}
	for _, t := range s.Testers {
		out.Testers = append(out.Testers, testerOf(users[t.UserID]))
	}
	for _, c := range s.Calls {
		out.Calls = append(out.Calls, callOf(c))
	}
	return out, nil
}

// automationMode is the body and the answer of the mode route.
type automationMode struct {
	Mode settings.AutomationMode `json:"mode"`
}

// setAutomationMode is PUT /api/v1/admin/automation/mode (DEP-1).
func (a *API) setAutomationMode(w http.ResponseWriter, r *http.Request) {
	caller, ok := adminCaller(w, r)
	if !ok {
		return
	}
	var body automationMode
	if !decodeJSON(w, r, &body) {
		return
	}
	if !body.Mode.Valid() {
		apierr.WriteField(w, http.StatusBadRequest, apierr.Validation, "mode must be off, testing or on", "mode")
		return
	}
	ctx := r.Context()
	now := a.d.Clock.Now()
	err := a.d.Store.Tx(ctx, func(tx *store.Tx) error {
		old, err := a.d.Deployments.SetMode(ctx, tx, body.Mode, caller.ID, now)
		var ne *deployments.NotReadyError
		if errors.As(err, &ne) {
			return adminRefuse(apierr.Conflict, "Automated deployment cannot be turned on: "+ne.Error()+".")
		}
		if err != nil || old == body.Mode {
			return err
		}
		return putAudit(ctx, tx, caller.ID, auditAutomationMode, "automation:mode", automationMode{old}, body, now)
	})
	if err != nil {
		a.adminFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, body)
}

// testerAudit is the audit snapshot of a tester; the target names the user.
func testerAudit(u store.User) map[string]any {
	return map[string]any{"name": userDisplayName(u), "email": u.Email}
}

// addAutomationTester is POST /api/v1/admin/automation/testers (DEP-27).
func (a *API) addAutomationTester(w http.ResponseWriter, r *http.Request) {
	caller, ok := adminCaller(w, r)
	if !ok {
		return
	}
	var body struct {
		Email string `json:"email"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	ctx := r.Context()
	now := a.d.Clock.Now()
	var added store.User
	err := a.d.Store.Tx(ctx, func(tx *store.Tx) (err error) {
		added, err = a.d.Deployments.AddTester(ctx, tx, body.Email, caller.ID, now)
		var te *deployments.TesterError
		if errors.As(err, &te) {
			code := apierr.Validation
			if te.Already {
				code = apierr.Conflict
			}
			return adminRefuseWith(code, te.Message, "email", nil)
		}
		if err != nil {
			return err
		}
		return putAudit(ctx, tx, caller.ID, auditAutomationTesterAdd, targetID("user", added.ID), nil, testerAudit(added), now)
	})
	if err != nil {
		a.adminFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, testerOf(added))
}

// removeAutomationTester is DELETE /api/v1/admin/automation/testers/{id}
// (DEP-27); id is the user's. What the person already asked for goes on.
func (a *API) removeAutomationTester(w http.ResponseWriter, r *http.Request) {
	caller, ok := adminCaller(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	err := a.d.Store.Tx(ctx, func(tx *store.Tx) error {
		if err := tx.RemoveDeploymentTester(ctx, id); err != nil {
			return err
		}
		u, err := tx.GetUser(ctx, id)
		if err != nil {
			return err
		}
		return putAudit(ctx, tx, caller.ID, auditAutomationTesterRemove, targetID("user", id), testerAudit(u), nil, a.d.Clock.Now())
	})
	if err != nil {
		a.adminFail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// automationRequest is a request in the admin's list (DEP-16).
type automationRequest struct {
	ID        int64            `json:"id"`
	SetupID   int64            `json:"setup_id"`
	SetupName string           `json:"setup_name"`
	Holder    automationHolder `json:"holder"`
	Action    string           `json:"action"`
	Phase     string           `json:"phase"`
	Overdue   bool             `json:"overdue"`
	RunAt     *string          `json:"run_at"`
	DueAt     *string          `json:"due_at"`
	UpdatedAt string           `json:"updated_at"`
	Message   *string          `json:"message"`
	EndReason string           `json:"end_reason,omitempty"`
	EndNote   string           `json:"end_note,omitempty"`
}

type automationHolder struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// listAutomationRequests is GET /api/v1/admin/automation/requests: every open
// request, then the one that ended last on each setup (DEP-16). It answers in
// every mode.
func (a *API) listAutomationRequests(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	open, last, err := a.d.Deployments.Requests(ctx)
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	setups, err := a.d.Store.ListSetups(ctx, false)
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	names := make(map[int64]string, len(setups))
	for _, s := range setups {
		names[s.ID] = s.Name
	}
	users, err := a.usersByID(ctx)
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	now := a.d.Clock.Now()
	list := make([]automationRequest, 0, len(open)+len(last))
	for _, q := range append(open, last...) {
		list = append(list, automationRequest{ID: q.ID, SetupID: q.SetupID, SetupName: names[q.SetupID],
			Holder: automationHolder{ID: q.UserID, Name: userDisplayName(users[q.UserID])}, Action: q.Action, Phase: q.Phase,
			Overdue: deployform.Overdue(q, now), RunAt: tsPtr(q.RunAt), DueAt: tsPtr(q.DueAt), UpdatedAt: ts(q.UpdatedAt),
			Message: nullIfEmpty(q.StatusMessage), EndReason: q.EndReason, EndNote: q.EndNote})
	}
	writeJSON(w, http.StatusOK, map[string]any{"requests": list})
}
