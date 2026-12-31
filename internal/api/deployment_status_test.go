// SPDX-License-Identifier: MIT

package api

import (
	"context"
	"errors"
	"fmt"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/panset/hourglass/internal/api/apierr"
	"github.com/panset/hourglass/internal/deployments"
	"github.com/panset/hourglass/internal/settings"
	"github.com/panset/hourglass/internal/store"
	"github.com/panset/hourglass/pkg/hourglass"
)

// The integration service's two routes, and what the holder sees of a report
// (docs/design/deployment-requests.md, A5 and C3).

const openRequestsPath = "/api/v1/integration/deployment-requests"

func statusPath(id int64) string { return fmt.Sprintf("%s/%d/status", openRequestsPath, id) }

// serviceSide is a scripted integration service: a token with the two scopes
// and nothing else.
type serviceSide struct {
	e     *depEnv
	token string
}

func (e *depEnv) service() serviceSide {
	return serviceSide{e, e.mintServiceAccount("deployer", deployments.ScopeRequestsRead, deployments.ScopeRequestsWrite).token}
}

func (s serviceSide) report(id int64, body string) *httptest.ResponseRecorder {
	return s.e.serveService("POST", statusPath(id), s.token, body)
}

func (s serviceSide) list() *httptest.ResponseRecorder {
	return s.e.serveService("GET", openRequestsPath, s.token, "")
}

// open is what the read lists, by request id.
func (s serviceSide) open() map[int64]ujobj {
	s.e.t.Helper()
	out := map[int64]ujobj{}
	for _, r := range uWantOK(s.e.t, s.list(), 200)["requests"].([]any) {
		out[idOf(r.(ujobj))] = r.(ujobj)
	}
	return out
}

// pass is one pass of the loop that makes scheduled requests due.
func (e *depEnv) pass() {
	e.t.Helper()
	if err := e.backend.deploy.RunOnce(uBg); err != nil {
		e.t.Fatal(err)
	}
}

func TestDEP14_StatusIsShownToTheHolderAndToNoOtherUser(t *testing.T) {
	e := newDepEnv(t)
	svc := e.service()
	bob, boss := e.dev("bob"), e.user("boss", store.StatusActive, store.RoleAdmin)
	seenByBob := func() string {
		var all strings.Builder
		for _, r := range Routes() {
			if r.Method == "GET" && strings.HasPrefix(r.Pattern, "/api/") {
				all.WriteString(r.Pattern + " " + e.do("GET", strings.ReplaceAll(r.Pattern, "{id}", "1"), &bob, false, "").Body.String() + "\n")
			}
		}
		return all.String()
	}
	before := seenByBob()
	id := e.submitted(e.deploy())
	hold, err := e.st.GetHold(uBg, e.h.ID)
	if err != nil {
		t.Fatal(err)
	}

	at := store.FormatTime(e.clk.Now())
	got := uWantOK(t, svc.report(id, `{"phase":"in_progress","message":" Installing, step 3 of 5. "}`), 200)
	if want := (ujobj{"id": float64(id), "phase": "in_progress", "observed_at": at, "received_at": at}); !reflect.DeepEqual(got, want) {
		t.Errorf("the service is answered %v, want %v", got, want)
	}
	for _, s := range []*adSess{&e.alice, &boss, &e.adminS} {
		r := e.read(s, id)
		want := ujobj{"message": "Installing, step 3 of 5.", "observed_at": at, "received_at": at, "resolved": ujobj{}}
		if r["phase"] != "in_progress" || r["updated_at"] != at || !reflect.DeepEqual(r["status"], want) {
			t.Errorf("%s reads %v", s.user.Username, r)
		}
	}
	uWantErr(t, e.do("GET", requestPath(id), &bob, false, ""), 404, apierr.NotFound)
	if after := seenByBob(); after != before {
		t.Errorf("another developer's reads changed from\n%s\nto\n%s", before, after)
	}

	// A new message replaces the last, observed_at may be in the past or equal,
	// and the stored report names the account.
	e.clk.Advance(time.Minute)
	uWantOK(t, svc.report(id, `{"phase":"in_progress","message":"Step 4 of 5.","observed_at":"2026-11-19T12:00:30+02:00"}`), 200)
	uWantOK(t, svc.report(id, `{"phase":"in_progress","observed_at":"2026-11-19T10:00:30Z"}`), 200)
	st := e.read(&e.alice, id)["status"].(ujobj)
	if st["message"] != nil || st["observed_at"] != "2026-11-19T10:00:30.000Z" || st["received_at"] != "2026-11-19T10:01:00.000Z" {
		t.Errorf("status %v", st)
	}
	if by := e.stored(id).StatusService; by != "deployer" {
		t.Errorf("reported by %q", by)
	}
	uWantOK(t, svc.report(id, `{"phase":"succeeded","message":"Done."}`), 200)
	if r := e.read(&e.alice, id); r["phase"] != "succeeded" || r["status"].(ujobj)["message"] != "Done." {
		t.Errorf("after the end %v", r)
	}
	// A report never touches the hold, and a success is not confirmed by it.
	if now, err := e.st.GetHold(uBg, e.h.ID); err != nil || !reflect.DeepEqual(now, hold) {
		t.Errorf("the hold went from %+v to %+v, %v", hold, now, err)
	}
	if e.stored(id).ConfirmedAt != nil {
		t.Error("the report confirmed itself")
	}
}

