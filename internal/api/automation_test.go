// SPDX-License-Identifier: MIT

package api

import (
	"context"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/panset/hourglass/internal/api/apierr"
	"github.com/panset/hourglass/internal/deployments"
	"github.com/panset/hourglass/internal/settings"
	"github.com/panset/hourglass/internal/store"
	"github.com/panset/hourglass/pkg/hourglass"
)

// The admin side of turning automated deployment on
// (docs/design/deployment-requests.md, D1 and G). Who may use it is tested in
// internal/deployments.

const (
	automationPath = "/api/v1/admin/automation"
	modePath       = automationPath + "/mode"
	testersPath    = automationPath + "/testers"
)

func (b *backend) mode() settings.AutomationMode {
	b.t.Helper()
	m, err := settings.LoadAutomationMode(uBg, b.st)
	if err != nil {
		b.t.Fatal(err)
	}
	return m
}

func (e *adEnv) setMode(mode string) {
	e.t.Helper()
	if got := uWantOK(e.t, e.send("PUT", modePath, `{"mode":"`+mode+`"}`), 200); got["mode"] != mode {
		e.t.Errorf("PUT mode %s answered %v", mode, got)
	}
}

func (e *adEnv) wantStatus(what string, got any, doc string) {
	e.t.Helper()
	if want := jsonObj(e.t, `{"v":`+doc+`}`)["v"]; !reflect.DeepEqual(got, want) {
		e.t.Errorf("%s = %v, want %s", what, got, doc)
	}
}

func TestDEP1_ModeCannotLeaveOffWithoutFormAndReceiver(t *testing.T) {
	const noForm, noReceiver = "no form is saved", "no hook in the config file"
	for _, c := range []struct {
		name           string
		form, receiver bool
	}{{"neither", false, false}, {"no receiver", true, false}, {"no form", false, true}, {"both", true, true}} {
		t.Run(c.name, func(t *testing.T) {
			b := newBackend(t, backendOpts{noReceiver: !c.receiver})
			adm := b.session(b.admin)
			if c.form {
				b.saveForm(`[]`) // a form with no fields is a form
			}
			for _, next := range []string{"testing", "on"} {
				rec := b.serve("PUT", modePath, &adm, true, `{"mode":"`+next+`"}`)
				if c.form && c.receiver {
					uWantOK(t, rec, 200)
					uWantOK(t, b.serve("PUT", modePath, &adm, true, `{"mode":"off"}`), 200)
					continue
				}
				_, msg := adErr(t, rec, 409, apierr.Conflict)
				if strings.Contains(msg, noForm) == c.form || strings.Contains(msg, noReceiver) == c.receiver {
					t.Errorf("%s: message %q does not name exactly what is missing", next, msg)
				}
				if m := b.mode(); m != settings.AutomationOff {
					t.Errorf("%s: refused, but the mode is %s", next, m)
				}
			}
			// Off to off needs nothing.
			uWantOK(t, b.serve("PUT", modePath, &adm, true, `{"mode":"off"}`), 200)
		})
	}
}

func TestDEP1_ModeChangeIsAudited(t *testing.T) {
	e := newAdEnv(t)
	other := e.user("ana", store.StatusActive, store.RoleAdmin)
	adErr(t, e.send("PUT", modePath, `{"mode":"on"}`), 409, apierr.Conflict) // audits nothing
	e.saveForm(`[]`)
	for _, bad := range []string{`{"mode":"always"}`, `{"mode":""}`, `{}`} {
		if field, _ := adErr(t, e.send("PUT", modePath, bad), 400, apierr.Validation); field != "mode" {
			t.Errorf("%s: field %q", bad, field)
		}
	}
	steps := []string{"off", "testing", "on", "testing", "off", "on", "off"}
	for i, next := range steps[1:] {
		uWantOK(t, e.do("PUT", modePath, &other, true, `{"mode":"`+next+`"}`), 200)
		uWantOK(t, e.do("PUT", modePath, &other, true, `{"mode":"`+next+`"}`), 200) // the same again: no change, no row
		if got := e.mode(); string(got) != next {
			t.Fatalf("mode %s after setting %s", got, next)
		}
		rows := e.audits("automation.mode")
		if len(rows) != i+1 {
			t.Fatalf("%d audit rows after %d changes", len(rows), i+1)
		}
		r := rows[0]
		if r.BeforeJSON != `{"mode":"`+steps[i]+`"}` || r.AfterJSON != `{"mode":"`+next+`"}` ||
			r.ActorID == nil || *r.ActorID != other.user.ID || r.Target != "automation:mode" {
			t.Errorf("%s to %s: audit row %+v", steps[i], next, r)
		}
	}
}

