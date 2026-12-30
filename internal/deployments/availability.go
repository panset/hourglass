// SPDX-License-Identifier: MIT

package deployments

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/panset/hourglass/internal/auth"
	"github.com/panset/hourglass/internal/deployform"
	"github.com/panset/hourglass/internal/holds"
	"github.com/panset/hourglass/internal/settings"
	"github.com/panset/hourglass/internal/store"
)

// The setting, who may use the feature, and what is still missing
// (docs/design/deployment-requests.md, section D1; DEP-1, DEP-27, DEP-29).

// The scopes the integration service needs to read requests and report on them.
const (
	ScopeRequestsRead  = auth.ScopeDeploymentRequestsRead
	ScopeRequestsWrite = auth.ScopeDeploymentRequestsWrite
)

// LatestCalls is how many calls the status lists.
const LatestCalls = 20

// Reader is what the rules read. *store.Store and *store.Tx both satisfy it,
// so a rule can be checked again inside a transaction.
type Reader interface {
	settings.Reader
	GetDeploymentForm(ctx context.Context) (store.DeploymentForm, error)
	GetUser(ctx context.Context, id int64) (store.User, error)
	GetUserRoles(ctx context.Context, id int64) ([]string, error)
	IsDeploymentTester(ctx context.Context, userID int64) (bool, error)
}

// missing returns what must be in place before anyone can use the feature, or
// nil when a form is saved and a receiver is configured.
func (s *Service) missing(ctx context.Context, r Reader) (*NotReadyError, error) {
	_, err := r.GetDeploymentForm(ctx)
	noForm := errors.Is(err, store.ErrNotFound)
	if err != nil && !noForm {
		return nil, err
	}
	if !noForm && s.d.Receiver != nil {
		return nil, nil
	}
	return &NotReadyError{NoReceiver: s.d.Receiver == nil, NoForm: noForm}, nil
}

// Available reports whether the user may use automated deployment now: a
// receiver is configured, a form is saved, the user can hold a setup, and the
// mode is on, or testing with the user among the testers.
func (s *Service) Available(ctx context.Context, r Reader, userID int64) (bool, error) {
	mode, err := settings.LoadAutomationMode(ctx, r)
	if err != nil || mode == settings.AutomationOff {
		return false, err
	}
	if missing, err := s.missing(ctx, r); err != nil || missing != nil {
		return false, err
	}
	u, err := r.GetUser(ctx, userID)
	if err != nil {
		return false, err
	}
	if can, err := canHold(ctx, r, u); err != nil || !can {
		return false, err
	}
	if mode == settings.AutomationOn {
		return true, nil
	}
	return r.IsDeploymentTester(ctx, userID)
}

// canHold reports whether u is an active SSO user with a role that can acquire.
func canHold(ctx context.Context, r Reader, u store.User) (bool, error) {
	if auth.IsLocalAdmin(u) || u.Status != store.StatusActive {
		return false, nil
	}
	roles, err := r.GetUserRoles(ctx, u.ID)
	return err == nil && holds.AcquireRoleBlock(roles) == "", err
}

// SetMode changes the mode and returns the one before. Leaving off returns a
// *NotReadyError while the form or the receiver is missing; a change between
// testing and on, and back to off, needs neither. The caller has checked that
// next is valid, and writes the audit row in the same transaction.
func (s *Service) SetMode(ctx context.Context, tx *store.Tx, next settings.AutomationMode, actorID int64, now time.Time) (settings.AutomationMode, error) {
	old, err := settings.LoadAutomationMode(ctx, tx)
	if err != nil {
		return "", err
	}
	if old == settings.AutomationOff && next != settings.AutomationOff {
		missing, err := s.missing(ctx, tx)
		if err != nil {
			return "", err
		}
		if missing != nil {
			return "", missing
		}
	}
	_, err = settings.SaveAutomationMode(ctx, tx, old, next, actorID, now)
	return old, err
}

// TesterError is a person who cannot be made a tester. Message is written for
// the admin.
type TesterError struct {
	Message string
	Already bool // the person is a tester
}

func (e *TesterError) Error() string { return e.Message }