func TestDEP14_ReportForAMissingOrEndedRequestHasItsOwnError(t *testing.T) {
	e := newDepEnv(t)
	svc := e.service()
	refused := func(what string, id int64, body string, status int, code, field string) {
		t.Helper()
		before := e.requests()
		if f, msg := adErr(t, svc.report(id, body), status, code); f != field || msg == "" {
			t.Errorf("%s: field %q, message %q", what, f, msg)
		}
		wantList(t, what+" changed", e.requests(), before...)
	}
	const progress = `{"phase":"in_progress"}`
	refused("no such request", 999, progress, 404, apierr.NotFound, "")
	id := e.submitted(e.deploy(e.in(time.Hour)))
	refused("scheduled", id, progress, 409, apierr.Conflict, "")
	e.clk.Advance(time.Hour)
	e.pass()

	// The body.
	long := strings.Repeat("é", 501)
	for body, field := range map[string]string{
		`{}`:                    "phase",
		`{"phase":"due"}`:       "phase",
		`{"phase":"cancelled"}`: "phase",
		`{"phase":"failed","message":"` + long + `"}`:                                                                  "message",
		`{"phase":"failed","message":7}`:                                                                               "message",
		`{"phase":"failed","observed_at":"now"}`:                                                                       "observed_at",
		`{"phase":"failed","observed_at":"0000-01-01T00:00:00+05:00"}`:                                                 "observed_at",
		`{"phase":"failed","observed_at":"` + store.FormatTime(e.clk.Now().Add(2*time.Minute+time.Millisecond)) + `"}`: "observed_at",
		`{"phase":"failed","done":true}`:                                                                               "done",
		`{"phase":"failed","resolved":{"build":7}}`:                                                                    "resolved.build",
		`{"phase":"failed","resolved":{"zone":"a"}}`:                                                                   "resolved",
		`{"phase":"failed","resolved":{"build":"` + long + `"}}`:                                                       "resolved.build",
	} {
		f, _ := adErr(t, svc.report(id, body), 400, apierr.Validation)
		if f != field && !(field == "resolved.build" && f == "resolved") {
			t.Errorf("%.60s: field %q, want %q", body, f, field)
		}
	}
	if s := e.stored(id); s.Phase != "due" || s.StatusReceivedAt != nil {
		t.Fatalf("a refused report was stored: %+v", s)
	}
	uWantOK(t, svc.report(id, `{"phase":"in_progress","message":"`+strings.Repeat("é", 500)+`","observed_at":"`+store.FormatTime(e.clk.Now().Add(2*time.Minute))+`"}`), 200)
	refused("older than the last", id, progress, 409, apierr.StaleReport, "")
	e.clk.Advance(2 * time.Minute)
	uWantOK(t, svc.report(id, `{"phase":"failed"}`), 200)
	for _, phase := range []string{"in_progress", "succeeded", "failed"} {
		refused("ended", id, `{"phase":"`+phase+`"}`, 409, apierr.RequestEnded, "")
	}
	cancelled := e.submitted(e.deploy(e.in(time.Hour)))
	uWantOK(t, e.cancel(&e.alice, cancelled, ""), 200)
	refused("cancelled", cancelled, progress, 409, apierr.RequestEnded, "")

	// With the setting off and nothing open, the setting is the answer, before
	// the id and the body.
	e.mode(settings.AutomationOff)
	refused("off", id, "not json", 409, apierr.NotConfigured, "")
	uWantErr(t, e.serveService("POST", openRequestsPath+"/x/status", svc.token, progress), 409, apierr.NotConfigured)
}

