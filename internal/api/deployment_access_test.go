// SPDX-License-Identifier: MIT

package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/panset/hourglass/internal/api/apierr"
	"github.com/panset/hourglass/internal/settings"
	"github.com/panset/hourglass/internal/store"
	"github.com/panset/hourglass/pkg/hourglass"
)

// What the API tells each user they may do: the automation fields of
// GET /api/v1/setups and GET /api/v1/me/holds, and every route in off, testing
// and on (docs/design/deployment-requests.md, D1 to D3 and H). The admin's list
// is in deployment_list_test.go.

// ---- helpers ----

// setupRow is a setup in the caller's list, nil when it is not there.
func (e *depEnv) setupRow(s *adSess, name string) ujobj {
	e.t.Helper()
	for _, v := range uWantOK(e.t, e.do("GET", "/api/v1/setups", s, false, ""), 200)["setups"].([]any) {
		if v.(ujobj)["name"] == name {
			return v.(ujobj)
		}
	}
	return nil
}

// myHold is a hold in the caller's list of holds.
func (e *depEnv) myHold(s *adSess, id int64) ujobj {
	e.t.Helper()
	for _, v := range uWantOK(e.t, e.do("GET", "/api/v1/me/holds", s, false, ""), 200)["holds"].([]any) {
		if idOf(v.(ujobj)) == id {
			return v.(ujobj)
		}
	}
	e.t.Fatalf("hold %d is not in the list", id)
	return nil
}

// wantAutomation asserts the whole automation object of a row; "" means absent.
func (e *depEnv) wantAutomation(what string, s *adSess, name, doc string) {
	e.t.Helper()
	row := e.setupRow(s, name)
	got, has := row["automation"]
	switch {
	case row == nil:
		e.t.Errorf("%s: no row for %s", what, name)
	case doc == "" && has:
		e.t.Errorf("%s: %s has automation %v, want none", what, name, got)
	case doc != "" && !reflect.DeepEqual(got, any(jsonObj(e.t, doc))):
		e.t.Errorf("%s: %s has automation %s, want %s", what, name, adBytes(got), doc)
	}
}

// wantHoldFields asserts the two members GET /api/v1/me/holds can add; "" means absent.
func (e *depEnv) wantHoldFields(what string, s *adSess, id int64, available bool, open string) {
	e.t.Helper()
	h := e.myHold(s, id)
	if v, has := h["automation_available"]; has != available || has && v != true {
		e.t.Errorf("%s: automation_available is %v (present %v), want present %v", what, v, has, available)
	}
	v, has := h["open_request"]
	if has != (open != "") || has && !reflect.DeepEqual(v, any(jsonObj(e.t, open))) {
		e.t.Errorf("%s: open_request is %s (present %v), want %q", what, adBytes(v), has, open)
	}
}

// restart is Hourglass started again on the same database: no poll has run.
// The sessions stay valid.
func (e *depEnv) restart(noReceiver bool) {
	e.t.Helper()
	b := newBackend(e.t, backendOpts{start: e.clk.Now(), startEvents: true, dbPath: e.dbPath, noReceiver: noReceiver, runtime: e.deps.Runtime})
	e.adEnv = &adEnv{backend: b, adminS: e.adminS}
}

func (e *depEnv) tester(s *adSess) {
	e.t.Helper()
	if err := e.st.AddDeploymentTester(uBg, s.user.ID, nil, e.clk.Now()); err != nil {
		e.t.Fatal(err)
	}
}

const freeSetup, ownNoRequest = `{"can_acquire_and_deploy":true}`, `{"can_deploy":true,"can_undeploy":false,"form_revision":1,"request":null}`

// ---- DEP-1 ----

func TestDEP1_OffAfterInstallAndEveryRequestRouteAnswersNotConfigured(t *testing.T) {
	ad := newAdEnv(t)
	e := &depEnv{adEnv: ad, alice: ad.dev("alice")}
	e.lab = e.setup("lab-03", true, nil)
	e.h = e.hold(e.lab, e.alice.user.ID)
	e.setup("lab-04", true, nil)
	boss, mia := e.user("boss", store.StatusActive, store.RoleAdmin), e.user("mia", store.StatusActive, store.RoleManager)
	e.tester(&e.alice)
	svc := e.service()
	e.poll()
	if m := e.backend.mode(); m != settings.AutomationOff {
		t.Fatalf("the mode is %s after an install", m)
	}
	off := func(when string, id int64) {
		t.Helper()
		for _, s := range []*adSess{&e.alice, &mia, &boss, &e.adminS} {
			for _, c := range [][3]string{
				{"GET", "/api/v1/deployment-form", ""},
				{"POST", e.submitPath(), e.deploy()},
				{"POST", e.submitPath(), e.undeploy(nil)},
				{"POST", e.submitPath(), e.deploy(mods{"replaces": id})},
				{"POST", e.submitPath(), `{"broken`}, // the setting comes before the body
				{"GET", requestPath(id), ""},
				{"POST", requestPath(id) + "/cancel", ""},
			} {
				if (s == &boss || s == &e.adminS) && strings.HasPrefix(c[1], requestPath(id)) {
					continue // an admin reads any request, also while off
				}
				rec := e.do(c[0], c[1], s, true, c[2])
				if rec.Code != 409 || permErrCode(rec) != apierr.NotConfigured {
					t.Errorf("%s: %s %s as %s: %d %s", when, c[0], c[1], s.user.Name, rec.Code, rec.Body)
				}
			}
			e.wantAutomation(when, s, "lab-03", "")
			e.wantAutomation(when, s, "lab-04", "")
		}
		e.wantHoldFields(when, &e.alice, e.h.ID, false, "")
		uWantErr(t, svc.list(), 409, apierr.NotConfigured)
		uWantErr(t, svc.report(id, `{"phase":"in_progress"}`), 409, apierr.NotConfigured)
		for _, p := range []string{automationPath, automationPath + "/form", automationPath + "/requests"} { // the admin's own always answer
			uWantOK(t, e.get(p), 200)
		}
	}
	newEvents := func() (n int) {
		e.flushEvents()
		for _, ev := range e.hook.Events() {
			if strings.HasPrefix(ev.Type, "deployment_request.") {
				n++
			}
		}
		return n
	}
	off("after an install", 1)
	e.saveForm(neutralFields)
	off("with a form saved", 1)
	e.pass()
	if n := newEvents(); n != 0 || len(e.receiver.Calls()) != 0 || len(e.requests()) != 0 {
		t.Errorf("off and unused: %d events, %d calls, requests %v", n, len(e.receiver.Calls()), e.requests())
	}

	// Turned on, used and turned off again, with every request ended: off again,
	// and an admin's reason does not show either.
	e.mode(settings.AutomationOn)
	id := e.submitted(e.deploy(e.in(time.Hour)))
	uWantOK(t, e.cancel(&e.adminS, id, `{"reason":"The lab moves today."}`), 200)
	n, calls := newEvents(), len(e.receiver.Calls())
	e.mode(settings.AutomationOff)
	off("used before", id)
	if got := newEvents(); got != n || len(e.receiver.Calls()) != calls {
		t.Errorf("off: %d events after %d", got, n)
	}
}

