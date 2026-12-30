// SPDX-License-Identifier: MIT

package api

import (
	"fmt"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/panset/hourglass/internal/api/apierr"
	"github.com/panset/hourglass/internal/settings"
	"github.com/panset/hourglass/internal/store"
	"github.com/panset/hourglass/pkg/hourglass"
)

// Changing and cancelling a request over HTTP
// (docs/design/deployment-requests.md, A3 and A4).

func (e *depEnv) makeDue() {
	e.t.Helper()
	if err := e.st.Tx(uBg, func(tx *store.Tx) error {
		_, err := tx.MakeDeploymentRequestsDue(uBg, e.clk.Now())
		return err
	}); err != nil {
		e.t.Fatal(err)
	}
}

func (e *depEnv) report(id int64, phase string) {
	e.t.Helper()
	if _, err := e.st.SetDeploymentStatus(uBg, id, store.DeploymentStatus{Phase: phase,
		ObservedAt: e.clk.Now(), ReceivedAt: e.clk.Now(), Service: "deployer"}); err != nil {
		e.t.Fatal(err)
	}
}

func (e *depEnv) cancel(s *adSess, id int64, body string) *httptest.ResponseRecorder {
	return e.do("POST", requestPath(id)+"/cancel", s, true, body)
}

// change is a deploy body that replaces a request.
func (e *depEnv) change(old int64, d time.Duration) string {
	return e.deploy(e.in(d), mods{"replaces": old})
}

func TestDEP12_HolderChangesAndCancelsOnlyWhileScheduled(t *testing.T) {
	e := newDepEnv(t)
	bob := e.dev("bob")
	first := e.submitted(e.deploy(e.in(time.Hour)))
	second := e.submitted(e.change(first, 2*time.Hour))
	uWantErr(t, e.cancel(&bob, second, ""), 404, apierr.NotFound)
	uWantErr(t, e.submit(&e.alice, e.change(first, time.Hour)), 409, apierr.RequestOpen) // the second is open
	if f, _ := adErr(t, e.cancel(&e.alice, second, `{"reason":"Mine."}`), 400, apierr.Validation); f != "reason" {
		t.Errorf("field %q", f)
	}
	got := uWantOK(t, e.cancel(&e.alice, second, `{}`), 200)
	if got["phase"] != "cancelled" || got["end_reason"] != "holder" || got["end_note"] != nil {
		t.Errorf("cancelled: %v", got)
	}
	uWantErr(t, e.cancel(&e.alice, second, ""), 409, apierr.RequestEnded)
	uWantErr(t, e.submit(&e.alice, e.change(second, time.Hour)), 409, apierr.RequestEnded)
	uWantErr(t, e.submit(&e.alice, e.change(999, time.Hour)), 404, apierr.NotFound)

	// Another hold's request is not found, even the caller's own.
	other := e.hold(e.setup("lab-04", true, nil), e.alice.user.ID)
	there := idOf(uWantOK(t, e.do("POST", fmt.Sprintf("/api/v1/setups/%d/deployment-requests", other.SetupID), &e.alice, true,
		e.deploy(e.in(time.Hour), mods{"hold_id": other.ID})), 201))
	uWantErr(t, e.submit(&e.alice, e.change(there, time.Hour)), 404, apierr.NotFound)

	asked := len(e.receiver.Calls())
	started := e.submitted(e.deploy())
	for _, phase := range []string{store.DeploymentDue, store.DeploymentInProgress} {
		if phase == store.DeploymentInProgress {
			e.report(started, phase)
		}
		if _, msg := adErr(t, e.cancel(&e.alice, started, ""), 409, apierr.Conflict); msg != "It has already started and cannot be cancelled." {
			t.Errorf("%s: message %q", phase, msg)
		}
		uWantErr(t, e.submit(&e.alice, e.change(started, time.Hour)), 409, apierr.Conflict)
		if got := e.phase(started); got != phase {
			t.Errorf("phase %s, want %s", got, phase)
		}
	}
	e.report(started, store.DeploymentFailed)
	uWantErr(t, e.cancel(&e.alice, started, ""), 409, apierr.RequestEnded)
	uWantErr(t, e.submit(&e.alice, e.change(started, time.Hour)), 409, apierr.RequestEnded)
	if n := len(e.receiver.Calls()) - asked; n != 1 {
		t.Errorf("the receiver was asked %d times about the last request, want once", n)
	}
	wantList(t, "cancelled events", e.told(), "1 replaced", "2 holder")
}

