// SPDX-License-Identifier: MIT

package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/panset/hourglass/internal/api/apierr"
	"github.com/panset/hourglass/internal/deployments"
	"github.com/panset/hourglass/internal/store"
	"github.com/panset/hourglass/pkg/hourglass"
)

// The whole feature in one walk (docs/design/deployment-requests.md, A, C and
// H): an admin, two developers and an integration service that is a real HTTP
// server and calls Hourglass over HTTP. Each step is asserted as each of them
// reads it from the API.

// walkFields has two choices, two fields that depend on one of them, two texts
// with a preset and two secrets.
const walkFields = `[
	{"key":"channel","label":"Channel","type":"choice","required":true,"choices":["stable","next"],"default":"stable"},
	{"key":"region","label":"Region","type":"choice","required":true,"choices":["north","south"],"default":"north"},
	{"key":"replicas","label":"Replicas","type":"choice","required":true,"choices":["1","3"],"show_when":{"field":"channel","any_of":["next"]}},
	{"key":"keep_logs","label":"Keep logs","type":"choice","required":true,"choices":["day","week"],"show_when":{"field":"channel","any_of":["next"]}},
	{"key":"build","label":"Build","type":"text","required":true,"presets":[{"key":"latest_passed","label":"Latest that passed checks"}],"default":{"preset":"latest_passed"}},
	{"key":"addon_build","label":"Add-on build","type":"text","required":true,"presets":[{"key":"latest_passed","label":"Latest that passed checks"}],"default":{"preset":"latest_passed"}},
	{"key":"access_code","label":"Access code","type":"secret","required":false},
	{"key":"viewer_code","label":"Viewer code","type":"secret","required":false}]`

// What the people of the walk type as secrets.
const (
	walkAccess     = `Zq7Wx4Kv&<"Tb6Yc2Hd`
	walkViewer     = `Mn8Jt3Fs<"&Rk9Pd5Lb`
	walkTestAccess = `Gh2Vc9Xz"&<Nw4Sf7Qm`
	walkTestViewer = `Lp6Dy8Ur&"<Kj3Bt5Ea`
)

const refusedBuild = "Build 12 has not passed checks."

func walkAnswers(access, viewer string) mods {
	return mods{"channel": mods{"choice": "next"}, "region": mods{"choice": "south"}, "replicas": mods{"choice": "3"}, "keep_logs": mods{"choice": "week"},
		"build": mods{"preset": "latest_passed"}, "addon_build": mods{"text": "4711"}, "access_code": mods{"secret": access}, "viewer_code": mods{"secret": viewer}}
}

// automation is the scripted integration service. It accepts every request
// except one for build 12, and does the rest when the test tells it to.
type automation struct {
	t         *testing.T
	far       farEnd // its HTTP server, and what it was sent
	srv       *httptest.Server
	hourglass string // the URL of Hourglass
	token     string
}

func (*automation) Name() string { return "automation" }

// Handle sends an event as a webhook does. The bundled webhook hook has its own
// tests: core does not import it.
func (s *automation) Handle(ctx context.Context, e hourglass.Event) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.srv.URL, bytes.NewReader(adBytes(e)))
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("status %d", resp.StatusCode)
	}
	return nil
}

func (s *automation) answer(w http.ResponseWriter, body []byte) {
	var m struct {
		Type    string
		Request struct {
			Answers map[string]hourglass.FieldAnswer
		}
	}
	if err := json.Unmarshal(body, &m); err != nil {
		s.t.Errorf("the service was sent %q", body)
	}
	switch b := m.Request.Answers["build"].Text; {
	case m.Type != hourglass.DeploymentSubmitType:
	case b != nil && *b == "12":
		_, _ = w.Write(adBytes(mods{"accepted": false, "message": "Not with this build.", "fields": mods{"build": refusedBuild}}))
	default:
		_, _ = io.WriteString(w, `{"accepted":true}`)
	}
}

// sent is every body of a type the service was sent, oldest first.
func (s *automation) sent(typ string) (out []ujobj) {
	s.t.Helper()
	for _, body := range s.far.got() {
		if m := jsonObj(s.t, string(body)); m["type"] == typ {
			out = append(out, m)
		}
	}
	return out
}

