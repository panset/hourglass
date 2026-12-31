// SPDX-License-Identifier: MIT

package collector

import (
	"database/sql"
	"errors"
	"reflect"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/panset/hourglass/internal/holds"
	"github.com/panset/hourglass/internal/store"
	"github.com/panset/hourglass/pkg/hourglass"
)

// What a poll does with deployment requests (docs/design/deployment-requests.md,
// A5 to A7 and E): it confirms a success, releases after an undeploy with the
// option, ends the request of a pending release it completes, prunes, and
// never lets a request change a charge.

// ask stores a request for now on a hold.
func (e *env) ask(h store.Hold, action string, release bool) int64 {
	e.t.Helper()
	id, err := e.st.NextDeploymentRequestID(bg)
	if err != nil {
		e.t.Fatal(err)
	}
	now := e.clk.Now()
	if err := e.st.InsertDeploymentRequest(bg, store.DeploymentRequest{ID: id, HoldID: h.ID, SetupID: h.SetupID, UserID: h.UserID,
		Action: action, Phase: store.DeploymentDue, DueAt: &now, ReleaseWhenDeleted: release, FormatVersion: 1,
		FormJSON: `{"fields":[]}`, AnswersJSON: `{}`, CreatedMode: "on", CreatedAt: now}); err != nil {
		e.t.Fatal(err)
	}
	return id
}

// says is a report of the integration service, received now.
func (e *env) says(id int64, phase string) {
	e.t.Helper()
	now := e.clk.Now()
	if _, err := e.st.SetDeploymentStatus(bg, id, store.DeploymentStatus{Phase: phase, ObservedAt: now, ReceivedAt: now, Service: "deployer"}); err != nil {
		e.t.Fatal(err)
	}
}

func (e *env) request(id int64) store.DeploymentRequest {
	e.t.Helper()
	d, err := e.st.GetDeploymentRequest(bg, id)
	if err != nil {
		e.t.Fatal(err)
	}
	return d
}

func (e *env) exec(q string) {
	e.t.Helper()
	db, err := sql.Open("sqlite", "file:"+e.dbPath+"?_pragma=busy_timeout(10000)")
	if err == nil {
		_, err = db.Exec(q)
		db.Close()
	}
	if err != nil {
		e.t.Fatal(err)
	}
}

func (e *env) released(id int64) bool { e.t.Helper(); return e.getHold(id).ReleasedAt != nil }

// deployedHold is a hold on lab-01 whose setup two polls have reported.
func deployedHold(t *testing.T) (*env, store.Hold) {
	t.Helper()
	e := newEnv(t, true)
	h := e.hold(e.setup("lab-01", true, nil), e.user("dev"))
	e.deployed("lab-01")
	e.runOK()
	e.step(poll)
	return e, h
}

// duringPoll runs do while a poll is between asking the provider and writing.
func (e *env) duringPoll(do func()) {
	e.t.Helper()
	entered, resume := make(chan struct{}), make(chan struct{})
	var once sync.Once
	e.policy.SetFunc(func(hourglass.HoldState, hourglass.Snapshot) hourglass.Decision {
		once.Do(func() { close(entered); <-resume })
		return hourglass.Decision{Meter: true, Reason: "test"}
	})
	defer e.policy.SetFunc(nil)
	finished := make(chan error, 1)
	go func() { finished <- e.c.RunOnce(bg) }()
	select {
	case <-entered:
		func() { defer close(resume); do() }()
		if err := <-finished; err != nil {
			e.t.Fatal(err)
		}
	case err := <-finished:
		e.t.Fatalf("the poll ended before it reached the policy: %v", err)
	}
}

// ---- DEP-20 ----