func TestDEP12_ChangeIsANewRequestValidatedAgain(t *testing.T) {
	setup := func(t *testing.T) (*depEnv, int64) {
		e := newDepEnv(t)
		return e, e.submitted(e.deploy(e.in(time.Hour)))
	}
	// stands checks that the old request is untouched and the service has been
	// told nothing about it.
	stands := func(t *testing.T, e *depEnv, before store.DeploymentRequest) {
		t.Helper()
		if after := e.stored(before.ID); !reflect.DeepEqual(after, before) {
			t.Errorf("the old request changed from %+v to %+v", before, after)
		}
		for _, s := range e.told() {
			if strings.HasPrefix(s, fmt.Sprint(before.ID, " ")) {
				t.Errorf("the service was told %q", s)
			}
		}
	}
	t.Run("accepted", func(t *testing.T) {
		e, old := setup(t)
		created := e.stored(old).CreatedAt
		e.clk.Advance(time.Minute)
		got := uWantOK(t, e.submit(&e.alice, e.deploy(e.in(2*time.Hour), mods{"replaces": old,
			"answers": mods{"channel": mods{"choice": "stable"}, "build": mods{"text": "4712"}}})), 201)
		id := idOf(got)
		if id == old || got["replaces"] != float64(old) || got["phase"] != "scheduled" || got["created_at"] != store.FormatTime(created.Add(time.Minute)) {
			t.Errorf("the new request: %v", got)
		}
		c := e.receiver.Calls()[1].Request
		if c.ID != id || c.Replaces == nil || *c.Replaces != old || *c.Answers["build"].Text != "4712" {
			t.Errorf("the receiver got %s", adBytes(c))
		}
		if gone := e.read(&e.alice, old); gone["phase"] != "cancelled" || gone["end_reason"] != "replaced" {
			t.Errorf("the old request: %v", gone)
		}
		wantList(t, "calls", e.calls(), "submit 1 accepted", "change 2 accepted")
		wantList(t, "cancelled events", e.told(), "1 replaced")
	})
	t.Run("checked again by the form", func(t *testing.T) {
		e, old := setup(t)
		before := e.stored(old)
		uWantErr(t, e.submit(&e.alice, e.deploy(e.in(time.Hour), mods{"replaces": old, "answers": mods{}})), 400, apierr.Validation)
		uWantErr(t, e.submit(&e.alice, e.change(old, -time.Hour)), 400, apierr.Validation)
		e.saveForm(neutralFields)
		uWantErr(t, e.submit(&e.alice, e.change(old, time.Hour)), 409, apierr.FormChanged)
		wantList(t, "calls", e.calls(), "submit 1 accepted")
		stands(t, e, before)
	})
	t.Run("refused", func(t *testing.T) {
		e, old := setup(t)
		before := e.stored(old)
		e.receiver.SetAnswer(hourglass.DeploymentAnswer{Message: "No."})
		uWantErr(t, e.submit(&e.alice, e.change(old, 2*time.Hour)), 409, apierr.DeploymentRefused)
		wantList(t, "requests", e.requests(), "1 scheduled")
		wantList(t, "calls", e.calls(), "submit 1 accepted", "change 2 refused")
		wantList(t, "cancelled events", e.told())
		stands(t, e, before)
	})
	t.Run("not delivered", func(t *testing.T) {
		e, old := setup(t)
		before := e.stored(old)
		e.receiver.SetDown()
		uWantErr(t, e.submit(&e.alice, e.change(old, 2*time.Hour)), 409, apierr.AutomationUnavailable)
		wantList(t, "requests", e.requests(), "1 scheduled")
		wantList(t, "calls", e.calls(), "submit 1 accepted", "change 2 not_delivered unreachable")
		stands(t, e, before)
	})
	t.Run("the old one becomes due meanwhile", func(t *testing.T) {
		e, old := setup(t)
		rec := e.during(e.change(old, 2*time.Hour), func() { e.clk.Advance(time.Hour); e.makeDue() })
		if _, msg := adErr(t, rec, 409, apierr.Conflict); msg != "The scheduled request has already started." {
			t.Errorf("message %q", msg)
		}
		wantList(t, "requests", e.requests(), "1 due")
		wantList(t, "calls", e.calls(), "submit 1 accepted", "change 2 accepted")
		wantList(t, "cancelled events", e.told(), "2 not_stored") // and nothing about the old one
	})
	t.Run("the old one is cancelled meanwhile", func(t *testing.T) {
		e, old := setup(t)
		rec := e.during(e.change(old, 2*time.Hour), func() { uWantOK(t, e.cancel(&e.alice, old, ""), 200) })
		uWantErr(t, rec, 409, apierr.RequestEnded)
		wantList(t, "requests", e.requests(), "1 cancelled holder")
		wantList(t, "cancelled events", e.told(), "1 holder", "2 not_stored")
	})
	t.Run("two at once", func(t *testing.T) {
		for range 10 { // the race for the write lock is real
			e, old := setup(t)
			recs := e.atOnce(e.change(old, 2*time.Hour), e.change(old, 3*time.Hour))
			if recs[0].Code == 201 {
				recs[0], recs[1] = recs[1], recs[0]
			}
			won := idOf(uWantOK(t, recs[1], 201))
			uWantErr(t, recs[0], 409, apierr.RequestOpen)
			wantList(t, "requests", e.requests(), "1 cancelled replaced", fmt.Sprintf("%d scheduled", won))
			told := e.told()
			slices.Sort(told)
			want := []string{"1 replaced", fmt.Sprintf("%d not_stored", 5-won)} // ids 2 and 3
			wantList(t, "cancelled events", told, want...)
		}
	})
	// The poll that makes the old request due races the storing transaction:
	// whichever wins, one request is open and the service was told right.
	t.Run("due and change at the same moment", func(t *testing.T) {
		for range 20 {
			e, old := setup(t)
			body := e.change(old, 2*time.Hour)
			gate := make(chan struct{})
			e.receiver.SetCallGate(gate)
			var rec *httptest.ResponseRecorder
			var wg sync.WaitGroup
			wg.Go(func() { rec = e.submit(&e.alice, body) })
			e.waitCalls(2)
			e.clk.Advance(time.Hour)
			wg.Go(func() { <-gate; e.makeDue() })
			close(gate)
			wg.Wait()
			if rec.Code == 201 {
				wantList(t, "requests", e.requests(), "1 cancelled replaced", "2 scheduled")
				wantList(t, "cancelled events", e.told(), "1 replaced")
			} else {
				uWantErr(t, rec, 409, apierr.Conflict)
				wantList(t, "requests", e.requests(), "1 due")
				wantList(t, "cancelled events", e.told(), "2 not_stored")
			}
		}
	})
	// The insert fails after the old request was cancelled in the same
	// transaction: both roll back, and only the new one is announced.
	t.Run("a change that rolls back", func(t *testing.T) {
		e, old := setup(t)
		before := e.stored(old)
		rec := e.during(e.change(old, 2*time.Hour), func() {
			e.exec(`CREATE TRIGGER fail_insert BEFORE INSERT ON deployment_requests BEGIN SELECT RAISE(ABORT, 'disk trouble'); END`)
		})
		uWantErr(t, rec, 500, apierr.Internal)
		wantList(t, "requests", e.requests(), "1 scheduled")
		wantList(t, "cancelled events", e.told(), "2 not_stored")
		stands(t, e, before)
	})
}

