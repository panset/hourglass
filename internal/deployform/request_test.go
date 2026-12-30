// SPDX-License-Identifier: MIT

package deployform

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"github.com/panset/hourglass/internal/store"
	"github.com/panset/hourglass/pkg/hourglass"
)

var requestTime = time.Date(2026, 11, 19, 10, 0, 0, 0, time.UTC)

func TestDEP13_OverdueIsDueForTenMinutesWithoutAReport(t *testing.T) {
	due := requestTime
	for _, c := range []struct {
		phase string
		after time.Duration
		want  bool
	}{
		{store.DeploymentDue, OverdueAfter - time.Millisecond, false},
		{store.DeploymentDue, OverdueAfter, true},
		{store.DeploymentInProgress, 24 * time.Hour, false},
		{store.DeploymentCancelled, 24 * time.Hour, false},
	} {
		if got := Overdue(store.DeploymentRequest{Phase: c.phase, DueAt: &due}, due.Add(c.after)); got != c.want {
			t.Errorf("%s after %v: overdue %v", c.phase, c.after, got)
		}
	}
	if Overdue(store.DeploymentRequest{Phase: store.DeploymentScheduled}, due) {
		t.Error("a scheduled request is overdue")
	}
}

// The shape of docs/design/deployment-requests.md, C3, with a report.
func TestDEP13_EventsCarryTheRequestAsTheServiceReadsIt(t *testing.T) {
	old := int64(41)
	r := store.DeploymentRequest{ID: 42, Replaces: &old, Action: store.DeploymentDeploy, Phase: store.DeploymentDue, RunAt: &requestTime, DueAt: &requestTime,
		CreatedAt: requestTime.Add(-time.Hour), FormatVersion: RequestFormat, AnswersJSON: `{"build":{"preset":"latest_passed"},"access_code":{"secret_given":true}}`,
		StatusMessage: "Installing.", StatusObservedAt: &requestTime, StatusReceivedAt: &requestTime, ResolvedJSON: `{"build":"4711"}`}
	u := hourglass.User{ID: 7, Username: "alice", Email: "alice@example.test", Name: "Alice Example"}
	s := hourglass.Setup{Name: "lab-03", Details: json.RawMessage(`{"rack":4}`)}
	h := hourglass.Hold{ID: 9, AcquiredAt: requestTime.Add(-2 * time.Hour)}
	e, err := DueEvent(r, u, s, h, requestTime)
	if err != nil {
		t.Fatal(err)
	}
	var want map[string]any
	if err := json.Unmarshal([]byte(`{"request":{"id":42,"replaces":41,"action":"deploy","phase":"due","overdue":false,
		"run_at":"2026-11-19T10:00:00.000Z","due_at":"2026-11-19T10:00:00.000Z","created_at":"2026-11-19T09:00:00.000Z","release_when_deleted":false,
		"answers":{"build":{"preset":"latest_passed"},"access_code":{"secret_given":true}},
		"status":{"message":"Installing.","observed_at":"2026-11-19T10:00:00.000Z","received_at":"2026-11-19T10:00:00.000Z","resolved":{"build":"4711"}},
		"user":{"id":7,"username":"alice","email":"alice@example.test","name":"Alice Example"},
		"setup":{"name":"lab-03","labels":{},"details":{"rack":4}},"hold":{"id":9,"acquired_at":"2026-11-19T08:00:00.000Z"}}}`), &want); err != nil {
		t.Fatal(err)
	}
	if e.Type != hourglass.EventDeploymentRequestDue || !e.Time.Equal(requestTime) || !reflect.DeepEqual(e.Data, want) {
		got, _ := json.Marshal(e)
		t.Errorf("event %s", got)
	}
	r.Phase, r.EndReason = store.DeploymentCancelled, EndNotStored
	if e, err = CancelledEvent(r, u, s, h, requestTime); err != nil || e.Type != hourglass.EventDeploymentRequestCancelled || e.Data["reason"] != "not_stored" {
		t.Errorf("cancelled: %+v, %v", e, err)
	}
	r.FormatVersion = 99
	if _, err := DueEvent(r, u, s, h, requestTime); err == nil {
		t.Error("a request of an unknown format makes an event")
	}
}
