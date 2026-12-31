// SPDX-License-Identifier: MIT

package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/panset/hourglass/internal/api/apierr"
	"github.com/panset/hourglass/internal/auth"
	"github.com/panset/hourglass/internal/settings"
	"github.com/panset/hourglass/internal/store"
	"github.com/panset/hourglass/pkg/hourglass"
)

// The admin's test request (docs/design/deployment-requests.md, C1, F and G).
// The receiver is a fake here; hooks/webhook has the same outcomes over HTTP.

const (
	testRequestPath = "/api/v1/admin/automation/test-request"
	// testSecret has the characters JSON and HTML escape.
	testSecret = `Zq7&Wx<Kv"Jm9`
)

// testAnswers is a body with an answer for each field of neutralFields.
func testAnswers(secret string) string {
	s, _ := json.Marshal(secret)
	return `{"answers":{"channel":{"choice":"next"},"replicas":{"choice":"3"},"build":{"preset":"latest_passed"},` +
		`"access_code":{"secret":` + string(s) + `},"keep_logs":{"checked":true}}}`
}

func (b *backend) saveForm(fields string) {
	b.t.Helper()
	var compact any
	if err := json.Unmarshal([]byte(fields), &compact); err != nil {
		b.t.Fatal(err)
	}
	if _, err := b.st.SaveDeploymentForm(uBg, 1, `{"fields":`+string(adBytes(compact))+`}`, nil, b.clk.Now()); err != nil {
		b.t.Fatal(err)
	}
}

func (b *backend) lastCall() store.DeploymentCall {
	b.t.Helper()
	c, err := b.st.LastDeploymentTestCall(uBg)
	if err != nil {
		b.t.Fatal(err)
	}
	return c
}

// tableRows is every row of every table, as text.
func (b *backend) tableRows() map[string][]string {
	b.t.Helper()
	db, err := sql.Open("sqlite", "file:"+b.dbPath+"?mode=ro&_pragma=busy_timeout(10000)")
	if err != nil {
		b.t.Fatal(err)
	}
	defer db.Close()
	query := func(q string) (out []string) {
		rows, err := db.Query(q)
		if err != nil {
			b.t.Fatal(err)
		}
		defer rows.Close()
		cols, _ := rows.Columns()
		for rows.Next() {
			vals, ptrs := make([]any, len(cols)), make([]any, len(cols))
			for i := range vals {
				ptrs[i] = &vals[i]
			}
			if err := rows.Scan(ptrs...); err != nil {
				b.t.Fatal(err)
			}
			out = append(out, strings.TrimSuffix(fmt.Sprintln(vals...), "\n"))
		}
		return out
	}
	all := map[string][]string{}
	for _, table := range query(`SELECT name FROM sqlite_master WHERE type = 'table'`) {
		all[table] = query(`SELECT * FROM "` + table + `"`)
	}
	return all
}

func TestDEP28_TestRequestStoresNothingAndNeedsNoHold(t *testing.T) {
	e := newAdEnv(t)
	e.setup("lab-03", true, map[string]string{"tier": "gold"}) // free: nobody holds anything
	e.saveForm(neutralFields)
	before := e.tableRows()
	want := map[string]any{"outcome": "accepted", "message": nil, "fields": map[string]any{}, "reason": nil}
	got := uWantOK(t, e.send("POST", testRequestPath, testAnswers(testSecret)), 200)
	if d, ok := got["duration_ms"].(float64); !ok || d < 0 {
		t.Errorf("duration_ms = %v", got["duration_ms"])
	}
	delete(got, "duration_ms")
	if !reflect.DeepEqual(got, want) {
		t.Errorf("answer %v, want %v", got, want)
	}
	e.flushEvents()
	after := e.tableRows()
	if n := len(after["deployment_calls"]); n != 1 {
		t.Errorf("%d call rows, want 1", n)
	}
	// The one audit entry (D148) says how it ended, and no answer.
	if n := len(after["audit_log"]) - len(before["audit_log"]); n != 1 {
		t.Errorf("%d audit entries, want 1", n)
	}
	if rows := e.audits("automation.test_request"); len(rows) != 1 || rows[0].BeforeJSON != "" || rows[0].AfterJSON != `{"outcome":"accepted"}` {
		t.Errorf("audit entries %+v", rows)
	}
	for _, m := range []map[string][]string{before, after} {
		delete(m, "deployment_calls")
		delete(m, "audit_log")
		delete(m, "sqlite_sequence") // counts the call's row
	}
	if !reflect.DeepEqual(after, before) {
		t.Errorf("the test request changed the database\nbefore %v\nafter  %v", before, after)
	}
	id := e.admin.ID
	c := e.lastCall()
	if want := (store.DeploymentCall{ID: c.ID, At: c.At, Kind: "test", Action: "deploy", UserID: &id, Outcome: "accepted", DurationMS: c.DurationMS}); !reflect.DeepEqual(c, want) {
		t.Errorf("call row %+v, want %+v", c, want)
	}
}

