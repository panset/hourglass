// SPDX-License-Identifier: MIT

package store

import (
	"errors"
	"fmt"
	"reflect"
	"sync"
	"testing"
	"time"
)

// deploymentEnv is a store with one user holding one setup.
type deploymentEnv struct {
	*Store
	t     *testing.T
	user  User
	setup int64
	hold  Hold
}

func newDeploymentEnv(t *testing.T) *deploymentEnv {
	s := openTemp(t)
	u, setup := newUser(t, s, "alice"), newSetup(t, s, "lab-03")
	return &deploymentEnv{s, t, u, setup, must(s.CreateHold(ctx, setup, u.ID, t0))}
}

// request is a deploy request for now on the environment's hold, not stored.
func (e *deploymentEnv) request(at time.Time) DeploymentRequest {
	return DeploymentRequest{ID: must(e.NextDeploymentRequestID(ctx)), HoldID: e.hold.ID, SetupID: e.setup, UserID: e.user.ID,
		Action: DeploymentDeploy, Phase: DeploymentDue, DueAt: &at, FormatVersion: 1, FormJSON: `{"fields":[]}`,
		AnswersJSON: `{}`, CreatedMode: "on", CreatedAt: at}
}

func (e *deploymentEnv) insert(d DeploymentRequest) DeploymentRequest {
	e.t.Helper()
	if err := e.InsertDeploymentRequest(ctx, d); err != nil {
		e.t.Fatal(err)
	}
	return must(e.GetDeploymentRequest(ctx, d.ID))
}

// scheduled stores a request for the hold that runs at runAt.
func (e *deploymentEnv) scheduled(at, runAt time.Time) DeploymentRequest {
	e.t.Helper()
	d := e.request(at)
	d.Phase, d.RunAt, d.DueAt = DeploymentScheduled, &runAt, nil
	return e.insert(d)
}

func (e *deploymentEnv) report(id int64, phase string, at time.Time) DeploymentRequest {
	e.t.Helper()
	return must(e.SetDeploymentStatus(ctx, id, DeploymentStatus{Phase: phase, ObservedAt: at, ReceivedAt: at, Service: "deployer"}))
}

func requestIDs(ds []DeploymentRequest) []int64 {
	var ids []int64
	for _, d := range ds {
		ids = append(ids, d.ID)
	}
	return ids
}

// DEP-11: the index allows one open request per hold, in each open phase; each
// ending makes room for the next. An id is never drawn twice, whatever became
// of the attempt it was drawn for.
func TestDEP11_OneOpenRequestPerHold(t *testing.T) {
	e := newDeploymentEnv(t)
	refused := func(phase string) {
		t.Helper()
		if err := e.InsertDeploymentRequest(ctx, e.request(t0)); !errors.Is(err, ErrRequestOpen) {
			t.Errorf("a second request while one is %s: %v, want ErrRequestOpen", phase, err)
		}
	}
	d := e.scheduled(t0, t0.Add(time.Hour))
	refused("scheduled")
	must(0, e.Tx(ctx, func(tx *Tx) error { _, err := tx.MakeDeploymentRequestsDue(ctx, t0.Add(time.Hour)); return err }))
	refused("due")
	e.report(d.ID, DeploymentInProgress, t0)
	refused("in progress")
	for _, end := range []string{DeploymentSucceeded, DeploymentFailed, DeploymentCancelled} {
		if end == DeploymentCancelled {
			must(e.CancelDeploymentRequest(ctx, d.ID, []string{DeploymentDue}, DeploymentEndHolder, &e.user.ID, "", t0))
		} else {
			e.report(d.ID, end, t0)
		}
		d = e.insert(e.request(t0)) // fails the test when refused
	}

	other := newSetup(t, e.Store, "lab-04")
	second := e.request(t0)
	second.SetupID, second.HoldID = other, must(e.CreateHold(ctx, other, e.user.ID, t0)).ID
	e.insert(second) // the limit is per hold, not per user

	// The primary key is not mistaken for the open request.
	again := e.request(t0)
	again.ID = second.ID
	if err := e.InsertDeploymentRequest(ctx, again); !errors.Is(err, ErrConflict) {
		t.Errorf("an id used twice: %v, want ErrConflict", err)
	}

	// Ids: two at the same moment differ, and none returns after its row went.
	seen := map[int64]bool{}
	var highest int64
	var mu sync.Mutex
	draw := func() {
		id, err := e.NextDeploymentRequestID(ctx)
		mu.Lock()
		defer mu.Unlock()
		if err != nil || seen[id] {
			t.Errorf("drew id %d again (%v)", id, err)
		}
		seen[id] = true
		highest = max(highest, id)
	}
	var wg sync.WaitGroup
	for range 20 {
		wg.Add(1)
		go func() { defer wg.Done(); draw() }()
	}
	wg.Wait()
	must(e.sqldb.Exec(`DELETE FROM deployment_request_ids`))
	last := highest
	if draw(); highest != last+1 {
		t.Errorf("the id after %d, with every row deleted, is not above it: highest is %d", last, highest)
	}
}