func TestDEP12_CancelTellsTheService(t *testing.T) {
	e := newDepEnv(t)
	id := e.submitted(e.deploy(e.in(time.Hour), mods{"answers": mods{"channel": mods{"choice": "stable"},
		"build": mods{"preset": "latest_passed"}, "access_code": mods{"secret": testSecret}}}))
	uWantOK(t, e.cancel(&e.alice, id, ""), 200)
	e.flushEvents()
	evs := e.hook.EventsOfType(hourglass.EventDeploymentRequestCancelled)
	if len(evs) != 1 {
		t.Fatalf("%d cancelled events", len(evs))
	}
	ev := evs[0]
	want := jsonObj(t, fmt.Sprintf(`{"reason":"holder","request":{"id":%d,"replaces":null,"action":"deploy","phase":"cancelled","overdue":false,
		"run_at":"2026-11-19T11:00:00.000Z","due_at":null,"created_at":"2026-11-19T10:00:00.000Z","release_when_deleted":false,"status":null,
		"answers":{"channel":{"choice":"stable"},"build":{"preset":"latest_passed"},"access_code":{"secret_given":true}},
		"user":{"id":%d,"username":%q,"email":%q,"name":%q},
		"setup":{"name":"lab-03","labels":{"tier":"gold"},"details":{"k":1}},
		"hold":{"id":%d,"acquired_at":"2026-11-19T10:00:00.000Z"}}}`, id, e.alice.user.ID, e.alice.user.Username, e.alice.user.Email, e.alice.user.Name, e.h.ID))
	if !reflect.DeepEqual(ev.Data, map[string]any(want)) {
		t.Errorf("data %s\nwant %s", adBytes(ev.Data), adBytes(want))
	}
	if ev.User == nil || ev.User.ID != e.alice.user.ID || ev.Setup == nil || ev.Setup.Name != "lab-03" || ev.Hold == nil || ev.Hold.ID != e.h.ID {
		t.Errorf("envelope %s", adBytes(ev))
	}
}

