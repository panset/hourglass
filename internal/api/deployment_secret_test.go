// SPDX-License-Identifier: MIT

package api

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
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
	"github.com/panset/hourglass/pkg/hourglass"
)

// farEnd is an integration service over HTTP that keeps what it was sent, and
// the receiver that calls it. The receiver is a careless one: what came back
// is in the detail of its errors.
type farEnd struct {
	url    string
	mu     sync.Mutex
	bodies [][]byte
	answer func(w http.ResponseWriter, body []byte)
}

func (f *farEnd) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	f.mu.Lock()
	f.bodies = append(f.bodies, body)
	answer := f.answer
	f.mu.Unlock()
	answer(w, body)
}

func (f *farEnd) set(answer func(w http.ResponseWriter, body []byte)) {
	f.mu.Lock()
	f.answer = answer
	f.mu.Unlock()
}

func (f *farEnd) got() [][]byte { f.mu.Lock(); defer f.mu.Unlock(); return slices.Clone(f.bodies) }

func (f *farEnd) ask(ctx context.Context, call hourglass.DeploymentCall) (a hourglass.DeploymentAnswer, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, f.url, bytes.NewReader(adBytes(call)))
	if err != nil {
		return a, err
	}
	client := http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Do(req)
	if err != nil {
		return a, &hourglass.ReceiverError{Reason: hourglass.ReceiverUnreachable, Detail: fmt.Sprintf("%v after sending %s", err, adBytes(call))}
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return a, &hourglass.ReceiverError{Reason: hourglass.ReceiverStatus, HTTPStatus: resp.StatusCode, Detail: fmt.Sprint(resp.Header, string(raw))}
	}
	reply := struct {
		Accepted *bool
		Message  string
		Fields   map[string]string
	}{}
	if json.Unmarshal(raw, &reply) != nil || reply.Accepted == nil {
		return a, &hourglass.ReceiverError{Reason: hourglass.ReceiverInvalidReply, Detail: string(raw)}
	}
	return hourglass.DeploymentAnswer{Accepted: *reply.Accepted, Message: reply.Message, Fields: reply.Fields}, nil
}

// pieces are the runs of six letters and digits in a secret. No escaping, once
// or twice, changes them, and a part left by a cut still has some.
func pieces(secret string) (out []string) {
	for _, run := range strings.FieldsFunc(secret, func(r rune) bool { return strings.ContainsRune(`&<"`, r) }) {
		for i := 0; i+6 <= len(run); i++ {
			out = append(out, run[i:i+6])
		}
	}
	return out
}

// DEP-5: the secret reaches the receiver and nothing else, whatever the
// receiver does with it: every response, every read route, every column of
// every table, the bytes of the database files, the log, and what another
// hook is given.
func TestDEP5_SecretValueAppearsNowhere(t *testing.T) {
	for name, secret := range map[string]string{
		"escaped characters": `Zq7Wx4Kv&<"Tb6Yc2Hd`,
		// Echoed after 480 characters, it straddles the cut at 500.
		"straddles the cut": `Lq8ZtN5s&Gw3RkP9f<Hy6VbJ2m"Xc4DnT7u&Qe9SaM3r<Bk5WzF8g`,
	} {
		t.Run(name, func(t *testing.T) { secretAppearsNowhere(t, secret) })
	}
}