func TestDEP1_ManagersAndTheLocalAdminAreOfferedNothing(t *testing.T) {
	e := newDepEnv(t)
	e.setup("lab-04", true, nil)
	mia := e.user("mia", store.StatusActive, store.RoleManager)
	both := e.user("both", store.StatusActive, store.RoleManager, store.RoleDeveloper)
	boss := e.user("boss", store.StatusActive, store.RoleAdmin)
	e.submitted(e.deploy())
	for _, m := range []settings.AutomationMode{settings.AutomationTesting, settings.AutomationOn} {
		e.mode(m)
		if m == settings.AutomationTesting { // also when they are among the testers
			for _, s := range []*adSess{&mia, &e.adminS, &both, &boss} {
				e.tester(s)
			}
		}
		for _, s := range []*adSess{&mia, &e.adminS} {
			e.wantAutomation(string(m), s, "lab-03", "")
			e.wantAutomation(string(m), s, "lab-04", "")
		}
		for _, s := range []*adSess{&both, &boss} { // they can acquire; someone else's hold shows them nothing
			e.wantAutomation(string(m), s, "lab-03", "")
			e.wantAutomation(string(m), s, "lab-04", freeSetup)
		}
	}
}

func TestDEP1_FreeSetupIsOfferedOnlyWhenItCouldBeDeployed(t *testing.T) {
	e := newDepEnv(t)
	bob, boss := e.dev("bob"), e.user("boss", store.StatusActive, store.RoleAdmin)
	free := e.setup("lab-04", true, nil)
	e.setup("lab-05", false, nil)
	e.wantAutomation("free", &bob, "lab-04", freeSetup)
	e.wantAutomation("someone else's", &bob, "lab-03", "")
	e.wantAutomation("disabled", &boss, "lab-05", "")
	e.poll("lab-04")
	e.wantAutomation("reported deployed", &bob, "lab-04", "")
	e.poll()

	// The last holder's request succeeded: what the setup is, is not known until
	// a later poll, for a new holder as for the last one.
	h := e.hold(free, e.alice.user.ID)
	id := idOf(uWantOK(t, e.do("POST", fmt.Sprintf("/api/v1/setups/%d/deployment-requests", free), &e.alice, true, e.deploy(mods{"hold_id": h.ID})), 201))
	uWantOK(t, e.service().report(id, `{"phase":"succeeded"}`), 200)
	if err := e.st.ReleaseHold(uBg, h.ID, &e.alice.user.ID, "", e.clk.Now()); err != nil {
		t.Fatal(err)
	}
	e.wantAutomation("after a success", &bob, "lab-04", "")
	e.clk.Advance(5 * time.Minute)
	e.poll()
	e.wantAutomation("after the next poll", &bob, "lab-04", freeSetup)

	e.restart(false)
	e.wantAutomation("before the first poll", &bob, "lab-04", "")
	e.wantAutomation("before the first poll", &e.alice, "lab-03", `{"can_deploy":false,"can_undeploy":false,"form_revision":1,"request":null}`)
	e.prov.SetError(fmt.Errorf("down"))
	_ = e.col.RunOnce(uBg)
	e.wantAutomation("after a failed poll", &bob, "lab-04", "")
	e.prov.SetError(nil)
	e.poll()
	e.wantAutomation("after the first poll", &bob, "lab-04", freeSetup)
	e.wantAutomation("after the first poll", &e.alice, "lab-03", ownNoRequest)
}

