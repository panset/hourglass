// SPDX-License-Identifier: MIT

package ledger

import (
	"database/sql"
	"encoding/json"
	"errors"
	"math/rand"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/panset/hourglass/internal/settings"
	"github.com/panset/hourglass/internal/store"
	"github.com/panset/hourglass/pkg/hourglass"
	"github.com/panset/hourglass/pkg/hourglasstest"
)

// The Northwind team of the design: Carla Senior (manager only) -> Ana Lead
// (manager + developer) -> Priya, Sam (developers); Carla -> Ben Lead
// (manager only) and Dana (developer). Kai is a developer with no manager.
type org struct {
	*env
	raw                                    *sql.DB // a second connection, to inject failures
	admin                                  int64
	carla, ana, ben, dana, priya, sam, kai int64
}

// newOrgEnv is newEnv over a database whose path the test knows.
func newOrgEnv(t *testing.T, loc *time.Location, start time.Time) *org {
	t.Helper()
	path := filepath.Join(t.TempDir(), "h.db")
	st, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	clk := hourglasstest.NewFakeClock(start)
	r := &rec{}
	o := &org{env: &env{t, st, clk, r, NewService(st, r, clk, loc)}}
	if o.raw, err = sql.Open("sqlite", "file:"+path+"?_pragma=busy_timeout(10000)"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { o.raw.Close() })
	o.admin = o.env.admin()
	return o
}

// active creates an active user with roles.
func (o *org) active(sub string, roles ...string) int64 {
	o.t.Helper()
	id := o.user(sub, roles...)
	if err := o.st.SetUserStatus(bg, id, store.StatusActive); err != nil {
		o.t.Fatal(err)
	}
	return id
}

func newOrg(t *testing.T, start time.Time) *org {
	t.Helper()
	o := newOrgEnv(t, time.UTC, start)
	e := o.env
	o.carla = o.active("carla", store.RoleManager)
	o.ana = o.active("ana", store.RoleManager, store.RoleDeveloper)
	o.ben = o.active("ben", store.RoleManager)
	o.dana = o.active("dana", store.RoleDeveloper)
	o.priya = o.active("priya", store.RoleDeveloper)
	o.sam = o.active("sam", store.RoleDeveloper)
	o.kai = o.active("kai", store.RoleDeveloper)
	for _, l := range [][2]int64{{o.ana, o.carla}, {o.ben, o.carla}, {o.dana, o.carla}, {o.priya, o.ana}, {o.sam, o.ana}} {
		if err := e.st.SetReportingLine(bg, l[0], l[1], &o.admin, e.clk.Now()); err != nil {
			t.Fatal(err)
		}
	}
	p := e.svc.CurrentPeriod()
	for _, u := range []int64{o.ana, o.dana, o.priya, o.sam, o.kai} {
		e.seed(u, p, TypeAllowance, 300*tok)
	}
	return o
}

func (o *org) monthly(m, mt int64) MonthlyResult {
	o.t.Helper()
	r, err := o.svc.SetMonthlyTokens(bg, o.admin, m, mt)
	if err != nil {
		o.t.Fatal(err)
	}
	return r
}

func (o *org) left(m int64) int64 {
	o.t.Helper()
	n, err := o.st.TeamTokensLeft(bg, m, o.svc.CurrentPeriod())
	if err != nil {
		o.t.Fatal(err)
	}
	return n
}

func (o *org) bal(u int64) int64 { return o.sum(u, o.svc.CurrentPeriod()) }

func (o *org) assign(m, u int64, k Kind, mt int64) store.Transfer {
	o.t.Helper()
	tr, err := o.svc.Assign(bg, m, u, k, mt, "")
	if err != nil {
		o.t.Fatalf("assign %d to %d: %v", mt, u, err)
	}
	return tr
}

func (o *org) takeBack(m, u int64, k Kind, mt int64) (store.Transfer, error) {
	return o.svc.TakeBack(bg, m, u, k, mt, "rebalancing", nil)
}

func (o *org) setMode(mode Mode) {
	o.t.Helper()
	old, err := settings.LoadManagers(bg, o.st)
	if err != nil {
		o.t.Fatal(err)
	}
	if _, err := settings.SaveManagers(bg, o.st, old, settings.Managers{TakeBack: mode}, o.admin, o.clk.Now()); err != nil {
		o.t.Fatal(err)
	}
}

// invariants checks I7 (team tokens left >= 0 for every manager), I8 (each
// transfer's rows in both ledgers sum to 0, one row per side) and I11 (every
// balance cache equals the ledger sum of the current period).
func (o *org) invariants() {
	o.t.Helper()
	p := o.svc.CurrentPeriod()
	ids := []int64{o.carla, o.ana, o.ben, o.dana, o.priya, o.sam, o.kai}
	for _, id := range ids {
		if l := o.left(id); l < 0 {
			o.t.Fatalf("I7: user %d has %d team tokens left", id, l)
		}
		if c, s := o.cache(id), o.bal(id); c != s {
			o.t.Fatalf("I11: user %d cache %d, ledger %d", id, c, s)
		}
	}
	ts, err := o.st.ListTransfers(bg, p)
	if err != nil {
		o.t.Fatal(err)
	}
	sum, rows := map[int64]int64{}, map[int64]int{}
	for _, id := range ids {
		tl, _ := o.st.ListTeamLedger(bg, id, p)
		for _, e := range tl {
			if e.TransferID != nil {
				sum[*e.TransferID] += e.AmountMT
				rows[*e.TransferID]++
			}
		}
		ls, _ := o.st.ListLedger(bg, id, p)
		for _, e := range ls {
			if e.TransferID != nil {
				sum[*e.TransferID] += e.AmountMT
				rows[*e.TransferID]++
			}
		}
	}
	for _, tr := range ts {
		if sum[tr.ID] != 0 || rows[tr.ID] != 2 {
			o.t.Fatalf("I8: transfer %+v: rows %d, sum %d", tr, rows[tr.ID], sum[tr.ID])
		}
	}
}

