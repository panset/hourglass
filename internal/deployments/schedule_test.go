// SPDX-License-Identifier: MIT

package deployments

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/panset/hourglass/internal/deployform"
	"github.com/panset/hourglass/internal/settings"
	"github.com/panset/hourglass/internal/store"
	"github.com/panset/hourglass/pkg/hourglass"
	"github.com/panset/hourglass/pkg/hourglasstest"
)

// emitted calls f for each event, in Emit.
type emitted func(hourglass.Event)

func (f emitted) Emit(e hourglass.Event) { f(e) }

// scheduled stores a request for a time on a hold of its own.
func (e *env) scheduled(name string, at time.Time) int64 {
	e.t.Helper()
	user := e.user("holder-of-"+name, store.StatusActive, store.RoleDeveloper)
	setup, err := e.st.CreateSetup(bg, store.Setup{Name: name, Enabled: true, Labels: map[string]string{"tier": "gold"}, DetailsJSON: `{}`})
	if err != nil {
		e.t.Fatal(err)
	}
	h, err := e.st.CreateHold(bg, setup, user, hourglasstest.DefaultTime)
	if err != nil {
		e.t.Fatal(err)
	}
	id, err := e.st.NextDeploymentRequestID(bg)
	if err == nil {
		err = e.st.InsertDeploymentRequest(bg, store.DeploymentRequest{ID: id, HoldID: h.ID, SetupID: setup, UserID: user,
			Action: store.DeploymentDeploy, Phase: store.DeploymentScheduled, RunAt: &at, FormatVersion: deployform.RequestFormat,
			FormJSON: `{"fields":[]}`, AnswersJSON: `{}`, CreatedMode: "on", CreatedAt: hourglasstest.DefaultTime})
	}
	if err != nil {
		e.t.Fatal(err)
	}
	return id
}

func (e *env) request(id int64) store.DeploymentRequest {
	e.t.Helper()
	r, err := e.st.GetDeploymentRequest(bg, id)
	if err != nil {
		e.t.Fatal(err)
	}
	return r
}

// loopEnv is an env whose loop waits on a channel the test sends to.
type loopEnv struct {
	*env
	clk   *hourglasstest.FakeClock
	waits chan time.Duration // each wait the loop asks for
	wake  chan time.Time
	due   chan hourglass.Event
}

func newLoopEnv(t *testing.T) *loopEnv {
	e := &loopEnv{env: newEnv(t, 0), clk: hourglasstest.NewFakeClock(hourglasstest.DefaultTime),
		waits: make(chan time.Duration), wake: make(chan time.Time), due: make(chan hourglass.Event, 10)}
	d := e.svc.d
	d.Clock = e.clk
	d.After = func(w time.Duration) <-chan time.Time { e.waits <- w; return e.wake }
	e.svc = New(d)
	t.Cleanup(e.svc.Close)
	e.svc.Connect(emitted(func(ev hourglass.Event) { e.due <- ev }), nil)
	return e
}

// passed waits for the end of a pass and returns the ids it queued an event for.
func (e *loopEnv) passed() (ids []int64) {
	e.t.Helper()
	select {
	case w := <-e.waits:
		if w > DueEvery || w < DueEvery/2 {
			e.t.Errorf("the loop waits %v", w)
		}
	case <-time.After(10 * time.Second):
		e.t.Fatal("the loop made no pass")
	}
	for {
		select {
		case ev := <-e.due:
			if ev.Type != hourglass.EventDeploymentRequestDue {
				e.t.Errorf("event %s", ev.Type)
			}
			ids = append(ids, int64(ev.Data["request"].(map[string]any)["id"].(float64)))
		default:
			return ids
		}
	}
}

