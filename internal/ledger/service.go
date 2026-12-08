// SPDX-License-Identifier: MIT

package ledger

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/panset/hourglass/internal/settings"
	"github.com/panset/hourglass/internal/store"
	"github.com/panset/hourglass/pkg/hourglass"
)

// Errors returned by Service.
var (
	ErrLocalAdmin = errors.New("ledger: the local admin account has no balance")
	ErrNoRole     = errors.New("ledger: user has no role")
)

// Audit actions written by Grant and Reset, and by the team methods (a team
// grant is a ledger.grant with kind "team").
const (
	AuditGrant = "ledger.grant"
	AuditReset = "ledger.reset"

	AuditTeamAssignment = "team.assignment"
	AuditTeamTakeback   = "team.takeback"
	AuditTeamMonthly    = "team.monthly_tokens"
)

// Emitter receives balance and period events. *events.Dispatcher satisfies it.
type Emitter interface{ Emit(hourglass.Event) }

// Clock is the injected time source.
type Clock interface{ Now() time.Time }

// BalanceCrossings reports which balance thresholds a write crossed (D15) and the
// events to emit for them. Methods that run inside a caller's transaction
// return it instead of emitting; the caller passes Events to
// Service.EmitEvents after the commit.
type BalanceCrossings struct {
	Low, Overdrawn bool
	BalanceMT      int64
	AllowanceMT    int64
	Events         []hourglass.Event
}

// Service is the only writer of the ledger (LED-1..6): it owns the balance
// rules and the balance events.
type Service struct {
	st    *store.Store
	emit  Emitter
	clock Clock
	loc   *time.Location

	// cacheMu guards cachePeriod: the period every users.balance_mt cache was
	// last rebuilt for from the ledger (RepairBalances or a rollover). When the
	// current period differs from it, RolloverDue rebuilds (see there).
	cacheMu     sync.Mutex
	cachePeriod string

	// rolloverMu serialises RolloverDue: the collector and EnsureRolledOver
	// (a team action just after midnight) may both call it.
	rolloverMu sync.Mutex

	// compactMu serialises CompactDue and guards compactFrom, the position
	// the next compaction step searches from (zero: the beginning).
	compactMu   sync.Mutex
	compactFrom time.Time
	// compactRows is the row bound of one compaction step
	// (store.LedgerCompactionStepRows; tests may lower it).
	compactRows int
}

// NewService returns a ledger service. A nil loc means UTC and a nil emitter
// drops events.
func NewService(st *store.Store, emit Emitter, clock Clock, loc *time.Location) *Service {
	if loc == nil {
		loc = time.UTC
	}
	return &Service{st: st, emit: emit, clock: clock, loc: loc, compactRows: store.LedgerCompactionStepRows}
}

// CompactionStep is what one CompactDue step did.
type CompactionStep struct {
	Groups   int // roll-up groups compacted
	Replaced int // raw debit rows replaced
	// Removed is the number of rows the ledger lost: Replaced - Groups.
	Removed int
	// More reports that the search stopped at the step bound before the end
	// of the due history: call CompactDue again (in a later step) to go on.
	More bool
}

// CompactDue runs one bounded step of the ledger roll-up (design A1, LED-7,
// LED-10): in one transaction it finds the next due roll-up groups, whole
// groups up to store.LedgerCompactionStepRows rows (a single larger group
// alone), and replaces each with one debit row. It does not go through
// AppendLedger and does not touch users.balance_mt: no period's sum changes.
//
// The search resumes where the previous step stopped. When a step finds
// nothing more due, the position goes back to the beginning, so the next
// check also sees raw rows that landed behind it (a clock stepped back).
// A failed step changes nothing and leaves the position where it was, so a
// retry redoes the same groups. Calling it when nothing is due changes
// nothing.
func (s *Service) CompactDue(ctx context.Context) (CompactionStep, error) {
	s.compactMu.Lock()
	defer s.compactMu.Unlock()
	now := s.clock.Now()
	var (
		out  CompactionStep
		next time.Time
	)
	err := s.st.Tx(ctx, func(tx *store.Tx) error {
		out = CompactionStep{}
		due, err := tx.DueLedgerGroups(ctx, now, s.loc, s.compactFrom, s.compactRows)
		if err != nil {
			return fmt.Errorf("find due ledger groups: %w", err)
		}
		for _, g := range due.Groups {
			n, err := tx.CompactLedgerGroup(ctx, g)
			if err != nil {
				return fmt.Errorf("compact ledger group (user %d, hold %d, %s): %w", g.UserID, g.HoldID, g.DayStart.Format(time.DateOnly), err)
			}
			if n > 0 {
				out.Groups++
				out.Replaced += n
			}
		}
		next = due.Next
		out.More = next.Before(store.LedgerCompactionCutoff(now, s.loc))
		return nil
	})
	if err != nil {
		return CompactionStep{}, err
	}
	out.Removed = out.Replaced - out.Groups
	if out.More {
		s.compactFrom = next
	} else {
		s.compactFrom = time.Time{}
	}
	return out, nil
}

