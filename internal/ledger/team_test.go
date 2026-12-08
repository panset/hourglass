// SPDX-License-Identifier: MIT

package ledger

import (
	"reflect"
	"testing"
	"time"
)

// MGR-7: the take-back formula and reason codes for the worked examples E1-E8
// of the design (section 5.2). Whole tokens in the comments; milli-tokens in
// the table.
func TestMGR7_TakeBackMaxAndReasonWorkedExamples(t *testing.T) {
	const tk = 1000
	v1, v2 := ModeAssignedOnly, ModeAnythingLeft
	for _, c := range []struct {
		name     string
		kind     Kind
		mode     Mode
		assigned bool
		net, bal int64
		max      int64
		code     string
	}{
		{"E1 assigned 50, nothing spent", KindOwn, v1, true, 50 * tk, 350 * tk, 50 * tk, ""},
		{"E1 after taking the 50 back", KindOwn, v1, true, 0, 300 * tk, 0, ReasonAlreadyTakenBack},
		{"E2 allowance spent first, value 1", KindOwn, v1, true, 50 * tk, 30 * tk, 30 * tk, ""},
		{"E2 value 2", KindOwn, v2, true, 50 * tk, 30 * tk, 30 * tk, ""},
		{"E3 negative balance, value 1", KindOwn, v1, true, 80 * tk, -12 * tk, 0, ReasonAssignedSpent},
		{"E3 negative balance, value 2", KindOwn, v2, true, 80 * tk, -12 * tk, 0, ReasonNoBalance},
		{"E4 when the dialog opened", KindOwn, v1, true, 100 * tk, 80 * tk, 80 * tk, ""},
		{"E4 after a debit of 0.5", KindOwn, v1, true, 100 * tk, 79500, 79500, ""},
		{"E5 Carla, value 1", KindOwn, v1, true, 50 * tk, 70 * tk, 50 * tk, ""},
		{"E5 Ana, value 1", KindOwn, v1, true, 30 * tk, 70 * tk, 30 * tk, ""},
		{"E5 Ana after Carla took 50", KindOwn, v1, true, 30 * tk, 20 * tk, 20 * tk, ""},
		{"E5 Carla assigned nothing", KindOwn, v1, false, 0, 70 * tk, 0, ReasonNeverAssigned},
		{"E5 value 2, either manager", KindOwn, v2, false, 0, 70 * tk, 70 * tk, ""},
		{"E6 team tokens, value 1", KindTeam, v1, true, 200 * tk, 200 * tk, 200 * tk, ""},
		{"E6 team tokens, value 2", KindTeam, v2, true, 200 * tk, 200 * tk, 200 * tk, ""},
		{"E6 after Ana assigned 150 more", KindTeam, v2, true, 200 * tk, 50 * tk, 50 * tk, ""},
		{"E6 nothing from you", KindTeam, v2, false, 0, 500 * tk, 0, ReasonTeamTokensNotFromYou},
		{"E6 nothing left", KindTeam, v1, true, 200 * tk, 0, 0, ReasonTeamTokensNotFromYou},
		{"E7 Dec 1, value 1", KindOwn, v1, false, 0, 300 * tk, 0, ReasonNeverAssigned},
		{"E7 Dec 1, value 2", KindOwn, v2, false, 0, 300 * tk, 300 * tk, ""},
		{"E8 net -80 after the switch to value 1", KindOwn, v1, true, -80 * tk, 300 * tk, 0, ReasonAlreadyTakenBack},
		{"E8 under value 2 before the switch", KindOwn, v2, true, -80 * tk, 300 * tk, 300 * tk, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := TakeBackMax(c.kind, c.mode, c.net, c.bal); got != c.max {
				t.Errorf("TakeBackMax = %d, want %d", got, c.max)
			}
			if got := TakeBackReason(c.kind, c.mode, c.assigned, c.net, c.bal); got != c.code {
				t.Errorf("TakeBackReason = %q, want %q", got, c.code)
			}
		})
	}
}

// MGR-5 (T3): expiry when something is left (never a carryover), refill only
// for an amount above zero.
func TestMGR5_TeamRolloverPure(t *testing.T) {
	at := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	got := TeamRollover(7, 500, 800, "2026-11", "2026-12", at)
	want := []TeamEntry{
		{ManagerID: 7, Period: "2026-11", Type: TeamExpiry, AmountMT: -500, CreatedAt: at},
		{ManagerID: 7, Period: "2026-12", Type: TeamMonthly, AmountMT: 800, CreatedAt: at},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v", got)
	}
	if got := TeamRollover(7, 0, 0, "2026-11", "2026-12", at); len(got) != 0 {
		t.Fatalf("nothing left, no amount: %+v", got)
	}
	if got := TeamRollover(7, -5, 0, "2026-11", "2026-12", at); len(got) != 0 {
		t.Fatalf("negative closing gives no carryover: %+v", got)
	}
}

// MGR-8: the entry types and kinds.
func TestMGR8_TypesAndKinds(t *testing.T) {
	for _, ty := range []EntryType{TypeAssignment, TypeTakeback} {
		if !ty.Valid() {
			t.Errorf("%q not valid", ty)
		}
	}
	for _, ty := range []TeamEntryType{TeamMonthly, TeamGrant, TeamAssignment, TeamTakeback, TeamExpiry} {
		if !ty.Valid() {
			t.Errorf("%q not valid", ty)
		}
	}
	if TeamEntryType("allowance").Valid() || Kind("both").Valid() || !KindOwn.Valid() || !KindTeam.Valid() {
		t.Error("validity")
	}
}