func TestDEP15_ResolvedValueAndFailureReasonAreShown(t *testing.T) {
	e := newDepEnv(t)
	svc := e.service()
	preset := mods{"answers": mods{"channel": mods{"choice": "next"}, "replicas": mods{"choice": "3"},
		"build": mods{"preset": "latest_passed"}, "access_code": mods{"secret": testSecret}}}
	id := e.submitted(e.deploy(preset))
	uWantOK(t, svc.report(id, `{"phase":"in_progress","resolved":{"build":"4711"}}`), 200)
	resolved := func(id int64) any { return e.read(&e.alice, id)["status"].(ujobj)["resolved"] }
	if got := resolved(id); !reflect.DeepEqual(got, ujobj{"build": "4711"}) {
		t.Errorf("resolved %v", got)
	}
	// A secret has no resolved value, and the refusal does not repeat it.
	rec := svc.report(id, `{"phase":"in_progress","resolved":{"build":"1","access_code":"hunter2"}}`)
	if f, _ := adErr(t, rec, 400, apierr.Validation); f != "resolved.access_code" || strings.Contains(rec.Body.String(), "hunter2") {
		t.Errorf("refusal %s", rec.Body)
	}
	uWantOK(t, svc.report(id, `{"phase":"failed","message":"No room on the host."}`), 200)
	got := e.read(&e.alice, id)
	if got["phase"] != "failed" || got["status"].(ujobj)["message"] != "No room on the host." || !reflect.DeepEqual(resolved(id), ujobj{"build": "4711"}) {
		t.Errorf("after the failure %v", got)
	}
	if h, err := e.st.GetHold(uBg, e.h.ID); err != nil || h.ReleasedAt != nil {
		t.Errorf("the hold %+v, %v", h, err)
	}

	// She submits again, for later; the service fails that one at its time.
	id = e.submitted(e.deploy(e.in(time.Hour), preset))
	e.clk.Advance(time.Hour)
	e.pass()
	uWantOK(t, svc.report(id, `{"phase":"failed","message":"Build 4711 is gone.","resolved":{"build":"4712"}}`), 200)
	if got := e.read(&e.alice, id); got["phase"] != "failed" || got["status"].(ujobj)["message"] != "Build 4711 is gone." || !reflect.DeepEqual(resolved(id), ujobj{"build": "4712"}) {
		t.Errorf("after the scheduled failure %v", got)
	}
	e.submitted(e.deploy())
}

// The service gets no event at all and uses only its two routes: what it was
// asked, what is due, and its reports.
func TestDEP22_ServiceThatGetsNoEventStillCarriesOutADueRequest(t *testing.T) {
	e := newDepEnv(t)
	for _, typ := range hourglass.EventTypes() {
		e.hook.SetError(typ, errors.New("the service is down"))
	}
	svc := e.service()
	const start = `{"phase":"in_progress","message":"Installing."}`

	// For now. It reports before Hourglass has stored the request: not found,
	// and the same report is accepted when it is tried again.
	var early *httptest.ResponseRecorder
	e.receiver.SetScript(func(_ context.Context, c hourglass.DeploymentCall) (hourglass.DeploymentAnswer, error) {
		early = svc.report(c.Request.ID, start)
		return hourglass.DeploymentAnswer{Accepted: true}, nil
	})
	now := e.submitted(e.deploy())
	uWantErr(t, early, 404, apierr.NotFound)
	uWantOK(t, svc.report(now, start), 200)
	uWantOK(t, svc.report(now, `{"phase":"failed","message":"No."}`), 200)
	if open := svc.open(); len(open) != 0 {
		t.Errorf("an ended request is still listed: %v", open)
	}

	// At a time. The read is all that says when.
	later := e.submitted(e.deploy(e.in(time.Hour)))
	if r := svc.open()[later]; r["phase"] != "scheduled" || r["due_at"] != nil || r["run_at"] != "2026-11-19T11:00:00.000Z" {
		t.Errorf("scheduled: %v", r)
	}
	e.clk.Advance(time.Hour + 7*time.Second)
	e.pass()
	r := svc.open()[later]
	if r["phase"] != "due" || r["due_at"] != "2026-11-19T11:00:00.000Z" || r["overdue"] != false {
		t.Errorf("due: %v", r)
	}
	if answers := r["answers"].(ujobj); !reflect.DeepEqual(answers["build"], ujobj{"text": "4711"}) {
		t.Errorf("answers %v", answers)
	}
	uWantOK(t, svc.report(later, start), 200)
	if r := svc.open()[later]; r["phase"] != "in_progress" || r["status"].(ujobj)["message"] != "Installing." {
		t.Errorf("in progress: %v", r)
	}
	uWantOK(t, svc.report(later, `{"phase":"succeeded","resolved":{"build":"4711"}}`), 200)
	if got := e.phase(later); got != "succeeded" || len(svc.open()) != 0 {
		t.Errorf("phase %s, still open %v", got, svc.open())
	}
}

