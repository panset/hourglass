// SPDX-License-Identifier: MIT

package api

import (
	"context"
	"database/sql"
	"fmt"
	"maps"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/panset/hourglass/internal/api/apierr"
	"github.com/panset/hourglass/internal/auth"
	"github.com/panset/hourglass/internal/settings"
	"github.com/panset/hourglass/internal/store"
	"github.com/panset/hourglass/pkg/hourglass"
)

// Asking for a deployment over HTTP (docs/design/deployment-requests.md, A2,
// B3 and G). Changing and cancelling are in deployment_change_test.go, the
// secret search in deployment_secret_test.go.

// depEnv is the admin environment with the feature on, the sample form saved
// as revision 1, a good poll that reports nothing, and lab-03 held by Alice.
type depEnv struct {
	*adEnv
	alice adSess
	lab   int64
	h     store.Hold
}

func newDepEnv(t *testing.T) *depEnv { return newDepEnvOf(t, newAdEnv(t)) }

func newDepEnvOf(t *testing.T, ad *adEnv) *depEnv {
	t.Helper()
	e := &depEnv{adEnv: ad, alice: ad.dev("alice")}
	e.lab = e.setup("lab-03", true, map[string]string{"tier": "gold"})
	e.h = e.hold(e.lab, e.alice.user.ID)
	e.saveForm(neutralFields)
	e.mode(settings.AutomationOn)
	e.poll()
	return e
}

func (e *depEnv) mode(m settings.AutomationMode) {
	e.t.Helper()
	if err := e.st.PutSetting(uBg, settings.KeyAutomatedDeployment, `"`+string(m)+`"`, nil, e.clk.Now()); err != nil {
		e.t.Fatal(err)
	}
}

// poll runs a good poll that reports the named setups.
func (e *depEnv) poll(deployed ...string) {
	e.t.Helper()
	var all []hourglass.Allocation
	for _, n := range deployed {
		all = append(all, hourglassAlloc(n))
	}
	e.prov.SetAllocations(all...)
	if err := e.col.RunOnce(uBg); err != nil {
		e.t.Fatal(err)
	}
}

type mods = map[string]any

func bodyOf(base, m mods) string {
	for k, v := range m {
		if v == nil {
			delete(base, k)
		} else {
			base[k] = v
		}
	}
	return string(adBytes(base))
}

// deploy is a valid deploy body for now, with members changed (nil: left out).
func (e *depEnv) deploy(changes ...mods) string {
	base := mods{"action": "deploy", "hold_id": e.h.ID, "form_revision": 1,
		"answers": mods{"channel": mods{"choice": "stable"}, "build": mods{"text": "4711"}, "keep_logs": mods{"checked": true}}}
	all := mods{}
	for _, m := range changes {
		maps.Copy(all, m)
	}
	return bodyOf(base, all)
}

func (e *depEnv) undeploy(m mods) string {
	return bodyOf(mods{"action": "undeploy", "hold_id": e.h.ID}, m)
}

// in is a run_at that far from now.
func (e *depEnv) in(d time.Duration) mods {
	return mods{"run_at": store.FormatTime(e.clk.Now().Add(d))}
}

func (e *depEnv) submitPath() string {
	return fmt.Sprintf("/api/v1/setups/%d/deployment-requests", e.lab)
}
func requestPath(id int64) string { return fmt.Sprintf("/api/v1/deployment-requests/%d", id) }

func (e *depEnv) submit(s *adSess, body string) *httptest.ResponseRecorder {
	return e.do("POST", e.submitPath(), s, true, body)
}

// submitted is Alice's accepted submit; it returns the new request's id.
func (e *depEnv) submitted(body string) int64 {
	e.t.Helper()
	return idOf(uWantOK(e.t, e.submit(&e.alice, body), 201))
}

func idOf(m ujobj) int64 { return int64(m["id"].(float64)) }

func (e *depEnv) read(s *adSess, id int64) ujobj {
	e.t.Helper()
	return uWantOK(e.t, e.do("GET", requestPath(id), s, false, ""), 200)
}

func (e *depEnv) stored(id int64) store.DeploymentRequest {
	e.t.Helper()
	r, err := e.st.GetDeploymentRequest(uBg, id)
	if err != nil {
		e.t.Fatalf("request %d: %v", id, err)
	}
	return r
}

func (e *depEnv) phase(id int64) string { e.t.Helper(); return e.stored(id).Phase }

// query runs a read on its own connection and returns each row as text.
func (e *depEnv) query(q string) (out []string) {
	e.t.Helper()
	db, err := sql.Open("sqlite", "file:"+e.dbPath+"?mode=ro&_pragma=busy_timeout(10000)")
	if err != nil {
		e.t.Fatal(err)
	}
	defer db.Close()
	rows, err := db.Query(q)
	if err != nil {
		e.t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			e.t.Fatal(err)
		}
		out = append(out, s)
	}
	return out
}

// exec changes the database on its own connection.
func (e *depEnv) exec(q string) {
	db, err := sql.Open("sqlite", "file:"+e.dbPath+"?_pragma=busy_timeout(10000)")
	if err == nil {
		_, err = db.Exec(q)
		db.Close()
	}
	if err != nil {
		e.t.Error(err)
	}
}