// MGR-6 (A1-A3): Carla assigns to anyone in her tree, at any depth, into own
// tokens or into a sub-manager's team tokens, never more than she has left;
// both sides and the audit row are written.
func TestMGR6_AssignOwnAndTeamAtAnyDepth(t *testing.T) {
	o := newOrg(t, nov)
	if r := o.monthly(o.carla, 800*tok); r.CreditedNowMT != 800*tok {
		t.Fatalf("first amount not credited: %+v", r)
	}
	tr := o.assign(o.carla, o.sam, KindOwn, 50*tok) // depth 2
	if tr.Period != "2026-11" || tr.Direction != store.TransferAssignment || tr.Kind != "own" || tr.ManagerID != o.carla {
		t.Fatalf("transfer %+v", tr)
	}
	if o.bal(o.sam) != 350*tok || o.left(o.carla) != 750*tok {
		t.Fatalf("sam %d, carla left %d", o.bal(o.sam), o.left(o.carla))
	}
	es, _ := o.st.ListLedger(bg, o.sam, "2026-11")
	last := es[len(es)-1]
	if last.Type != "assignment" || last.ActorID == nil || *last.ActorID != o.carla || last.TransferID == nil || *last.TransferID != tr.ID {
		t.Fatalf("sam's row %+v", last)
	}
	if _, err := o.svc.Assign(bg, o.carla, o.ana, KindTeam, 200*tok, "  for the sprint  "); err != nil {
		t.Fatal(err)
	}
	if o.left(o.ana) != 200*tok || o.left(o.carla) != 550*tok {
		t.Fatalf("ana left %d, carla left %d", o.left(o.ana), o.left(o.carla))
	}
	tl, _ := o.st.ListTeamLedger(bg, o.ana, "2026-11")
	if len(tl) != 1 || tl[0].Reason != "for the sprint" || tl[0].Type != "assignment" || *tl[0].ActorID != o.carla {
		t.Fatalf("ana's team row %+v", tl)
	}
	// Ana passes some on to Priya: a sub-manager assigns from what she got.
	o.assign(o.ana, o.priya, KindOwn, 120*tok)
	if o.left(o.ana) != 80*tok || o.bal(o.priya) != 420*tok {
		t.Fatalf("ana left %d, priya %d", o.left(o.ana), o.bal(o.priya))
	}
	audits, _ := o.st.ListAudit(bg, store.AuditFilter{Action: AuditTeamAssignment})
	if len(audits) != 3 || audits[0].Target == "" {
		t.Fatalf("audit rows %+v", audits)
	}
	var after map[string]any
	_ = json.Unmarshal([]byte(audits[len(audits)-1].AfterJSON), &after)
	if after["kind"] == nil || after["transfer_id"] == nil {
		t.Fatalf("audit after %v", after)
	}
	o.invariants()

	var ins *TeamTokensInsufficientError
	if _, err := o.svc.Assign(bg, o.carla, o.dana, KindOwn, 551*tok, ""); !errors.As(err, &ins) || ins.LeftMT != 550*tok {
		t.Fatalf("over the left: %v", err)
	}
	for _, c := range []struct {
		name    string
		m, u    int64
		kind    Kind
		mt      int64
		reason  string
		wantErr error
	}{
		{"to oneself", o.carla, o.carla, KindOwn, tok, "", ErrSelf},
		{"outside the tree", o.carla, o.kai, KindOwn, tok, "", ErrNotInTeam},
		{"above in the chain", o.ana, o.carla, KindTeam, tok, "", ErrNotInTeam},
		{"sibling's team", o.ben, o.priya, KindOwn, tok, "", ErrNotInTeam},
		{"team kind to a developer", o.carla, o.dana, KindTeam, tok, "", ErrKindUnavailable},
		{"own kind to a manager-only user", o.carla, o.ben, KindOwn, tok, "", ErrKindUnavailable},
		{"caller not a manager", o.sam, o.priya, KindOwn, tok, "", ErrNotManager},
		{"zero amount", o.carla, o.dana, KindOwn, 0, "", ErrNotPositive},
		{"bad kind", o.carla, o.dana, Kind("both"), tok, "", ErrBadKind},
		{"reason too long", o.carla, o.dana, KindOwn, tok, strings.Repeat("é", MaxReasonLen+1), ErrReasonTooLong},
	} {
		if _, err := o.svc.Assign(bg, c.m, c.u, c.kind, c.mt, c.reason); !errors.Is(err, c.wantErr) {
			t.Errorf("%s: %v, want %v", c.name, err, c.wantErr)
		}
	}
	// H5: a member who lost every role has neither kind.
	if err := o.st.SetUserRoles(bg, o.dana, nil); err != nil {
		t.Fatal(err)
	}
	for _, k := range []Kind{KindOwn, KindTeam} {
		if _, err := o.svc.Assign(bg, o.carla, o.dana, k, tok, ""); !errors.Is(err, ErrKindUnavailable) {
			t.Errorf("no-role member, %s: %v", k, err)
		}
	}
	o.invariants()
}

