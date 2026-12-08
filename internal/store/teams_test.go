// SPDX-License-Identifier: MIT

package store

import (
	"errors"
	"fmt"
	"reflect"
	"testing"
	"time"
)

// MGR-8: AppendLedger writes and reads back transfer_id; the balance cache
// counts the row like any other.
func TestMGR8_AppendLedgerWithTransferID(t *testing.T) {
	s := openTemp(t)
	m, u := newUser(t, s, "m"), newUser(t, s, "u")
	must(s.AppendLedger(ctx, LedgerEntry{UserID: u.ID, Period: "2026-11", Type: "allowance", AmountMT: 300000}, "2026-11", t0))
	tr := must(s.InsertTransfer(ctx, Transfer{Period: "2026-11", Direction: TransferAssignment, Kind: KindOwn,
		ManagerID: m.ID, UserID: u.ID, AmountMT: 50000, Reason: "help"}, t0))
	if tr.ID == 0 || tr.Reason != "help" || tr.Kind != KindOwn || !tr.CreatedAt.Equal(t0) {
		t.Fatalf("transfer %+v", tr)
	}
	actor := m.ID
	e := must(s.AppendLedger(ctx, LedgerEntry{UserID: u.ID, Period: "2026-11", Type: "assignment", AmountMT: 50000,
		ActorID: &actor, Reason: "help", TransferID: &tr.ID}, "2026-11", t0))
	if e.TransferID == nil || *e.TransferID != tr.ID {
		t.Fatalf("appended entry %+v", e)
	}
	es := must(s.ListLedger(ctx, u.ID, "2026-11"))
	if len(es) != 2 || es[0].TransferID != nil || es[1].TransferID == nil || *es[1].TransferID != tr.ID {
		t.Fatalf("listed %+v", es)
	}
	if got := must(s.GetUser(ctx, u.ID)).BalanceMT; got != 350000 {
		t.Fatalf("balance cache %d", got)
	}
	// A grant row cannot carry a transfer.
	if _, err := s.AppendLedger(ctx, LedgerEntry{UserID: u.ID, Period: "2026-11", Type: "grant", AmountMT: 1,
		TransferID: &tr.ID}, "2026-11", t0); err == nil {
		t.Fatal("grant with a transfer_id accepted")
	}
}

func chain(t *testing.T, s *Store, n int) []User {
	t.Helper()
	us := make([]User, n)
	for i := range us {
		us[i] = newUser(t, s, fmt.Sprintf("c%02d", i))
		if i > 0 {
			if err := s.CheckPlacement(ctx, us[i].ID, us[i-1].ID); err != nil {
				t.Fatalf("placing %d: %v", i, err)
			}
			must(0, s.SetReportingLine(ctx, us[i].ID, us[i-1].ID, nil, t0))
		}
	}
	return us
}

// MGR-2 (H2, H3, I4, I5, R7): the down and up walks, the cycle check and the
// depth cap; a cycle planted by hand still terminates.
func TestMGR2_TeamWalksCycleAndDepth(t *testing.T) {
	s := openTemp(t)
	// carla -> ana -> priya, carla -> ben, ana -> sam
	carla, ana, ben, priya, sam, kai := newUser(t, s, "carla"), newUser(t, s, "ana"), newUser(t, s, "ben"),
		newUser(t, s, "priya"), newUser(t, s, "sam"), newUser(t, s, "kai")
	for _, l := range [][2]User{{ana, carla}, {ben, carla}, {priya, ana}, {sam, ana}} {
		if err := s.CheckPlacement(ctx, l[0].ID, l[1].ID); err != nil {
			t.Fatal(err)
		}
		must(0, s.SetReportingLine(ctx, l[0].ID, l[1].ID, &carla.ID, t0))
	}
	team := must(s.TeamDown(ctx, carla.ID))
	want := []TeamRow{{ana.ID, carla.ID, 1}, {ben.ID, carla.ID, 1}, {priya.ID, ana.ID, 2}, {sam.ID, ana.ID, 2}}
	if !reflect.DeepEqual(team, want) {
		t.Fatalf("team(carla) = %+v, want %+v", team, want)
	}
	for _, c := range []struct {
		m, u User
		in   bool
	}{{carla, priya, true}, {ana, sam, true}, {ben, priya, false}, {ana, carla, false}, {carla, kai, false}, {carla, carla, false}} {
		if got := must(s.InTeam(ctx, c.m.ID, c.u.ID)); got != c.in {
			t.Errorf("InTeam(%s, %s) = %v", c.m.Name, c.u.Name, got)
		}
	}
	if up := must(s.ChainUp(ctx, priya.ID)); !reflect.DeepEqual(up, []int64{ana.ID, carla.ID}) {
		t.Errorf("ChainUp(priya) = %v", up)
	}
	if h := must(s.TeamHeight(ctx, carla.ID)); h != 2 {
		t.Errorf("height(carla) = %d", h)
	}
	if n := must(s.CountDirectReports(ctx, ana.ID)); n != 2 {
		t.Errorf("direct reports of ana = %d", n)
	}
	// Cycles: carla under priya (her own team), anyone under themselves.
	if err := s.CheckPlacement(ctx, carla.ID, priya.ID); !errors.Is(err, ErrHierarchyCycle) {
		t.Errorf("carla under priya: %v", err)
	}
	if err := s.CheckPlacement(ctx, ana.ID, ana.ID); !errors.Is(err, ErrHierarchyCycle) {
		t.Errorf("ana under ana: %v", err)
	}
	// Moving priya to ben is fine.
	if err := s.CheckPlacement(ctx, priya.ID, ben.ID); err != nil {
		t.Errorf("priya under ben: %v", err)
	}
	l := must(s.GetReportingLine(ctx, priya.ID))
	if l.ManagerID != ana.ID || l.CreatedBy == nil || *l.CreatedBy != carla.ID {
		t.Errorf("line %+v", l)
	}
	if ok := must(s.DeleteReportingLine(ctx, priya.ID)); !ok {
		t.Error("delete reported no line")
	}
	if _, err := s.GetReportingLine(ctx, priya.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("line after delete: %v", err)
	}
	if n := len(must(s.ListReportingLines(ctx))); n != 3 {
		t.Errorf("%d lines", n)
	}
}

