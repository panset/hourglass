// SPDX-License-Identifier: MIT

// Package holds implements acquiring, transferring and releasing a setup (HOLD-1, HOLD-2,
// HOLD-3, HOLD-5, MET-6), independent of HTTP. Metering start and deployment
// are the collector's job; this package owns the user-driven transitions
// and their events.
package holds

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/panset/hourglass/internal/deployform"
	"github.com/panset/hourglass/internal/events"
	"github.com/panset/hourglass/internal/settings"
	"github.com/panset/hourglass/internal/store"
	"github.com/panset/hourglass/pkg/hourglass"
)

// Error codes. They equal the codes of api/openapi.yaml (ErrorCode).
const (
	CodeForbidden          = "forbidden"
	CodeNotFound           = "not_found"
	CodeValidation         = "validation"
	CodeSetupDisabled      = "setup_disabled"
	CodeSetupHeld          = "setup_held"
	CodeInsufficientTokens = "insufficient_tokens"
	CodeHoldLimit          = "hold_limit"
	CodeHookVeto           = "hook_veto"
	CodeConflict           = "conflict" // releasing a hold that is already released
)

// AuditForceRelease is the audit_log action written by a forced release.
const AuditForceRelease = "hold.force_release"

// AuditServiceRelease is the audit_log action written when a service account
// releases a hold (HOLD-8).
const AuditServiceRelease = "hold.service_release"

// MaxServiceReleaseReason is the longest service-release reason, in characters
// after trimming.
const MaxServiceReleaseReason = 500

// Error is a refusal with a stable code. Message is safe to show the user.
type Error struct {
	Code    string
	Message string
}

// Error returns the message.
func (e *Error) Error() string { return e.Message }

// CodeOf returns the code of a *Error in err's chain, or "" for any other error.
func CodeOf(err error) string {
	var e *Error
	if errors.As(err, &e) {
		return e.Code
	}
	return ""
}

func refuse(code, msg string) error { return &Error{Code: code, Message: msg} }

// PollView is the latest successful poll, supplied by the collector.
type PollView interface {
	// OK reports whether a successful poll exists.
	OK() bool
	// Reported reports whether the provider reported the resource in it.
	Reported(resourceName string) bool
}

// Dispatcher delivers events. *events.Dispatcher satisfies it.
type Dispatcher interface {
	Veto(ctx context.Context, e hourglass.Event) error
	Emit(e hourglass.Event)
}

// Clock is the injected time source.
type Clock interface{ Now() time.Time }

// Deps are the collaborators of a Service.
type Deps struct {
	Store *store.Store
	// Events may be nil: nothing is vetoed or delivered.
	Events Dispatcher
	// Poll returns the latest successful poll view, or nil when there is none
	// yet. It may be nil.
	Poll func() PollView
	// ProviderConfigured reports whether a resource provider is configured.
	ProviderConfigured bool
	Clock              Clock
	// Logger defaults to slog.Default().
	Logger *slog.Logger
}

// Service acquires, transfers and releases holds.
type Service struct {
	d   Deps
	log *slog.Logger
}

// NewService returns a Service.
func NewService(d Deps) *Service {
	l := d.Logger
	if l == nil {
		l = slog.Default()
	}
	return &Service{d: d, log: l}
}

// Hold is a hold as returned by this package.
type Hold = store.Hold

// ReleaseOpts qualify a release.
type ReleaseOpts struct {
	// Force releases regardless of the provider; admin only, Reason required.
	Force  bool
	Reason string
}

func hgUser(u store.User, roles []string) *hourglass.User {
	return &hourglass.User{ID: u.ID, Username: u.Username, Email: u.Email, Name: u.Name, Roles: roles}
}

func hgSetup(s store.Setup) *hourglass.Setup {
	labels := make(map[string]string, len(s.Labels))
	for k, v := range s.Labels {
		labels[k] = v
	}
	var details json.RawMessage
	if s.DetailsJSON != "" {
		details = json.RawMessage(s.DetailsJSON)
	}
	return &hourglass.Setup{Name: s.Name, Labels: labels, Details: details}
}