// The fifth way a hold ends: a pending release that completes. (The others are
// in internal/holds.) Only a request in progress outlives the start of one;
// the poll ends an open request in any phase all the same.
func TestDEP20_ARequestEndsWithItsHold(t *testing.T) {
	pending := func(t *testing.T, phase string) (*env, store.Hold, int64) {
		e, _, _, h := pendingFixture(t)
		id := e.ask(h, store.DeploymentDeploy, false)
		switch phase {
		case store.DeploymentScheduled:
			e.exec(`UPDATE deployment_requests SET phase = 'scheduled', run_at = '2999-01-01T00:00:00.000Z', due_at = NULL`)
		case store.DeploymentInProgress:
			e.says(id, phase)
		}
		return e, h, id
	}
	for _, phase := range []string{store.DeploymentScheduled, store.DeploymentDue, store.DeploymentInProgress} {
		t.Run("a pending release completes/"+phase, func(t *testing.T) {
			e, h, id := pending(t, phase)
			e.step(poll) // still reported
			if d := e.request(id); d.Phase != phase {
				t.Fatalf("the request ended while the hold is pending: %+v", d)
			}
			e.deployed()
			before := len(e.rec.types())
			e.step(poll)
			d, now := e.request(id), e.clk.Now()
			if d.Phase != store.DeploymentCancelled || d.EndReason != store.DeploymentEndHoldReleased || d.EndedAt == nil || !d.EndedAt.Equal(now) {
				t.Errorf("the request is %+v", d)
			}
			if got, want := e.rec.types()[before:], []string{hourglass.EventDeploymentRequestCancelled, hourglass.EventHoldReleased}; !reflect.DeepEqual(got, want) {
				t.Errorf("events %v, want %v", got, want)
			}
			evs := e.rec.ofType(hourglass.EventDeploymentRequestCancelled)
			if len(evs) != 1 {
				t.Fatalf("%d cancelled events", len(evs))
			}
			ev := evs[0]
			req := ev.Data["request"].(map[string]any)
			if ev.Data["reason"] != "hold_released" || req["id"] != float64(id) || ev.User.ID != h.UserID || ev.Setup.Name != "lab-01" ||
				ev.Hold.ID != h.ID || ev.Hold.ReleasedAt == nil {
				t.Errorf("the event %+v", ev)
			}
		})
	}

	// A later step of the same transaction fails: nothing happened, and nothing
	// is announced. The next poll does it all, once.
	t.Run("the poll rolls back", func(t *testing.T) {
		e, h, id := pending(t, store.DeploymentInProgress)
		e.deployed()
		e.exec(`CREATE TRIGGER no_finish BEFORE UPDATE ON collector_runs WHEN NEW.ok = 1 BEGIN SELECT RAISE(ABORT, 'planted'); END`)
		e.clk.Advance(poll)
		if err := e.c.RunOnce(bg); err == nil {
			t.Fatal("the poll went through")
		}
		if d := e.request(id); d.Phase != store.DeploymentInProgress || e.released(h.ID) {
			t.Errorf("the failed poll ended %+v", d)
		}
		if n := len(e.rec.ofType(hourglass.EventDeploymentRequestCancelled)) + len(e.rec.ofType(hourglass.EventHoldReleased)); n != 0 {
			t.Errorf("the failed poll announced %v", e.rec.types())
		}
		e.exec(`DROP TRIGGER no_finish`)
		e.step(poll)
		if n := len(e.rec.ofType(hourglass.EventDeploymentRequestCancelled)); n != 1 || !e.released(h.ID) {
			t.Errorf("the next poll: %d cancelled events, hold released %v", n, e.released(h.ID))
		}
	})

	// The poll, the holder, an admin and the service's report at once.
	t.Run("races", func(t *testing.T) {
		for range 10 {
			e, h, id := pending(t, store.DeploymentInProgress)
			e.deployed()
			e.clk.Advance(poll)
			now := e.clk.Now()
			var wg sync.WaitGroup
			wg.Go(func() { _ = e.c.RunOnce(bg) })
			wg.Go(func() { _, _ = e.holdsSvc().ReleaseByService(bg, "reaper", h.ID, "idle") })
			wg.Go(func() {
				_, _ = e.st.SetDeploymentStatus(bg, id, store.DeploymentStatus{Phase: store.DeploymentFailed, ObservedAt: now, ReceivedAt: now})
			})
			wg.Wait()
			want := []string{hourglass.EventDeploymentRequestCancelled, hourglass.EventHoldReleased}
			if d := e.request(id); d.Open() {
				t.Fatalf("the request outlived its hold: %+v", d)
			} else if d.Phase == store.DeploymentFailed {
				want = want[1:]
			}
			got := slices.DeleteFunc(e.rec.types(), func(typ string) bool {
				return typ != hourglass.EventDeploymentRequestCancelled && typ != hourglass.EventHoldReleased
			})
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("events %v, want %v", got, want)
			}
		}
	})
}

// ---- DEP-19 ----