// MGR-2 (R7): a chain of 63 lines is allowed, the 64th is refused, also when
// it comes from attaching a subtree; a cycle written directly still lets the
// walks terminate.
func TestMGR2_ChainCappedAt63AndPlantedCycleTerminates(t *testing.T) {
	s := openTemp(t)
	us := chain(t, s, MaxChainLength+1) // 64 people, 63 lines
	extra := newUser(t, s, "extra")
	if err := s.CheckPlacement(ctx, extra.ID, us[len(us)-1].ID); !errors.Is(err, ErrHierarchyTooDeep) {
		t.Fatalf("64th line: %v", err)
	}
	if err := s.CheckPlacement(ctx, extra.ID, us[len(us)-2].ID); err != nil {
		t.Fatalf("branch at depth 63: %v", err)
	}
	// A subtree of height 1 under the 63rd person would make 64 lines.
	sub, leaf := newUser(t, s, "sub"), newUser(t, s, "leaf")
	must(0, s.SetReportingLine(ctx, leaf.ID, sub.ID, nil, t0))
	if err := s.CheckPlacement(ctx, sub.ID, us[len(us)-2].ID); !errors.Is(err, ErrHierarchyTooDeep) {
		t.Fatalf("subtree: %v", err)
	}
	if n := len(must(s.TeamDown(ctx, us[0].ID))); n != MaxChainLength {
		t.Fatalf("team of the root has %d members", n)
	}
	if !must(s.InTeam(ctx, us[0].ID, us[len(us)-1].ID)) {
		t.Fatal("the deepest member is not in the root's team")
	}
	// Plant a cycle a -> b -> a directly (no check runs).
	a, b := newUser(t, s, "cyc-a"), newUser(t, s, "cyc-b")
	must(0, s.SetReportingLine(ctx, a.ID, b.ID, nil, t0))
	must(0, s.SetReportingLine(ctx, b.ID, a.ID, nil, t0))
	done := make(chan struct{})
	go func() {
		defer close(done)
		_, _ = s.TeamDown(ctx, a.ID)
		_, _ = s.InTeam(ctx, a.ID, extra.ID)
		_, _ = s.TeamHeight(ctx, a.ID)
		_ = s.CheckPlacement(ctx, extra.ID, a.ID)
	}()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("walks over a planted cycle did not terminate")
	}
	if up := must(s.ChainUp(ctx, a.ID)); len(up) != walkCap {
		t.Fatalf("chain up over a cycle has %d entries, want the cap %d", len(up), walkCap)
	}
}