func TestDEP13_ScheduledRequestBecomesDueAtItsTime(t *testing.T) {
	if DueEvery > 5*time.Second {
		t.Errorf("the loop looks every %v: no margin on the 10 seconds a request may be late", DueEvery)
	}
	e := newLoopEnv(t)
	at := hourglasstest.DefaultTime.Add(time.Hour)
	first, second := e.scheduled("lab-03", at), e.scheduled("lab-04", at.Add(time.Second))
	e.putMode(settings.AutomationOff) // made earlier, it still runs to an end (DEP-1)

	ctx, cancel := context.WithCancel(bg)
	stopped := make(chan error, 1)
	go func() { stopped <- e.svc.Run(ctx) }()
	step := func(now time.Time, want ...int64) {
		t.Helper()
		e.clk.Set(now)
		e.wake <- time.Time{}
		if got := e.passed(); !reflect.DeepEqual(got, want) {
			t.Errorf("at %v due events for %v, want %v", now, got, want)
		}
	}
	if got := e.passed(); got != nil {
		t.Errorf("due events at the start: %v", got)
	}
	step(at.Add(-time.Millisecond))
	if r := e.request(first); r.Phase != store.DeploymentScheduled || r.DueAt != nil {
		t.Errorf("before its time: %+v", r)
	}
	step(at, first)
	if r := e.request(first); r.Phase != store.DeploymentDue || r.DueAt == nil || !r.DueAt.Equal(at) {
		t.Errorf("at its time: %+v", r)
	}
	step(at.Add(9*time.Second), second) // late: due_at is still the chosen time
	if r := e.request(second); r.DueAt == nil || !r.DueAt.Equal(at.Add(time.Second)) || r.UpdatedAt.Equal(*r.DueAt) {
		t.Errorf("late: %+v", r)
	}
	step(at.Add(20 * time.Second)) // each is told once
	cancel()
	select {
	case err := <-stopped:
		if !errors.Is(err, context.Canceled) {
			t.Errorf("Run returned %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("Run did not stop")
	}
}

// The due event is queued before the change commits, so that no cancel can
// commit and be queued ahead of it.
func TestDEP13_DueEventIsQueuedInsideTheTransaction(t *testing.T) {
	e := newEnv(t, 0)
	id := e.scheduled("lab-03", hourglasstest.DefaultTime)
	var evs []hourglass.Event
	e.svc.Connect(emitted(func(ev hourglass.Event) {
		if p := e.request(id).Phase; p != store.DeploymentScheduled { // read on another connection
			t.Errorf("the change was committed before the event was queued: %s", p)
		}
		evs = append(evs, ev)
	}), nil)
	if err := e.svc.RunOnce(bg); err != nil {
		t.Fatal(err)
	}
	if len(evs) != 1 || evs[0].Setup.Name != "lab-03" || evs[0].Hold == nil || evs[0].User == nil {
		t.Fatalf("events %+v", evs)
	}
	req := evs[0].Data["request"].(map[string]any)
	if req["phase"] != "due" || req["due_at"] != store.FormatTime(hourglasstest.DefaultTime) || len(evs[0].Data) != 1 {
		t.Errorf("data %v", evs[0].Data)
	}
	if p := e.request(id).Phase; p != store.DeploymentDue {
		t.Errorf("phase %s", p)
	}
}

// Overdue is worked out on each read and stored nowhere.
func TestDEP13_OverdueTenMinutesAfterDueWithNoStatus(t *testing.T) {
	e := newLoopEnv(t)
	at := hourglasstest.DefaultTime
	id := e.scheduled("lab-03", at)
	if err := e.svc.RunOnce(bg); err != nil {
		t.Fatal(err)
	}
	overdue := func(now time.Time) bool {
		t.Helper()
		e.clk.Set(now)
		open, err := e.svc.OpenRequests(bg)
		if err != nil || len(open.Requests) != 1 {
			t.Fatalf("open %+v, %v", open, err)
		}
		return open.Requests[0].Overdue
	}
	stored := e.request(id)
	if overdue(at.Add(10*time.Minute - time.Millisecond)) {
		t.Error("overdue before 10 minutes")
	}
	if !overdue(at.Add(10 * time.Minute)) {
		t.Error("not overdue after 10 minutes")
	}
	if got := e.request(id); !reflect.DeepEqual(got, stored) {
		t.Errorf("the stored request went from %+v to %+v", stored, got)
	}
	// The first report ends it, however long the work takes.
	if _, err := e.svc.Report(bg, "deployer", id, StatusReport{Phase: store.DeploymentInProgress}); err != nil {
		t.Fatal(err)
	}
	if overdue(at.Add(24 * time.Hour)) {
		t.Error("overdue with a report")
	}
}
