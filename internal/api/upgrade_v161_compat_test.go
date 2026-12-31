// SPDX-License-Identifier: MIT

package api

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/panset/hourglass/internal/auth"
	"github.com/panset/hourglass/pkg/hourglass"
)

// Compatibility with the release v1.6.1 (UPG-4): the new code on a copy of the
// database v1.6.1 wrote, asked what the recorder asked. The fixture in
// testdata/upgrade-v1.6.1 was written by that release's code; see the README
// there. The replay reuses the comparison helpers of the v1.1.0 tests
// (v110Recorded, v110DiffJSON, generic, jsonText).

const v161Dir = "testdata/upgrade-v1.6.1"

// v161UserNames are the fixture's people. A recorded request is sent as the
// person its name ends in (or contains, for setups_ana_selector).
var v161UserNames = []string{"ana", "ben", "cara", "dmitri", "elena", "farid", "gita", "nadia", "omar"}

type v161Doc struct {
	Now       time.Time      `json:"now"`
	Timezone  string         `json:"timezone"`
	Facts     map[string]any `json:"facts"`
	Responses []v110Recorded `json:"responses"`
}

func readV161Doc(t *testing.T) v161Doc {
	t.Helper()
	b, err := readFileFindUp(t, v161Dir+"/responses.json")
	if err != nil {
		t.Fatalf("the v1.6.1 fixture is missing: %v", err)
	}
	var d v161Doc
	if err := json.Unmarshal(b, &d); err != nil {
		t.Fatal(err)
	}
	if len(d.Responses) < 100 {
		t.Fatalf("only %d recorded responses in the fixture; the file looks wrong", len(d.Responses))
	}
	return d
}

func readFileFindUp(t *testing.T, rel string) ([]byte, error) {
	t.Helper()
	return os.ReadFile(findUp(t, rel))
}

// v161World is the new code on a copy of v1.6.1's database, with the runtime
// of the recorder, its clock and its zone.
type v161World struct {
	*uenv
	doc      v161Doc
	sessions map[string]*sess
	tokens   map[string]string
	userIDs  map[string]int64
}

func newV161World(t *testing.T) *v161World {
	t.Helper()
	doc := readV161Doc(t)
	loc, err := time.LoadLocation(doc.Timezone)
	if err != nil {
		t.Fatal(err)
	}
	b := newBackend(t, backendOpts{start: doc.Now, loc: loc, dbCopy: findUp(t, v161Dir+"/hourglass.sqlite3"), startEvents: true,
		runtime: Runtime{Provider: "reported", PressureSource: "reported", MeteringPolicy: "fake-policy",
			ReportedProviderMaxAge: 10 * time.Minute, ReportedPressureMaxAge: 15 * time.Minute}})
	b.prov.SetName("reported")
	b.pressure.SetName("reported")
	b.policy.SetFunc(func(hourglass.HoldState, hourglass.Snapshot) hourglass.Decision {
		return hourglass.Decision{Meter: true, Reason: "test reason"}
	})
	w := &v161World{uenv: &uenv{b}, doc: doc, sessions: map[string]*sess{}, tokens: map[string]string{}, userIDs: map[string]int64{}}
	for name, id := range doc.Facts["user_ids"].(map[string]any) {
		w.userIDs[name] = int64(id.(float64))
	}
	for name, id := range w.userIDs {
		u, err := w.st.GetUser(context.Background(), id)
		if err != nil {
			t.Fatal(err)
		}
		s := w.session(u)
		w.sessions[name] = &s
	}
	// The fixture's service tokens: the database holds their hashes; the secrets
	// derive from fixed labels (the recorder's recSecret).
	w.tokens["service account, every scope"] = auth.FormatServiceToken(1, v161Secret("reporter"))
	w.tokens["service account, state:read only"] = auth.FormatServiceToken(2, v161Secret("viewer"))
	return w
}