// AddTester names the person with this sign-in email a tester, or returns a
// *TesterError that says why not. The caller writes the audit row in the same
// transaction.
func (s *Service) AddTester(ctx context.Context, tx *store.Tx, email string, actorID int64, now time.Time) (store.User, error) {
	u, err := findByEmail(ctx, tx, strings.TrimSpace(email))
	if err != nil {
		return u, err
	}
	if auth.IsLocalAdmin(u) {
		return u, &TesterError{Message: "The built-in administrator cannot hold a setup. Use Send a test request instead."}
	}
	already, err := tx.IsDeploymentTester(ctx, u.ID)
	if err != nil {
		return u, err
	}
	if already {
		return u, &TesterError{Message: auth.DisplayName(u) + " is already a tester.", Already: true}
	}
	can, err := canHold(ctx, tx, u)
	if err != nil {
		return u, err
	}
	if !can {
		return u, &TesterError{Message: auth.DisplayName(u) + " cannot acquire setups, so there is nothing for them to test."}
	}
	return u, tx.AddDeploymentTester(ctx, u.ID, &actorID, now)
}

// findByEmail returns the person who signs in with email, an active one before
// any other. An email that two active people share is refused, as it is for the
// transfer of a hold. The local admin has no email and is found by username.
func findByEmail(ctx context.Context, tx *store.Tx, email string) (store.User, error) {
	if email == "" {
		return store.User{}, &TesterError{Message: "Enter a sign-in email."}
	}
	users, err := tx.ListUsers(ctx, "")
	if err != nil {
		return store.User{}, err
	}
	var active, other []store.User
	for _, u := range users {
		name := u.Email
		if auth.IsLocalAdmin(u) {
			name = u.Username
		}
		switch {
		case !strings.EqualFold(strings.TrimSpace(name), email):
		case u.Status == store.StatusActive && !auth.IsLocalAdmin(u):
			active = append(active, u)
		default:
			other = append(other, u)
		}
	}
	switch {
	case len(active) > 1:
		return store.User{}, &TesterError{Message: "More than one person signs in with this email."}
	case len(active) == 1:
		return active[0], nil
	case len(other) > 0:
		return other[0], nil
	}
	return store.User{}, &TesterError{Message: "Nobody with this email has signed in yet."}
}

// Status is what the admin sees of the setup (DEP-29).
type Status struct {
	Mode            settings.AutomationMode
	Form            *store.DeploymentForm // nil when none is saved
	FormFields      int
	Receiver        string // the hook's name; empty when none is configured
	ServiceAccounts []store.ServiceAccount
	LastTest        *store.DeploymentCall // nil when none was sent
	Testers         []store.DeploymentTester
	Completed       int // requests made while testing that succeeded
	Failed          int
	Calls           []store.DeploymentCall // the latest, newest first
}

// Status reads the status. It answers in every mode.
func (s *Service) Status(ctx context.Context) (Status, error) {
	var out Status
	st := s.d.Store
	var err error
	if out.Mode, err = settings.LoadAutomationMode(ctx, st); err != nil {
		return out, err
	}
	form, err := st.GetDeploymentForm(ctx)
	switch {
	case err == nil:
		def, err := deployform.LoadForm(form.FormatVersion, form.DefinitionJSON)
		if err != nil {
			return out, err
		}
		out.Form, out.FormFields = &form, len(def.Fields)
	case !errors.Is(err, store.ErrNotFound):
		return out, err
	}
	out.Receiver, _ = s.ReceiverName()
	accounts, err := st.ListServiceAccounts(ctx)
	if err != nil {
		return out, err
	}
	for _, a := range accounts {
		if a.Enabled && slices.Contains(a.Scopes, ScopeRequestsRead) && slices.Contains(a.Scopes, ScopeRequestsWrite) {
			out.ServiceAccounts = append(out.ServiceAccounts, a.ServiceAccount)
		}
	}
	last, err := st.LastDeploymentTestCall(ctx)
	switch {
	case err == nil:
		out.LastTest = &last
	case !errors.Is(err, store.ErrNotFound):
		return out, err
	}
	if out.Testers, err = st.ListDeploymentTesters(ctx); err != nil {
		return out, err
	}
	if out.Completed, out.Failed, err = st.CountTesterDeploymentRequests(ctx); err != nil {
		return out, err
	}
	out.Calls, err = st.ListDeploymentCalls(ctx, LatestCalls)
	return out, err
}

// warnWithoutReceiver logs, at the start, that the mode is not off and no hook
// receives deployment requests: the feature is unavailable to everyone.
func (s *Service) warnWithoutReceiver() {
	if s.d.Receiver != nil || s.d.Store == nil {
		return
	}
	ctx, cancel := context.WithTimeout(s.ctx, logTimeout)
	defer cancel()
	mode, err := settings.LoadAutomationMode(ctx, s.d.Store)
	if err != nil {
		s.d.Logger.Error("the automated deployment setting could not be read", "err", err)
	} else if mode != settings.AutomationOff {
		s.d.Logger.Warn("automated deployment is unavailable to everyone: no hook in the config file receives deployment requests", "mode", string(mode))
	}
}