// CurrentPeriod is the period (YYYY-MM) of the clock in the configured zone.
func (s *Service) CurrentPeriod() string { return PeriodOf(s.clock.Now(), s.loc) }

// EmitEvents emits events after the transaction that produced them committed.
func (s *Service) EmitEvents(evs ...hourglass.Event) {
	if s.emit == nil {
		return
	}
	for _, e := range evs {
		s.emit.Emit(e)
	}
}

func hgUser(u store.User, roles []string) *hourglass.User {
	return &hourglass.User{ID: u.ID, Username: u.Username, Email: u.Email, Name: u.Name, Roles: roles}
}

func tokens(mt int64) float64 { return float64(mt) / 1000 }

// balanceCrossings applies the D15 rules to a balance change and builds the events.
func balanceCrossings(u *hourglass.User, before, after, allowance int64, at time.Time) BalanceCrossings {
	c := BalanceCrossings{BalanceMT: after, AllowanceMT: allowance}
	c.Low, c.Overdrawn = Crossings(before, after, allowance)
	data := func() map[string]any {
		return map[string]any{"balance_tokens": tokens(after), "allowance_tokens": tokens(allowance)}
	}
	if c.Low {
		c.Events = append(c.Events, hourglass.Event{Type: hourglass.EventBalanceLow, Time: at, User: u, Data: data()})
	}
	if c.Overdrawn {
		c.Events = append(c.Events, hourglass.Event{Type: hourglass.EventBalanceOverdrawn, Time: at, User: u, Data: data()})
	}
	return c
}

// DebitTx appends a debit of amountMT (positive) for a hold to the period of
// at, inside the caller's transaction, and reports the thresholds crossed.
// The caller emits Crossings.Events after commit (EmitEvents).
func (s *Service) DebitTx(tx *store.Tx, userID, holdID, amountMT int64, at time.Time) (BalanceCrossings, error) {
	ctx := context.Background()
	u, err := tx.GetUser(ctx, userID)
	if err != nil {
		return BalanceCrossings{}, err
	}
	roles, err := tx.GetUserRoles(ctx, userID)
	if err != nil {
		return BalanceCrossings{}, err
	}
	cfg, err := settings.Load(ctx, tx)
	if err != nil {
		return BalanceCrossings{}, err
	}
	cur := s.CurrentPeriod()
	before, err := tx.SumLedger(ctx, userID, cur, "")
	if err != nil {
		return BalanceCrossings{}, err
	}
	e := Debit(userID, holdID, amountMT, PeriodOf(at, s.loc), at)
	if _, err := tx.AppendLedger(ctx, toStore(e), cur, at); err != nil {
		return BalanceCrossings{}, err
	}
	after, err := tx.SumLedger(ctx, userID, cur, "")
	if err != nil {
		return BalanceCrossings{}, err
	}
	return balanceCrossings(hgUser(u, roles), before, after, cfg.DefaultAllowanceMT, at), nil
}

func toStore(e Entry) store.LedgerEntry {
	return store.LedgerEntry{UserID: e.UserID, Period: e.Period, Type: string(e.Type), AmountMT: e.AmountMT,
		HoldID: e.HoldID, ActorID: e.ActorID, Reason: e.Reason, CreatedAt: e.CreatedAt, TransferID: e.TransferID}
}

func fromStore(e store.LedgerEntry) Entry {
	return Entry{UserID: e.UserID, Period: e.Period, Type: EntryType(e.Type), AmountMT: e.AmountMT,
		HoldID: e.HoldID, ActorID: e.ActorID, Reason: e.Reason, CreatedAt: e.CreatedAt, TransferID: e.TransferID}
}

func teamToStore(e TeamEntry) store.TeamLedgerEntry {
	return store.TeamLedgerEntry{ManagerID: e.ManagerID, Period: e.Period, Type: string(e.Type), AmountMT: e.AmountMT,
		TransferID: e.TransferID, ActorID: e.ActorID, Reason: e.Reason, CreatedAt: e.CreatedAt}
}

// eligible loads a user for Grant/Reset: not the local admin, with a role
// that has own tokens (developer or admin; a manager-only user has none,
// MGR-12).
func eligible(ctx context.Context, tx *store.Tx, userID int64) (store.User, []string, error) {
	u, err := tx.GetUser(ctx, userID)
	if err != nil {
		return u, nil, err
	}
	if u.AuthSource == store.AuthLocal {
		return u, nil, ErrLocalAdmin
	}
	roles, err := tx.GetUserRoles(ctx, userID)
	if err != nil {
		return u, nil, err
	}
	if len(roles) == 0 {
		return u, nil, ErrNoRole
	}
	if !store.IsAcquirer(roles) {
		return u, nil, ErrNoOwnTokens
	}
	return u, roles, nil
}