// sessionFor names the person a recorded request was sent as.
func (w *v161World) sessionFor(t *testing.T, r v110Recorded) *sess {
	t.Helper()
	if r.Principal == "admin" || r.Principal == "local admin" {
		return w.sessions["admin"]
	}
	for _, seg := range strings.Split(r.Name, "_") {
		for _, u := range v161UserNames {
			if seg == u {
				return w.sessions[u]
			}
		}
	}
	t.Fatalf("%s: cannot tell who the principal %q is", r.Name, r.Principal)
	return nil
}

func (w *v161World) send(t *testing.T, r v110Recorded) (int, any) {
	t.Helper()
	body := ""
	if r.Request.Body != nil {
		b, err := json.Marshal(r.Request.Body)
		if err != nil {
			t.Fatal(err)
		}
		body = string(b)
	}
	var code int
	var raw []byte
	switch {
	case w.tokens[r.Principal] != "":
		rec := w.serveService(r.Request.Method, r.Request.Path, w.tokens[r.Principal], body)
		code, raw = rec.Code, rec.Body.Bytes()
	case r.Principal == "no credential":
		rec := w.serve(r.Request.Method, r.Request.Path, nil, false, body)
		code, raw = rec.Code, rec.Body.Bytes()
	default:
		s := w.sessionFor(t, r)
		rec := w.serve(r.Request.Method, r.Request.Path, s, r.Request.Method != "GET", body)
		code, raw = rec.Code, rec.Body.Bytes()
	}
	var got any
	if err := json.Unmarshal(raw, &got); err != nil {
		got = string(raw)
	}
	return code, got
}

// v161Family is the recorded name without the person: "me_ledger_day_ana" is
// "me_ledger_day". The allow-list below is by family.
func v161Family(name string) string {
	for _, p := range []string{"integration_state", "admin_roles_put", "admin_grant"} {
		if strings.HasPrefix(name, p) {
			return p
		}
	}
	parts := strings.Split(name, "_")
	last := parts[len(parts)-1]
	for _, u := range append([]string{"admin"}, v161UserNames...) {
		if last == u && len(parts) > 1 {
			// "admin_roles_put_omar_admin" is a family of its own: the last word
			// is the role there, not the person.
			if last == "admin" && parts[0] != "session" && parts[0] != "me" && parts[0] != "setups" && parts[0] != "pressure" {
				return name
			}
			return strings.Join(parts[:len(parts)-1], "_")
		}
	}
	if name == "setups_ana_selector" {
		return "setups_selector"
	}
	return name
}

// The fields manager roles add to what v1.6.1 returned. Nothing outside this
// list may appear in an answer: an unplanned new field fails the test. A field
// listed here must appear in at least one answer of its family, so the list
// cannot go stale.
var (
	// AdminUser (BACKEND.md 7.4): manager roles.
	v161AdminUserAdds = []string{"users[].has_own_tokens", "users[].manager", "users[].team"}
	// The AdminUser inside the answer of a roles PUT, a grant or a reset.
	v161UserAdds = []string{"user.has_own_tokens", "user.manager", "user.team"}
	// The roles PUT answers with the AdminUser itself.
	v161UserTopAdds = []string{"has_own_tokens", "manager", "team"}
	// ext-feedback D100 does not apply: v1.6.1 already has display_name.
	// GET /me (7.4): manager roles.
	v161MeAdds = []string{"has_own_tokens", "assigned_to_you_tokens", "taken_back_from_you_tokens", "manager", "team_tokens",
		"latest_takeback", "manager_can_take_back_allowance"}
	// GET /me/ledger entries: the actor_relation of an assignment or take-back.
	// It is omitted on every other type, so it never appears on this fixture
	// and is not required to.
	v161SettingsAdds = []string{"settings.manager_take_back"}
)

type v161Allowed struct {
	added    []string
	ignore   []string // paths that differ on every run
	optional []string // additions that may appear but need not
}

