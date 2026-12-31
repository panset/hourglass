// SPDX-License-Identifier: MIT

package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/panset/hourglass/internal/api/apierr"
	"github.com/panset/hourglass/internal/store"
)

// Tests of the manager-roles API (docs/design/manager-roles.md, MGR-1 to
// MGR-13), through the real router, store and services. The Northwind people
// of the design: Carla Senior (manager only) manages Ana Lead (manager +
// developer) and Dana Dev; Ana Lead manages Priya and Sam. Kai Morgan is a
// developer in no team.

type mgrEnv struct {
	*backend
	adm                               sess
	carla, ana, dana, priya, sam, kai sess
}

func newMgrEnv(t *testing.T) *mgrEnv {
	t.Helper()
	b := newBackend(t, backendOpts{start: time.Date(2026, 11, 19, 10, 0, 0, 0, time.UTC)})
	e := &mgrEnv{backend: b}
	e.adm = b.newUser("riley-admin", store.StatusActive, store.RoleAdmin)
	e.carla = b.newUser("carla-senior", store.StatusActive, store.RoleManager)
	e.ana = b.newUser("ana-lead", store.StatusActive, store.RoleDeveloper, store.RoleManager)
	e.dana = b.newUser("dana-dev", store.StatusActive, store.RoleDeveloper)
	e.priya = b.newUser("priya-n", store.StatusActive, store.RoleDeveloper)
	e.sam = b.newUser("sam-lee", store.StatusActive, store.RoleDeveloper)
	e.kai = b.newUser("kai-morgan", store.StatusActive, store.RoleDeveloper)
	e.place(e.ana, e.carla)
	e.place(e.dana, e.carla)
	e.place(e.priya, e.ana)
	e.place(e.sam, e.ana)
	return e
}

// place writes a reporting line directly (the admin route is tested on its own).
func (e *mgrEnv) place(u, m sess) {
	e.t.Helper()
	if err := e.st.SetReportingLine(context.Background(), u.user.ID, m.user.ID, nil, e.clk.Now()); err != nil {
		e.t.Fatal(err)
	}
}

// call sends one request with the CSRF token and decodes the JSON object.
func (e *mgrEnv) call(method, path string, s *sess, body string) (int, map[string]any) {
	e.t.Helper()
	rec := e.serve(method, path, s, true, body)
	var m map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &m)
	return rec.Code, m
}

func (e *mgrEnv) ok(want int, method, path string, s *sess, body string) map[string]any {
	e.t.Helper()
	code, m := e.call(method, path, s, body)
	if code != want {
		e.t.Fatalf("%s %s: %d, want %d: %v", method, path, code, want, m)
	}
	return m
}

// refused asserts an error with the code (and field when given) and returns
// its details.
func (e *mgrEnv) refused(status int, code, field, method, path string, s *sess, body string) map[string]any {
	e.t.Helper()
	got, m := e.call(method, path, s, body)
	er, _ := m["error"].(map[string]any)
	if got != status || er["code"] != code {
		e.t.Fatalf("%s %s: %d %v, want %d %s", method, path, got, m, status, code)
	}
	if field != "" && er["field"] != field {
		e.t.Errorf("%s %s: field %v, want %s", method, path, er["field"], field)
	}
	d, _ := er["details"].(map[string]any)
	return d
}

func (e *mgrEnv) monthly(m sess, amount float64) {
	e.t.Helper()
	e.ok(200, "PUT", fmt.Sprintf("/api/v1/admin/teams/%d/monthly-tokens", m.user.ID), &e.adm, fmt.Sprintf(`{"amount_tokens":%v}`, amount))
}

func (e *mgrEnv) assign(m sess, u sess, kind string, amount float64) {
	e.t.Helper()
	e.ok(201, "POST", "/api/v1/team/assignments", &m, fmt.Sprintf(`{"user_id":%d,"kind":%q,"amount_tokens":%v,"reason":"test"}`, u.user.ID, kind, amount))
}

func memberIDs(t *testing.T, team map[string]any) []int64 {
	t.Helper()
	var out []int64
	for _, x := range team["members"].([]any) {
		out = append(out, int64(x.(map[string]any)["id"].(float64)))
	}
	return out
}

func memberByID(t *testing.T, team map[string]any, id int64) map[string]any {
	t.Helper()
	for _, x := range team["members"].([]any) {
		m := x.(map[string]any)
		if int64(m["id"].(float64)) == id {
			return m
		}
	}
	t.Fatalf("member %d not in the team", id)
	return nil
}

func num(v any) float64 { f, _ := v.(float64); return f }

// MGR-10, V1-V3: a senior manager sees the whole tree, in "By manager"
// order, and nobody outside it; a sub-manager sees only their own team.
func TestMGR10_ManagerSeesTheWholeTreeAndNothingElse(t *testing.T) {
	e := newMgrEnv(t)
	team := e.ok(200, "GET", "/api/v1/team", &e.carla, "")
	got := memberIDs(t, team)
	// Ana (a manager) first, then her team, then Dana.
	want := []int64{e.ana.user.ID, e.priya.user.ID, e.sam.user.ID, e.dana.user.ID}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("members = %v, want %v", got, want)
	}
	if strings.Contains(fmt.Sprint(team), "kai-morgan") || strings.Contains(fmt.Sprint(team), "riley-admin") {
		t.Error("the team view shows someone outside the team")
	}
	p := memberByID(t, team, e.priya.user.ID)
	if num(p["depth"]) != 2 || int64(num(p["manager_id"])) != e.ana.user.ID || p["email"] != "priya-n@example.test" {
		t.Errorf("priya: %v", p)
	}
	a := memberByID(t, team, e.ana.user.ID)
	if a["is_manager"] != true || a["team"] == nil || num(a["team"].(map[string]any)["member_count"]) != 2 {
		t.Errorf("ana: %v", a)
	}
	cards := team["cards"].(map[string]any)
	if num(cards["member_count"]) != 4 || num(cards["direct_report_count"]) != 2 || len(cards["sub_teams"].([]any)) != 1 {
		t.Errorf("cards: %v", cards)
	}
	if v := team["viewer"].(map[string]any); v["manager"] != nil || v["has_own_tokens"] != false {
		t.Errorf("viewer: %v", v)
	}
	sub := e.ok(200, "GET", "/api/v1/team", &e.ana, "")
	if got := memberIDs(t, sub); fmt.Sprint(got) != fmt.Sprint([]int64{e.priya.user.ID, e.sam.user.ID}) {
		t.Errorf("ana's members = %v", got)
	}
	if v := sub["viewer"].(map[string]any); v["manager"].(map[string]any)["display_name"] != "User carla-senior" || v["has_own_tokens"] != true {
		t.Errorf("ana's viewer: %v", v)
	}
}

// MGR-10: a manager cannot read or act on anyone outside their team: both
// writes answer 404 not_found, the same for a user who exists and one who
// does not, and nothing is written. A sub-manager cannot reach their own
// manager.
func TestMGR10_OutsiderIs404OnBothWrites(t *testing.T) {
	e := newMgrEnv(t)
	e.monthly(e.ana, 100)
	before := e.countRows("transfers")
	for _, target := range []int64{e.kai.user.ID, e.carla.user.ID, e.adm.user.ID, 999999} {
		e.refused(404, apierr.NotFound, "", "POST", "/api/v1/team/assignments", &e.ana,
			fmt.Sprintf(`{"user_id":%d,"kind":"own","amount_tokens":1}`, target))
		e.refused(404, apierr.NotFound, "", "POST", "/api/v1/team/takebacks", &e.ana,
			fmt.Sprintf(`{"user_id":%d,"kind":"own","amount_tokens":1,"reason":"x"}`, target))
	}
	if n := e.countRows("transfers"); n != before {
		t.Errorf("refused writes wrote %d transfers", n-before)
	}
	// Self is a 400, not a 404.
	e.refused(400, apierr.Validation, "user_id", "POST", "/api/v1/team/assignments", &e.ana,
		fmt.Sprintf(`{"user_id":%d,"kind":"own","amount_tokens":1}`, e.ana.user.ID))
}

func (e *mgrEnv) countRows(table string) int {
	e.t.Helper()
	var n int
	switch table {
	case "transfers":
		ts, err := e.st.ListTransfers(context.Background(), "2026-11")
		if err != nil {
			e.t.Fatal(err)
		}
		n = len(ts)
	case "lines":
		ls, err := e.st.ListReportingLines(context.Background())
		if err != nil {
			e.t.Fatal(err)
		}
		n = len(ls)
	}
	return n
}