func TestDEP1_OpenRequestsRunToAnEndAfterTheModeMovesBack(t *testing.T) {
	for _, back := range []settings.AutomationMode{settings.AutomationTesting, settings.AutomationOff} {
		t.Run(string(back), func(t *testing.T) {
			e := newDepEnv(t)
			svc := e.service()
			run := e.in(time.Hour)
			id := e.submitted(e.deploy(run))
			made := store.FormatTime(e.clk.Now())
			e.mode(back)

			scheduled := fmt.Sprintf(`{"can_deploy":false,"can_undeploy":false,"request":{"id":%d,"action":"deploy","phase":"scheduled","overdue":false,`+
				`"run_at":%q,"release_when_deleted":false,"message":null,"updated_at":%q,"can_change":false,"can_cancel":true}}`, id, run["run_at"], made)
			e.wantAutomation("scheduled", &e.alice, "lab-03", scheduled)
			e.wantHoldFields("scheduled", &e.alice, e.h.ID, false, fmt.Sprintf(`{"action":"deploy","phase":"scheduled","run_at":%q}`, run["run_at"]))
			e.read(&e.alice, id)
			e.read(&e.adminS, id)
			uWantErr(t, e.submit(&e.alice, e.change(id, 2*time.Hour)), 409, apierr.NotConfigured) // no change
			uWantErr(t, e.submit(&e.alice, e.deploy()), 409, apierr.NotConfigured)                // no new one
			if len(svc.open()) != 1 {
				t.Fatal("the service does not find it")
			}

			e.clk.Advance(time.Hour)
			e.pass()
			e.flushEvents()
			if ev := e.hook.EventsOfType(hourglass.EventDeploymentRequestDue); len(ev) != 1 {
				t.Errorf("%d due events", len(ev))
			}
			uWantOK(t, svc.report(id, `{"phase":"in_progress","message":"Installing."}`), 200)
			if r := e.setupRow(&e.alice, "lab-03")["automation"].(ujobj)["request"].(ujobj); r["phase"] != "in_progress" || r["message"] != "Installing." || r["can_cancel"] != false {
				t.Errorf("in progress: %v", r)
			}
			uWantOK(t, svc.report(id, `{"phase":"succeeded"}`), 200)
			// Ended: nothing is left of it, for anyone but the admins.
			e.wantAutomation("ended", &e.alice, "lab-03", "")
			e.wantHoldFields("ended", &e.alice, e.h.ID, false, "")
			uWantErr(t, e.do("GET", requestPath(id), &e.alice, false, ""), 409, apierr.NotConfigured)
			e.read(&e.adminS, id)

			// The holder can cancel one, and the service is told.
			e.clk.Advance(5 * time.Minute)
			e.poll()
			e.mode(settings.AutomationOn)
			id = e.submitted(e.deploy(e.in(time.Hour)))
			e.mode(back)
			uWantOK(t, e.cancel(&e.alice, id, ""), 200)
			wantList(t, "cancelled events", e.told(), fmt.Sprintf("%d holder", id))
			e.wantAutomation("cancelled", &e.alice, "lab-03", "")
		})
	}
}

func TestDEP1_ReceiverRemovedMakesTheFeatureUnavailable(t *testing.T) {
	e := newDepEnv(t)
	e.setup("lab-04", true, nil)
	id := e.submitted(e.deploy(e.in(time.Hour)))
	at := e.stored(id).RunAt
	e.restart(true)
	e.poll()
	if m := e.backend.mode(); m != settings.AutomationOn {
		t.Fatalf("the setting moved to %s", m)
	}
	e.wantAutomation("free", &e.alice, "lab-04", "")
	r := e.setupRow(&e.alice, "lab-03")["automation"].(ujobj)
	if q := r["request"].(ujobj); r["can_deploy"] != false || r["form_revision"] != nil || q["can_change"] != false || q["can_cancel"] != true {
		t.Errorf("the open request reads %v", r)
	}
	e.wantHoldFields("open", &e.alice, e.h.ID, false, fmt.Sprintf(`{"action":"deploy","phase":"scheduled","run_at":%q}`, store.FormatTime(*at)))
	uWantErr(t, e.do("GET", "/api/v1/deployment-form", &e.alice, false, ""), 409, apierr.NotConfigured)
	uWantErr(t, e.submit(&e.alice, e.change(id, 2*time.Hour)), 409, apierr.NotConfigured)
	e.read(&e.alice, id)
	uWantOK(t, e.cancel(&e.alice, id, ""), 200)
	e.wantAutomation("cancelled", &e.alice, "lab-03", "")
	uWantErr(t, e.submit(&e.alice, e.deploy()), 409, apierr.NotConfigured)
	uWantErr(t, e.do("GET", requestPath(id), &e.alice, false, ""), 409, apierr.NotConfigured)

	e.restart(false) // the receiver is back
	e.poll()
	e.wantAutomation("back", &e.alice, "lab-04", freeSetup)
	e.submitted(e.deploy())
}

// ---- DEP-27 ----

