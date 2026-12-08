// SPDX-License-Identifier: MIT

package ledger

import (
	"errors"
	"fmt"
	"time"

	"github.com/panset/hourglass/internal/settings"
)

// Team tokens (manager roles, MGR-4 to MGR-8, MGR-11): the pure rules. A
// manager's team tokens live in their own append-only ledger; an Assign or a
// Take back is one transfer with one row on each side.

// TeamEntryType is the kind of a team token ledger row.
type TeamEntryType string

const (
	// TeamMonthly is the start-of-month refill, or a first amount credited
	// at once.
	TeamMonthly TeamEntryType = "monthly"
	// TeamGrant is an admin's addition or correction (T5), signed.
	TeamGrant TeamEntryType = "grant"
	// TeamAssignment is a transfer out (negative) or in (positive).
	TeamAssignment TeamEntryType = "assignment"
	// TeamTakeback is tokens taken back: positive for the taker, negative for
	// the sub-manager they came from.
	TeamTakeback TeamEntryType = "takeback"
	// TeamExpiry is what was left at month end (written in the closing
	// period) or when the manager role was removed (written in the current
	// period).
	TeamExpiry TeamEntryType = "expiry"
)

// Valid reports whether t is one of the team token ledger types.
func (t TeamEntryType) Valid() bool {
	switch t {
	case TeamMonthly, TeamGrant, TeamAssignment, TeamTakeback, TeamExpiry:
		return true
	}
	return false
}

// TeamEntry is one team token ledger row. Amounts are signed milli-tokens.
type TeamEntry struct {
	ManagerID  int64
	Period     string
	Type       TeamEntryType
	AmountMT   int64
	TransferID *int64
	ActorID    *int64
	Reason     string
	CreatedAt  time.Time
}

// Kind says which tokens a transfer moves: the member's own tokens or a
// sub-manager's team tokens.
type Kind string

const (
	KindOwn  Kind = "own"
	KindTeam Kind = "team"
)

// Valid reports whether k is own or team.
func (k Kind) Valid() bool { return k == KindOwn || k == KindTeam }

// Mode is the take-back setting (B1-B3).
type Mode = settings.TakeBackMode

const (
	ModeAssignedOnly = settings.TakeBackAssignedOnly
	ModeAnythingLeft = settings.TakeBackAnythingLeft
)

// Reason codes for a take-back whose maximum is 0 (section 5.1).
const (
	ReasonNoBalance            = "no_balance"
	ReasonNeverAssigned        = "never_assigned"
	ReasonAlreadyTakenBack     = "already_taken_back"
	ReasonAssignedSpent        = "assigned_spent"
	ReasonTeamTokensNotFromYou = "team_tokens_not_from_you"
)

// MaxReasonLen is the longest transfer reason, in characters after trimming.
const MaxReasonLen = 500

// RoleRemovedReason is the reason of the expiry written when the manager role
// is removed (T6).
const RoleRemovedReason = "manager role removed"

// Errors of the team methods. The typed ones carry the figures the API puts
// in error.details.
var (
	// ErrNotManager: the caller is not an active user with the manager role.
	ErrNotManager = errors.New("ledger: you are not a manager")
	// ErrNotAManager: the named user does not hold the manager role.
	ErrNotAManager = errors.New("ledger: that user is not a manager")
	// ErrNotInTeam: the target is not in the caller's team.
	ErrNotInTeam = errors.New("ledger: that user is not in your team")
	// ErrSelf: a manager cannot assign to or take back from themselves.
	ErrSelf = errors.New("ledger: you cannot move tokens to or from yourself")
	// ErrKindUnavailable: the target holds no role that has this kind of
	// tokens (own needs developer or admin, team needs manager).
	ErrKindUnavailable = errors.New("ledger: that user has no tokens of this kind")
	// ErrBadKind: the kind is neither own nor team.
	ErrBadKind = errors.New("ledger: kind must be own or team")
	// ErrNotPositive: a transfer amount must be above zero.
	ErrNotPositive = errors.New("ledger: amount must be above zero")
	// ErrNegativeAmount: a monthly amount must be zero or more.
	ErrNegativeAmount = errors.New("ledger: amount must not be negative")
	// ErrReasonTooLong: a reason is longer than MaxReasonLen characters.
	ErrReasonTooLong = fmt.Errorf("ledger: reason must be at most %d characters", MaxReasonLen)
	// ErrNoOwnTokens: an own-token grant or reset for a user who cannot
	// acquire (manager-only, MGR-12).
	ErrNoOwnTokens = errors.New("ledger: user has no own tokens")
)