func TestDEP22_ReadLeavesOutBalancesLedgerSettingsAndAudit(t *testing.T) {
	e := newDepEnv(t)
	svc := e.service()
	if got := uWantOK(t, svc.list(), 200)["requests"]; !reflect.DeepEqual(got, []any{}) {
		t.Errorf("nothing open: %v", got)
	}
	id := e.submitted(e.deploy(mods{"answers": mods{"channel": mods{"choice": "next"}, "replicas": mods{"choice": "3"},
		"build": mods{"preset": "latest_passed"}, "access_code": mods{"secret": testSecret}}}))
	rec := svc.list()
	// The whole answer, so a member added by mistake fails.
	want := jsonObj(t, fmt.Sprintf(`{"server_time":"2026-11-19T10:00:00.000Z","mode":"on","overdue_after_seconds":600,"requests":[
		{"id":%d,"replaces":null,"action":"deploy","phase":"due","overdue":false,"run_at":null,"due_at":"2026-11-19T10:00:00.000Z",
		"created_at":"2026-11-19T10:00:00.000Z","release_when_deleted":false,"status":null,
		"answers":{"channel":{"choice":"next"},"replicas":{"choice":"3"},"build":{"preset":"latest_passed"},"access_code":{"secret_given":true}},
		"user":{"id":%d,"username":%q,"email":%q,"name":%q},
		"setup":{"name":"lab-03","labels":{"tier":"gold"},"details":{"k":1}},
		"hold":{"id":%d,"acquired_at":"2026-11-19T10:00:00.000Z"}}]}`,
		id, e.alice.user.ID, e.alice.user.Username, e.alice.user.Email, e.alice.user.Name, e.h.ID))
	if got := uWantOK(t, rec, 200); !reflect.DeepEqual(got, want) {
		t.Errorf("the service reads\n%s\nwant\n%s", rec.Body, adBytes(want))
	}

	// The mode, and the end of the requests made before it went back to off.
	e.mode(settings.AutomationTesting)
	if got := uWantOK(t, svc.list(), 200)["mode"]; got != "testing" {
		t.Errorf("mode %v", got)
	}
	e.mode(settings.AutomationOff)
	if got := uWantOK(t, svc.list(), 200); got["mode"] != "off" || len(got["requests"].([]any)) != 1 {
		t.Errorf("off with an open request: %v", got)
	}
	uWantOK(t, svc.report(id, `{"phase":"failed"}`), 200)
	uWantErr(t, svc.list(), 409, apierr.NotConfigured)
	e.mode(settings.AutomationOn)

	// The number of queries does not grow with the requests.
	statements := func() int64 {
		before := e.st.StatementCount()
		uWantOK(t, svc.list(), 200)
		return e.st.StatementCount() - before
	}
	e.submitted(e.deploy())
	one := statements()
	for i := range 5 {
		u := e.dev(fmt.Sprintf("dev-%d", i))
		h := e.hold(e.setup(fmt.Sprintf("lab-1%d", i), true, nil), u.user.ID)
		uWantOK(t, e.do("POST", fmt.Sprintf("/api/v1/setups/%d/deployment-requests", h.SetupID), &u, true, e.deploy(mods{"hold_id": h.ID})), 201)
	}
	if many := statements(); many != one || len(svc.open()) != 6 {
		t.Errorf("%d statements for one request, %d for %d", one, many, len(svc.open()))
	}
}

