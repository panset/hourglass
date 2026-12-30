// SPDX-License-Identifier: MIT

package api

import (
	"fmt"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/panset/hourglass/internal/api/apierr"
	"github.com/panset/hourglass/internal/settings"
	"github.com/panset/hourglass/pkg/hourglass"
)

// A change of the hold and its request over HTTP, as the holder and the
// integration service see it (docs/design/deployment-requests.md, A6 and A7).
// The rules themselves are tested in internal/holds and internal/collector.

func (e *depEnv) release() int {
	return e.do("POST", fmt.Sprintf("/api/v1/holds/%d/release", e.h.ID), &e.alice, true, "").Code
}

// row is lab-03 in Alice's list of setups.
func (e *depEnv) row() ujobj {
	e.t.Helper()
	return uWantOK(e.t, e.do("GET", "/api/v1/setups", &e.alice, false, ""), 200)["setups"].([]any)[0].(ujobj)
}

func TestDEP19_ReleaseWhenDeletedReleasesAtThePollThatNoLongerSeesTheSetup(t *testing.T) {
	e := newDepEnv(t)
	svc := e.service()
	e.poll("lab-03")
	id := e.submitted(e.undeploy(mods{"release_when_deleted": true}))
	uWantOK(t, svc.report(id, `{"phase":"succeeded"}`), 200)
	e.clk.Advance(5 * time.Minute)
	e.poll("lab-03")
	if s := e.row(); s["state"] != "held" || s["deployed"] != true {
		t.Fatalf("while still reported: %v", s)
	}
	e.clk.Advance(5 * time.Minute)
	e.poll()
	if s := e.row(); s["state"] != "free" || s["holder"] != nil {
		t.Errorf("after the poll without the setup: %v", s)
	}
	e.flushEvents()
	if got := e.hook.EventsOfType(hourglass.EventHoldReleased); len(got) != 1 || got[0].Hold.ID != e.h.ID {
		t.Errorf("hold.released %+v", got)
	}
	wantList(t, "cancelled events", e.told())
}

func TestDEP19_OptionOffKeepsTheHoldAndOffersDeployAgain(t *testing.T) {
	e := newDepEnv(t)
	svc := e.service()
	e.poll("lab-03")
	id := e.submitted(e.undeploy(nil))
	uWantOK(t, svc.report(id, `{"phase":"succeeded"}`), 200)
	uWantErr(t, e.submit(&e.alice, e.deploy()), 409, apierr.Conflict) // until a poll says it is gone
	e.clk.Advance(5 * time.Minute)
	e.poll()
	if s := e.row(); s["state"] != "held" || s["deployed"] != false || s["holder"].(ujobj)["hold_id"] != float64(e.h.ID) {
		t.Errorf("after the poll without the setup: %v", s)
	}
	e.submitted(e.deploy())
}

func TestDEP20_ARequestEndsWithItsHold(t *testing.T) {
	t.Run("the service sees it gone", func(t *testing.T) {
		e := newDepEnv(t)
		svc := e.service()
		id := e.submitted(e.deploy())
		uWantOK(t, svc.report(id, `{"phase":"in_progress"}`), 200)
		e.mode(settings.AutomationOff)
		if len(svc.open()) != 1 {
			t.Fatal("the request is not in the read")
		}
		if code := e.release(); code != 200 {
			t.Fatalf("release: %d", code)
		}
		wantList(t, "requests", e.requests(), fmt.Sprintf("%d cancelled hold_released", id))
		wantList(t, "cancelled events", e.told(), fmt.Sprintf("%d hold_released", id))
		// With the last one ended, "off" is off again.
		uWantErr(t, svc.list(), 409, apierr.NotConfigured)
		uWantErr(t, svc.report(id, `{"phase":"succeeded"}`), 409, apierr.NotConfigured)
		e.mode(settings.AutomationOn)
		if open := svc.open(); len(open) != 0 {
			t.Errorf("the read lists %v", open)
		}
		uWantErr(t, svc.report(id, `{"phase":"succeeded"}`), 409, apierr.RequestEnded)
	})

	// The service accepts while the hold is released: the request is either not
	// stored, or stored and then ended with the hold. The service is told once.
	t.Run("released while a request is stored", func(t *testing.T) {
		e := newDepEnv(t)
		for i := range 20 {
			var wg sync.WaitGroup
			rec := e.during(e.deploy(), func() {
				wg.Go(func() { e.release() })
				time.Sleep(time.Duration(i) * 100 * time.Microsecond) // a head start, so that each of the two wins some rounds
			})
			wg.Wait()
			if open := e.query(`SELECT id FROM deployment_requests WHERE phase IN ('scheduled', 'due', 'in_progress')`); len(open) != 0 {
				t.Fatalf("answer %d, and request %v outlived its hold", rec.Code, open)
			}
			reason := "not_stored"
			if rec.Code == 201 {
				reason = "hold_released"
			}
			told, calls := e.told(), e.receiver.Calls()
			if len(told) != len(calls) {
				t.Fatalf("%d cancelled events for %d requests", len(told), len(calls))
			}
			wantList(t, "the last cancelled event", told[len(told)-1:], fmt.Sprintf("%d %s", calls[len(calls)-1].Request.ID, reason))
			e.h = e.hold(e.lab, e.alice.user.ID)
		}
	})

	// A request comes due while its hold is released: never "due" after
	// "cancelled", so nothing starts for someone who no longer holds the setup.
	t.Run("released while it becomes due", func(t *testing.T) {
		e := newDepEnv(t)
		for range 20 {
			id := e.submitted(e.deploy(e.in(time.Minute)))
			e.clk.Advance(time.Minute)
			var wg sync.WaitGroup
			wg.Go(func() {
				if err := e.backend.deploy.RunOnce(uBg); err != nil {
					t.Error(err)
				}
			})
			wg.Go(func() { e.release() })
			wg.Wait()
			e.pass()
			e.flushEvents()
			var got []string
			for _, ev := range e.hook.Events() {
				if r, ok := ev.Data["request"].(map[string]any); ok && int64(r["id"].(float64)) == id {
					got = append(got, ev.Type)
				}
			}
			want := []string{hourglass.EventDeploymentRequestDue, hourglass.EventDeploymentRequestCancelled}
			if e.stored(id).DueAt == nil {
				want = slices.Delete(want, 0, 1)
			}
			wantList(t, "events", got, want...)
			if e.phase(id) != "cancelled" {
				t.Fatalf("request %d is %s", id, e.phase(id))
			}
			e.h = e.hold(e.lab, e.alice.user.ID)
		}
	})
}
