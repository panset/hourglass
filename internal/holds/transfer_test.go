// SPDX-License-Identifier: MIT

package holds

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/panset/hourglass/internal/settings"
	"github.com/panset/hourglass/internal/store"
	"github.com/panset/hourglass/pkg/hourglass"
)

type duringVeto struct {
	*recorder
	run func()
}

func (d duringVeto) Veto(context.Context, hourglass.Event) error {
	d.run()
	return nil
}

func TestHOLD10_ReplacementDuringVetoNeedsFreshConsent(t *testing.T) {
	e, h, to := transferFixture(t)
	offer := func() {
		if err := e.svc.Transfer(bg, h.UserID, h.ID, "offer", "target@example.test", 0); err != nil {
			t.Fatal(err)
		}
	}
	offer()
	e.build(duringVeto{e.rec, func() {
		if err := e.svc.Transfer(bg, h.UserID, h.ID, "cancel", "", 1); err != nil {
			t.Fatal(err)
		}
		offer() // same recipient and timestamp, different offer
	}})
	wantCode(t, e.svc.Transfer(bg, to, h.ID, "accept", "", 1), CodeConflict)
	current, err := e.st.ActiveHoldForSetup(bg, h.SetupID)
	if err != nil || current.ID != h.ID || current.OfferVersion != 2 || current.TransferTo == nil || *current.TransferTo != to {
		t.Fatalf("replacement was consumed: %+v %v", current, err)
	}
	e.build(e.rec)
	if err := e.svc.Transfer(bg, to, h.ID, "accept", "", 2); err != nil {
		t.Fatal(err)
	}
}

func transferFixture(t *testing.T) (*env, Hold, int64) {
	t.Helper()
	e := newEnv(t)
	owner := e.user("owner", 100, store.RoleDeveloper)
	target := e.user("target", 100, store.RoleDeveloper)
	for _, id := range []int64{owner, target} {
		if err := e.st.SetUserStatus(bg, id, store.StatusActive); err != nil {
			t.Fatal(err)
		}
	}
	h, err := e.svc.Acquire(bg, owner, e.setup("shared", true))
	if err != nil {
		t.Fatal(err)
	}
	return e, h, target
}

func TestHOLD10_ConsentAndCancellation(t *testing.T) {
	e, h, to := transferFixture(t)
	other := e.user("other", 100, store.RoleAdmin)
	var version int64
	act := func(actor int64, action, email string) error {
		if action == "offer" {
			err := e.svc.Transfer(bg, actor, h.ID, action, email, 0)
			if err == nil {
				version++
			}
			return err
		}
		return e.svc.Transfer(bg, actor, h.ID, action, email, version)
	}
	for _, addr := range []string{"", "owner@example.test", "absent@example.test"} {
		wantCode(t, act(h.UserID, "offer", addr), CodeValidation)
	}
	wantCode(t, act(other, "offer", "target@example.test"), CodeForbidden)
	wantCode(t, act(to, "accept", ""), CodeForbidden)
	for _, actor := range []int64{to, h.UserID} {
		if err := act(h.UserID, "offer", " TARGET@example.test "); err != nil {
			t.Fatal(err)
		}
		wantCode(t, act(h.UserID, "offer", "target@example.test"), CodeConflict)
		wantCode(t, act(other, "accept", ""), CodeForbidden)
		wantCode(t, act(other, "cancel", ""), CodeForbidden)
		if err := act(actor, "cancel", ""); err != nil {
			t.Fatal(err)
		}
		wantCode(t, act(to, "accept", ""), CodeForbidden)
	}
	if h2, err := e.st.ActiveHoldForSetup(bg, h.SetupID); err != nil || h2.ID != h.ID || h2.TransferTo != nil {
		t.Fatalf("hold changed: %+v %v", h2, err)
	}
}