func TestDEP27_TesterChangesAreAudited(t *testing.T) {
	e := newAdEnv(t)
	alice := e.dev("alice").user
	add := `{"email":"` + alice.Email + `"}`
	uWantOK(t, e.send("POST", testersPath, add), 201)
	adErr(t, e.send("POST", testersPath, add), 409, apierr.Conflict)
	remove := fmt.Sprintf("%s/%d", testersPath, alice.ID)
	if rec := e.send("DELETE", remove, ""); rec.Code != 204 {
		t.Fatalf("remove: %d %s", rec.Code, rec.Body)
	}
	adErr(t, e.send("DELETE", remove, ""), 404, apierr.NotFound)
	if is, err := e.st.IsDeploymentTester(uBg, alice.ID); err != nil || is {
		t.Errorf("still a tester after the removal (%v)", err)
	}
	person := jsonObj(t, `{"name":"User alice","email":"alice@example.test"}`)
	added, removed := e.audits("automation.tester_add"), e.audits("automation.tester_remove")
	if len(added) != 1 || len(removed) != 1 {
		t.Fatalf("%d add and %d remove rows, want one each", len(added), len(removed))
	}
	if added[0].BeforeJSON != "" || !reflect.DeepEqual(jsonObj(t, added[0].AfterJSON), person) {
		t.Errorf("add: %+v", added[0])
	}
	if removed[0].AfterJSON != "" || !reflect.DeepEqual(jsonObj(t, removed[0].BeforeJSON), person) {
		t.Errorf("remove: %+v", removed[0])
	}
	for _, r := range []store.AuditEntry{added[0], removed[0]} {
		if r.Target != targetID("user", alice.ID) || r.ActorID == nil || *r.ActorID != e.admin.ID {
			t.Errorf("audit row %+v", r)
		}
	}
}

func TestDEP27_TestersAreNamedAndEachRefusalSaysWhy(t *testing.T) {
	e := newAdEnv(t)
	alice := e.dev("alice").user
	ana := e.user("ana", store.StatusActive, store.RoleAdmin).user // an SSO admin can hold a setup
	e.user("mia", store.StatusActive, store.RoleManager)
	e.user("paul", store.StatusPending)
	e.user("rita", store.StatusRejected, store.RoleDeveloper)
	e.user("noel", store.StatusActive)
	for i := range 2 { // two people, one email
		u, err := e.st.CreateOIDCUser(uBg, fmt.Sprintf("twin-%d", i), "twin@example.test", "Twin", e.clk.Now())
		if err != nil {
			t.Fatal(err)
		}
		if err := e.st.SetUserStatus(uBg, u.ID, store.StatusActive); err != nil {
			t.Fatal(err)
		}
	}
	got := uWantOK(t, e.send("POST", testersPath, `{"email":"  Alice@Example.TEST "}`), 201)
	e.wantStatus("the added tester", map[string]any(got), fmt.Sprintf(`{"id":%d,"name":"User alice","email":"alice@example.test"}`, alice.ID))
	e.clk.Advance(1)
	uWantOK(t, e.send("POST", testersPath, `{"email":"ana@example.test"}`), 201)
	const cannot = " cannot acquire setups, so there is nothing for them to test."
	for _, c := range []struct {
		email, msg string
		status     int
	}{
		{"", "Enter a sign-in email.", 400},
		{"  ", "Enter a sign-in email.", 400},
		{"nobody@example.test", "Nobody with this email has signed in yet.", 400},
		{"mia@example.test", "User mia" + cannot, 400},
		{"paul@example.test", "User paul" + cannot, 400},
		{"rita@example.test", "User rita" + cannot, 400},
		{"noel@example.test", "User noel" + cannot, 400},
		{"admin", "The built-in administrator cannot hold a setup. Use Send a test request instead.", 400},
		{"twin@example.test", "More than one person signs in with this email.", 400},
		{"alice@example.test", "User alice is already a tester.", 409},
	} {
		code := apierr.Validation
		if c.status == 409 {
			code = apierr.Conflict
		}
		field, msg := adErr(t, e.send("POST", testersPath, `{"email":"`+c.email+`"}`), c.status, code)
		if field != "email" || msg != c.msg {
			t.Errorf("%q: field %q, message %q; want %q", c.email, field, msg, c.msg)
		}
	}
	e.wantStatus("testers", uWantOK(t, e.get(automationPath), 200)["testers"], fmt.Sprintf(
		`[{"id":%d,"name":"User alice","email":"alice@example.test"},{"id":%d,"name":"User ana","email":"ana@example.test"}]`, alice.ID, ana.ID))
}