func TestDEP19_ReleaseWhenDeletedReleasesAtThePollThatNoLongerSeesTheSetup(t *testing.T) {
	t.Run("released as a pending release is", func(t *testing.T) {
		e, h := deployedHold(t)
		id := e.ask(h, store.DeploymentUndeploy, true)
		e.says(id, store.DeploymentInProgress)
		e.step(poll)
		e.says(id, store.DeploymentSucceeded) // the status alone releases nothing
		for range 3 {
			if e.released(h.ID) {
				t.Fatal("released while the setup is reported")
			}
			e.step(poll)
		}
		e.deployed()
		e.prov.SetError(errors.New("backend unreachable")) // a poll that failed sees nothing
		e.clk.Advance(poll)
		if err := e.c.RunOnce(bg); err == nil || e.released(h.ID) {
			t.Fatalf("a failed poll: %v, released %v", err, e.released(h.ID))
		}
		e.prov.SetError(nil)

		before := len(e.debits(h.UserID))
		e.step(poll)
		now := e.clk.Now()
		got := e.getHold(h.ID)
		if got.ReleasedAt == nil || !got.ReleasedAt.Equal(now) || got.ReleasedBy == nil || *got.ReleasedBy != h.UserID ||
			got.ReleaseReason != "" || got.ReleaseRequestedAt != nil {
			t.Fatalf("the hold is %+v", got)
		}
		if n := len(e.debits(h.UserID)); n != before+1 {
			t.Errorf("%d debits in the releasing poll, want its last interval", n-before)
		}
		evs := e.rec.ofType(hourglass.EventHoldReleased)
		if len(evs) != 1 || evs[0].User.ID != h.UserID || evs[0].Setup.Name != "lab-01" || evs[0].Hold.ReleasedAt == nil ||
			!reflect.DeepEqual(evs[0].Data, map[string]any{"forced": false, "reason": ""}) {
			t.Errorf("hold.released %+v", evs)
		}
		if n := len(e.rec.ofType(hourglass.EventDeploymentRequestCancelled)); n != 0 {
			t.Errorf("%d cancelled events for a request that succeeded", n)
		}
		if _, err := e.st.ActiveHoldForSetup(bg, h.SetupID); !errors.Is(err, store.ErrNotFound) {
			t.Errorf("the setup is not free: %v", err)
		}
		e.step(poll) // charging has stopped, and nothing is sent twice
		if len(e.debits(h.UserID)) != before+1 || len(e.rec.ofType(hourglass.EventHoldReleased)) != 1 {
			t.Error("the released hold was charged or announced again")
		}
	})

	t.Run("nothing without succeeded", func(t *testing.T) {
		e, h := deployedHold(t)
		id := e.ask(h, store.DeploymentUndeploy, true)
		e.deployed()
		e.step(poll)
		e.says(id, store.DeploymentInProgress)
		e.step(poll)
		if e.released(h.ID) {
			t.Fatal("released before the service reported success")
		}
		e.says(id, store.DeploymentSucceeded)
		e.step(poll)
		if !e.released(h.ID) {
			t.Fatal("not released once both agree")
		}
	})

	t.Run("a later request withdraws it", func(t *testing.T) {
		e, h := deployedHold(t)
		e.says(e.ask(h, store.DeploymentUndeploy, true), store.DeploymentSucceeded)
		e.step(poll)
		e.says(e.ask(h, store.DeploymentUndeploy, false), store.DeploymentFailed)
		e.deployed()
		e.step(poll)
		if e.released(h.ID) {
			t.Fatal("released on an instruction that was withdrawn")
		}
	})

	t.Run("a request made while the poll was asking is seen", func(t *testing.T) {
		e, h := deployedHold(t)
		e.says(e.ask(h, store.DeploymentUndeploy, true), store.DeploymentSucceeded)
		e.deployed()
		e.clk.Advance(poll)
		e.duringPoll(func() { e.ask(h, store.DeploymentUndeploy, false) })
		if e.released(h.ID) {
			t.Fatal("released although a later request was stored before the poll wrote")
		}
	})

	t.Run("the instruction does not pass to a new holder", func(t *testing.T) {
		e, h, to := transferLab(t)
		e.runOK()
		e.says(e.ask(h, store.DeploymentUndeploy, true), store.DeploymentSucceeded)
		e.deployed()
		e.clk.Advance(poll)
		e.duringPoll(func() {
			if err := e.holdsSvc().Transfer(bg, to, h.ID, "accept", "", 1); err != nil {
				t.Error(err)
			}
		})
		e.step(poll)
		if now, err := e.st.ActiveHoldForSetup(bg, h.SetupID); err != nil || now.UserID != to {
			t.Fatalf("the new holder's hold: %+v, %v", now, err)
		}
	})

	t.Run("a release racing the poll happens once", func(t *testing.T) {
		for range 10 {
			e, h := deployedHold(t)
			e.says(e.ask(h, store.DeploymentUndeploy, true), store.DeploymentSucceeded)
			e.deployed()
			e.clk.Advance(poll)
			var wg sync.WaitGroup
			wg.Go(func() { _ = e.c.RunOnce(bg) })
			wg.Go(func() { _, _ = e.holdsSvc().Release(bg, h.UserID, h.ID, holds.ReleaseOpts{}) })
			wg.Wait()
			e.step(poll)
			if n := len(e.rec.ofType(hourglass.EventHoldReleased)); n != 1 || !e.released(h.ID) {
				t.Fatalf("hold.released %d times, released %v", n, e.released(h.ID))
			}
		}
	})
}