// asked is the submit of a request, which the service keeps for its secrets.
func (s *automation) asked(id int64) ujobj {
	s.t.Helper()
	for _, m := range s.sent(hourglass.DeploymentSubmitType) {
		if idOf(m["request"].(ujobj)) == id {
			return m
		}
	}
	s.t.Fatalf("the service was never asked for request %d", id)
	return nil
}

// call is a request of the service to Hourglass, over HTTP.
func (s *automation) call(method, path, body string) *httptest.ResponseRecorder {
	s.t.Helper()
	req, err := http.NewRequest(method, s.hourglass+path, strings.NewReader(body))
	if err != nil {
		s.t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+s.token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		s.t.Fatal(err)
	}
	defer resp.Body.Close()
	rec := httptest.NewRecorder()
	rec.Code = resp.StatusCode
	if _, err := io.Copy(rec.Body, resp.Body); err != nil {
		s.t.Fatal(err)
	}
	return rec
}

// open is what the service reads: the open requests by id.
func (s *automation) open() map[int64]ujobj {
	s.t.Helper()
	out := map[int64]ujobj{}
	for _, r := range adArr(s.t, uWantOK(s.t, s.call("GET", openRequestsPath, ""), 200), "requests") {
		out[idOf(r.(ujobj))] = r.(ujobj)
	}
	return out
}

// walk is one Hourglass with its people. Alice becomes the tester and asks for
// the deployments; Bob is the second developer.
type walk struct {
	*depEnv
	bob  adSess
	svc  *automation
	want ujobj // Alice's request, as her row should have it
	tick chan time.Time
	idle chan time.Duration

	mu   sync.Mutex
	seen []string // every response anyone was given
}

// recorder keeps the body of a response.
type recorder struct {
	http.ResponseWriter
	body bytes.Buffer
}

func (r *recorder) Write(p []byte) (int, error) { r.body.Write(p); return r.ResponseWriter.Write(p) }

// newWalk is Hourglass after an install: one setup, a service account, a good
// poll that reports nothing, and automated deployment never touched.
func newWalk(t *testing.T) *walk {
	t.Helper()
	w := &walk{svc: &automation{t: t}, tick: make(chan time.Time), idle: make(chan time.Duration, 1)}
	w.svc.far.set(w.svc.answer)
	w.svc.srv = httptest.NewServer(&w.svc.far)
	w.svc.far.url = w.svc.srv.URL
	b := newBackend(t, backendOpts{start: time.Date(2026, 11, 19, 10, 0, 0, 0, time.UTC), startEvents: true,
		runtime:  Runtime{Provider: "fake-provider", PressureSource: "fake-pressure", MeteringPolicy: "fake-policy", Hooks: []string{"automation"}},
		hooks:    []hourglass.Hook{w.svc},
		dueAfter: func(d time.Duration) <-chan time.Time { w.idle <- d; return w.tick }})
	b.receiver.SetScript(w.svc.far.ask)
	t.Cleanup(w.svc.srv.Close)

	routes := b.h
	b.h = http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		rec := &recorder{ResponseWriter: rw}
		routes.ServeHTTP(rec, r)
		w.mu.Lock()
		w.seen = append(w.seen, fmt.Sprint(r.Method, " ", r.URL.Path, " ", rw.Header(), " ", rec.body.String()))
		w.mu.Unlock()
	})
	hg := httptest.NewServer(b.h)
	t.Cleanup(hg.Close)
	w.svc.hourglass = hg.URL

	ad := &adEnv{backend: b, adminS: b.session(b.admin)}
	w.depEnv = &depEnv{adEnv: ad, alice: ad.dev("alice")}
	w.bob = ad.dev("bob")
	w.lab = idOf(uWantOK(t, w.send("POST", "/api/v1/admin/setups", `{"name":"lab-03","labels":{"tier":"gold"},"details":{"note":"sample"},"enabled":true}`), 201))
	acct := idOf(uWantOK(t, w.send("POST", "/api/v1/admin/service-accounts",
		`{"name":"deployer","scopes":["deployment_requests:read","deployment_requests:write"]}`), 201))
	w.svc.token = uWantOK(t, w.send("POST", fmt.Sprintf("/api/v1/admin/service-accounts/%d/tokens", acct), `{"expires_at":null}`), 201)["token"].(string)
	w.poll()

	// The real loop. Its waits end when the test says so.
	ctx, stop := context.WithCancel(uBg)
	done := make(chan struct{})
	go func() { defer close(done); _ = b.deploy.Run(ctx) }()
	t.Cleanup(func() { stop(); <-done })
	w.passed()
	return w
}

