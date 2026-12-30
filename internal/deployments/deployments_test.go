// SPDX-License-Identifier: MIT

package deployments

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/panset/hourglass/internal/deployform"
	"github.com/panset/hourglass/internal/store"
	"github.com/panset/hourglass/pkg/hourglass"
	"github.com/panset/hourglass/pkg/hourglasstest"
)

var bg = context.Background()

type logBuf struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *logBuf) Write(p []byte) (int, error) { l.mu.Lock(); defer l.mu.Unlock(); return l.b.Write(p) }
func (l *logBuf) String() string              { l.mu.Lock(); defer l.mu.Unlock(); return l.b.String() }

type env struct {
	t    *testing.T
	st   *store.Store
	recv *hourglasstest.FakeReceiver
	svc  *Service
	logs *logBuf
}

func newEnv(t *testing.T, timeout time.Duration) *env {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "d.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	e := &env{t: t, st: st, recv: hourglasstest.NewFakeReceiver(), logs: &logBuf{}}
	e.svc = New(Deps{Store: st, Receiver: e.recv, Clock: hourglasstest.NewFakeClock(hourglasstest.DefaultTime),
		Logger: slog.New(slog.NewJSONHandler(e.logs, nil)), Timeout: timeout})
	t.Cleanup(e.svc.Close)
	return e
}

func (e *env) lastRow() store.DeploymentCall {
	e.t.Helper()
	rows, err := e.st.ListDeploymentCalls(bg, 1)
	if err != nil || len(rows) != 1 {
		e.t.Fatalf("rows %v, %v", rows, err)
	}
	return rows[0]
}

var twoFields = deployform.Form{Fields: []deployform.Field{
	{Key: "build", Label: "Build", Type: deployform.TypeText},
	{Key: "access_code", Label: "Access code", Type: deployform.TypeSecret}}}

// submit is a submit's call with these secrets, each under its own key.
func submit(id int64, secrets ...string) hourglass.DeploymentCall {
	c := hourglass.DeploymentCall{Request: hourglass.DeploymentRequest{ID: id, Action: hourglass.DeploymentDeploy,
		Answers: map[string]hourglass.FieldAnswer{}}, Setup: &hourglass.Setup{Name: "lab-03"}}
	for i, s := range secrets {
		c.Request.Answers[fmt.Sprintf("access_code_%d", i)] = hourglass.FieldAnswer{Secret: &s}
	}
	return c
}

// wantNowhere asserts that no part of the secret of 4 characters or more is in
// the result, the call's row or the log.
func (e *env) wantNowhere(secret string, res Result) {
	e.t.Helper()
	seen := fmt.Sprintf("%+v\n%+v\n%s", res, e.lastRow(), e.logs)
	for i := 0; i+4 <= len(secret); i++ {
		if strings.Contains(seen, secret[i:i+4]) {
			e.t.Errorf("%q of the secret %q is in %s", secret[i:i+4], secret, seen)
			return
		}
	}
}

