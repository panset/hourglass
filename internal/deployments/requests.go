// SPDX-License-Identifier: MIT

package deployments

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/panset/hourglass/internal/deployform"
	"github.com/panset/hourglass/internal/holds"
	"github.com/panset/hourglass/internal/settings"
	"github.com/panset/hourglass/internal/store"
	"github.com/panset/hourglass/pkg/hourglass"
)

// A holder's requests: submit, change, read and cancel
// (docs/design/deployment-requests.md, sections A2 to A4, B3, C1 and D2).

// Error codes of a Refusal. They equal the codes of api/openapi.yaml.
const (
	CodeValidation            = "validation"
	CodeNotFound              = "not_found"
	CodeConflict              = "conflict"
	CodeNotConfigured         = "not_configured"
	CodeSetupNotHeld          = "setup_not_held"
	CodeNotHolder             = "not_holder"
	CodeHoldEnded             = "hold_ended"
	CodeRequestOpen           = "request_open"
	CodeFormChanged           = "form_changed"
	CodeDeploymentRefused     = "deployment_refused"
	CodeAutomationUnavailable = "automation_unavailable"
	CodeRequestEnded          = "request_ended"
	CodeStaleReport           = "stale_report"
)

// AuditAdminCancel is the audit_log action of a request an admin ended.
const AuditAdminCancel = "deployment_request.admin_cancel"

// MaxEndNote is the longest reason an admin gives, in characters after trimming.
const MaxEndNote = 500

// Refusal is a request that was not accepted, or not cancelled, and why.
// Message is safe to show the user.
type Refusal struct {
	Code    string
	Message string
	Field   string            // the member of the body at fault
	Fields  map[string]string // the integration service's message per field key
	// Reason is why the call was not delivered, a hourglass.Receiver* value.
	// It is for admins: a developer is told only that automation is unavailable.
	Reason string
}

func (e *Refusal) Error() string { return e.Message }

func refuse(code, format string, args ...any) error {
	return &Refusal{Code: code, Message: fmt.Sprintf(format, args...)}
}

func invalid(field, format string, args ...any) error {
	return &Refusal{Code: CodeValidation, Field: field, Message: fmt.Sprintf(format, args...)}
}

var errNotAvailable = &Refusal{Code: CodeNotConfigured, Message: "Automated deployment is not turned on."}

// Emitter queues an event for the hooks. *events.Dispatcher satisfies it.
type Emitter interface{ Emit(e hourglass.Event) }

// PollView is the latest successful poll. The zero value is "none yet".
type PollView struct {
	OK       bool
	Time     time.Time                   // when it started
	Reported func(setupName string) bool // whether the provider reported the setup
}

// Connect gives the service the event queue and the poll view. Requests need
// both; the test request needs neither. Call it before the first request.
func (s *Service) Connect(events Emitter, poll func() PollView) { s.events, s.poll = events, poll }

func (s *Service) emit(e hourglass.Event) {
	if s.events != nil {
		s.events.Emit(e)
	}
}

// requestReader is what the rules about requests read. *store.Store and
// *store.Tx both satisfy it.
type requestReader interface {
	Reader
	GetSetup(ctx context.Context, id int64) (store.Setup, error)
	GetHold(ctx context.Context, id int64) (store.Hold, error)
	ActiveHoldForSetup(ctx context.Context, setupID int64) (store.Hold, error)
	GetDeploymentRequest(ctx context.Context, id int64) (store.DeploymentRequest, error)
	ListOpenDeploymentRequests(ctx context.Context) ([]store.DeploymentRequest, error)
}

// RequireAvailable returns a *Refusal unless the user may use the feature now.
func (s *Service) RequireAvailable(ctx context.Context, r Reader, userID int64) error {
	ok, err := s.Available(ctx, r, userID)
	if err != nil {
		return err
	}
	if !ok {
		return errNotAvailable
	}
	return nil
}

// Submission is what a developer sends to ask for a deployment or an undeploy.
type Submission struct {
	HoldID             *int64 // the hold the page showed; nil skips that check
	Action             string
	FormRevision       *int64 // of a deploy
	Answers            map[string]deployform.Answer
	RunAt              *time.Time // nil means now
	ReleaseWhenDeleted bool       // of an undeploy
	Replaces           *int64     // the scheduled request this one changes
}