func TestDEP23_EachNewIntegrationRouteHasItsOwnScope(t *testing.T) {
	e := newDepEnv(t)
	id := e.submitted(e.deploy())
	routes := []struct{ scope, method, path, body string }{
		{"deployment_requests:read", "GET", openRequestsPath, ""},
		{"deployment_requests:write", "POST", statusPath(id), `{"phase":"in_progress"}`},
	}
	for i, r := range routes {
		only := e.mintServiceAccount(fmt.Sprintf("only-%d", i), r.scope).token
		without := e.mintServiceAccount(fmt.Sprintf("without-%d", i), scopesWithout(r.scope)...).token
		for _, mode := range []settings.AutomationMode{settings.AutomationOff, settings.AutomationOn} { // the scope comes before the setting
			e.mode(mode)
			rec := e.serveService(r.method, r.path, without, r.body)
			permWantDenied(t, rec, permDenial{403, apierr.Forbidden})
			if none := e.serveService(r.method, strings.ReplaceAll(r.path, fmt.Sprint("/", id, "/"), "/999/"), without, r.body); none.Body.String() != rec.Body.String() {
				t.Errorf("%s: %s, but %s for no such request", r.path, rec.Body, none.Body)
			}
		}
		if e.phase(id) != "due" {
			t.Fatal("a refused report was stored")
		}
		for _, other := range Routes() {
			if other.Access != AccessService || other.Scope == r.scope {
				continue
			}
			path := strings.ReplaceAll(other.Pattern, "{id}", fmt.Sprint(id))
			permWantDenied(t, e.serveService(other.Method, path, only, "{}"), permDenial{403, apierr.Forbidden})
		}
		rec := e.serveService(r.method, r.path, only, r.body)
		uWantOK(t, rec, 200)
		// Reporting does not let an account read the request.
		if r.method == "POST" {
			for _, s := range []string{e.alice.user.Email, "lab-03", "gold", "4711"} {
				if strings.Contains(rec.Body.String(), s) {
					t.Errorf("the answer to a report shows %q: %s", s, rec.Body)
				}
			}
		}
	}
}

// The service accepts after the time limit: the developer is told that it did
// not work, nothing is stored, the service's report finds nothing, and the id
// is never used again.
func TestDEP10_LateAcceptStoresNothingAndItsReportIsNotFound(t *testing.T) {
	b := newBackend(t, backendOpts{start: time.Date(2026, 11, 19, 10, 0, 0, 0, time.UTC), startEvents: true, callTimeout: 100 * time.Millisecond})
	e := newDepEnvOf(t, &adEnv{backend: b, adminS: b.session(b.admin)})
	svc := e.service()
	release, accepted := make(chan struct{}), make(chan int64, 1)
	open := sync.OnceFunc(func() { close(release) })
	t.Cleanup(open)
	e.receiver.SetScript(func(_ context.Context, c hourglass.DeploymentCall) (hourglass.DeploymentAnswer, error) {
		<-release
		accepted <- c.Request.ID
		return hourglass.DeploymentAnswer{Accepted: true}, nil
	})
	uWantErr(t, e.submit(&e.alice, e.deploy()), 409, apierr.AutomationUnavailable)
	open()
	late := <-accepted
	uWantErr(t, svc.report(late, `{"phase":"in_progress"}`), 404, apierr.NotFound)
	wantList(t, "requests", e.requests())
	if got := svc.open(); len(got) != 0 {
		t.Errorf("the read lists %v", got)
	}
	e.receiver.SetAnswer(hourglass.DeploymentAnswer{Accepted: true})
	if next := e.submitted(e.deploy()); next <= late {
		t.Errorf("id %d after %d", next, late)
	}
	uWantErr(t, svc.report(late, `{"phase":"in_progress"}`), 404, apierr.NotFound)
}

func TestDEP12_AdminClosesARequestThatIsDueOrInProgress(t *testing.T) {
	e := newDepEnv(t)
	svc := e.service()
	var told []string
	for i, phase := range []string{store.DeploymentDue, store.DeploymentInProgress} {
		id := e.submitted(e.deploy())
		if phase == store.DeploymentInProgress {
			uWantOK(t, svc.report(id, `{"phase":"in_progress","message":"Installing."}`), 200)
		}
		uWantErr(t, e.cancel(&e.alice, id, ""), 409, apierr.Conflict) // not its holder
		if f, _ := adErr(t, e.cancel(&e.adminS, id, ""), 400, apierr.Validation); f != "reason" || e.phase(id) != phase {
			t.Errorf("%s without a reason: field %q, now %s", phase, f, e.phase(id))
		}
		got := uWantOK(t, e.cancel(&e.adminS, id, `{"reason":"The service died."}`), 200)
		if got["phase"] != "cancelled" || got["end_reason"] != "admin" || got["end_note"] != "The service died." {
			t.Errorf("%s: %v", phase, got)
		}
		audits := e.audits("deployment_request.admin_cancel")
		if len(audits) != i+1 {
			t.Fatalf("%s: %d audit rows", phase, len(audits))
		}
		told = append(told, fmt.Sprintf("%d admin", id))
		wantList(t, "cancelled events", e.told(), told...)
		if open := svc.open(); len(open) != 0 {
			t.Errorf("%s: the read still lists %v", phase, open)
		}
		uWantErr(t, svc.report(id, `{"phase":"succeeded"}`), 409, apierr.RequestEnded)
	}
	e.submitted(e.deploy()) // the hold is free to ask again
}

