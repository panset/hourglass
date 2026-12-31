// SPDX-License-Identifier: MIT

package api

import (
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/panset/hourglass/internal/api/apierr"
	"github.com/panset/hourglass/internal/auth"
	"github.com/panset/hourglass/internal/settings"
	"github.com/panset/hourglass/internal/store"
)

// The admin's list of requests, and the permissions matrix of the fourteen
// routes (docs/design/deployment-requests.md, D2 and G).

const requestListPath = automationPath + "/requests"

// list is the admin's list, each entry as "setup id phase", and by request id.
func (e *depEnv) list() (short []string, byID map[int64]ujobj) {
	e.t.Helper()
	byID = map[int64]ujobj{}
	for _, v := range adArr(e.t, uWantOK(e.t, e.get(requestListPath), 200), "requests") {
		r := v.(ujobj)
		short = append(short, fmt.Sprintf("%v %d %v", r["setup_name"], idOf(r), r["phase"]))
		byID[idOf(r)] = r
	}
	return short, byID
}

func TestDEP16_AdminSeesOpenRequestsAndTheLastResultPerSetup(t *testing.T) {
	e := newDepEnv(t)
	svc := e.service()
	if short, _ := e.list(); short != nil {
		t.Errorf("without a request: %v", short)
	}
	bob := e.dev("bob")
	h4 := e.hold(e.setup("lab-04", true, nil), bob.user.ID)
	bobs := func(m mods) int64 {
		m["hold_id"] = h4.ID
		return idOf(uWantOK(t, e.do("POST", fmt.Sprintf("/api/v1/setups/%d/deployment-requests", h4.SetupID), &bob, true, e.deploy(m)), 201))
	}
	a1 := e.submitted(e.deploy())
	uWantOK(t, svc.report(a1, `{"phase":"failed","message":"No disk."}`), 200)
	b1 := bobs(mods{})
	uWantOK(t, svc.report(b1, `{"phase":"failed"}`), 200)
	e.clk.Advance(time.Minute)
	a2 := e.submitted(e.deploy())
	uWantOK(t, svc.report(a2, `{"phase":"in_progress","message":"Step 1."}`), 200)
	uWantOK(t, svc.report(a2, `{"phase":"failed","message":"No network."}`), 200)
	want := func(when string, entries ...string) {
		t.Helper()
		short, _ := e.list()
		wantList(t, when, short, entries...)
	}
	last3, last4 := fmt.Sprintf("lab-03 %d failed", a2), fmt.Sprintf("lab-04 %d failed", b1)
	want("only the last result of each", last3, last4)
	a3, b2 := e.submitted(e.deploy()), bobs(e.in(time.Hour))
	open := []string{fmt.Sprintf("lab-03 %d due", a3), fmt.Sprintf("lab-04 %d scheduled", b2)}
	want("open and last", open[0], open[1], last3, last4)

	// Overdue and failed stand out without opening the request.
	_, all := e.list()
	if all[a3]["overdue"] != false || all[a2]["message"] != "No network." {
		t.Errorf("not yet overdue: %v; failed: %v", all[a3], all[a2])
	}
	e.clk.Advance(10 * time.Minute)
	if _, all = e.list(); all[a3]["overdue"] != true || all[b2]["overdue"] != false || all[a2]["overdue"] != false {
		t.Errorf("overdue: %v, %v, %v", all[a3], all[b2], all[a2])
	}
	// In every mode, also with the feature gone for everyone.
	for _, m := range []settings.AutomationMode{settings.AutomationTesting, settings.AutomationOff} {
		e.mode(m)
		want(string(m), open[0], open[1], last3, last4)
	}
	// A hold that ends keeps its last result in the list.
	if code := e.release(); code != 200 {
		t.Fatalf("release: %d", code)
	}
	want("released", open[1], fmt.Sprintf("lab-03 %d cancelled", a3), last4)
	// The list never has an answer or a secret; the details have the answers.
	if body := e.get(requestListPath).Body.String(); strings.Contains(body, "4711") || strings.Contains(body, "answers") {
		t.Errorf("the list has answers: %s", body)
	}
}

