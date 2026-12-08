// SPDX-License-Identifier: MIT

package holds

import (
	"strings"
	"testing"

	"github.com/panset/hourglass/internal/store"
)

// MGR-1 (R2): acquiring needs developer or admin; the manager role alone does
// not give it.
func TestMGR1_AcquireRoleBlock(t *testing.T) {
	for _, c := range []struct {
		roles []string
		want  string
	}{
		{[]string{store.RoleManager}, BlockNoAcquireRole},
		{nil, BlockNoAcquireRole},
		{[]string{store.RoleDeveloper}, ""},
		{[]string{store.RoleAdmin}, ""},
		{[]string{store.RoleDeveloper, store.RoleManager}, ""},
		{[]string{store.RoleAdmin, store.RoleManager}, ""},
	} {
		if got := AcquireRoleBlock(c.roles); got != c.want {
			t.Errorf("AcquireRoleBlock(%v) = %q, want %q", c.roles, got, c.want)
		}
	}
}

// MGR-1: Acquire refuses a manager-only user with forbidden, whatever their
// balance, creates no hold and emits nothing; a manager + developer acquires
// as any developer does.
func TestMGR1_AcquireRefusedForManagerOnly(t *testing.T) {
	e := newEnv(t)
	mgr := e.user("carla", 100, store.RoleManager)
	_, err := e.svc.Acquire(bg, mgr, e.setup("s1", true))
	wantCode(t, err, CodeForbidden)
	if !strings.Contains(err.Error(), "roles do not include acquiring") {
		t.Errorf("message %q", err.Error())
	}
	if n := e.countHolds(mgr); n != 0 {
		t.Fatalf("manager-only user holds %d setups", n)
	}
	if evs := e.rec.types(); len(evs) != 0 {
		t.Fatalf("events for a refused acquire: %v", evs)
	}
	both := e.user("ana", 100, store.RoleManager, store.RoleDeveloper)
	if _, err := e.svc.Acquire(bg, both, e.setup("s2", true)); err != nil {
		t.Fatalf("manager + developer: %v", err)
	}
}