func TestDEP19_AFailedUndeployNeverReleases(t *testing.T) {
	for _, end := range []string{store.DeploymentFailed, store.DeploymentCancelled, "never reported"} {
		t.Run(end, func(t *testing.T) {
			e, h := deployedHold(t)
			id := e.ask(h, store.DeploymentUndeploy, true)
			switch end {
			case store.DeploymentFailed:
				e.says(id, end)
			case store.DeploymentCancelled:
				if _, err := e.st.CancelDeploymentRequest(bg, id, []string{store.DeploymentDue}, store.DeploymentEndAdmin, nil, "x", e.clk.Now()); err != nil {
					t.Fatal(err)
				}
			}
			e.step(poll)
			e.deployed() // gone all the same, by hand
			for range 3 {
				e.step(poll)
			}
			if e.released(h.ID) || e.request(id).ConfirmedAt != nil || len(e.rec.ofType(hourglass.EventHoldReleased)) != 0 {
				t.Errorf("hold %+v, request %+v", e.getHold(h.ID), e.request(id))
			}
		})
	}
}

// Without the option the hold is kept and charged on. (That Deploy is offered
// again is tested in internal/api, under the same name.)
func TestDEP19_OptionOffKeepsTheHoldAndOffersDeployAgain(t *testing.T) {
	e, h := deployedHold(t)
	id := e.ask(h, store.DeploymentUndeploy, false)
	e.says(id, store.DeploymentSucceeded)
	e.deployed()
	before := len(e.debits(h.UserID))
	e.step(poll)
	e.step(poll)
	if e.released(h.ID) || len(e.debits(h.UserID)) != before+2 || e.request(id).ConfirmedAt == nil {
		t.Errorf("hold %+v, %d more debits, request %+v", e.getHold(h.ID), len(e.debits(h.UserID))-before, e.request(id))
	}
}

// Answer 9: the provider goes on reporting the setup for longer than ended
// requests are kept, and the hold is still released when it stops.
func TestDEP19_PruneKeepsTheLatestRequestOfAnActiveHold(t *testing.T) {
	e, h := deployedHold(t)
	earlier := e.ask(h, store.DeploymentUndeploy, false)
	e.says(earlier, store.DeploymentFailed)
	e.step(poll)
	id := e.ask(h, store.DeploymentUndeploy, true)
	e.says(id, store.DeploymentSucceeded)
	for range 91 {
		e.step(24 * time.Hour)
		e.c.pruneIfDue(bg)
	}
	if _, err := e.st.GetDeploymentRequest(bg, earlier); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("the daily prune left an earlier request: %v", err)
	}
	if e.released(h.ID) {
		t.Fatal("released while the setup is reported")
	}
	e.deployed()
	e.step(poll)
	if !e.released(h.ID) {
		t.Fatal("not released: the instruction was pruned")
	}
	e.step(24 * time.Hour)
	e.c.pruneIfDue(bg)
	if _, err := e.st.GetDeploymentRequest(bg, id); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("the request outlived its hold and the 90 days: %v", err)
	}
}

// ---- DEP-14 ----