func TestDEP12_AdminCancelNeedsAReasonAndIsAudited(t *testing.T) {
	e := newDepEnv(t)
	id := e.submitted(e.deploy(e.in(time.Hour)))
	for _, body := range []string{"", `{}`, `{"reason":"  "}`, `{"reason":"` + strings.Repeat("a", 501) + `"}`} {
		if f, _ := adErr(t, e.send("POST", requestPath(id)+"/cancel", body), 400, apierr.Validation); f != "reason" {
			t.Errorf("%.20q: field %q", body, f)
		}
	}
	if got := e.phase(id); got != "scheduled" || len(e.audits("deployment_request.admin_cancel")) != 0 {
		t.Fatalf("phase %s after the refusals", got)
	}
	got := uWantOK(t, e.send("POST", requestPath(id)+"/cancel", `{"reason":" The lab moves today. "}`), 200)
	if got["phase"] != "cancelled" || got["end_reason"] != "admin" || got["end_note"] != "The lab moves today." {
		t.Errorf("answer %v", got)
	}
	audits := e.audits("deployment_request.admin_cancel")
	if len(audits) != 1 {
		t.Fatalf("%d audit rows", len(audits))
	}
	a := audits[0]
	base := fmt.Sprintf(`"action":"deploy","hold_id":%d,"setup":"lab-03","user_id":%d`, e.h.ID, e.alice.user.ID)
	if a.ActorID == nil || *a.ActorID != e.admin.ID || a.Target != fmt.Sprintf("deployment_request:%d", id) ||
		!reflect.DeepEqual(jsonObj(t, a.BeforeJSON), jsonObj(t, `{`+base+`,"phase":"scheduled"}`)) ||
		!reflect.DeepEqual(jsonObj(t, a.AfterJSON), jsonObj(t, `{`+base+`,"phase":"cancelled","reason":"The lab moves today."}`)) {
		t.Errorf("audit %+v", a)
	}
	wantList(t, "cancelled events", e.told(), "1 admin")
	uWantErr(t, e.send("POST", requestPath(id)+"/cancel", `{"reason":"Again."}`), 409, apierr.RequestEnded)

	// An admin who holds the setup cancels as its holder when giving no reason.
	boss := e.user("boss", store.StatusActive, store.RoleAdmin)
	h := e.hold(e.setup("lab-04", true, nil), boss.user.ID)
	path := fmt.Sprintf("/api/v1/setups/%d/deployment-requests", h.SetupID)
	own := idOf(uWantOK(t, e.do("POST", path, &boss, true, e.deploy(e.in(time.Hour), mods{"hold_id": h.ID})), 201))
	if got := uWantOK(t, e.cancel(&boss, own, ""), 200); got["end_reason"] != "holder" {
		t.Errorf("answer %v", got)
	}
	if n := len(e.audits("deployment_request.admin_cancel")); n != 1 {
		t.Errorf("%d audit rows after a holder's cancel", n)
	}
}