func TestDeploymentFormRevisions(t *testing.T) {
	s := openTemp(t)
	if _, err := s.GetDeploymentForm(ctx); !errors.Is(err, ErrNotFound) {
		t.Fatalf("no form saved: %v", err)
	}
	u := newUser(t, s, "admin")
	for rev := int64(1); rev <= 3; rev++ {
		at := t0.Add(time.Duration(rev) * time.Minute)
		want := DeploymentForm{Revision: rev, FormatVersion: 1, DefinitionJSON: fmt.Sprintf(`{"n":%d}`, rev), UpdatedBy: &u.ID, UpdatedAt: at}
		if got := must(s.SaveDeploymentForm(ctx, 1, want.DefinitionJSON, &u.ID, at)); !reflect.DeepEqual(got, want) {
			t.Errorf("saved %+v, want %+v", got, want)
		}
		if got := must(s.GetDeploymentForm(ctx)); !reflect.DeepEqual(got, want) {
			t.Errorf("read %+v, want %+v", got, want)
		}
	}
}

func TestDeploymentTesters(t *testing.T) {
	s := openTemp(t)
	a, b := newUser(t, s, "a"), newUser(t, s, "b")
	must(0, s.AddDeploymentTester(ctx, b.ID, &a.ID, t0))
	must(0, s.AddDeploymentTester(ctx, a.ID, nil, t0.Add(time.Second)))
	if err := s.AddDeploymentTester(ctx, b.ID, nil, t0); !errors.Is(err, ErrConflict) {
		t.Errorf("a tester named twice: %v", err)
	}
	want := []DeploymentTester{{b.ID, &a.ID, t0}, {a.ID, nil, t0.Add(time.Second)}}
	if got := must(s.ListDeploymentTesters(ctx)); !reflect.DeepEqual(got, want) {
		t.Errorf("testers %+v, want %+v", got, want)
	}
	must(0, s.RemoveDeploymentTester(ctx, b.ID))
	if err := s.RemoveDeploymentTester(ctx, b.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("a tester removed twice: %v", err)
	}
	if must(s.IsDeploymentTester(ctx, b.ID)) || !must(s.IsDeploymentTester(ctx, a.ID)) {
		t.Error("want a and not b to be a tester")
	}
}