var v161Families = map[string]v161Allowed{
	"session":                  {ignore: []string{"csrf_token"}},
	"me":                       {added: v161MeAdds},
	"me_usage":                 {},
	"me_holds":                 {},
	"me_ledger":                {},
	"me_ledger_day":            {},
	"me_ledger_sep":            {},
	"me_ledger_oct":            {},
	"setups":                   {},
	"setups_selector":          {},
	"pressure":                 {},
	"admin_users":              {added: v161AdminUserAdds},
	"admin_preapprovals":       {},
	"admin_rules":              {},
	"admin_settings":           {added: v161SettingsAdds},
	"admin_collector":          {},
	"admin_service_accounts":   {},
	"admin_audit":              {},
	"integration_state":        {},
	"admin_settings_put":       {added: v161SettingsAdds},
	"admin_settings_after_put": {added: v161SettingsAdds},
	"me_after_writes":          {added: v161MeAdds},
	"me_ledger_after_writes":   {},
	"admin_users_after_writes": {added: v161AdminUserAdds},
	"admin_audit_after_writes": {},
	"admin_roles_put":          {added: v161UserTopAdds},
	"admin_grant":              {added: v161UserAdds},
	"admin_reset":              {added: v161UserAdds},
	"admin_preapproval_add":    {},
	"setup_acquire":            {},
	"hold_release":             {},
}

func v161Secret(label string) string {
	sum := sha256.Sum256([]byte("upgrade-v1.6.1-fixture/" + label))
	return hex.EncodeToString(sum[:])
}

// UPG-4 (answers): every response v1.6.1 recorded is reproduced, replayed in
// the recorded order on a copy of its database, for the same principal and the
// same request: the status is the same, every field it had is present with
// the same value and type, and the only fields that are new are the ones the
// allow-list above names. The recorded set holds every user GET for all ten
// principals, every admin GET for five kinds, the integration state, and the
// writes as the v1.6.1 UI sent them.
func TestUPG4_EveryRecordedV161ResponseIsReproducedWithOnlyTheNamedAdditions(t *testing.T) {
	w := newV161World(t)
	seen := map[string]map[string]bool{}
	var compared, writes int
	for _, r := range w.doc.Responses {
		fam := v161Family(r.Name)
		allowed, ok := v161Families[fam]
		if !ok {
			t.Fatalf("no allow-list for the recorded request %s (family %q)", r.Name, fam)
		}
		status, got := w.send(t, r)
		compared++
		if r.Request.Method != "GET" {
			writes++
		}
		if status != r.Status {
			t.Errorf("%s: %s %s answered %d, v1.6.1 answered %d (%s)", r.Name, r.Request.Method, r.Request.Path, status, r.Status, jsonText(got))
			continue
		}
		var diffs []v110Diff
		v110DiffJSON("", r.Response, got, &diffs)
	nextDiff:
		for _, d := range diffs {
			g := generic(d.path)
			for _, ig := range allowed.ignore {
				if g == ig {
					continue nextDiff
				}
			}
			if d.kind == "added" {
				for _, a := range append(append([]string{}, allowed.added...), allowed.optional...) {
					if g == a {
						if seen[fam] == nil {
							seen[fam] = map[string]bool{}
						}
						seen[fam][a] = true
						continue nextDiff
					}
				}
			}
			t.Errorf("%s: %s %s differs from v1.6.1 in a way the allow-list does not name: %s", r.Name, r.Request.Method, r.Request.Path, d)
		}
	}
	for fam, a := range v161Families {
		for _, add := range a.added {
			if !seen[fam][add] {
				t.Errorf("the allowed addition %s of family %s never appeared", add, fam)
			}
		}
	}
	if compared != len(w.doc.Responses) || writes < 10 {
		t.Errorf("compared %d of %d recorded responses, %d of them writes", compared, len(w.doc.Responses), writes)
	}
	t.Logf("compared %d recorded v1.6.1 responses (%d writes)", compared, writes)
	var all []string
	for fam, a := range v161Families {
		for _, add := range a.added {
			all = append(all, fam+": "+add)
		}
	}
	sort.Strings(all)
	t.Logf("allow-list of new fields:\n%s", strings.Join(all, "\n"))
}

