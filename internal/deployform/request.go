// SPDX-License-Identifier: MIT

package deployform

import (
	"encoding/json"
	"time"

	"github.com/panset/hourglass/internal/store"
	"github.com/panset/hourglass/pkg/hourglass"
)

// OverdueAfter is how long a request may be due before it is overdue.
const OverdueAfter = 10 * time.Minute

// EndNotStored is the reason of the cancelled event for a request that the
// integration service accepted and that was then not stored. No stored request
// has it; the other reasons are the store.DeploymentEnd values.
const EndNotStored = "not_stored"

// Overdue reports whether a request is due and has been for OverdueAfter
// without a report (section A1). Nothing stores it.
func Overdue(r store.DeploymentRequest, now time.Time) bool {
	return r.Phase == store.DeploymentDue && r.DueAt != nil && !now.Before(r.DueAt.Add(OverdueAfter))
}

// Request is a stored request as every reader sees it (section C3). It is
// built from the stored row, which holds no secret.
type Request struct {
	ID                 int64                   `json:"id"`
	Replaces           *int64                  `json:"replaces"`
	Action             string                  `json:"action"`
	Phase              string                  `json:"phase"`
	Overdue            bool                    `json:"overdue"`
	RunAt              *string                 `json:"run_at"` // null: submitted for now
	DueAt              *string                 `json:"due_at"` // null while scheduled
	CreatedAt          string                  `json:"created_at"`
	ReleaseWhenDeleted bool                    `json:"release_when_deleted"`
	Answers            map[string]StoredAnswer `json:"answers"`
	Status             *RequestStatus          `json:"status"` // null before the first report
}

// RequestStatus is the latest report of the integration service. The phase it
// reported is the request's.
type RequestStatus struct {
	Message    *string           `json:"message"`
	ObservedAt *string           `json:"observed_at"`
	ReceivedAt *string           `json:"received_at"`
	Resolved   map[string]string `json:"resolved"` // by field key
}

// RequestOf builds the view of a stored request at a time.
func RequestOf(r store.DeploymentRequest, now time.Time) (Request, error) {
	answers, err := LoadAnswers(r.FormatVersion, r.AnswersJSON)
	if err != nil {
		return Request{}, err
	}
	if answers == nil {
		answers = map[string]StoredAnswer{}
	}
	out := Request{ID: r.ID, Replaces: r.Replaces, Action: r.Action, Phase: r.Phase, Overdue: Overdue(r, now),
		RunAt: stamp(r.RunAt), DueAt: stamp(r.DueAt), CreatedAt: store.FormatTime(r.CreatedAt),
		ReleaseWhenDeleted: r.ReleaseWhenDeleted, Answers: answers}
	if r.StatusReceivedAt != nil {
		resolved, err := LoadResolved(r.FormatVersion, r.ResolvedJSON)
		if err != nil {
			return Request{}, err
		}
		if resolved == nil {
			resolved = map[string]string{}
		}
		out.Status = &RequestStatus{ObservedAt: stamp(r.StatusObservedAt), ReceivedAt: stamp(r.StatusReceivedAt), Resolved: resolved}
		if r.StatusMessage != "" {
			out.Status.Message = &r.StatusMessage
		}
	}
	return out, nil
}

// ServiceRequest is a request as the integration service gets it, in the read
// and in the data.request of an event.
type ServiceRequest struct {
	Request
	User  RequestUser  `json:"user"`
	Setup RequestSetup `json:"setup"`
	Hold  RequestHold  `json:"hold"`
}

// RequestUser is the holder.
type RequestUser struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Name     string `json:"name"`
}

// RequestSetup is the setup, with what the service needs to act on it.
type RequestSetup struct {
	Name    string            `json:"name"`
	Labels  map[string]string `json:"labels"`
	Details json.RawMessage   `json:"details"`
}

// RequestHold is the hold the request belongs to.
type RequestHold struct {
	ID         int64  `json:"id"`
	AcquiredAt string `json:"acquired_at"`
}

// ServiceRequestOf builds what the integration service gets of a request.
func ServiceRequestOf(r store.DeploymentRequest, u hourglass.User, s hourglass.Setup, h hourglass.Hold, now time.Time) (ServiceRequest, error) {
	req, err := RequestOf(r, now)
	if err != nil {
		return ServiceRequest{}, err
	}
	out := ServiceRequest{Request: req, User: RequestUser{ID: u.ID, Username: u.Username, Email: u.Email, Name: u.Name},
		Setup: RequestSetup{Name: s.Name, Labels: s.Labels}, Hold: RequestHold{ID: h.ID, AcquiredAt: store.FormatTime(h.AcquiredAt)}}
	if out.Setup.Labels == nil {
		out.Setup.Labels = map[string]string{}
	}
	if len(s.Details) > 0 { // nil encodes as null
		out.Setup.Details = s.Details
	}
	return out, nil
}

// CancelledEvent is the deployment_request.cancelled event of a request that
// has ended with r.EndReason (section C2). Queue it after the commit of the
// change that ended the request.
func CancelledEvent(r store.DeploymentRequest, u hourglass.User, s hourglass.Setup, h hourglass.Hold, now time.Time) (hourglass.Event, error) {
	e, err := requestEvent(hourglass.EventDeploymentRequestCancelled, r, u, s, h, now)
	if err == nil {
		e.Data["reason"] = r.EndReason
	}
	return e, err
}

// DueEvent is the deployment_request.due event of a request that has just
// become due. Queue it inside the transaction that made it due (section A3).
func DueEvent(r store.DeploymentRequest, u hourglass.User, s hourglass.Setup, h hourglass.Hold, now time.Time) (hourglass.Event, error) {
	return requestEvent(hourglass.EventDeploymentRequestDue, r, u, s, h, now)
}

// requestEvent puts plain JSON values in Data, so a hook compiled into the
// server reads the same thing as one that decodes the payload.
func requestEvent(typ string, r store.DeploymentRequest, u hourglass.User, s hourglass.Setup, h hourglass.Hold, now time.Time) (hourglass.Event, error) {
	req, err := ServiceRequestOf(r, u, s, h, now)
	if err != nil {
		return hourglass.Event{}, err
	}
	raw, err := json.Marshal(req)
	if err != nil {
		return hourglass.Event{}, err
	}
	var data map[string]any
	if err := json.Unmarshal(raw, &data); err != nil {
		return hourglass.Event{}, err
	}
	return hourglass.Event{Type: typ, Time: now, User: &u, Setup: &s, Hold: &h, Data: map[string]any{"request": data}}, nil
}

func stamp(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := store.FormatTime(*t)
	return &s
}
