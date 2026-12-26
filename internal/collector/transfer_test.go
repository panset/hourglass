// SPDX-License-Identifier: MIT

package collector

import (
	"errors"
	"testing"
	"time"

	"github.com/panset/hourglass/internal/store"
	"github.com/panset/hourglass/pkg/hourglass"
)

func transferLab(t *testing.T) (*env, store.Hold, int64) {
	t.Helper()
	e := newEnv(t, true)
	sender, recipient := e.user("sender"), e.user("recipient")
	for _, id := range []int64{sender, recipient} {
		if err := e.st.SetUserStatus(bg, id, store.StatusActive); err != nil {
			t.Fatal(err)
		}
		e.allowance(id)
	}
	e.rules("", 4) // 333 milli-tokens for five minutes at 1x
	h := e.hold(e.setup("lab", true, nil), sender)
	e.deployed("lab")
	if err := e.holdsSvc().Transfer(bg, sender, h.ID, "offer", "recipient@example.test", 0); err != nil {
		t.Fatal(err)
	}
	return e, h, recipient
}

func TestHOLD10_TransferDoesNotRestartGracePeriod(t *testing.T) {
	e, h, to := transferLab(t)
	e.policy.SetFunc(func(state hourglass.HoldState, snap hourglass.Snapshot) hourglass.Decision {
		return hourglass.Decision{Meter: snap.Time.Sub(state.Hold.AcquiredAt) >= poll}
	})
	e.runOK()
	e.clk.Advance(poll - time.Second)
	if err := e.holdsSvc().Transfer(bg, to, h.ID, "accept", "", 1); err != nil {
		t.Fatal(err)
	}
	e.step(time.Second)
	next, err := e.st.ActiveHoldForSetup(bg, h.SetupID)
	if err != nil || next.MeteringStartedAt == nil || !next.MeteringStartedAt.Equal(h.AcquiredAt.Add(poll)) {
		t.Fatalf("metering did not start at the original deadline: %+v, %v", next, err)
	}
	if len(e.debits(h.UserID))+len(e.debits(to)) != 0 {
		t.Fatal("charged for time in the grace period")
	}
	e.step(poll)
	if !eqInts(e.debits(to), []int64{333}) || len(e.debits(h.UserID)) != 0 {
		t.Fatalf("after grace period: sender %v, recipient %v", e.debits(h.UserID), e.debits(to))
	}
}

func TestHOLD10_MeterOnlyTimeOwnedAcrossTransfers(t *testing.T) {
	for _, tc := range []struct {
		name              string
		after             time.Duration
		sender, recipient int64
	}{
		{"midway", poll / 2, 167, 166},
		{"last second", poll - time.Second, 332, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e, h, to := transferLab(t)
			e.runOK()
			e.clk.Advance(tc.after)
			if err := e.holdsSvc().Transfer(bg, to, h.ID, "accept", "", 1); err != nil {
				t.Fatal(err)
			}
			next, err := e.st.ActiveHoldForSetup(bg, h.SetupID)
			if err != nil || !next.AcquiredAt.Equal(e.clk.Now()) || next.MeteringStartedAt == nil || !next.MeteringStartedAt.Equal(next.AcquiredAt) {
				t.Fatalf("recipient's clock: %+v, %v", next, err)
			}
			e.step(poll - tc.after)
			e.runOK() // repeated poll at the same time cannot repeat either side
			if !eqInts(e.debits(h.UserID), []int64{tc.sender}) || !eqInts(e.debits(to), []int64{tc.recipient}) {
				t.Fatalf("sender %v, recipient %v", e.debits(h.UserID), e.debits(to))
			}
			if s := e.samples(h.ID); len(s) != 2 || s[1].DebitMT != tc.sender {
				t.Fatalf("sender samples: %+v", s)
			}
			if s := e.samples(next.ID); len(s) != 1 || s[0].DebitMT != tc.recipient {
				t.Fatalf("recipient samples: %+v", s)
			}
		})
	}
}

func TestHOLD10_AcceptDuringPoll(t *testing.T) {
	e, h, to := transferLab(t)
	e.runOK()
	// Stop between the snapshot and the write. The transfer must complete
	// without waiting for the policy and the previous owner must still pay.
	entered, resume := make(chan struct{}), make(chan struct{})
	e.policy.SetFunc(func(hourglass.HoldState, hourglass.Snapshot) hourglass.Decision {
		close(entered)
		<-resume
		return hourglass.Decision{Meter: true}
	})
	e.clk.Advance(poll)
	finished := make(chan error, 1)
	go func() { finished <- e.c.RunOnce(bg) }()
	select {
	case <-entered:
	case err := <-finished:
		t.Fatalf("poll ended before reaching policy: %v", err)
	case <-time.After(5 * time.Second):
		close(resume)
		t.Fatal("policy not reached")
	}
	e.clk.Advance(10 * time.Second)
	err := e.holdsSvc().Transfer(bg, to, h.ID, "accept", "", 1)
	close(resume)
	if pollErr := <-finished; err != nil || pollErr != nil {
		t.Fatalf("transfer %v, poll %v", err, pollErr)
	}
	if !eqInts(e.debits(h.UserID), []int64{333}) || len(e.debits(to)) != 0 {
		t.Fatalf("in-flight poll: sender %v, recipient %v", e.debits(h.UserID), e.debits(to))
	}
	next, err := e.st.ActiveHoldForSetup(bg, h.SetupID)
	if err != nil || len(e.samples(next.ID)) != 0 || !e.c.LastPoll().Decisions[next.ID].Meter {
		t.Fatalf("new hold: %+v %v", next, err)
	}
	e.policy.SetFunc(nil)
	e.step(poll - 10*time.Second)
	if !eqInts(e.debits(h.UserID), []int64{333, 11}) || !eqInts(e.debits(to), []int64{322}) {
		t.Fatalf("following poll: sender %v, recipient %v", e.debits(h.UserID), e.debits(to))
	}
}

func TestHOLD10_MultipleOwnersAndRetry(t *testing.T) {
	e, h, to := transferLab(t)
	e.runOK()
	svc := e.holdsSvc()
	e.clk.Advance(time.Minute)
	if err := svc.Transfer(bg, to, h.ID, "accept", "", 1); err != nil {
		t.Fatal(err)
	}
	second, err := e.st.ActiveHoldForSetup(bg, h.SetupID)
	if err != nil {
		t.Fatal(err)
	}
	e.clk.Advance(2 * time.Minute)
	if err := svc.Transfer(bg, to, second.ID, "offer", "sender@example.test", 0); err != nil {
		t.Fatal(err)
	}
	if err := svc.Transfer(bg, h.UserID, second.ID, "accept", "", 1); err != nil {
		t.Fatal(err)
	}
	e.clk.Advance(2 * time.Minute)
	e.led.setFail(errors.New("ledger unavailable"))
	if err := e.c.RunOnce(bg); err == nil {
		t.Fatal("expected a failed poll")
	}
	if len(e.samples(h.ID)) != 1 || len(e.debits(h.UserID))+len(e.debits(to)) != 0 {
		t.Fatal("partial bill left by failed poll")
	}
	e.led.setFail(nil)
	e.c = e.newCollector() // no in-memory transfer state
	e.runOK()
	if !eqInts(e.debits(h.UserID), []int64{67, 133}) || !eqInts(e.debits(to), []int64{133}) {
		t.Fatalf("sender %v, recipient %v", e.debits(h.UserID), e.debits(to))
	}
}