// MGR-9: per-day debits from one statement with the day starts as a VALUES
// list, exact in a half-hour zone (Asia/Kolkata, +05:30).
func TestMGR9_DailyLedgerDebitsHalfHourZone(t *testing.T) {
	loc, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		t.Skipf("tzdata unavailable: %v", err)
	}
	s := openTemp(t)
	a, b := newUser(t, s, "a"), newUser(t, s, "b")
	day := func(d int) DayRange {
		start := time.Date(2026, 12, d, 0, 0, 0, 0, loc)
		return DayRange{Day: start.Format(time.DateOnly), Start: start, End: start.AddDate(0, 0, 1)}
	}
	days := []DayRange{day(1), day(2), day(3)}
	debit := func(u User, at time.Time, mt int64) {
		must(s.sqldb.Exec(`INSERT INTO ledger (user_id, period, type, amount_mt, created_at) VALUES (?, '2026-12', 'debit', ?, ?)`,
			u.ID, -mt, FormatTime(at)))
	}
	// 2026-12-01 23:59 local = 18:29 UTC; 2026-12-02 00:00 local = 18:30 UTC.
	debit(a, time.Date(2026, 12, 1, 18, 29, 59, 0, time.UTC), 100)
	debit(a, time.Date(2026, 12, 1, 18, 30, 0, 0, time.UTC), 200)
	debit(a, time.Date(2026, 12, 2, 18, 29, 0, 0, time.UTC), 300)
	debit(b, time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC), 7)
	debit(b, time.Date(2026, 11, 30, 18, 29, 0, 0, time.UTC), 1000) // 2026-11-30 23:59 local: before day 1
	must(s.sqldb.Exec(`INSERT INTO ledger (user_id, period, type, amount_mt, created_at) VALUES (?, '2026-12', 'grant', 5, ?)`,
		a.ID, FormatTime(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))))
	before := s.StatementCount()
	got := must(s.DailyLedgerDebits(ctx, "2026-12", days, []int64{a.ID, b.ID}))
	if n := s.StatementCount() - before; n != 1 {
		t.Errorf("%d statements, want 1", n)
	}
	want := []UserDayDebit{{a.ID, "2026-12-01", 100}, {a.ID, "2026-12-02", 500}, {b.ID, "2026-12-03", 7}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("per-day debits %+v, want %+v", got, want)
	}
}

// MGR-9: the last-24-hours debits of many users in one statement.
func TestMGR9_SumDebitsSinceByUser(t *testing.T) {
	s := openTemp(t)
	a, b, c := newUser(t, s, "a"), newUser(t, s, "b"), newUser(t, s, "c")
	for i, u := range []User{a, b} {
		h := must(s.CreateHold(ctx, newSetup(t, s, fmt.Sprintf("lab-%d", i)), u.ID, t0))
		for j, mt := range []int64{10, 20} {
			must(s.InsertUsageSample(ctx, UsageSample{HoldID: h.ID, PolledAt: t0.Add(time.Duration(j) * time.Hour), Weight: 1,
				Pressure: 0, Multiplier: 1, DebitMT: mt * int64(i+1), Reason: "r"}))
		}
	}
	got := must(s.SumDebitsSinceByUser(ctx, []int64{a.ID, b.ID, c.ID}, t0.Add(30*time.Minute)))
	if want := map[int64]int64{a.ID: 20, b.ID: 40}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for _, u := range []User{a, b} {
		if one := must(s.SumDebitsSince(ctx, u.ID, t0.Add(30*time.Minute))); one != got[u.ID] {
			t.Errorf("user %d: grouped %d, single %d", u.ID, got[u.ID], one)
		}
	}
}

// MGR-12: CountOverdrawn counts acquirers only; a manager-only user with a
// ledger and a balance of 0 is not overdrawn.
func TestMGR12_CountOverdrawnIgnoresManagerOnly(t *testing.T) {
	s := openTemp(t)
	mgr, dev, both := newUser(t, s, "mgr"), newUser(t, s, "dev"), newUser(t, s, "both")
	must(0, s.SetUserRoles(ctx, mgr.ID, []string{RoleManager}))
	must(0, s.SetUserRoles(ctx, dev.ID, []string{RoleDeveloper}))
	must(0, s.SetUserRoles(ctx, both.ID, []string{RoleManager, RoleDeveloper}))
	for _, u := range []User{mgr, dev, both} {
		must(s.AppendLedger(ctx, LedgerEntry{UserID: u.ID, Period: "2026-11", Type: "allowance", AmountMT: 300000}, "2026-11", t0))
		must(s.AppendLedger(ctx, LedgerEntry{UserID: u.ID, Period: "2026-11", Type: "debit", AmountMT: -300000}, "2026-11", t0))
	}
	if n := must(s.CountOverdrawn(ctx)); n != 2 {
		t.Fatalf("CountOverdrawn = %d, want 2 (dev and both, not the manager-only user)", n)
	}
	if !IsAcquirer([]string{RoleManager, RoleAdmin}) || IsAcquirer([]string{RoleManager}) || IsAcquirer(nil) {
		t.Fatal("IsAcquirer")
	}
}