// passed waits for the end of a pass of the loop.
func (w *walk) passed() {
	w.t.Helper()
	select {
	case d := <-w.idle:
		if d > 5*time.Second {
			w.t.Errorf("the loop waits %v: no margin on the 10 seconds a request may be late", d)
		}
	case <-time.After(10 * time.Second):
		w.t.Fatal("the loop made no pass")
	}
}

// later moves the clock and lets the loop make its next pass.
func (w *walk) later(d time.Duration) {
	w.t.Helper()
	w.clk.Advance(d)
	w.tick <- time.Time{}
	w.passed()
	w.flushEvents()
}

// turnOn is an admin who saves the form and turns the feature on for everyone.
func (w *walk) turnOn() {
	w.t.Helper()
	uWantOK(w.t, w.send("PUT", adminFormPath, formBody(0, walkFields)), 200)
	w.setMode("on")
}

// acquires is Alice taking the setup through the API.
func (w *walk) acquires() {
	w.t.Helper()
	w.h = store.Hold{ID: idOf(uWantOK(w.t, w.do("POST", fmt.Sprintf("/api/v1/setups/%d/acquire", w.lab), &w.alice, true, ""), 201))}
	w.row("acquired", false, "deploy")
}

// asks is a submit of Alice that is accepted.
func (w *walk) asks(body string) int64 {
	w.t.Helper()
	sent := jsonObj(w.t, body)
	id := w.submitted(body)
	phase := "due"
	if sent["run_at"] != nil {
		phase = "scheduled"
	}
	w.want = ujobj{"id": float64(id), "action": sent["action"], "phase": phase, "overdue": false, "run_at": sent["run_at"],
		"release_when_deleted": sent["release_when_deleted"] == true, "message": nil, "updated_at": ts(w.clk.Now()), "can_change": false, "can_cancel": false}
	return id
}

// reports is the service reporting on a request, and being believed.
func (w *walk) reports(id int64, phase, message string, more mods) {
	w.t.Helper()
	body := mods{"phase": phase, "message": message}
	maps.Copy(body, more)
	if got := uWantOK(w.t, w.svc.call("POST", statusPath(id), string(adBytes(body))), 200); got["phase"] != phase {
		w.t.Errorf("the report of %s answered %v", phase, got)
	}
	maps.Copy(w.want, ujobj{"phase": phase, "message": message, "updated_at": ts(w.clk.Now()), "overdue": false, "can_cancel": false, "can_change": false})
}

// row asserts what each person reads while Alice holds the setup: her row with
// w.want and what she may do, nothing of it for Bob, the phase for the admin,
// and for the service the request while it is open.
func (w *walk) row(when string, deployed bool, may string) {
	w.t.Helper()
	can := func(what string) bool { return slices.Contains(strings.Fields(may), what) }
	var request any
	if w.want != nil {
		w.want["can_change"], w.want["can_cancel"] = can("change"), can("cancel")
		request = w.want
	}
	w.wantAutomation(when+": Alice", &w.alice, "lab-03", string(adBytes(ujobj{"can_deploy": can("deploy"), "can_undeploy": can("undeploy"),
		"form_revision": 1, "request": request})))
	w.wantAutomation(when+": Bob", &w.bob, "lab-03", "")
	for _, s := range []*adSess{&w.alice, &w.bob} {
		if r := w.setupRow(s, "lab-03"); r["state"] != "held" || r["deployed"] != deployed {
			w.t.Errorf("%s: %s reads state %v, deployed %v, want held and %v", when, s.user.Email, r["state"], r["deployed"], deployed)
		}
	}
	open := w.svc.open()
	if w.want == nil {
		if len(open) != 0 {
			w.t.Errorf("%s: the service reads %v", when, open)
		}
		return
	}
	id := idOf(w.want)
	uWantErr(w.t, w.do("GET", requestPath(id), &w.bob, false, ""), 404, apierr.NotFound)
	if _, all := w.list(); all[id]["phase"] != w.want["phase"] || all[id]["overdue"] != w.want["overdue"] {
		w.t.Errorf("%s: the admin reads %v", when, all[id])
	}
	ended := w.want["phase"] == "succeeded"
	if r, listed := open[id]; listed == ended || listed && (r["phase"] != w.want["phase"] || r["overdue"] != w.want["overdue"] || len(open) != 1) {
		w.t.Errorf("%s: the service reads %v", when, open)
	}
}