// calls is "kind request outcome reason" per call row, oldest first.
func (e *depEnv) calls() []string {
	e.t.Helper()
	return e.query(`SELECT trim(kind || ' ' || ifnull(request_id, '-') || ' ' || outcome || ' ' || ifnull(reason, '')) FROM deployment_calls ORDER BY id`)
}

// requests is "id phase end_reason" per stored request.
func (e *depEnv) requests() []string {
	e.t.Helper()
	return e.query(`SELECT trim(id || ' ' || phase || ' ' || ifnull(end_reason, '')) FROM deployment_requests ORDER BY id`)
}

func (e *depEnv) lastRequestID() (id int64) {
	e.t.Helper()
	if _, err := fmt.Sscan(e.query(`SELECT max(id) FROM deployment_requests`)[0], &id); err != nil {
		e.t.Fatal(err)
	}
	return id
}

// told is "id reason" per cancelled event another hook was given.
func (e *depEnv) told() []string {
	e.t.Helper()
	e.flushEvents()
	out := []string{}
	for _, ev := range e.hook.EventsOfType(hourglass.EventDeploymentRequestCancelled) {
		r := ev.Data["request"].(map[string]any)
		if r["phase"] != "cancelled" {
			e.t.Errorf("the cancelled event of %v has phase %v", r["id"], r["phase"])
		}
		out = append(out, fmt.Sprintf("%v %v", r["id"], ev.Data["reason"]))
	}
	return out
}

func wantList(t *testing.T, what string, got []string, want ...string) {
	t.Helper()
	if len(got) == 0 && len(want) == 0 {
		return
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s: %q, want %q", what, got, want)
	}
}

// waitCalls waits until the receiver has been called n times.
func (b *backend) waitCalls(n int) {
	b.t.Helper()
	for deadline := time.Now().Add(10 * time.Second); len(b.receiver.Calls()) < n; time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			b.t.Fatalf("the receiver got %d calls, want %d", len(b.receiver.Calls()), n)
		}
	}
}

// during runs change while the receiver is deciding on a request, and returns
// the answer to it.
func (e *depEnv) during(body string, change func()) *httptest.ResponseRecorder {
	e.t.Helper()
	n := len(e.receiver.Calls())
	gate := make(chan struct{})
	e.receiver.SetCallGate(gate)
	defer e.receiver.SetCallGate(nil)
	open := sync.OnceFunc(func() { close(gate) })
	var rec *httptest.ResponseRecorder
	done := make(chan struct{})
	go func() { defer close(done); rec = e.submit(&e.alice, body) }()
	defer func() { open(); <-done }() // also when change fails the test
	e.waitCalls(n + 1)
	change()
	open()
	<-done
	return rec
}

// atOnce sends the bodies together: every one has passed the first checks and
// waits in the receiver before any is answered.
func (e *depEnv) atOnce(bodies ...string) []*httptest.ResponseRecorder {
	e.t.Helper()
	n := len(e.receiver.Calls())
	gate := make(chan struct{})
	e.receiver.SetCallGate(gate)
	defer e.receiver.SetCallGate(nil)
	open := sync.OnceFunc(func() { close(gate) })
	recs := make([]*httptest.ResponseRecorder, len(bodies))
	var wg sync.WaitGroup
	for i, b := range bodies {
		wg.Go(func() { recs[i] = e.submit(&e.alice, b) })
	}
	defer func() { open(); wg.Wait() }()
	e.waitCalls(n + len(bodies))
	open()
	wg.Wait()
	return recs
}

func detailsOf(t *testing.T, rec *httptest.ResponseRecorder) ujobj {
	t.Helper()
	d, _ := adObjOf(t, uObj(t, rec)["error"])["details"].(ujobj)
	return d
}

func TestDEP6_OnlyTheHolderCanAsk(t *testing.T) {
	e := newDepEnv(t)
	bob, boss := e.dev("bob"), e.user("boss", store.StatusActive, store.RoleAdmin)
	free := fmt.Sprintf("/api/v1/setups/%d/deployment-requests", e.setup("lab-04", true, nil))
	noHold := mods{"hold_id": nil}
	refused := func(what string, s *adSess, path, body string, status int, code string) string {
		t.Helper()
		rec := e.do("POST", path, s, true, body)
		if rec.Code != status {
			t.Errorf("%s: %d %s", what, rec.Code, rec.Body)
			return ""
		}
		_, msg := adErr(t, rec, status, code)
		return msg
	}
	for _, s := range []*adSess{&bob, &boss} { // an admin gets no exception
		refused("not the holder", s, e.submitPath(), e.deploy(noHold), 403, apierr.NotHolder)
		refused("the holder's hold", s, e.submitPath(), e.deploy(), 403, apierr.NotHolder)
	}
	if msg := refused("a free setup", &bob, free, e.deploy(noHold), 409, apierr.SetupNotHeld); msg != "lab-04 is free. Acquire it first." {
		t.Errorf("message %q", msg)
	}
	refused("an unknown setup", &e.alice, "/api/v1/setups/999/deployment-requests", e.deploy(), 404, apierr.NotFound)
	refused("the local admin", &e.adminS, e.submitPath(), e.deploy(noHold), 409, apierr.NotConfigured)

	// A hold that is not the caller's current one here, whoever it belongs to.
	other := e.hold(e.setup("lab-05", true, nil), bob.user.ID)
	a := e.submit(&e.alice, e.deploy(mods{"hold_id": other.ID}))
	b := e.submit(&e.alice, e.deploy(mods{"hold_id": 9999}))
	if f, _ := adErr(t, a, 400, apierr.Validation); f != "hold_id" || a.Body.String() != b.Body.String() {
		t.Errorf("someone else's hold: %s; no such hold: %s", a.Body, b.Body)
	}

	// Pending release.
	if _, err := e.st.SetReleaseRequested(uBg, e.h.ID, e.clk.Now()); err != nil {
		t.Fatal(err)
	}
	refused("pending release", &e.alice, e.submitPath(), e.deploy(), 409, apierr.Conflict)
	// The hold ended while the dialog was open; then someone else took the setup.
	if err := e.st.ReleaseHold(uBg, e.h.ID, &e.alice.user.ID, "", e.clk.Now()); err != nil {
		t.Fatal(err)
	}
	refused("ended", &e.alice, e.submitPath(), e.deploy(), 409, apierr.HoldEnded)
	e.hold(e.lab, bob.user.ID)
	refused("ended and taken", &e.alice, e.submitPath(), e.deploy(), 409, apierr.HoldEnded)

	if n := len(e.receiver.Calls()); n != 0 {
		t.Errorf("the receiver was asked %d times", n)
	}
	wantList(t, "requests", e.requests())
	wantList(t, "calls", e.calls())
}

