// SPDX-License-Identifier: MIT

package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/panset/hourglass/internal/api/apierr"
	"github.com/panset/hourglass/internal/auth"
	"github.com/panset/hourglass/internal/deployform"
	"github.com/panset/hourglass/internal/deployments"
	"github.com/panset/hourglass/internal/store"
)

// A holder's deployment requests (docs/design/deployment-requests.md, sections
// A2 to A4 and G). The rules live in internal/deployments.

// connectDeployments gives the deployments service the event queue and the
// latest poll, which the router already has.
func connectDeployments(d Deps) {
	var events deployments.Emitter
	if d.Events != nil { // a nil *Dispatcher must not become a non-nil Emitter
		events = d.Events
	}
	var poll func() deployments.PollView
	if d.Collector != nil {
		poll = func() deployments.PollView {
			v := d.Collector.LastPoll()
			return deployments.PollView{OK: v.OK, Time: v.Time, Reported: v.Reported}
		}
	}
	d.Deployments.Connect(events, poll)
}

// deploymentFail answers a refusal of internal/deployments, or hands anything
// else on. Why a call was not delivered is told to admins only.
func (a *API) deploymentFail(w http.ResponseWriter, r *http.Request, caller *auth.User, err error) {
	var ref *deployments.Refusal
	var ae *deployments.AnswersError
	switch {
	case errors.As(err, &ae):
		err = answersRefused(ae)
	case errors.As(err, &ref):
		details := map[string]any{}
		if len(ref.Fields) > 0 {
			details["fields"] = ref.Fields
		}
		if ref.Reason != "" && caller.HasRole(store.RoleAdmin) {
			details["reason"] = ref.Reason
		}
		err = adminRefuseWith(ref.Code, ref.Message, ref.Field, details)
	}
	a.adminFail(w, r, err)
}