// UPG-4 (existing writes): the writes as the v1.6.1 UI sent them still do what
// they did. The replay above compares status and body of each; this test
// states what the replay leaves in the database: the roles PUT without
// known_roles for a developer, the grant without kind and the reset change
// balances exactly as recorded, an acquire and a release work, the settings
// body with the nine fixed keys is kept, and the new setting is not written.
func TestUPG4_V161WritesStillWorkUnchanged(t *testing.T) {
	w := newV161World(t)
	byName := map[string]v110Recorded{}
	for _, r := range w.doc.Responses {
		byName[r.Name] = r
	}
	mustStatus := func(name string) any {
		t.Helper()
		r, ok := byName[name]
		if !ok {
			t.Fatalf("the recording has no %s", name)
		}
		status, got := w.send(t, r)
		if status != r.Status {
			t.Fatalf("%s: %d %s, v1.6.1 answered %d", name, status, jsonText(got), r.Status)
		}
		return got
	}
	// Settings: the v1.6.1 body (no manager_take_back) is accepted and keeps the setting.
	mustStatus("admin_settings_put")
	var rows int
	if err := w.rawDB(t).QueryRow(`SELECT COUNT(*) FROM settings WHERE key = 'manager_take_back'`).Scan(&rows); err != nil || rows != 0 {
		t.Errorf("the settings PUT of v1.6.1 wrote %d manager_take_back rows (%v), want 0", rows, err)
	}
	set := w.getObj(t, "admin", "/api/v1/admin/settings")["settings"].(map[string]any)
	if set["manager_take_back"] != "assigned_only" || set["default_allowance"] != float64(250) || set["enforcement"] != true {
		t.Errorf("settings after the old PUT: %v", set)
	}
	// Roles: developer only, then developer and admin, then back.
	for _, n := range []string{"admin_roles_put_elena", "admin_roles_put_omar_admin", "admin_roles_put_omar_back"} {
		mustStatus(n)
	}
	omar := w.userIDs["omar"]
	roles := w.dbStrings(t, `SELECT role FROM user_roles WHERE user_id = ? ORDER BY role`, omar)
	if !reflect.DeepEqual(roles, []string{"developer"}) {
		t.Errorf("omar's roles after the recorded PUTs: %v, want [developer]", roles)
	}
	// Grant (no kind), negative grant, reset.
	before := w.balance(t, "omar")
	mustStatus("admin_grant_omar")
	mustStatus("admin_grant_omar_negative")
	if got := w.balance(t, "omar") - before; got != 5000 {
		t.Errorf("omar's balance moved by %d mt after +10 and -5 tokens, want 5000", got)
	}
	mustStatus("admin_reset_nadia")
	if got := w.balance(t, "nadia"); got != 250000 {
		t.Errorf("nadia's balance after a reset is %d, want 250000 (the allowance; v1.6.1 recorded 250 tokens)", got)
	}
	// Acquire and release.
	mustStatus("setup_acquire_omar")
	mustStatus("setup_acquire_elena")
	mustStatus("hold_release_ana")
	// The old writes left the new tables empty.
	for _, tb := range []string{"reporting_lines", "manager_monthly_tokens", "transfers", "team_token_ledger"} {
		var n int
		if err := w.rawDB(t).QueryRow(`SELECT COUNT(*) FROM ` + tb).Scan(&n); err != nil || n != 0 {
			t.Errorf("%s has %d rows after v1.6.1's writes (%v), want 0", tb, n, err)
		}
	}
}