func TestDEP6_OnlyTheHolderAndAdminsSeeARequest(t *testing.T) {
	e := newDepEnv(t)
	bob, boss := e.dev("bob"), e.user("boss", store.StatusActive, store.RoleAdmin)
	id := e.submitted(e.deploy(e.in(time.Hour)))
	unknown := e.do("GET", requestPath(999), &bob, false, "")
	for _, c := range []struct{ method, path string }{{"GET", requestPath(id)}, {"POST", requestPath(id) + "/cancel"}} {
		rec := e.do(c.method, c.path, &bob, true, "")
		adErr(t, rec, 404, apierr.NotFound)
		if rec.Body.String() != unknown.Body.String() {
			t.Errorf("%s tells a stranger the request exists: %s", c.method, rec.Body)
		}
	}
	want := e.read(&e.alice, id)
	for _, s := range []*adSess{&boss, &e.adminS} {
		if got := e.read(s, id); !reflect.DeepEqual(got, want) {
			t.Errorf("an admin reads %v, the holder %v", got, want)
		}
	}
	// With the feature off the holder still reads the open one, and nothing else.
	e.mode(settings.AutomationOff)
	e.read(&e.alice, id)
	for _, path := range []string{requestPath(id), requestPath(999), requestPath(0)} {
		uWantErr(t, e.do("GET", path, &bob, false, ""), 409, apierr.NotConfigured)
	}
	uWantOK(t, e.do("POST", requestPath(id)+"/cancel", &e.alice, true, ""), 200)
	uWantErr(t, e.do("GET", requestPath(id), &e.alice, false, ""), 409, apierr.NotConfigured)
	e.read(&boss, id)
	for _, rec := range []*httptest.ResponseRecorder{e.submit(&e.alice, "not json"), e.submit(&e.alice, e.deploy()), e.do("GET", "/api/v1/deployment-form", &e.alice, false, "")} {
		uWantErr(t, rec, 409, apierr.NotConfigured)
	}
}

// The id in the two routes names a request, never a person: nobody but the
// holder and admins learns that it exists, the holder's own managers included.
func TestDEP6_OtherPeopleLearnNothingOfARequest(t *testing.T) {
	e := newDepEnv(t)
	lead := e.user("lead", store.StatusActive, store.RoleManager) // cannot hold a setup, so the feature is not available
	mgr := e.user("mgr", store.StatusActive, store.RoleDeveloper, store.RoleManager)
	bob := e.dev("bob")
	for _, l := range [][2]int64{{e.alice.user.ID, mgr.user.ID}, {mgr.user.ID, lead.user.ID}} {
		if err := e.st.SetReportingLine(uBg, l[0], l[1], nil, e.clk.Now()); err != nil {
			t.Fatal(err)
		}
	}
	check := func(id int64) {
		t.Helper()
		before := e.stored(id)
		for _, c := range []struct {
			name   string
			s      *adSess
			status int
			code   string
		}{
			{"another developer", &bob, 404, apierr.NotFound},
			{"the holder's manager, a developer too", &mgr, 404, apierr.NotFound},
			{"a manager only", &lead, 409, apierr.NotConfigured},
		} {
			for _, r := range []struct{ method, suffix, body string }{
				{"GET", "", ""}, {"POST", "/cancel", ""}, {"POST", "/cancel", `{"reason":"Let me."}`}, {"POST", "/cancel", "not json"},
			} {
				rec := e.do(r.method, requestPath(id)+r.suffix, c.s, true, r.body)
				if rec.Code != c.status || permExactError(t, rec) != c.code {
					t.Errorf("%s, %s%s: %d %s, want %d %s", c.name, r.method, r.suffix, rec.Code, rec.Body, c.status, c.code)
				}
				if none := e.do(r.method, requestPath(999)+r.suffix, c.s, true, r.body); none.Code != rec.Code || none.Body.String() != rec.Body.String() {
					t.Errorf("%s, %s%s: %s, but %s for no such request", c.name, r.method, r.suffix, rec.Body, none.Body)
				}
			}
		}
		if after := e.stored(id); !reflect.DeepEqual(after, before) {
			t.Errorf("the request changed from %+v to %+v", before, after)
		}
	}
	id := e.submitted(e.deploy(e.in(time.Hour)))
	check(id)
	wantList(t, "cancelled events", e.told())
	uWantOK(t, e.do("POST", requestPath(id)+"/cancel", &e.alice, true, ""), 200)
	check(id) // ended
}