// MGR-7: E1, E2, E5, E6 and E8 through the service: the maximum, the
// refusals with their figures, the reason requirement, and where the tokens
// go back to.
func TestMGR7_TakeBackThroughService(t *testing.T) {
	o := newOrg(t, nov)
	o.monthly(o.carla, 800*tok)
	o.monthly(o.ana, 500*tok)
	// E1: Carla assigns 50 to Sam, who has spent nothing, and takes them back.
	o.assign(o.carla, o.sam, KindOwn, 50*tok)
	if _, err := o.svc.TakeBack(bg, o.carla, o.sam, KindOwn, 50*tok, "   ", nil); !errors.Is(err, ErrReasonRequired) {
		t.Fatalf("empty reason: %v", err)
	}
	tr, err := o.takeBack(o.carla, o.sam, KindOwn, 50*tok)
	if err != nil || tr.Direction != store.TransferTakeback || tr.Reason != "rebalancing" {
		t.Fatalf("E1: %+v %v", tr, err)
	}
	if o.bal(o.sam) != 300*tok || o.left(o.carla) != 800*tok {
		t.Fatalf("E1 after: sam %d, carla %d", o.bal(o.sam), o.left(o.carla))
	}
	var nothing *NothingToTakeBackError
	if _, err := o.takeBack(o.carla, o.sam, KindOwn, tok); !errors.As(err, &nothing) || nothing.ReasonCode != ReasonAlreadyTakenBack || nothing.Mode != ModeAssignedOnly {
		t.Fatalf("E1 again: %v", err)
	}
	// E2: allowance spent first.
	o.assign(o.carla, o.sam, KindOwn, 50*tok)
	o.seed(o.sam, "2026-11", TypeDebit, -320*tok)
	var exceeds *ExceedsMaxError
	if _, err := o.takeBack(o.carla, o.sam, KindOwn, 31*tok); !errors.As(err, &exceeds) || exceeds.MaxMT != 30*tok {
		t.Fatalf("E2: %v", err)
	}
	// E5: two managers in one chain; value 1 reaches only one's own share.
	o.assign(o.ana, o.sam, KindOwn, 30*tok) // sam: 30 + 30 = 60
	if _, err := o.takeBack(o.ana, o.sam, KindOwn, 31*tok); !errors.As(err, &exceeds) || exceeds.MaxMT != 30*tok {
		t.Fatalf("E5 ana: %v", err)
	}
	if _, err := o.takeBack(o.carla, o.sam, KindOwn, 50*tok); err != nil { // min(50, 60)
		t.Fatalf("E5 carla: %v", err)
	}
	if _, err := o.takeBack(o.ana, o.sam, KindOwn, 11*tok); !errors.As(err, &exceeds) || exceeds.MaxMT != 10*tok {
		t.Fatalf("E5 ana after carla: %v", err)
	}
	if _, err := o.takeBack(o.ben, o.dana, KindOwn, tok); !errors.Is(err, ErrNotInTeam) {
		t.Fatalf("outside ben's tree: %v", err)
	}
	if _, err := o.takeBack(o.carla, o.dana, KindOwn, tok); !errors.As(err, &nothing) || nothing.ReasonCode != ReasonNeverAssigned {
		t.Fatalf("never assigned: %v", err)
	}
	// Value 2: the whole positive balance, allowance included (E8: Carla
	// assigned 20 first).
	o.assign(o.carla, o.dana, KindOwn, 20*tok)
	o.setMode(ModeAnythingLeft)
	if _, err := o.takeBack(o.carla, o.dana, KindOwn, 321*tok); !errors.As(err, &exceeds) || exceeds.MaxMT != 320*tok || exceeds.Mode != ModeAnythingLeft {
		t.Fatalf("value 2 maximum: %v", err)
	}
	if _, err := o.takeBack(o.carla, o.dana, KindOwn, 100*tok); err != nil {
		t.Fatalf("value 2 take-back: %v", err)
	}
	// E8: the setting switches back; Carla's net to Dana is 20 - 100 = -80.
	seen := ModeAnythingLeft
	o.setMode(ModeAssignedOnly)
	var changed *SettingChangedError
	if _, err := o.svc.TakeBack(bg, o.carla, o.dana, KindOwn, tok, "x", &seen); !errors.As(err, &changed) ||
		changed.Mode != ModeAssignedOnly || changed.MaxMT != 0 || changed.ReasonCode != ReasonAlreadyTakenBack {
		t.Fatalf("E8 setting changed: %v", err)
	}
	// E6: team tokens. Ana: monthly 500, Carla assigns 200, an admin grants 100,
	// Ana assigns 600 on: left 200; Carla's maximum is 200 in both modes, and
	// a seen_mode that differs does not matter for team tokens (R9).
	o.assign(o.carla, o.ana, KindTeam, 200*tok)
	if _, err := o.svc.GrantTeam(bg, o.admin, o.ana, 100*tok, "top-up"); err != nil {
		t.Fatal(err)
	}
	left := o.left(o.ana)
	o.assign(o.ana, o.priya, KindOwn, left-200*tok)
	if o.left(o.ana) != 200*tok {
		t.Fatalf("E6 setup: ana left %d", o.left(o.ana))
	}
	for _, mode := range []Mode{ModeAssignedOnly, ModeAnythingLeft} {
		o.setMode(mode)
		if _, err := o.svc.TakeBack(bg, o.carla, o.ana, KindTeam, 201*tok, "x", &seen); !errors.As(err, &exceeds) || exceeds.MaxMT != 200*tok {
			t.Fatalf("E6 %s: %v", mode, err)
		}
	}
	o.assign(o.ana, o.priya, KindOwn, 150*tok)
	carlaBefore := o.left(o.carla)
	if _, err := o.svc.TakeBack(bg, o.carla, o.ana, KindTeam, 50*tok, "x", &seen); err != nil {
		t.Fatalf("E6 take-back of 50: %v", err)
	}
	if o.left(o.ana) != 0 || o.left(o.carla) != carlaBefore+50*tok {
		t.Fatalf("E6 after: ana %d, carla %d", o.left(o.ana), o.left(o.carla))
	}
	if _, err := o.takeBack(o.carla, o.ana, KindTeam, tok); !errors.As(err, &nothing) || nothing.ReasonCode != ReasonTeamTokensNotFromYou {
		t.Fatalf("E6 nothing left: %v", err)
	}
	audits, _ := o.st.ListAudit(bg, store.AuditFilter{Action: AuditTeamTakeback})
	if len(audits) != 4 {
		t.Fatalf("%d take-back audit rows", len(audits))
	}
	o.invariants()
}

// MGR-7 (E3/E4): an own take-back that brings a balance to zero emits
// balance.overdrawn after the commit, as a grant would.
func TestMGR7_TakeBackEmitsBalanceEvents(t *testing.T) {
	o := newOrg(t, nov)
	o.monthly(o.carla, 800*tok)
	o.assign(o.carla, o.dana, KindOwn, 80*tok)
	o.seed(o.dana, "2026-11", TypeDebit, -300*tok) // 80 left, all from Carla
	o.rec.ev = nil
	if _, err := o.takeBack(o.carla, o.dana, KindOwn, 80*tok); err != nil {
		t.Fatal(err)
	}
	if got := o.rec.types(); len(got) != 2 || got[0] != hourglass.EventBalanceLow || got[1] != hourglass.EventBalanceOverdrawn {
		t.Fatalf("events %v", got)
	}
}

// MGR-7 (E4): a take-back racing a collector debit. Whichever commits first,
// the ledger is right: debit first, the take-back is refused with the new
// maximum; take-back first, the debit leaves the balance at -0.5.
func TestMGR7_E4TakeBackRacingADebit(t *testing.T) {
	setup := func(t *testing.T) (*org, int64) {
		o := newOrg(t, nov)
		o.monthly(o.carla, 800*tok)
		o.assign(o.carla, o.priya, KindOwn, 100*tok)
		o.seed(o.priya, "2026-11", TypeDebit, -320*tok) // bal 80, net 100: max 80
		h, err := o.st.CreateHold(bg, o.setupID(), o.priya, o.clk.Now())
		if err != nil {
			t.Fatal(err)
		}
		return o, h.ID
	}
	debit := func(o *org, hold int64) {
		if err := o.st.Tx(bg, func(tx *store.Tx) error {
			_, err := o.svc.DebitTx(tx, o.priya, hold, 500, o.clk.Now())
			return err
		}); err != nil {
			t.Fatal(err)
		}
	}
	t.Run("debit first", func(t *testing.T) {
		o, hold := setup(t)
		debit(o, hold)
		var exceeds *ExceedsMaxError
		if _, err := o.takeBack(o.carla, o.priya, KindOwn, 80*tok); !errors.As(err, &exceeds) || exceeds.MaxMT != 79500 {
			t.Fatalf("take-back after the debit: %v", err)
		}
		o.invariants()
	})
	t.Run("take-back first", func(t *testing.T) {
		o, hold := setup(t)
		if _, err := o.takeBack(o.carla, o.priya, KindOwn, 80*tok); err != nil {
			t.Fatal(err)
		}
		debit(o, hold)
		if o.bal(o.priya) != -500 {
			t.Fatalf("balance %d, want -500", o.bal(o.priya))
		}
		o.invariants()
	})
	t.Run("in parallel", func(t *testing.T) {
		o, hold := setup(t)
		var wg sync.WaitGroup
		var tbErr error
		wg.Add(2)
		go func() { defer wg.Done(); _, tbErr = o.takeBack(o.carla, o.priya, KindOwn, 80*tok) }()
		go func() { defer wg.Done(); debit(o, hold) }()
		wg.Wait()
		var exceeds *ExceedsMaxError
		switch {
		case tbErr == nil:
			if o.bal(o.priya) != -500 {
				t.Fatalf("take-back won: balance %d, want -500", o.bal(o.priya))
			}
		case errors.As(tbErr, &exceeds) && exceeds.MaxMT == 79500:
			if o.bal(o.priya) != 79500 {
				t.Fatalf("debit won: balance %d", o.bal(o.priya))
			}
		default:
			t.Fatalf("take-back: %v", tbErr)
		}
		o.invariants()
	})
}