func TestDEP16_ListNamesTheHolderTheTimesAndWhyARequestEnded(t *testing.T) {
	e := newDepEnv(t)
	svc := e.service()
	now := func() string { return store.FormatTime(e.clk.Now()) }
	id := e.submitted(e.deploy(e.in(time.Hour)))
	runAt := e.in(time.Hour)["run_at"]
	want := func(when string, changes ujobj) {
		t.Helper()
		w := ujobj{"id": float64(id), "setup_id": float64(e.lab), "setup_name": "lab-03",
			"holder": ujobj{"id": float64(e.alice.user.ID), "name": "User alice"}, "action": "deploy", "phase": "scheduled", "overdue": false,
			"run_at": runAt, "due_at": nil, "updated_at": now(), "message": nil}
		maps.Copy(w, changes)
		if _, all := e.list(); !reflect.DeepEqual(all[id], w) {
			t.Errorf("%s\n got %s\nwant %s", when, adBytes(all[id]), adBytes(w))
		}
	}
	want("scheduled", nil)
	e.clk.Advance(time.Hour + 5*time.Second)
	e.pass()
	want("due", ujobj{"phase": "due", "due_at": runAt})
	e.clk.Advance(time.Minute)
	uWantOK(t, svc.report(id, `{"phase":"in_progress","message":"Installing."}`), 200)
	want("in progress", ujobj{"phase": "in_progress", "due_at": runAt, "message": "Installing."})
	uWantOK(t, e.cancel(&e.adminS, id, `{"reason":"The lab moves today."}`), 200)
	want("closed by an admin", ujobj{"phase": "cancelled", "due_at": runAt, "message": "Installing.", "end_reason": "admin", "end_note": "The lab moves today."})

	// Each other end: a reason, no note.
	e.clk.Advance(time.Minute)
	id = e.submitted(e.deploy())
	runAt = nil
	e.clk.Advance(10 * time.Minute)
	uWantOK(t, e.cancel(&e.alice, id, ""), 200)
	due := store.FormatTime(*e.stored(id).DueAt)
	want("cancelled by the holder", ujobj{"phase": "cancelled", "due_at": due, "end_reason": "holder"})

	// The holder of the request is named, not the one who holds the setup now.
	e.clk.Advance(time.Minute)
	id = e.submitted(e.deploy())
	due = now()
	if code := e.release(); code != 200 {
		t.Fatalf("release: %d", code)
	}
	at := now()
	e.clk.Advance(time.Minute)
	e.hold(e.lab, e.dev("bob").user.ID)
	want("its hold was released", ujobj{"phase": "cancelled", "due_at": due, "updated_at": at, "end_reason": "hold_released"})

	// A person without a name is still named.
	e.exec(fmt.Sprintf(`UPDATE users SET name = '' WHERE id = %d`, e.alice.user.ID))
	if _, all := e.list(); all[id]["holder"].(ujobj)["name"] == "" {
		t.Errorf("no name: %v", all[id])
	}
}

// v190NewRoutes are the routes v1.9.0 did not have.
func v190NewRoutes(t *testing.T) (out []Route) {
	t.Helper()
	old := contractShape(t, findUp(t, v190Dir+"/openapi.yaml"))
	for _, r := range Routes() {
		if !old["route "+r.Method+" "+r.Pattern] {
			out = append(out, r)
		}
	}
	return out
}