// What the receiver gets for a test: marked, id 0, no setup and no hold, and
// the checked answers.
func TestDEP28_TheReceiverGetsAMarkedTest(t *testing.T) {
	e := newAdEnv(t)
	e.saveForm(neutralFields)
	uWantOK(t, e.send("POST", testRequestPath, testAnswers(testSecret)), 200)
	calls := e.receiver.Calls()
	if len(calls) != 1 {
		t.Fatalf("%d calls, want 1", len(calls))
	}
	raw, err := json.Marshal(calls[0])
	if err != nil {
		t.Fatal(err)
	}
	got := jsonObj(t, string(raw))
	want := jsonObj(t, testAnswers(testSecret))
	for k, v := range jsonObj(t, `{"id":0,"replaces":null,"action":"deploy","run_at":null,"release_when_deleted":false}`) {
		want[k] = v
	}
	if got["test"] != true || got["setup"] != nil || got["hold"] != nil || !reflect.DeepEqual(got["request"], map[string]any(want)) {
		t.Errorf("the receiver got %s", raw)
	}
	if u := adObjOf(t, got["user"]); u["username"] != "admin" || !reflect.DeepEqual(u["roles"], []any{"admin"}) {
		t.Errorf("user %v", u)
	}
}

func TestDEP28_OutcomesAcceptedRefusedAndEachNotDeliveredReason(t *testing.T) {
	e := newAdEnv(t)
	e.saveForm(neutralFields)
	send := func() ujobj {
		t.Helper()
		got := uWantOK(t, e.send("POST", testRequestPath, testAnswers(testSecret)), 200)
		if c := e.lastCall(); c.Outcome != got["outcome"] || nullIfEmpty(c.Reason) == nil != (got["reason"] == nil) {
			t.Errorf("the stored call %+v does not match %v", c, got)
		}
		delete(got, "duration_ms")
		return got
	}
	want := func(doc string) {
		t.Helper()
		if got := send(); !reflect.DeepEqual(got, jsonObj(t, doc)) {
			t.Errorf("got %v, want %s", got, doc)
		}
	}
	want(`{"outcome":"accepted","message":null,"fields":{},"reason":null}`)
	e.receiver.SetAnswer(hourglass.DeploymentAnswer{Message: "Build 12 has not passed checks.",
		Fields: map[string]string{"build": "Build 12 has not passed checks.", "unknown": "dropped"}})
	want(`{"outcome":"refused","message":"Build 12 has not passed checks.","fields":{"build":"Build 12 has not passed checks."},"reason":null}`)
	e.receiver.SetAnswer(hourglass.DeploymentAnswer{})
	want(`{"outcome":"refused","message":"Automation did not accept this request.","fields":{},"reason":null}`)
	for _, reason := range []string{hourglass.ReceiverUnreachable, hourglass.ReceiverTimeout, hourglass.ReceiverCertificate, hourglass.ReceiverInvalidReply} {
		e.receiver.SetScript(func(context.Context, hourglass.DeploymentCall) (hourglass.DeploymentAnswer, error) {
			return hourglass.DeploymentAnswer{}, &hourglass.ReceiverError{Reason: reason}
		})
		want(`{"outcome":"not_delivered","message":null,"fields":{},"reason":"` + reason + `"}`)
	}
}