func TestDEP5_ReceiverEchoIsRedacted(t *testing.T) {
	const secret = `Zq7&Wx<Kv"Jm9`
	jsonForm, _ := json.Marshal(secret)
	long := strings.Repeat("Zq7&Wx<Kv\"Jm", 40)[:460]
	filler := strings.Repeat("e", 2*MaxMessage)
	for _, c := range []struct {
		name, secret, echo, want string
	}{
		{"whole", secret, "The code " + secret + " is wrong.", "The code [redacted] is wrong."},
		{"twice", secret, secret + " and " + secret, "[redacted] and [redacted]"},
		{"JSON-escaped", secret, "Got " + string(jsonForm), `Got "[redacted]"`},
		{"HTML-escaped", secret, "Got Zq7&amp;Wx&lt;Kv&quot;Jm9", "Got [redacted]"},
		{"URL-escaped", secret, "Got code=Zq7%26Wx%3CKv%22Jm9", "Got code=[redacted]"},
		{"without the space around it", "  " + secret + " ", "Got '" + secret + "'", "Got '[redacted]'"},
		{"alone", secret, secret, "[redacted]"},
	} {
		t.Run(c.name, func(t *testing.T) {
			e := newEnv(t, time.Minute)
			e.recv.SetAnswer(hourglass.DeploymentAnswer{Message: c.echo,
				Fields: map[string]string{"access_code": c.echo, "build": "Not this one.", c.secret: "x"}})
			res := e.svc.Call(store.DeploymentCallSubmit, submit(1, c.secret), twoFields)
			if want := map[string]string{"access_code": c.want, "build": "Not this one."}; res.Outcome != "refused" ||
				res.Message != c.want || !reflect.DeepEqual(res.Fields, want) {
				t.Errorf("got %+v, want message %q and fields %v", res, c.want, want)
			}
			if row := e.lastRow(); row.Message != c.want {
				t.Errorf("stored message %q, want %q", row.Message, c.want)
			}
			e.wantNowhere(strings.TrimSpace(c.secret), res)
		})
	}
	// A secret at every place around either cut leaves nothing before it.
	t.Run("across the cut", func(t *testing.T) {
		for _, s := range []string{secret, long} {
			e := newEnv(t, time.Minute)
			for _, limit := range []int{maxLogged, MaxMessage} {
				for _, off := range []int{limit - len(s), limit - len(s) + 1, limit - 5, limit - 1, limit} {
					if off < 0 {
						continue
					}
					echo := filler[:off] + s + filler
					e.recv.SetAnswer(hourglass.DeploymentAnswer{Message: echo, Fields: map[string]string{"build": echo}})
					res := e.svc.Call(store.DeploymentCallSubmit, submit(1, s), twoFields)
					if len(res.Message) != MaxMessage || len(res.Fields["build"]) != MaxMessage || len(e.lastRow().Message) != maxLogged {
						t.Errorf("lengths %d, %d and %d", len(res.Message), len(res.Fields["build"]), len(e.lastRow().Message))
					}
					e.wantNowhere(s, res)
				}
			}
		}
	})
	// Two secrets that overlap in the text leave no part of either, whichever
	// is looked for first.
	t.Run("two that overlap", func(t *testing.T) {
		for _, pair := range [][2]string{{"abcdEFGH", "EFGHijkl"}, {"abcdEFGHijkl", "dEFG"}, {"dEFG", "abcdEFGHijkl"}} {
			e := newEnv(t, time.Minute)
			e.recv.SetAnswer(hourglass.DeploymentAnswer{Message: "x abcdEFGHijkl y"})
			if res := e.svc.Call(store.DeploymentCallSubmit, submit(1, pair[0], pair[1]), twoFields); res.Message != "x [redacted] y" {
				t.Errorf("%v: %q", pair, res.Message)
			}
		}
	})
	// What the service did not write in a decision is never used.
	t.Run("errors and a panic", func(t *testing.T) {
		for name, script := range map[string]func() (hourglass.DeploymentAnswer, error){
			"a plain error": func() (a hourglass.DeploymentAnswer, err error) { return a, errors.New("body: " + secret) },
			"a detail": func() (a hourglass.DeploymentAnswer, err error) {
				return a, &hourglass.ReceiverError{Reason: hourglass.ReceiverStatus, HTTPStatus: 500, Detail: secret}
			},
			"a reason": func() (a hourglass.DeploymentAnswer, err error) {
				return a, &hourglass.ReceiverError{Reason: secret, HTTPStatus: 500}
			},
			"an answer beside an error": func() (hourglass.DeploymentAnswer, error) {
				return hourglass.DeploymentAnswer{Accepted: true, Message: secret}, errors.New("x")
			},
			"a panic": func() (hourglass.DeploymentAnswer, error) { panic(secret) },
			"an accepted reply": func() (hourglass.DeploymentAnswer, error) {
				return hourglass.DeploymentAnswer{Accepted: true, Message: secret}, nil
			},
		} {
			t.Run(name, func(t *testing.T) {
				e := newEnv(t, time.Minute)
				e.recv.SetScript(func(context.Context, hourglass.DeploymentCall) (hourglass.DeploymentAnswer, error) { return script() })
				res := e.svc.Call(store.DeploymentCallSubmit, submit(1, secret), twoFields)
				if want := map[bool]string{true: "accepted", false: "not_delivered"}[name == "an accepted reply"]; res.Outcome != want {
					t.Errorf("outcome %q, want %q", res.Outcome, want)
				}
				if res.Message != "" || res.Fields != nil {
					t.Errorf("texts of the receiver were used: %+v", res)
				}
				e.wantNowhere(secret, res)
			})
		}
	})
}