func secretAppearsNowhere(t *testing.T, secret string) {
	e := newDepEnv(t) // e.hook gets every event and is not the receiver
	service := &farEnd{}
	srv := httptest.NewServer(service)
	t.Cleanup(srv.Close)
	service.url = srv.URL
	e.receiver.SetScript(service.ask)

	seen := 0
	look := func(where, text string) {
		t.Helper()
		seen++
		for _, p := range pieces(secret) {
			if i := strings.Index(text, p); i >= 0 {
				t.Fatalf("part of the secret is in %s: %.300s", where, text[max(0, i-100):])
			}
		}
	}
	lookAt := func(where string, rec *httptest.ResponseRecorder, status int) *httptest.ResponseRecorder {
		t.Helper()
		if rec.Code != status {
			t.Errorf("%s: status %d, want %d: %.300s", where, rec.Code, status, rec.Body)
		}
		look(where, rec.Body.String()+fmt.Sprint(rec.Header()))
		return rec
	}
	secretly := mods{"answers": mods{"channel": mods{"choice": "stable"}, "build": mods{"text": "4711"}, "access_code": mods{"secret": secret}}}
	reply := func(status int, doc func(body []byte) string) func(http.ResponseWriter, []byte) {
		return func(w http.ResponseWriter, body []byte) { w.WriteHeader(status); _, _ = io.WriteString(w, doc(body)) }
	}
	accept := reply(200, func([]byte) string { return string(adBytes(mods{"accepted": true, "message": secret})) })
	filler := strings.Repeat("x", 480)
	misbehave := []struct {
		name   string
		status int
		answer func(http.ResponseWriter, []byte)
	}{
		{"refused, echoed in the message and a field", 409, reply(200, func([]byte) string {
			return string(adBytes(mods{"accepted": false, "message": "Not " + secret, "fields": mods{"access_code": "Wrong: " + secret, secret: "x"}}))
		})},
		{"refused, echoed across the cut", 409, reply(200, func([]byte) string {
			return string(adBytes(mods{"accepted": false, "message": filler + secret, "fields": mods{"access_code": filler + secret}}))
		})},
		{"refused, echoed as JSON escapes it", 409, reply(200, func(body []byte) string {
			return string(adBytes(mods{"accepted": false, "message": string(body), "fields": mods{"build": string(adBytes(secret))}}))
		})},
		{"a failure that echoes the request", 409, reply(500, func(body []byte) string { return string(body) })},
		{"a malformed reply that echoes the request", 409, reply(200, func(body []byte) string { return string(body) })},
		{"a redirect that carries it", 409, func(w http.ResponseWriter, body []byte) {
			w.Header().Set("Location", srv.URL+"/?q="+strings.Trim(string(adBytes(secret)), `"`))
			w.WriteHeader(307)
		}},
		{"no answer", 409, func(http.ResponseWriter, []byte) { panic(http.ErrAbortHandler) }},
	}
	reached := 0
	for _, c := range misbehave {
		service.set(c.answer)
		lookAt(c.name, e.submit(&e.alice, e.deploy(secretly)), c.status)
		lookAt("a test request: "+c.name, e.send("POST", testRequestPath, string(adBytes(secretly))), 200)
		reached += 2
	}
	service.set(accept)
	first := idOf(uObj(t, lookAt("an accepted deploy", e.submit(&e.alice, e.deploy(secretly, e.in(time.Hour))), 201)))
	second := idOf(uObj(t, lookAt("a change", e.submit(&e.alice, e.deploy(secretly, e.in(2*time.Hour), mods{"replaces": first})), 201)))
	service.set(misbehave[0].answer)
	lookAt("a refused change", e.submit(&e.alice, e.deploy(secretly, e.in(3*time.Hour), mods{"replaces": second})), 409)
	lookAt("an accepted test request", e.send("POST", testRequestPath, string(adBytes(secretly))), 200)
	reached += 4

	// Accepted and not stored: the event is built from the request itself.
	service.set(func(w http.ResponseWriter, body []byte) {
		e.clk.Advance(2 * time.Hour)
		e.makeDue()
		accept(w, body)
	})
	lookAt("a late accept", e.submit(&e.alice, e.deploy(secretly, e.in(3*time.Hour), mods{"replaces": second})), 409)
	reached++

	lookAt("an admin's cancel", e.send("POST", requestPath(second)+"/cancel", `{"reason":"The lab moves today."}`), 200)

	// Refused here, so the service is not asked: the secret in every wrong place.
	for where, m := range map[string]mods{
		"an unknown field":     {"answers": mods{secret: mods{"text": "x"}}},
		"an unknown member":    {secret: "x"},
		"another answer":       {"answers": mods{"channel": mods{"choice": secret}, "build": mods{"text": "4711"}}},
		"the wrong member":     {"answers": mods{"channel": mods{"choice": "stable"}, "build": mods{"secret": secret}}},
		"an answer's member":   {"answers": mods{"access_code": mods{secret: "x"}}},
		"the time":             {"run_at": secret},
		"the action":           {"action": secret},
		"the hold":             {"hold_id": secret},
		"the answers":          {"answers": secret},
		"the released setting": {"release_when_deleted": secret},
	} {
		lookAt("the secret as "+where, e.submit(&e.alice, e.deploy(secretly, m)), 400)
	}
	lookAt("a test request: the secret as an unknown member", e.send("POST", testRequestPath, string(adBytes(mods{"answers": mods{}, secret: "x"}))), 400)
	lookAt("a broken body", e.submit(&e.alice, `{"answers":{"access_code":{"secret":`+string(adBytes(secret))), 400)

	got := 0
	for _, body := range service.got() {
		var call hourglass.DeploymentCall
		if json.Unmarshal(body, &call) == nil && call.Request.Answers["access_code"].Secret != nil && *call.Request.Answers["access_code"].Secret == secret {
			got++
		}
	}
	if got != reached {
		t.Fatalf("the service got the secret in %d requests, want %d", got, reached)
	}

	// Every read route, as the holder, an admin and a service, for each stored id.
	e.flushEvents()
	svc := e.mintServiceAccount("reader", append(allScopes(), deployments.ScopeRequestsRead)...).token
	for _, r := range Routes() {
		if r.Method != "GET" {
			continue
		}
		for _, id := range []int64{first, second, e.lab, e.h.ID} {
			path := strings.ReplaceAll(r.Pattern, "{id}", fmt.Sprint(id))
			for _, s := range []*adSess{&e.alice, &e.adminS} {
				look(path, e.do("GET", path, s, false, "").Body.String())
			}
			look(path, e.serveService("GET", path, svc, "").Body.String())
		}
	}
	if evs := e.hook.EventsOfType(hourglass.EventDeploymentRequestCancelled); len(evs) != 3 {
		t.Fatalf("the other hook was given %d cancelled events, want 3", len(evs))
	}
	for _, ev := range e.hook.Events() {
		look("another hook's "+ev.Type, string(adBytes(ev))+fmt.Sprintf("%+v", ev))
	}
	look("the log", e.logs.String())
	rows := 0
	for table, list := range e.tableRows() {
		rows += len(list)
		look(table, strings.Join(list, "\n"))
	}
	if len(e.requests()) != 2 || len(e.calls()) < reached || rows == 0 {
		t.Fatalf("requests %q, calls %q: the search looked at too little", e.requests(), e.calls())
	}
	for _, suffix := range []string{"", "-wal", "-shm"} {
		raw, err := os.ReadFile(e.dbPath + suffix)
		if err != nil {
			t.Fatal(err)
		}
		look("the database file"+suffix, string(raw))
	}
	t.Logf("looked in %d places", seen)
}