func TestDEP28_FailedCallCarriesItsStatusCode(t *testing.T) {
	e := newAdEnv(t)
	e.saveForm(neutralFields)
	for _, status := range []int{502, 404, 307} {
		e.receiver.SetScript(func(context.Context, hourglass.DeploymentCall) (hourglass.DeploymentAnswer, error) {
			return hourglass.DeploymentAnswer{}, &hourglass.ReceiverError{Reason: hourglass.ReceiverStatus, HTTPStatus: status, Detail: "far end"}
		})
		got := uWantOK(t, e.send("POST", testRequestPath, testAnswers(testSecret)), 200)
		if got["outcome"] != "not_delivered" || got["reason"] != "status" || got["http_status"] != float64(status) || got["message"] != nil {
			t.Errorf("%d: %v", status, got)
		}
		if c := e.lastCall(); c.Reason != "status" || c.Message != fmt.Sprintf("HTTP %d", status) {
			t.Errorf("%d: stored call %+v", status, c)
		}
	}
}

func TestDEP28_WorksForTheLocalAdminInEveryMode(t *testing.T) {
	e := newAdEnv(t)
	e.saveForm(neutralFields)
	mode := settings.AutomationOff
	for i, next := range []settings.AutomationMode{settings.AutomationOff, settings.AutomationTesting, settings.AutomationOn} {
		if err := e.st.Tx(uBg, func(tx *store.Tx) error {
			_, err := settings.SaveAutomationMode(uBg, tx, mode, next, e.admin.ID, e.clk.Now())
			return err
		}); err != nil {
			t.Fatal(err)
		}
		mode = next
		if e.adminS.user.AuthSource != store.AuthLocal {
			t.Fatal("not the local admin")
		}
		if got := uWantOK(t, e.send("POST", testRequestPath, testAnswers("")), 200); got["outcome"] != "accepted" || len(e.receiver.Calls()) != i+1 {
			t.Errorf("%s: %v after %d calls", next, got, len(e.receiver.Calls()))
		}
	}
}

func TestDEP28_NeedsASavedFormAndAReceiver(t *testing.T) {
	bare := newBackend(t, backendOpts{noReceiver: true})
	adm := bare.session(bare.admin)
	refused := func(b *backend, s *adSess, says ...string) {
		t.Helper()
		_, msg := adErr(t, b.serve("POST", testRequestPath, s, true, `{"answers":{}}`), 409, apierr.NotConfigured)
		for _, w := range says {
			if !strings.Contains(msg, w) {
				t.Errorf("message %q does not say %q", msg, w)
			}
		}
	}
	refused(bare, &adm, "no form is saved", "no hook")
	bare.saveForm(`[]`)
	refused(bare, &adm, "no hook")
	e := newAdEnv(t)
	refused(e.backend, &e.adminS, "no form is saved")
	if n := len(e.receiver.Calls()); n != 0 {
		t.Errorf("%d calls", n)
	}
}

// Answers the form refuses never reach the service, and are not repeated.
func TestDEP28_AnswersAreCheckedBeforeTheCall(t *testing.T) {
	e := newAdEnv(t)
	e.saveForm(neutralFields)
	q, _ := json.Marshal(testSecret)
	s := string(q)
	const build = `"build":{"preset":"latest_passed"}`
	for _, c := range []struct{ name, body, field string }{
		{"a missing answer", `{"answers":{"channel":{"choice":"stable"}}}`, "answers.build"},
		{"a hidden field", `{"answers":{"channel":{"choice":"stable"},"replicas":{"choice":` + s + `},` + build + `}}`, "answers.replicas"},
		{"a secret as a choice", `{"answers":{"channel":{"choice":` + s + `},` + build + `}}`, "answers.channel"},
		{"a secret in a text field", `{"answers":{"channel":{"choice":"stable"},"build":{"secret":` + s + `}}}`, "answers.build"},
		{"a secret as a preset", `{"answers":{"channel":{"choice":"stable"},"build":{"preset":` + s + `}}}`, "answers.build"},
		{"two members", `{"answers":{"channel":{"choice":"stable"},` + build + `,"access_code":{"secret":` + s + `,"text":"x"}}}`, "answers.access_code"},
		{"a secret as a field key", `{"answers":{"channel":{"choice":"stable"},` + build + `,` + s + `:{"text":"x"}}}`, "answers"},
		{"a secret as a member", `{"answers":{"access_code":{` + s + `:"x"}}}`, "answers"},
		{"a bare secret", `{"answers":{"access_code":` + s + `}}`, "answers"},
		{"a secret for the answers", `{"answers":` + s + `}`, "answers"},
		{"no answers", `{}`, "answers"},
		{"null answers", `{"answers":null}`, "answers"},
	} {
		t.Run(c.name, func(t *testing.T) {
			rec := e.send("POST", testRequestPath, c.body)
			field, msg := adErr(t, rec, 400, apierr.Validation)
			if field != c.field || msg == "" {
				t.Errorf("field %q, message %q; want field %q", field, msg, c.field)
			}
			details, _ := adObjOf(t, uObj(t, rec)["error"])["details"].(map[string]any)
			fields, _ := details["fields"].(map[string]any)
			if key, named := strings.CutPrefix(c.field, "answers."); named && fields[key] == nil {
				t.Errorf("details %v have no message for %s", details, key)
			}
			wantNoSecret(t, testSecret, "the answer", rec.Body.String())
			wantNoSecret(t, testSecret, "the log", e.logs.String())
		})
	}
	if n := len(e.receiver.Calls()); n != 0 {
		t.Errorf("%d calls reached the receiver", n)
	}
}