func (o *org) setupID() int64 {
	o.t.Helper()
	id, err := o.st.CreateSetup(bg, store.Setup{Name: "lab-" + time.Now().Format("150405.000000000"), Enabled: true})
	if err != nil {
		o.t.Fatal(err)
	}
	return id
}

// MGR-8 (I8): Assign, TakeBack and GrantTeam are atomic. A failure injected
// at the last write (the audit row) or at the own-token ledger row leaves no
// transfer, no team row, no ledger row and no audit row behind.
func TestMGR8_TransfersAtomicUnderFaultInjection(t *testing.T) {
	o := newOrg(t, nov)
	o.monthly(o.carla, 800*tok)
	o.assign(o.carla, o.sam, KindOwn, 50*tok)
	snapshot := func() [5]int64 {
		ts, _ := o.st.ListTransfers(bg, "2026-11")
		tl, _ := o.st.ListTeamLedger(bg, o.carla, "2026-11")
		ta, _ := o.st.ListTeamLedger(bg, o.ana, "2026-11")
		ls, _ := o.st.ListLedger(bg, o.sam, "2026-11")
		au, _ := o.st.ListAudit(bg, store.AuditFilter{Limit: 100000})
		return [5]int64{int64(len(ts)), int64(len(tl) + len(ta)), int64(len(ls)), int64(len(au)), o.cache(o.sam)}
	}
	for _, trig := range []string{
		`CREATE TRIGGER fault BEFORE INSERT ON audit_log BEGIN SELECT RAISE(ABORT, 'injected fault'); END`,
		`CREATE TRIGGER fault BEFORE INSERT ON ledger BEGIN SELECT RAISE(ABORT, 'injected fault'); END`,
		`CREATE TRIGGER fault BEFORE INSERT ON team_token_ledger WHEN NEW.manager_id = ` + strconv.FormatInt(o.ana, 10) + ` BEGIN SELECT RAISE(ABORT, 'injected fault'); END`,
	} {
		if _, err := o.raw.Exec(trig); err != nil {
			t.Fatal(err)
		}
		before := snapshot()
		calls := map[string]func() error{
			"assign own":  func() error { _, err := o.svc.Assign(bg, o.carla, o.sam, KindOwn, tok, ""); return err },
			"assign team": func() error { _, err := o.svc.Assign(bg, o.carla, o.ana, KindTeam, tok, ""); return err },
			"take back":   func() error { _, err := o.takeBack(o.carla, o.sam, KindOwn, tok); return err },
			"grant team":  func() error { _, err := o.svc.GrantTeam(bg, o.admin, o.carla, tok, "x"); return err },
		}
		failed := 0
		for name, call := range calls {
			err := call()
			if err != nil && strings.Contains(err.Error(), "injected fault") {
				failed++
			} else if err != nil {
				t.Fatalf("%s under %q: unexpected %v", name, trig, err)
			}
			if err != nil {
				if got := snapshot(); got != before {
					t.Fatalf("%s under %q left rows behind: %v -> %v", name, trig, before, got)
				}
			} else {
				before = snapshot()
			}
		}
		if failed == 0 {
			t.Fatalf("no call hit the fault %q", trig)
		}
		if _, err := o.raw.Exec(`DROP TRIGGER fault`); err != nil {
			t.Fatal(err)
		}
		o.invariants()
	}
}

// MGR-8 (I7, I8, I11): random sequences of Assign, Take back, team grants,
// monthly amounts, debits and month rollovers keep team tokens at or above
// zero, every transfer balanced, and every balance cache exact.
func TestMGR8_PropertyConservationAndBalances(t *testing.T) {
	for seed := int64(1); seed <= 6; seed++ {
		o := newOrg(t, time.Date(2026, 11, 3, 9, 0, 0, 0, time.UTC))
		r := rand.New(rand.NewSource(seed))
		o.monthly(o.carla, 800*tok)
		o.monthly(o.ana, 300*tok)
		o.monthly(o.ben, 100*tok)
		mgrs := []int64{o.carla, o.ana, o.ben}
		members := map[int64][]int64{
			o.carla: {o.ana, o.ben, o.dana, o.priya, o.sam},
			o.ana:   {o.priya, o.sam},
			o.ben:   {},
		}
		for step := 0; step < 120; step++ {
			m := mgrs[r.Intn(len(mgrs))]
			kind := KindOwn
			if r.Intn(3) == 0 {
				kind = KindTeam
			}
			amt := int64(r.Intn(200)+1) * 100
			switch op := r.Intn(10); {
			case op < 4 && len(members[m]) > 0:
				u := members[m][r.Intn(len(members[m]))]
				_, err := o.svc.Assign(bg, m, u, kind, amt, "")
				var ins *TeamTokensInsufficientError
				if err != nil && !errors.As(err, &ins) && !errors.Is(err, ErrKindUnavailable) {
					t.Fatalf("seed %d step %d assign: %v", seed, step, err)
				}
			case op < 7 && len(members[m]) > 0:
				u := members[m][r.Intn(len(members[m]))]
				_, err := o.svc.TakeBack(bg, m, u, kind, amt, "x", nil)
				var nothing *NothingToTakeBackError
				var exceeds *ExceedsMaxError
				if err != nil && !errors.As(err, &nothing) && !errors.As(err, &exceeds) && !errors.Is(err, ErrKindUnavailable) {
					t.Fatalf("seed %d step %d take back: %v", seed, step, err)
				}
			case op == 7:
				_, err := o.svc.GrantTeam(bg, o.admin, m, amt*[]int64{-1, 1}[r.Intn(2)], "x")
				var ins *TeamTokensInsufficientError
				if err != nil && !errors.As(err, &ins) && !errors.Is(err, ErrZeroAmount) {
					t.Fatalf("seed %d step %d grant: %v", seed, step, err)
				}
			case op == 8:
				o.monthly(m, int64(r.Intn(5))*100*tok)
				if r.Intn(2) == 0 {
					o.setMode([]Mode{ModeAssignedOnly, ModeAnythingLeft}[r.Intn(2)])
				}
			default:
				if r.Intn(4) == 0 {
					o.clk.Advance(time.Duration(r.Intn(20)+1) * 24 * time.Hour)
					if _, err := o.svc.RolloverDue(bg); err != nil {
						t.Fatal(err)
					}
				} else {
					u := []int64{o.ana, o.dana, o.priya, o.sam}[r.Intn(4)]
					o.seed(u, o.svc.CurrentPeriod(), TypeDebit, -amt)
				}
			}
			o.invariants()
		}
	}
}

