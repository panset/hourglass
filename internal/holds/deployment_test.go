// SPDX-License-Identifier: MIT

package holds

import (
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/panset/hourglass/internal/store"
	"github.com/panset/hourglass/pkg/hourglass"
	"github.com/panset/hourglass/pkg/hourglasstest"
)

// What a change of a hold does to its open deployment request
// (docs/design/deployment-requests.md, A7). A pending release that completes
// is the collector's, and is tested there under the same name.

// depFixture is a held setup with an offer to a teammate, and an admin.
type depFixture struct {
	*env
	path      string // of the database
	h         Hold
	to, admin int64
}

func newDepFixture(t *testing.T) *depFixture {
	t.Helper()
	path := filepath.Join(t.TempDir(), "h.db")
	st, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	e := &env{t: t, st: st, clk: hourglasstest.NewFakeClock(time.Time{}), rec: &recorder{}, prov: true,
		poll: &fakePoll{ok: true, reported: map[string]bool{}}}
	e.build(e.rec)
	f := &depFixture{env: e, path: path, to: e.user("target", 100, store.RoleDeveloper), admin: e.user("boss", 0, store.RoleAdmin)}
	owner := e.user("owner", 100, store.RoleDeveloper)
	for _, id := range []int64{owner, f.to} {
		if err := st.SetUserStatus(bg, id, store.StatusActive); err != nil {
			t.Fatal(err)
		}
	}
	if f.h, err = e.svc.Acquire(bg, owner, e.setup("shared", true)); err != nil {
		t.Fatal(err)
	}
	return f
}

func (f *depFixture) offer() {
	f.t.Helper()
	if err := f.svc.Transfer(bg, f.h.UserID, f.h.ID, "offer", "target@example.test", 0); err != nil {
		f.t.Fatal(err)
	}
}

// request stores a deploy request of the hold, in an open phase.
func (f *depFixture) request(phase string) store.DeploymentRequest {
	f.t.Helper()
	id, err := f.st.NextDeploymentRequestID(bg)
	if err != nil {
		f.t.Fatal(err)
	}
	now := f.clk.Now()
	d := store.DeploymentRequest{ID: id, HoldID: f.h.ID, SetupID: f.h.SetupID, UserID: f.h.UserID, Action: store.DeploymentDeploy,
		Phase: store.DeploymentDue, DueAt: &now, FormatVersion: 1, FormJSON: `{"fields":[]}`,
		AnswersJSON: `{"access_code":{"secret_given":true}}`, CreatedMode: "on", CreatedAt: now}
	if phase == store.DeploymentScheduled {
		at := now.Add(time.Hour)
		d.Phase, d.RunAt, d.DueAt = phase, &at, nil
	}
	if err := f.st.InsertDeploymentRequest(bg, d); err != nil {
		f.t.Fatal(err)
	}
	if phase == store.DeploymentInProgress {
		if _, err := f.st.SetDeploymentStatus(bg, id, store.DeploymentStatus{Phase: phase, ObservedAt: now, ReceivedAt: now, Service: "deployer"}); err != nil {
			f.t.Fatal(err)
		}
	}
	return f.stored(id)
}

func (f *depFixture) stored(id int64) store.DeploymentRequest {
	f.t.Helper()
	d, err := f.st.GetDeploymentRequest(bg, id)
	if err != nil {
		f.t.Fatal(err)
	}
	return d
}

// exec changes the database on its own connection.
func (f *depFixture) exec(q string) {
	f.t.Helper()
	db, err := sql.Open("sqlite", "file:"+f.path+"?_pragma=busy_timeout(10000)")
	if err == nil {
		_, err = db.Exec(q)
		db.Close()
	}
	if err != nil {
		f.t.Fatal(err)
	}
}

// commitFails makes the commit of any transaction that cancels a request fail,
// after every statement of it went well: a foreign key checked at the commit.
const commitFails = `CREATE TABLE never (id INTEGER REFERENCES users(id) DEFERRABLE INITIALLY DEFERRED);
	CREATE TRIGGER never_commits AFTER UPDATE ON deployment_requests WHEN NEW.phase = 'cancelled'
	BEGIN INSERT INTO never VALUES (-1); END`

