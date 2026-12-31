// SPDX-License-Identifier: MIT

package app

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/panset/hourglass/internal/app/runhook"
	"github.com/panset/hourglass/internal/auth"
	"github.com/panset/hourglass/internal/store"
	"github.com/panset/hourglass/pkg/hourglass"
	"github.com/panset/hourglass/pkg/hourglasstest"
)

const testReceiver = "app-test-receiver"

// appReceiver is the instance the last start built.
var (
	appReceiver     *hourglasstest.FakeReceiver
	appReceiverOnce sync.Once
)

func registerReceiver() {
	appReceiverOnce.Do(func() {
		hourglass.RegisterHook(testReceiver, func(json.RawMessage) (hourglass.Hook, error) {
			appReceiver = hourglasstest.NewFakeReceiver()
			appReceiver.SetName(testReceiver)
			return appReceiver, nil
		})
	})
}

func TestDEP21_TwoReceiversRefuseTheStart(t *testing.T) {
	registerFakes()
	registerReceiver()
	cfg, db := writeConfig(t, "hooks: [{type: "+testReceiver+"}, {type: "+testHook+"}, {type: "+testReceiver+"}]\n")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second) // ends a start that should not have happened
	defer cancel()
	err := Run(ctx, runhook.Options{ConfigPath: cfg, DefaultPressureSource: testPressure,
		DefaultMeteringPolicy: testPolicy, Stdout: io.Discard, Stderr: io.Discard})
	if err == nil || !strings.Contains(err.Error(), "hooks[0] ("+testReceiver+")") || !strings.Contains(err.Error(), "hooks[2] ("+testReceiver+")") {
		t.Fatalf("err = %v, want one that names both", err)
	}
	if _, statErr := os.Stat(db); !errors.Is(statErr, os.ErrNotExist) {
		t.Error("the database was created before the receivers were checked")
	}
}

// A shutdown ends a call in flight at once as not delivered, answers the
// request that waits for it, and writes the call's row.
func TestDEP28_ShutdownCancelsACallInFlight(t *testing.T) {
	registerReceiver()
	cfg, db := writeConfig(t, "hooks: [{type: "+testHook+"}, {type: "+testReceiver+"}]\n")
	st, err := store.Open(db)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.SaveDeploymentForm(context.Background(), 1, `{"fields":[]}`, nil, time.Now()); err != nil {
		t.Fatal(err)
	}
	admin, err := auth.EnsureLocalAdmin(context.Background(), st, adminPW, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	if err := st.SetPassword(context.Background(), admin.ID, admin.PasswordHash, false); err != nil { // no forced change
		t.Fatal(err)
	}
	st.Close()
	r := start(t, cfg, db)
	appReceiver.SetCallGate(make(chan struct{})) // never opens

	// One connection per request. With keep-alive the client can dial a second
	// connection and then send the request on the first, which has just become
	// idle. net/http's Shutdown waits over 5 seconds for a connection that never
	// carried a request, and this test times the end of the call, not that wait.
	client := &http.Client{Transport: &http.Transport{DisableKeepAlives: true}}
	call := func(method, path, cookie, csrf, body string) *http.Response {
		req, err := http.NewRequest(method, r.base+path, strings.NewReader(body))
		if err != nil {
			t.Error(err)
			return nil
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Cookie", cookie)
		req.Header.Set("X-CSRF-Token", csrf)
		resp, err := client.Do(req)
		if err != nil {
			t.Error(err)
			return nil
		}
		return resp
	}
	signIn := call("POST", "/auth/local", "", "", `{"username":"admin","password":"`+adminPW+`"}`)
	if signIn == nil || len(signIn.Cookies()) == 0 {
		t.Fatal("sign-in failed")
	}
	signIn.Body.Close()
	cookie := signIn.Cookies()[0].Name + "=" + signIn.Cookies()[0].Value
	var session struct {
		CSRF string `json:"csrf_token"`
	}
	sr := call("GET", "/api/v1/session", cookie, "", "")
	if err := json.NewDecoder(sr.Body).Decode(&session); err != nil || session.CSRF == "" {
		t.Fatalf("no CSRF token: %v", err)
	}
	sr.Body.Close()

	answer := make(chan string, 1)
	go func() {
		resp := call("POST", "/api/v1/admin/automation/test-request", cookie, session.CSRF, `{"answers":{}}`)
		if resp == nil {
			answer <- ""
			return
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		answer <- string(b)
	}()
	for deadline := time.Now().Add(10 * time.Second); len(appReceiver.Calls()) == 0; time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("the receiver was not called: %s", <-answer)
		}
	}
	began := time.Now()
	if err := r.stop(); err != nil {
		t.Fatal(err)
	}
	if d := time.Since(began); d > ShutdownTimeout/2 {
		t.Errorf("the shutdown took %v", d)
	}
	if got := <-answer; !strings.Contains(got, `"outcome":"not_delivered"`) {
		t.Errorf("the waiting request got %q", got)
	}
	if st, err = store.Open(db); err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if c, err := st.LastDeploymentTestCall(context.Background()); err != nil || c.Outcome != store.DeploymentCallNotDelivered {
		t.Errorf("call %+v, %v", c, err)
	}
}