// TeamTokensInsufficientError: an Assign, or a negative team grant, larger
// than what the manager has left.
type TeamTokensInsufficientError struct{ LeftMT int64 }

func (e *TeamTokensInsufficientError) Error() string {
	return fmt.Sprintf("ledger: only %d milli-tokens of team tokens left", e.LeftMT)
}

// ExceedsMaxError: a take-back above the current maximum.
type ExceedsMaxError struct {
	MaxMT int64
	Mode  Mode
}

func (e *ExceedsMaxError) Error() string {
	return fmt.Sprintf("ledger: at most %d milli-tokens can be taken back", e.MaxMT)
}

// NothingToTakeBackError: the maximum is 0.
type NothingToTakeBackError struct {
	ReasonCode string
	Mode       Mode
}

func (e *NothingToTakeBackError) Error() string {
	return "ledger: nothing to take back (" + e.ReasonCode + ")"
}

// SettingChangedError: an own-token take-back sent with the mode its dialog
// showed, and the setting has changed since.
type SettingChangedError struct {
	MaxMT      int64
	Mode       Mode
	ReasonCode string
}

func (e *SettingChangedError) Error() string {
	return "ledger: the take-back setting changed to " + string(e.Mode)
}

// TakeBackMax is the most manager M can take back from member U (section
// 5.1). netMT is net(M, U, kind) in the current period; balOrLeftMT is bal(U)
// for own tokens and left(N) for team tokens.
//
//	own,  assigned_only: max(0, min(net, bal))   (B1, B4)
//	own,  anything_left: max(0, bal)             (B2)
//	team, either mode:   max(0, min(net, left))  (B6 revised)
func TakeBackMax(kind Kind, mode Mode, netMT, balOrLeftMT int64) int64 {
	m := balOrLeftMT
	if kind == KindTeam || mode != ModeAnythingLeft {
		m = min(netMT, balOrLeftMT)
	}
	return max(0, m)
}

// TakeBackReason is the reason code when TakeBackMax is 0, "" otherwise. The
// first rule that matches wins (section 5.1). assigned reports whether M made
// any assignment of this kind to U in the period.
func TakeBackReason(kind Kind, mode Mode, assigned bool, netMT, balOrLeftMT int64) string {
	if TakeBackMax(kind, mode, netMT, balOrLeftMT) > 0 {
		return ""
	}
	switch {
	case kind == KindTeam:
		return ReasonTeamTokensNotFromYou
	case mode == ModeAnythingLeft:
		return ReasonNoBalance
	case !assigned:
		return ReasonNeverAssigned
	case netMT <= 0:
		return ReasonAlreadyTakenBack
	default:
		return ReasonAssignedSpent
	}
}

// TeamRollover returns the team rows that close oldPeriod and open newPeriod
// for one manager (MGR-5, T3): an expiry of what was left when closing is
// positive (never a carryover: team tokens are never below zero), then the
// monthly refill when amountMT is positive.
func TeamRollover(managerID, closingMT, amountMT int64, oldPeriod, newPeriod string, at time.Time) []TeamEntry {
	var out []TeamEntry
	if closingMT > 0 {
		out = append(out, TeamEntry{ManagerID: managerID, Period: oldPeriod, Type: TeamExpiry, AmountMT: -closingMT, CreatedAt: at})
	}
	if amountMT > 0 {
		out = append(out, TeamEntry{ManagerID: managerID, Period: newPeriod, Type: TeamMonthly, AmountMT: amountMT, CreatedAt: at})
	}
	return out
}