// endings are the changes of a hold that this package makes.
var endings = []struct {
	name    string
	prepare func(f *depFixture) // before the request is made
	do      func(f *depFixture) error
	reason  string
	event   string // the hold's own event
	spares  string // the phase that survives
}{
	{"released by the holder", nil, func(f *depFixture) error {
		_, err := f.svc.Release(bg, f.h.UserID, f.h.ID, ReleaseOpts{})
		return err
	}, store.DeploymentEndHoldReleased, hourglass.EventHoldReleased, ""},
	{"forced by an admin", nil, func(f *depFixture) error {
		_, err := f.svc.Release(bg, f.admin, f.h.ID, ReleaseOpts{Force: true, Reason: "needed"})
		return err
	}, store.DeploymentEndHoldReleased, hourglass.EventHoldReleased, ""},
	{"released by a service", nil, func(f *depFixture) error {
		_, err := f.svc.ReleaseByService(bg, "reaper", f.h.ID, "idle")
		return err
	}, store.DeploymentEndHoldReleased, hourglass.EventHoldReleased, ""},
	{"transfer accepted", (*depFixture).offer, func(f *depFixture) error {
		return f.svc.Transfer(bg, f.to, f.h.ID, "accept", "", 1)
	}, store.DeploymentEndHoldTransferred, hourglass.EventHoldTransferred, ""},
	{"release requested while deployed", func(f *depFixture) { f.poll.reported["shared"] = true }, func(f *depFixture) error {
		h, err := f.svc.Release(bg, f.h.UserID, f.h.ID, ReleaseOpts{})
		if err == nil && !Pending(h) {
			err = errors.New("the release is not pending")
		}
		return err
	}, store.DeploymentEndHoldReleasing, hourglass.EventHoldReleasing, store.DeploymentInProgress},
}

func TestDEP20_ARequestEndsWithItsHold(t *testing.T) {
	open := []string{store.DeploymentScheduled, store.DeploymentDue, store.DeploymentInProgress}
	for _, way := range endings {
		for _, phase := range open {
			t.Run(way.name+"/"+phase, func(t *testing.T) {
				f := newDepFixture(t)
				if way.prepare != nil {
					way.prepare(f)
				}
				d := f.request(phase)
				before := len(f.rec.types())
				f.clk.Advance(time.Minute)
				if err := way.do(f); err != nil {
					t.Fatal(err)
				}
				got, events := f.stored(d.ID), f.rec.types()[before:]
				if phase == way.spares {
					if !reflect.DeepEqual(got, d) || f.rec.count(hourglass.EventDeploymentRequestCancelled) != 0 {
						t.Fatalf("a request in progress did not run on: %+v, events %v", got, events)
					}
					return
				}
				now := f.clk.Now()
				d.Phase, d.EndReason, d.UpdatedAt, d.EndedAt = store.DeploymentCancelled, way.reason, now, &now
				if !reflect.DeepEqual(got, d) {
					t.Errorf("the request is %+v\nwant %+v", got, d)
				}
				// The service hears of it once, and never after the hold's end.
				want := []string{hourglass.EventDeploymentRequestCancelled, way.event}
				switch way.event {
				case hourglass.EventHoldReleasing: // queued in the transaction (EXT-6), so first
					want[0], want[1] = want[1], want[0]
				case hourglass.EventHoldTransferred: // accepting asks the veto hooks first
					want = append([]string{hourglass.EventHoldAcquiring}, want...)
				}
				if !reflect.DeepEqual(events, want) {
					t.Errorf("events %v, want %v", events, want)
				}
				ev := f.rec.last(hourglass.EventDeploymentRequestCancelled)
				req, _ := ev.Data["request"].(map[string]any)
				if ev.Data["reason"] != way.reason || req["id"] != float64(d.ID) || req["phase"] != "cancelled" ||
					ev.User == nil || ev.User.ID != f.h.UserID || ev.Setup == nil || ev.Setup.Name != "shared" ||
					ev.Hold == nil || ev.Hold.ID != f.h.ID || !ev.Time.Equal(now) {
					t.Errorf("the event %+v", ev)
				}
			})
		}

		t.Run(way.name+"/nothing is announced when the commit fails", func(t *testing.T) {
			f := newDepFixture(t)
			if way.prepare != nil {
				way.prepare(f)
			}
			d := f.request(store.DeploymentScheduled)
			f.exec(commitFails)
			if err := way.do(f); err == nil {
				t.Fatal("the change went through")
			}
			if f.rec.count(hourglass.EventDeploymentRequestCancelled) != 0 || f.rec.count(hourglass.EventHoldReleased) != 0 {
				t.Errorf("announced: %v", f.rec.types())
			}
			again, err := store.OpenReadOnly(f.path) // what the database holds, not what a connection sees
			if err != nil {
				t.Fatal(err)
			}
			defer again.Close()
			got, err := again.GetDeploymentRequest(bg, d.ID)
			if err != nil || !reflect.DeepEqual(got, d) {
				t.Errorf("the request is %+v, %v", got, err)
			}
			if h, err := again.GetHold(bg, f.h.ID); err != nil || h.ReleasedAt != nil || h.ReleaseRequestedAt != nil {
				t.Errorf("the hold is %+v, %v", h, err)
			}
		})
	}

	// An offer by itself changes nothing, and neither does taking it back.
	t.Run("transfer offered, then declined or cancelled", func(t *testing.T) {
		f := newDepFixture(t)
		d := f.request(store.DeploymentScheduled)
		for version, actor := range []int64{f.to, f.h.UserID} {
			f.offer()
			if err := f.svc.Transfer(bg, actor, f.h.ID, "cancel", "", int64(version+1)); err != nil {
				t.Fatal(err)
			}
		}
		if got := f.stored(d.ID); !reflect.DeepEqual(got, d) || f.rec.count(hourglass.EventDeploymentRequestCancelled) != 0 {
			t.Errorf("the request is %+v, events %v", got, f.rec.types())
		}
	})

	// One in progress that outlived the start of a pending release ends when
	// that hold is forced.
	t.Run("a pending release forced", func(t *testing.T) {
		f := newDepFixture(t)
		f.poll.reported["shared"] = true
		d := f.request(store.DeploymentInProgress)
		if _, err := f.svc.Release(bg, f.h.UserID, f.h.ID, ReleaseOpts{}); err != nil {
			t.Fatal(err)
		}
		if _, err := f.svc.Release(bg, f.admin, f.h.ID, ReleaseOpts{Force: true, Reason: "needed"}); err != nil {
			t.Fatal(err)
		}
		if got := f.stored(d.ID); got.EndReason != store.DeploymentEndHoldReleased || f.rec.count(hourglass.EventDeploymentRequestCancelled) != 1 {
			t.Errorf("the request is %+v, events %v", got, f.rec.types())
		}
	})
}