// views is everything a developer can read, to compare byte for byte.
func (w *walk) views(s *adSess) string {
	w.t.Helper()
	var all strings.Builder
	for _, r := range Routes() {
		if r.Method == "GET" && strings.HasPrefix(r.Pattern, "/api/") {
			rec := w.do("GET", strings.ReplaceAll(r.Pattern, "{id}", "1"), s, false, "")
			fmt.Fprintln(&all, r.Pattern, rec.Code, rec.Body)
		}
	}
	return all.String()
}

// nothingStored asserts, as each person reads it, that an attempt of Alice's
// left nothing behind, and that she still holds the setup and can ask again.
func (w *walk) nothingStored(attempt int64, outcome string, reason any) {
	w.t.Helper()
	w.want = nil
	w.row("after an attempt that was "+outcome, false, "deploy")
	w.wantHoldFields("after an attempt", &w.alice, w.h.ID, true, "")
	for _, s := range []*adSess{&w.alice, &w.adminS} {
		uWantErr(w.t, w.do("GET", requestPath(attempt), s, false, ""), 404, apierr.NotFound)
	}
	if short, _ := w.list(); short != nil {
		w.t.Errorf("the admin's list has %v", short)
	}
	calls := adArr(w.t, uWantOK(w.t, w.get(automationPath), 200), "calls")
	if c := calls[0].(ujobj); len(calls) != 1 || c["kind"] != "submit" || c["outcome"] != outcome || c["reason"] != reason {
		w.t.Errorf("the admin's latest calls: %v", calls)
	}
}

// secretsNowhere looks for each secret typed in the walk, which must have been
// handed to the receiver, in every response, every row and file of the database, the
// log, and every event.
func (w *walk) secretsNowhere(secrets ...string) {
	w.t.Helper()
	w.flushEvents()
	given := map[string]bool{}
	for _, c := range w.receiver.Calls() {
		for _, a := range c.Request.Answers {
			if a.Secret != nil {
				given[*a.Secret] = true
			}
		}
	}
	places := map[string]string{"the log": w.logs.String()}
	for i, body := range w.svc.far.got() {
		if typ := jsonObj(w.t, string(body))["type"]; typ != hourglass.DeploymentSubmitType {
			places[fmt.Sprintf("event %d, %v", i, typ)] = string(body)
		}
	}
	typed := map[string]bool{}
	for _, s := range secrets {
		typed[s] = true
	}
	if !reflect.DeepEqual(given, typed) {
		w.t.Errorf("the receiver was given %d secrets, want the %d that were typed", len(given), len(typed))
	}
	w.mu.Lock()
	for i, s := range w.seen {
		places[fmt.Sprintf("response %d", i)] = s
	}
	w.mu.Unlock()
	rows := 0
	for table, list := range w.tableRows() {
		rows += len(list)
		places["table "+table] = strings.Join(list, "\n")
	}
	for _, suffix := range []string{"", "-wal"} {
		raw, err := os.ReadFile(w.dbPath + suffix)
		if err != nil {
			w.t.Fatal(err)
		}
		places["the database file"+suffix] = string(raw)
	}
	for _, s := range secrets {
		for _, p := range pieces(s) {
			for where, text := range places {
				if i := strings.Index(text, p); i >= 0 {
					w.t.Fatalf("part of a secret is in %s: %.300s", where, text[max(0, i-100):])
				}
			}
		}
	}
	if len(w.seen) < 20 || rows == 0 {
		w.t.Errorf("the search looked at %d responses and %d rows", len(w.seen), rows)
	}
}