func hgHold(h store.Hold, setupName string) *hourglass.Hold {
	return &hourglass.Hold{ID: h.ID, SetupName: setupName, UserID: h.UserID, AcquiredAt: h.AcquiredAt,
		MeteringStartedAt: h.MeteringStartedAt, DeployedAt: h.DeployedAt,
		ReleaseRequestedAt: h.ReleaseRequestedAt, ReleasedAt: h.ReleasedAt}
}

func hasRole(roles []string, r string) bool {
	for _, x := range roles {
		if x == r {
			return true
		}
	}
	return false
}

func (s *Service) emit(e hourglass.Event) {
	if s.d.Events != nil {
		s.d.Events.Emit(e)
	}
}

func (s *Service) emitAll(evs []hourglass.Event) {
	for _, e := range evs {
		s.emit(e)
	}
}

// endRequests ends the open deployment request of h, a hold that has just
// changed for reason inside tx, and returns the events that tell the
// integration service. Queue them after the commit, before any hold.released
// of the same change: a queued event cannot be taken back (section A7 of
// docs/design/deployment-requests.md). A hold with no open request gives none.
func (s *Service) endRequests(ctx context.Context, tx *store.Tx, h Hold, reason string, now time.Time) ([]hourglass.Event, error) {
	ended, err := tx.CancelOpenDeploymentRequestsForHold(ctx, h.ID, reason, now)
	if err != nil || len(ended) == 0 {
		return nil, err
	}
	u, err := tx.GetUser(ctx, h.UserID)
	if err != nil {
		return nil, err
	}
	roles, err := tx.GetUserRoles(ctx, h.UserID)
	if err != nil {
		return nil, err
	}
	setup, err := tx.GetSetup(ctx, h.SetupID)
	if err != nil {
		return nil, err
	}
	var evs []hourglass.Event
	for _, r := range ended {
		e, err := deployform.CancelledEvent(r, *hgUser(u, roles), *hgSetup(setup), *hgHold(h, setup.Name), now)
		if err != nil { // must not hold up the change; the service drops what the read no longer lists
			s.log.Error("a deployment event could not be built", "request_id", r.ID, "err", err)
			continue
		}
		evs = append(evs, e)
	}
	return evs, nil
}

// Acquire claims a setup for a user (HOLD-1). The checks run in a fixed
// order and the first failure is returned as a *Error. Nothing is charged
// (lifecycle step 1).
//
// The hold.acquiring event carries a Hold with ID 0 and AcquiredAt set to
// the time the hold will get, because the hold does not exist yet.
func (s *Service) Acquire(ctx context.Context, userID, setupID int64) (Hold, error) {
	st := s.d.Store
	u, err := st.GetUser(ctx, userID)
	if errors.Is(err, store.ErrNotFound) {
		return Hold{}, refuse(CodeForbidden, "You are not allowed to acquire setups.")
	}
	if err != nil {
		return Hold{}, err
	}
	roles, err := st.GetUserRoles(ctx, userID)
	if err != nil {
		return Hold{}, err
	}
	if len(roles) == 0 || u.AuthSource == store.AuthLocal {
		return Hold{}, refuse(CodeForbidden, "You are not allowed to acquire setups.")
	}
	if AcquireRoleBlock(roles) != "" { // MGR-1: a manager-only user cannot acquire
		return Hold{}, refuse(CodeForbidden, "Your roles do not include acquiring setups.")
	}

	setup, err := st.GetSetup(ctx, setupID)
	if errors.Is(err, store.ErrNotFound) {
		return Hold{}, refuse(CodeNotFound, "Setup not found.")
	}
	if err != nil {
		return Hold{}, err
	}
	if !setup.Enabled {
		return Hold{}, refuse(CodeSetupDisabled, "This setup is disabled.")
	}
	if _, err := st.ActiveHoldForSetup(ctx, setupID); err == nil {
		return Hold{}, refuse(CodeSetupHeld, "This setup is already held.")
	} else if !errors.Is(err, store.ErrNotFound) {
		return Hold{}, err
	}

	maxHolds, err := checkCapacity(ctx, st, u)
	if err != nil {
		return Hold{}, err
	}
	now := s.d.Clock.Now()
	hu, hs := hgUser(u, roles), hgSetup(setup)
	if err := s.vetoAcquire(ctx, hu, hs, now); err != nil {
		return Hold{}, err
	}

	// The hook ran outside any transaction; re-check the limit with the
	// write lock held. The partial unique index decides a race for the setup.
	var h Hold
	err = st.Tx(ctx, func(tx *store.Tx) error {
		n, err := tx.CountActiveHolds(ctx, userID)
		if err != nil {
			return err
		}
		if n >= maxHolds {
			return limitErr(maxHolds)
		}
		h, err = tx.CreateHold(ctx, setupID, userID, now)
		return err
	})
	if errors.Is(err, store.ErrSetupHeld) {
		return Hold{}, refuse(CodeSetupHeld, "This setup is already held.")
	}
	if err != nil {
		return Hold{}, err
	}
	s.emit(hourglass.Event{Type: hourglass.EventHoldAcquired, Time: now, User: hu, Setup: hs, Hold: hgHold(h, setup.Name)})
	return h, nil
}

