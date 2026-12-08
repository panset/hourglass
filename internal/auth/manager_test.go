// SPDX-License-Identifier: MIT

package auth

import (
	"net/http"
	"testing"

	"github.com/panset/hourglass/internal/api/apierr"
	"github.com/panset/hourglass/internal/store"
)

// TestMGR10_ManagerRouteNeedsTheManagerRole: the manager access level lets in
// an active user with the manager role, alone or with other roles, and
// nobody else. An admin without the manager role is refused (the admin's
// views of teams are admin routes), and CSRF still applies to writes.
func TestMGR10_ManagerRouteNeedsTheManagerRole(t *testing.T) {
	e := newEnv(t, Config{})
	type actor struct {
		name   string
		status string
		roles  []string
		want   int
		code   string
	}
	for _, a := range []actor{
		{"manager-only", store.StatusActive, []string{store.RoleManager}, http.StatusOK, ""},
		{"manager-developer", store.StatusActive, []string{store.RoleDeveloper, store.RoleManager}, http.StatusOK, ""},
		{"manager-admin", store.StatusActive, []string{store.RoleAdmin, store.RoleManager}, http.StatusOK, ""},
		{"developer", store.StatusActive, []string{store.RoleDeveloper}, http.StatusForbidden, apierr.Forbidden},
		{"admin", store.StatusActive, []string{store.RoleAdmin}, http.StatusForbidden, apierr.Forbidden},
		{"no-role", store.StatusActive, nil, http.StatusForbidden, apierr.NoRole},
		{"rejected-manager", store.StatusRejected, []string{store.RoleManager}, http.StatusForbidden, apierr.NoRole},
	} {
		u := e.user(a.name, a.status, a.roles...)
		cookie, csrf := e.login(u.ID)
		rec := e.do(req{method: "GET", path: "/api/v1/team", cookie: cookie})
		if a.code == "" {
			if rec.Code != a.want {
				t.Errorf("%s: GET %d %s", a.name, rec.Code, rec.Body)
			}
			// A write needs the CSRF token.
			wantErr(t, e.do(req{method: "POST", path: "/api/v1/team/assignments", cookie: cookie, body: "{}"}), http.StatusForbidden, apierr.CSRF)
			if r := e.do(req{method: "POST", path: "/api/v1/team/assignments", cookie: cookie, csrf: csrf, body: "{}"}); r.Code != http.StatusOK {
				t.Errorf("%s: POST with the token: %d %s", a.name, r.Code, r.Body)
			}
			continue
		}
		wantErr(t, rec, a.want, a.code)
		wantErr(t, e.do(req{method: "POST", path: "/api/v1/team/assignments", cookie: cookie, csrf: csrf, body: "{}"}), a.want, a.code)
	}
	wantErr(t, e.do(req{method: "GET", path: "/api/v1/team"}), http.StatusUnauthorized, apierr.Unauthenticated)
}