// MGR-5: the last opened period is the newer of the newest allowance and the
// newest monthly team row; "" when neither exists.
func TestMGR5_LatestOpenedPeriod(t *testing.T) {
	s := openTemp(t)
	m, u := newUser(t, s, "m"), newUser(t, s, "u")
	if p := must(s.LatestOpenedPeriod(ctx)); p != "" {
		t.Fatalf("empty: %q", p)
	}
	must(s.AppendTeamLedger(ctx, TeamLedgerEntry{ManagerID: m.ID, Period: "2026-10", Type: TeamMonthly, AmountMT: 1}, t0))
	if p := must(s.LatestOpenedPeriod(ctx)); p != "2026-10" {
		t.Fatalf("team only: %q", p)
	}
	must(s.AppendLedger(ctx, LedgerEntry{UserID: u.ID, Period: "2026-11", Type: "allowance", AmountMT: 1}, "2026-11", t0))
	if p := must(s.LatestOpenedPeriod(ctx)); p != "2026-11" {
		t.Fatalf("allowance newer: %q", p)
	}
	// A grant or an expiry does not open a period.
	must(s.AppendTeamLedger(ctx, TeamLedgerEntry{ManagerID: m.ID, Period: "2026-12", Type: TeamGrant, AmountMT: 1}, t0))
	must(s.AppendLedger(ctx, LedgerEntry{UserID: u.ID, Period: "2026-12", Type: "grant", AmountMT: 1}, "2026-11", t0))
	if p := must(s.LatestOpenedPeriod(ctx)); p != "2026-11" {
		t.Fatalf("after grants: %q", p)
	}
	must(s.AppendTeamLedger(ctx, TeamLedgerEntry{ManagerID: m.ID, Period: "2026-12", Type: TeamMonthly, AmountMT: 1}, t0))
	if p := must(s.LatestOpenedPeriod(ctx)); p != "2026-12" {
		t.Fatalf("team newer: %q", p)
	}
}

// MGR-4 (O3): CreditsNow is true for a manager never credited, false after a
// credit, true again after a role-removal expiry in the same period, false
// after the re-made manager's credit; the left sum is 300 at the end.
func TestMGR4_CreditsNowSequence(t *testing.T) {
	s := openTemp(t)
	m := newUser(t, s, "m")
	p := "2026-12"
	step := func(want bool, what string) {
		t.Helper()
		if got := must(s.CreditsNow(ctx, m.ID, p)); got != want {
			t.Fatalf("%s: CreditsNow = %v, want %v", what, got, want)
		}
	}
	step(true, "never a manager")
	must(s.AppendTeamLedger(ctx, TeamLedgerEntry{ManagerID: m.ID, Period: p, Type: TeamMonthly, AmountMT: 500000}, t0))
	step(false, "after a first credit")
	must(s.AppendTeamLedger(ctx, TeamLedgerEntry{ManagerID: m.ID, Period: p, Type: TeamExpiry, AmountMT: -500000}, t0))
	step(true, "after a role-removal expiry")
	must(s.AppendTeamLedger(ctx, TeamLedgerEntry{ManagerID: m.ID, Period: p, Type: TeamMonthly, AmountMT: 300000}, t0))
	step(false, "after the re-made manager's credit")
	if left := must(s.TeamTokensLeft(ctx, m.ID, p)); left != 300000 {
		t.Fatalf("left %d", left)
	}
	// A month-end expiry is written in the closing period: it does not count.
	must(s.AppendTeamLedger(ctx, TeamLedgerEntry{ManagerID: m.ID, Period: "2026-11", Type: TeamExpiry, AmountMT: -1}, t0))
	step(false, "after an expiry in another period")
}