func checkCapacity(ctx context.Context, st interface {
	settings.Reader
	CountActiveHolds(context.Context, int64) (int, error)
}, u store.User) (int, error) {
	cfg, err := settings.Load(ctx, st)
	if err != nil {
		return 0, err
	}
	n, err := st.CountActiveHolds(ctx, u.ID)
	if err != nil {
		return 0, err
	}
	switch AcquireBlock(false, cfg.Enforcement, u.BalanceMT, n, cfg.MaxHoldsPerUser) { // MET-6: shadow mode never blocks
	case CodeInsufficientTokens:
		return 0, refuse(CodeInsufficientTokens, "Your token balance is zero or below.")
	case CodeHoldLimit:
		return 0, limitErr(cfg.MaxHoldsPerUser)
	}

	return cfg.MaxHoldsPerUser, nil
}

func (s *Service) vetoAcquire(ctx context.Context, hu *hourglass.User, hs *hourglass.Setup, now time.Time) error {
	if s.d.Events != nil {
		err := s.d.Events.Veto(ctx, hourglass.Event{Type: hourglass.EventHoldAcquiring, Time: now, User: hu, Setup: hs,
			Hold: &hourglass.Hold{SetupName: hs.Name, UserID: hu.ID, AcquiredAt: now}})
		if err != nil {
			var ve *events.VetoError
			if errors.As(err, &ve) {
				return refuse(CodeHookVeto, ve.Error())
			}
			return err
		}
	}

	return nil
}

// BlockLocalAdmin is the AcquireBlock reason of the local admin account, which
// is an operator account and cannot hold setups (LED-1).
const BlockLocalAdmin = "local_admin"

// BlockNoAcquireRole is the AcquireRoleBlock reason of a user whose roles
// do not include acquiring setups: they hold neither developer nor admin
// (a manager-only user, MGR-1).
const BlockNoAcquireRole = "no_acquire_role"

// AcquireRoleBlock is the role rule of acquiring: "" when the role set
// includes developer or admin (store.IsAcquirer), else BlockNoAcquireRole.
// Acquire applies it after loading the user, and GET /api/v1/me applies it
// before AcquireBlock, so the two cannot disagree. A user with no role at all
// is refused earlier, as before.
func AcquireRoleBlock(roles []string) string {
	if store.IsAcquirer(roles) {
		return ""
	}
	return BlockNoAcquireRole
}