func TestDEP25_WholePathWithAScriptedService(t *testing.T) {
	t.Run("the whole path", wholePath)

	t.Run("a refused submit", func(t *testing.T) {
		w := newWalk(t)
		w.turnOn()
		w.acquires()
		answers := walkAnswers(walkAccess, walkViewer)
		answers["build"] = mods{"text": "12"}
		rec := w.submit(&w.alice, w.deploy(mods{"answers": answers}))
		if _, msg := adErr(t, rec, 409, apierr.DeploymentRefused); msg != "Not with this build." {
			t.Errorf("message %q", msg)
		}
		if got, want := detailsOf(t, rec)["fields"], (ujobj{"build": refusedBuild}); !reflect.DeepEqual(got, any(want)) {
			t.Errorf("field messages %v, want %v", got, want)
		}
		refused := idOf(w.svc.sent(hourglass.DeploymentSubmitType)[0]["request"].(ujobj))
		w.nothingStored(refused, "refused", nil)
		// With the answer put right it is accepted, as another request.
		if id := w.asks(w.deploy(mods{"answers": walkAnswers(walkAccess, walkViewer)})); id == refused {
			t.Errorf("the id %d of the refused request was used again", id)
		}
		w.row("asked again", false, "")
		w.secretsNowhere(walkAccess, walkViewer)
	})

	t.Run("a receiver that is down", func(t *testing.T) {
		w := newWalk(t)
		w.turnOn()
		w.acquires()
		w.svc.srv.Close()
		rec := w.submit(&w.alice, w.deploy(mods{"answers": walkAnswers(walkAccess, walkViewer)}))
		if _, msg := adErr(t, rec, 409, apierr.AutomationUnavailable); msg != "Automation is unavailable." {
			t.Errorf("message %q", msg)
		}
		calls := w.receiver.Calls()
		if len(calls) != 1 {
			t.Fatalf("%d calls to the receiver, want 1", len(calls))
		}
		w.nothingStored(calls[0].Request.ID, "not_delivered", "unreachable")
		w.secretsNowhere(walkAccess, walkViewer)
	})

	t.Run("a service that ignores the due event", func(t *testing.T) {
		w := newWalk(t)
		w.turnOn()
		w.acquires()
		// It answers submits and does not look at any event.
		w.svc.far.set(func(rw http.ResponseWriter, body []byte) {
			if jsonObj(t, string(body))["type"] != hourglass.DeploymentSubmitType {
				rw.WriteHeader(http.StatusInternalServerError)
				return
			}
			w.svc.answer(rw, body)
		})
		id := w.asks(w.deploy(w.in(time.Hour), mods{"answers": walkAnswers(walkAccess, walkViewer)}))
		runAt := w.want["run_at"]
		w.row("scheduled", false, "change cancel")
		w.later(time.Hour)
		if n := len(w.svc.sent(hourglass.EventDeploymentRequestDue)); n != 1 {
			t.Fatalf("%d due events were sent, want the one it ignores", n)
		}
		maps.Copy(w.want, ujobj{"phase": "due", "updated_at": ts(w.clk.Now())})
		w.row("due", false, "")
		w.later(10 * time.Minute) // nobody starts it
		w.want["overdue"] = true
		w.row("overdue", false, "cancel")

		// From here it goes by what it reads, and by what it kept of the submit.
		found := []ujobj{}
		for _, r := range w.svc.open() {
			if r["phase"] == "due" {
				found = append(found, r)
			}
		}
		if len(found) != 1 || idOf(found[0]) != id || found[0]["action"] != "deploy" || found[0]["due_at"] != runAt ||
			found[0]["setup"].(ujobj)["name"] != "lab-03" || !reflect.DeepEqual(found[0]["answers"].(ujobj)["access_code"], any(ujobj{"secret_given": true})) {
			t.Fatalf("the service finds %v", found)
		}
		if got := w.svc.asked(id)["request"].(ujobj)["answers"]; !reflect.DeepEqual(got, any(jsonObj(t, string(adBytes(walkAnswers(walkAccess, walkViewer)))))) {
			t.Error("the service cannot find the answers of the request it reads about")
		}
		w.reports(id, "in_progress", "Installing.", nil)
		w.row("in progress", false, "")
		w.reports(id, "succeeded", "Installed.", nil)
		w.row("reported deployed", false, "")
		w.later(5 * time.Minute)
		w.poll("lab-03")
		w.want["confirmed"] = true
		w.row("confirmed", true, "undeploy")
		w.secretsNowhere(walkAccess, walkViewer)
	})
}