// getDeploymentForm is GET /api/v1/deployment-form: the form the Deploy dialog
// shows, for a user the feature is available to (DEP-1, DEP-2).
func (a *API) getDeploymentForm(w http.ResponseWriter, r *http.Request) {
	u, ok := userCaller(w, r)
	if !ok {
		return
	}
	if err := a.d.Deployments.RequireAvailable(r.Context(), a.d.Store, u.ID); err != nil {
		a.deploymentFail(w, r, u, err)
		return
	}
	row, err := a.d.Store.GetDeploymentForm(r.Context())
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	out, err := deploymentFormOf(row)
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// submitRequest is the body of a submit. Answers is read apart, because it can
// hold a secret.
type submitRequest struct {
	HoldID             *int64          `json:"hold_id"`
	FormRevision       *int64          `json:"form_revision"`
	Action             string          `json:"action"`
	Answers            json.RawMessage `json:"answers"`
	RunAt              *string         `json:"run_at"`
	ReleaseWhenDeleted bool            `json:"release_when_deleted"`
	Replaces           *int64          `json:"replaces"`
}

// createDeploymentRequest is POST /api/v1/setups/{id}/deployment-requests
// (DEP-5, DEP-6, DEP-9 to DEP-12, DEP-18). A user without the feature is
// refused before the body is read, so every body gets the same answer.
func (a *API) createDeploymentRequest(w http.ResponseWriter, r *http.Request) {
	u, ok := userCaller(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	if err := a.d.Deployments.RequireAvailable(ctx, a.d.Store, u.ID); err != nil {
		a.deploymentFail(w, r, u, err)
		return
	}
	setupID, ok := pathID(w, r)
	if !ok {
		return
	}
	var body submitRequest
	if !decodeSecretJSON(w, r, &body) {
		return
	}
	sub := deployments.Submission{HoldID: body.HoldID, FormRevision: body.FormRevision, Action: body.Action,
		ReleaseWhenDeleted: body.ReleaseWhenDeleted, Replaces: body.Replaces}
	if body.Action == store.DeploymentDeploy || len(body.Answers) > 0 {
		if sub.Answers, ok = decodeAnswers(w, body.Answers); !ok {
			return
		}
	}
	if body.RunAt != nil {
		at, err := time.Parse(time.RFC3339Nano, *body.RunAt)
		if at = at.UTC(); err != nil || at.Year() < 1 || at.Year() > 9999 { // the store's times have four-digit years
			apierr.WriteField(w, http.StatusBadRequest, apierr.Validation, "run_at must be an RFC 3339 timestamp", "run_at")
			return
		}
		sub.RunAt = &at
	}
	req, err := a.d.Deployments.Submit(ctx, u.ID, setupID, sub)
	if err != nil {
		a.deploymentFail(w, r, u, err)
		return
	}
	a.deploymentResponse(w, r, http.StatusCreated, req)
}

func deploymentCaller(u *auth.User) deployments.Caller {
	return deployments.Caller{ID: u.ID, Admin: u.HasRole(store.RoleAdmin)}
}

// getDeploymentRequest is GET /api/v1/deployment-requests/{id}: the holder's
// and the admins' read of one request (DEP-14).
func (a *API) getDeploymentRequest(w http.ResponseWriter, r *http.Request) {
	u, ok := userCaller(w, r)
	if !ok {
		return
	}
	id, ok := a.deploymentRequestID(w, r, u)
	if !ok {
		return
	}
	req, err := a.d.Deployments.Get(r.Context(), deploymentCaller(u), id)
	if err != nil {
		a.deploymentFail(w, r, u, err)
		return
	}
	a.deploymentResponse(w, r, http.StatusOK, req)
}

// deploymentRequestID is pathID, except that a user without the feature gets
// for a malformed id what every other id gets.
func (a *API) deploymentRequestID(w http.ResponseWriter, r *http.Request, u *auth.User) (int64, bool) {
	if _, ok := parseID(r.PathValue("id")); !ok && !u.HasRole(store.RoleAdmin) {
		if err := a.d.Deployments.RequireAvailable(r.Context(), a.d.Store, u.ID); err != nil {
			a.deploymentFail(w, r, u, err)
			return 0, false
		}
	}
	return pathID(w, r)
}

// cancelDeploymentRequest is POST /api/v1/deployment-requests/{id}/cancel
// (DEP-12). The body is optional for the holder; an admin sends a reason.
func (a *API) cancelDeploymentRequest(w http.ResponseWriter, r *http.Request) {
	u, ok := userCaller(w, r)
	if !ok {
		return
	}
	id, ok := a.deploymentRequestID(w, r, u)
	if !ok {
		return
	}
	// Who may see the request is settled before the body is read.
	if _, err := a.d.Deployments.Get(r.Context(), deploymentCaller(u), id); err != nil {
		a.deploymentFail(w, r, u, err)
		return
	}
	var body struct {
		Reason string `json:"reason"`
	}
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, MaxBodyBytes+1))
	if err != nil {
		apierr.Write(w, http.StatusBadRequest, apierr.Validation, "request body could not be read")
		return
	}
	if len(bytes.TrimSpace(raw)) > 0 {
		r.Body = io.NopCloser(bytes.NewReader(raw))
		if !decodeJSON(w, r, &body) {
			return
		}
	}
	req, err := a.d.Deployments.Cancel(r.Context(), deploymentCaller(u), id, body.Reason)
	if err != nil {
		a.deploymentFail(w, r, u, err)
		return
	}
	a.deploymentResponse(w, r, http.StatusOK, req)
}

// deploymentRequestJSON is a request as its holder and the admins read it. The
// form is the one it was submitted with. A cancelled request says why it ended,
// with the reason of the admin who ended it.
type deploymentRequestJSON struct {
	deployform.Request
	HoldID    int64                      `json:"hold_id"`
	SetupID   int64                      `json:"setup_id"`
	SetupName string                     `json:"setup_name"`
	Fields    []deployform.SnapshotField `json:"fields"`
	UpdatedAt string                     `json:"updated_at"`
	EndReason string                     `json:"end_reason,omitempty"`
	EndNote   string                     `json:"end_note,omitempty"`
}

func (a *API) deploymentResponse(w http.ResponseWriter, r *http.Request, status int, req store.DeploymentRequest) {
	out := deploymentRequestJSON{HoldID: req.HoldID, SetupID: req.SetupID, UpdatedAt: ts(req.UpdatedAt), EndReason: req.EndReason, EndNote: req.EndNote}
	var err error
	if out.Request, err = deployform.RequestOf(req, a.d.Clock.Now()); err != nil {
		a.writeError(w, r, err)
		return
	}
	form, err := deployform.LoadSnapshot(req.FormatVersion, req.FormJSON)
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	if out.Fields = form.Fields; out.Fields == nil {
		out.Fields = []deployform.SnapshotField{}
	}
	setup, err := a.d.Store.GetSetup(r.Context(), req.SetupID)
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	out.SetupName = setup.Name
	writeJSON(w, status, out)
}
