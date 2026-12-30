// SPDX-License-Identifier: MIT

package deployments

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/panset/hourglass/internal/deployform"
	"github.com/panset/hourglass/internal/reported"
	"github.com/panset/hourglass/internal/settings"
	"github.com/panset/hourglass/internal/store"
)

// What the integration service reads and reports
// (docs/design/deployment-requests.md, sections A5 and C3).

// OpenRequests is every open request at a time.
type OpenRequests struct {
	Time     time.Time
	Mode     settings.AutomationMode
	Requests []deployform.ServiceRequest
}

// OpenRequests reads the open requests in a fixed number of queries. While the
// mode is off and none is open it returns a *Refusal: that is how the service
// learns "off". With the mode off, requests made earlier are still listed, so
// that they can run to an end (DEP-1).
func (s *Service) OpenRequests(ctx context.Context) (OpenRequests, error) {
	st := s.d.Store
	out := OpenRequests{Time: s.d.Clock.Now(), Requests: []deployform.ServiceRequest{}}
	var err error
	if out.Mode, err = settings.LoadAutomationMode(ctx, st); err != nil {
		return out, err
	}
	open, err := st.ListOpenDeploymentRequests(ctx)
	if err != nil {
		return out, err
	}
	if out.Mode == settings.AutomationOff && len(open) == 0 {
		return out, errNotAvailable
	}
	active, err := st.ActiveHolds(ctx)
	if err != nil {
		return out, err
	}
	users, err := st.ListUsers(ctx, "")
	if err != nil {
		return out, err
	}
	setups, err := st.ListSetups(ctx, false)
	if err != nil {
		return out, err
	}
	holdOf := byID(active, func(h store.Hold) int64 { return h.ID })
	userOf := byID(users, func(u store.User) int64 { return u.ID })
	setupOf := byID(setups, func(x store.Setup) int64 { return x.ID })
	for _, r := range open {
		h, ok := holdOf[r.HoldID]
		if !ok {
			continue // the hold ended since the requests were read, and the request with it
		}
		who := partiesFrom(userOf[r.UserID], nil, setupOf[r.SetupID], h)
		sr, err := deployform.ServiceRequestOf(r, who.user, who.setup, who.hold, out.Time)
		if err != nil {
			return out, err
		}
		out.Requests = append(out.Requests, sr)
	}
	return out, nil
}

func byID[T any](list []T, id func(T) int64) map[int64]T {
	out := make(map[int64]T, len(list))
	for _, v := range list {
		out[id(v)] = v
	}
	return out
}

// RequireReportable returns a *Refusal while the mode is off and no request is
// open: there is nothing to report on.
func (s *Service) RequireReportable(ctx context.Context) error {
	mode, err := settings.LoadAutomationMode(ctx, s.d.Store)
	if err != nil || mode != settings.AutomationOff {
		return err
	}
	open, err := s.d.Store.HasOpenDeploymentRequest(ctx)
	if err == nil && !open {
		err = errNotAvailable
	}
	return err
}

// StatusReport is what the integration service says of a request.
type StatusReport struct {
	Phase      string     // in_progress, succeeded or failed
	Message    string     // for a person; empty for none
	ObservedAt *time.Time // nil means now
	// Resolved is a value per field key. Nil keeps the values reported earlier.
	Resolved map[string]string
}

// Report records a status report of a service account and returns the request.
// A refusal is a *Refusal that tells apart a request that does not exist, is
// not due yet, or has ended, and a report older than the last. The report
// changes the request only, never its hold (DEP-14, DEP-17).
func (s *Service) Report(ctx context.Context, account string, id int64, rep StatusReport) (store.DeploymentRequest, error) {
	var out store.DeploymentRequest
	switch rep.Phase {
	case store.DeploymentInProgress, store.DeploymentSucceeded, store.DeploymentFailed:
	default:
		return out, invalid("phase", "phase must be in_progress, succeeded or failed")
	}
	rep.Message = strings.TrimSpace(rep.Message)
	if utf8.RuneCountInString(rep.Message) > MaxMessage {
		return out, invalid("message", "message must be at most %d characters", MaxMessage)
	}
	err := s.d.Store.Tx(ctx, func(tx *store.Tx) error {
		now := s.d.Clock.Now().UTC().Truncate(time.Millisecond) // the store keeps milliseconds
		observed := now
		if rep.ObservedAt != nil {
			observed = rep.ObservedAt.UTC().Truncate(time.Millisecond)
		}
		if observed.After(now.Add(reported.MaxClockSkew)) {
			return invalid("observed_at", "observed_at is more than 2 minutes in the future")
		}
		req, err := tx.GetDeploymentRequest(ctx, id)
		switch {
		case errors.Is(err, store.ErrNotFound):
			return refuse(CodeNotFound, "Request not found.")
		case err != nil:
			return err
		case !req.Open():
			return refuse(CodeRequestEnded, "This request has already ended.")
		case req.Phase == store.DeploymentScheduled:
			return refuse(CodeConflict, "This request is not due yet.")
		case req.StatusObservedAt != nil && observed.Before(*req.StatusObservedAt):
			return refuse(CodeStaleReport, "observed_at %s is older than the last report's %s",
				store.FormatTime(observed), store.FormatTime(*req.StatusObservedAt))
		}
		st := store.DeploymentStatus{Phase: rep.Phase, Message: rep.Message, ObservedAt: observed, ReceivedAt: now, Service: account}
		if rep.Resolved != nil {
			if err := checkResolved(req, rep.Resolved); err != nil {
				return err
			}
			doc, err := json.Marshal(rep.Resolved)
			if err != nil {
				return err
			}
			st.ResolvedJSON = string(doc)
		}
		out, err = tx.SetDeploymentStatus(ctx, id, st)
		return err
	})
	if err != nil {
		return store.DeploymentRequest{}, err
	}
	s.d.Logger.Info("deployment status", "request_id", id, "phase", out.Phase, "service_account", account)
	return out, nil
}

// checkResolved accepts values for the non-secret fields the request was
// submitted with. A refusal repeats no value, and no key the form lacks.
func checkResolved(req store.DeploymentRequest, resolved map[string]string) error {
	form, err := deployform.LoadSnapshot(req.FormatVersion, req.FormJSON)
	if err != nil {
		return err
	}
	known := 0
	for _, fd := range form.Fields {
		v, ok := resolved[fd.Key]
		switch {
		case !ok:
			continue
		case fd.Type == deployform.TypeSecret:
			return invalid("resolved."+fd.Key, "%s is a secret and has no resolved value", fd.Key)
		case utf8.RuneCountInString(v) > MaxMessage:
			return invalid("resolved."+fd.Key, "a resolved value must be at most %d characters", MaxMessage)
		}
		known++
	}
	if known != len(resolved) {
		return invalid("resolved", "resolved names a field this request does not have")
	}
	return nil
}