// AcquireBlock is the rule that decides whether a user may acquire a setup,
// apart from the setup itself: "" when allowed, else BlockLocalAdmin,
// CodeInsufficientTokens (enforcement on and balance zero or below, MET-6) or
// CodeHoldLimit. The checks run in that order. Acquire uses it, and so does
// GET /api/v1/me, so the two cannot disagree.
func AcquireBlock(localAdmin, enforcement bool, balanceMT int64, activeHolds, maxHolds int) string {
	switch {
	case localAdmin:
		return BlockLocalAdmin
	case enforcement && balanceMT <= 0:
		return CodeInsufficientTokens
	case activeHolds >= maxHolds:
		return CodeHoldLimit
	}
	return ""
}

func limitErr(max int) error {
	return refuse(CodeHoldLimit, fmt.Sprintf("You already hold the maximum of %d setups.", max))
}

// Pending reports whether h is a pending release: the user asked to release
// while the setup was still deployed and the collector has not completed it.
func Pending(h Hold) bool { return h.ReleasedAt == nil && h.ReleaseRequestedAt != nil }

// Release ends a hold (HOLD-2, HOLD-6). The owner may release their own hold;
// an admin may do the same and may force-release any hold with a reason.
// A forced release is audited in the same transaction.
//
// When release_requires_teardown is on and the latest successful poll still
// reports the setup, the hold is not released: release_requested_at is set
// once, hold.releasing fires once, and the returned hold is still active
// (Pending reports true). The collector completes it (HOLD-7). A repeat
// request on a pending hold changes nothing and fires nothing. A forced
// release completes a pending one at once.
func (s *Service) Release(ctx context.Context, actorID, holdID int64, opts ReleaseOpts) (Hold, error) {
	st := s.d.Store
	_, err := st.GetUser(ctx, actorID)
	if errors.Is(err, store.ErrNotFound) {
		return Hold{}, refuse(CodeForbidden, "You are not allowed to release this hold.")
	}
	if err != nil {
		return Hold{}, err
	}
	aroles, err := st.GetUserRoles(ctx, actorID)
	if err != nil {
		return Hold{}, err
	}
	isAdmin := hasRole(aroles, store.RoleAdmin)
	if len(aroles) == 0 {
		return Hold{}, refuse(CodeForbidden, "You are not allowed to release this hold.")
	}

	h, err := st.GetHold(ctx, holdID)
	if errors.Is(err, store.ErrNotFound) {
		return Hold{}, refuse(CodeNotFound, "Hold not found.")
	}
	if err != nil {
		return Hold{}, err
	}
	owner := h.UserID == actorID
	if (!owner && !(isAdmin && opts.Force)) || (opts.Force && !isAdmin) {
		return Hold{}, refuse(CodeForbidden, "You are not allowed to release this hold.")
	}
	if h.ReleasedAt != nil { // after the permission check, so a stranger learns nothing about the hold
		return Hold{}, refuse(CodeConflict, "This hold is already released.")
	}
	reason := strings.TrimSpace(opts.Reason)
	if opts.Force && reason == "" {
		return Hold{}, refuse(CodeValidation, "A reason is required to force-release a hold.")
	}

	setup, err := st.GetSetup(ctx, h.SetupID)
	if err != nil {
		return Hold{}, err
	}
	if !opts.Force {
		if h.ReleaseRequestedAt != nil {
			return h, nil // already pending: the same answer, no second event
		}
		cfg, err := settings.Load(ctx, st)
		if err != nil {
			return Hold{}, err
		}
		if cfg.ReleaseRequiresTeardown && s.d.ProviderConfigured && s.d.Poll != nil {
			if pv := s.d.Poll(); pv != nil && pv.OK() {
				// D40: the provider reports a setup under its exact name.
				if pv.Reported(setup.Name) {
					return s.requestRelease(ctx, h, setup)
				}
			}
		}
	}

	now := s.d.Clock.Now()
	var out Hold
	var ended []hourglass.Event
	err = st.Tx(ctx, func(tx *store.Tx) error {
		if err := tx.ReleaseHold(ctx, holdID, &actorID, opts.Reason, now); err != nil {
			return err
		}
		if opts.Force {
			// Times in the audit row are in the API's one timestamp format (RFC 3339 UTC, milliseconds, Z).
			stamp := func(t *time.Time) any {
				if t == nil {
					return nil
				}
				return store.FormatTime(*t)
			}
			before, _ := json.Marshal(map[string]any{"hold_id": holdID, "setup": setup.Name, "user_id": h.UserID,
				"acquired_at": store.FormatTime(h.AcquiredAt), "metering_started_at": stamp(h.MeteringStartedAt),
				"deployed_at": stamp(h.DeployedAt), "released_at": nil})
			after, _ := json.Marshal(map[string]any{"hold_id": holdID, "setup": setup.Name, "user_id": h.UserID, "reason": reason})
			if _, err := tx.AppendAudit(ctx, store.AuditEntry{ActorID: &actorID, Action: AuditForceRelease,
				Target: fmt.Sprintf("hold:%d", holdID), BeforeJSON: string(before), AfterJSON: string(after)}, now); err != nil {
				return err
			}
		}
		if out, err = tx.GetHold(ctx, holdID); err != nil {
			return err
		}
		ended, err = s.endRequests(ctx, tx, out, store.DeploymentEndHoldReleased, now)
		return err
	})
	if errors.Is(err, store.ErrConflict) || errors.Is(err, store.ErrNotFound) {
		return Hold{}, refuse(CodeConflict, "This hold is already released.") // released concurrently
	}
	if err != nil {
		return Hold{}, err
	}
	s.emitAll(ended)

	owneru, err := st.GetUser(ctx, h.UserID)
	if err != nil {
		s.log.Warn("holds: load hold owner for event", "hold", holdID, "err", err)
		return out, nil
	}
	oroles, _ := st.GetUserRoles(ctx, h.UserID)
	s.emit(hourglass.Event{Type: hourglass.EventHoldReleased, Time: now, User: hgUser(owneru, oroles), Setup: hgSetup(setup),
		Hold: hgHold(out, setup.Name), Data: map[string]any{"forced": opts.Force, "reason": opts.Reason}})
	return out, nil
}

