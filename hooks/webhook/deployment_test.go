// SPDX-License-Identifier: MIT

package webhook

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/panset/hourglass/internal/deployform"
	"github.com/panset/hourglass/internal/deployments"
	"github.com/panset/hourglass/internal/store"
	"github.com/panset/hourglass/pkg/hourglass"
	"github.com/panset/hourglass/pkg/hourglasstest"
)

const answerSecret = `Zq7&Wx<Kv"Jm9`

func newReceiver(t *testing.T, cfg map[string]any) deployments.Receiver {
	t.Helper()
	cfg["deployment_requests"] = true
	r, ok := newHook(t, cfg).(deployments.Receiver)
	if !ok {
		t.Fatal("a hook with deployment_requests: true is not a receiver")
	}
	return r
}

func ptr[T any](v T) *T { return &v }

func sampleCall() hourglass.DeploymentCall {
	runAt := time.Date(2026, 1, 3, 16, 0, 0, 0, time.FixedZone("x", 3600))
	return hourglass.DeploymentCall{Time: ts,
		Request: hourglass.DeploymentRequest{ID: 41, Replaces: ptr(int64(40)), Action: hourglass.DeploymentDeploy, RunAt: &runAt,
			Answers: map[string]hourglass.FieldAnswer{"channel": {Choice: ptr("next")}, "build": {Preset: ptr("latest_passed")},
				"note": {Text: ptr("latest_passed")}, "access_code": {Secret: ptr(answerSecret)}, "keep_logs": {Checked: ptr(false)}}},
		User:  &hourglass.User{ID: 2, Username: "alice", Email: "alice@example.test", Name: "Alice Example", Roles: []string{"developer"}},
		Setup: &hourglass.Setup{Name: "lab-03", Labels: map[string]string{"tier": "gold"}, Details: json.RawMessage(`{"note":"sample"}`)},
		Hold:  &hourglass.Hold{ID: 7, SetupName: "lab-03", UserID: 2, AcquiredAt: ts}}
}

// wantBody asserts one signed POST whose body is the JSON want.
func wantBody(t *testing.T, rec *recorder, key, want string) {
	t.Helper()
	if rec.count() != 1 {
		t.Fatalf("%d requests, want 1", rec.count())
	}
	got := rec.reqs[0]
	mac := hmac.New(sha256.New, []byte(key))
	mac.Write(got.body)
	for h, v := range map[string]string{"Content-Type": "application/json", "X-Hourglass-Event": "deployment_request.submit",
		"X-Hourglass-Signature": "sha256=" + hex.EncodeToString(mac.Sum(nil))} {
		if got.header.Get(h) != v {
			t.Errorf("%s = %q, want %q", h, got.header.Get(h), v)
		}
	}
	var g, w any
	if err := json.Unmarshal(got.body, &g); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(want), &w); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(g, w) {
		t.Errorf("body %s\nwant %s", got.body, want)
	}
}

func TestDEP21_SubmitBodyAndSignature(t *testing.T) {
	rec := &recorder{}
	srv := httptest.NewServer(rec.handler(200, `{"accepted":true}`))
	defer srv.Close()
	a, err := newReceiver(t, map[string]any{"url": srv.URL, "secret": "s3cret"}).ReceiveDeploymentRequest(context.Background(), sampleCall())
	if err != nil || !a.Accepted {
		t.Fatalf("%+v, %v; want accepted", a, err)
	}
	wantBody(t, rec, "s3cret", `{"type":"deployment_request.submit","time":"2026-01-02T03:04:05.000Z","test":false,
		"request":{"id":41,"replaces":40,"action":"deploy","run_at":"2026-01-03T15:00:00.000Z","release_when_deleted":false,
			"answers":{"channel":{"choice":"next"},"build":{"preset":"latest_passed"},"note":{"text":"latest_passed"},
				"access_code":{"secret":"Zq7&Wx<Kv\"Jm9"},"keep_logs":{"checked":false}}},
		"user":{"id":2,"username":"alice","email":"alice@example.test","name":"Alice Example","roles":["developer"]},
		"setup":{"name":"lab-03","labels":{"tier":"gold"},"details":{"note":"sample"}},
		"hold":{"id":7,"setup":"lab-03","user_id":2,"acquired_at":"2026-01-02T03:04:05Z","metering_started_at":null,
			"deployed_at":null,"release_requested_at":null,"released_at":null}}`)
}