func TestDEP9_PastTimeIsRefusedAtTheTimeField(t *testing.T) {
	e := newDepEnv(t)
	for _, c := range []struct {
		at string
		ok bool
	}{
		{store.FormatTime(e.clk.Now().Add(-time.Minute)), false},
		{store.FormatTime(e.clk.Now()), false},
		{"2026-11-19T11:30:00+02:00", false}, // 09:30 UTC; the clock says 10:00
		{"tomorrow", false},
		{"9999-12-31T23:59:59-10:00", false},
		{"", false},
		{store.FormatTime(e.clk.Now().Add(time.Millisecond)), true},
	} {
		rec := e.submit(&e.alice, e.deploy(mods{"run_at": c.at}))
		if c.ok {
			uWantOK(t, rec, 201)
			continue
		}
		if f, msg := adErr(t, rec, 400, apierr.Validation); f != "run_at" || msg == "" {
			t.Errorf("%q: field %q, message %q", c.at, f, msg)
		}
	}
	if n := len(e.receiver.Calls()); n != 1 {
		t.Errorf("the receiver was asked %d times, want once", n)
	}
}

func TestDEP9_TimeIsStoredInUTC(t *testing.T) {
	e := newDepEnv(t)
	id := e.submitted(e.deploy(mods{"run_at": "2026-11-20T02:00:00+05:30"}))
	wantList(t, "stored run_at", e.query(`SELECT run_at FROM deployment_requests`), "2026-11-19T20:30:00.000Z")
	if got := e.read(&e.alice, id); got["run_at"] != "2026-11-19T20:30:00.000Z" || got["phase"] != "scheduled" {
		t.Errorf("read %v", got)
	}
	if at := e.receiver.Calls()[0].Request.RunAt; at == nil || store.FormatTime(*at) != "2026-11-19T20:30:00.000Z" {
		t.Errorf("the receiver got %v", at)
	}
}

func TestDEP10_FormIsCheckedBeforeTheReceiverIsCalled(t *testing.T) {
	e := newDepEnv(t)
	build := mods{"preset": "latest_passed"}
	for _, c := range []struct {
		name, field string
		answers     any
	}{
		{"a required answer is missing", "answers.build", mods{"channel": mods{"choice": "stable"}}},
		{"no such choice", "answers.channel", mods{"channel": mods{"choice": "beta"}, "build": build}},
		{"a field that is not shown", "answers.replicas", mods{"channel": mods{"choice": "stable"}, "replicas": mods{"choice": "3"}, "build": build}},
		{"no answers", "answers", nil},
	} {
		rec := e.submit(&e.alice, e.deploy(mods{"answers": c.answers}))
		f, _ := adErr(t, rec, 400, apierr.Validation)
		if f != c.field {
			t.Errorf("%s: field %q, want %q", c.name, f, c.field)
		}
		if key, ok := strings.CutPrefix(c.field, "answers."); ok {
			if fields, _ := detailsOf(t, rec)["fields"].(ujobj); fields[key] == nil {
				t.Errorf("%s: no message for the field: %s", c.name, rec.Body)
			}
		}
	}
	for name, c := range map[string]struct{ body, field string }{
		"no action":                        {e.deploy(mods{"action": nil}), "action"},
		"no such action":                   {e.deploy(mods{"action": "restart"}), "action"},
		"a deploy without a revision":      {e.deploy(mods{"form_revision": nil}), "form_revision"},
		"a deploy that releases":           {e.deploy(mods{"release_when_deleted": true}), "release_when_deleted"},
		"an undeploy with a form":          {e.undeploy(mods{"form_revision": 1}), "form_revision"},
		"an undeploy with answers":         {e.undeploy(mods{"answers": mods{"build": build}}), "answers"},
		"a member of the wrong type":       {e.deploy(mods{"hold_id": "one"}), "hold_id"},
		"a member the route does not know": {e.deploy(mods{"test": true}), ""},
	} {
		if f, _ := adErr(t, e.submit(&e.alice, c.body), 400, apierr.Validation); f != c.field {
			t.Errorf("%s: field %q, want %q", name, f, c.field)
		}
	}
	if n := len(e.receiver.Calls()); n != 0 {
		t.Errorf("the receiver was asked %d times", n)
	}
	// What it is asked, once the form is right.
	id := e.submitted(e.deploy())
	c := e.receiver.Calls()[0]
	r := c.Request
	if c.Test || r.ID != id || r.Replaces != nil || r.Action != "deploy" || r.RunAt != nil || r.ReleaseWhenDeleted ||
		*r.Answers["build"].Text != "4711" || *r.Answers["channel"].Choice != "stable" || !*r.Answers["keep_logs"].Checked {
		t.Errorf("the receiver got %s", adBytes(c))
	}
	if c.User == nil || c.User.Username != e.alice.user.Username || !reflect.DeepEqual(c.User.Roles, []string{"developer"}) ||
		c.Setup == nil || c.Setup.Name != "lab-03" || c.Setup.Labels["tier"] != "gold" || string(c.Setup.Details) != `{"k":1}` ||
		c.Hold == nil || c.Hold.ID != e.h.ID || c.Hold.UserID != e.alice.user.ID {
		t.Errorf("the receiver got user %+v, setup %+v, hold %+v", c.User, c.Setup, c.Hold)
	}
}