// checkShape refuses what no state of the server could make right.
func (sub Submission) checkShape() error {
	switch sub.Action {
	case store.DeploymentDeploy:
		if sub.FormRevision == nil {
			return invalid("form_revision", "form_revision is required for a deploy")
		}
		if sub.ReleaseWhenDeleted {
			return invalid("release_when_deleted", "only an undeploy can release the setup")
		}
	case store.DeploymentUndeploy:
		if sub.FormRevision != nil {
			return invalid("form_revision", "an undeploy has no form")
		}
		if len(sub.Answers) > 0 {
			return invalid("answers", "an undeploy has no answers")
		}
	default:
		return invalid("action", "action must be deploy or undeploy")
	}
	return nil
}

// Submit asks for a deployment, or changes a scheduled request when
// sub.Replaces is set. The checks run in the order of section A2, so the
// integration service is never asked about a request that would be refused
// here. Nothing is stored unless the service accepts and the checks on the
// hold still pass in the transaction that stores the request.
//
// A refusal is a *Refusal, or an *AnswersError when the answers do not fit the
// form. Once an id is drawn, the end of ctx no longer stops the submit.
func (s *Service) Submit(ctx context.Context, userID, setupID int64, sub Submission) (store.DeploymentRequest, error) {
	var none store.DeploymentRequest
	st := s.d.Store
	if err := s.RequireAvailable(ctx, st, userID); err != nil {
		return none, err
	}
	if err := sub.checkShape(); err != nil {
		return none, err
	}
	setup, err := st.GetSetup(ctx, setupID)
	if errors.Is(err, store.ErrNotFound) {
		return none, refuse(CodeNotFound, "Setup not found.")
	}
	if err != nil {
		return none, err
	}
	hold, err := checkHold(ctx, st, userID, setup, sub)
	if err != nil {
		return none, err
	}
	if err := s.checkDeployed(ctx, setup, sub.Action); err != nil {
		return none, err
	}
	var form deployform.Form // empty for an undeploy
	if sub.Action == store.DeploymentDeploy {
		row, err := st.GetDeploymentForm(ctx)
		if err != nil {
			return none, err
		}
		if row.Revision != *sub.FormRevision {
			return none, refuse(CodeFormChanged, "The form has changed. Check your answers.")
		}
		if form, err = deployform.LoadForm(row.FormatVersion, row.DefinitionJSON); err != nil {
			return none, err
		}
	}
	if sub.RunAt != nil && !sub.RunAt.After(s.d.Clock.Now()) {
		return none, invalid("run_at", "Choose a time in the future.")
	}
	clean, problems := form.CheckAnswers(sub.Answers)
	if problems != nil {
		return none, &AnswersError{Form: form, Problems: problems}
	}

	// Everything that can fail without the service is done before the call.
	req := store.DeploymentRequest{Replaces: sub.Replaces, HoldID: hold.ID, SetupID: setup.ID, UserID: userID, Action: sub.Action,
		RunAt: sub.RunAt, ReleaseWhenDeleted: sub.ReleaseWhenDeleted, FormatVersion: deployform.RequestFormat}
	if req.FormJSON, req.AnswersJSON, err = kept(form, clean); err != nil {
		return none, err
	}
	who, err := s.partiesOf(ctx, st, req)
	if err != nil {
		return none, err
	}
	// From here the attempt has an id and leaves a call row, and an accepted
	// request is stored even when the browser has gone.
	ctx = context.WithoutCancel(ctx)
	if req.ID, err = st.NextDeploymentRequestID(ctx); err != nil {
		return none, err
	}
	kind := store.DeploymentCallSubmit
	if sub.Replaces != nil {
		kind = store.DeploymentCallChange
	}
	sent := who // the receiver gets its own copy
	res := s.Call(kind, hourglass.DeploymentCall{Time: s.d.Clock.Now(), User: &sent.user, Setup: &sent.setup, Hold: &sent.hold,
		Request: hourglass.DeploymentRequest{ID: req.ID, Replaces: clone(sub.Replaces), Action: sub.Action, RunAt: clone(sub.RunAt),
			ReleaseWhenDeleted: sub.ReleaseWhenDeleted, Answers: ToAnswers(clean)}}, form)
	switch res.Outcome {
	case store.DeploymentCallAccepted:
		return s.store(ctx, userID, setup, sub, req, who)
	case store.DeploymentCallRefused:
		return none, &Refusal{Code: CodeDeploymentRefused, Message: res.Message, Fields: res.Fields}
	}
	return none, &Refusal{Code: CodeAutomationUnavailable, Message: "Automation is unavailable.", Reason: res.Reason}
}