// requestRelease marks h as releasing and fires hold.releasing (HOLD-6). The
// marker is written once: a request that finds it already set (a race with
// another request) fires nothing. A hold released meanwhile is a conflict.
//
// The event is queued inside the transaction, after the marker is written and
// before the commit. Write transactions are serialized, and every
// hold.released is queued only after its own commit, so a release that races
// with this request cannot queue hold.released before hold.releasing (EXT-6).
// Emit only appends to a queue and never blocks. If the commit then fails, the
// request returns the error and one hold.releasing has been queued that the
// state does not show; a retry fires it again.
func (s *Service) requestRelease(ctx context.Context, h Hold, setup store.Setup) (Hold, error) {
	now := s.d.Clock.Now()
	owner, ownerErr := s.d.Store.GetUser(ctx, h.UserID)
	var roles []string
	if ownerErr == nil {
		roles, _ = s.d.Store.GetUserRoles(ctx, h.UserID)
	} else {
		s.log.Warn("holds: load hold owner for event", "hold", h.ID, "err", ownerErr)
	}
	var out Hold
	var ended []hourglass.Event
	err := s.d.Store.Tx(ctx, func(tx *store.Tx) error {
		cur, err := tx.GetHold(ctx, h.ID)
		if err != nil {
			return err
		}
		if cur.ReleasedAt != nil {
			return store.ErrConflict
		}
		first, err := tx.SetReleaseRequested(ctx, h.ID, now)
		if err != nil {
			return err
		}
		out, err = tx.GetHold(ctx, h.ID)
		if err != nil {
			return err
		}
		// A deployment request that has not started ends here; one in progress
		// runs on, because the hold is still the holder's (DEP-20).
		if ended, err = s.endRequests(ctx, tx, out, store.DeploymentEndHoldReleasing, now); err != nil {
			return err
		}
		if first && ownerErr == nil {
			s.emit(hourglass.Event{Type: hourglass.EventHoldReleasing, Time: now, User: hgUser(owner, roles), Setup: hgSetup(setup),
				Hold: hgHold(out, setup.Name), Data: map[string]any{}})
		}
		return nil
	})
	if errors.Is(err, store.ErrConflict) || errors.Is(err, store.ErrNotFound) {
		return Hold{}, refuse(CodeConflict, "This hold is already released.")
	}
	if err != nil {
		return Hold{}, err
	}
	s.emitAll(ended)
	return out, nil
}