// Every column of a request survives the way in, a report and a cancel.
func TestDeploymentRequestRoundTrip(t *testing.T) {
	e := newDeploymentEnv(t)
	replaces, runAt := int64(1), t0.Add(time.Hour)
	want := DeploymentRequest{ID: 9, Replaces: &replaces, HoldID: e.hold.ID, SetupID: e.setup, UserID: e.user.ID,
		Action: DeploymentUndeploy, Phase: DeploymentScheduled, RunAt: &runAt, ReleaseWhenDeleted: true, FormatVersion: 1,
		FormJSON: `{"fields":[]}`, AnswersJSON: `{"build":{"text":"12"}}`, CreatedMode: "testing", CreatedAt: t0, UpdatedAt: t0}
	if got := e.insert(want); !reflect.DeepEqual(got, want) {
		t.Fatalf("stored %+v\nwant   %+v", got, want)
	}
	report := DeploymentStatus{Phase: DeploymentInProgress, Message: "Step 1.", ObservedAt: runAt, ReceivedAt: runAt.Add(time.Second),
		Service: "deployer", ResolvedJSON: `{"build":"12.1"}`}
	if _, err := e.SetDeploymentStatus(ctx, 9, report); !errors.Is(err, ErrConflict) {
		t.Errorf("a report on a scheduled request: %v", err)
	}

	due := func(now time.Time) (out []DeploymentRequest) {
		must(0, e.Tx(ctx, func(tx *Tx) (err error) { out, err = tx.MakeDeploymentRequestsDue(ctx, now); return err }))
		return out
	}
	if got := due(runAt.Add(-time.Millisecond)); len(got) != 0 {
		t.Errorf("due before its time: %+v", got)
	}
	late := runAt.Add(5 * time.Hour)
	want.Phase, want.DueAt, want.UpdatedAt = DeploymentDue, &runAt, late
	if got := due(late); len(got) != 1 || !reflect.DeepEqual(got[0], want) {
		t.Errorf("made due %+v\nwant %+v", got, want)
	}
	if got := due(late); len(got) != 0 {
		t.Errorf("made due twice: %+v", got)
	}

	want.Phase, want.StatusMessage, want.StatusService, want.ResolvedJSON = report.Phase, report.Message, report.Service, report.ResolvedJSON
	want.StatusObservedAt, want.StatusReceivedAt, want.UpdatedAt = &report.ObservedAt, &report.ReceivedAt, report.ReceivedAt
	if got := must(e.SetDeploymentStatus(ctx, 9, report)); !reflect.DeepEqual(got, want) {
		t.Errorf("reported %+v\nwant %+v", got, want)
	}
	// A cancel names the phases it may end; nothing else moves.
	if _, err := e.CancelDeploymentRequest(ctx, 9, []string{DeploymentScheduled, DeploymentDue}, DeploymentEndHolder, nil, "", late); !errors.Is(err, ErrConflict) {
		t.Errorf("cancel of a request in progress: %v", err)
	}
	want.Phase, want.EndReason, want.EndedBy, want.EndNote = DeploymentCancelled, DeploymentEndAdmin, &e.user.ID, "Stuck."
	want.UpdatedAt, want.EndedAt = late, &late
	if got := must(e.CancelDeploymentRequest(ctx, 9, []string{DeploymentInProgress}, DeploymentEndAdmin, &e.user.ID, "Stuck.", late)); !reflect.DeepEqual(got, want) {
		t.Errorf("cancelled %+v\nwant %+v", got, want)
	}
	// Ended is ended, and an unknown id is its own answer.
	if _, err := e.CancelDeploymentRequest(ctx, 9, []string{DeploymentCancelled}, DeploymentEndHolder, nil, "", late); !errors.Is(err, ErrConflict) {
		t.Errorf("cancel of an ended request: %v", err)
	}
	if _, err := e.SetDeploymentStatus(ctx, 9, report); !errors.Is(err, ErrConflict) {
		t.Errorf("a report on an ended request: %v", err)
	}
	if _, err := e.SetDeploymentStatus(ctx, 99, report); !errors.Is(err, ErrNotFound) {
		t.Errorf("a report on an unknown request: %v", err)
	}
	// A final report without resolved values keeps the ones reported before.
	d := e.insert(e.request(t0))
	must(e.SetDeploymentStatus(ctx, d.ID, report))
	if d = e.report(d.ID, DeploymentSucceeded, late); d.ResolvedJSON != report.ResolvedJSON || d.EndedAt == nil || d.EndReason != "" {
		t.Errorf("after the final report: %+v", d)
	}
}