// kept returns the two documents a request stores, with no secret in them.
func kept(form deployform.Form, clean map[string]deployform.Answer) (formJSON, answersJSON string, err error) {
	snap, answers := form.Keep(clean)
	f, err := json.Marshal(snap)
	if err != nil {
		return "", "", err
	}
	a, err := json.Marshal(answers)
	return string(f), string(a), err
}

// store stores a request the integration service has accepted. The hold, the
// open request and the replaced one can have changed during the call, so they
// are checked again under the write lock, with who may use the feature. When
// the request is not stored the service is told, because it holds the request.
func (s *Service) store(ctx context.Context, userID int64, setup store.Setup, sub Submission, req store.DeploymentRequest, who parties) (store.DeploymentRequest, error) {
	sub.HoldID = &req.HoldID // the hold the service was told about, and no later one
	var stored store.DeploymentRequest
	var replaced *store.DeploymentRequest
	err := s.d.Store.Tx(ctx, func(tx *store.Tx) error {
		if err := s.RequireAvailable(ctx, tx, userID); err != nil {
			return err
		}
		if _, err := checkHold(ctx, tx, userID, setup, sub); err != nil {
			return err
		}
		mode, err := settings.LoadAutomationMode(ctx, tx)
		if err != nil {
			return err
		}
		now := s.d.Clock.Now()
		req.CreatedMode, req.CreatedAt = string(mode), now
		if req.Phase = store.DeploymentScheduled; req.RunAt == nil {
			req.Phase, req.DueAt = store.DeploymentDue, &now
		}
		if sub.Replaces != nil {
			old, err := tx.CancelDeploymentRequest(ctx, *sub.Replaces, []string{store.DeploymentScheduled},
				store.DeploymentEndReplaced, &userID, "", now)
			if err != nil {
				return err
			}
			replaced = &old
		}
		if err := tx.InsertDeploymentRequest(ctx, req); err != nil {
			return err
		}
		stored, err = tx.GetDeploymentRequest(ctx, req.ID)
		return err
	})
	if err != nil {
		if errors.Is(err, store.ErrRequestOpen) {
			err = requestOpen(setup)
		}
		s.notStored(ctx, req, who, err)
		return store.DeploymentRequest{}, err
	}
	if replaced != nil {
		s.emitCancelled(*replaced, who)
	}
	return stored, nil
}

// notStored tells the integration service to drop a request it accepted. It
// never does so for a request that stands: after a failed commit the row
// decides, and when it cannot be read nothing is sent. The service then drops
// the request because the read does not list it.
func (s *Service) notStored(ctx context.Context, req store.DeploymentRequest, who parties, cause error) {
	if _, err := s.d.Store.GetDeploymentRequest(ctx, req.ID); !errors.Is(err, store.ErrNotFound) {
		s.d.Logger.Error("an accepted deployment request may not have been stored", "request_id", req.ID)
		return
	}
	code := "internal"
	var ref *Refusal
	if errors.As(cause, &ref) {
		code = ref.Code
	}
	s.d.Logger.Warn("an accepted deployment request was not stored", "request_id", req.ID, "code", code)
	now := s.d.Clock.Now()
	req.Phase, req.EndReason, req.EndedAt = store.DeploymentCancelled, deployform.EndNotStored, &now
	if req.CreatedAt.IsZero() {
		req.CreatedAt = now
	}
	if now, err := s.partiesOf(ctx, s.d.Store, req); err == nil { // the hold can have ended during the call
		who = now
	}
	s.emitCancelled(req, who)
}

// checkHold runs the checks of section A2 on the hold, its open request and
// the replaced one, and returns the hold.
func checkHold(ctx context.Context, r requestReader, userID int64, setup store.Setup, sub Submission) (store.Hold, error) {
	var none store.Hold
	if sub.HoldID != nil {
		h, err := r.GetHold(ctx, *sub.HoldID)
		if err != nil && !errors.Is(err, store.ErrNotFound) {
			return none, err
		}
		if err == nil && h.UserID == userID && h.SetupID == setup.ID && h.ReleasedAt != nil {
			return none, refuse(CodeHoldEnded, "Your hold on %s has ended.", setup.Name)
		}
	}
	h, err := r.ActiveHoldForSetup(ctx, setup.ID)
	switch {
	case errors.Is(err, store.ErrNotFound):
		return none, refuse(CodeSetupNotHeld, "%s is free. Acquire it first.", setup.Name)
	case err != nil:
		return none, err
	case h.UserID != userID:
		return none, refuse(CodeNotHolder, "You do not hold %s. Only its holder can ask for a deployment.", setup.Name)
	case sub.HoldID != nil && *sub.HoldID != h.ID: // says nothing about whose hold it is
		return none, invalid("hold_id", "hold_id is not your hold on %s", setup.Name)
	case holds.Pending(h):
		return none, refuse(CodeConflict, "%s is being released.", setup.Name)
	}
	open, err := r.ListOpenDeploymentRequests(ctx)
	if err != nil {
		return none, err
	}
	for _, o := range open {
		if o.HoldID == h.ID && (sub.Replaces == nil || *sub.Replaces != o.ID) {
			return none, requestOpen(setup)
		}
	}
	if sub.Replaces == nil {
		return h, nil
	}
	old, err := r.GetDeploymentRequest(ctx, *sub.Replaces)
	switch {
	case errors.Is(err, store.ErrNotFound), err == nil && old.HoldID != h.ID:
		return none, refuse(CodeNotFound, "The request to change was not found.")
	case err != nil:
		return none, err
	case !old.Open():
		return none, refuse(CodeRequestEnded, "The scheduled request has already ended.")
	case old.Phase != store.DeploymentScheduled:
		return none, refuse(CodeConflict, "The scheduled request has already started.")
	}
	return h, nil
}