func TestHOLD10_AcceptRechecksLimitsAndVeto(t *testing.T) {
	e, h, to := transferFixture(t)
	if err := e.svc.Transfer(bg, h.UserID, h.ID, "offer", "target@example.test", 0); err != nil {
		t.Fatal(err)
	}
	accept := func() error { return e.svc.Transfer(bg, to, h.ID, "accept", "", 1) }
	if err := e.st.SetUserRoles(bg, to, []string{store.RoleManager}); err != nil {
		t.Fatal(err)
	}
	wantCode(t, accept(), CodeForbidden)
	if err := e.st.SetUserRoles(bg, to, []string{store.RoleDeveloper}); err != nil {
		t.Fatal(err)
	}
	e.cfg(func(s *settings.Settings) { s.MaxHoldsPerUser = 1; s.Enforcement = true })
	other, err := e.svc.Acquire(bg, to, e.setup("second", true))
	if err != nil {
		t.Fatal(err)
	}
	wantCode(t, accept(), CodeHoldLimit)
	if _, err := e.svc.Release(bg, to, other.ID, ReleaseOpts{}); err != nil {
		t.Fatal(err)
	}
	e.rec.vetoErr = errors.New("restricted")
	wantCode(t, accept(), CodeHookVeto)
	e.rec.vetoErr = nil
	if _, err := e.st.AppendLedger(bg, store.LedgerEntry{UserID: to, Period: "2030-01", Type: "grant", AmountMT: -100000}, "2030-01", e.clk.Now()); err != nil {
		t.Fatal(err)
	}
	wantCode(t, accept(), CodeInsufficientTokens)
	if got, err := e.st.ActiveHoldForSetup(bg, h.SetupID); err != nil || got.ID != h.ID || got.TransferTo == nil {
		t.Fatalf("lost original hold or offer: %+v %v", got, err)
	}
	e.cfg(func(s *settings.Settings) { s.Enforcement = false })
	e.clk.Advance(time.Hour)
	if err := accept(); err != nil {
		t.Fatal(err)
	}
	next, err := e.st.ActiveHoldForSetup(bg, h.SetupID)
	if err != nil || next.UserID != to || next.TransferTo != nil || !next.AcquiredAt.Equal(e.clk.Now()) || !next.SetupAcquiredAt.Equal(h.AcquiredAt) || next.MeteringStartedAt != nil {
		t.Fatalf("grace period changed: %+v %v", next, err)
	}
	wantCode(t, accept(), CodeConflict)
	if _, err := e.svc.Release(bg, h.UserID, h.ID, ReleaseOpts{}); CodeOf(err) != CodeConflict {
		t.Fatal(err)
	}
	if _, err := e.svc.Release(bg, h.UserID, next.ID, ReleaseOpts{}); CodeOf(err) != CodeForbidden {
		t.Fatal(err)
	}
	events := e.rec.types()
	if events[len(events)-1] != hourglass.EventHoldTransferred {
		t.Fatal(events)
	}
	rows, err := e.st.ListAudit(bg, store.AuditFilter{Action: "hold.transfer"})
	if err != nil || len(rows) != 1 || *rows[0].ActorID != to {
		t.Fatalf("audit: %+v %v", rows, err)
	}
}

func TestHOLD10_ConcurrentAcceptOnlyCommitsOnce(t *testing.T) {
	e, h, to := transferFixture(t)
	if err := e.svc.Transfer(bg, h.UserID, h.ID, "offer", "target@example.test", 0); err != nil {
		t.Fatal(err)
	}
	results := make(chan error, 2)
	start := make(chan struct{})
	for range 2 {
		go func() {
			<-start
			results <- e.svc.Transfer(bg, to, h.ID, "accept", "", 1)
		}()
	}
	close(start)
	a, b := <-results, <-results
	if a == nil {
		a, b = b, a
	}
	if CodeOf(a) != CodeConflict || b != nil {
		t.Fatalf("expected a single acceptance and one conflict, got %v and %v", a, b)
	}
	if e.countHolds(to) != 1 || e.countHolds(h.UserID) != 0 {
		t.Fatal("expected exactly one active hold for the new owner")
	}
	audits, err := e.st.ListAudit(bg, store.AuditFilter{Action: "hold.transfer"})
	if err != nil || len(audits) != 1 {
		t.Fatalf("unexpected audit records: %+v %v", audits, err)
	}
}

func TestHOLD10_PendingReleaseCancelsOffer(t *testing.T) {
	e, h, to := transferFixture(t)
	e.cfg(func(s *settings.Settings) { s.ReleaseRequiresTeardown = true })
	e.poll.reported = map[string]bool{"shared": true}
	if err := e.svc.Transfer(bg, h.UserID, h.ID, "offer", "target@example.test", 0); err != nil {
		t.Fatal(err)
	}
	got, err := e.svc.Release(bg, h.UserID, h.ID, ReleaseOpts{})
	if err != nil || !Pending(got) || got.TransferTo != nil {
		t.Fatalf("pending hold: %+v %v", got, err)
	}
	wantCode(t, e.svc.Transfer(bg, to, h.ID, "accept", "", 1), CodeConflict)
	wantCode(t, e.svc.Transfer(bg, h.UserID, h.ID, "offer", "target@example.test", 0), CodeConflict)
}