// The permissions matrix of the fourteen new routes: every principal in every
// value of the setting, testers and not. The access rules decide first, the
// same in every mode; then who the feature is available to (section D2). The
// service account "without the scope" holds every other scope.
func TestDEP23_EveryNewRouteForEveryPrincipalInEveryMode(t *testing.T) {
	newOnes := v190NewRoutes(t)
	if len(newOnes) != 14 {
		t.Fatalf("%d routes are new since v1.9.0, want 14: %v", len(newOnes), newOnes)
	}
	// Written out here, so that a route given the wrong access level in the route
	// table does not also change what is expected of it.
	want := map[string]struct {
		access Access
		scope  string
		status int // of an accepted request
	}{
		"getDeploymentForm":          {AccessRole, "", 200},
		"createDeploymentRequest":    {AccessRole, "", 201},
		"getDeploymentRequest":       {AccessRole, "", 200},
		"cancelDeploymentRequest":    {AccessRole, "", 200},
		"getAutomation":              {AccessAdmin, "", 200},
		"setAutomationMode":          {AccessAdmin, "", 200},
		"getAutomationForm":          {AccessAdmin, "", 200},
		"replaceAutomationForm":      {AccessAdmin, "", 200},
		"addAutomationTester":        {AccessAdmin, "", 201},
		"removeAutomationTester":     {AccessAdmin, "", 204},
		"sendTestRequest":            {AccessAdmin, "", 200},
		"listAutomationRequests":     {AccessAdmin, "", 200},
		"listOpenDeploymentRequests": {AccessService, "deployment_requests:read", 200},
		"reportDeploymentStatus":     {AccessService, "deployment_requests:write", 200},
	}
	f := newPermFix(t)
	for _, sc := range []string{auth.ScopeDeploymentRequestsRead, auth.ScopeDeploymentRequestsWrite} {
		if got, others := f.svcWithout[sc].acct.Scopes, scopesWithout(sc); len(others) != len(auth.Scopes())-1 || !slices.Equal(slices.Sorted(slices.Values(got)), slices.Sorted(slices.Values(others))) {
			t.Fatalf("the account without %s holds %v", sc, got)
		}
	}
	notConfigured := &permDenial{409, apierr.NotConfigured}
	notFound := &permDenial{404, apierr.NotFound}
	n := 0
	for _, m := range []struct {
		name    string
		mode    settings.AutomationMode
		testers bool
	}{{"off", settings.AutomationOff, false}, {"off, testers", settings.AutomationOff, true}, {"testing, not a tester", settings.AutomationTesting, false},
		{"testing, a tester", settings.AutomationTesting, true}, {"on", settings.AutomationOn, false}} {
		// Everyone is made a tester, also those who cannot hold a setup.
		for _, a := range f.actors {
			if a.signedIn() {
				_ = f.st.RemoveDeploymentTester(uBg, a.s.user.ID)
				if m.testers {
					if err := f.st.AddDeploymentTester(uBg, a.s.user.ID, nil, f.clk.Now()); err != nil {
						t.Fatal(err)
					}
				}
			}
		}
		for _, r := range newOnes {
			for _, a := range f.actors {
				n++
				t.Run(fmt.Sprintf("%s/%s/%s", m.name, r.OperationID, a.name), func(t *testing.T) {
					available := a.acquirer() && (m.mode == settings.AutomationOn || m.mode == settings.AutomationTesting && m.testers)
					check := func(p permProbe, refusal *permDenial) {
						t.Helper()
						if err := f.st.PutSetting(uBg, settings.KeyAutomatedDeployment, `"`+string(m.mode)+`"`, nil, f.clk.Now()); err != nil {
							t.Fatal(err)
						}
						rec := f.send(a, p)
						if refusal != nil {
							permWantDenied(t, rec, *refusal)
							if s := permContainsMarker(rec); s != "" {
								t.Errorf("the refusal shows %q", s)
							}
						} else if rec.Code != want[r.OperationID].status {
							t.Errorf("%d %s, want %d", rec.Code, rec.Body, want[r.OperationID].status)
						}
					}
					must := r
					must.Access, must.Scope = want[r.OperationID].access, want[r.OperationID].scope
					denial := gateDenial(must, a)
					own := denial // of the actor's own hold or request, or of no particular one
					if denial == nil {
						switch r.OperationID {
						case "getDeploymentForm", "createDeploymentRequest":
							if !available {
								own = notConfigured
							}
						case "getDeploymentRequest", "cancelDeploymentRequest":
							// Open: its holder and an admin in every mode. A manager
							// alone holds nothing; the probe is the victim's request.
							if !a.acquirer() && !a.isAdmin() {
								own = notConfigured
							}
						}
					}
					check(f.probe(r.OperationID, a, modeDefault), own)

					// Someone else's open request.
					if r.OperationID == "getDeploymentRequest" || r.OperationID == "cancelDeploymentRequest" {
						p := permProbe{method: r.Method, path: strings.ReplaceAll(r.Pattern, "{id}", fmt.Sprint(f.newDeploymentRequest(f.victim.user.ID)))}
						other := denial
						if denial == nil && a.isAdmin() {
							if r.Method == "POST" {
								p.body = `{"reason":"permissions test"}`
							}
						} else if denial == nil {
							other = notConfigured
							if available {
								other = notFound
							}
						}
						check(p, other)
					}
				})
			}
		}
	}
	if all := 5 * 14 * len(f.actors); n != all {
		t.Errorf("%d combinations, want %d", n, all)
	}
}

// D146: a request that was only changed is not the last result of its setup.
// One its holder cancelled, or one that ended with its hold, is.
func TestDEP16_AChangedRequestIsNotTheLastResult(t *testing.T) {
	e := newDepEnv(t)
	want := func(when string, entries ...string) {
		t.Helper()
		short, _ := e.list()
		wantList(t, when, short, entries...)
	}
	later := func(m ...mods) int64 {
		t.Helper()
		e.clk.Advance(time.Minute)
		return e.submitted(e.deploy(append(m, e.in(time.Hour))...))
	}
	first := later()
	moved := later(mods{"replaces": first})
	want("changed before any result", fmt.Sprintf("lab-03 %d scheduled", moved))
	uWantOK(t, e.cancel(&e.alice, moved, ""), 200)

	failed := e.submitted(e.deploy())
	e.clk.Advance(time.Minute)
	uWantOK(t, e.service().report(failed, `{"phase":"failed","message":"No disk left."}`), 200)
	second := later(mods{"replaces": later()})
	want("a failure, then a changed request", fmt.Sprintf("lab-03 %d scheduled", second), fmt.Sprintf("lab-03 %d failed", failed))

	e.clk.Advance(time.Minute)
	uWantOK(t, e.cancel(&e.alice, second, ""), 200)
	want("cancelled by the holder", fmt.Sprintf("lab-03 %d cancelled", second))
	last := later()
	e.clk.Advance(time.Minute)
	if code := e.release(); code != 200 {
		t.Fatalf("release: %d", code)
	}
	want("ended with its hold", fmt.Sprintf("lab-03 %d cancelled", last))
	if r := e.stored(last).EndReason; r != store.DeploymentEndHoldReleased {
		t.Errorf("ended as %q", r)
	}
}
