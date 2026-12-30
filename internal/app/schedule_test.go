// SPDX-License-Identifier: MIT

package app

import (
	"context"
	"testing"
	"time"

	"github.com/panset/hourglass/internal/store"
	"github.com/panset/hourglass/pkg/hourglass"
	"github.com/panset/hourglass/pkg/hourglasstest"
)

// The schedule is in the database: a request whose time passed while the
// server was down becomes due when it starts, and the hooks are told; one whose
// time has not come is left as it is.
func TestDEP13_DueAtStartWhenTheTimePassedWhileDown(t *testing.T) {
	registerReceiver()
	cfg, db := writeConfig(t, "hooks: [{type: "+testReceiver+"}]\n")
	ctx := context.Background()
	made := time.Date(2026, 11, 19, 10, 0, 0, 0, time.UTC)
	passed, later := made.Add(time.Hour), made.Add(48*time.Hour)
	st, err := store.Open(db)
	if err != nil {
		t.Fatal(err)
	}
	u, err := st.CreateOIDCUser(ctx, "alice", "alice@example.test", "Alice Example", made)
	if err != nil {
		t.Fatal(err)
	}
	var ids []int64
	for name, at := range map[string]*time.Time{"lab-03": &passed, "lab-04": &later} {
		setup, err := st.CreateSetup(ctx, store.Setup{Name: name, Enabled: true, Labels: map[string]string{}, DetailsJSON: `{}`})
		if err != nil {
			t.Fatal(err)
		}
		h, err := st.CreateHold(ctx, setup, u.ID, made)
		if err != nil {
			t.Fatal(err)
		}
		id, err := st.NextDeploymentRequestID(ctx)
		if err == nil {
			err = st.InsertDeploymentRequest(ctx, store.DeploymentRequest{ID: id, HoldID: h.ID, SetupID: setup, UserID: u.ID,
				Action: store.DeploymentDeploy, Phase: store.DeploymentScheduled, RunAt: at, FormatVersion: 1,
				FormJSON: `{"fields":[]}`, AnswersJSON: `{}`, CreatedMode: "on", CreatedAt: made})
		}
		if err != nil {
			t.Fatal(err)
		}
		if at == &passed {
			ids = append([]int64{id}, ids...)
		} else {
			ids = append(ids, id)
		}
	}
	st.Close()

	r := startWithClock(t, cfg, db, hourglasstest.NewFakeClock(made.Add(24*time.Hour)))
	var evs []hourglass.Event
	// Well inside the 10 seconds of the loop's wait: the first pass is at once.
	for deadline := time.Now().Add(5 * time.Second); len(evs) == 0 && time.Now().Before(deadline); time.Sleep(5 * time.Millisecond) {
		evs = appReceiver.EventsOfType(hourglass.EventDeploymentRequestDue)
	}
	if len(evs) != 1 || evs[0].Data["request"].(map[string]any)["id"] != float64(ids[0]) {
		t.Fatalf("due events %+v, want one for request %d", evs, ids[0])
	}
	if err := r.stop(); err != nil {
		t.Fatal(err)
	}
	if st, err = store.Open(db); err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if q, err := st.GetDeploymentRequest(ctx, ids[0]); err != nil || q.Phase != store.DeploymentDue || q.DueAt == nil || !q.DueAt.Equal(passed) {
		t.Errorf("the passed one: %+v, %v", q, err)
	}
	if q, err := st.GetDeploymentRequest(ctx, ids[1]); err != nil || q.Phase != store.DeploymentScheduled {
		t.Errorf("the later one: %+v, %v", q, err)
	}
}