func TestDEP29_StatusNamesEachMissingItem(t *testing.T) {
	// Nothing in place.
	bare := newBackend(t, backendOpts{noReceiver: true})
	adm := bare.session(bare.admin)
	got := uWantOK(t, bare.serve("GET", automationPath, &adm, false, ""), 200)
	want := `{"mode":"off","form":{"saved":false,"field_count":0,"updated_at":null},"receiver":{"configured":false,"name":null},
		"service_accounts":[],"provider_configured":false,"last_test":null,"testers":[],"tester_requests":{"completed":0,"failed":0},"calls":[]}`
	if !reflect.DeepEqual(got, jsonObj(t, want)) {
		t.Errorf("nothing in place: %v, want %s", got, want)
	}

	// One item at a time; the others keep what they were.
	e := newAdEnv(t)
	status := func() ujobj { t.Helper(); return uWantOK(t, e.get(automationPath), 200) }
	s := status()
	e.wantStatus("receiver", s["receiver"], `{"configured":true,"name":"`+e.receiver.Name()+`"}`)
	e.wantStatus("provider_configured", s["provider_configured"], `true`)
	e.wantStatus("form", s["form"], `{"saved":false,"field_count":0,"updated_at":null}`)
	e.saveForm(neutralFields)
	s = status()
	e.wantStatus("form", s["form"], `{"saved":true,"field_count":5,"updated_at":"`+ts(e.clk.Now())+`"}`)
	e.wantStatus("service_accounts", s["service_accounts"], `[]`)
	e.mintServiceAccount("reader", deployments.ScopeRequestsRead)
	e.mintServiceAccount("writer", deployments.ScopeRequestsWrite, "state:read")
	e.wantStatus("service_accounts", status()["service_accounts"], `[]`)
	acct := e.mintServiceAccount("deployment-service", deployments.ScopeRequestsWrite, deployments.ScopeRequestsRead).acct
	s = status()
	e.wantStatus("service_accounts", s["service_accounts"], fmt.Sprintf(`[{"id":%d,"name":"deployment-service"}]`, acct.ID))
	e.wantStatus("last_test", s["last_test"], `null`)

	// The last test and the latest calls, a status code included.
	e.receiver.SetScript(func(context.Context, hourglass.DeploymentCall) (hourglass.DeploymentAnswer, error) {
		return hourglass.DeploymentAnswer{}, &hourglass.ReceiverError{Reason: hourglass.ReceiverStatus, HTTPStatus: 502, Detail: "far end"}
	})
	uWantOK(t, e.send("POST", testRequestPath, testAnswers("")), 200)
	s = status()
	test := adObjOf(t, s["last_test"])
	delete(test, "duration_ms")
	e.wantStatus("last_test", map[string]any(test), fmt.Sprintf(`{"id":1,"at":"%s","kind":"test","action":"deploy","setup":null,
		"by":"admin","outcome":"not_delivered","reason":"status","message":"HTTP 502"}`, ts(e.clk.Now())))
	alice := e.dev("alice").user
	for i := range 21 {
		if _, err := e.st.InsertDeploymentCall(uBg, store.DeploymentCall{At: e.clk.Now(), Kind: store.DeploymentCallSubmit, Action: "undeploy",
			SetupName: "lab-03", UserID: &alice.ID, Outcome: "refused", Message: fmt.Sprintf("No %d.", i)}); err != nil {
			t.Fatal(err)
		}
	}
	s = status()
	if adObjOf(t, s["last_test"])["id"] != float64(1) {
		t.Errorf("a submit replaced the last test: %v", s["last_test"])
	}
	calls := adArr(t, s, "calls")
	if len(calls) != 20 {
		t.Fatalf("%d calls, want the latest 20", len(calls))
	}
	e.wantStatus("the latest call", calls[0], fmt.Sprintf(`{"id":22,"at":"%s","kind":"submit","action":"undeploy","setup":"lab-03",
		"by":"User alice","outcome":"refused","reason":null,"message":"No 20.","duration_ms":0}`, ts(e.clk.Now())))

	// How the testers' requests ended: those made while testing, and no other.
	for i, r := range []struct{ mode, phase string }{{"testing", "succeeded"}, {"testing", "succeeded"}, {"testing", "failed"}, {"on", "failed"}, {"on", "succeeded"}, {"testing", ""}} {
		setup := e.setup(fmt.Sprintf("lab-1%d", i), true, nil)
		id, err := e.st.NextDeploymentRequestID(uBg)
		if err != nil {
			t.Fatal(err)
		}
		now := e.clk.Now()
		if err := e.st.InsertDeploymentRequest(uBg, store.DeploymentRequest{ID: id, HoldID: e.hold(setup, alice.ID).ID, SetupID: setup, UserID: alice.ID,
			Action: "deploy", Phase: "due", DueAt: &now, FormatVersion: 1, FormJSON: `{"fields":[]}`, AnswersJSON: `{}`, CreatedMode: r.mode, CreatedAt: now}); err != nil {
			t.Fatal(err)
		}
		if r.phase != "" {
			if _, err := e.st.SetDeploymentStatus(uBg, id, store.DeploymentStatus{Phase: r.phase, ObservedAt: now, ReceivedAt: now, Service: "deployment-service"}); err != nil {
				t.Fatal(err)
			}
		}
	}
	e.wantStatus("tester_requests", status()["tester_requests"], `{"completed":2,"failed":1}`)
	for _, m := range []string{"testing", "on", "off"} { // it answers in every mode
		e.setMode(m)
		e.wantStatus("mode", status()["mode"], `"`+m+`"`)
	}
}