func TestDEP10_RefusalStoresNothingAndCarriesFieldMessages(t *testing.T) {
	e := newDepEnv(t)
	e.receiver.SetAnswer(hourglass.DeploymentAnswer{Message: "Build 4711 has not passed checks.",
		Fields: map[string]string{"build": "It failed one.", "unknown": "dropped"}})
	rec := e.submit(&e.alice, e.deploy())
	if f, msg := adErr(t, rec, 409, apierr.DeploymentRefused); f != "" || msg != "Build 4711 has not passed checks." {
		t.Errorf("field %q, message %q", f, msg)
	}
	if d := detailsOf(t, rec); !reflect.DeepEqual(d, ujobj{"fields": ujobj{"build": "It failed one."}}) {
		t.Errorf("details %v", d)
	}
	e.receiver.SetAnswer(hourglass.DeploymentAnswer{Message: "No."})
	if d := detailsOf(t, e.submit(&e.alice, e.deploy())); d != nil {
		t.Errorf("details %v for a refusal with no field message", d)
	}
	wantList(t, "requests", e.requests())
	wantList(t, "calls", e.calls(), "submit 1 refused", "submit 2 refused")
	wantList(t, "cancelled events", e.told())
}

func TestDEP10_SlowOrUnreachableReceiverIsAutomationUnavailable(t *testing.T) {
	const limit = 100 * time.Millisecond
	b := newBackend(t, backendOpts{start: time.Date(2026, 11, 19, 10, 0, 0, 0, time.UTC), startEvents: true, callTimeout: limit})
	e := newDepEnvOf(t, &adEnv{backend: b, adminS: b.session(b.admin)})
	unavailable := func(what string) {
		t.Helper()
		rec := e.submit(&e.alice, e.deploy())
		if _, msg := adErr(t, rec, 409, apierr.AutomationUnavailable); msg != "Automation is unavailable." {
			t.Errorf("%s: message %q", what, msg)
		}
		if d := detailsOf(t, rec); d != nil { // why is for admins
			t.Errorf("%s: a developer is told %v", what, d)
		}
	}
	e.receiver.SetDown()
	unavailable("unreachable")
	// Slow, and deaf to the end of its context: the limit holds all the same.
	release := make(chan struct{})
	t.Cleanup(func() { close(release) })
	e.receiver.SetScript(func(context.Context, hourglass.DeploymentCall) (hourglass.DeploymentAnswer, error) {
		<-release
		return hourglass.DeploymentAnswer{Accepted: true}, nil
	})
	began := time.Now()
	unavailable("slow")
	if d := time.Since(began); d < limit || d > 20*limit {
		t.Errorf("the answer took %v, with a limit of %v", d, limit)
	}
	wantList(t, "requests", e.requests())
	wantList(t, "calls", e.calls(), "submit 1 not_delivered unreachable", "submit 2 not_delivered timeout")

	// An admin who holds the setup reads why.
	boss := e.user("boss", store.StatusActive, store.RoleAdmin)
	h := e.hold(e.setup("lab-04", true, nil), boss.user.ID)
	e.receiver.SetDown()
	rec := e.do("POST", fmt.Sprintf("/api/v1/setups/%d/deployment-requests", h.SetupID), &boss, true, e.deploy(mods{"hold_id": h.ID}))
	adErr(t, rec, 409, apierr.AutomationUnavailable)
	if d := detailsOf(t, rec); !reflect.DeepEqual(d, ujobj{"reason": "unreachable"}) {
		t.Errorf("an admin is told %v", d)
	}
}