func TestDEP27_NonTesterGetsExactlyWhatOffGives(t *testing.T) {
	e := newDepEnv(t)
	svc := e.service()
	bob, carol := e.dev("bob"), e.dev("carol")
	mia, boss := e.user("mia", store.StatusActive, store.RoleManager), e.user("boss", store.StatusActive, store.RoleAdmin)
	none := e.user("none", store.StatusPending)
	e.setup("lab-04", true, nil)
	// Alice has an open request and, on lab-05, one that failed; Bob has one an
	// admin cancelled and one that succeeded and was confirmed.
	at := func(name string, s *adSess, m mods) (store.Hold, int64) {
		id := e.setup(name, true, nil)
		h := e.hold(id, s.user.ID)
		m["hold_id"] = h.ID
		return h, idOf(uWantOK(t, e.do("POST", fmt.Sprintf("/api/v1/setups/%d/deployment-requests", id), s, true, e.deploy(m)), 201))
	}
	open := e.submitted(e.deploy(e.in(time.Hour)))
	_, failed := at("lab-05", &e.alice, mods{})
	uWantOK(t, svc.report(failed, `{"phase":"failed","message":"No disk."}`), 200)
	_, ended := at("lab-06", &bob, e.in(time.Hour))
	uWantOK(t, e.cancel(&e.adminS, ended, `{"reason":"The lab moves today."}`), 200)
	bobs, done := at("lab-07", &bob, mods{})
	uWantOK(t, svc.report(done, `{"phase":"succeeded"}`), 200)
	e.clk.Advance(5 * time.Minute)
	e.poll("lab-07")
	if e.stored(done).ConfirmedAt == nil {
		t.Fatal("the success is not confirmed")
	}
	e.tester(&carol)

	// answers is every read, and every refused write, of each person.
	people := []*adSess{&e.alice, &bob, &mia, &boss, &e.adminS, &none}
	answers := func() map[string]string {
		e.flushEvents() // the collector page shows the deliveries
		out := map[string]string{}
		for _, s := range people { // people have no username: the key is the name
			note := func(method, path, body string) {
				rec := e.do(method, path, s, true, body)
				h := rec.Header().Clone()
				out[s.user.Name+" "+method+" "+path+" "+body] = fmt.Sprint(rec.Code, h, rec.Body)
			}
			for _, r := range Routes() {
				if r.Method != "GET" || r.Access == AccessService || r.Access == AccessPublic || strings.HasPrefix(r.Pattern, automationPath) {
					continue // the admins' page shows the setting
				}
				if strings.Contains(r.Pattern, "/deployment-requests/") {
					for _, id := range []int64{open, failed, ended, done, 999} {
						note("GET", requestPath(id), "")
					}
					note("GET", "/api/v1/deployment-requests/x", "")
					continue
				}
				note("GET", strings.ReplaceAll(r.Pattern, "{id}", fmt.Sprint(bobs.ID)), "")
			}
			note("GET", "/api/v1/me/holds?state=active", "")
			for _, body := range []string{e.deploy(), e.undeploy(nil), e.deploy(mods{"hold_id": bobs.ID}), e.change(open, 2*time.Hour), `{"broken`, `{}`} {
				note("POST", e.submitPath(), body)
				note("POST", fmt.Sprintf("/api/v1/setups/%d/deployment-requests", bobs.SetupID), body)
				note("POST", "/api/v1/setups/999/deployment-requests", body)
			}
			if s != &e.adminS && s != &boss { // an admin's cancel would end it
				for _, id := range []int64{failed, ended, done, 999} {
					note("POST", requestPath(id)+"/cancel", "")
				}
			}
		}
		return out
	}
	e.mode(settings.AutomationOff)
	want := answers()
	e.mode(settings.AutomationTesting)
	got := answers()
	if len(want) < 6*35 {
		t.Fatalf("only %d answers compared", len(want))
	}
	for k, w := range want {
		if got[k] != w {
			t.Errorf("%s\n in testing: %s\n while off:  %s", k, got[k], w)
		}
	}
	// The comparison sees a difference where there is one.
	e.wantAutomation("the tester", &carol, "lab-04", freeSetup)
	uWantOK(t, e.do("GET", "/api/v1/deployment-form", &carol, false, ""), 200)
	e.mode(settings.AutomationOn)
	if on := answers(); on["User bob GET /api/v1/setups "] == want["User bob GET /api/v1/setups "] || on["User bob GET /api/v1/me/holds "] == want["User bob GET /api/v1/me/holds "] {
		t.Error("turning it on changes nothing for Bob")
	}
}

func TestDEP27_TestingToOnNeedsNothingElse(t *testing.T) {
	e := newDepEnv(t)
	svc := e.service()
	bob := e.dev("bob")
	h := e.hold(e.setup("lab-04", true, nil), bob.user.ID)
	bobPath := fmt.Sprintf("/api/v1/setups/%d/deployment-requests", h.SetupID)
	e.setMode("off")
	uWantOK(t, e.send("POST", testersPath, `{"email":"`+e.alice.user.Email+`"}`), 201)
	e.setMode("testing")
	id := e.submitted(e.deploy(e.in(time.Hour))) // the tester, for real
	e.wantAutomation("testing", &bob, "lab-04", "")
	uWantErr(t, e.do("POST", bobPath, &bob, true, e.deploy(mods{"hold_id": h.ID})), 409, apierr.NotConfigured)

	e.setMode("on") // the one action
	e.wantAutomation("on", &bob, "lab-04", ownNoRequest)
	e.wantHoldFields("on", &bob, h.ID, true, "")
	uWantOK(t, e.do("POST", bobPath, &bob, true, e.deploy(mods{"hold_id": h.ID})), 201)
	// The request made while testing goes on as any other.
	if r := e.setupRow(&e.alice, "lab-03")["automation"].(ujobj)["request"].(ujobj); r["can_change"] != true || r["can_cancel"] != true {
		t.Errorf("the tester's request: %v", r)
	}
	e.clk.Advance(time.Hour)
	e.pass()
	if open := svc.open()[id]; open["phase"] != "due" {
		t.Errorf("the service reads %v", open)
	}
	uWantOK(t, svc.report(id, `{"phase":"succeeded"}`), 200)
}

// ---- DEP-7 ----