func TestDEP29_DisabledAccountDoesNotCount(t *testing.T) {
	e := newAdEnv(t)
	scopes := []string{deployments.ScopeRequestsRead, deployments.ScopeRequestsWrite}
	a := e.mintServiceAccount("deployment-service", scopes...).acct
	for _, enabled := range []bool{false, true} {
		if _, err := e.st.UpdateServiceAccount(uBg, a.ID, "", scopes, enabled); err != nil {
			t.Fatal(err)
		}
		if n := len(adArr(t, uWantOK(t, e.get(automationPath), 200), "service_accounts")); (n == 1) != enabled {
			t.Errorf("enabled %v: %d accounts listed", enabled, n)
		}
	}
}

// The setting stays when the receiver is taken out of the config file: the
// admin routes answer, say so, and can turn it off, but not on again.
func TestDEP1_AdminRoutesAnswerAfterTheReceiverIsRemoved(t *testing.T) {
	e := newAdEnv(t)
	e.saveForm(`[]`)
	e.setMode("testing")
	b := newBackend(t, backendOpts{dbPath: e.dbPath, noReceiver: true})
	adm := b.session(b.admin)
	got := uWantOK(t, b.serve("GET", automationPath, &adm, false, ""), 200)
	e.wantStatus("mode", got["mode"], `"testing"`)
	e.wantStatus("receiver", got["receiver"], `{"configured":false,"name":null}`)
	alice := e.dev("alice").user
	uWantOK(t, b.serve("POST", testersPath, &adm, true, `{"email":"`+alice.Email+`"}`), 201)
	if rec := b.serve("DELETE", fmt.Sprintf("%s/%d", testersPath, alice.ID), &adm, true, ""); rec.Code != 204 {
		t.Errorf("remove a tester: %d %s", rec.Code, rec.Body)
	}
	uWantOK(t, b.serve("PUT", modePath, &adm, true, `{"mode":"off"}`), 200)
	adErr(t, b.serve("PUT", modePath, &adm, true, `{"mode":"testing"}`), 409, apierr.Conflict)
}

func TestDEP27_OnlyAnAdminReadsOrChangesTheSetup(t *testing.T) {
	f := newPermFix(t)
	victim := f.victim.user
	if err := f.st.AddDeploymentTester(uBg, victim.ID, nil, f.clk.Now()); err != nil {
		t.Fatal(err)
	}
	testers := func() int {
		t.Helper()
		list, err := f.st.ListDeploymentTesters(uBg)
		if err != nil {
			t.Fatal(err)
		}
		return len(list)
	}
	ok := map[string]int{"getAutomation": 200, "setAutomationMode": 200, "addAutomationTester": 201, "removeAutomationTester": 204}
	for _, a := range f.actors {
		for op, status := range ok {
			t.Run(a.name+"/"+op, func(t *testing.T) {
				p := f.probe(op, a, modeDefault) // can add a tester for the remove route
				before := testers()
				rec := f.send(a, p)
				if a.isAdmin() && !a.mustChange {
					if rec.Code != status {
						t.Errorf("admin: %d %s, want %d", rec.Code, rec.Body, status)
					}
					return
				}
				want := http.StatusForbidden
				if !a.signedIn() {
					want = http.StatusUnauthorized
				}
				if rec.Code != want || strings.Contains(rec.Body.String(), victim.Email) || testers() != before {
					t.Errorf("%d %s, %d testers after %d; want %d and no change", rec.Code, rec.Body, testers(), before, want)
				}
			})
		}
	}
}