func TestDEP21_TestRequestIsMarked(t *testing.T) {
	rec := &recorder{}
	srv := httptest.NewServer(rec.handler(200, `{"accepted":true}`))
	defer srv.Close()
	if _, err := newReceiver(t, map[string]any{"url": srv.URL, "secret": "s3cret"}).ReceiveDeploymentRequest(context.Background(),
		hourglass.DeploymentCall{Test: true, Time: ts, Request: hourglass.DeploymentRequest{Action: hourglass.DeploymentDeploy}}); err != nil {
		t.Fatal(err)
	}
	wantBody(t, rec, "s3cret", `{"type":"deployment_request.submit","time":"2026-01-02T03:04:05.000Z","test":true,
		"request":{"id":0,"replaces":null,"action":"deploy","run_at":null,"release_when_deleted":false,"answers":{}},
		"user":null,"setup":null,"hold":null}`)
}

func TestDEP21_ReceiverConforms(t *testing.T) {
	for name, h := range map[string]http.HandlerFunc{
		"accepts": (&recorder{}).handler(200, `{"accepted":true}`),
		"fails":   (&recorder{}).handler(500, answerSecret),
	} {
		t.Run(name, func(t *testing.T) {
			srv := httptest.NewServer(h)
			defer srv.Close()
			newRec := func() deployments.Receiver { return newReceiver(t, map[string]any{"url": srv.URL}) }
			hourglasstest.TestHook(t, func() hourglass.Hook { return newRec() })
			hourglasstest.TestDeploymentReceiver(t, func() hourglass.DeploymentReceiver { return newRec() })
		})
	}
}

func TestDEP21_OnlyAMarkedHookIsAReceiver(t *testing.T) {
	for _, cfg := range []map[string]any{{"url": "http://x.test"}, {"url": "http://x.test", "deployment_requests": false}} {
		if _, ok := newHook(t, cfg).(hourglass.DeploymentReceiver); ok {
			t.Errorf("%v gives a receiver", cfg)
		}
	}
}

// echoes answers like handler, and repeats the whole request in the reply.
func echoes(status int, before, after string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		w.WriteHeader(status)
		_, _ = io.WriteString(w, before+string(b)+after)
	}
}