func TestDEP11_OneOpenRequestPerHold(t *testing.T) {
	t.Run("two at once", func(t *testing.T) {
		e := newDepEnv(t)
		recs := e.atOnce(e.deploy(), e.deploy())
		if recs[0].Code == 201 {
			recs[0], recs[1] = recs[1], recs[0]
		}
		uWantErr(t, recs[0], 409, apierr.RequestOpen)
		won := idOf(uWantOK(t, recs[1], 201))
		lost := 3 - won // ids 1 and 2
		wantList(t, "requests", e.requests(), fmt.Sprintf("%d due", won))
		calls := e.receiver.Calls()
		if a, b := calls[0].Request.ID, calls[1].Request.ID; a == b || a+b != 3 {
			t.Errorf("the receiver saw ids %d and %d", a, b)
		}
		if got := e.calls(); len(got) != 2 || got[0] == got[1] {
			t.Errorf("calls %q", got)
		}
		wantList(t, "cancelled events", e.told(), fmt.Sprintf("%d not_stored", lost))
	})
	t.Run("many at once", func(t *testing.T) {
		e := newDepEnv(t)
		bodies := make([]string, 8)
		for i := range bodies {
			bodies[i] = e.deploy()
		}
		stored := 0
		for _, rec := range e.atOnce(bodies...) {
			if rec.Code == 201 {
				stored++
			} else {
				uWantErr(t, rec, 409, apierr.RequestOpen)
			}
		}
		if stored != 1 || len(e.requests()) != 1 || len(e.calls()) != 8 || len(e.told()) != 7 {
			t.Errorf("%d answered 201; requests %q, calls %q, told %q", stored, e.requests(), e.calls(), e.told())
		}
	})
	t.Run("ids and the time of storing", func(t *testing.T) {
		b := newBackend(t, backendOpts{start: time.Date(2026, 11, 19, 10, 0, 0, 0, time.UTC), startEvents: true, callTimeout: 100 * time.Millisecond})
		e := newDepEnvOf(t, &adEnv{backend: b, adminS: b.session(b.admin)})
		e.receiver.SetCallGate(make(chan struct{})) // never opens
		uWantErr(t, e.submit(&e.alice, e.deploy()), 409, apierr.AutomationUnavailable)
		e.receiver.SetCallGate(nil)
		e.receiver.SetAnswer(hourglass.DeploymentAnswer{Message: "No."})
		uWantErr(t, e.submit(&e.alice, e.deploy()), 409, apierr.DeploymentRefused)
		// The service takes 7 seconds, by the server's clock.
		drawn := e.clk.Now()
		e.receiver.SetScript(func(context.Context, hourglass.DeploymentCall) (hourglass.DeploymentAnswer, error) {
			e.clk.Advance(7 * time.Second)
			return hourglass.DeploymentAnswer{Accepted: true}, nil
		})
		id := e.submitted(e.deploy())
		want := store.FormatTime(drawn.Add(7 * time.Second))
		if got := e.read(&e.alice, id); id != 3 || got["created_at"] != want || got["due_at"] != want || got["phase"] != "due" {
			t.Errorf("request %v; want id 3, created and due at %s", got, want)
		}
		wantList(t, "calls", e.calls(), "submit 1 not_delivered timeout", "submit 2 refused", "submit 3 accepted")
		uWantErr(t, e.submit(&e.alice, e.deploy()), 409, apierr.RequestOpen)
		if n := len(e.receiver.Calls()); n != 3 {
			t.Errorf("the receiver was asked %d times, want 3", n)
		}
	})
	t.Run("a new one after each ending", func(t *testing.T) {
		e := newDepEnv(t)
		report := func(phase string) func(int64) {
			return func(id int64) {
				if _, err := e.st.SetDeploymentStatus(uBg, id, store.DeploymentStatus{Phase: phase, ObservedAt: e.clk.Now(), ReceivedAt: e.clk.Now(), Service: "deployer"}); err != nil {
					t.Fatal(err)
				}
			}
		}
		for i, end := range []func(int64){
			func(id int64) {
				e.clk.Advance(10 * time.Minute)
				uWantOK(t, e.do("POST", requestPath(id)+"/cancel", &e.alice, true, ""), 200)
			},
			func(id int64) { uWantOK(t, e.send("POST", requestPath(id)+"/cancel", `{"reason":"Stuck."}`), 200) },
			report(store.DeploymentFailed),
			func(id int64) {
				report(store.DeploymentInProgress)(id)
				uWantErr(t, e.submit(&e.alice, e.deploy()), 409, apierr.RequestOpen)
				report(store.DeploymentSucceeded)(id)
				e.clk.Advance(time.Minute)
				e.poll() // the setup is gone again
			},
		} {
			id := e.submitted(e.deploy())
			uWantErr(t, e.submit(&e.alice, e.deploy()), 409, apierr.RequestOpen)
			end(id)
			if e.stored(id).Open() {
				t.Fatalf("ending %d left the request open", i)
			}
		}
		e.submitted(e.deploy())
	})
}

func TestDEP14_ReadOfOneRequestHasItsTimes(t *testing.T) {
	e := newDepEnv(t)
	created := store.FormatTime(e.clk.Now())
	runAt := e.clk.Now().Add(time.Hour)
	id := e.submitted(e.deploy(e.in(time.Hour)))
	read := func() ujobj { t.Helper(); return e.read(&e.alice, id) }
	got := read()
	uWantKeys(t, "request", got, "id", "replaces", "action", "phase", "overdue", "run_at", "due_at", "created_at", "updated_at",
		"release_when_deleted", "hold_id", "setup_id", "setup_name", "fields", "answers", "status")
	if got["created_at"] != created || got["run_at"] != store.FormatTime(runAt) || got["due_at"] != nil || got["phase"] != "scheduled" ||
		got["setup_name"] != "lab-03" || int64(got["hold_id"].(float64)) != e.h.ID || got["status"] != nil {
		t.Errorf("scheduled: %v", got)
	}
	e.clk.Set(runAt.Add(20 * time.Second))
	if err := e.st.Tx(uBg, func(tx *store.Tx) error { _, err := tx.MakeDeploymentRequestsDue(uBg, e.clk.Now()); return err }); err != nil {
		t.Fatal(err)
	}
	if got = read(); got["phase"] != "due" || got["due_at"] != store.FormatTime(runAt) || got["created_at"] != created || got["overdue"] != false {
		t.Errorf("due: %v", got)
	}
	e.clk.Set(runAt.Add(10*time.Minute - time.Millisecond))
	if got = read(); got["overdue"] != false {
		t.Error("overdue before 10 minutes")
	}
	e.clk.Set(runAt.Add(10 * time.Minute))
	if got = read(); got["overdue"] != true {
		t.Error("not overdue after 10 minutes")
	}
	at := store.FormatTime(e.clk.Now())
	if _, err := e.st.SetDeploymentStatus(uBg, id, store.DeploymentStatus{Phase: store.DeploymentInProgress, Message: "Installing.",
		ObservedAt: e.clk.Now(), ReceivedAt: e.clk.Now(), Service: "deployer", ResolvedJSON: `{"build":"4711"}`}); err != nil {
		t.Fatal(err)
	}
	want := ujobj{"message": "Installing.", "observed_at": at, "received_at": at, "resolved": ujobj{"build": "4711"}}
	if got = read(); got["phase"] != "in_progress" || got["overdue"] != false || !reflect.DeepEqual(got["status"], want) {
		t.Errorf("in progress: %v", got)
	}
}