// A7: a hold that ends takes its open request with it; a release that waits
// leaves one in progress alone. Requests of other holds are not touched.
func TestCancelOpenDeploymentRequestsForHold(t *testing.T) {
	for _, reason := range []string{DeploymentEndHoldReleased, DeploymentEndHoldTransferred, DeploymentEndHoldReleasing} {
		for _, phase := range []string{DeploymentScheduled, DeploymentDue, DeploymentInProgress, DeploymentSucceeded} {
			t.Run(reason+"/"+phase, func(t *testing.T) {
				e := newDeploymentEnv(t)
				var d DeploymentRequest
				if phase == DeploymentScheduled {
					d = e.scheduled(t0, t0.Add(time.Hour))
				} else if d = e.insert(e.request(t0)); phase != DeploymentDue {
					d = e.report(d.ID, phase, t0)
				}
				setup := newSetup(t, e.Store, "lab-04")
				other := e.request(t0)
				other.SetupID, other.HoldID = setup, must(e.CreateHold(ctx, setup, e.user.ID, t0)).ID
				other = e.insert(other)

				now := t0.Add(time.Minute)
				var got []DeploymentRequest
				must(0, e.Tx(ctx, func(tx *Tx) (err error) {
					got, err = tx.CancelOpenDeploymentRequestsForHold(ctx, e.hold.ID, reason, now)
					return err
				}))
				if ends := phase != DeploymentSucceeded && !(phase == DeploymentInProgress && reason == DeploymentEndHoldReleasing); ends {
					d.Phase, d.EndReason, d.UpdatedAt, d.EndedAt = DeploymentCancelled, reason, now, &now
					if len(got) != 1 || !reflect.DeepEqual(got[0], d) {
						t.Errorf("ended %+v, want %+v", got, d)
					}
				} else if len(got) != 0 {
					t.Errorf("ended %+v, want nothing", got)
				}
				if now := must(e.GetDeploymentRequest(ctx, d.ID)); !reflect.DeepEqual(now, d) {
					t.Errorf("the request is %+v, want %+v", now, d)
				}
				if now := must(e.GetDeploymentRequest(ctx, other.ID)); !reflect.DeepEqual(now, other) {
					t.Errorf("another hold's request changed: %+v", now)
				}
			})
		}
	}
	e := newDeploymentEnv(t)
	if err := e.Tx(ctx, func(tx *Tx) error {
		_, err := tx.CancelOpenDeploymentRequestsForHold(ctx, e.hold.ID, DeploymentEndHolder, t0)
		return err
	}); err == nil {
		t.Error("a reason that is no change of the hold was accepted")
	}
}

// A6: only a succeeded undeploy with the option, as the latest request of an
// active hold, asks for the release.
func TestHoldsToReleaseAfterUndeploy(t *testing.T) {
	e := newDeploymentEnv(t)
	check := func(what string, want ...int64) {
		t.Helper()
		if got := must(e.HoldsToReleaseAfterUndeploy(ctx)); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: holds %v, want %v", what, got, want)
		}
	}
	run := func(action string, option bool, end string) {
		d := e.request(t0) // all at one moment: the id then says which is the latest
		d.Action, d.ReleaseWhenDeleted = action, option
		e.report(e.insert(d).ID, end, t0)
	}
	check("no request")
	run(DeploymentUndeploy, false, DeploymentSucceeded)
	check("option off")
	run(DeploymentUndeploy, true, DeploymentFailed)
	check("failed")
	run(DeploymentUndeploy, true, DeploymentSucceeded)
	check("succeeded with the option", e.hold.ID)
	d := e.insert(e.request(t0))
	check("a later request, open")
	must(e.CancelDeploymentRequest(ctx, d.ID, []string{DeploymentDue}, DeploymentEndHolder, nil, "", t0))
	check("a later request, cancelled")
	run(DeploymentUndeploy, true, DeploymentSucceeded)
	check("again", e.hold.ID)
	must(0, e.ReleaseHold(ctx, e.hold.ID, &e.user.ID, "", t0))
	check("the hold has ended")
}