func TestDEP12_HolderCancelsAnOverdueRequest(t *testing.T) {
	e := newDepEnv(t)
	id := e.submitted(e.deploy())
	e.clk.Advance(10*time.Minute - time.Millisecond)
	uWantErr(t, e.cancel(&e.alice, id, ""), 409, apierr.Conflict)
	e.clk.Advance(time.Millisecond)
	if got := uWantOK(t, e.cancel(&e.alice, id, ""), 200); got["phase"] != "cancelled" || got["end_reason"] != "holder" || got["overdue"] != false {
		t.Errorf("answer %v", got)
	}
	wantList(t, "cancelled events", e.told(), "1 holder")

	// Once the service has reported, it is not overdue however long it takes.
	id = e.submitted(e.deploy())
	e.report(id, store.DeploymentInProgress)
	e.clk.Advance(24 * time.Hour)
	uWantErr(t, e.cancel(&e.alice, id, ""), 409, apierr.Conflict)
	e.report(id, store.DeploymentFailed)

	// The report and the cancel of an overdue request race: one of them wins.
	for range 20 {
		id = e.submitted(e.deploy())
		e.clk.Advance(10 * time.Minute)
		var rec *httptest.ResponseRecorder
		var reported error
		var wg sync.WaitGroup
		wg.Go(func() { rec = e.cancel(&e.alice, id, "") })
		wg.Go(func() {
			_, reported = e.st.SetDeploymentStatus(uBg, id, store.DeploymentStatus{Phase: store.DeploymentFailed,
				ObservedAt: e.clk.Now(), ReceivedAt: e.clk.Now(), Service: "deployer"})
		})
		wg.Wait()
		want := map[bool]string{true: "cancelled", false: "failed"}[rec.Code == 200]
		if got := e.phase(id); got != want || (rec.Code == 200) == (reported == nil) {
			t.Fatalf("cancel answered %d, the report %v, and the request is %s", rec.Code, reported, got)
		}
	}
}

func TestDEP12_HolderReadsWhyAnAdminEndedTheRequest(t *testing.T) {
	e := newDepEnv(t)
	own := e.submitted(e.deploy(e.in(time.Hour)))
	uWantOK(t, e.cancel(&e.alice, own, ""), 200)
	if got := e.read(&e.alice, own); got["end_reason"] != "holder" || got["end_note"] != nil {
		t.Errorf("the holder's own cancel reads %v", got)
	}
	id := e.submitted(e.deploy(e.in(time.Hour)))
	if got := e.read(&e.alice, id); got["end_reason"] != nil || got["end_note"] != nil {
		t.Errorf("an open request has %v", got)
	}
	uWantOK(t, e.send("POST", requestPath(id)+"/cancel", `{"reason":"The lab moves today."}`), 200)
	for _, s := range []*adSess{&e.alice, &e.adminS} {
		if got := e.read(s, id); got["end_reason"] != "admin" || got["end_note"] != "The lab moves today." {
			t.Errorf("reads %v", got)
		}
	}
}

// The hold ends, or its release is asked for, while the service decides.
func TestDEP6_AHoldThatEndsDuringTheCallStoresNothing(t *testing.T) {
	for name, c := range map[string]struct {
		change func(e *depEnv) error
		code   string
	}{
		"released":        {func(e *depEnv) error { return e.st.ReleaseHold(uBg, e.h.ID, &e.alice.user.ID, "", e.clk.Now()) }, apierr.HoldEnded},
		"pending release": {func(e *depEnv) error { _, err := e.st.SetReleaseRequested(uBg, e.h.ID, e.clk.Now()); return err }, apierr.Conflict},
		"released and acquired again": {func(e *depEnv) error {
			if err := e.st.ReleaseHold(uBg, e.h.ID, &e.alice.user.ID, "", e.clk.Now()); err != nil {
				return err
			}
			_, err := e.st.CreateHold(uBg, e.lab, e.alice.user.ID, e.clk.Now())
			return err
		}, apierr.HoldEnded},
	} {
		t.Run(name, func(t *testing.T) {
			e := newDepEnv(t)
			rec := e.during(e.deploy(mods{"hold_id": nil}), func() {
				if err := c.change(e); err != nil {
					t.Error(err)
				}
			})
			uWantErr(t, rec, 409, c.code)
			wantList(t, "requests", e.requests())
			wantList(t, "cancelled events", e.told(), "1 not_stored")
		})
	}
}

// The feature's mode at the time of storing is what the request keeps (DEP-29).
func TestDEP29_RequestKeepsTheModeItWasMadeIn(t *testing.T) {
	e := newDepEnv(t)
	e.mode(settings.AutomationTesting)
	if err := e.st.AddDeploymentTester(uBg, e.alice.user.ID, nil, e.clk.Now()); err != nil {
		t.Fatal(err)
	}
	first := e.submitted(e.deploy(e.in(time.Hour)))
	e.mode(settings.AutomationOn)
	second := e.submitted(e.change(first, 2*time.Hour))
	if a, b := e.stored(first).CreatedMode, e.stored(second).CreatedMode; a != "testing" || b != "on" {
		t.Errorf("modes %s and %s", a, b)
	}
}