// The same hold, from acquire to release, with the feature off and on: the same
// events, and the same answers apart from what the feature adds to the caller's
// own row and holds.
func TestDEP7_HoldWithoutARequestIsUnchanged(t *testing.T) {
	type life struct {
		answers []string
		events  []hourglass.Event
		added   int
	}
	run := func(mode settings.AutomationMode) (out life) {
		ad := newAdEnv(t)
		e := &depEnv{adEnv: ad, alice: ad.dev("alice")}
		bob, dan := e.dev("bob"), e.dev("dan")
		e.lab = e.setup("lab-03", true, map[string]string{"tier": "gold"})
		e.saveForm(neutralFields)
		e.mode(mode)
		e.poll()
		// strip takes away what may be added, and nothing else.
		strip := func(v any, own string) {
			m, _ := v.(ujobj)
			for _, x := range append(anys(m["setups"]), anys(m["holds"])...) {
				row := x.(ujobj)
				a, has := row["automation"]
				if holder, _ := row["holder"].(ujobj); has && holder != nil && holder["is_you"] != true {
					t.Errorf("%s: %s sees automation on someone else's hold: %v", mode, own, a)
				}
				_, avail := row["automation_available"]
				if avail && row["active"] != true {
					t.Errorf("%s: automation_available on a released hold", mode)
				}
				if has || avail {
					out.added++
				}
				delete(row, "automation")
				delete(row, "automation_available")
			}
		}
		note := func(rec *httptest.ResponseRecorder, who string, may bool) {
			var v any
			if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil && rec.Body.Len() > 0 {
				t.Fatalf("%d %s", rec.Code, rec.Body)
			}
			if may {
				strip(v, who)
			}
			// The local admin is created at the wall clock's time, not the test's.
			body := strings.ReplaceAll(string(adBytes(v)), store.FormatTime(e.admin.CreatedAt), "<start>")
			out.answers = append(out.answers, fmt.Sprintf("%s %d %s", who, rec.Code, body))
		}
		look := func() {
			for _, s := range []*adSess{&e.alice, &bob, &dan, &e.adminS} {
				for _, p := range []string{"/api/v1/setups", "/api/v1/me/holds", "/api/v1/me", "/api/v1/me/usage", "/api/v1/me/ledger", "/api/v1/pressure"} {
					note(e.do("GET", p, s, false, ""), s.user.Name, p == "/api/v1/setups" || p == "/api/v1/me/holds")
				}
			}
			for _, p := range []string{"/api/v1/admin/audit", "/api/v1/admin/settings", "/api/v1/admin/users"} {
				note(e.get(p), "admin", false)
			}
		}
		act := func(s *adSess, path, body string) ujobj { // an answer to an action gets no new field
			t.Helper()
			e.flushEvents() // hold.acquiring is not queued, so it could overtake an event that is
			rec := e.do("POST", path, s, true, body)
			if rec.Code >= 300 {
				t.Fatalf("%s: %d %s", path, rec.Code, rec.Body)
			}
			note(rec, s.user.Name, false)
			return e.setupRow(&e.alice, "lab-03")
		}
		step := func(names ...string) { e.clk.Advance(5 * time.Minute); e.poll(names...); look() }
		look()
		holdID := func(row ujobj) int64 { return int64(row["holder"].(ujobj)["hold_id"].(float64)) }
		h := holdID(act(&e.alice, fmt.Sprintf("/api/v1/setups/%d/acquire", e.lab), ""))
		look()
		step()
		step("lab-03") // deployed by hand
		offer := act(&e.alice, fmt.Sprintf("/api/v1/holds/%d/transfer", h), `{"action":"offer","email":"`+bob.user.Email+`"}`)
		look()
		h = holdID(act(&bob, fmt.Sprintf("/api/v1/holds/%d/transfer", h), fmt.Sprintf(`{"action":"accept","offer_version":%v}`, offer["holder"].(ujobj)["offer_version"])))
		look()
		act(&bob, fmt.Sprintf("/api/v1/holds/%d/release", h), "") // waits for the teardown
		look()
		step("lab-03")
		step() // released
		h = holdID(act(&dan, fmt.Sprintf("/api/v1/setups/%d/acquire", e.lab), ""))
		look()
		act(&e.adminS, fmt.Sprintf("/api/v1/holds/%d/release", h), `{"force":true,"reason":"The lab moves today."}`)
		look()
		e.flushEvents()
		out.events = e.hook.Events()
		return out
	}
	off, on := run(settings.AutomationOff), run(settings.AutomationOn)
	if off.added != 0 || on.added == 0 {
		t.Errorf("fields added: %d while off, %d while on", off.added, on.added)
	}
	if len(off.answers) != len(on.answers) || len(off.answers) < 200 {
		t.Fatalf("%d answers while off, %d while on", len(off.answers), len(on.answers))
	}
	for i := range off.answers {
		if off.answers[i] != on.answers[i] {
			t.Errorf("answer %d\n while off: %s\n while on:  %s", i, off.answers[i], on.answers[i])
		}
	}
	if len(off.events) < 5 || !bytes.Equal(adBytes(off.events), adBytes(on.events)) {
		t.Errorf("events while off: %s\nwhile on: %s", adBytes(off.events), adBytes(on.events))
	}
}

func anys(v any) []any { a, _ := v.([]any); return a }