// UPG-4 (settings): the settings table is as v1.6.1 wrote it after the new code
// has answered the settings route, and the new setting reads its documented
// default, `assigned_only`, without a row.
func TestUPG4_SettingsUnchangedAndNewSettingHasItsDefault(t *testing.T) {
	w := newV161World(t)
	before := w.dbStrings(t, `SELECT key || '=' || value_json || '@' || updated_at FROM settings ORDER BY key`)
	if len(before) < 6 {
		t.Fatalf("settings of the fixture: %v", before)
	}
	set := w.getObj(t, "admin", "/api/v1/admin/settings")["settings"].(map[string]any)
	if set["manager_take_back"] != "assigned_only" {
		t.Errorf("manager_take_back = %v, want assigned_only", set["manager_take_back"])
	}
	_ = w.getObj(t, "admin", "/api/v1/me")
	_ = w.getObj(t, "admin", "/api/v1/admin/users")
	if after := w.dbStrings(t, `SELECT key || '=' || value_json || '@' || updated_at FROM settings ORDER BY key`); !reflect.DeepEqual(after, before) {
		t.Errorf("settings rows changed by reading them:\nbefore %v\nafter  %v", before, after)
	}
}

// UPG-4 (rollover): the first month rollover on the upgraded database, with the
// clock where the recorder put it, writes exactly the rows the v1.6.1 rollover
// wrote (rollover.json): same users, periods, types, amounts, ids and times;
// closes the same periods; leaves every balance as recorded; writes no team
// ledger or transfer row; and emits one period.closed event with the same
// number of users.
func TestUPG4_RolloverOnTheUpgradedDatabaseGivesEveryUserWhatV161Gave(t *testing.T) {
	var rec struct {
		Clock         time.Time        `json:"clock"`
		Closed        []string         `json:"periods_closed"`
		Rows          []map[string]any `json:"ledger_rows_written"`
		BalancesAfter map[string]int64 `json:"balances_after_mt"`
	}
	raw, err := readFileFindUp(t, v161Dir+"/rollover.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &rec); err != nil {
		t.Fatal(err)
	}
	if len(rec.Rows) != 14 || len(rec.Closed) != 1 || len(rec.BalancesAfter) != 11 {
		t.Fatalf("the recorded rollover looks wrong: %d rows, %v closed, %d balances", len(rec.Rows), rec.Closed, len(rec.BalancesAfter))
	}
	w := newV161World(t)
	var maxID int64
	if err := w.rawDB(t).QueryRow(`SELECT MAX(id) FROM ledger`).Scan(&maxID); err != nil {
		t.Fatal(err)
	}
	w.clk.Advance(rec.Clock.Sub(w.clk.Now()))
	if !w.clk.Now().Equal(rec.Clock) {
		t.Fatalf("clock %s, recorded %s", w.clk.Now(), rec.Clock)
	}
	closed, err := w.led.RolloverDue(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(closed, rec.Closed) {
		t.Errorf("periods closed %v, v1.6.1 closed %v", closed, rec.Closed)
	}
	type row struct {
		ID, UserID, AmountMT int64
		Period, Type, Reason string
		At                   string
		Hold                 sql.NullInt64
	}
	rs, err := w.rawDB(t).Query(`SELECT id, user_id, period, type, amount_mt, hold_id, reason, created_at FROM ledger WHERE id > ? ORDER BY id`, maxID)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for rs.Next() {
		var r row
		if err := rs.Scan(&r.ID, &r.UserID, &r.Period, &r.Type, &r.AmountMT, &r.Hold, &r.Reason, &r.At); err != nil {
			t.Fatal(err)
		}
		at, _ := time.Parse(time.RFC3339Nano, r.At)
		got = append(got, fmt.Sprintf("%d|%d|%s|%s|%d|%v|%q|%s", r.ID, r.UserID, r.Period, r.Type, r.AmountMT, r.Hold.Valid, r.Reason, at.UTC().Format(time.RFC3339Nano)))
	}
	rs.Close()
	var want []string
	for _, m := range rec.Rows {
		at, _ := time.Parse(time.RFC3339Nano, m["created_at"].(string))
		want = append(want, fmt.Sprintf("%d|%d|%s|%s|%d|%v|%q|%s", int64(m["id"].(float64)), int64(m["user_id"].(float64)), m["period"], m["type"],
			int64(m["amount_mt"].(float64)), m["hold_id"] != nil, m["reason"], at.UTC().Format(time.RFC3339Nano)))
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("rows written by the rollover differ from v1.6.1's\n got:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	for id, mt := range rec.BalancesAfter {
		var uid int64
		fmt.Sscan(id, &uid)
		u, err := w.st.GetUser(context.Background(), uid)
		if err != nil {
			t.Fatal(err)
		}
		if u.BalanceMT != mt {
			t.Errorf("user %s: balance after the rollover %d, v1.6.1 recorded %d", id, u.BalanceMT, mt)
		}
	}
	for _, tb := range []string{"team_token_ledger", "transfers", "manager_monthly_tokens", "reporting_lines"} {
		var n int
		if err := w.rawDB(t).QueryRow(`SELECT COUNT(*) FROM ` + tb).Scan(&n); err != nil || n != 0 {
			t.Errorf("%s has %d rows after the rollover (%v), want 0", tb, n, err)
		}
	}
	// One period.closed event, counting the people v1.6.1 wrote rows for.
	people := map[int64]bool{}
	for _, m := range rec.Rows {
		people[int64(m["user_id"].(float64))] = true
	}
	deadline := time.Now().Add(10 * time.Second)
	var evs []hourglass.Event
	for time.Now().Before(deadline) {
		if evs = w.hook.EventsOfType(hourglass.EventPeriodClosed); len(evs) > 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if len(evs) != 1 {
		t.Fatalf("%d period.closed events, want 1", len(evs))
	}
	if d := evs[0].Data; d["period"] != "2026-11" || d["users"] != len(people) {
		t.Errorf("period.closed data %v, want period 2026-11 and users %d", d, len(people))
	}
	// A second pass writes nothing more.
	if closed, err := w.led.RolloverDue(context.Background()); err != nil || len(closed) != 0 {
		t.Errorf("a second rollover closed %v (%v)", closed, err)
	}
}

// getObj is a GET as one of the fixture's people ("admin" is the local admin).
func (w *v161World) getObj(t *testing.T, who, path string) map[string]any {
	t.Helper()
	rec := w.serve("GET", path, w.sessions[who], false, "")
	if rec.Code != 200 {
		t.Fatalf("GET %s: %d %s", path, rec.Code, rec.Body)
	}
	var m map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func (w *v161World) balance(t *testing.T, who string) int64 {
	t.Helper()
	u, err := w.st.GetUser(context.Background(), w.userIDs[who])
	if err != nil {
		t.Fatal(err)
	}
	return u.BalanceMT
}

// rawDB opens the test's database file next to the store (read: query only).
func (w *v161World) rawDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+w.dbPath+"?mode=ro&_pragma=busy_timeout(10000)")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func (w *v161World) dbStrings(t *testing.T, q string, args ...any) []string {
	t.Helper()
	rs, err := w.rawDB(t).Query(q, args...)
	if err != nil {
		t.Fatal(err)
	}
	defer rs.Close()
	var out []string
	for rs.Next() {
		var s string
		if err := rs.Scan(&s); err != nil {
			t.Fatal(err)
		}
		out = append(out, s)
	}
	return out
}

// UPG-4 (contract): no route, parameter, request field, response code or
// response field of v1.6.1's api/openapi.yaml is missing from today's file, and
// today's file has something v1.6.1's lacks.
func TestUPG4_NoItemOfTheV161ContractIsRemoved(t *testing.T) {
	old := contractShape(t, findUp(t, v161Dir+"/openapi.yaml"))
	cur := contractShape(t, findUp(t, "api/openapi.yaml"))
	if len(old) < 300 {
		t.Fatalf("only %d items found in v1.6.1's contract; the walk is not reading it", len(old))
	}
	var missing []string
	for k := range old {
		if !cur[k] {
			missing = append(missing, k)
		}
	}
	sort.Strings(missing)
	if len(missing) > 0 {
		t.Errorf("%d items of v1.6.1's api/openapi.yaml are not in today's file:\n%s", len(missing), strings.Join(missing, "\n"))
	}
	added := 0
	for k := range cur {
		if !old[k] {
			added++
		}
	}
	if added == 0 {
		t.Error("today's contract has nothing v1.6.1's lacks; the comparison reads the same file twice")
	}
}