func wholePath(t *testing.T) {
	w := newWalk(t)
	const freeForAlice = `{"can_acquire_and_deploy":true}`

	// Off: nothing for anyone.
	sees := map[*adSess]string{&w.alice: w.views(&w.alice), &w.bob: w.views(&w.bob)}
	nothing := func(when string, people ...*adSess) {
		t.Helper()
		for _, s := range people {
			now, before := strings.Split(w.views(s), "\n"), strings.Split(sees[s], "\n")
			for i := range now {
				if len(now) != len(before) || now[i] != before[i] {
					t.Errorf("%s: %s now reads\n%.300q\nand read before\n%.300q", when, s.user.Email, now[i], before[min(i, len(before)-1)])
					break
				}
			}
			w.wantAutomation(when, s, "lab-03", "")
			uWantErr(t, w.do("GET", "/api/v1/deployment-form", s, false, ""), 409, apierr.NotConfigured)
			uWantErr(t, w.submit(s, w.deploy()), 409, apierr.NotConfigured)
		}
	}
	nothing("off", &w.alice, &w.bob)
	uWantErr(t, w.svc.call("GET", openRequestsPath, ""), 409, apierr.NotConfigured)

	// The admin saves the form with the revision it read, tries it out, and
	// names a tester. Still off.
	w.wantForm(0, `[]`)
	uWantOK(t, w.send("PUT", adminFormPath, formBody(0, walkFields)), 200)
	w.wantForm(1, walkFields)
	if got := uWantOK(t, w.send("POST", testRequestPath, string(adBytes(mods{"answers": walkAnswers(walkTestAccess, walkTestViewer)}))), 200); got["outcome"] != "accepted" {
		t.Errorf("the test request: %v", got)
	}
	tests := w.svc.sent(hourglass.DeploymentSubmitType)
	if len(tests) != 1 || tests[0]["test"] != true || tests[0]["setup"] != nil || tests[0]["hold"] != nil || tests[0]["request"].(ujobj)["id"] != float64(0) {
		t.Fatalf("the service was sent %v for a test request", tests)
	}
	uWantOK(t, w.send("POST", testersPath, `{"email":"`+w.alice.user.Email+`"}`), 201)
	nothing("a form and a tester, still off", &w.alice, &w.bob)

	// Testing: the tester has the feature, the second developer has nothing.
	w.setMode("testing")
	hasIt := func(when string, s *adSess) {
		t.Helper()
		w.wantAutomation(when, s, "lab-03", freeForAlice)
		if got := uWantOK(t, w.do("GET", "/api/v1/deployment-form", s, false, ""), 200); !reflect.DeepEqual(got, jsonObj(t, formBody(1, walkFields))) {
			t.Errorf("%s: %s reads the form %v", when, s.user.Email, got)
		}
	}
	hasIt("testing", &w.alice)
	nothing("testing", &w.bob)

	// On: everyone has it.
	w.setMode("on")
	hasIt("on", &w.alice)
	hasIt("on", &w.bob)

	// Alice acquires, then asks for a deployment at a set time.
	w.acquires()
	answers := walkAnswers(walkAccess, walkViewer)
	id := w.asks(w.deploy(w.in(time.Hour), mods{"answers": answers}))
	runAt := w.want["run_at"]
	w.row("scheduled", false, "change cancel")
	w.wantHoldFields("scheduled", &w.alice, w.h.ID, true, `{"action":"deploy","phase":"scheduled","run_at":"`+runAt.(string)+`"}`)
	asked := w.svc.asked(id)
	if r := asked["request"].(ujobj); asked["test"] != false || r["action"] != "deploy" || r["run_at"] != runAt ||
		!reflect.DeepEqual(r["answers"], any(jsonObj(t, string(adBytes(answers))))) ||
		asked["user"].(ujobj)["email"] != w.alice.user.Email || asked["setup"].(ujobj)["name"] != "lab-03" || idOf(asked["hold"].(ujobj)) != w.h.ID {
		t.Errorf("the service was asked %v", mods{"request": r["id"], "action": r["action"], "run_at": r["run_at"], "user": asked["user"], "setup": asked["setup"]})
	}
	// What is kept of the answers: a secret only as given.
	kept := maps.Clone(answers)
	kept["access_code"], kept["viewer_code"] = mods{"secret_given": true}, mods{"secret_given": true}
	keptJSON := any(jsonObj(t, string(adBytes(kept))))
	if got := w.read(&w.alice, id)["answers"]; !reflect.DeepEqual(got, keptJSON) {
		t.Errorf("Alice reads the answers %v", got)
	}

	// The clock moves. Not before the time, and on the next pass after it.
	w.later(time.Hour - time.Second)
	if n := len(w.svc.sent(hourglass.EventDeploymentRequestDue)); n != 0 {
		t.Errorf("%d due events a second early", n)
	}
	w.row("a second early", false, "change cancel")
	w.later(deployments.DueEvery)
	maps.Copy(w.want, ujobj{"phase": "due", "updated_at": ts(w.clk.Now())})
	w.row("due", false, "")

	// The service is told by the event, and starts.
	told := w.svc.sent(hourglass.EventDeploymentRequestDue)
	if len(told) != 1 {
		t.Fatalf("%d due events, want 1", len(told))
	}
	due := told[0]["data"].(ujobj)["request"].(ujobj)
	if idOf(due) != id || due["phase"] != "due" || due["due_at"] != runAt || !reflect.DeepEqual(due["answers"], keptJSON) || idOf(told[0]["hold"].(ujobj)) != w.h.ID {
		t.Errorf("the due event %v", told[0])
	}
	w.reports(idOf(due), "in_progress", "Installing the build.", nil)
	w.row("in progress", false, "")
	w.clk.Advance(20 * time.Minute)
	w.reports(id, "succeeded", "Installed.", mods{"resolved": mods{"build": "4712"}})
	w.row("reported deployed, no poll yet", false, "")
	if r := w.read(&w.alice, id); r["phase"] != "succeeded" || !reflect.DeepEqual(r["status"].(ujobj)["resolved"], any(ujobj{"build": "4712"})) {
		t.Errorf("Alice reads %v", r)
	}

	// The provider reports it: confirmed, deployed, and Undeploy is offered.
	w.later(5 * time.Minute)
	w.poll("lab-03")
	w.want["confirmed"] = true
	w.row("a poll agrees", true, "undeploy")

	// Undeploy now, and release when it is gone.
	w.clk.Advance(time.Hour)
	w.poll("lab-03")
	gone := w.asks(w.undeploy(mods{"release_when_deleted": true}))
	w.row("undeploy asked", true, "")
	if r := w.svc.asked(gone)["request"].(ujobj); r["action"] != "undeploy" || r["run_at"] != nil || r["release_when_deleted"] != true {
		t.Errorf("the service was asked %v", r)
	}
	w.reports(gone, "in_progress", "Deleting.", nil)
	w.row("undeploying", true, "")
	w.clk.Advance(5 * time.Minute)
	w.poll() // gone already, but the service has not said so
	w.row("not reported deployed, undeploy still running", false, "")
	w.poll("lab-03")
	w.reports(gone, "succeeded", "Deleted.", nil)
	w.row("reported undeployed, no poll yet", true, "")
	w.later(5 * time.Minute)
	w.poll("lab-03")
	w.row("still reported", true, "undeploy") // still held

	released := func() []ujobj { w.flushEvents(); return w.svc.sent(hourglass.EventHoldReleased) }
	if got := released(); len(got) != 0 {
		t.Fatalf("released while still reported: %v", got)
	}
	w.later(5 * time.Minute)
	w.poll()
	for _, s := range []*adSess{&w.alice, &w.bob} {
		if r := w.setupRow(s, "lab-03"); r["state"] != "free" || r["holder"] != nil || r["deployed"] != false {
			t.Errorf("released: %s reads %v", s.user.Email, r)
		}
		hasIt("released", s)
	}
	if h := w.myHold(&w.alice, w.h.ID); h["released_at"] != ts(w.clk.Now()) {
		t.Errorf("Alice's hold after the release: %v", h)
	}
	w.wantHoldFields("released", &w.alice, w.h.ID, false, "")
	if got := released(); len(got) != 1 || idOf(got[0]["hold"].(ujobj)) != w.h.ID {
		t.Errorf("hold.released: %v", got)
	}
	if open := w.svc.open(); len(open) != 0 {
		t.Errorf("the service still reads %v", open)
	}
	if n := len(w.svc.sent(hourglass.EventDeploymentRequestDue)) + len(w.svc.sent(hourglass.EventDeploymentRequestCancelled)); n != 1 {
		t.Errorf("%d due and cancelled events, want the one due", n)
	}
	w.secretsNowhere(walkAccess, walkViewer, walkTestAccess, walkTestViewer)
}