func TestDEP2_FormChangedIsItsOwnRefusal(t *testing.T) {
	e := newDepEnv(t)
	form := uWantOK(t, e.do("GET", "/api/v1/deployment-form", &e.alice, false, ""), 200)
	if want := jsonObj(t, formBody(1, neutralFields)); !reflect.DeepEqual(form, want) {
		t.Errorf("the developer reads %v, want %v", form, want)
	}
	e.saveForm(`[{"key":"build","label":"Version","type":"text","required":true}]`)
	// The old answers do not fit the new form either; the revision comes first.
	if _, msg := adErr(t, e.submit(&e.alice, e.deploy()), 409, apierr.FormChanged); msg != "The form has changed. Check your answers." {
		t.Errorf("message %q", msg)
	}
	if n := len(e.receiver.Calls()); n != 0 {
		t.Errorf("the receiver was asked %d times", n)
	}
	e.submitted(e.deploy(mods{"form_revision": 2, "answers": mods{"build": mods{"text": "4711"}}}))
}

func TestDEP2_RequestKeepsItsLabelsAndAnswersAfterAFormEdit(t *testing.T) {
	e := newDepEnv(t)
	id := e.submitted(e.deploy(mods{"answers": mods{"channel": mods{"choice": "next"}, "replicas": mods{"choice": "3"},
		"build": mods{"preset": "latest_passed"}, "access_code": mods{"secret": "x9"}}}))
	want := e.read(&e.alice, id)
	fields := jsonObj(t, `{"fields":[{"key":"channel","label":"Channel","type":"choice"},{"key":"replicas","label":"Replicas","type":"choice"},
		{"key":"build","label":"Build","type":"text","presets":[{"key":"latest_passed","label":"Latest that passed checks"}]},
		{"key":"access_code","label":"Access code","type":"secret"},{"key":"keep_logs","label":"Keep logs","type":"checkbox"}]}`)["fields"]
	if !reflect.DeepEqual(want["fields"], fields) {
		t.Errorf("fields %v", want["fields"])
	}
	answers := jsonObj(t, `{"channel":{"choice":"next"},"replicas":{"choice":"3"},"build":{"preset":"latest_passed"},"access_code":{"secret_given":true}}`)
	if !reflect.DeepEqual(want["answers"], map[string]any(answers)) {
		t.Errorf("answers %v", want["answers"])
	}
	e.saveForm(`[{"key":"build","label":"Version","type":"choice","choices":["a"]},{"key":"zone","label":"Zone","type":"text"}]`)
	if got := e.read(&e.alice, id); !reflect.DeepEqual(got, want) {
		t.Errorf("after the edit %v, before it %v", got, want)
	}
}

func TestDEP18_UndeployOnlyOnTheCallersDeployedHold(t *testing.T) {
	ad := newAdEnv(t)
	e := &depEnv{adEnv: ad, alice: ad.dev("alice")}
	e.lab = e.setup("lab-03", true, nil)
	e.h = e.hold(e.lab, e.alice.user.ID)
	e.saveForm(neutralFields)
	e.mode(settings.AutomationOn)
	bob := e.dev("bob")
	no := func(what, body, says string) {
		t.Helper()
		if _, msg := adErr(t, e.submit(&e.alice, body), 409, apierr.Conflict); !strings.Contains(msg, says) {
			t.Errorf("%s: message %q does not say %q", what, msg, says)
		}
	}
	// Before the first good poll nobody knows.
	no("no poll", e.undeploy(nil), "not known yet")
	no("no poll", e.deploy(), "not known yet")
	e.poll()
	no("not deployed", e.undeploy(nil), "is not deployed")
	e.poll("lab-03")
	no("deployed", e.deploy(), "already deployed")
	uWantErr(t, e.submit(&bob, e.undeploy(mods{"hold_id": nil})), 403, apierr.NotHolder)
	id := e.submitted(e.undeploy(mods{"release_when_deleted": true}))
	if got := e.read(&e.alice, id); got["action"] != "undeploy" || got["release_when_deleted"] != true ||
		!reflect.DeepEqual(got["answers"], ujobj{}) || !reflect.DeepEqual(got["fields"], []any{}) {
		t.Errorf("read %v", got)
	}
	if c := e.receiver.Calls(); len(c) != 1 || !c[0].Request.ReleaseWhenDeleted || c[0].Request.Action != "undeploy" {
		t.Errorf("the receiver got %s", adBytes(c))
	}
	// It succeeds; until a poll that started later, the old one decides nothing,
	// for a new holder either.
	if _, err := e.st.SetDeploymentStatus(uBg, id, store.DeploymentStatus{Phase: store.DeploymentSucceeded, ObservedAt: e.clk.Now(), ReceivedAt: e.clk.Now(), Service: "deployer"}); err != nil {
		t.Fatal(err)
	}
	no("after a success", e.undeploy(nil), "not known yet")
	no("after a success", e.deploy(), "not known yet")
	e.poll("lab-03") // started in the same millisecond, so not later
	no("a poll that is not later", e.deploy(), "not known yet")
	if err := e.st.ReleaseHold(uBg, e.h.ID, &e.alice.user.ID, "", e.clk.Now()); err != nil {
		t.Fatal(err)
	}
	e.h = e.hold(e.lab, e.alice.user.ID)
	no("a new hold", e.deploy(), "not known yet")
	e.clk.Advance(time.Minute)
	e.poll()
	no("the next poll", e.undeploy(nil), "is not deployed")
	e.submitted(e.deploy())
	if n := len(e.receiver.Calls()); n != 2 {
		t.Errorf("the receiver was asked %d times, want 2", n)
	}
}