// wantNoSecret looks for the secret as it is and as JSON escapes it.
func wantNoSecret(t *testing.T, secret, where, text string) {
	t.Helper()
	var plain strings.Builder
	enc := json.NewEncoder(&plain)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(secret)
	for _, form := range []string{secret, strings.Trim(string(adBytes(secret)), `"`), strings.Trim(plain.String(), "\"\n")} {
		if strings.Contains(text, form) {
			t.Errorf("the secret is in %s: %.300s", where, text)
			return
		}
	}
}

func TestDEP5_SecretReachesOnlyTheReceiver(t *testing.T) {
	e := newAdEnv(t) // e.hook receives every event and is not the receiver
	e.saveForm(neutralFields)
	reached := 0
	echo := func(a hourglass.DeploymentAnswer, err error) func(context.Context, hourglass.DeploymentCall) (hourglass.DeploymentAnswer, error) {
		return func(_ context.Context, c hourglass.DeploymentCall) (hourglass.DeploymentAnswer, error) {
			if got := c.Request.Answers["access_code"].Secret; got != nil && *got == testSecret {
				reached++
			}
			return a, err
		}
	}
	scripts := []func(context.Context, hourglass.DeploymentCall) (hourglass.DeploymentAnswer, error){
		echo(hourglass.DeploymentAnswer{Accepted: true, Message: testSecret}, nil),
		echo(hourglass.DeploymentAnswer{Message: "Not " + testSecret, Fields: map[string]string{"access_code": testSecret, testSecret: "x"}}, nil),
		echo(hourglass.DeploymentAnswer{}, &hourglass.ReceiverError{Reason: hourglass.ReceiverStatus, HTTPStatus: 500, Detail: testSecret}),
		echo(hourglass.DeploymentAnswer{}, fmt.Errorf("sent %s", testSecret)),
		func(ctx context.Context, c hourglass.DeploymentCall) (hourglass.DeploymentAnswer, error) {
			_, _ = echo(hourglass.DeploymentAnswer{}, nil)(ctx, c)
			panic(testSecret)
		},
	}
	for i, s := range scripts {
		e.receiver.SetScript(s)
		rec := e.send("POST", testRequestPath, testAnswers(testSecret))
		if rec.Code != 200 {
			t.Fatalf("%d: %d %s", i, rec.Code, rec.Body)
		}
		wantNoSecret(t, testSecret, "the answer", rec.Body.String())
	}
	if reached != len(scripts) {
		t.Errorf("the receiver got the secret in %d of %d calls", reached, len(scripts))
	}
	// An event after the calls, so the other hook has been given something.
	setup := e.setup("lab-03", true, nil)
	dev := e.dev("alice")
	uWantOK(t, e.do("POST", fmt.Sprintf("/api/v1/setups/%d/acquire", setup), &dev, true, ""), 201)
	e.flushEvents()
	if len(e.hook.Events()) == 0 {
		t.Fatal("the other hook was given no event")
	}
	wantNoSecret(t, testSecret, "another hook's events", string(adBytes(e.hook.Events())))
	wantNoSecret(t, testSecret, "the log", e.logs.String())
	for table, rows := range e.tableRows() {
		wantNoSecret(t, testSecret, table, strings.Join(rows, "\n"))
	}
	for _, suffix := range []string{"", "-wal"} {
		raw, err := os.ReadFile(e.dbPath + suffix)
		if err != nil && suffix == "" {
			t.Fatal(err)
		}
		wantNoSecret(t, testSecret, "the database file"+suffix, string(raw))
	}
}