// MGR-11 (T5): an admin adds to or corrects a manager's team tokens with a
// reason; a manager-only target is fine; a negative grant is capped at what is
// left; audited as ledger.grant with kind team.
func TestMGR11_GrantTeam(t *testing.T) {
	o := newOrg(t, nov)
	if _, err := o.svc.GrantTeam(bg, o.admin, o.ben, 100*tok, " "); !errors.Is(err, ErrReasonRequired) {
		t.Fatalf("no reason: %v", err)
	}
	if _, err := o.svc.GrantTeam(bg, o.admin, o.ben, 0, "x"); !errors.Is(err, ErrZeroAmount) {
		t.Fatalf("zero: %v", err)
	}
	if _, err := o.svc.GrantTeam(bg, o.admin, o.dana, 100*tok, "x"); !errors.Is(err, ErrNotAManager) {
		t.Fatalf("developer: %v", err)
	}
	e, err := o.svc.GrantTeam(bg, o.admin, o.ben, 100*tok, "mistyped amount")
	if err != nil || e.Type != "grant" || *e.ActorID != o.admin || e.Reason != "mistyped amount" || o.left(o.ben) != 100*tok {
		t.Fatalf("grant %+v %v", e, err)
	}
	var ins *TeamTokensInsufficientError
	if _, err := o.svc.GrantTeam(bg, o.admin, o.ben, -101*tok, "x"); !errors.As(err, &ins) || ins.LeftMT != 100*tok {
		t.Fatalf("negative over left: %v", err)
	}
	if _, err := o.svc.GrantTeam(bg, o.admin, o.ben, -100*tok, "correction"); err != nil || o.left(o.ben) != 0 {
		t.Fatalf("negative to zero: %v, left %d", err, o.left(o.ben))
	}
	audits, _ := o.st.ListAudit(bg, store.AuditFilter{Action: AuditGrant})
	if len(audits) != 2 || !strings.Contains(audits[0].AfterJSON, `"kind":"team"`) {
		t.Fatalf("audit %+v", audits)
	}
	if o.bal(o.ben) != 0 || o.cache(o.ben) != 0 {
		t.Fatal("a team grant touched own tokens")
	}
}

// MGR-12: a manager-only user gets no first allowance, and own-token grants
// and resets refuse them; a manager + developer gets the allowance.
func TestMGR12_ManagerOnlyHasNoOwnTokens(t *testing.T) {
	e := newEnv(t, time.UTC, nov)
	admin := e.admin()
	dev := e.user("dev", store.RoleDeveloper)
	e.seed(dev, "2026-11", TypeAllowance, 300*tok) // opens the period
	mgr := e.user("mgr", store.RoleManager)
	both := e.user("both", store.RoleManager, store.RoleDeveloper)
	for _, u := range []int64{mgr, both} {
		if err := e.st.Tx(bg, func(tx *store.Tx) error { return e.svc.EnsureFirstAllowanceTx(tx, u, e.clk.Now()) }); err != nil {
			t.Fatal(err)
		}
	}
	if e.sum(mgr, "2026-11") != 0 || e.sum(both, "2026-11") != 300*tok {
		t.Fatalf("first allowance: manager-only %d, manager + developer %d", e.sum(mgr, "2026-11"), e.sum(both, "2026-11"))
	}
	if _, err := e.svc.Grant(bg, admin, mgr, tok, "x"); !errors.Is(err, ErrNoOwnTokens) {
		t.Fatalf("grant to manager-only: %v", err)
	}
	if _, err := e.svc.Reset(bg, admin, mgr, "x"); !errors.Is(err, ErrNoOwnTokens) {
		t.Fatalf("reset of manager-only: %v", err)
	}
	if _, err := e.svc.Grant(bg, admin, both, tok, "x"); err != nil {
		t.Fatalf("grant to manager + developer: %v", err)
	}
}

// MGR-4 (T2, T6, O3): the first amount is credited at once, later changes
// apply from the next month; removing the role expires what is left and
// deletes the amount; a re-made manager's first amount is credited again,
// also when nothing was left at the removal.
func TestMGR4_FirstCreditAndRoleRemoved(t *testing.T) {
	o := newOrg(t, nov)
	if _, err := o.svc.SetMonthlyTokens(bg, o.admin, o.dana, 100*tok); !errors.Is(err, ErrNotAManager) {
		t.Fatalf("developer: %v", err)
	}
	if _, err := o.svc.SetMonthlyTokens(bg, o.admin, o.ana, -1); !errors.Is(err, ErrNegativeAmount) {
		t.Fatalf("negative: %v", err)
	}
	// Set to 0 first: stored, nothing credited; the first amount above 0 is.
	if r := o.monthly(o.ana, 0); r.CreditedNowMT != 0 || r.BeforeSet {
		t.Fatalf("zero: %+v", r)
	}
	if r := o.monthly(o.ana, 500*tok); r.CreditedNowMT != 500*tok || !r.BeforeSet || r.BeforeMT != 0 {
		t.Fatalf("first amount: %+v", r)
	}
	if r := o.monthly(o.ana, 600*tok); r.CreditedNowMT != 0 || r.BeforeMT != 500*tok {
		t.Fatalf("change: %+v", r)
	}
	if o.left(o.ana) != 500*tok {
		t.Fatalf("left %d", o.left(o.ana))
	}
	tl, _ := o.st.ListTeamLedger(bg, o.ana, "2026-11")
	if len(tl) != 1 || tl[0].Type != "monthly" || tl[0].ActorID == nil || *tl[0].ActorID != o.admin {
		t.Fatalf("first credit row %+v", tl)
	}
	removeRole := func(m int64) (int64, int64) {
		t.Helper()
		var exp, old int64
		if err := o.st.Tx(bg, func(tx *store.Tx) error {
			var err error
			if exp, old, err = o.svc.ExpireTeamTx(tx, m, o.admin, o.clk.Now()); err != nil {
				return err
			}
			return tx.SetUserRoles(bg, m, []string{store.RoleDeveloper})
		}); err != nil {
			t.Fatal(err)
		}
		return exp, old
	}
	o.assign(o.ana, o.priya, KindOwn, 100*tok)
	if exp, old := removeRole(o.ana); exp != 400*tok || old != 600*tok {
		t.Fatalf("T6: expired %d, old amount %d", exp, old)
	}
	if o.left(o.ana) != 0 {
		t.Fatalf("left after removal %d", o.left(o.ana))
	}
	if _, err := o.st.GetMonthlyTokens(bg, o.ana); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("amount row after removal: %v", err)
	}
	if o.bal(o.priya) != 400*tok {
		t.Fatal("the assignment to Priya was touched")
	}
	if err := o.st.SetUserRoles(bg, o.ana, []string{store.RoleDeveloper, store.RoleManager}); err != nil {
		t.Fatal(err)
	}
	if r := o.monthly(o.ana, 300*tok); r.CreditedNowMT != 300*tok || r.BeforeSet {
		t.Fatalf("re-made manager: %+v", r)
	}
	if o.left(o.ana) != 300*tok {
		t.Fatalf("left %d", o.left(o.ana))
	}
	o.invariants()
}