// MGR-4, MGR-7, MGR-8: monthly amounts, grouped team-ledger and transfer sums,
// and net(M, U, kind).
func TestMGR8_MonthlyAmountsAndGroupedSums(t *testing.T) {
	s := openTemp(t)
	carla, ana, ben, priya := newUser(t, s, "carla"), newUser(t, s, "ana"), newUser(t, s, "ben"), newUser(t, s, "priya")
	must(0, s.SetUserRoles(ctx, carla.ID, []string{RoleManager}))
	must(0, s.SetUserRoles(ctx, ana.ID, []string{RoleManager, RoleDeveloper}))
	must(0, s.SetUserRoles(ctx, ben.ID, []string{RoleDeveloper})) // amount set, role gone: no refill
	must(0, s.UpsertMonthlyTokens(ctx, carla.ID, 800000, &ben.ID, t0))
	must(0, s.UpsertMonthlyTokens(ctx, ana.ID, 0, nil, t0))
	must(0, s.UpsertMonthlyTokens(ctx, ben.ID, 300000, nil, t0))
	must(0, s.UpsertMonthlyTokens(ctx, ana.ID, 500000, nil, t0.Add(time.Hour)))
	if m := must(s.GetMonthlyTokens(ctx, ana.ID)); m.AmountMT != 500000 || !m.UpdatedAt.Equal(t0.Add(time.Hour)) {
		t.Fatalf("ana %+v", m)
	}
	if _, err := s.GetMonthlyTokens(ctx, priya.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("priya: %v", err)
	}
	if n := len(must(s.ListMonthlyTokens(ctx, []int64{carla.ID, priya.ID}))); n != 1 {
		t.Fatalf("ListMonthlyTokens: %d", n)
	}
	refill := must(s.RefillAmounts(ctx))
	if len(refill) != 2 || refill[0].UserID != carla.ID || refill[1].UserID != ana.ID {
		t.Fatalf("RefillAmounts %+v", refill)
	}
	if ok := must(s.DeleteMonthlyTokens(ctx, ben.ID)); !ok {
		t.Fatal("delete")
	}
	p := "2026-12"
	assign := func(m, u User, kind string, mt int64) {
		dir, reason := TransferAssignment, ""
		if mt < 0 {
			dir, reason, mt = TransferTakeback, "back", -mt
		}
		must(s.InsertTransfer(ctx, Transfer{Period: p, Direction: dir, Kind: kind, ManagerID: m.ID, UserID: u.ID, AmountMT: mt, Reason: reason}, t0))
	}
	assign(carla, priya, KindOwn, 50000)
	assign(carla, priya, KindOwn, -20000)
	assign(ana, priya, KindOwn, 30000)
	assign(carla, ana, KindTeam, 200000)
	if net, assigned := must2(s.TransferNet(ctx, p, carla.ID, priya.ID, KindOwn)); net != 30000 || !assigned {
		t.Errorf("net carla->priya %d %v", net, assigned)
	}
	if net, assigned := must2(s.TransferNet(ctx, p, carla.ID, priya.ID, KindTeam)); net != 0 || assigned {
		t.Errorf("net carla->priya team %d %v", net, assigned)
	}
	if net, assigned := must2(s.TransferNet(ctx, "2026-11", carla.ID, priya.ID, KindOwn)); net != 0 || assigned {
		t.Errorf("net in another period %d %v", net, assigned)
	}
	sums := must(s.TransferSums(ctx, p, []int64{priya.ID, ana.ID}))
	if len(sums) != 4 {
		t.Fatalf("TransferSums %+v", sums)
	}
	for _, e := range []TeamLedgerEntry{
		{ManagerID: carla.ID, Period: p, Type: TeamMonthly, AmountMT: 800000},
		{ManagerID: carla.ID, Period: p, Type: TeamGrant, AmountMT: 100000},
		{ManagerID: carla.ID, Period: p, Type: TeamGrant, AmountMT: -50000},
		{ManagerID: ana.ID, Period: p, Type: TeamMonthly, AmountMT: 500000},
		{ManagerID: ana.ID, Period: "2026-11", Type: TeamMonthly, AmountMT: 1},
	} {
		must(s.AppendTeamLedger(ctx, e, t0))
	}
	got := must(s.TeamLedgerSums(ctx, p, []int64{carla.ID, ana.ID}))
	want := []TeamLedgerSum{{carla.ID, TeamGrant, 50000}, {carla.ID, TeamMonthly, 800000}, {ana.ID, TeamMonthly, 500000}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("TeamLedgerSums %+v", got)
	}
	closing := must(s.TeamClosingBalances(ctx, p))
	if !reflect.DeepEqual(closing, []TeamLedgerSum{{ManagerID: carla.ID, AmountMT: 850000}, {ManagerID: ana.ID, AmountMT: 500000}}) {
		t.Fatalf("TeamClosingBalances %+v", closing)
	}
	if n := must(s.CountTeamLedger(ctx, carla.ID, p, TeamGrant)); n != 2 {
		t.Fatalf("CountTeamLedger %d", n)
	}
	if n := len(must(s.ListTeamLedger(ctx, carla.ID, p))); n != 3 {
		t.Fatalf("ListTeamLedger %d", n)
	}
	if n := len(must(s.UsersWithRole(ctx, RoleManager))); n != 2 {
		t.Fatalf("UsersWithRole %d", n)
	}
}

func must2[A, B any](a A, b B, err error) (A, B) {
	if err != nil {
		panic(err)
	}
	return a, b
}