// Grant adds amountMT (negative allowed, LED-4) to a user's current period
// with a required reason, recording the actor, and writes the audit row in
// the same transaction. Balance events are emitted after commit.
func (s *Service) Grant(ctx context.Context, actorID, userID, amountMT int64, reason string) (Entry, error) {
	return s.adjust(ctx, actorID, userID, AuditGrant, func(cur int64, now time.Time, _ int64) (Entry, error) {
		return Grant(userID, actorID, amountMT, reason, s.CurrentPeriod(), now)
	})
}

// Reset brings a user's balance to exactly the default allowance (LED-5)
// with a required reason; a reset that changes nothing is still written.
func (s *Service) Reset(ctx context.Context, actorID, userID int64, reason string) (Entry, error) {
	return s.adjust(ctx, actorID, userID, AuditReset, func(cur int64, now time.Time, allowance int64) (Entry, error) {
		return Reset(userID, actorID, cur, allowance, reason, s.CurrentPeriod(), now)
	})
}

func (s *Service) adjust(ctx context.Context, actorID, userID int64, action string,
	build func(cur int64, now time.Time, allowance int64) (Entry, error)) (Entry, error) {
	var (
		out Entry
		cx  BalanceCrossings
	)
	now := s.clock.Now()
	err := s.st.Tx(ctx, func(tx *store.Tx) error {
		u, roles, err := eligible(ctx, tx, userID)
		if err != nil {
			return err
		}
		cfg, err := settings.Load(ctx, tx)
		if err != nil {
			return err
		}
		cur := s.CurrentPeriod()
		before, err := tx.SumLedger(ctx, userID, cur, "")
		if err != nil {
			return err
		}
		e, err := build(before, now, cfg.DefaultAllowanceMT)
		if err != nil {
			return err
		}
		se, err := tx.AppendLedger(ctx, toStore(e), cur, now)
		if err != nil {
			return err
		}
		out = fromStore(se)
		after, err := tx.SumLedger(ctx, userID, cur, "")
		if err != nil {
			return err
		}
		bj, _ := json.Marshal(map[string]any{"balance_mt": before})
		aft, _ := json.Marshal(map[string]any{"balance_mt": after, "entry_id": se.ID, "amount_mt": e.AmountMT, "reason": e.Reason})
		actor := actorID
		if _, err := tx.AppendAudit(ctx, store.AuditEntry{ActorID: &actor, Action: action,
			Target: fmt.Sprintf("user:%d", userID), BeforeJSON: string(bj), AfterJSON: string(aft)}, now); err != nil {
			return err
		}
		cx = balanceCrossings(hgUser(u, roles), before, after, cfg.DefaultAllowanceMT, now)
		return nil
	})
	if err != nil {
		return Entry{}, err
	}
	s.EmitEvents(cx.Events...)
	return out, nil
}

// EnsureFirstAllowanceTx writes the allowance entry for the current period
// when a user is first given a role that can acquire (developer or admin),
// unless one exists (at most once per period). It does nothing for the local
// admin or a user who cannot acquire (no role, or manager only: MGR-12). If a
// rollover is pending (the last opened period is older than the current one)
// it also does nothing: the rollover gives every acquirer the allowance, and
// writing one early would hide the pending rollover.
func (s *Service) EnsureFirstAllowanceTx(tx *store.Tx, userID int64, at time.Time) error {
	ctx := context.Background()
	u, err := tx.GetUser(ctx, userID)
	if err != nil {
		return err
	}
	if u.AuthSource == store.AuthLocal {
		return nil
	}
	roles, err := tx.GetUserRoles(ctx, userID)
	if err != nil || !store.IsAcquirer(roles) {
		return err
	}
	cur := s.CurrentPeriod()
	latest, err := tx.LatestOpenedPeriod(ctx)
	if err != nil {
		return err
	}
	if latest != "" && latest < cur {
		return nil
	}
	n, err := tx.CountLedger(ctx, userID, cur, string(TypeAllowance))
	if err != nil || n > 0 {
		return err
	}
	cfg, err := settings.Load(ctx, tx)
	if err != nil {
		return err
	}
	e := FirstAllowance(userID, cfg.DefaultAllowanceMT, cur, nil, at)
	_, err = tx.AppendLedger(ctx, toStore(*e), cur, at)
	return err
}