// MGR-10: a developer cannot read another developer's usage. No route takes
// another user's id for a developer; the team routes and the admin team
// routes refuse a developer and an admin without the manager role.
func TestMGR10_DeveloperCannotReadAnotherDevelopersUsage(t *testing.T) {
	e := newMgrEnv(t)
	for _, path := range []string{"/api/v1/team", "/api/v1/team/ledger"} {
		e.refused(403, apierr.Forbidden, "", "GET", path, &e.priya, "")
		e.refused(403, apierr.Forbidden, "", "GET", path, &e.adm, "")
	}
	for _, path := range []string{"/api/v1/admin/teams", fmt.Sprintf("/api/v1/admin/teams/%d/ledger", e.ana.user.ID), "/api/v1/admin/users"} {
		e.refused(403, apierr.Forbidden, "", "GET", path, &e.priya, "")
		e.refused(403, apierr.Forbidden, "", "GET", path, &e.carla, "")
	}
	// What a developer reads about themselves names nobody else's figures.
	me := e.ok(200, "GET", "/api/v1/me", &e.priya, "")
	if me["manager"].(map[string]any)["display_name"] != "User ana-lead" || me["team_tokens"] != nil {
		t.Errorf("priya's /me: manager %v team_tokens %v", me["manager"], me["team_tokens"])
	}
	// These ids name a setup, a hold or a deployment request, never a person.
	exempt := func(pattern string) bool {
		return slices.ContainsFunc([]string{"/api/v1/setups/", "/api/v1/holds/", "/api/v1/deployment-requests/"},
			func(prefix string) bool { return strings.HasPrefix(pattern, prefix) })
	}
	for _, r := range Routes() {
		if r.Access == AccessRole && strings.Contains(r.Pattern, "{id}") && !exempt(r.Pattern) {
			t.Errorf("route %s %s takes an id that may name another user", r.Method, r.Pattern)
		}
	}
}

// MGR-1, MGR-12, R10: a manager-only user cannot acquire by any route; /me
// says so with the rule Acquire applies, and shows no own tokens even when a
// default allowance is set.
func TestMGR1_ManagerOnlyCannotAcquireByAnyRoute(t *testing.T) {
	e := newMgrEnv(t)
	ctx := context.Background()
	sid, err := e.st.CreateSetup(ctx, store.Setup{Name: "lab-01", Enabled: true, Labels: map[string]string{}, DetailsJSON: `{}`})
	if err != nil {
		t.Fatal(err)
	}
	e.refused(403, apierr.Forbidden, "", "POST", fmt.Sprintf("/api/v1/setups/%d/acquire", sid), &e.carla, "")
	if n, _ := e.st.CountActiveHolds(ctx, e.carla.user.ID); n != 0 {
		t.Errorf("manager-only user holds %d setups", n)
	}
	me := e.ok(200, "GET", "/api/v1/me", &e.carla, "")
	if me["can_acquire"] != false || me["cannot_acquire_reason"] != "no_acquire_role" || me["balance_tokens"] != nil ||
		num(me["allowance_tokens"]) != 0 || me["has_own_tokens"] != false || me["overdrawn"] != false {
		t.Errorf("manager-only /me: %v", me)
	}
	if me["team_tokens"] == nil {
		t.Error("manager-only /me has no team_tokens")
	}
	// Manager + developer acquires as before.
	if code, m := e.call("POST", fmt.Sprintf("/api/v1/setups/%d/acquire", sid), &e.ana, ""); code != 201 {
		t.Errorf("manager + developer acquire: %d %v", code, m)
	}
	ame := e.ok(200, "GET", "/api/v1/me", &e.ana, "")
	if ame["has_own_tokens"] != true || ame["balance_tokens"] == nil || num(ame["allowance_tokens"]) != 300 {
		t.Errorf("manager + developer /me: %v", ame)
	}
	// The Setups page's holder balance and the admin list agree.
	users := e.ok(200, "GET", "/api/v1/admin/users", &e.adm, "")
	for _, x := range users["users"].([]any) {
		u := x.(map[string]any)
		if int64(num(u["id"])) == e.carla.user.ID && (u["balance_tokens"] != nil || u["has_own_tokens"] != false || u["overdrawn"] != false) {
			t.Errorf("admin list, carla: %v", u)
		}
	}
	// Own-token grants and resets refuse a manager-only user.
	e.refused(409, apierr.NoOwnTokens, "", "POST", fmt.Sprintf("/api/v1/admin/users/%d/grants", e.carla.user.ID), &e.adm, `{"amount_tokens":5,"reason":"x"}`)
	e.refused(409, apierr.NoOwnTokens, "", "POST", fmt.Sprintf("/api/v1/admin/users/%d/reset", e.carla.user.ID), &e.adm, `{"reason":"x"}`)
}

// MGR-3, H4: the manager role cannot be removed while people report to the
// manager; the count is of direct reports.
func TestMGR3_RoleRemovalWithATeamIsRefused(t *testing.T) {
	e := newMgrEnv(t)
	d := e.refused(409, apierr.HasTeamMembers, "", "PUT", fmt.Sprintf("/api/v1/admin/users/%d/roles", e.ana.user.ID), &e.adm, `{"roles":["developer"]}`)
	if num(d["direct_report_count"]) != 2 {
		t.Errorf("details = %v", d)
	}
	e.place(e.sam, e.carla) // Ana keeps one direct report
	code, m := e.call("PUT", fmt.Sprintf("/api/v1/admin/users/%d/roles", e.ana.user.ID), &e.adm, `{"roles":[]}`)
	er := m["error"].(map[string]any)
	if code != 409 || er["code"] != apierr.HasTeamMembers || !strings.Contains(er["message"].(string), "1 direct report;") {
		t.Errorf("one report: %d %v", code, m)
	}
	if roles, _ := e.st.GetUserRoles(context.Background(), e.ana.user.ID); len(roles) != 2 {
		t.Errorf("roles changed by a refused request: %v", roles)
	}
	// Keeping manager while dropping developer is fine.
	e.ok(200, "PUT", fmt.Sprintf("/api/v1/admin/users/%d/roles", e.ana.user.ID), &e.adm, `{"roles":["manager"]}`)
}

// MGR-3, T7: removing the last role that acquires from someone who holds a
// setup is refused, naming the setup; nothing changes.
func TestMGR3_HoldGuardOnLosingTheAcquiringRole(t *testing.T) {
	e := newMgrEnv(t)
	ctx := context.Background()
	sid, err := e.st.CreateSetup(ctx, store.Setup{Name: "setup-02", Enabled: true, Labels: map[string]string{}, DetailsJSON: `{}`})
	if err != nil {
		t.Fatal(err)
	}
	ben := e.newUser("ben-lead", store.StatusActive, store.RoleDeveloper, store.RoleManager)
	e.ok(201, "POST", fmt.Sprintf("/api/v1/setups/%d/acquire", sid), &ben, "")
	for _, body := range []string{`{"roles":["manager"]}`, `{"roles":[]}`} {
		code, m := e.call("PUT", fmt.Sprintf("/api/v1/admin/users/%d/roles", ben.user.ID), &e.adm, body)
		er, _ := m["error"].(map[string]any)
		if code != 409 || er["code"] != apierr.HasActiveHold {
			t.Fatalf("%s: %d %v", body, code, m)
		}
		if body == `{"roles":["manager"]}` && !strings.Contains(er["message"].(string), "setup-02") {
			t.Errorf("the refusal does not name the setup: %v", er["message"])
		}
	}
	if roles, _ := e.st.GetUserRoles(ctx, ben.user.ID); len(roles) != 2 {
		t.Errorf("roles = %v", roles)
	}
	// Developer to admin keeps acquiring: allowed while holding.
	e.ok(200, "PUT", fmt.Sprintf("/api/v1/admin/users/%d/roles", ben.user.ID), &e.adm, `{"roles":["admin","manager"]}`)
}

// MGR-3, MGR-4, T6 through PUT roles: what is left expires at once, the
// monthly amount is deleted and audited, and a re-grant starts from "never
// set" with the first amount credited at once again.
func TestMGR3_RemovingManagerExpiresTeamTokens(t *testing.T) {
	e := newMgrEnv(t)
	ctx := context.Background()
	ben := e.newUser("ben-lead", store.StatusActive, store.RoleManager)
	e.monthly(ben, 300)
	e.ok(200, "PUT", fmt.Sprintf("/api/v1/admin/users/%d/roles", ben.user.ID), &e.adm, `{"roles":["developer"]}`)
	if left, _ := e.st.TeamTokensLeft(ctx, ben.user.ID, "2026-11"); left != 0 {
		t.Errorf("left after T6 = %d", left)
	}
	if _, err := e.st.GetMonthlyTokens(ctx, ben.user.ID); err == nil {
		t.Error("the monthly amount was not deleted")
	}
	list, err := e.st.ListAudit(ctx, store.AuditFilter{Action: "user.roles", Limit: 1})
	if err != nil || len(list) != 1 || !strings.Contains(list[0].AfterJSON, `"team_tokens_expired":300`) {
		t.Errorf("audit: %+v %v", list, err)
	}
	led := e.ok(200, "GET", fmt.Sprintf("/api/v1/admin/teams/%d/ledger", ben.user.ID), &e.adm, "")
	es := led["entries"].([]any)
	if len(es) != 2 || es[0].(map[string]any)["expiry_cause"] != "role_removed" || es[1].(map[string]any)["first_amount"] != true {
		t.Errorf("ledger after T6: %v", es)
	}
	// Re-granted: never set, and the first amount is credited at once.
	u := e.ok(200, "PUT", fmt.Sprintf("/api/v1/admin/users/%d/roles", ben.user.ID), &e.adm, `{"roles":["developer","manager"]}`)
	team := u["team"].(map[string]any)
	if team["monthly_set"] != false || team["credits_now_if_saved"] != true || num(team["left_tokens"]) != 0 {
		t.Errorf("re-granted manager: %v", team)
	}
	r := e.ok(200, "PUT", fmt.Sprintf("/api/v1/admin/teams/%d/monthly-tokens", ben.user.ID), &e.adm, `{"amount_tokens":200}`)
	if num(r["credited_now_tokens"]) != 200 || r["applies_from"] != nil {
		t.Errorf("first amount after re-grant: %v", r)
	}
}