func TestDEP28_OutcomesAcceptedRefusedAndEachNotDeliveredReason(t *testing.T) {
	refusal := hourglass.DeploymentAnswer{Message: "Build 12 has not passed checks.", Fields: map[string]string{"build": "Not this one."}}
	hang := make(chan struct{})
	defer close(hang)
	for _, c := range []struct {
		name    string
		handler http.HandlerFunc
		want    hourglass.DeploymentAnswer
		reason  string // empty: a decision
		status  int
	}{
		{"accepted", (&recorder{}).handler(200, `{"accepted": true}`), hourglass.DeploymentAnswer{Accepted: true}, "", 0},
		{"accepted with members of its own", (&recorder{}).handler(202, `{"accepted": true, "job": 9}`), hourglass.DeploymentAnswer{Accepted: true}, "", 0},
		{"refused", (&recorder{}).handler(200, `{"accepted":false,"message":"Build 12 has not passed checks.","fields":{"build":"Not this one."}}`), refusal, "", 0},
		{"refused without a word", (&recorder{}).handler(200, `{"accepted":false}`), hourglass.DeploymentAnswer{}, "", 0},
		{"a plain 200", (&recorder{}).handler(200, ``), refusal, "invalid_reply", 0},
		{"a 204", (&recorder{}).handler(204, ``), refusal, "invalid_reply", 0},
		{"a page", (&recorder{}).handler(200, `<html>ok</html>`), refusal, "invalid_reply", 0},
		{"JSON without a decision", (&recorder{}).handler(200, `{"status":"ok"}`), refusal, "invalid_reply", 0},
		{"a null decision", (&recorder{}).handler(200, `{"accepted":null}`), refusal, "invalid_reply", 0},
		{"a decision that is text", (&recorder{}).handler(200, `{"accepted":"true"}`), refusal, "invalid_reply", 0},
		{"two documents", echoes(200, `{"accepted":true}`, ``), refusal, "invalid_reply", 0},
		{"a broken document around the request", echoes(200, `{"accepted":false,"message":`, `,`), refusal, "invalid_reply", 0},
		{"a reply of 1 MiB", (&recorder{}).handler(200, `{"accepted":true,"message":"`+strings.Repeat("x", 1<<20)+`"}`), refusal, "invalid_reply", 0},
		{"a decision and 1 MiB of space", (&recorder{}).handler(200, `{"accepted":true}`+strings.Repeat(" ", 1<<20)), refusal, "invalid_reply", 0},
		{"a 502 that repeats the request", echoes(502, "bad gateway: ", ""), refusal, "status", 502},
		{"a 400 with a decision", (&recorder{}).handler(400, `{"accepted":true}`), refusal, "status", 400},
		{"a redirect", func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/other", 307) }, refusal, "status", 307},
		{"no answer", func(http.ResponseWriter, *http.Request) { <-hang }, refusal, "timeout", 0},
		{"an answer that stops half way", func(w http.ResponseWriter, _ *http.Request) {
			_, _ = io.WriteString(w, `{"accepted":`)
			w.(http.Flusher).Flush()
			<-hang
		}, refusal, "timeout", 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			srv := httptest.NewServer(c.handler)
			t.Cleanup(srv.CloseClientConnections)
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			if c.reason == "timeout" {
				ctx, cancel = context.WithTimeout(context.Background(), 200*time.Millisecond)
			}
			defer cancel()
			a, err := newReceiver(t, map[string]any{"url": srv.URL}).ReceiveDeploymentRequest(ctx, sampleCall())
			if c.reason != "" {
				wantReason(t, err, c.reason, c.status)
			} else if err != nil || !reflect.DeepEqual(a, c.want) {
				t.Errorf("%+v, %v; want %+v", a, err, c.want)
			}
		})
	}
	t.Run("unreachable", func(t *testing.T) {
		srv := httptest.NewServer(http.NotFoundHandler())
		srv.Close()
		_, err := newReceiver(t, map[string]any{"url": srv.URL}).ReceiveDeploymentRequest(context.Background(), sampleCall())
		wantReason(t, err, "unreachable", 0)
	})
	t.Run("certificate", func(t *testing.T) {
		srv := httptest.NewUnstartedServer((&recorder{}).handler(200, `{"accepted":true}`))
		srv.Config.ErrorLog = slog.NewLogLogger(slog.DiscardHandler, slog.LevelError)
		srv.StartTLS()
		defer srv.Close()
		_, err := newReceiver(t, map[string]any{"url": srv.URL}).ReceiveDeploymentRequest(context.Background(), sampleCall())
		wantReason(t, err, "certificate", 0)
	})
}

// wantReason asserts the whole error, so nothing of the far end can be in it.
func wantReason(t *testing.T, err error, reason string, status int) {
	t.Helper()
	var re *hourglass.ReceiverError
	if !errors.As(err, &re) || *re != (hourglass.ReceiverError{Reason: reason, HTTPStatus: status}) {
		t.Errorf("err = %#v, want reason %s, status %d and no detail", err, reason, status)
	}
}

// The signing secret is no answer of the request, so the core does not know it.
func TestDEP5_SigningSecretInAReplyIsWithheld(t *testing.T) {
	srv := httptest.NewServer((&recorder{}).handler(200, `{"accepted":false,"message":"key s3cret-key","fields":{"build":"s3cret-key","channel":"no"}}`))
	defer srv.Close()
	a, err := newReceiver(t, map[string]any{"url": srv.URL, "secret": "s3cret-key"}).ReceiveDeploymentRequest(context.Background(), sampleCall())
	want := hourglass.DeploymentAnswer{Message: "[redacted]", Fields: map[string]string{"build": "[redacted]", "channel": "no"}}
	if err != nil || !reflect.DeepEqual(a, want) {
		t.Errorf("%+v, %v; want %+v", a, err, want)
	}
}