// RolloverDue closes every period boundary passed since the last opened
// period (LED-3, D17, D21, MGR-5), in order, one transaction per period, and
// emits period.closed after each commit. The last opened period is the newer
// of the newest allowance and the newest monthly team token row
// (store.LatestOpenedPeriod); an empty ledger closes nothing.
//
// Per period, own tokens first: every role holder's closing balance expires
// or carries (as before), and the allowance goes only to those who can
// acquire (MGR-12). Then team tokens: every manager id with team tokens left
// at the close gets an expiry in the closing period, and every current
// manager with a monthly amount above zero gets it in the new period (T3).
//
// Calls are serialised (rolloverMu), and each period's transaction re-reads
// the last opened period and skips a period another caller already closed,
// so period.closed is emitted once. Its users count is the number of people
// the transaction wrote a row for; a period in which nobody qualifies writes
// nothing and is not reported as closed.
func (s *Service) RolloverDue(ctx context.Context) ([]string, error) {
	s.rolloverMu.Lock()
	defer s.rolloverMu.Unlock()
	last, err := s.st.LatestOpenedPeriod(ctx)
	if err != nil || last == "" {
		return nil, err
	}
	var closed []string
	for _, old := range PeriodsToClose(last, s.clock.Now(), s.loc) {
		next := NextPeriod(old)
		at := s.clock.Now()
		var (
			rep     store.BalanceRepair
			people  map[int64]bool
			skipped bool
		)
		cur := s.CurrentPeriod()
		err := s.st.Tx(ctx, func(tx *store.Tx) error {
			people, skipped = map[int64]bool{}, false
			latest, err := tx.LatestOpenedPeriod(ctx)
			if err != nil {
				return err
			}
			if latest >= next {
				skipped = true // another caller closed it meanwhile
				return nil
			}
			cfg, err := settings.Load(ctx, tx)
			if err != nil {
				return err
			}
			users, err := tx.ListRoleHolders(ctx)
			if err != nil {
				return err
			}
			for _, u := range users {
				roles, err := tx.GetUserRoles(ctx, u.ID)
				if err != nil {
					return err
				}
				closing, err := tx.SumLedger(ctx, u.ID, old, "")
				if err != nil {
					return err
				}
				has, err := tx.CountLedger(ctx, u.ID, next, string(TypeAllowance))
				if err != nil {
					return err
				}
				for _, e := range Rollover(u.ID, closing, cfg.DefaultAllowanceMT, old, next, at) {
					if e.Type == TypeAllowance && (has > 0 || !store.IsAcquirer(roles)) {
						continue
					}
					// The cache follows the real current period, not next: when
					// several periods are closed at once, the entries of the older
					// ones must not touch it (LED-2).
					if _, err := tx.AppendLedger(ctx, toStore(e), cur, at); err != nil {
						return err
					}
					people[u.ID] = true
				}
			}
			if err := s.rolloverTeamsTx(ctx, tx, old, next, at, people); err != nil {
				return err
			}
			// Belt and braces (LED-2): whatever the incremental updates did, every
			// cache leaves this transaction equal to the ledger sum of the
			// current period, from one grouped statement.
			rep, err = tx.RebuildBalances(ctx, cur)
			return err
		})
		if err != nil {
			return closed, err
		}
		if skipped {
			continue
		}
		s.setCachePeriod(cur)
		if rep.Changed > 0 {
			slog.Info("ledger rollover corrected balance caches", "period", old, "current", cur,
				"changed", rep.Changed, "abs_delta_mt", rep.AbsDeltaMT, "net_delta_mt", rep.NetDeltaMT)
		}
		n := len(people)
		if n == 0 {
			continue
		}
		closed = append(closed, old)
		slog.Info("ledger period closed", "period", old, "next", next, "users", n)
		s.EmitEvents(hourglass.Event{Type: hourglass.EventPeriodClosed, Time: at,
			Data: map[string]any{"period": old, "next": next, "users": n}})
	}
	// The current period moved without a rollover to rebuild the caches (the
	// configured timezone moved it backwards and the clock has now come back to
	// a period already opened): appends since then assumed the caches held this
	// period, so rebuild them all from the ledger.
	// A period not yet recorded in this process counts as moved, so the guard
	// does not depend on the caller having rebuilt at start-up.
	if cur, done := s.CurrentPeriod(), s.getCachePeriod(); cur != done {
		rep, err := s.RepairBalances(ctx)
		if err != nil {
			return closed, err
		}
		if rep.Changed > 0 {
			slog.Warn("ledger balance caches rebuilt after the current period moved", "from", done, "to", cur,
				"changed", rep.Changed, "abs_delta_mt", rep.AbsDeltaMT, "net_delta_mt", rep.NetDeltaMT)
		}
	}
	return closed, nil
}