// Every attempt leaves a row with its id, whatever its outcome.
func TestCallLogsEveryAttempt(t *testing.T) {
	e := newEnv(t, time.Minute)
	u, err := e.st.CreateOIDCUser(bg, "alice", "alice@example.test", "Alice Example", hourglasstest.DefaultTime)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		kind, action string
		answer       hourglass.DeploymentAnswer
		err          error
		want         store.DeploymentCall
	}{
		{"submit", "deploy", hourglass.DeploymentAnswer{Accepted: true}, nil, store.DeploymentCall{Outcome: "accepted"}},
		{"change", "deploy", hourglass.DeploymentAnswer{}, nil, store.DeploymentCall{Outcome: "refused", Message: refusedMessage}},
		{"submit", "undeploy", hourglass.DeploymentAnswer{}, &hourglass.ReceiverError{Reason: hourglass.ReceiverUnreachable},
			store.DeploymentCall{Outcome: "not_delivered", Reason: "unreachable"}},
		{"submit", "deploy", hourglass.DeploymentAnswer{}, &hourglass.ReceiverError{Reason: hourglass.ReceiverStatus, HTTPStatus: 503},
			store.DeploymentCall{Outcome: "not_delivered", Reason: "status", Message: "HTTP 503"}},
	} {
		id, err := e.st.NextDeploymentRequestID(bg)
		if err != nil {
			t.Fatal(err)
		}
		call := submit(id)
		call.Request.Action, call.User = c.action, &hourglass.User{ID: u.ID}
		e.recv.SetScript(func(context.Context, hourglass.DeploymentCall) (hourglass.DeploymentAnswer, error) {
			return c.answer, c.err
		})
		e.svc.Call(c.kind, call, twoFields)
		got, want := e.lastRow(), c.want
		want.ID, want.At, want.Kind, want.Action, want.SetupName = got.ID, hourglasstest.DefaultTime, c.kind, c.action, "lab-03"
		want.RequestID, want.UserID, want.DurationMS = &id, &u.ID, got.DurationMS
		if !reflect.DeepEqual(got, want) {
			t.Errorf("row %+v, want %+v", got, want)
		}
	}
}

func TestCallEndsAtTheLimitEvenWhenTheReceiverDoesNot(t *testing.T) {
	if CallTimeout != 30*time.Second || New(Deps{}).d.Timeout != CallTimeout {
		t.Errorf("the limit is %v, want 30 seconds", CallTimeout)
	}
	e := newEnv(t, 50*time.Millisecond)
	release := make(chan struct{})
	defer close(release)
	e.recv.SetScript(func(context.Context, hourglass.DeploymentCall) (hourglass.DeploymentAnswer, error) {
		<-release // deaf to its context
		return hourglass.DeploymentAnswer{Accepted: true}, nil
	})
	start := time.Now()
	res := e.svc.Call(store.DeploymentCallSubmit, submit(1), twoFields)
	if res.Outcome != "not_delivered" || res.Reason != "timeout" || time.Since(start) > 5*time.Second {
		t.Errorf("%+v after %v", res, time.Since(start))
	}
	if row := e.lastRow(); row.Reason != "timeout" || row.RequestID == nil || *row.RequestID != 1 {
		t.Errorf("row %+v", row)
	}
}

func TestCloseCancelsTheCallInFlight(t *testing.T) {
	e := newEnv(t, time.Minute)
	e.recv.SetCallGate(make(chan struct{}))
	done := make(chan Result, 1)
	go func() { done <- e.svc.Call(store.DeploymentCallSubmit, submit(1), twoFields) }()
	for len(e.recv.Calls()) == 0 {
		time.Sleep(time.Millisecond)
	}
	e.svc.Close()
	select {
	case res := <-done:
		if res.Outcome != "not_delivered" || res.Reason != "timeout" {
			t.Errorf("%+v", res)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the call goes on after Close")
	}
	if row := e.lastRow(); row.Outcome != "not_delivered" || row.RequestID == nil {
		t.Errorf("row %+v", row)
	}
}

func TestFindReceiver(t *testing.T) {
	hook := hourglasstest.NewFakeHook()
	a, b := hourglasstest.NewFakeReceiver(), hourglasstest.NewFakeReceiver()
	a.SetName("one")
	b.SetName("two")
	if r, err := FindReceiver([]hourglass.Hook{hook}); r != nil || err != nil {
		t.Errorf("no receiver: %v, %v", r, err)
	}
	if r, err := FindReceiver([]hourglass.Hook{hook, a}); r != Receiver(a) || err != nil {
		t.Errorf("one receiver: %v, %v", r, err)
	}
	_, err := FindReceiver([]hourglass.Hook{a, hook, b})
	if err == nil || !strings.Contains(err.Error(), "hooks[0] (one)") || !strings.Contains(err.Error(), "hooks[2] (two)") {
		t.Errorf("two receivers: %v", err)
	}
}