// DEP-14: a poll confirms a success once. Only the latest request of an active
// hold can be confirmed, by a poll that started after the report, and nothing
// clears or moves the time.
func TestDEP14_ConfirmedAtIsSetOnceAndNeverCleared(t *testing.T) {
	reported := t0.Add(time.Minute)
	poll := reported.Add(time.Minute)
	confirm := func(e *deploymentEnv, at time.Time, ids ...int64) {
		e.t.Helper()
		must(0, e.Tx(ctx, func(tx *Tx) error { return tx.ConfirmDeploymentRequests(ctx, ids, at) }))
	}
	same := func(t *testing.T, what string, got, want DeploymentRequest) {
		t.Helper()
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: %+v\nwant %+v", what, got, want)
		}
	}

	t.Run("set once", func(t *testing.T) {
		e := newDeploymentEnv(t)
		in := e.request(t0)
		in.ConfirmedAt = &poll // an insert does not write it
		d := e.insert(in)
		if d.ConfirmedAt != nil {
			t.Errorf("confirmed when inserted: %v", d.ConfirmedAt)
		}
		if d = e.report(d.ID, DeploymentSucceeded, reported); d.ConfirmedAt != nil {
			t.Errorf("confirmed by the report: %v", d.ConfirmedAt)
		}
		other := newSetup(t, e.Store, "lab-04")
		second := e.request(t0)
		second.SetupID, second.HoldID = other, must(e.CreateHold(ctx, other, e.user.ID, t0)).ID
		second = e.insert(second)
		second = e.report(second.ID, DeploymentSucceeded, reported)

		confirm(e, poll) // no ids
		same(t, "after a poll that confirms nothing", must(e.GetDeploymentRequest(ctx, d.ID)), d)
		confirm(e, poll, d.ID)
		d.ConfirmedAt = &poll // and no other column, updated_at included
		same(t, "confirmed", must(e.GetDeploymentRequest(ctx, d.ID)), d)
		same(t, "a request that was not named", must(e.GetDeploymentRequest(ctx, second.ID)), second)

		later := poll.Add(time.Hour)
		confirm(e, later, d.ID, second.ID)
		same(t, "confirmed twice", must(e.GetDeploymentRequest(ctx, d.ID)), d)
		second.ConfirmedAt = &later
		same(t, "named beside a confirmed one", must(e.GetDeploymentRequest(ctx, second.ID)), second)

		// What may still be tried on the request, or happen to its hold, keeps it.
		if _, err := e.SetDeploymentStatus(ctx, d.ID, DeploymentStatus{Phase: DeploymentFailed, ObservedAt: later, ReceivedAt: later}); !errors.Is(err, ErrConflict) {
			t.Errorf("a report on a confirmed request: %v", err)
		}
		e.insert(e.request(later))
		must(0, e.ReleaseHold(ctx, e.hold.ID, &e.user.ID, "", later))
		same(t, "after a later request and the release", must(e.GetDeploymentRequest(ctx, d.ID)), d)
	})

	for _, phase := range []string{DeploymentScheduled, DeploymentDue, DeploymentInProgress, DeploymentFailed, DeploymentCancelled} {
		t.Run("not set when "+phase, func(t *testing.T) {
			e := newDeploymentEnv(t)
			var d DeploymentRequest
			switch phase {
			case DeploymentScheduled:
				d = e.scheduled(t0, t0.Add(time.Hour))
			case DeploymentDue:
				d = e.insert(e.request(t0))
			case DeploymentCancelled:
				d = e.insert(e.request(t0))
				d = must(e.CancelDeploymentRequest(ctx, d.ID, []string{DeploymentDue}, DeploymentEndHolder, nil, "", reported))
			default:
				d = e.report(e.insert(e.request(t0)).ID, phase, reported)
			}
			confirm(e, poll, d.ID)
			if d.ConfirmedAt != nil {
				t.Errorf("confirmed before any poll: %v", d.ConfirmedAt)
			}
			same(t, "after the poll", must(e.GetDeploymentRequest(ctx, d.ID)), d)
		})
	}

	// Each case starts from a success the poll can confirm, and breaks one
	// condition of the query.
	for _, c := range []struct {
		name  string
		at    time.Time
		do    func(e *deploymentEnv, d DeploymentRequest)
		found bool
	}{
		{"a success", poll, nil, true},
		{"reported just before the poll", reported.Add(time.Millisecond), nil, true},
		{"on a hold pending release", poll, func(e *deploymentEnv, _ DeploymentRequest) {
			must(e.SetReleaseRequested(ctx, e.hold.ID, reported))
		}, true},
		{"confirmed already", poll, func(e *deploymentEnv, d DeploymentRequest) { confirm(e, poll, d.ID) }, false},
		{"reported when the poll started", reported, nil, false},
		{"reported after the poll started", reported.Add(-time.Millisecond), nil, false},
		// Stored at the same moment: the id then says which is the latest.
		{"not the latest", poll, func(e *deploymentEnv, _ DeploymentRequest) { e.insert(e.request(t0)) }, false},
		{"not the latest, which failed", poll, func(e *deploymentEnv, _ DeploymentRequest) {
			e.report(e.insert(e.request(t0)).ID, DeploymentFailed, reported)
		}, false},
		{"the hold has ended", poll, func(e *deploymentEnv, _ DeploymentRequest) {
			must(0, e.ReleaseHold(ctx, e.hold.ID, &e.user.ID, "", reported))
		}, false},
	} {
		t.Run("query/"+c.name, func(t *testing.T) {
			e := newDeploymentEnv(t)
			d := e.report(e.insert(e.request(t0)).ID, DeploymentSucceeded, reported)
			if c.do != nil {
				c.do(e, d)
			}
			var want []DeploymentRequest
			if c.found {
				want = append(want, d)
			}
			if got := must(e.DeploymentRequestsToConfirm(ctx, c.at)); len(got) != len(want) || (c.found && !reflect.DeepEqual(got, want)) {
				t.Errorf("can confirm %+v\nwant %+v", got, want)
			}
		})
	}
	t.Run("query/failed", func(t *testing.T) {
		e := newDeploymentEnv(t)
		e.report(e.insert(e.request(t0)).ID, DeploymentFailed, reported)
		if got := must(e.DeploymentRequestsToConfirm(ctx, poll)); len(got) != 0 {
			t.Errorf("can confirm %+v, want nothing", got)
		}
	})
}