func TestDEP7_MyHoldsSayWhenTheFeatureIsAvailable(t *testing.T) {
	e := newDepEnv(t)
	bob := e.dev("bob")
	old := e.hold(e.setup("lab-04", true, nil), e.alice.user.ID)
	if err := e.st.ReleaseHold(uBg, old.ID, &e.alice.user.ID, "", e.clk.Now()); err != nil {
		t.Fatal(err)
	}
	bobs := e.hold(e.setup("lab-05", true, nil), bob.user.ID)
	e.tester(&e.alice)
	for _, c := range []struct {
		mode       settings.AutomationMode
		alice, bob bool
	}{{settings.AutomationOff, false, false}, {settings.AutomationTesting, true, false}, {settings.AutomationOn, true, true}} {
		e.mode(c.mode)
		e.wantHoldFields(string(c.mode)+", tester", &e.alice, e.h.ID, c.alice, "")
		e.wantHoldFields(string(c.mode)+", released", &e.alice, old.ID, false, "")
		e.wantHoldFields(string(c.mode)+", not a tester", &bob, bobs.ID, c.bob, "")
	}
	// The open request, in each open phase, and nothing of an ended one.
	svc := e.service()
	run := e.in(time.Hour)
	id := e.submitted(e.deploy(run))
	want := func(phase string) string {
		return fmt.Sprintf(`{"action":"deploy","phase":%q,"run_at":%q}`, phase, run["run_at"])
	}
	e.wantHoldFields("scheduled", &e.alice, e.h.ID, true, want("scheduled"))
	e.clk.Advance(time.Hour)
	e.pass()
	e.wantHoldFields("due", &e.alice, e.h.ID, true, want("due"))
	uWantOK(t, svc.report(id, `{"phase":"in_progress"}`), 200)
	e.wantHoldFields("in progress", &e.alice, e.h.ID, true, want("in_progress"))
	uWantOK(t, svc.report(id, `{"phase":"failed"}`), 200)
	e.wantHoldFields("failed", &e.alice, e.h.ID, true, "")
	e.poll("lab-03")
	id = e.submitted(e.undeploy(nil))
	e.wantHoldFields("an undeploy for now", &e.alice, e.h.ID, true, `{"action":"undeploy","phase":"due","run_at":null}`)
	// A pending release keeps the badge's field; the ended hold loses it.
	uWantOK(t, svc.report(id, `{"phase":"in_progress"}`), 200)
	if code := e.release(); code != 202 {
		t.Fatalf("release: %d", code)
	}
	e.wantHoldFields("pending release", &e.alice, e.h.ID, true, `{"action":"undeploy","phase":"in_progress","run_at":null}`)
	e.clk.Advance(5 * time.Minute)
	e.poll()
	e.wantHoldFields("ended", &e.alice, e.h.ID, false, "")
}

// ---- DEP-14: the row ----

// rowPlay plays steps on Alice's lab-03 and knows what the row must then say.
type rowPlay struct {
	*depEnv
	svc     serviceSide
	id      int64
	runAt   any
	touched string // when the request last changed
	message any
}

func (p *rowPlay) step(s string) {
	p.t.Helper()
	at := ""
	touch := func() { at = store.FormatTime(p.clk.Now()) }
	submit := func(body string) {
		p.id = p.submitted(body)
		p.runAt, p.message = nil, nil
		if r := p.stored(p.id).RunAt; r != nil {
			p.runAt = store.FormatTime(*r)
		}
		touch()
	}
	report := func(phase string) {
		uWantOK(p.t, p.svc.report(p.id, fmt.Sprintf(`{"phase":%q,"message":"About %s."}`, phase, phase)), 200)
		p.message = "About " + phase + "."
		touch()
	}
	switch s {
	case "deploy":
		submit(p.deploy())
	case "deploy later":
		submit(p.deploy(p.in(time.Hour)))
	case "undeploy":
		submit(p.undeploy(nil))
	case "undeploy, then release":
		submit(p.undeploy(mods{"release_when_deleted": true}))
	case "undeploy later":
		submit(p.undeploy(p.in(time.Hour)))
	case "undeploy later, then release":
		body := p.in(time.Hour)
		body["release_when_deleted"] = true
		submit(p.undeploy(body))
	case "its time comes":
		p.clk.Advance(time.Hour)
		p.pass()
		touch()
	case "10 minutes":
		p.clk.Advance(10 * time.Minute)
	case "in_progress", "succeeded", "failed":
		report(s)
	case "holder cancels":
		uWantOK(p.t, p.cancel(&p.alice, p.id, ""), 200)
		touch()
	case "admin cancels":
		uWantOK(p.t, p.cancel(&p.adminS, p.id, `{"reason":"The lab moves today."}`), 200)
		touch()
	case "poll sees it":
		p.clk.Advance(5 * time.Minute)
		p.poll("lab-03")
	case "poll does not see it":
		p.clk.Advance(5 * time.Minute)
		p.poll()
	case "release":
		open := p.id != 0 && p.stored(p.id).Open()
		if code := p.release(); code != 202 {
			p.t.Fatalf("release: %d", code)
		}
		if open && p.phase(p.id) == "cancelled" {
			touch()
		}
	default:
		p.t.Fatalf("no step %q", s)
	}
	if at != "" {
		p.touched = at
	}
}