// A browser that goes away does not cancel the call, and its row is written.
func TestDEP28_ADisconnectDoesNotCancelTheCall(t *testing.T) {
	e := newAdEnv(t)
	e.saveForm(`[]`)
	gate := make(chan struct{})
	e.receiver.SetCallGate(gate)
	ctx, disconnect := context.WithCancel(uBg)
	req := httptest.NewRequest("POST", testRequestPath, strings.NewReader(`{"answers":{}}`)).WithContext(ctx)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Cookie", auth.SessionCookie+"="+e.adminS.cookie)
	req.Header.Set(auth.CSRFHeader, e.adminS.csrf)
	done := make(chan struct{})
	go func() { defer close(done); e.h.ServeHTTP(httptest.NewRecorder(), req) }()
	for deadline := time.Now().Add(10 * time.Second); len(e.receiver.Calls()) == 0; time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the receiver was not called")
		}
	}
	disconnect()
	select {
	case <-done:
		t.Fatal("the disconnect ended the call")
	case <-time.After(50 * time.Millisecond):
	}
	close(gate)
	<-done
	if c := e.lastCall(); c.Outcome != "accepted" {
		t.Errorf("call %+v, want accepted", c)
	}
}

func TestDEP28_OnlyAnAdminSendsATestRequest(t *testing.T) {
	f := newPermFix(t)
	for _, a := range f.actors {
		t.Run(a.name, func(t *testing.T) {
			before := len(f.receiver.Calls())
			rec := f.send(a, f.probe("sendTestRequest", a, modeDefault))
			called := len(f.receiver.Calls()) - before
			if a.isAdmin() && !a.mustChange {
				if rec.Code != http.StatusOK || called != 1 {
					t.Errorf("admin: %d %s, %d calls", rec.Code, rec.Body, called)
				}
				return
			}
			want := http.StatusForbidden
			if !a.signedIn() {
				want = http.StatusUnauthorized
			}
			if rec.Code != want || called != 0 {
				t.Errorf("%d %s, %d calls; want %d and none", rec.Code, rec.Body, called, want)
			}
		})
	}
}

// D148: a test request leaves one audit entry with who sent it, when and how
// it ended, and no answer, secret or not.
func TestDEP28_ATestRequestIsAudited(t *testing.T) {
	e := newAdEnv(t)
	e.saveForm(neutralFields)
	e.receiver.SetAnswer(hourglass.DeploymentAnswer{Accepted: true, Message: testSecret})
	n := 0
	audited := func(want string) {
		t.Helper()
		uWantOK(t, e.send("POST", testRequestPath, testAnswers(testSecret)), 200)
		rows := e.audits("automation.test_request") // newest first
		if n++; len(rows) != n {
			t.Fatalf("%d audit entries after %d test requests", len(rows), n)
		}
		// Compared whole, so there is no room in it for an answer.
		r := rows[0]
		if r.ActorID == nil || *r.ActorID != e.admin.ID || !r.CreatedAt.Equal(e.clk.Now()) || r.Target != "automation:test_request" ||
			r.BeforeJSON != "" || r.AfterJSON != want {
			t.Errorf("audit entry %+v, want %s", r, want)
		}
		e.clk.Advance(time.Minute)
	}
	audited(`{"outcome":"accepted"}`)
	e.receiver.SetAnswer(hourglass.DeploymentAnswer{Message: "Not " + testSecret, Fields: map[string]string{"build": "latest_passed"}})
	audited(`{"outcome":"refused"}`)
	for _, reason := range []string{hourglass.ReceiverUnreachable, hourglass.ReceiverTimeout, hourglass.ReceiverCertificate, hourglass.ReceiverStatus, hourglass.ReceiverInvalidReply} {
		e.receiver.SetScript(func(context.Context, hourglass.DeploymentCall) (hourglass.DeploymentAnswer, error) {
			return hourglass.DeploymentAnswer{}, &hourglass.ReceiverError{Reason: reason, HTTPStatus: 502, Detail: testSecret}
		})
		audited(`{"outcome":"not_delivered","reason":"` + reason + `"}`)
	}
	// One that was never sent is not a test request.
	adErr(t, e.send("POST", testRequestPath, `{"answers":{}}`), 400, apierr.Validation)
	if rows := e.audits("automation.test_request"); len(rows) != n {
		t.Errorf("%d audit entries, want %d", len(rows), n)
	}
}