// The whole call path over HTTP: whatever the service repeats, the result, the
// stored call and the log hold no part of the secret.
func TestDEP5_NothingTheServiceRepeatsLeavesTheCallPath(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "w.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	form := deployform.Form{Fields: []deployform.Field{{Key: "build", Type: deployform.TypeText}, {Key: "access_code", Type: deployform.TypeSecret}}}
	quoted, _ := json.Marshal("no: " + answerSecret)
	refusal := `{"accepted":false,"message":` + string(quoted) + `,"fields":{"access_code":` + string(quoted) + `}}`
	for _, c := range []struct {
		name            string
		handler         http.HandlerFunc
		outcome, stored string
	}{
		{"a refusal", (&recorder{}).handler(200, refusal), "refused", "no: [redacted]"},
		{"a 502", echoes(502, "", ""), "not_delivered", "HTTP 502"},
		{"a malformed reply", echoes(200, "", "}"), "not_delivered", ""},
		{"the request as the reply", echoes(200, "", ""), "not_delivered", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			srv := httptest.NewServer(c.handler)
			defer srv.Close()
			var logs strings.Builder
			svc := deployments.New(deployments.Deps{Store: st, Receiver: newReceiver(t, map[string]any{"url": srv.URL, "secret": "k"}),
				Clock: hourglasstest.NewFakeClock(ts), Logger: slog.New(slog.NewJSONHandler(&logs, nil))})
			defer svc.Close()
			call := sampleCall()
			call.User = nil // the row references the users table
			res := svc.Call(store.DeploymentCallSubmit, call, form)
			rows, err := st.ListDeploymentCalls(context.Background(), 1)
			if err != nil || len(rows) != 1 {
				t.Fatal(rows, err)
			}
			if res.Outcome != c.outcome || rows[0].Message != c.stored {
				t.Errorf("outcome %q, stored %q; want %q and %q", res.Outcome, rows[0].Message, c.outcome, c.stored)
			}
			seen, _ := json.Marshal([]any{res, rows[0], logs.String()})
			for _, part := range []string{"Zq7", "Wx", "Jm9"} {
				if strings.Contains(string(seen), part) {
					t.Errorf("%q of the secret is in %s", part, seen)
				}
			}
		})
	}
}

// The two events about deployment requests reach a receiver whatever its types
// filter says, and a failed one says nothing of the far end.
func TestDEP21_ReceiverAlwaysGetsTheDeploymentEvents(t *testing.T) {
	for _, typ := range []string{"deployment_request.due", "deployment_request.cancelled"} {
		rec := &recorder{}
		srv := httptest.NewServer(rec.handler(500, "kept: "+answerSecret))
		defer srv.Close()
		cfg := map[string]any{"url": srv.URL, "types": []string{"hold.released"}}
		if err := newHook(t, cfg).Handle(context.Background(), hourglass.Event{Type: typ, Time: ts}); err != nil || rec.count() != 0 {
			t.Errorf("%s: a hook that is no receiver was sent %d, %v", typ, rec.count(), err)
		}
		r := newReceiver(t, cfg)
		if err := r.Handle(context.Background(), hourglass.Event{Type: hourglass.EventHoldAcquired, Time: ts}); err != nil || rec.count() != 0 {
			t.Errorf("the filter does not hold for other events: %d, %v", rec.count(), err)
		}
		err := r.Handle(context.Background(), hourglass.Event{Type: typ, Time: ts})
		if err == nil || err.Error() != "webhook: endpoint returned status 500" || rec.count() != 1 {
			t.Errorf("%s: %d requests, err %v", typ, rec.count(), err)
		}
	}
}