// A request becomes due while an admin cancels it: whichever is first, the
// service never hears "cancelled" before "due".
func TestDEP13_CancelledIsNeverToldBeforeDue(t *testing.T) {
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
		wg.Go(func() { uWantOK(t, e.cancel(&e.adminS, id, `{"reason":"Moved."}`), 200) })
		wg.Wait()
		e.flushEvents()
		var got []string
		for _, ev := range e.hook.Events() {
			if r, ok := ev.Data["request"].(map[string]any); ok && int64(r["id"].(float64)) == id {
				got = append(got, ev.Type)
			}
		}
		want := []string{hourglass.EventDeploymentRequestCancelled}
		if e.stored(id).DueAt != nil {
			want = []string{hourglass.EventDeploymentRequestDue, hourglass.EventDeploymentRequestCancelled}
		}
		wantList(t, "events", got, want...)
	}
}

// DEP-17 through the status route: whatever the service reports, the hold is
// charged like a twin without a request, and stays held and not deployed until
// the provider says otherwise.
func TestDEP17_AReportedStatusChangesNoCharge(t *testing.T) {
	for _, end := range []string{"succeeded", "failed"} {
		t.Run(end, func(t *testing.T) {
			e := newDepEnv(t)
			svc := e.service()
			// Two holds taken at one moment, metered from one poll.
			if code := e.release(); code != 200 {
				t.Fatalf("release: %d", code)
			}
			e.h = e.hold(e.lab, e.alice.user.ID)
			twin := e.hold(e.setup("lab-04", true, map[string]string{"tier": "gold"}), e.dev("bob").user.ID)
			e.clk.Advance(5 * time.Minute)
			e.poll()
			id := e.submitted(e.deploy())
			// alike compares the two holds, their samples and their ledgers.
			alike := func(when string, samples int) {
				t.Helper()
				type charged struct {
					hold    store.Hold
					samples []store.UsageSample
					ledger  []store.LedgerEntry
				}
				of := func(hold int64) (c charged) {
					var err error
					if c.hold, err = e.st.GetHold(uBg, hold); err != nil {
						t.Fatal(err)
					}
					if c.samples, err = e.st.ListUsageSamples(uBg, hold); err != nil {
						t.Fatal(err)
					}
					if c.ledger, err = e.st.ListLedger(uBg, c.hold.UserID, e.led.CurrentPeriod()); err != nil {
						t.Fatal(err)
					}
					c.hold.ID, c.hold.SetupID, c.hold.UserID = 0, 0, 0
					for i := range c.samples {
						c.samples[i].ID, c.samples[i].HoldID = 0, 0
					}
					for i := range c.ledger {
						c.ledger[i].ID, c.ledger[i].UserID, c.ledger[i].HoldID = 0, 0, nil
					}
					return c
				}
				a, b := of(e.h.ID), of(twin.ID)
				if len(a.samples) < samples || len(a.ledger) < samples {
					t.Fatalf("%s: %d samples and %d ledger entries, want %d: nothing is compared", when, len(a.samples), len(a.ledger), samples)
				}
				if !reflect.DeepEqual(a, b) {
					t.Errorf("%s\n%+v\nthe twin\n%+v", when, a, b)
				}
				if a.hold.DeployedAt != nil || a.hold.ReleasedAt != nil {
					t.Errorf("%s: deployed %v, released %v", when, a.hold.DeployedAt, a.hold.ReleasedAt)
				}
			}
			for i, phase := range []string{"in_progress", end} {
				uWantOK(t, svc.report(id, `{"phase":"`+phase+`"}`), 200)
				alike("after the report "+phase, i+1)
				e.clk.Advance(5 * time.Minute)
				e.poll()
				alike("after the poll that follows "+phase, i+2)
			}
		})
	}
}