// MGR-4: the zero-left removal case, on its own.
func TestMGR4_FirstCreditAfterRemovalWithNothingLeft(t *testing.T) {
	o := newOrg(t, nov)
	o.monthly(o.ana, 200*tok)
	o.assign(o.ana, o.priya, KindOwn, 200*tok)
	var exp int64
	if err := o.st.Tx(bg, func(tx *store.Tx) error {
		var err error
		exp, _, err = o.svc.ExpireTeamTx(tx, o.ana, o.admin, o.clk.Now())
		return err
	}); err != nil || exp != 0 {
		t.Fatalf("expire: %d %v", exp, err)
	}
	if r := o.monthly(o.ana, 300*tok); r.CreditedNowMT != 300*tok {
		t.Fatalf("re-made manager with nothing left at removal: %+v", r)
	}
	// A manager never credited and removed still writes the 0-token marker row (N1).
	if err := o.st.Tx(bg, func(tx *store.Tx) error { _, _, err := o.svc.ExpireTeamTx(tx, o.ben, o.admin, o.clk.Now()); return err }); err != nil {
		t.Fatal(err)
	}
	if tl, _ := o.st.ListTeamLedger(bg, o.ben, "2026-11"); len(tl) != 1 || tl[0].Type != "expiry" || tl[0].AmountMT != 0 {
		t.Fatalf("rows for a manager never credited: %+v", tl)
	}
}

// MGR-4 (R8): on a fresh install whose first act is setting a manager's
// amount, the last opened period is "", which is not pending: the credit is
// written and opens the period.
func TestMGR4_FirstCreditOnEmptyLedgerOpensPeriod(t *testing.T) {
	e := newEnv(t, time.UTC, nov)
	admin := e.admin()
	m := e.user("m", store.RoleManager)
	if p, _ := e.st.LatestOpenedPeriod(bg); p != "" {
		t.Fatalf("fresh: %q", p)
	}
	r, err := e.svc.SetMonthlyTokens(bg, admin, m, 400*tok)
	if err != nil || r.CreditedNowMT != 400*tok {
		t.Fatalf("%+v %v", r, err)
	}
	if p, _ := e.st.LatestOpenedPeriod(bg); p != "2026-11" {
		t.Fatalf("opened %q", p)
	}
	audits, _ := e.st.ListAudit(bg, store.AuditFilter{Action: AuditTeamMonthly})
	if len(audits) != 1 || !strings.Contains(audits[0].AfterJSON, `"credited_now_mt":400000`) {
		t.Fatalf("audit %+v", audits)
	}
}

// MGR-5 (T1, T3, R11): the rollover expires own and team tokens, gives the
// allowance only to acquirers, refills team tokens to the amount stored at
// rollover time; a re-run writes nothing; missed months replay.
func TestMGR5_RolloverOwnAndTeam(t *testing.T) {
	o := newOrg(t, nov)
	o.monthly(o.carla, 800*tok)
	o.monthly(o.ana, 500*tok)
	o.assign(o.carla, o.sam, KindOwn, 100*tok)
	o.assign(o.carla, o.ana, KindTeam, 200*tok)
	o.monthly(o.carla, 900*tok) // applies from December
	// Ben is manager-only with a debt (R11): it carries every month.
	o.seed(o.ben, "2026-11", TypeGrant, -12*tok)
	o.rec.ev = nil
	o.clk.Set(time.Date(2026, 12, 1, 1, 0, 0, 0, time.UTC))
	closed, err := o.svc.RolloverDue(bg)
	if err != nil || len(closed) != 1 || closed[0] != "2026-11" {
		t.Fatalf("closed %v %v", closed, err)
	}
	if got := o.sum(o.sam, "2026-12"); got != 300*tok {
		t.Fatalf("sam December %d", got)
	}
	if got := o.sum(o.sam, "2026-11"); got != 0 {
		t.Fatalf("sam November not expired: %d", got)
	}
	if es, _ := o.st.ListLedger(bg, o.carla, "2026-12"); len(es) != 0 {
		t.Fatalf("manager-only Carla got own rows: %+v", es)
	}
	if got := o.sum(o.ben, "2026-12"); got != -12*tok {
		t.Fatalf("ben's debt %d", got)
	}
	if left, _ := o.st.TeamTokensLeft(bg, o.carla, "2026-11"); left != 0 {
		t.Fatalf("carla November left %d", left)
	}
	if left, _ := o.st.TeamTokensLeft(bg, o.ana, "2026-11"); left != 0 {
		t.Fatalf("ana November left %d", left)
	}
	if o.left(o.carla) != 900*tok || o.left(o.ana) != 500*tok || o.left(o.ben) != 0 {
		t.Fatalf("December team tokens: carla %d, ana %d, ben %d", o.left(o.carla), o.left(o.ana), o.left(o.ben))
	}
	var users int
	for _, ev := range o.rec.ev {
		if ev.Type == hourglass.EventPeriodClosed {
			users = ev.Data["users"].(int)
		}
	}
	// Own rows: ana, ben, dana, priya, sam, kai; team rows add carla.
	if users != 7 {
		t.Fatalf("period.closed users = %d, want 7", users)
	}
	o.invariants()
	// Re-run: nothing written, no second event.
	o.rec.ev = nil
	if closed, err := o.svc.RolloverDue(bg); err != nil || len(closed) != 0 || len(o.rec.ev) != 0 {
		t.Fatalf("re-run: %v %v %v", closed, err, o.rec.types())
	}
	// Missed months: February 2027 closes December and January in order.
	o.clk.Set(time.Date(2027, 2, 3, 9, 0, 0, 0, time.UTC))
	closed, err = o.svc.RolloverDue(bg)
	if err != nil || len(closed) != 2 || closed[0] != "2026-12" || closed[1] != "2027-01" {
		t.Fatalf("missed months: %v %v", closed, err)
	}
	for _, p := range []string{"2026-12", "2027-01"} {
		if left, _ := o.st.TeamTokensLeft(bg, o.carla, p); left != 0 {
			t.Errorf("carla %s left %d", p, left)
		}
		n, _ := o.st.CountTeamLedger(bg, o.carla, NextPeriod(p), "monthly")
		if n != 1 {
			t.Errorf("carla refills in %s: %d", NextPeriod(p), n)
		}
	}
	if o.left(o.carla) != 900*tok || o.bal(o.sam) != 300*tok || o.bal(o.ben) != -12*tok {
		t.Fatalf("February: carla %d, sam %d, ben %d", o.left(o.carla), o.bal(o.sam), o.bal(o.ben))
	}
	for _, p := range []string{"2026-12", "2027-01", "2027-02"} {
		if n, _ := o.st.CountLedger(bg, o.carla, p, "allowance"); n != 0 {
			t.Errorf("manager-only Carla got an allowance in %s", p)
		}
		if n, _ := o.st.CountLedger(bg, o.ben, p, "allowance"); n != 0 {
			t.Errorf("manager-only Ben got an allowance in %s", p)
		}
	}
	o.invariants()
}