func requestOpen(setup store.Setup) error {
	return refuse(CodeRequestOpen, "%s already has an open request.", setup.Name)
}

// checkDeployed refuses a deploy of a setup that is deployed, an undeploy of
// one that is not, and either while that is not known.
func (s *Service) checkDeployed(ctx context.Context, setup store.Setup, action string) error {
	ended, err := s.d.Store.LastEndedDeploymentRequests(ctx)
	if err != nil {
		return err
	}
	var last *store.DeploymentRequest
	if i := slices.IndexFunc(ended, func(r store.DeploymentRequest) bool { return r.SetupID == setup.ID }); i >= 0 {
		last = &ended[i]
	}
	deployed, known := s.Deployed(setup.Name, last)
	switch {
	case !known:
		return refuse(CodeConflict, "It is not known yet whether %s is deployed. Try again in a few minutes.", setup.Name)
	case deployed && action == store.DeploymentDeploy:
		return refuse(CodeConflict, "%s is already deployed.", setup.Name)
	case !deployed && action == store.DeploymentUndeploy:
		return refuse(CodeConflict, "%s is not deployed.", setup.Name)
	}
	return nil
}

// Deployed says whether the latest successful poll reports the setup. It is
// not known before the first one, nor after a request that succeeded until a
// poll that started later than that report. lastEnded is the request that
// ended last on the setup, or nil. It is the setup's, not the hold's: a new
// holder cannot trust the old poll either.
func (s *Service) Deployed(setupName string, lastEnded *store.DeploymentRequest) (deployed, known bool) {
	var v PollView
	if s.poll != nil {
		v = s.poll()
	}
	if !v.OK {
		return false, false
	}
	if lastEnded != nil && lastEnded.Phase == store.DeploymentSucceeded && lastEnded.StatusReceivedAt != nil &&
		!v.Time.Truncate(time.Millisecond).After(*lastEnded.StatusReceivedAt) { // the store keeps milliseconds
		return false, false
	}
	return v.Reported(setupName), true
}

// Caller is who reads or cancels a request.
type Caller struct {
	ID    int64
	Admin bool
}

// Get returns a request to its holder or an admin (sections D2 and G). When
// the feature is not available to the holder only an open request can be read.
func (s *Service) Get(ctx context.Context, c Caller, id int64) (store.DeploymentRequest, error) {
	return s.readable(ctx, s.d.Store, c, id)
}

func (s *Service) readable(ctx context.Context, r requestReader, c Caller, id int64) (store.DeploymentRequest, error) {
	req, err := r.GetDeploymentRequest(ctx, id)
	found := err == nil
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return req, err
	}
	own := found && req.UserID == c.ID
	if found && (c.Admin || own && req.Open()) {
		return req, nil
	}
	if !c.Admin {
		if err := s.RequireAvailable(ctx, r, c.ID); err != nil {
			return store.DeploymentRequest{}, err
		}
	}
	if !own { // the same answer for no such request and for someone else's
		return store.DeploymentRequest{}, refuse(CodeNotFound, "Request not found.")
	}
	return req, nil
}