// ReleaseByService releases any active hold on behalf of a service account
// (HOLD-8). The reason is required, 1 to 500 characters after trimming. The
// teardown check is skipped and a pending release is completed. released_by
// stays null; the account name is recorded on the hold and as the actor of the
// hold.service_release audit entry, written in the same transaction.
func (s *Service) ReleaseByService(ctx context.Context, account string, holdID int64, reason string) (Hold, error) {
	st := s.d.Store
	reason = strings.TrimSpace(reason)
	if n := utf8.RuneCountInString(reason); n < 1 || n > MaxServiceReleaseReason {
		return Hold{}, refuse(CodeValidation, fmt.Sprintf("reason is required, 1 to %d characters", MaxServiceReleaseReason))
	}
	h, err := st.GetHold(ctx, holdID)
	if errors.Is(err, store.ErrNotFound) {
		return Hold{}, refuse(CodeNotFound, "Hold not found.")
	}
	if err != nil {
		return Hold{}, err
	}
	if h.ReleasedAt != nil {
		return Hold{}, refuse(CodeConflict, "This hold is already released.")
	}
	setup, err := st.GetSetup(ctx, h.SetupID)
	if err != nil {
		return Hold{}, err
	}
	now := s.d.Clock.Now()
	var out Hold
	var ended []hourglass.Event
	err = st.Tx(ctx, func(tx *store.Tx) error {
		if err := tx.ReleaseHoldByService(ctx, holdID, account, reason, now); err != nil {
			return err
		}
		before, _ := json.Marshal(map[string]any{"hold_id": holdID, "setup": setup.Name, "user_id": h.UserID,
			"acquired_at": store.FormatTime(h.AcquiredAt), "release_requested": h.ReleaseRequestedAt != nil, "released_at": nil})
		after, _ := json.Marshal(map[string]any{"hold_id": holdID, "setup": setup.Name, "user_id": h.UserID, "reason": reason})
		if _, err := tx.AppendAudit(ctx, store.AuditEntry{ActorService: account, Action: AuditServiceRelease,
			Target: fmt.Sprintf("hold:%d", holdID), BeforeJSON: string(before), AfterJSON: string(after)}, now); err != nil {
			return err
		}
		if out, err = tx.GetHold(ctx, holdID); err != nil {
			return err
		}
		ended, err = s.endRequests(ctx, tx, out, store.DeploymentEndHoldReleased, now)
		return err
	})
	if errors.Is(err, store.ErrConflict) || errors.Is(err, store.ErrNotFound) {
		return Hold{}, refuse(CodeConflict, "This hold is already released.") // released concurrently
	}
	if err != nil {
		return Hold{}, err
	}
	s.emitAll(ended)
	owner, err := st.GetUser(ctx, h.UserID)
	if err != nil {
		s.log.Warn("holds: load hold owner for event", "hold", holdID, "err", err)
		return out, nil
	}
	roles, _ := st.GetUserRoles(ctx, h.UserID)
	s.emit(hourglass.Event{Type: hourglass.EventHoldReleased, Time: now, User: hgUser(owner, roles), Setup: hgSetup(setup),
		Hold: hgHold(out, setup.Name), Data: map[string]any{"forced": false, "reason": reason, "service_account": account}})
	return out, nil
}