// Each case of the table R1 to R8 of section H, for a deploy and an undeploy,
// with the setup reported and not, on an active hold and on one pending
// release: the response has exactly the fields the row and its buttons are
// built from, and what it offers is what the routes accept.
func TestDEP14_SetupsCarryWhatEachRowNeeds(t *testing.T) {
	type want struct {
		phase     string // "" for no request
		may       string // of "deploy", "undeploy", "change", "cancel"
		overdue   bool
		end       string
		confirmed bool
	}
	deployable, undeployable := want{may: "deploy"}, want{may: "undeploy"}
	cases := []struct {
		row   string
		steps string // separated by "; "
		want  want
		reported,
		pending bool
	}{
		{"R1", "", deployable, false, false},
		{"R1", "poll sees it", undeployable, true, false},
		{"R1", "poll sees it; release", want{}, true, true},
		{"R1", "deploy later; holder cancels", want{phase: "cancelled", may: "deploy", end: "holder"}, false, false},
		{"R1", "poll sees it; undeploy later; holder cancels", want{phase: "cancelled", may: "undeploy", end: "holder"}, true, false},
		{"R1", "deploy later; poll sees it; release", want{phase: "cancelled", end: "hold_releasing"}, true, true},
		{"R1", "poll sees it; undeploy; release", want{phase: "cancelled", end: "hold_releasing"}, true, true},

		{"R2", "deploy later; admin cancels", want{phase: "cancelled", may: "deploy", end: "admin"}, false, false},
		{"R2", "deploy; in_progress; admin cancels; poll sees it", want{phase: "cancelled", may: "undeploy", end: "admin"}, true, false},
		{"R2", "deploy later; admin cancels; poll sees it; release", want{phase: "cancelled", end: "admin"}, true, true},
		{"R2", "poll sees it; undeploy; admin cancels", want{phase: "cancelled", may: "undeploy", end: "admin"}, true, false},
		{"R2", "poll sees it; undeploy; admin cancels; poll does not see it", want{phase: "cancelled", may: "deploy", end: "admin"}, false, false},
		{"R2", "poll sees it; undeploy; admin cancels; release", want{phase: "cancelled", end: "admin"}, true, true},

		{"R3", "deploy later", want{phase: "scheduled", may: "change cancel"}, false, false},
		// Deployed by hand meanwhile: a change would be refused, so it is not offered.
		{"R3", "deploy later; poll sees it", want{phase: "scheduled", may: "cancel"}, true, false},
		{"R3", "poll sees it; undeploy later", want{phase: "scheduled", may: "change cancel"}, true, false},
		{"R3", "poll sees it; undeploy later, then release", want{phase: "scheduled", may: "change cancel"}, true, false},
		{"R3", "poll sees it; undeploy later; poll does not see it", want{phase: "scheduled", may: "cancel"}, false, false},

		{"R4", "deploy", want{phase: "due"}, false, false},
		{"R4", "deploy later; its time comes", want{phase: "due"}, false, false},
		{"R4", "deploy; poll sees it", want{phase: "due"}, true, false},
		{"R4", "poll sees it; undeploy", want{phase: "due"}, true, false},
		{"R4", "poll sees it; undeploy; poll does not see it", want{phase: "due"}, false, false},
		{"R4", "deploy; 10 minutes", want{phase: "due", overdue: true, may: "cancel"}, false, false},
		{"R4", "deploy later; its time comes; 10 minutes", want{phase: "due", overdue: true, may: "cancel"}, false, false},
		{"R4", "poll sees it; undeploy later, then release; its time comes; 10 minutes", want{phase: "due", overdue: true, may: "cancel"}, true, false},

		{"R5", "deploy; in_progress", want{phase: "in_progress"}, false, false},
		{"R5", "deploy; in_progress; 10 minutes; poll sees it", want{phase: "in_progress"}, true, false},
		{"R5", "deploy; in_progress; poll sees it; release", want{phase: "in_progress"}, true, true},
		{"R5", "poll sees it; undeploy; in_progress", want{phase: "in_progress"}, true, false},
		{"R5", "poll sees it; undeploy; in_progress; poll does not see it", want{phase: "in_progress"}, false, false},
		{"R5", "poll sees it; undeploy; in_progress; release", want{phase: "in_progress"}, true, true},

		{"R6", "deploy; failed", want{phase: "failed", may: "deploy"}, false, false},
		{"R6", "deploy; failed; poll sees it", want{phase: "failed", may: "undeploy"}, true, false},
		{"R6", "deploy; failed; poll sees it; release", want{phase: "failed"}, true, true},
		{"R6", "poll sees it; undeploy; failed", want{phase: "failed", may: "undeploy"}, true, false},
		{"R6", "poll sees it; undeploy, then release; failed; poll does not see it", want{phase: "failed", may: "deploy"}, false, false},
		{"R6", "poll sees it; undeploy; failed; release", want{phase: "failed"}, true, true},

		// No poll since the report: neither Deploy nor Undeploy.
		{"R7", "deploy; succeeded", want{phase: "succeeded"}, false, false},
		{"R7", "poll sees it; undeploy; succeeded", want{phase: "succeeded"}, true, false},
		{"R7", "deploy; in_progress; poll sees it; release; succeeded", want{phase: "succeeded"}, true, true},
		{"R7", "poll sees it; undeploy; in_progress; release; succeeded", want{phase: "succeeded"}, true, true},
		// A poll that disagrees.
		{"R7", "deploy; succeeded; poll does not see it", want{phase: "succeeded", may: "deploy"}, false, false},
		{"R7", "poll sees it; undeploy, then release; succeeded; poll sees it", want{phase: "succeeded", may: "undeploy"}, true, false},
		{"R7", "poll sees it; undeploy; in_progress; release; succeeded; poll sees it", want{phase: "succeeded"}, true, true},

		{"R8", "deploy; succeeded; poll sees it", want{phase: "succeeded", may: "undeploy", confirmed: true}, true, false},
		{"R8", "deploy; succeeded; poll sees it; poll does not see it", want{phase: "succeeded", may: "deploy", confirmed: true}, false, false},
		{"R8", "deploy; succeeded; poll sees it; release", want{phase: "succeeded", confirmed: true}, true, true},
		{"R8", "poll sees it; undeploy; succeeded; poll does not see it", want{phase: "succeeded", may: "deploy", confirmed: true}, false, false},
		{"R8", "poll sees it; undeploy; succeeded; poll does not see it; poll sees it", want{phase: "succeeded", may: "undeploy", confirmed: true}, true, false},
		{"R8", "poll sees it; undeploy; succeeded; poll does not see it; poll sees it; release", want{phase: "succeeded", confirmed: true}, true, true},
	}
	seen := map[string]bool{}
	for _, c := range cases {
		seen[c.row] = true
		t.Run(c.row+" "+c.steps, func(t *testing.T) {
			e := newDepEnv(t)
			p := &rowPlay{depEnv: e, svc: e.service()}
			for _, s := range strings.Split(c.steps, "; ") {
				if s != "" {
					p.step(s)
				}
			}
			may := strings.Fields(c.want.may)
			can := func(what string) bool { return slices.Contains(may, what) }
			var request any
			if c.want.phase != "" {
				q := ujobj{"id": float64(p.id), "action": "deploy", "phase": c.want.phase, "overdue": c.want.overdue, "run_at": p.runAt,
					"release_when_deleted": strings.Contains(c.steps, "then release"), "message": p.message, "updated_at": p.touched,
					"can_change": can("change"), "can_cancel": can("cancel")}
				if strings.Contains(c.steps, "undeploy") {
					q["action"] = "undeploy"
				}
				if c.want.end != "" {
					q["end_reason"] = c.want.end
				}
				if c.want.confirmed {
					q["confirmed"] = true
				}
				request = q
			}
			row := e.setupRow(&e.alice, "lab-03")
			want := ujobj{"can_deploy": can("deploy"), "can_undeploy": can("undeploy"), "form_revision": float64(1), "request": request}
			if !reflect.DeepEqual(row["automation"], any(want)) {
				t.Errorf("automation\n got %s\nwant %s", adBytes(row["automation"]), adBytes(want))
			}
			// The badge and "Releasing" come from fields v1.9.0 has.
			holder, held := row["holder"].(ujobj)
			if !held || row["deployed"] != c.reported || (holder["release_requested_at"] != nil) != c.pending {
				t.Errorf("deployed %v, holder %v", row["deployed"], row["holder"])
			}
			if t.Failed() {
				return
			}

			// The routes agree: first what is not offered, then what is.
			tryAll := func(offered bool) {
				t.Helper()
				try := func(what string, ok int, send func() *httptest.ResponseRecorder) {
					t.Helper()
					if can(what) != offered || t.Failed() {
						return
					}
					rec := send()
					if offered && rec.Code != ok || !offered && rec.Code != 409 {
						t.Errorf("%s, offered %v: %d %s", what, offered, rec.Code, rec.Body)
					}
				}
				try("deploy", 201, func() *httptest.ResponseRecorder { return e.submit(&e.alice, e.deploy()) })
				try("undeploy", 201, func() *httptest.ResponseRecorder { return e.submit(&e.alice, e.undeploy(nil)) })
				if p.id == 0 {
					return
				}
				try("change", 201, func() *httptest.ResponseRecorder {
					m := e.in(2 * time.Hour)
					m["replaces"] = p.id
					body := e.deploy(m)
					if e.stored(p.id).Action == "undeploy" {
						body = e.undeploy(m)
					}
					rec := e.submit(&e.alice, body)
					if rec.Code == 201 {
						p.id = e.lastRequestID()
					}
					return rec
				})
				try("cancel", 200, func() *httptest.ResponseRecorder { return e.cancel(&e.alice, p.id, "") })
			}
			tryAll(false)
			tryAll(true)
		})
	}
	if len(seen) != 8 {
		t.Errorf("rows covered: %v", slices.Sorted(maps.Keys(seen)))
	}
}