// MGR-2, R3: Move, Remove and Add people carry the manager the dialog showed;
// a stale one is 409 conflict with the current manager, and nothing is
// written. Unchanged is 200 with no audit row.
func TestMGR2_StaleDialogPreconditions(t *testing.T) {
	e := newMgrEnv(t)
	ctx := context.Background()
	ben := e.newUser("ben-lead", store.StatusActive, store.RoleManager)
	audits := func() int {
		n, err := e.st.CountAudit(ctx, store.AuditFilter{Action: "user.manager"})
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	path := fmt.Sprintf("/api/v1/admin/users/%d/manager", e.priya.user.ID)
	// Move with a stale expectation (the dialog thought Priya was in Carla's team).
	d := e.refused(409, apierr.Conflict, "expected_manager_id", "PUT", path, &e.adm,
		fmt.Sprintf(`{"manager_id":%d,"expected_manager_id":%d}`, ben.user.ID, e.carla.user.ID))
	if int64(num(d["current_manager_id"])) != e.ana.user.ID {
		t.Errorf("details = %v", d)
	}
	// Remove with a stale expectation (no manager).
	e.refused(409, apierr.Conflict, "expected_manager_id", "PUT", path, &e.adm, `{"manager_id":null,"expected_manager_id":null}`)
	if l, _ := e.st.GetReportingLine(ctx, e.priya.user.ID); l.ManagerID != e.ana.user.ID || audits() != 0 {
		t.Errorf("a stale request changed the line: %v (audits %d)", l.ManagerID, audits())
	}
	// Unchanged: 200, nothing audited.
	e.ok(200, "PUT", path, &e.adm, fmt.Sprintf(`{"manager_id":%d,"expected_manager_id":%d}`, e.ana.user.ID, e.ana.user.ID))
	if audits() != 0 {
		t.Error("an unchanged manager was audited")
	}
	// Move, then Remove, each audited.
	u := e.ok(200, "PUT", path, &e.adm, fmt.Sprintf(`{"manager_id":%d,"expected_manager_id":%d}`, ben.user.ID, e.ana.user.ID))
	if u["manager"].(map[string]any)["display_name"] != "User ben-lead" {
		t.Errorf("moved user: %v", u["manager"])
	}
	u = e.ok(200, "PUT", path, &e.adm, fmt.Sprintf(`{"manager_id":null,"expected_manager_id":%d}`, ben.user.ID))
	if u["manager"] != nil || audits() != 2 {
		t.Errorf("removed user: manager %v, audits %d", u["manager"], audits())
	}
	// expected_manager_id is required on both routes.
	e.refused(400, apierr.Validation, "expected_manager_id", "PUT", path, &e.adm, `{"manager_id":null}`)
	e.refused(400, apierr.Validation, "people[0].expected_manager_id", "POST", fmt.Sprintf("/api/v1/admin/teams/%d/members", ben.user.ID),
		&e.adm, fmt.Sprintf(`{"people":[{"user_id":%d}]}`, e.kai.user.ID))

	// Add people: all or nothing; the second entry is stale, so the first is not added either.
	lines := e.countRows("lines")
	members := fmt.Sprintf("/api/v1/admin/teams/%d/members", ben.user.ID)
	d = e.refused(409, apierr.Conflict, "people[1].expected_manager_id", "POST", members, &e.adm,
		fmt.Sprintf(`{"people":[{"user_id":%d,"expected_manager_id":null},{"user_id":%d,"expected_manager_id":null}]}`, e.kai.user.ID, e.sam.user.ID))
	if int64(num(d["current_manager_id"])) != e.ana.user.ID {
		t.Errorf("details = %v", d)
	}
	if e.countRows("lines") != lines {
		t.Error("a refused Add people wrote a line")
	}
	// Valid: Kai is added, Sam moved; then the same request is a no-op.
	r := e.ok(200, "POST", members, &e.adm, fmt.Sprintf(`{"people":[{"user_id":%d,"expected_manager_id":null},{"user_id":%d,"expected_manager_id":%d}]}`,
		e.kai.user.ID, e.sam.user.ID, e.ana.user.ID))
	if num(r["added"]) != 1 || num(r["moved"]) != 1 {
		t.Errorf("result = %v", r)
	}
	r = e.ok(200, "POST", members, &e.adm, fmt.Sprintf(`{"people":[{"user_id":%d,"expected_manager_id":%d}]}`, e.kai.user.ID, ben.user.ID))
	if num(r["added"]) != 0 || num(r["moved"]) != 0 {
		t.Errorf("no-op result = %v", r)
	}
	// I6: a pending user, a user with no role and the local admin cannot be placed.
	pending := e.newUser("pending-person", store.StatusPending)
	noRole := e.newUser("no-role-person", store.StatusActive)
	for _, id := range []int64{pending.user.ID, noRole.user.ID, e.admin.ID} {
		e.refused(409, apierr.Conflict, "people[0].user_id", "POST", members, &e.adm,
			fmt.Sprintf(`{"people":[{"user_id":%d,"expected_manager_id":null}]}`, id))
	}
	// The named manager must hold the role.
	e.refused(409, apierr.NotAManager, "", "POST", fmt.Sprintf("/api/v1/admin/teams/%d/members", e.dana.user.ID), &e.adm,
		fmt.Sprintf(`{"people":[{"user_id":%d,"expected_manager_id":%d}]}`, e.kai.user.ID, ben.user.ID))
}

// MGR-2, R13, I4: Add people checks in request order against the lines the
// same request already wrote, the manager's own id included; a cycle is 409
// with the pair in details.
func TestMGR2_AddPeopleChecksInRequestOrderIncludingTheManagersOwnID(t *testing.T) {
	e := newMgrEnv(t)
	ben := e.newUser("ben-lead", store.StatusActive, store.RoleManager)
	members := fmt.Sprintf("/api/v1/admin/teams/%d/members", ben.user.ID)
	d := e.refused(409, apierr.HierarchyCycle, "people[0].user_id", "POST", members, &e.adm,
		fmt.Sprintf(`{"people":[{"user_id":%d,"expected_manager_id":null}]}`, ben.user.ID))
	if int64(num(d["user_id"])) != ben.user.ID || int64(num(d["manager_id"])) != ben.user.ID {
		t.Errorf("details = %v", d)
	}
	// Carla's tree gets Ben; then, in one request, Ben is asked to manage
	// Carla's own manager chain: Ana under Ben is fine, Carla under Ben is a
	// cycle once Ben reports to Carla.
	e.place(ben, e.carla)
	lines := e.countRows("lines")
	d = e.refused(409, apierr.HierarchyCycle, "people[1].user_id", "POST", members, &e.adm,
		fmt.Sprintf(`{"people":[{"user_id":%d,"expected_manager_id":%d},{"user_id":%d,"expected_manager_id":null}]}`,
			e.ana.user.ID, e.carla.user.ID, e.carla.user.ID))
	if int64(num(d["user_id"])) != e.carla.user.ID {
		t.Errorf("details = %v", d)
	}
	if e.countRows("lines") != lines {
		t.Error("the first entry was written although the request failed")
	}
	// Move refuses the same cycle.
	e.refused(409, apierr.HierarchyCycle, "", "PUT", fmt.Sprintf("/api/v1/admin/users/%d/manager", e.carla.user.ID), &e.adm,
		fmt.Sprintf(`{"manager_id":%d,"expected_manager_id":null}`, e.ana.user.ID))
}

// MGR-2, R7: chains are capped at 63 lines (hierarchy_too_deep, max_depth).
func TestMGR2_DepthCap(t *testing.T) {
	e := newMgrEnv(t)
	ctx := context.Background()
	// A chain of 64 managers: m[0] <- m[1] <- ... <- m[63], 63 lines.
	var chain []sess
	for i := 0; i <= store.MaxChainLength; i++ {
		m := e.newUser(fmt.Sprintf("chain-%02d", i), store.StatusActive, store.RoleManager)
		if i > 0 {
			if err := e.st.SetReportingLine(ctx, m.user.ID, chain[i-1].user.ID, nil, e.clk.Now()); err != nil {
				t.Fatal(err)
			}
		}
		chain = append(chain, m)
	}
	last := chain[len(chain)-1]
	d := e.refused(409, apierr.HierarchyTooDeep, "people[0].user_id", "POST", fmt.Sprintf("/api/v1/admin/teams/%d/members", last.user.ID), &e.adm,
		fmt.Sprintf(`{"people":[{"user_id":%d,"expected_manager_id":null}]}`, e.kai.user.ID))
	if num(d["max_depth"]) != 63 {
		t.Errorf("details = %v", d)
	}
	e.refused(409, apierr.HierarchyTooDeep, "", "PUT", fmt.Sprintf("/api/v1/admin/users/%d/manager", e.kai.user.ID), &e.adm,
		fmt.Sprintf(`{"manager_id":%d,"expected_manager_id":null}`, last.user.ID))
	// One level up fits.
	e.ok(200, "PUT", fmt.Sprintf("/api/v1/admin/users/%d/manager", e.kai.user.ID), &e.adm,
		fmt.Sprintf(`{"manager_id":%d,"expected_manager_id":null}`, chain[len(chain)-2].user.ID))
}

// MGR-6, MGR-7, MGR-11 and every new error code with its details;
// seen_mode is compared for own tokens only (R9).
func TestMGR7_ErrorCodesAndDetails(t *testing.T) {
	e := newMgrEnv(t)
	e.monthly(e.carla, 100)
	asg, tb := "/api/v1/team/assignments", "/api/v1/team/takebacks"
	d := e.refused(409, apierr.TeamTokensInsufficient, "", "POST", asg, &e.carla, fmt.Sprintf(`{"user_id":%d,"kind":"own","amount_tokens":100.5}`, e.priya.user.ID))
	if num(d["team_tokens_left"]) != 100 {
		t.Errorf("team_tokens_insufficient details = %v", d)
	}
	e.refused(409, apierr.KindUnavailable, "", "POST", asg, &e.carla, fmt.Sprintf(`{"user_id":%d,"kind":"team","amount_tokens":1}`, e.priya.user.ID))
	e.refused(400, apierr.Validation, "kind", "POST", asg, &e.carla, fmt.Sprintf(`{"user_id":%d,"kind":"pool","amount_tokens":1}`, e.priya.user.ID))
	e.refused(400, apierr.Validation, "amount_tokens", "POST", asg, &e.carla, fmt.Sprintf(`{"user_id":%d,"kind":"own","amount_tokens":0}`, e.priya.user.ID))
	e.refused(400, apierr.Validation, "reason", "POST", asg, &e.carla,
		fmt.Sprintf(`{"user_id":%d,"kind":"own","amount_tokens":1,"reason":%q}`, e.priya.user.ID, strings.Repeat("x", 501)))
	e.refused(400, apierr.Validation, "seen_mode", "POST", asg, &e.carla, fmt.Sprintf(`{"user_id":%d,"kind":"own","amount_tokens":1,"seen_mode":"assigned_only"}`, e.priya.user.ID))

	e.assign(e.carla, e.priya, "own", 50) // at depth 2
	e.assign(e.carla, e.ana, "team", 20)
	d = e.refused(409, apierr.ExceedsMax, "", "POST", tb, &e.carla, fmt.Sprintf(`{"user_id":%d,"kind":"own","amount_tokens":60,"reason":"x"}`, e.priya.user.ID))
	if num(d["max_tokens"]) != 50 || d["mode"] != "assigned_only" {
		t.Errorf("exceeds_max details = %v", d)
	}
	d = e.refused(409, apierr.NothingToTakeBack, "", "POST", tb, &e.carla, fmt.Sprintf(`{"user_id":%d,"kind":"own","amount_tokens":1,"reason":"x"}`, e.sam.user.ID))
	if d["reason_code"] != "never_assigned" || d["mode"] != "assigned_only" {
		t.Errorf("nothing_to_take_back details = %v", d)
	}
	d = e.refused(409, apierr.SettingChanged, "", "POST", tb, &e.carla,
		fmt.Sprintf(`{"user_id":%d,"kind":"own","amount_tokens":1,"reason":"x","seen_mode":"anything_left"}`, e.priya.user.ID))
	if num(d["max_tokens"]) != 50 || d["mode"] != "assigned_only" || d["reason_code"] != nil {
		t.Errorf("setting_changed details = %v", d)
	}
	e.refused(400, apierr.Validation, "reason", "POST", tb, &e.carla, fmt.Sprintf(`{"user_id":%d,"kind":"own","amount_tokens":1,"reason":"  "}`, e.priya.user.ID))
	// seen_mode is ignored for team tokens: a stale value still succeeds.
	e.ok(201, "POST", tb, &e.carla, fmt.Sprintf(`{"user_id":%d,"kind":"team","amount_tokens":5,"reason":"x","seen_mode":"anything_left"}`, e.ana.user.ID))
	// A take-back with a matching seen_mode succeeds; the transfer is returned.
	r := e.ok(201, "POST", tb, &e.carla, fmt.Sprintf(`{"user_id":%d,"kind":"own","amount_tokens":20,"reason":"rebalancing","seen_mode":"assigned_only"}`, e.priya.user.ID))
	tr := r["transfer"].(map[string]any)
	if tr["direction"] != "takeback" || tr["kind"] != "own" || num(tr["amount_tokens"]) != 20 || tr["reason"] != "rebalancing" {
		t.Errorf("transfer = %v", tr)
	}
	// No longer a manager: 403 at the route, before any rule.
	e.ok(200, "PUT", fmt.Sprintf("/api/v1/admin/users/%d/roles", e.dana.user.ID), &e.adm, `{"roles":["developer","manager"]}`)
	e.ok(200, "PUT", fmt.Sprintf("/api/v1/admin/users/%d/roles", e.dana.user.ID), &e.adm, `{"roles":["developer"]}`)
	e.refused(403, apierr.Forbidden, "", "POST", asg, &e.dana, fmt.Sprintf(`{"user_id":%d,"kind":"own","amount_tokens":1}`, e.priya.user.ID))
	// The team view shows the same maximum the write enforces.
	team := e.ok(200, "GET", "/api/v1/team", &e.carla, "")
	p := memberByID(t, team, e.priya.user.ID)
	own := p["take_back"].(map[string]any)["own"].(map[string]any)
	if num(own["max_tokens"]) != 30 || own["reason_code"] != nil || p["take_back"].(map[string]any)["team"].(map[string]any)["max_tokens"] != nil {
		t.Errorf("priya take_back = %v", p["take_back"])
	}
	tm := p["this_month"].(map[string]any)
	if num(tm["you_assigned_tokens"]) != 50 || num(tm["you_took_back_tokens"]) != 20 || len(tm["assigned_to_them"].([]any)) != 1 {
		t.Errorf("priya this_month = %v", tm)
	}
	a := memberByID(t, team, e.ana.user.ID)
	if num(a["team"].(map[string]any)["you_assigned_net_tokens"]) != 15 ||
		num(a["take_back"].(map[string]any)["team"].(map[string]any)["max_tokens"]) != 15 {
		t.Errorf("ana team = %v take_back = %v", a["team"], a["take_back"])
	}
	parts := team["team_tokens"].(map[string]any)["parts"].(map[string]any)
	if num(team["team_tokens"].(map[string]any)["left_tokens"]) != 55 || num(parts["monthly_tokens"]) != 100 ||
		num(parts["assigned_by_owner_tokens"]) != 70 || num(parts["taken_back_by_owner_tokens"]) != 25 {
		t.Errorf("team_tokens = %v", team["team_tokens"])
	}
}

// MGR-10, V5, UX-to-API gaps 1 and 2: the team ledger says the direction and
// the expiry cause explicitly and names the counterpart; /me/ledger names the
// actor's place above the user; /me shows the latest take-back for 7 days.
func TestMGR10_LedgersAndTheTakeBackNotice(t *testing.T) {
	e := newMgrEnv(t)
	e.monthly(e.carla, 100)
	e.assign(e.carla, e.ana, "team", 40)
	e.assign(e.ana, e.priya, "own", 10)
	e.assign(e.carla, e.priya, "own", 5)
	e.ok(201, "POST", "/api/v1/team/takebacks", &e.carla, fmt.Sprintf(`{"user_id":%d,"kind":"own","amount_tokens":5,"reason":"rebalancing"}`, e.priya.user.ID))

	led := e.ok(200, "GET", "/api/v1/team/ledger", &e.ana, "")
	es := led["entries"].([]any)
	if len(es) != 2 {
		t.Fatalf("ana's ledger = %v", es)
	}
	out, in := es[0].(map[string]any), es[1].(map[string]any)
	if out["type"] != "assignment" || out["direction"] != "out" || out["counterpart"].(map[string]any)["display_name"] != "User priya-n" || out["kind"] != "own" {
		t.Errorf("You assigned: %v", out)
	}
	if in["type"] != "assignment" || in["direction"] != "in" || in["counterpart"].(map[string]any)["display_name"] != "User carla-senior" ||
		in["kind"] != "team" || in["actor_name"] != "User carla-senior" || num(in["balance_after_tokens"]) != 40 || in["expiry_cause"] != nil {
		t.Errorf("Assigned to you: %v", in)
	}
	cl := e.ok(200, "GET", "/api/v1/team/ledger?rollup=day", &e.carla, "")
	types := []string{}
	for _, x := range cl["entries"].([]any) {
		m := x.(map[string]any)
		types = append(types, fmt.Sprintf("%s/%s", m["type"], m["direction"]))
	}
	if strings.Join(types, ",") != "takeback/in,assignment/out,assignment/out,monthly/in" {
		t.Errorf("carla's ledger (by day) = %v", types)
	}

	ml := e.ok(200, "GET", "/api/v1/me/ledger", &e.priya, "")
	rel := map[string]any{}
	for _, x := range ml["entries"].([]any) {
		m := x.(map[string]any)
		if m["type"] == "allowance" {
			if _, has := m["actor_relation"]; has {
				t.Errorf("an allowance entry has actor_relation: %v", m)
			}
			continue
		}
		rel[fmt.Sprintf("%s by %s", m["type"], m["actor_name"])] = m["actor_relation"]
	}
	want := map[string]any{"assignment by User ana-lead": "direct_manager", "assignment by User carla-senior": "managers_manager",
		"takeback by User carla-senior": "managers_manager"}
	if fmt.Sprint(rel) != fmt.Sprint(want) {
		t.Errorf("actor_relation = %v, want %v", rel, want)
	}
	me := e.ok(200, "GET", "/api/v1/me", &e.priya, "")
	n := me["latest_takeback"].(map[string]any)
	if n["actor_name"] != "User carla-senior" || n["actor_relation"] != "managers_manager" || num(n["amount_tokens"]) != 5 || n["reason"] != "rebalancing" {
		t.Errorf("latest_takeback = %v", n)
	}
	if num(me["assigned_to_you_tokens"]) != 15 || num(me["taken_back_from_you_tokens"]) != 5 || num(me["balance_tokens"]) != 310 {
		t.Errorf("/me sums: %v", me)
	}
	e.clk.Advance(7*24*time.Hour + time.Minute)
	if me := e.ok(200, "GET", "/api/v1/me", &e.priya, ""); me["latest_takeback"] != nil {
		t.Errorf("the notice outlived 7 days: %v", me["latest_takeback"])
	}
}

// MGR-7: the take-back setting is in GET /admin/settings with its default,
// optional on PUT (absent keeps it), audited with the other keys in one
// entry, and the value-2 line of /me follows it.
func TestMGR7_TakeBackSetting(t *testing.T) {
	e := newMgrEnv(t)
	ctx := context.Background()
	get := e.ok(200, "GET", "/api/v1/admin/settings", &e.adm, "")
	if get["settings"].(map[string]any)["manager_take_back"] != "assigned_only" {
		t.Fatalf("default = %v", get["settings"])
	}
	if rows, _ := e.st.AllSettings(ctx); len(rows) != 0 {
		for _, r := range rows {
			if r.Key == "manager_take_back" {
				t.Error("reading the default wrote a row")
			}
		}
	}
	body := `{"default_weight":1,"display_label_keys":[],"bands":{"base":0,"steps":[{"from":0.5,"multiplier":1},{"from":0.8,"multiplier":2}]},` +
		`"default_allowance":300,"max_holds_per_user":2,"release_requires_teardown":true,"poll_interval":"5m","enforcement":false}`
	put := e.ok(200, "PUT", "/api/v1/admin/settings", &e.adm, strings.TrimSuffix(body, "}")+`,"manager_take_back":"anything_left"}`)
	if put["settings"].(map[string]any)["manager_take_back"] != "anything_left" {
		t.Errorf("after PUT: %v", put["settings"])
	}
	list, _ := e.st.ListAudit(ctx, store.AuditFilter{Action: "settings.update", Limit: 5})
	if len(list) != 1 || !strings.Contains(list[0].AfterJSON, `"manager_take_back":"anything_left"`) {
		t.Errorf("audit = %+v", list)
	}
	// The v1.6.1 body (no key) keeps it.
	put = e.ok(200, "PUT", "/api/v1/admin/settings", &e.adm, body)
	if put["settings"].(map[string]any)["manager_take_back"] != "anything_left" {
		t.Errorf("a PUT without the key changed it: %v", put["settings"])
	}
	e.refused(400, apierr.Validation, "manager_take_back", "PUT", "/api/v1/admin/settings", &e.adm, strings.TrimSuffix(body, "}")+`,"manager_take_back":"all"}`)
	if me := e.ok(200, "GET", "/api/v1/me", &e.priya, ""); me["manager_can_take_back_allowance"] != true {
		t.Errorf("value-2 line for a person with a manager: %v", me["manager_can_take_back_allowance"])
	}
	if me := e.ok(200, "GET", "/api/v1/me", &e.kai, ""); me["manager_can_take_back_allowance"] != false {
		t.Errorf("value-2 line for a person without a manager: %v", me["manager_can_take_back_allowance"])
	}
	// Under value 2 the maximum is the person's balance.
	e.monthly(e.carla, 10)
	team := e.ok(200, "GET", "/api/v1/team", &e.carla, "")
	if own := memberByID(t, team, e.sam.user.ID)["take_back"].(map[string]any)["own"].(map[string]any); num(own["max_tokens"]) != 300 {
		t.Errorf("value 2 maximum = %v", own)
	}
}

// MGR-11: a grant without kind behaves as in v1.6.1 (own tokens, no kind
// field); kind team adds to a manager's team tokens, negative amounts are
// capped at what is left.
func TestMGR11_GrantKind(t *testing.T) {
	e := newMgrEnv(t)
	path := func(s sess) string { return fmt.Sprintf("/api/v1/admin/users/%d/grants", s.user.ID) }
	r := e.ok(201, "POST", path(e.ana), &e.adm, `{"amount_tokens":25,"reason":"soak test"}`)
	entry := r["entry"].(map[string]any)
	if _, has := entry["kind"]; has || entry["type"] != "grant" || num(entry["balance_after_tokens"]) != 325 {
		t.Errorf("own grant entry = %v", entry)
	}
	r = e.ok(201, "POST", path(e.carla), &e.adm, `{"amount_tokens":40,"reason":"pilot","kind":"team"}`)
	entry = r["entry"].(map[string]any)
	if entry["kind"] != "team" || entry["type"] != "grant" || num(entry["balance_after_tokens"]) != 40 || entry["reason"] != "pilot" {
		t.Errorf("team grant entry = %v", entry)
	}
	if u := r["user"].(map[string]any); num(u["team"].(map[string]any)["left_tokens"]) != 40 || u["balance_tokens"] != nil {
		t.Errorf("team grant user = %v", u)
	}
	d := e.refused(409, apierr.TeamTokensInsufficient, "", "POST", path(e.carla), &e.adm, `{"amount_tokens":-41,"reason":"fix","kind":"team"}`)
	if num(d["team_tokens_left"]) != 40 {
		t.Errorf("details = %v", d)
	}
	e.ok(201, "POST", path(e.carla), &e.adm, `{"amount_tokens":-40,"reason":"fix","kind":"team"}`)
	e.refused(400, apierr.Validation, "kind", "POST", path(e.carla), &e.adm, `{"amount_tokens":1,"reason":"x","kind":"pool"}`)
	e.refused(400, apierr.Validation, "reason", "POST", path(e.carla), &e.adm, `{"amount_tokens":1,"kind":"team"}`)
	e.refused(409, apierr.NotAManager, "", "POST", path(e.priya), &e.adm, `{"amount_tokens":1,"reason":"x","kind":"team"}`)
}

// MGR-4: the monthly amount's response, and monthly_set and
// credits_now_if_saved in GET /admin/teams and GET /admin/users.
func TestMGR4_MonthlyTokensAndWhatTheAdminScreensKnowBeforehand(t *testing.T) {
	e := newMgrEnv(t)
	findPerson := func(list []any, id int64) map[string]any {
		for _, x := range list {
			if m := x.(map[string]any); int64(num(m["id"])) == id {
				return m
			}
		}
		t.Fatalf("%d not listed", id)
		return nil
	}
	teams := e.ok(200, "GET", "/api/v1/admin/teams", &e.adm, "")
	ana := findPerson(teams["people"].([]any), e.ana.user.ID)["team"].(map[string]any)
	if ana["monthly_set"] != false || ana["credits_now_if_saved"] != true || num(ana["direct_report_count"]) != 2 {
		t.Errorf("before: %v", ana)
	}
	if nit := teams["not_in_team"].([]any); len(nit) != 2 { // Kai and the admin
		t.Errorf("not_in_team = %v", nit)
	}
	path := fmt.Sprintf("/api/v1/admin/teams/%d/monthly-tokens", e.ana.user.ID)
	r := e.ok(200, "PUT", path, &e.adm, `{"amount_tokens":500}`)
	if num(r["credited_now_tokens"]) != 500 || r["applies_from"] != nil || r["monthly_set"] != true || num(r["monthly_tokens"]) != 500 || num(r["monthly_next_tokens"]) != 500 {
		t.Errorf("first amount: %v", r)
	}
	r = e.ok(200, "PUT", path, &e.adm, `{"amount_tokens":800}`)
	if num(r["credited_now_tokens"]) != 0 || r["applies_from"] != "2026-12-01T00:00:00.000Z" || num(r["monthly_tokens"]) != 500 || num(r["monthly_next_tokens"]) != 800 {
		t.Errorf("change: %v", r)
	}
	teams = e.ok(200, "GET", "/api/v1/admin/teams", &e.adm, "")
	ana = findPerson(teams["people"].([]any), e.ana.user.ID)["team"].(map[string]any)
	if ana["monthly_set"] != true || ana["credits_now_if_saved"] != false || num(ana["monthly_next_tokens"]) != 800 ||
		num(ana["monthly_tokens"]) != 500 || num(ana["team_tokens"].(map[string]any)["left_tokens"]) != 500 {
		t.Errorf("after: %v", ana)
	}
	cards := teams["cards"].(map[string]any)
	if num(cards["managers"]) != 2 || num(cards["managers_with_members"]) != 2 || num(cards["monthly_this_month_tokens"]) != 500 || num(cards["monthly_next_month_tokens"]) != 800 {
		t.Errorf("cards = %v", cards)
	}
	users := e.ok(200, "GET", "/api/v1/admin/users", &e.adm, "")
	u := findPerson(users["users"].([]any), e.ana.user.ID)
	if ut := u["team"].(map[string]any); ut["monthly_set"] != true || ut["credits_now_if_saved"] != false || num(ut["left_tokens"]) != 500 ||
		num(ut["member_count"]) != 2 || u["manager"].(map[string]any)["display_name"] != "User carla-senior" {
		t.Errorf("admin user ana = %v", u)
	}
	if p := findPerson(users["users"].([]any), e.priya.user.ID); p["team"] != nil || p["has_own_tokens"] != true {
		t.Errorf("admin user priya = %v", p)
	}
	// Set to 0 is "set" (R5).
	e.monthly(e.carla, 0)
	teams = e.ok(200, "GET", "/api/v1/admin/teams", &e.adm, "")
	if c := findPerson(teams["people"].([]any), e.carla.user.ID)["team"].(map[string]any); c["monthly_set"] != true || c["credits_now_if_saved"] != true {
		t.Errorf("set to 0: %v", c)
	}
	e.refused(409, apierr.NotAManager, "", "PUT", fmt.Sprintf("/api/v1/admin/teams/%d/monthly-tokens", e.kai.user.ID), &e.adm, `{"amount_tokens":1}`)
}

// MGR-9: GET /api/v1/team runs the same number of statements for a team of 3
// and a team of 60 (no N+1), and after midnight on the 1st it shows the new
// month without waiting for the collector (inline rollover, MGR-5).
func TestMGR9_TeamStatementCountAt3And60AndInlineRollover(t *testing.T) {
	e := newMgrEnv(t)
	ctx := context.Background()
	build := func(name string, size int) sess {
		m := e.newUser(name, store.StatusActive, store.RoleDeveloper, store.RoleManager)
		sub := e.newUser(name+"-sub", store.StatusActive, store.RoleManager)
		e.place(sub, m)
		for i := 0; i < size-1; i++ {
			u := e.newUser(fmt.Sprintf("%s-%02d", name, i), store.StatusActive, store.RoleDeveloper)
			if i%2 == 0 {
				e.place(u, m)
			} else {
				e.place(u, sub)
			}
			sid, err := e.st.CreateSetup(ctx, store.Setup{Name: fmt.Sprintf("%s-lab-%02d", name, i), Enabled: true, Labels: map[string]string{}, DetailsJSON: `{}`})
			if err != nil {
				t.Fatal(err)
			}
			h, err := e.st.CreateHold(ctx, sid, u.user.ID, e.clk.Now())
			if err != nil {
				t.Fatal(err)
			}
			if _, err := e.st.SetMeteringStarted(ctx, h.ID, e.clk.Now()); err != nil {
				t.Fatal(err)
			}
		}
		e.monthly(m, 100)
		return m
	}
	small, large := build("small", 3), build("large", 60)
	count := func(s sess) (int64, map[string]any) {
		before := e.st.StatementCount()
		m := e.ok(200, "GET", "/api/v1/team", &s, "")
		return e.st.StatementCount() - before, m
	}
	n3, t3 := count(small)
	n60, t60 := count(large)
	if len(t3["members"].([]any)) != 3 || len(t60["members"].([]any)) != 60 {
		t.Fatalf("members: %d and %d", len(t3["members"].([]any)), len(t60["members"].([]any)))
	}
	if n3 != n60 {
		t.Errorf("GET /api/v1/team runs %d statements for 3 members and %d for 60: a per-member query has crept in", n3, n60)
	}
	if n := num(t60["cards"].(map[string]any)["people_holding"]); n != 59 {
		t.Errorf("people_holding = %v", n)
	}

	// Inline rollover: 00:05 on Dec 1, no poll. The unassigned 100 expired and
	// the monthly 100 refilled.
	e.assign(small, e.newUserIn(small), "own", 30)
	e.clk.Set(time.Date(2026, 12, 1, 0, 5, 0, 0, time.UTC))
	team := e.ok(200, "GET", "/api/v1/team", &small, "")
	tt := team["team_tokens"].(map[string]any)
	if team["period"] != "2026-12" || num(tt["left_tokens"]) != 100 || num(tt["parts"].(map[string]any)["monthly_tokens"]) != 100 {
		t.Errorf("after midnight: period %v team_tokens %v", team["period"], tt)
	}
}

// newUserIn adds a developer to m's team.
func (e *mgrEnv) newUserIn(m sess) sess {
	e.t.Helper()
	u := e.newUser(fmt.Sprintf("in-%d", time.Now().UnixNano()), store.StatusActive, store.RoleDeveloper)
	e.place(u, m)
	return u
}

// H5: a member who loses every role stays in the team with has_no_role, and
// neither kind of tokens can be moved to or from them.
func TestMGR2_MemberWithNoRoleStays(t *testing.T) {
	e := newMgrEnv(t)
	e.monthly(e.carla, 10)
	e.ok(200, "PUT", fmt.Sprintf("/api/v1/admin/users/%d/roles", e.dana.user.ID), &e.adm, `{"roles":[]}`)
	team := e.ok(200, "GET", "/api/v1/team", &e.carla, "")
	d := memberByID(t, team, e.dana.user.ID)
	if d["has_no_role"] != true || d["tokens_left"] != nil || d["take_back"].(map[string]any)["own"].(map[string]any)["max_tokens"] != nil {
		t.Errorf("no-role member = %v", d)
	}
	for _, kind := range []string{"own", "team"} {
		e.refused(409, apierr.KindUnavailable, "", "POST", "/api/v1/team/assignments", &e.carla,
			fmt.Sprintf(`{"user_id":%d,"kind":%q,"amount_tokens":1}`, e.dana.user.ID, kind))
	}
	if code, _ := e.call("PUT", fmt.Sprintf("/api/v1/admin/users/%d/manager", e.dana.user.ID), &e.adm,
		fmt.Sprintf(`{"manager_id":null,"expected_manager_id":%d}`, e.carla.user.ID)); code != http.StatusOK {
		t.Errorf("an admin cannot remove a no-role member: %d", code)
	}
}

// rawBody sends one request and returns the status and the unparsed body, so a
// test can search the bytes the client receives.
func (e *mgrEnv) rawBody(method, path string, s *sess) (int, string) {
	e.t.Helper()
	rec := e.serve(method, path, s, true, "")
	return rec.Code, rec.Body.String()
}

// leaks reports whether the body names the person: by name, email or id.
func leaks(body string, name string, id int64) bool {
	return strings.Contains(body, name) ||
		regexp.MustCompile(fmt.Sprintf(`"(actor_id|id|manager_id|user_id)":\s*%d[,}\]]`, id)).MatchString(body)
}

// V3 (D1 of the verification): a manager is told the name of someone who
// assigned or took back tokens only when that person is the viewer, in the
// viewer's tree or above the viewer. Ben, a peer of Ana, assigns to Mei;
// the admin then moves Mei under Ana. Ana's team view and ledger name nothing
// of Ben, in the raw bodies; Carla, above Ana, is still named; the admin
// routes and Mei's own usage still name Ben (V5).
func TestMGR10_ManagerDoesNotLearnManagersOutsideTheTree(t *testing.T) {
	e := newMgrEnv(t)
	ben := e.newUser("ben-lead", store.StatusActive, store.RoleManager)
	mei := e.newUser("mei-tanaka", store.StatusActive, store.RoleDeveloper)
	eli := e.newUser("eli-ward", store.StatusActive, store.RoleManager)
	e.place(ben, e.carla)
	e.place(mei, ben)
	e.place(eli, ben)
	e.monthly(ben, 100)
	e.monthly(e.carla, 100)
	e.assign(ben, mei, "own", 7)
	e.assign(ben, eli, "team", 20)
	e.assign(e.carla, e.ana, "team", 10)
	move := func(u, to sess, from int64) {
		e.ok(200, "PUT", fmt.Sprintf("/api/v1/admin/users/%d/manager", u.user.ID), &e.adm,
			fmt.Sprintf(`{"manager_id":%d,"expected_manager_id":%d}`, to.user.ID, from))
	}
	move(mei, e.ana, ben.user.ID)
	move(eli, e.ana, ben.user.ID)
	e.assign(e.carla, mei, "own", 5) // an ancestor's direct assignment stays named

	benName, benID := "ben-lead", ben.user.ID
	// Ana reads the team: Mei's figures show 7 from "Another manager" and Carla's 5.
	code, body := e.rawBody("GET", "/api/v1/team", &e.ana)
	if code != 200 {
		t.Fatalf("GET /team: %d", code)
	}
	if leaks(body, benName, benID) || leaks(body, "User ben-lead", benID) {
		t.Errorf("Ana's /team names Ben: %s", body)
	}
	var team map[string]any
	_ = json.Unmarshal([]byte(body), &team)
	tm := memberByID(t, team, mei.user.ID)["this_month"].(map[string]any)
	by := map[string]float64{}
	for _, x := range tm["assigned_to_them"].([]any) {
		a := x.(map[string]any)
		by[a["display_name"].(string)] = num(a["tokens"])
		if a["display_name"] == "Another manager" && a["actor_id"] != nil {
			t.Errorf("a hidden actor has an id: %v", a)
		}
	}
	if len(by) != 2 || by["Another manager"] != 7 || by["User carla-senior"] != 5 {
		t.Errorf("assigned_to_them = %v", tm["assigned_to_them"])
	}
	// Eli (moved too) reads their ledger: Ben's team assignment is "Another
	// manager"; Ana's ledger names Carla, who is above her.
	code, body = e.rawBody("GET", "/api/v1/team/ledger", &eli)
	if code != 200 || leaks(body, benName, benID) || !strings.Contains(body, "Another manager") {
		t.Errorf("Eli's ledger (%d): %s", code, body)
	}
	code, body = e.rawBody("GET", "/api/v1/team/ledger", &e.ana)
	if code != 200 || leaks(body, benName, benID) || !strings.Contains(body, "User carla-senior") ||
		!regexp.MustCompile(fmt.Sprintf(`"id":%d`, e.carla.user.ID)).MatchString(body) {
		t.Errorf("Ana's ledger (%d): %s", code, body)
	}
	// Ben, the old manager, still sees what is his: nobody of Ana's tree is
	// named in Ben's view of Mei, and he is named to himself.
	if _, body = e.rawBody("GET", "/api/v1/team/ledger", &ben); !strings.Contains(body, "User eli-ward") && !strings.Contains(body, "Another manager") {
		t.Errorf("Ben's ledger: %s", body)
	}
	// The admin route keeps full names.
	if _, body = e.rawBody("GET", fmt.Sprintf("/api/v1/admin/teams/%d/ledger", eli.user.ID), &e.adm); !strings.Contains(body, "User ben-lead") {
		t.Errorf("admin ledger lost the name: %s", body)
	}
	// Mei's own usage names whoever assigned to her (V5).
	if _, body = e.rawBody("GET", "/api/v1/me/ledger", &mei); !strings.Contains(body, "User ben-lead") {
		t.Errorf("Mei's own ledger does not name Ben: %s", body)
	}
}

// B4/B6 (D2 of the verification), through the API: after a manager's role is
// removed and given back the same month, what the senior manager assigned
// into their team tokens expired with it, so the "can take back" figure is 0
// and the write is refused. For own tokens the same holds after an admin
// reset.
func TestMGR7_TakeBackIgnoresWhatAnExpiryOrResetRemoved(t *testing.T) {
	e := newMgrEnv(t)
	ben := e.newUser("ben-lead", store.StatusActive, store.RoleManager)
	e.place(ben, e.carla)
	e.monthly(e.carla, 400)
	e.assign(e.carla, ben, "team", 120)
	roles := fmt.Sprintf("/api/v1/admin/users/%d/roles", ben.user.ID)
	e.ok(200, "PUT", roles, &e.adm, `{"roles":["developer"]}`)
	e.ok(200, "PUT", roles, &e.adm, `{"roles":["developer","manager"]}`)
	e.monthly(ben, 50)
	tb := "/api/v1/team/takebacks"
	team := e.ok(200, "GET", "/api/v1/team", &e.carla, "")
	tk := memberByID(t, team, ben.user.ID)["take_back"].(map[string]any)["team"].(map[string]any)
	if num(tk["max_tokens"]) != 0 {
		t.Errorf("the shown maximum is %v, the admin's fresh 50 are not Carla's", tk)
	}
	e.refused(409, apierr.NothingToTakeBack, "", "POST", tb, &e.carla,
		fmt.Sprintf(`{"user_id":%d,"kind":"team","amount_tokens":50,"reason":"x"}`, ben.user.ID))
	if left, _ := e.st.TeamTokensLeft(context.Background(), ben.user.ID, "2026-11"); left != 50000 {
		t.Errorf("Ben's team tokens = %d milli-tokens, want 50000", left)
	}
	// What Carla assigns after the removal can be taken back.
	e.assign(e.carla, ben, "team", 30)
	e.ok(201, "POST", tb, &e.carla, fmt.Sprintf(`{"user_id":%d,"kind":"team","amount_tokens":30,"reason":"x"}`, ben.user.ID))
	e.refused(409, apierr.NothingToTakeBack, "", "POST", tb, &e.carla,
		fmt.Sprintf(`{"user_id":%d,"kind":"team","amount_tokens":1,"reason":"x"}`, ben.user.ID))

	// Own tokens: Carla assigns 100 to Priya, the admin resets her to the
	// allowance; the 100 are gone, so nothing of Carla's can be taken back.
	e.assign(e.carla, e.priya, "own", 100)
	e.ok(201, "POST", fmt.Sprintf("/api/v1/admin/users/%d/reset", e.priya.user.ID), &e.adm, `{"reason":"month start"}`)
	team = e.ok(200, "GET", "/api/v1/team", &e.carla, "")
	own := memberByID(t, team, e.priya.user.ID)["take_back"].(map[string]any)["own"].(map[string]any)
	if num(own["max_tokens"]) != 0 {
		t.Errorf("own take_back after a reset = %v", own)
	}
	e.refused(409, apierr.NothingToTakeBack, "", "POST", tb, &e.carla,
		fmt.Sprintf(`{"user_id":%d,"kind":"own","amount_tokens":1,"reason":"x"}`, e.priya.user.ID))
	// An assignment after the reset counts again, and the figure equals the write.
	e.assign(e.carla, e.priya, "own", 40)
	team = e.ok(200, "GET", "/api/v1/team", &e.carla, "")
	own = memberByID(t, team, e.priya.user.ID)["take_back"].(map[string]any)["own"].(map[string]any)
	if num(own["max_tokens"]) != 40 {
		t.Errorf("own take_back after a new assignment = %v", own)
	}
	e.refused(409, apierr.ExceedsMax, "", "POST", tb, &e.carla, fmt.Sprintf(`{"user_id":%d,"kind":"own","amount_tokens":41,"reason":"x"}`, e.priya.user.ID))
	e.ok(201, "POST", tb, &e.carla, fmt.Sprintf(`{"user_id":%d,"kind":"own","amount_tokens":40,"reason":"x"}`, e.priya.user.ID))
}

// D2, rule: Add people writes one audit row for each person actually added or
// moved, none for someone already in the team, and none when the request
// fails.
func TestMGR2_AddPeopleWritesOneAuditRowPerPersonPlaced(t *testing.T) {
	e := newMgrEnv(t)
	ctx := context.Background()
	ben := e.newUser("ben-lead", store.StatusActive, store.RoleManager)
	mei := e.newUser("mei-tanaka", store.StatusActive, store.RoleDeveloper)
	eli := e.newUser("eli-ward", store.StatusActive, store.RoleDeveloper)
	audits := func() int {
		n, err := e.st.CountAudit(ctx, store.AuditFilter{Action: "user.manager"})
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	members := fmt.Sprintf("/api/v1/admin/teams/%d/members", ben.user.ID)
	before := audits()
	// Two new people, one moved from Ana (Priya), one already in Ben's team.
	e.place(eli, ben)
	r := e.ok(200, "POST", members, &e.adm, fmt.Sprintf(
		`{"people":[{"user_id":%d,"expected_manager_id":null},{"user_id":%d,"expected_manager_id":%d},{"user_id":%d,"expected_manager_id":%d}]}`,
		mei.user.ID, e.priya.user.ID, e.ana.user.ID, eli.user.ID, ben.user.ID))
	if num(r["added"]) != 1 || num(r["moved"]) != 1 {
		t.Fatalf("result = %v", r)
	}
	if n := audits() - before; n != 2 {
		t.Errorf("Add people wrote %d audit rows for 2 people placed (one was already in the team)", n)
	}
	// A request that fails writes nothing at all.
	before = audits()
	e.refused(409, apierr.Conflict, "people[1].expected_manager_id", "POST", members, &e.adm, fmt.Sprintf(
		`{"people":[{"user_id":%d,"expected_manager_id":%d},{"user_id":%d,"expected_manager_id":null}]}`,
		e.sam.user.ID, e.ana.user.ID, e.dana.user.ID))
	if n := audits() - before; n != 0 {
		t.Errorf("a failed Add people wrote %d audit rows", n)
	}
}

// T7: removing the developer role from a manager + developer leaves their
// team tokens and team untouched; their own-token balance is treated as for
// any user who stops being able to acquire (no ledger row is written).
func TestMGR3_RemovingDeveloperRoleKeepsTeamTokensAndOwnBalance(t *testing.T) {
	e := newMgrEnv(t)
	ctx := context.Background()
	e.monthly(e.carla, 100)
	e.monthly(e.ana, 60)
	e.assign(e.carla, e.ana, "team", 40)
	e.assign(e.carla, e.ana, "own", 25)
	balance := func() int64 {
		n, err := e.st.SumLedger(ctx, e.ana.user.ID, "2026-11", "")
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	before := balance()
	if before != 325000 {
		t.Fatalf("Ana's own balance before = %d, want 325000 (300 allowance + 25 assigned)", before)
	}
	e.ok(200, "PUT", fmt.Sprintf("/api/v1/admin/users/%d/roles", e.ana.user.ID), &e.adm, `{"roles":["manager"]}`)
	if got := balance(); got != before {
		t.Errorf("own balance after removing the developer role = %d, want it unchanged at %d", got, before)
	}
	if left, _ := e.st.TeamTokensLeft(ctx, e.ana.user.ID, "2026-11"); left != 100000 {
		t.Errorf("team tokens after = %d, want 100000 (60 monthly + 40 assigned)", left)
	}
	if lines, _ := e.st.ListReportingLines(ctx); len(lines) != 4 {
		t.Errorf("the hierarchy changed: %d lines", len(lines))
	}
	me := e.ok(200, "GET", "/api/v1/me", &e.ana, "")
	if me["has_own_tokens"] != false || num(me["team_tokens"].(map[string]any)["left_tokens"]) != 100 {
		t.Errorf("/me = %v", me)
	}
}

// N1 (B6, T6), through the API: Ben has no monthly amount and passes on every
// token Carla assigned him, so nothing is left when his manager role is
// removed. The removal still ends Carla's assignment: after the role is
// restored and the admin credits 50, the shown maximum is 0 and the write is
// refused. After a second assignment of 30 the shown maximum is 30 and the
// write allows exactly that.
func TestMGR7_TakeBackAfterRemovalWithNothingLeftAPI(t *testing.T) {
	e := newMgrEnv(t)
	ben := e.newUser("ben-lead", store.StatusActive, store.RoleManager)
	e.place(ben, e.carla)
	e.monthly(e.carla, 400)
	e.assign(e.carla, ben, "team", 120)
	dev := e.newUserIn(ben)
	e.assign(ben, dev, "own", 120)
	e.place(dev, e.carla) // a manager with reports cannot lose the role
	roles := fmt.Sprintf("/api/v1/admin/users/%d/roles", ben.user.ID)
	e.ok(200, "PUT", roles, &e.adm, `{"roles":["developer"]}`)
	e.ok(200, "PUT", roles, &e.adm, `{"roles":["developer","manager"]}`)
	e.monthly(ben, 50)
	tb := "/api/v1/team/takebacks"
	maxTeam := func() float64 {
		team := e.ok(200, "GET", "/api/v1/team", &e.carla, "")
		return num(memberByID(t, team, ben.user.ID)["take_back"].(map[string]any)["team"].(map[string]any)["max_tokens"])
	}
	body := func(n int) string {
		return fmt.Sprintf(`{"user_id":%d,"kind":"team","amount_tokens":%d,"reason":"x"}`, ben.user.ID, n)
	}
	if m := maxTeam(); m != 0 {
		t.Errorf("the shown maximum is %v, the admin's fresh 50 are not Carla's", m)
	}
	e.refused(409, apierr.NothingToTakeBack, "", "POST", tb, &e.carla, body(50))
	e.assign(e.carla, ben, "team", 30)
	if m := maxTeam(); m != 30 {
		t.Errorf("the shown maximum after a new assignment is %v, want 30", m)
	}
	e.refused(409, apierr.ExceedsMax, "", "POST", tb, &e.carla, body(31))
	e.ok(201, "POST", tb, &e.carla, body(30))
	e.refused(409, apierr.NothingToTakeBack, "", "POST", tb, &e.carla, body(1))
}

// Team burn (owner tweak 4): each member with people under them carries what
// everyone below them burns now, the same figure that manager sees as
// cards.burn_per_hour_tokens on their own team page.
func TestMGR10_TeamBurnPerMember(t *testing.T) {
	e := newMgrEnv(t)
	ctx := context.Background()
	if err := e.st.PutSetting(ctx, "default_weight", "1", nil, e.clk.Now()); err != nil {
		t.Fatal(err)
	}
	if err := e.st.InsertPressureSample(ctx, store.PressureSample{PolledAt: e.clk.Now(), Source: "x", Raw: 0.8, Smoothed: 0.8, Multiplier: 2}); err != nil {
		t.Fatal(err)
	}
	burn := func(name string, u sess) int64 {
		t.Helper()
		sid, err := e.st.CreateSetup(ctx, store.Setup{Name: name, Enabled: true, Labels: map[string]string{}, DetailsJSON: `{}`})
		if err != nil {
			t.Fatal(err)
		}
		h, err := e.st.CreateHold(ctx, sid, u.user.ID, e.clk.Now())
		if err != nil {
			t.Fatal(err)
		}
		if _, err := e.st.SetMeteringStarted(ctx, h.ID, e.clk.Now()); err != nil {
			t.Fatal(err)
		}
		return h.ID
	}
	burnOf := func(team map[string]any, id int64) float64 {
		return num(memberByID(t, team, id)["burn_per_hour_tokens"])
	}
	tb := func(team map[string]any, id int64) map[string]any {
		t.Helper()
		m, _ := memberByID(t, team, id)["team_burn"].(map[string]any)
		return m
	}

	// Nobody burns: every manager row carries zeros, a leaf carries null.
	top := e.ok(200, "GET", "/api/v1/team", &e.carla, "")
	if x := tb(top, e.ana.user.ID); x == nil || num(x["burn_per_hour_tokens"]) != 0 || num(x["people_burning"]) != 0 || num(x["total_burn_per_hour_tokens"]) != 0 {
		t.Errorf("ana, nobody burning: %v", x)
	}
	if x := tb(top, e.priya.user.ID); x != nil {
		t.Errorf("a person with nobody under them has team_burn %v", x)
	}

	// Priya, two levels under Carla, burns. Dana (leaf, outside Ana's tree) burns too.
	priyaHold := burn("lab-priya", e.priya)
	burn("lab-dana", e.dana)
	top = e.ok(200, "GET", "/api/v1/team", &e.carla, "")
	p := burnOf(top, e.priya.user.ID)
	d := burnOf(top, e.dana.user.ID)
	if p <= 0 || d <= 0 {
		t.Fatalf("burn priya %v dana %v", p, d)
	}
	ana := tb(top, e.ana.user.ID)
	if num(ana["burn_per_hour_tokens"]) != p || num(ana["people_burning"]) != 1 || num(ana["total_burn_per_hour_tokens"]) != p {
		t.Errorf("ana team_burn = %v, want %v from priya only (not dana)", ana, p)
	}
	if got := num(top["cards"].(map[string]any)["burn_per_hour_tokens"]); got != p+d {
		t.Errorf("carla cards burn = %v, want %v", got, p+d)
	}
	// The manager's figure equals the viewer-level figure on their own page.
	own := e.ok(200, "GET", "/api/v1/team", &e.ana, "")
	if num(own["cards"].(map[string]any)["burn_per_hour_tokens"]) != num(ana["burn_per_hour_tokens"]) {
		t.Errorf("ana's own page card %v != row %v", own["cards"], ana)
	}
	// Ana's own page has nobody outside her tree.
	if _, in := own["members"]; !in || len(memberIDs(t, own)) != 2 {
		t.Errorf("ana's members = %v", memberIDs(t, own))
	}

	// Ana (manager + developer) burns herself while her team does not: team 0, own unchanged.
	burn("lab-ana", e.ana)
	if err := e.st.ReleaseHold(ctx, priyaHold, nil, "test", e.clk.Now()); err != nil {
		t.Fatal(err)
	}
	top = e.ok(200, "GET", "/api/v1/team", &e.carla, "")
	a := burnOf(top, e.ana.user.ID)
	ana = tb(top, e.ana.user.ID)
	if a <= 0 || num(ana["burn_per_hour_tokens"]) != 0 || num(ana["people_burning"]) != 0 || num(ana["total_burn_per_hour_tokens"]) != a {
		t.Errorf("ana burns %v, team_burn = %v", a, ana)
	}
	// Carla's row figure counts Ana (below Carla) and Dana: both burn.
	if got := num(top["cards"].(map[string]any)["burn_per_hour_tokens"]); got != a+d {
		t.Errorf("carla cards = %v, want %v", got, a+d)
	}
}