func TestDeploymentRequestLists(t *testing.T) {
	e := newDeploymentEnv(t)
	if _, err := e.LatestDeploymentRequest(ctx, e.hold.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("the latest of none: %v", err)
	}
	if must(e.HasOpenDeploymentRequest(ctx)) || len(must(e.LatestDeploymentRequestsOfUser(ctx, e.user.ID))) != 0 {
		t.Error("requests found in an empty table")
	}
	testing1 := e.request(t0)
	testing1.CreatedMode = "testing"
	e.report(e.insert(testing1).ID, DeploymentFailed, t0)
	testing2 := e.request(t0)
	testing2.CreatedMode = "testing"
	e.report(e.insert(testing2).ID, DeploymentSucceeded, t0.Add(time.Minute))
	open := e.insert(e.request(t0.Add(time.Hour)))

	if ok, bad, err := e.CountTesterDeploymentRequests(ctx); ok != 1 || bad != 1 || err != nil {
		t.Errorf("testers' requests: %d succeeded, %d failed, %v; want 1 and 1", ok, bad, err)
	}
	if got := requestIDs(must(e.LastEndedDeploymentRequests(ctx))); !reflect.DeepEqual(got, []int64{testing2.ID}) {
		t.Errorf("last ended per setup %v, want %d", got, testing2.ID)
	}
	if got := requestIDs(must(e.ListOpenDeploymentRequests(ctx))); !reflect.DeepEqual(got, []int64{open.ID}) || !open.Open() {
		t.Errorf("open %v, want %d", got, open.ID)
	}
	if !must(e.HasOpenDeploymentRequest(ctx)) || must(e.LatestDeploymentRequest(ctx, e.hold.ID)).ID != open.ID {
		t.Error("the open request is not found")
	}
	if got := must(e.LatestDeploymentRequestsOfUser(ctx, e.user.ID)); len(got) != 1 || got[e.hold.ID].ID != open.ID {
		t.Errorf("latest by hold %+v", got)
	}
	must(0, e.ReleaseHold(ctx, e.hold.ID, &e.user.ID, "", t0))
	if got := must(e.LatestDeploymentRequestsOfUser(ctx, e.user.ID)); len(got) != 0 {
		t.Errorf("requests of a released hold listed: %+v", got)
	}
}