func TestDEP14_TheFirstPollThatAgreesConfirmsASuccess(t *testing.T) {
	for _, action := range []string{store.DeploymentDeploy, store.DeploymentUndeploy} {
		wanted, other := []string{"lab-01"}, []string(nil)
		if action == store.DeploymentUndeploy {
			wanted, other = other, wanted
		}
		start := func(t *testing.T, pending bool) (*env, store.Hold, int64) {
			e := newEnv(t, true)
			h := e.hold(e.setup("lab-01", true, nil), e.user("dev"))
			e.deployed(other...)
			e.runOK()
			if pending {
				if _, err := e.st.SetReleaseRequested(bg, h.ID, e.clk.Now()); err != nil {
					t.Fatal(err)
				}
			}
			id := e.ask(h, action, false)
			e.clk.Advance(time.Minute)
			return e, h, id
		}
		confirmed := func(t *testing.T, what string, e *env, id int64, want *time.Time) {
			t.Helper()
			if got := e.request(id).ConfirmedAt; !reflect.DeepEqual(got, want) {
				t.Errorf("%s: confirmed at %v, want %v", what, got, want)
			}
		}

		t.Run(action, func(t *testing.T) {
			e, _, id := start(t, false)
			e.deployed(wanted...)
			e.runOK()
			confirmed(t, "the setup is as wanted, but nothing was reported", e, id, nil)
			e.says(id, store.DeploymentSucceeded)
			e.runOK()
			confirmed(t, "a poll that started when the report came", e, id, nil)
			e.deployed(other...)
			e.step(poll)
			confirmed(t, "a poll that disagrees", e, id, nil)
			e.deployed(wanted...)
			e.pressure.SetError(errors.New("pressure down")) // fails after the provider answered
			e.clk.Advance(poll)
			if err := e.c.RunOnce(bg); err == nil {
				t.Fatal("the poll went through")
			}
			confirmed(t, "a poll that failed", e, id, nil)
			e.pressure.SetError(nil)

			before := e.request(id)
			e.step(poll)
			at := e.clk.Now()
			before.ConfirmedAt = &at
			if got := e.request(id); !reflect.DeepEqual(got, before) {
				t.Errorf("the first poll that agrees: %+v\nwant %+v", got, before)
			}
			e.step(poll)
			confirmed(t, "a later poll that agrees", e, id, &at)
			e.deployed(other...) // changed by hand
			e.step(poll)
			confirmed(t, "after a change by hand", e, id, &at)
			e.c = e.newCollector() // a restart
			e.deployed(wanted...)
			e.step(poll)
			confirmed(t, "after a restart", e, id, &at)
		})

		t.Run(action+"/reported while the poll was asking", func(t *testing.T) {
			e, _, id := start(t, false)
			e.deployed(wanted...)
			e.duringPoll(func() {
				e.clk.Advance(time.Second)
				e.says(id, store.DeploymentSucceeded)
			})
			confirmed(t, "that poll", e, id, nil)
			e.step(poll)
			at := e.clk.Now()
			confirmed(t, "the next poll", e, id, &at)
		})

		t.Run(action+"/on a hold pending release", func(t *testing.T) {
			e, h, id := start(t, action == store.DeploymentDeploy)
			if action == store.DeploymentUndeploy { // the poll that confirms also completes the release
				if _, err := e.st.SetReleaseRequested(bg, h.ID, e.clk.Now()); err != nil {
					t.Fatal(err)
				}
			}
			e.says(id, store.DeploymentSucceeded)
			e.deployed(wanted...)
			e.step(poll)
			at := e.clk.Now()
			confirmed(t, "that poll", e, id, &at)
			if e.released(h.ID) != (action == store.DeploymentUndeploy) {
				t.Errorf("released %v", e.released(h.ID))
			}
		})
	}
}

// ---- DEP-17 ----

