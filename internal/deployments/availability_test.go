// SPDX-License-Identifier: MIT

package deployments

import (
	"errors"
	"log/slog"
	"strings"
	"testing"

	"github.com/panset/hourglass/internal/settings"
	"github.com/panset/hourglass/internal/store"
	"github.com/panset/hourglass/pkg/hourglasstest"
)

func (e *env) saveForm() {
	e.t.Helper()
	if _, err := e.st.SaveDeploymentForm(bg, 1, `{"fields":[]}`, nil, hourglasstest.DefaultTime); err != nil {
		e.t.Fatal(err)
	}
}

// putMode writes the setting past the precondition of SetMode.
func (e *env) putMode(m settings.AutomationMode) {
	e.t.Helper()
	if err := e.st.PutSetting(bg, settings.KeyAutomatedDeployment, `"`+string(m)+`"`, nil, hourglasstest.DefaultTime); err != nil {
		e.t.Fatal(err)
	}
}

func (e *env) user(name, status string, roles ...string) int64 {
	e.t.Helper()
	u, err := e.st.CreateOIDCUser(bg, name, name+"@example.test", name, hourglasstest.DefaultTime)
	if err == nil {
		err = errors.Join(e.st.SetUserStatus(bg, u.ID, status), e.st.SetUserRoles(bg, u.ID, roles))
	}
	if err != nil {
		e.t.Fatal(err)
	}
	return u.ID
}

func (e *env) available(s *Service, id int64) bool {
	e.t.Helper()
	ok, err := s.Available(bg, e.st, id)
	if err != nil {
		e.t.Fatal(err)
	}
	return ok
}

func TestDEP27_AvailableToTestersWhileTestingAndToEveryAcquirerWhenOn(t *testing.T) {
	e := newEnv(t, 0)
	local, err := e.st.CreateLocalAdmin(bg, "admin", "x", false, hourglasstest.DefaultTime)
	if err != nil {
		t.Fatal(err)
	}
	type person struct {
		name       string
		id         int64
		tester     bool
		canAcquire bool
	}
	people := []person{
		{"a developer", e.user("dev", store.StatusActive, store.RoleDeveloper), false, true},
		{"a tester", e.user("tester", store.StatusActive, store.RoleDeveloper), true, true},
		{"an SSO admin who is no tester", e.user("sso-admin", store.StatusActive, store.RoleAdmin), false, true},
		{"a tester who also manages", e.user("both", store.StatusActive, store.RoleDeveloper, store.RoleManager), true, true},
		// Testers who lost what let them hold a setup.
		{"a manager only", e.user("manager", store.StatusActive, store.RoleManager), true, false},
		{"no role", e.user("none", store.StatusActive), true, false},
		{"rejected", e.user("rejected", store.StatusRejected, store.RoleDeveloper), true, false},
		{"pending", e.user("pending", store.StatusPending, store.RoleDeveloper), true, false},
		{"the local admin", local.ID, true, false},
	}
	for _, p := range people {
		if p.tester {
			if err := e.st.AddDeploymentTester(bg, p.id, nil, hourglasstest.DefaultTime); err != nil {
				t.Fatal(err)
			}
		}
	}
	check := func(when string, want func(person) bool) {
		t.Helper()
		for _, p := range people {
			if got := e.available(e.svc, p.id); got != want(p) {
				t.Errorf("%s: %s: available %v", when, p.name, got)
			}
		}
	}
	nobody := func(person) bool { return false }
	e.putMode(settings.AutomationOn)
	check("on with no form", nobody)
	e.saveForm()
	check("on", func(p person) bool { return p.canAcquire })
	e.putMode(settings.AutomationTesting)
	check("testing", func(p person) bool { return p.canAcquire && p.tester })
	e.putMode(settings.AutomationOff)
	check("off", nobody)
}

func TestDEP1_ReceiverRemovedMakesTheFeatureUnavailable(t *testing.T) {
	e := newEnv(t, 0)
	e.saveForm()
	dev := e.user("dev", store.StatusActive, store.RoleDeveloper)
	restart := func(receiver Receiver) (*Service, string) {
		logs := &logBuf{}
		s := New(Deps{Store: e.st, Receiver: receiver, Clock: hourglasstest.NewFakeClock(hourglasstest.DefaultTime),
			Logger: slog.New(slog.NewJSONHandler(logs, nil))})
		t.Cleanup(s.Close)
		return s, logs.String()
	}
	const warning = "automated deployment is unavailable to everyone"
	if _, log := restart(nil); log != "" {
		t.Errorf("a start while off logged %s", log)
	}
	e.putMode(settings.AutomationOn)
	for _, configured := range []bool{true, false, true} {
		var r Receiver
		if configured {
			r = e.recv
		}
		s, log := restart(r)
		if got := e.available(s, dev); got != configured {
			t.Errorf("receiver %v: available %v", configured, got)
		}
		if strings.Contains(log, warning) == configured {
			t.Errorf("receiver %v: the start logged %q", configured, log)
		}
		if m, err := settings.LoadAutomationMode(bg, e.st); err != nil || m != settings.AutomationOn {
			t.Errorf("receiver %v: the stored setting is %q, %v", configured, m, err)
		}
	}
}