// Several ways of ending one hold race each other, the service's last report
// and the loop that makes requests due. One of them ends the hold; the request
// ends once, by the report or with the hold, and is announced only in the
// second case, before hold.released.
func TestDEP20_RacingEndsOfAHoldEndItsRequestOnce(t *testing.T) {
	for i := range 20 {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			f := newDepFixture(t)
			f.offer()
			d := f.request([]string{store.DeploymentScheduled, store.DeploymentInProgress}[i%2])
			f.clk.Advance(2 * time.Hour)
			now := f.clk.Now()
			start := make(chan struct{})
			var wg sync.WaitGroup
			race := func(do func()) { wg.Go(func() { <-start; do() }) }
			for _, way := range endings[:4] {
				race(func() {
					if err := way.do(f); err != nil && CodeOf(err) != CodeConflict {
						t.Errorf("%s: %v", way.name, err)
					}
				})
			}
			race(func() {
				err := f.st.Tx(bg, func(tx *store.Tx) error { _, err := tx.MakeDeploymentRequestsDue(bg, now); return err })
				if err != nil {
					t.Error(err)
				}
			})
			race(func() {
				_, err := f.st.SetDeploymentStatus(bg, d.ID, store.DeploymentStatus{Phase: store.DeploymentSucceeded, ObservedAt: now, ReceivedAt: now})
				if err != nil && !errors.Is(err, store.ErrConflict) {
					t.Error(err)
				}
			})
			close(start)
			wg.Wait()

			var told []string
			for _, typ := range f.rec.types() {
				switch typ {
				case hourglass.EventDeploymentRequestCancelled, hourglass.EventHoldReleased, hourglass.EventHoldTransferred:
					told = append(told, typ)
				}
			}
			end := hourglass.EventHoldReleased
			if f.rec.count(end) == 0 {
				end = hourglass.EventHoldTransferred
			}
			want := []string{end}
			switch got := f.stored(d.ID); got.Phase {
			case store.DeploymentSucceeded:
			case store.DeploymentCancelled:
				want = []string{hourglass.EventDeploymentRequestCancelled, end}
			default:
				t.Errorf("the request outlived its hold: %+v", got)
			}
			if !reflect.DeepEqual(told, want) {
				t.Errorf("events %v, want %v", told, want)
			}
		})
	}
}