// Two holds alike but for the requests on one of them are charged alike,
// through every phase of a deploy and an undeploy, whether or not the provider
// ever agrees with the service.
func TestDEP17_ARequestNeverChangesACharge(t *testing.T) {
	for _, reported := range []bool{false, true} {
		name := "the provider never reports the setup"
		if reported {
			name = "the provider reports both setups between the two"
		}
		t.Run(name, func(t *testing.T) {
			e := newEnv(t, true)
			e.rules("tier=gold", 2)
			gold := map[string]string{"tier": "gold"}
			asks, plain := e.user("asks"), e.user("plain")
			e.allowance(asks)
			e.allowance(plain)
			h, twin := e.hold(e.setup("lab-01", true, gold), asks), e.hold(e.setup("lab-02", true, gold), plain)
			e.runOK()
			e.step(poll)

			run := func(action string, end string) {
				id := e.ask(h, action, false)
				e.exec(`UPDATE deployment_requests SET phase = 'scheduled', run_at = '2999-01-01T00:00:00.000Z', due_at = NULL WHERE phase = 'due'`)
				e.step(poll)
				e.exec(`UPDATE deployment_requests SET phase = 'due', due_at = run_at WHERE phase = 'scheduled'`)
				e.step(poll)
				e.says(id, store.DeploymentInProgress)
				e.step(poll)
				e.says(id, end)
				e.step(poll)
				e.step(poll)
			}
			run(store.DeploymentDeploy, store.DeploymentFailed)
			run(store.DeploymentDeploy, store.DeploymentSucceeded)
			if reported {
				e.deployed("lab-01", "lab-02")
				e.step(poll)
			}
			run(store.DeploymentUndeploy, store.DeploymentSucceeded)
			e.deployed()
			e.step(poll)

			a, b := e.samples(h.ID), e.samples(twin.ID)
			if len(a) < 12 {
				t.Fatalf("%d samples", len(a))
			}
			for i := range a {
				a[i].ID, a[i].HoldID = 0, 0
			}
			for i := range b {
				b[i].ID, b[i].HoldID = 0, 0
			}
			if !reflect.DeepEqual(a, b) {
				t.Errorf("samples\n%+v\nof the twin\n%+v", a, b)
			}
			entries := func(user int64) []store.LedgerEntry {
				l, err := e.st.ListLedger(bg, user, e.led.CurrentPeriod())
				if err != nil {
					t.Fatal(err)
				}
				for i := range l {
					l[i].ID, l[i].UserID, l[i].HoldID = 0, 0, nil
				}
				return l
			}
			if a, b := entries(asks), entries(plain); len(a) < 12 || !reflect.DeepEqual(a, b) {
				t.Errorf("ledger\n%+v\nof the twin\n%+v", a, b)
			}
			x, y := e.getHold(h.ID), e.getHold(twin.ID)
			x.ID, x.SetupID, x.UserID = y.ID, y.SetupID, y.UserID
			if !reflect.DeepEqual(x, y) || (x.DeployedAt != nil) != reported || x.ReleasedAt != nil {
				t.Errorf("hold %+v\nthe twin %+v", x, y)
			}
		})
	}
}

// The owner's scenario: a rate rule is the price of a held setup, and the
// service reports a weight only for setups that are deployed. A request, also
// one that succeeded, leaves the rule's price until the poll that reports the
// setup deployed.
func TestDEP17_RateRuleUntilReportedDeployedThenTheReportedWeight(t *testing.T) {
	e := newEnv(t, true)
	e.reportedOn(0, 20)
	u, h := e.basic() // rule tier=gold -> 2
	e.submit()        // nothing is deployed, so nothing is weighed
	e.runOK()
	held := func(what string) {
		t.Helper()
		e.submit()
		e.step(poll)
		if e.getHold(h.ID).DeployedAt != nil {
			t.Fatalf("%s: marked deployed", what)
		}
		wantSample(t, lastSample(t, e, h.ID), 2, "rule", "tier=gold", 167)
	}
	held("no request")
	id := e.ask(h, store.DeploymentDeploy, false)
	held("due")
	e.says(id, store.DeploymentInProgress)
	held("in progress")
	e.says(id, store.DeploymentSucceeded)
	held("succeeded, not reported")

	e.deployed("lab-01")
	e.submit(rw("lab-01", 6))
	e.step(poll)
	if at := e.getHold(h.ID).DeployedAt; at == nil || !at.Equal(e.clk.Now()) {
		t.Errorf("deployed at %v", at)
	}
	wantSample(t, lastSample(t, e, h.ID), 6, "reported", "", 500)
	if got := e.debits(u); !eqInts(got, []int64{167, 167, 167, 167, 500}) {
		t.Errorf("debits %v", got)
	}

	// Undeployed without the release: the rule's price again.
	e.says(e.ask(h, store.DeploymentUndeploy, false), store.DeploymentSucceeded)
	e.deployed()
	e.submit()
	e.step(poll)
	wantSample(t, lastSample(t, e, h.ID), 2, "rule", "tier=gold", 167)
}