// MGR-5: n counts only people with rows: a period where only a manager-only
// user with nothing left and no amount is a role holder writes nothing and is
// not reported as closed.
func TestMGR5_PeriodClosedCountsOnlyPeopleWithRows(t *testing.T) {
	e := newEnv(t, time.UTC, nov)
	admin := e.admin()
	m := e.user("m", store.RoleManager)
	if _, err := e.svc.SetMonthlyTokens(bg, admin, m, 100*tok); err != nil { // opens November
		t.Fatal(err)
	}
	if _, err := e.svc.SetMonthlyTokens(bg, admin, m, 0); err != nil { // no refill from December
		t.Fatal(err)
	}
	e.clk.Set(time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC))
	closed, err := e.svc.RolloverDue(bg)
	if err != nil || len(closed) != 1 {
		t.Fatalf("November: %v %v", closed, err)
	}
	if got := e.rec.ev[len(e.rec.ev)-1].Data["users"]; got != 1 {
		t.Fatalf("users %v, want 1 (the expiry of the manager's team tokens)", got)
	}
	e.rec.ev = nil
	e.clk.Set(time.Date(2027, 1, 2, 0, 0, 0, 0, time.UTC))
	if closed, err := e.svc.RolloverDue(bg); err != nil || len(closed) != 0 || len(e.rec.ev) != 0 {
		t.Fatalf("nothing to write: %v %v %v", closed, err, e.rec.types())
	}
}

// MGR-5 (R8): two callers (the collector and an inline rollover) at once
// close each period once and emit period.closed once.
func TestMGR5_ConcurrentRolloverEmitsOnce(t *testing.T) {
	o := newOrg(t, nov)
	o.monthly(o.carla, 800*tok)
	o.clk.Set(time.Date(2027, 1, 1, 0, 5, 0, 0, time.UTC))
	o.rec.ev = nil
	var wg sync.WaitGroup
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			var err error
			if i%2 == 0 {
				_, err = o.svc.RolloverDue(bg)
			} else {
				err = o.svc.EnsureRolledOver(bg)
			}
			if err != nil {
				t.Error(err)
			}
		}(i)
	}
	wg.Wait()
	periods := map[any]int{}
	for _, ev := range o.rec.ev {
		if ev.Type == hourglass.EventPeriodClosed {
			periods[ev.Data["period"]]++
		}
	}
	if len(periods) != 2 || periods["2026-11"] != 1 || periods["2026-12"] != 1 {
		t.Fatalf("period.closed events %v", periods)
	}
	if n, _ := o.st.CountTeamLedger(bg, o.carla, "2027-01", "monthly"); n != 1 {
		t.Fatalf("January refills %d", n)
	}
	o.invariants()
}

// MGR-5 (O6, E7): at 00:05 on the 1st, before any poll, a manager's Assign
// first runs the rollover itself and lands in the new month.
func TestMGR5_EnsureRolledOverAtFiveAfterMidnight(t *testing.T) {
	berlin := mustLoc(t, "Europe/Berlin")
	o := newOrgEnv(t, berlin, time.Date(2026, 11, 30, 12, 0, 0, 0, berlin))
	e := o.env
	o.carla = o.active("carla", store.RoleManager)
	o.sam = o.active("sam", store.RoleDeveloper)
	if err := e.st.SetReportingLine(bg, o.sam, o.carla, nil, e.clk.Now()); err != nil {
		t.Fatal(err)
	}
	e.seed(o.sam, "2026-11", TypeAllowance, 300*tok)
	o.monthly(o.carla, 800*tok)
	o.assign(o.carla, o.sam, KindOwn, 50*tok) // Nov 30
	e.clk.Set(time.Date(2026, 12, 1, 0, 5, 0, 0, berlin))
	if err := o.svc.EnsureRolledOver(bg); err != nil {
		t.Fatal(err)
	}
	// E7: on Dec 1, value 1, Carla has nothing to take back from Sam.
	var nothing *NothingToTakeBackError
	if _, err := o.takeBack(o.carla, o.sam, KindOwn, tok); !errors.As(err, &nothing) || nothing.ReasonCode != ReasonNeverAssigned {
		t.Fatalf("E7: %v", err)
	}
	tr := o.assign(o.carla, o.sam, KindOwn, 10*tok)
	if tr.Period != "2026-12" || o.left(o.carla) != 790*tok || o.bal(o.sam) != 310*tok {
		t.Fatalf("after midnight: %+v, carla %d, sam %d", tr, o.left(o.carla), o.bal(o.sam))
	}
	if l, _ := o.st.TeamTokensLeft(bg, o.carla, "2026-11"); l != 0 {
		t.Fatalf("November left %d", l)
	}
}