func TestDeploymentCallsAndPrune(t *testing.T) {
	e := newDeploymentEnv(t)
	if _, err := e.LastDeploymentTestCall(ctx); !errors.Is(err, ErrNotFound) {
		t.Errorf("no test call yet: %v", err)
	}
	cutoff := t0.Add(time.Hour)
	call := func(id *int64, at time.Time) DeploymentCall {
		c := DeploymentCall{At: at, Kind: DeploymentCallSubmit, Action: DeploymentDeploy, RequestID: id, SetupName: "lab-03",
			UserID: &e.user.ID, Outcome: DeploymentCallNotDelivered, Reason: "timeout", Message: "m", DurationMS: 30000}
		if id == nil {
			c = DeploymentCall{At: at, Kind: DeploymentCallTest, Action: DeploymentDeploy, Outcome: DeploymentCallAccepted}
		}
		c.ID = must(e.InsertDeploymentCall(ctx, c))
		return c
	}
	// Before the cutoff: an ended request, an attempt that stored nothing, a
	// test, and a request scheduled for much later. From the cutoff on: another
	// attempt.
	ended := e.insert(e.request(t0))
	call(&ended.ID, t0)
	e.report(ended.ID, DeploymentFailed, t0)
	refused := must(e.NextDeploymentRequestID(ctx))
	call(&refused, t0)
	test := call(nil, t0)
	open := e.scheduled(t0, t0.AddDate(1, 0, 0))
	recent := must(e.NextDeploymentRequestID(ctx))
	kept := call(&recent, cutoff)

	if got := must(e.LastDeploymentTestCall(ctx)); !reflect.DeepEqual(got, test) {
		t.Errorf("last test %+v, want %+v", got, test)
	}
	if got := must(e.ListDeploymentCalls(ctx, 2)); !reflect.DeepEqual(got, []DeploymentCall{kept, test}) {
		t.Errorf("calls %+v, want %+v", got, []DeploymentCall{kept, test})
	}
	// Three calls, one request, three ids.
	if n := must(e.PruneDeployments(ctx, cutoff)); n != 7 {
		t.Errorf("pruned %d rows, want 7", n)
	}
	if got := must(e.ListDeploymentCalls(ctx, 10)); !reflect.DeepEqual(got, []DeploymentCall{kept}) {
		t.Errorf("calls after the prune %+v", got)
	}
	if _, err := e.GetDeploymentRequest(ctx, ended.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("the ended request after the prune: %v", err)
	}
	if got := must(e.GetDeploymentRequest(ctx, open.ID)); !reflect.DeepEqual(got, open) {
		t.Errorf("the open request after the prune: %+v", got)
	}
	ids := must(collect(ctx, e.db, scanID, `SELECT id FROM deployment_request_ids`))
	if !reflect.DeepEqual(ids, []int64{recent}) {
		t.Errorf("ids after the prune %v, want %d", ids, recent)
	}
	if n := must(e.PruneDeployments(ctx, cutoff)); n != 0 {
		t.Errorf("a second prune deleted %d rows", n)
	}
	if id := must(e.NextDeploymentRequestID(ctx)); id != recent+1 {
		t.Errorf("the next id is %d, want %d", id, recent+1)
	}
}