func TestDEP14_SetupsSayWhyARequestEndedAndWhetherItIsConfirmed(t *testing.T) {
	const note = "The lab moves today."
	e := newDepEnv(t)
	p := &rowPlay{depEnv: e, svc: e.service()}
	bob := e.dev("bob")
	want := func(when string, end, confirmed any) {
		t.Helper()
		body := e.do("GET", "/api/v1/setups", &e.alice, false, "").Body.String()
		own, _ := e.setupRow(&e.alice, "lab-03")["automation"].(ujobj)
		r, ok := own["request"].(ujobj)
		if !ok {
			t.Fatalf("%s: the row has no request: %v", when, own)
		}
		if v, has := r["end_reason"]; v != end || has != (end != nil) {
			t.Errorf("%s: end_reason %v (present %v), want %v", when, v, has, end)
		}
		if v, has := r["confirmed"]; v != confirmed || has != (confirmed != nil) {
			t.Errorf("%s: confirmed %v (present %v), want %v", when, v, has, confirmed)
		}
		if strings.Contains(body, note) || strings.Contains(body, "end_note") {
			t.Errorf("%s: the list has the admin's reason: %s", when, body)
		}
		for _, s := range []*adSess{&bob, &e.adminS} { // nobody else sees any of it
			e.wantAutomation(when, s, "lab-03", "")
		}
	}
	for _, c := range []struct {
		step           string
		end, confirmed any
	}{
		{"deploy later", nil, nil}, {"holder cancels", "holder", nil},
		{"deploy later", nil, nil}, {"admin cancels", "admin", nil}, // the reason is read from the request itself
		{"deploy", nil, nil}, {"in_progress", nil, nil}, {"failed", nil, nil}, {"poll does not see it", nil, nil},
		{"deploy", nil, nil}, {"succeeded", nil, nil}, {"poll does not see it", nil, nil},
		{"poll sees it", nil, true}, {"poll does not see it", nil, true}, {"poll sees it", nil, true},
		{"undeploy", nil, nil}, {"succeeded", nil, nil}, {"poll sees it", nil, nil}, {"poll does not see it", nil, true},
	} {
		p.step(c.step)
		want(c.step, c.end, c.confirmed)
		if c.step == "admin cancels" {
			if got := e.read(&e.alice, p.id)["end_note"]; got != note {
				t.Errorf("the request itself has the note %v", got)
			}
		}
	}
	// Without the feature an ended request does not show, confirmed or not.
	e.mode(settings.AutomationOff)
	e.wantAutomation("off", &e.alice, "lab-03", "")
	e.mode(settings.AutomationTesting)
	e.wantAutomation("not a tester", &e.alice, "lab-03", "")
}