// MGR-5 (R13): P is read inside the write transaction. An Assign that waits
// for the write lock while the clock crosses midnight writes into the new
// month, after the rollover, never into the closed one.
func TestMGR5_AssignBehindTheLockWritesNewMonth(t *testing.T) {
	o := newOrg(t, time.Date(2026, 11, 30, 23, 59, 0, 0, time.UTC))
	o.monthly(o.carla, 800*tok)
	locked, release := make(chan struct{}), make(chan struct{})
	go func() {
		_ = o.st.Tx(bg, func(tx *store.Tx) error {
			close(locked)
			<-release
			return nil
		})
	}()
	<-locked
	done := make(chan error)
	var tr store.Transfer
	go func() {
		var err error
		tr, err = o.svc.Assign(bg, o.carla, o.sam, KindOwn, 50*tok, "")
		done <- err
	}()
	time.Sleep(200 * time.Millisecond) // let the Assign reach the lock
	o.clk.Set(time.Date(2026, 12, 1, 0, 0, 30, 0, time.UTC))
	close(release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if tr.Period != "2026-12" {
		t.Fatalf("transfer in %s", tr.Period)
	}
	if l, _ := o.st.TeamTokensLeft(bg, o.carla, "2026-11"); l != 0 {
		t.Fatalf("November left %d (the rollover did not close it)", l)
	}
	if o.left(o.carla) != 750*tok || o.bal(o.sam) != 350*tok {
		t.Fatalf("December: carla %d, sam %d", o.left(o.carla), o.bal(o.sam))
	}
	o.invariants()
}

// B6 under both settings: a senior manager can take back from a sub-manager's
// team tokens only the unassigned part of what they assigned into it, also
// when the setting is "anything their team has left".
func TestMGR7_TeamTakeBackIsAssignedOnlyUnderAnythingLeft(t *testing.T) {
	for _, mode := range []Mode{ModeAssignedOnly, ModeAnythingLeft} {
		t.Run(string(mode), func(t *testing.T) {
			o := newOrg(t, nov)
			o.setMode(mode)
			o.monthly(o.carla, 800*tok)
			o.monthly(o.ana, 100*tok)
			o.assign(o.carla, o.ana, KindTeam, 30*tok)
			// Ana has 130 left, 100 of it the admin's.
			var ex *ExceedsMaxError
			if _, err := o.takeBack(o.carla, o.ana, KindTeam, 31*tok); !errors.As(err, &ex) || ex.MaxMT != 30*tok {
				t.Fatalf("take back 31 of 130: %v, want exceeds_max with max 30", err)
			}
			if _, err := o.takeBack(o.carla, o.ana, KindTeam, 30*tok); err != nil {
				t.Fatal(err)
			}
			var no *NothingToTakeBackError
			if _, err := o.takeBack(o.carla, o.ana, KindTeam, 1*tok); !errors.As(err, &no) || no.ReasonCode != ReasonTeamTokensNotFromYou {
				t.Fatalf("take back the admin's: %v", err)
			}
			if o.left(o.ana) != 100*tok {
				t.Errorf("ana left %d", o.left(o.ana))
			}
			o.invariants()
		})
	}
}

// B6 and T6 (D2 of the verification): what a senior manager assigned into a
// sub-manager's team tokens expires with them when the manager role is
// removed. After the role is given back and the admin credits a first amount,
// the senior manager cannot take that amount back, and what they assign
// afterwards can be taken back.
func TestMGR7_TeamTakeBackAfterRoleRemovedAndRestored(t *testing.T) {
	o := newOrg(t, nov)
	o.monthly(o.carla, 800*tok)
	o.assign(o.carla, o.ana, KindTeam, 120*tok)
	if err := o.st.Tx(bg, func(tx *store.Tx) error {
		if err := tx.SetUserRoles(bg, o.ana, []string{store.RoleDeveloper}); err != nil {
			return err
		}
		_, _, err := o.svc.ExpireTeamTx(tx, o.ana, o.admin, o.clk.Now())
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if err := o.st.SetUserRoles(bg, o.ana, []string{store.RoleDeveloper, store.RoleManager}); err != nil {
		t.Fatal(err)
	}
	o.monthly(o.ana, 50*tok)
	var no *NothingToTakeBackError
	if tr, err := o.takeBack(o.carla, o.ana, KindTeam, 50*tok); !errors.As(err, &no) {
		t.Fatalf("Carla took back %d of the admin's fresh credit (transfer %d); her 120 had expired: %v", tr.AmountMT, tr.ID, err)
	}
	if o.left(o.ana) != 50*tok {
		t.Errorf("ana left %d, want 50 unchanged", o.left(o.ana))
	}
	o.assign(o.carla, o.ana, KindTeam, 20*tok)
	var ex *ExceedsMaxError
	if _, err := o.takeBack(o.carla, o.ana, KindTeam, 21*tok); !errors.As(err, &ex) || ex.MaxMT != 20*tok {
		t.Fatalf("take back 21: %v, want exceeds_max with max 20", err)
	}
	if _, err := o.takeBack(o.carla, o.ana, KindTeam, 20*tok); err != nil {
		t.Fatal(err)
	}
	if o.left(o.ana) != 50*tok || o.left(o.carla) != 800*tok-120*tok {
		t.Errorf("ana %d, carla %d", o.left(o.ana), o.left(o.carla))
	}
	o.invariants()
}

// B4 (same fault, own tokens): an admin reset brings a developer's balance to
// the allowance, which removes what a manager assigned before it. Only what
// is assigned after the reset can be taken back, under both settings' own
// rules (anything_left is unaffected: it reads the balance).
func TestMGR7_OwnTakeBackAfterAReset(t *testing.T) {
	o := newOrg(t, nov)
	o.monthly(o.ana, 500*tok)
	o.assign(o.ana, o.priya, KindOwn, 100*tok) // priya 400
	if _, err := o.svc.Reset(bg, o.admin, o.priya, "month start"); err != nil {
		t.Fatal(err)
	}
	if o.bal(o.priya) != 300*tok {
		t.Fatalf("priya after reset %d", o.bal(o.priya))
	}
	var no *NothingToTakeBackError
	if _, err := o.takeBack(o.ana, o.priya, KindOwn, 1*tok); !errors.As(err, &no) {
		t.Fatalf("take back after a reset: %v", err)
	}
	o.assign(o.ana, o.priya, KindOwn, 40*tok)
	var ex *ExceedsMaxError
	if _, err := o.takeBack(o.ana, o.priya, KindOwn, 41*tok); !errors.As(err, &ex) || ex.MaxMT != 40*tok {
		t.Fatalf("take back 41: %v", err)
	}
	if _, err := o.takeBack(o.ana, o.priya, KindOwn, 40*tok); err != nil {
		t.Fatal(err)
	}
	o.setMode(ModeAnythingLeft)
	if _, err := o.takeBack(o.ana, o.priya, KindOwn, 300*tok); err != nil {
		t.Fatalf("anything_left reads the balance: %v", err)
	}
	o.invariants()
}

// N1 (B6, T6): Ana has no monthly amount and passes on everything Carla
// assigned to her, so nothing is left when her role is removed. The removal
// must still end Carla's assignment: after the role is restored and the admin
// credits her 50, Carla cannot take them back. Only what Carla assigns after
// the removal can be, and the figure shown equals what the write allows.
func TestMGR7_TeamTakeBackAfterRemovalWithNothingLeft(t *testing.T) {
	for _, withMonthly := range []bool{false, true} {
		o := newOrg(t, nov)
		o.monthly(o.carla, 800*tok)
		if withMonthly {
			o.monthly(o.ana, 10*tok)
		}
		o.assign(o.carla, o.ana, KindTeam, 120*tok)
		o.assign(o.ana, o.priya, KindOwn, o.left(o.ana)) // everything passed on
		if o.left(o.ana) != 0 {
			t.Fatalf("left %d", o.left(o.ana))
		}
		if err := o.st.Tx(bg, func(tx *store.Tx) error {
			if err := tx.SetUserRoles(bg, o.ana, []string{store.RoleDeveloper}); err != nil {
				return err
			}
			_, _, err := o.svc.ExpireTeamTx(tx, o.ana, o.admin, o.clk.Now())
			return err
		}); err != nil {
			t.Fatal(err)
		}
		if err := o.st.SetUserRoles(bg, o.ana, []string{store.RoleDeveloper, store.RoleManager}); err != nil {
			t.Fatal(err)
		}
		o.monthly(o.ana, 50*tok)
		var no *NothingToTakeBackError
		if tr, err := o.takeBack(o.carla, o.ana, KindTeam, 50*tok); !errors.As(err, &no) {
			t.Fatalf("withMonthly=%v: Carla took back %d of the admin's fresh credit: %v", withMonthly, tr.AmountMT, err)
		}
		// Assign again: only this one can be taken back.
		o.assign(o.carla, o.ana, KindTeam, 30*tok)
		var ex *ExceedsMaxError
		if _, err := o.takeBack(o.carla, o.ana, KindTeam, 31*tok); !errors.As(err, &ex) || ex.MaxMT != 30*tok {
			t.Fatalf("withMonthly=%v: take back 31: %v, want exceeds_max with max 30", withMonthly, err)
		}
		if _, err := o.takeBack(o.carla, o.ana, KindTeam, 30*tok); err != nil {
			t.Fatal(err)
		}
		if _, err := o.takeBack(o.carla, o.ana, KindTeam, 1*tok); !errors.As(err, &no) {
			t.Fatalf("withMonthly=%v: take back after the second assignment is gone: %v", withMonthly, err)
		}
		o.invariants()
	}
}