// D147: a refusal that holds the secret in a form no redaction knows leaves it
// in no stored row. The person who typed it still gets the service's words.
func TestDEP5_RefusalTextIsNotStored(t *testing.T) {
	const secret = `Zq7Wx4Kv&<"Tb6Yc2Hd`
	reversed := []byte(secret)
	slices.Reverse(reversed)
	for name, changed := range map[string]string{
		"reversed": string(reversed),
		"base64":   base64.StdEncoding.EncodeToString([]byte(secret)),
	} {
		t.Run(name, func(t *testing.T) {
			e := newDepEnv(t)
			scheduled := e.submitted(e.deploy(e.in(time.Hour)))
			said := "Wrong code " + changed
			e.receiver.SetAnswer(hourglass.DeploymentAnswer{Message: said, Fields: map[string]string{"access_code": said}})
			secretly := mods{"answers": mods{"channel": mods{"choice": "stable"}, "build": mods{"text": "4711"}, "access_code": mods{"secret": secret}}}
			for _, m := range []mods{{"replaces": scheduled}, nil} {
				if m == nil {
					uWantOK(t, e.cancel(&e.alice, scheduled, ""), 200)
				}
				rec := e.submit(&e.alice, e.deploy(secretly, e.in(2*time.Hour), m))
				if _, msg := adErr(t, rec, 409, apierr.DeploymentRefused); msg != said {
					t.Errorf("the holder reads %q, want %q", msg, said)
				}
				if d := detailsOf(t, rec); !reflect.DeepEqual(d, ujobj{"fields": ujobj{"access_code": said}}) {
					t.Errorf("the holder reads details %v", d)
				}
			}
			got := uWantOK(t, e.send("POST", testRequestPath, string(adBytes(secretly))), 200)
			if got["outcome"] != "refused" || got["message"] != said || !reflect.DeepEqual(got["fields"], any(ujobj{"access_code": said})) {
				t.Errorf("the admin reads %v", got)
			}
			wantList(t, "calls", e.calls(), "submit 1 accepted", "change 2 refused", "submit 3 refused", "test - refused")
			for _, c := range adArr(t, uWantOK(t, e.get(automationPath), 200), "calls") {
				if m := c.(ujobj)["message"]; m != nil {
					t.Errorf("a call is shown with the message %v", m)
				}
			}
			e.flushEvents()
			for table, rows := range e.tableRows() {
				for _, row := range rows {
					if strings.Contains(row, changed) || strings.Contains(row, "Wrong code") {
						t.Errorf("the refusal's text is in %s: %s", table, row)
					}
				}
			}
			if log := e.logs.String(); strings.Contains(log, "Wrong code") {
				t.Errorf("the refusal's text is in the log: %s", log)
			}
		})
	}
}