// Cancel ends a request (section A4). Its holder can cancel one that is
// scheduled, or due and overdue. An admin ends any open request with a reason,
// which is audited; an admin who holds the setup and gives none cancels as the
// holder. The integration service is told after the commit.
func (s *Service) Cancel(ctx context.Context, c Caller, id int64, reason string) (store.DeploymentRequest, error) {
	reason = strings.TrimSpace(reason)
	var out store.DeploymentRequest
	var who parties
	err := s.d.Store.Tx(ctx, func(tx *store.Tx) error {
		req, err := s.readable(ctx, tx, c, id)
		if err != nil {
			return err
		}
		if !req.Open() {
			return refuse(CodeRequestEnded, "This request has already ended.")
		}
		now := s.d.Clock.Now()
		asAdmin := c.Admin && (reason != "" || req.UserID != c.ID)
		switch {
		case asAdmin && (reason == "" || utf8.RuneCountInString(reason) > MaxEndNote):
			return invalid("reason", "Give a reason of 1 to %d characters.", MaxEndNote)
		case asAdmin:
		case reason != "":
			return invalid("reason", "Only an admin gives a reason.")
		case req.Phase != store.DeploymentScheduled && !deployform.Overdue(req, now):
			return refuse(CodeConflict, "It has already started and cannot be cancelled.")
		}
		end := store.DeploymentEndHolder
		if asAdmin {
			end = store.DeploymentEndAdmin
		}
		if out, err = tx.CancelDeploymentRequest(ctx, id, []string{req.Phase}, end, &c.ID, reason, now); err != nil {
			return err
		}
		if who, err = s.partiesOf(ctx, tx, out); err != nil {
			return err
		}
		if !asAdmin {
			return nil
		}
		return auditCancel(ctx, tx, c.ID, req, who.setup.Name, reason, now)
	})
	if err != nil {
		return store.DeploymentRequest{}, err
	}
	s.emitCancelled(out, who)
	return out, nil
}

// auditCancel writes what the admin ended and why. It holds no answer.
func auditCancel(ctx context.Context, tx *store.Tx, actorID int64, req store.DeploymentRequest, setup, reason string, now time.Time) error {
	doc := map[string]any{"setup": setup, "hold_id": req.HoldID, "user_id": req.UserID, "action": req.Action, "phase": req.Phase}
	before, err := json.Marshal(doc)
	if err != nil {
		return err
	}
	doc["phase"], doc["reason"] = store.DeploymentCancelled, reason
	after, err := json.Marshal(doc)
	if err != nil {
		return err
	}
	_, err = tx.AppendAudit(ctx, store.AuditEntry{ActorID: &actorID, Action: AuditAdminCancel,
		Target: fmt.Sprintf("deployment_request:%d", req.ID), BeforeJSON: string(before), AfterJSON: string(after)}, now)
	return err
}

// parties are the user, the setup and the hold of a request, as the
// integration service and the hooks get them.
type parties struct {
	user  hourglass.User
	setup hourglass.Setup
	hold  hourglass.Hold
}

func (s *Service) partiesOf(ctx context.Context, r requestReader, req store.DeploymentRequest) (parties, error) {
	var p parties
	u, err := r.GetUser(ctx, req.UserID)
	if err != nil {
		return p, err
	}
	roles, err := r.GetUserRoles(ctx, req.UserID)
	if err != nil {
		return p, err
	}
	setup, err := r.GetSetup(ctx, req.SetupID)
	if err != nil {
		return p, err
	}
	h, err := r.GetHold(ctx, req.HoldID)
	if err != nil {
		return p, err
	}
	return partiesFrom(u, roles, setup, h), nil
}

func partiesFrom(u store.User, roles []string, setup store.Setup, h store.Hold) (p parties) {
	p.user = hourglass.User{ID: u.ID, Username: u.Username, Email: u.Email, Name: u.Name, Roles: roles}
	p.setup = hourglass.Setup{Name: setup.Name, Labels: setup.Labels}
	if setup.DetailsJSON != "" {
		p.setup.Details = json.RawMessage(setup.DetailsJSON)
	}
	p.hold = hourglass.Hold{ID: h.ID, SetupName: setup.Name, UserID: h.UserID, AcquiredAt: h.AcquiredAt,
		MeteringStartedAt: h.MeteringStartedAt, DeployedAt: h.DeployedAt, ReleaseRequestedAt: h.ReleaseRequestedAt, ReleasedAt: h.ReleasedAt}
	return p
}

// emitCancelled queues deployment_request.cancelled. Call it after the commit.
func (s *Service) emitCancelled(req store.DeploymentRequest, who parties) {
	e, err := deployform.CancelledEvent(req, who.user, who.setup, who.hold, s.d.Clock.Now())
	if err != nil {
		s.d.Logger.Error("a deployment event could not be built", "request_id", req.ID, "err", err)
		return
	}
	s.emit(e)
}