// The feature is turned off, or the tester removed, while the service decides:
// nothing new is stored (DEP-1), and the service is told.
func TestDEP1_NothingIsStoredAfterTheFeatureIsTurnedOff(t *testing.T) {
	e := newDepEnv(t)
	rec := e.during(e.deploy(), func() { e.mode(settings.AutomationOff) })
	uWantErr(t, rec, 409, apierr.NotConfigured)
	wantList(t, "requests", e.requests())
	wantList(t, "calls", e.calls(), "submit 1 accepted")
	wantList(t, "cancelled events", e.told(), "1 not_stored")
}

// A browser that goes away while the service decides changes nothing: the
// service has the request, so it is stored.
func TestDEP10_AnAcceptedRequestIsStoredWhenTheBrowserHasGone(t *testing.T) {
	e := newDepEnv(t)
	gate := make(chan struct{})
	e.receiver.SetCallGate(gate)
	ctx, disconnect := context.WithCancel(uBg)
	req := httptest.NewRequest("POST", e.submitPath(), strings.NewReader(e.deploy())).WithContext(ctx)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Cookie", auth.SessionCookie+"="+e.alice.cookie)
	req.Header.Set(auth.CSRFHeader, e.alice.csrf)
	done := make(chan struct{})
	go func() { defer close(done); e.backend.h.ServeHTTP(httptest.NewRecorder(), req) }()
	e.waitCalls(1)
	disconnect()
	close(gate)
	<-done
	wantList(t, "requests", e.requests(), "1 due")
	wantList(t, "cancelled events", e.told())
}

// A browser that leaves during the call is no server error, and a failure to
// store the request is one, whether or not the browser is still there. Neither
// line holds the secret answer.
func TestDEP10_ABrowserThatLeavesIsNotLoggedAsAnError(t *testing.T) {
	const secret = "Zq7Wx4KvTb6Yc2Hd"
	leave := func(e *depEnv, meanwhile func()) string {
		gate := make(chan struct{})
		e.receiver.SetCallGate(gate)
		open := sync.OnceFunc(func() { close(gate) })
		ctx, disconnect := context.WithCancel(uBg)
		defer disconnect()
		body := e.deploy(mods{"answers": mods{"channel": mods{"choice": "stable"}, "build": mods{"text": "4711"}, "access_code": mods{"secret": secret}}})
		req := httptest.NewRequest("POST", e.submitPath(), strings.NewReader(body)).WithContext(ctx)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Cookie", auth.SessionCookie+"="+e.alice.cookie)
		req.Header.Set(auth.CSRFHeader, e.alice.csrf)
		before := len(e.logs.String())
		done := make(chan struct{})
		go func() { defer close(done); e.backend.h.ServeHTTP(httptest.NewRecorder(), req) }()
		defer func() { open(); <-done }() // also when waitCalls fails the test
		e.waitCalls(1)
		meanwhile()
		disconnect()
		open()
		<-done
		logged := e.logs.String()[before:]
		if strings.Contains(logged, secret) {
			t.Errorf("the secret is in the log: %s", logged)
		}
		return logged
	}

	e := newDepEnv(t)
	logged := leave(e, func() {})
	wantList(t, "requests", e.requests(), "1 due")
	if strings.Contains(logged, `"level":"ERROR"`) || !strings.Contains(logged, `"level":"INFO","msg":"client went away"`) {
		t.Errorf("the browser left, and the log has: %s", logged)
	}

	e = newDepEnv(t)
	logged = leave(e, func() {
		e.exec(`CREATE TRIGGER broken BEFORE INSERT ON deployment_requests BEGIN SELECT RAISE(ABORT, 'broken store'); END`)
	})
	wantList(t, "requests", e.requests())
	if !strings.Contains(logged, `"level":"ERROR","msg":"request failed"`) || !strings.Contains(logged, "broken store") {
		t.Errorf("the store failed, and the log has: %s", logged)
	}
}