// "The latest request of a hold" is the one stored last, and the id decides
// only between two stored at the same time. An id is drawn before the
// integration service is asked, so a slow submit can be stored after a quicker
// one that has the higher id. Every query that asks for the latest must agree.
func TestDEP19_LatestIsByTimeOfStoringThenID(t *testing.T) {
	late := t0.Add(time.Minute)
	for _, c := range []struct {
		name          string
		first, second time.Time // when the lower and the higher id were stored
		latestIsFirst bool
	}{
		{"the higher id stored later", t0, late, false},
		{"the lower id stored later", late, t0, true},
		{"both at once", t0, t0, false},
	} {
		for _, option := range []bool{true, false} { // of the latest; the other has the opposite
			t.Run(fmt.Sprintf("%s/release %v", c.name, option), func(t *testing.T) {
				e := newDeploymentEnv(t)
				store := func(at time.Time, release bool) DeploymentRequest {
					d := e.request(at)
					d.Action, d.ReleaseWhenDeleted = DeploymentUndeploy, release
					return d
				}
				latest := store(c.first, option == c.latestIsFirst)
				other := store(c.second, option != c.latestIsFirst)
				if !c.latestIsFirst {
					latest, other = other, latest
				}
				for _, d := range []DeploymentRequest{latest, other} { // the order of inserting does not matter
					e.insert(d)
					e.report(d.ID, DeploymentSucceeded, late)
				}
				if got := must(e.LatestDeploymentRequest(ctx, e.hold.ID)).ID; got != latest.ID {
					t.Errorf("LatestDeploymentRequest: %d, want %d", got, latest.ID)
				}
				if got := must(e.LatestDeploymentRequestsOfUser(ctx, e.user.ID))[e.hold.ID].ID; got != latest.ID {
					t.Errorf("LatestDeploymentRequestsOfUser: %d, want %d", got, latest.ID)
				}
				var release []int64
				if option {
					release = []int64{e.hold.ID}
				}
				if got := must(e.HoldsToReleaseAfterUndeploy(ctx)); !reflect.DeepEqual(got, release) {
					t.Errorf("HoldsToReleaseAfterUndeploy: %v, want %v", got, release)
				}
				if got := requestIDs(must(e.DeploymentRequestsToConfirm(ctx, late.Add(time.Minute)))); !reflect.DeepEqual(got, []int64{latest.ID}) {
					t.Errorf("DeploymentRequestsToConfirm: %v, want %d", got, latest.ID)
				}
				must(e.PruneDeployments(ctx, late.Add(time.Hour)))
				if got := e.storedIDs(); !reflect.DeepEqual(got, []int64{latest.ID}) {
					t.Errorf("PruneDeployments kept %v, want %d", got, latest.ID)
				}
			})
		}
	}
}

func (e *deploymentEnv) storedIDs() []int64 {
	return must(collect(ctx, e.db, scanID, `SELECT id FROM deployment_requests ORDER BY id`))
}

// Answer 9: an ended request goes 90 days after its end, except the latest one
// of a hold that has not ended. Its call and id rows go as usual.
func TestDEP19_PruneKeepsTheLatestRequestOfAnActiveHold(t *testing.T) {
	const keep = 90 * 24 * time.Hour
	for _, end := range []string{DeploymentSucceeded, DeploymentFailed, DeploymentCancelled} {
		t.Run(end, func(t *testing.T) {
			e := newDeploymentEnv(t)
			now := t0
			run := func() int64 { // a request that ends now, with its call
				d := e.insert(e.request(now))
				must(e.InsertDeploymentCall(ctx, DeploymentCall{At: now, Kind: DeploymentCallSubmit, Action: DeploymentDeploy,
					RequestID: &d.ID, Outcome: DeploymentCallAccepted}))
				if end == DeploymentCancelled {
					must(e.CancelDeploymentRequest(ctx, d.ID, []string{DeploymentDue}, DeploymentEndHolder, nil, "", now))
				} else {
					e.report(d.ID, end, now)
				}
				return d.ID
			}
			kept := func(what string, want ...int64) {
				t.Helper()
				must(e.PruneDeployments(ctx, now.Add(-keep)))
				if got := e.storedIDs(); !reflect.DeepEqual(got, want) {
					t.Errorf("%s: requests %v, want %v", what, got, want)
				}
			}
			run()
			now = now.Add(time.Hour)
			second := run()
			now = now.Add(keep + time.Hour)
			kept("two old requests of an active hold", second)
			if n := len(must(e.ListDeploymentCalls(ctx, 10))); n != 0 {
				t.Errorf("%d call rows left", n)
			}
			if ids := must(collect(ctx, e.db, scanID, `SELECT id FROM deployment_request_ids`)); len(ids) != 0 {
				t.Errorf("id rows left: %v", ids)
			}
			must(e.SetReleaseRequested(ctx, e.hold.ID, now))
			kept("pending release is still active", second)

			third := e.insert(e.request(now))
			kept("a later request, still open", third.ID)
			e.report(third.ID, DeploymentFailed, now)
			must(0, e.ReleaseHold(ctx, e.hold.ID, &e.user.ID, "", now))
			kept("the hold ended, its request is young", third.ID)
			now = now.Add(keep + time.Hour)
			kept("the hold ended")
		})
	}
}