// rolloverTeamsTx writes the team token rows that close old and open next
// (MGR-5): expiry for every manager id with a positive closing balance, then
// the monthly refill for every current manager with an amount above zero who
// has no monthly row in next yet. It records in people whom it wrote for.
func (s *Service) rolloverTeamsTx(ctx context.Context, tx *store.Tx, old, next string, at time.Time, people map[int64]bool) error {
	closings, err := tx.TeamClosingBalances(ctx, old)
	if err != nil {
		return err
	}
	refills, err := tx.RefillAmounts(ctx)
	if err != nil {
		return err
	}
	closing, amount := map[int64]int64{}, map[int64]int64{}
	var ids []int64
	for _, c := range closings {
		closing[c.ManagerID] = c.AmountMT
		ids = append(ids, c.ManagerID)
	}
	for _, r := range refills {
		if _, ok := closing[r.UserID]; !ok {
			ids = append(ids, r.UserID)
		}
		amount[r.UserID] = r.AmountMT
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	for _, id := range ids {
		amt := amount[id]
		if amt > 0 {
			has, err := tx.CountTeamLedger(ctx, id, next, string(TeamMonthly))
			if err != nil {
				return err
			}
			if has > 0 {
				amt = 0
			}
		}
		for _, e := range TeamRollover(id, closing[id], amt, old, next, at) {
			if _, err := tx.AppendTeamLedger(ctx, teamToStore(e), at); err != nil {
				return err
			}
			people[id] = true
		}
	}
	return nil
}

func (s *Service) setCachePeriod(p string) { s.cacheMu.Lock(); s.cachePeriod = p; s.cacheMu.Unlock() }

func (s *Service) getCachePeriod() string {
	s.cacheMu.Lock()
	defer s.cacheMu.Unlock()
	return s.cachePeriod
}

// RepairBalances rebuilds every user's balance cache from the ledger for the
// current period (LED-2) in one grouped statement and reports what changed.
// The application calls it at start-up, before the first poll and before
// serving requests; a non-zero change means a cache was wrong.
func (s *Service) RepairBalances(ctx context.Context) (store.BalanceRepair, error) {
	cur := s.CurrentPeriod()
	rep, err := s.st.RebuildBalances(ctx, cur)
	if err != nil {
		return rep, err
	}
	s.setCachePeriod(cur)
	return rep, nil
}

// Balance is a user's balance in the current period, from the ledger.
func (s *Service) Balance(ctx context.Context, userID int64) (int64, error) {
	return s.st.SumLedger(ctx, userID, s.CurrentPeriod(), "")
}

// MonthToDateBurn is the sum of the user's debits this period, as a
// positive amount.
func (s *Service) MonthToDateBurn(ctx context.Context, userID int64) (int64, error) {
	n, err := s.st.SumLedger(ctx, userID, s.CurrentPeriod(), string(TypeDebit))
	return -n, err
}

// BurnLast24h is what the user's holds were charged in the last 24 hours.
func (s *Service) BurnLast24h(ctx context.Context, userID int64) (int64, error) {
	return s.st.SumDebitsSince(ctx, userID, s.clock.Now().Add(-24*time.Hour))
}

// ---- team tokens (MGR-4 to MGR-8, MGR-11) ----

// errRolloverPending: inside a team write's transaction, the last opened
// period is older than the current one although EnsureRolledOver ran for an
// earlier period (the clock crossed a month boundary in between). The write
// runs the rollover again and retries, so it never lands in a month that has
// not been opened.
var errRolloverPending = errors.New("ledger: a month rollover is pending")

// teamWriteAttempts bounds the retries of a team write behind a rollover.
const teamWriteAttempts = 3

// EnsureRolledOver runs the rollover when the last opened period is older
// than the current one (MGR-5, inline rollover): from 00:00 on the 1st a
// manager's Assign or Take back, and the team pages, see the new month without
// waiting for the collector's next poll. On other days it is one indexed
// query. An empty ledger (no period opened yet) is not pending.
func (s *Service) EnsureRolledOver(ctx context.Context) error {
	latest, err := s.st.LatestOpenedPeriod(ctx)
	if err != nil || latest == "" || latest >= s.CurrentPeriod() {
		return err
	}
	_, err = s.RolloverDue(ctx)
	return err
}

// teamWrite runs fn in one write transaction after EnsureRolledOver, with the
// current time and period read inside the transaction, after the immediate
// lock (R13): a write queued behind the rollover lands in the new month. When
// the period is still pending inside the transaction, either the clock crossed
// a month boundary since the rollover ran (run it again and retry), or the
// rollover for this very period found nothing to write (nothing to close, so
// the write proceeds).
func (s *Service) teamWrite(ctx context.Context, fn func(tx *store.Tx, now time.Time, period string) error) error {
	for attempt := 1; ; attempt++ {
		rolledFor := s.CurrentPeriod()
		if err := s.EnsureRolledOver(ctx); err != nil {
			return err
		}
		err := s.st.Tx(ctx, func(tx *store.Tx) error {
			now := s.clock.Now()
			p := PeriodOf(now, s.loc)
			latest, err := tx.LatestOpenedPeriod(ctx)
			if err != nil {
				return err
			}
			if latest != "" && latest < p && p != rolledFor {
				return errRolloverPending
			}
			return fn(tx, now, p)
		})
		if errors.Is(err, errRolloverPending) && attempt < teamWriteAttempts {
			continue
		}
		return err
	}
}

// normaliseReason trims a transfer reason and checks its length.
func normaliseReason(reason string, required bool) (string, error) {
	reason = strings.TrimSpace(reason)
	if required && reason == "" {
		return "", ErrReasonRequired
	}
	if utf8.RuneCountInString(reason) > MaxReasonLen {
		return "", ErrReasonTooLong
	}
	return reason, nil
}

// Assign moves amountMT of manager managerID's team tokens to userID, a member
// of their team at any depth (MGR-6, A1-A3): into the member's own tokens
// (kind own) or into a sub-manager's team tokens (kind team). The reason is
// optional. One transfer and its rows on both sides are written together, with
// the audit row, or nothing is.
func (s *Service) Assign(ctx context.Context, managerID, userID int64, kind Kind, amountMT int64, reason string) (store.Transfer, error) {
	return s.transfer(ctx, store.TransferAssignment, managerID, userID, kind, amountMT, reason, nil)
}

// TakeBack moves amountMT back from userID to manager managerID's team tokens
// (MGR-7, B1-B7), at most TakeBackMax under the current take-back setting. A
// reason is required. seenMode, when not nil, is the setting the caller's
// dialog showed: for own tokens a different current setting is refused with
// *SettingChangedError; for team tokens, whose rule is the same under both
// settings, it is ignored.
func (s *Service) TakeBack(ctx context.Context, managerID, userID int64, kind Kind, amountMT int64, reason string, seenMode *Mode) (store.Transfer, error) {
	return s.transfer(ctx, store.TransferTakeback, managerID, userID, kind, amountMT, reason, seenMode)
}

func (s *Service) transfer(ctx context.Context, direction string, managerID, userID int64, kind Kind, amountMT int64,
	reason string, seenMode *Mode) (store.Transfer, error) {
	if !kind.Valid() {
		return store.Transfer{}, ErrBadKind
	}
	if amountMT <= 0 {
		return store.Transfer{}, ErrNotPositive
	}
	takeback := direction == store.TransferTakeback
	reason, err := normaliseReason(reason, takeback)
	if err != nil {
		return store.Transfer{}, err
	}
	var (
		out store.Transfer
		cx  BalanceCrossings
	)
	err = s.teamWrite(ctx, func(tx *store.Tx, now time.Time, p string) error {
		cx = BalanceCrossings{}
		// 2. The caller: active, with the manager role.
		caller, err := tx.GetUser(ctx, managerID)
		if errors.Is(err, store.ErrNotFound) {
			return ErrNotManager
		}
		if err != nil {
			return err
		}
		croles, err := tx.GetUserRoles(ctx, managerID)
		if err != nil {
			return err
		}
		if caller.Status != store.StatusActive || !store.HasRole(croles, store.RoleManager) {
			return ErrNotManager
		}
		// 3. The target: in the caller's team, never the caller.
		if userID == managerID {
			return ErrSelf
		}
		in, err := tx.InTeam(ctx, managerID, userID)
		if err != nil {
			return err
		}
		if !in {
			return ErrNotInTeam
		}
		target, err := tx.GetUser(ctx, userID)
		if err != nil {
			return err
		}
		troles, err := tx.GetUserRoles(ctx, userID)
		if err != nil {
			return err
		}
		// 4. The kind must exist for the target (H5: a member with no role has neither).
		switch kind {
		case KindOwn:
			if target.AuthSource == store.AuthLocal || !store.IsAcquirer(troles) {
				return ErrKindUnavailable
			}
		case KindTeam:
			if !store.HasRole(troles, store.RoleManager) {
				return ErrKindUnavailable
			}
		}
		// 6. Read in P.
		cfg, err := settings.Load(ctx, tx)
		if err != nil {
			return err
		}
		left, err := tx.TeamTokensLeft(ctx, managerID, p)
		if err != nil {
			return err
		}
		var before int64 // bal(U) for own tokens, left(N) for team tokens
		if kind == KindOwn {
			before, err = tx.SumLedger(ctx, userID, p, "")
		} else {
			before, err = tx.TeamTokensLeft(ctx, userID, p)
		}
		if err != nil {
			return err
		}
		if !takeback {
			// 7. Assign check.
			if amountMT > left {
				return &TeamTokensInsufficientError{LeftMT: left}
			}
		} else {
			// 8. Take-back checks, in order.
			mgrs, err := settings.LoadManagers(ctx, tx)
			if err != nil {
				return err
			}
			mode := mgrs.TakeBack
			net, assigned, err := tx.TransferNet(ctx, p, managerID, userID, string(kind))
			if err != nil {
				return err
			}
			maxMT := TakeBackMax(kind, mode, net, before)
			code := TakeBackReason(kind, mode, assigned, net, before)
			if kind == KindOwn && seenMode != nil && *seenMode != mode {
				return &SettingChangedError{MaxMT: maxMT, Mode: mode, ReasonCode: code}
			}
			if maxMT == 0 {
				return &NothingToTakeBackError{ReasonCode: code, Mode: mode}
			}
			if amountMT > maxMT {
				return &ExceedsMaxError{MaxMT: maxMT, Mode: mode}
			}
		}
		// 9. Write the transfer and its rows.
		tr, err := tx.InsertTransfer(ctx, store.Transfer{Period: p, Direction: direction, Kind: string(kind),
			ManagerID: managerID, UserID: userID, AmountMT: amountMT, Reason: reason}, now)
		if err != nil {
			return err
		}
		out = tr
		tid, actor := tr.ID, managerID
		team := func(owner, amount int64) error {
			typ := TeamAssignment
			if takeback {
				typ = TeamTakeback
			}
			_, err := tx.AppendTeamLedger(ctx, teamToStore(TeamEntry{ManagerID: owner, Period: p, Type: typ,
				AmountMT: amount, TransferID: &tid, ActorID: &actor, Reason: reason, CreatedAt: now}), now)
			return err
		}
		sign := int64(1) // what the manager's own team tokens gain
		if !takeback {
			sign = -1
		}
		if err := team(managerID, sign*amountMT); err != nil {
			return err
		}
		if kind == KindTeam {
			if err := team(userID, -sign*amountMT); err != nil {
				return err
			}
		} else {
			typ := TypeAssignment
			if takeback {
				typ = TypeTakeback
			}
			e := Entry{UserID: userID, Period: p, Type: typ, AmountMT: -sign * amountMT, ActorID: &actor,
				Reason: reason, CreatedAt: now, TransferID: &tid}
			if _, err := tx.AppendLedger(ctx, toStore(e), p, now); err != nil {
				return err
			}
		}
		// 10. Audit, in the same transaction.
		after := before - sign*amountMT
		targetKey := "balance_mt"
		if kind == KindTeam {
			targetKey = "team_tokens_left_mt"
		}
		bj, _ := json.Marshal(map[string]any{targetKey: before, "manager_team_tokens_left_mt": left})
		aj, _ := json.Marshal(map[string]any{targetKey: after, "manager_team_tokens_left_mt": left + sign*amountMT,
			"kind": string(kind), "amount_mt": amountMT, "transfer_id": tr.ID, "reason": reason})
		action := AuditTeamAssignment
		if takeback {
			action = AuditTeamTakeback
		}
		if _, err := tx.AppendAudit(ctx, store.AuditEntry{ActorID: &actor, Action: action,
			Target: fmt.Sprintf("user:%d", userID), BeforeJSON: string(bj), AfterJSON: string(aj)}, now); err != nil {
			return err
		}
		// 11. Balance events for own tokens, emitted after the commit.
		if kind == KindOwn {
			cx = balanceCrossings(hgUser(target, troles), before, after, cfg.DefaultAllowanceMT, now)
		}
		return nil
	})
	if err != nil {
		return store.Transfer{}, err
	}
	s.EmitEvents(cx.Events...)
	return out, nil
}

// GrantTeam adds amountMT (negative allowed) to a manager's team tokens in the
// current period (MGR-11, T5), with a required reason, recording the admin as
// actor, and audits it as ledger.grant with kind "team". The target must hold
// the manager role (a manager-only user is fine); a negative amount larger
// than what is left is refused with *TeamTokensInsufficientError.
func (s *Service) GrantTeam(ctx context.Context, adminID, managerID, amountMT int64, reason string) (store.TeamLedgerEntry, error) {
	if strings.TrimSpace(reason) == "" {
		return store.TeamLedgerEntry{}, ErrReasonRequired
	}
	if amountMT == 0 {
		return store.TeamLedgerEntry{}, ErrZeroAmount
	}
	var out store.TeamLedgerEntry
	err := s.teamWrite(ctx, func(tx *store.Tx, now time.Time, p string) error {
		if _, err := tx.GetUser(ctx, managerID); err != nil {
			return err
		}
		roles, err := tx.GetUserRoles(ctx, managerID)
		if err != nil {
			return err
		}
		if !store.HasRole(roles, store.RoleManager) {
			return ErrNotAManager
		}
		left, err := tx.TeamTokensLeft(ctx, managerID, p)
		if err != nil {
			return err
		}
		if amountMT < 0 && -amountMT > left {
			return &TeamTokensInsufficientError{LeftMT: left}
		}
		actor := adminID
		out, err = tx.AppendTeamLedger(ctx, teamToStore(TeamEntry{ManagerID: managerID, Period: p, Type: TeamGrant,
			AmountMT: amountMT, ActorID: &actor, Reason: reason, CreatedAt: now}), now)
		if err != nil {
			return err
		}
		bj, _ := json.Marshal(map[string]any{"team_tokens_left_mt": left, "kind": "team"})
		aj, _ := json.Marshal(map[string]any{"team_tokens_left_mt": left + amountMT, "entry_id": out.ID,
			"amount_mt": amountMT, "reason": reason, "kind": "team"})
		_, err = tx.AppendAudit(ctx, store.AuditEntry{ActorID: &actor, Action: AuditGrant,
			Target: fmt.Sprintf("user:%d", managerID), BeforeJSON: string(bj), AfterJSON: string(aj)}, now)
		return err
	})
	if err != nil {
		return store.TeamLedgerEntry{}, err
	}
	return out, nil
}

// MonthlyResult is what SetMonthlyTokens did.
type MonthlyResult struct {
	Period        string // the current period
	BeforeSet     bool   // an amount was stored before
	BeforeMT      int64  // the amount before (0 when not set)
	AmountMT      int64  // the amount now stored
	CreditedNowMT int64  // the first amount credited at once, else 0
}

// SetMonthlyTokens stores a manager's start-of-month team token amount
// (MGR-4, T2). A change applies from the next month start; but when the
// manager has had no monthly row since they last became a manager
// (store.CreditsNow) and the amount is above zero, it is also credited now, as
// a monthly row with the admin as actor. Audited as team.monthly_tokens.
func (s *Service) SetMonthlyTokens(ctx context.Context, adminID, managerID, amountMT int64) (MonthlyResult, error) {
	if amountMT < 0 {
		return MonthlyResult{}, ErrNegativeAmount
	}
	var out MonthlyResult
	err := s.teamWrite(ctx, func(tx *store.Tx, now time.Time, p string) error {
		out = MonthlyResult{Period: p, AmountMT: amountMT}
		if _, err := tx.GetUser(ctx, managerID); err != nil {
			return err
		}
		roles, err := tx.GetUserRoles(ctx, managerID)
		if err != nil {
			return err
		}
		if !store.HasRole(roles, store.RoleManager) {
			return ErrNotAManager
		}
		old, err := tx.GetMonthlyTokens(ctx, managerID)
		switch {
		case err == nil:
			out.BeforeSet, out.BeforeMT = true, old.AmountMT
		case !errors.Is(err, store.ErrNotFound):
			return err
		}
		creditsNow, err := tx.CreditsNow(ctx, managerID, p)
		if err != nil {
			return err
		}
		actor := adminID
		if err := tx.UpsertMonthlyTokens(ctx, managerID, amountMT, &actor, now); err != nil {
			return err
		}
		if amountMT > 0 && creditsNow {
			if _, err := tx.AppendTeamLedger(ctx, teamToStore(TeamEntry{ManagerID: managerID, Period: p, Type: TeamMonthly,
				AmountMT: amountMT, ActorID: &actor, CreatedAt: now}), now); err != nil {
				return err
			}
			out.CreditedNowMT = amountMT
		}
		bj, _ := json.Marshal(map[string]any{"monthly_set": out.BeforeSet, "amount_mt": out.BeforeMT})
		aj, _ := json.Marshal(map[string]any{"monthly_set": true, "amount_mt": amountMT, "credited_now_mt": out.CreditedNowMT})
		_, err = tx.AppendAudit(ctx, store.AuditEntry{ActorID: &actor, Action: AuditTeamMonthly,
			Target: fmt.Sprintf("user:%d", managerID), BeforeJSON: string(bj), AfterJSON: string(aj)}, now)
		return err
	})
	if err != nil {
		return MonthlyResult{}, err
	}
	return out, nil
}

// ExpireTeamTx runs inside the caller's roles transaction when the manager
// role is removed (T6, MGR-3): what is left of the manager's team tokens in
// the current period expires at once (reason RoleRemovedReason, the actor
// recorded) and the monthly amount row is deleted, so a later re-grant starts
// from "never set". It returns what expired and the old amount, for the
// caller's audit row. The expiry row is always written, even when nothing is
// left, because it marks when they stopped being a manager: transfers before
// it no longer count towards a take-back (B6), and a re-made manager's first
// amount is credited at once (store.CreditsNow). The caller runs EnsureRolledOver before its transaction.
func (s *Service) ExpireTeamTx(tx *store.Tx, managerID, actorID int64, at time.Time) (expiredMT, oldAmountMT int64, err error) {
	ctx := context.Background()
	p := s.CurrentPeriod()
	left, err := tx.TeamTokensLeft(ctx, managerID, p)
	if err != nil {
		return 0, 0, err
	}
	// The row is always written, even for 0 tokens: it is the marker that
	// ends every standing transfer of the period into this manager's team
	// tokens (store.liveTransfer, B6) and the one CreditsNow counts from.
	// Without it a manager who had passed everything on, and was never
	// credited, left a senior manager's assignment standing after removal (N1).
	actor := actorID
	if _, err := tx.AppendTeamLedger(ctx, teamToStore(TeamEntry{ManagerID: managerID, Period: p, Type: TeamExpiry,
		AmountMT: -max(left, 0), ActorID: &actor, Reason: RoleRemovedReason, CreatedAt: at}), at); err != nil {
		return 0, 0, err
	}
	expiredMT = max(left, 0)
	old, err := tx.GetMonthlyTokens(ctx, managerID)
	switch {
	case err == nil:
		oldAmountMT = old.AmountMT
	case !errors.Is(err, store.ErrNotFound):
		return 0, 0, err
	}
	if _, err := tx.DeleteMonthlyTokens(ctx, managerID); err != nil {
		return 0, 0, err
	}
	return expiredMT, oldAmountMT, nil
}
