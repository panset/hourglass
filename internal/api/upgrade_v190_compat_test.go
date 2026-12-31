// SPDX-License-Identifier: MIT

package api

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/panset/hourglass/internal/auth"
	"github.com/panset/hourglass/internal/settings"
	"github.com/panset/hourglass/internal/store"
	"github.com/panset/hourglass/pkg/hourglass"
)

// Compatibility with the release v1.9.0 while automated deployment is off
// (DEP-24, DEP-23): today's code on a copy of the database v1.9.0 wrote, asked
// what the recorder asked. The fixture in testdata/upgrade-v1.9.0 was written
// by that release's code; see the README there. The comparison helpers are
// those of the v1.1.0 tests (v110DiffJSON, jsonText).

const v190Dir = "testdata/upgrade-v1.9.0"

// v190Recorded is one recorded request; As names who sent it: a person, a
// service token ("service:viewer") or nobody ("").
type v190Recorded struct {
	v110Recorded
	As string `json:"as"`
}

type v190World struct {
	*uenv
	responses []v190Recorded
	sessions  map[string]*sess
	tokens    map[string]string // by the label after "service:"
}

// v190Session stores the session the recorder used: its id derives from a
// fixed label, so the CSRF token in the answer is the recorded one.
func v190Session(b *backend, u store.User) *sess {
	b.t.Helper()
	raw := sha256.Sum256([]byte("upgrade-v1.9.0-fixture/session/" + u.Username + u.Name))
	sum := sha256.Sum256(raw[:])
	id := hex.EncodeToString(sum[:])
	now := time.Now() // the auth service checks sessions against the wall clock
	if err := b.st.CreateSession(context.Background(), id, u.ID, now, now.Add(time.Hour)); err != nil {
		b.t.Fatal(err)
	}
	return &sess{user: u, cookie: base64.RawURLEncoding.EncodeToString(raw[:]), csrf: b.auth.CSRFToken(id)}
}

// newV190World is today's code on a copy of v1.9.0's database, with the
// runtime, the clock and the zone of the recorder. No poll has run, as in the
// recording.
func newV190World(t *testing.T) *v190World {
	t.Helper()
	raw, err := readFileFindUp(t, v190Dir+"/responses.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Now      time.Time `json:"now"`
		Timezone string    `json:"timezone"`
		Facts    struct {
			UserIDs  map[string]int64 `json:"user_ids"`
			TokenIDs map[string]int64 `json:"service_token_ids"`
		} `json:"facts"`
		Responses []v190Recorded `json:"responses"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Responses) != 361 || len(doc.Facts.UserIDs) != 17 || len(doc.Facts.TokenIDs) != 3 {
		t.Fatalf("the fixture looks wrong: %d responses, %d users, %d tokens", len(doc.Responses), len(doc.Facts.UserIDs), len(doc.Facts.TokenIDs))
	}
	loc, err := time.LoadLocation(doc.Timezone)
	if err != nil {
		t.Fatal(err)
	}
	b := newBackend(t, backendOpts{start: doc.Now, loc: loc, dbCopy: findUp(t, v190Dir+"/hourglass.sqlite3"),
		runtime: Runtime{Provider: "reported", PressureSource: "reported", MeteringPolicy: "default",
			ReportedProviderMaxAge: 10 * time.Minute, ReportedPressureMaxAge: 15 * time.Minute}})
	b.prov.SetName("reported")
	b.pressure.SetName("reported")
	b.policy.SetName("default")
	b.policy.SetFunc(func(h hourglass.HoldState, s hourglass.Snapshot) hourglass.Decision {
		return hourglass.Decision{Reason: "test reason", Meter: h.Hold.MeteringStartedAt != nil || h.Allocation != nil ||
			s.Time.Sub(h.Hold.AcquiredAt) >= 2*time.Hour}
	})
	w := &v190World{uenv: &uenv{b}, responses: doc.Responses, sessions: map[string]*sess{}, tokens: map[string]string{}}
	for name, id := range doc.Facts.UserIDs {
		u, err := w.st.GetUser(context.Background(), id)
		if err != nil {
			t.Fatal(err)
		}
		w.sessions[name] = v190Session(b, u)
	}
	for label, id := range doc.Facts.TokenIDs {
		sum := sha256.Sum256([]byte("upgrade-v1.9.0-fixture/" + label))
		w.tokens[label] = auth.FormatServiceToken(id, hex.EncodeToString(sum[:]))
	}
	return w
}

func (w *v190World) send(t *testing.T, r v190Recorded) (int, any) {
	t.Helper()
	body := ""
	if r.Request.Body != nil {
		b, err := json.Marshal(r.Request.Body)
		if err != nil {
			t.Fatal(err)
		}
		body = string(b)
	}
	var rec *httptest.ResponseRecorder
	if label, isService := strings.CutPrefix(r.As, "service:"); isService {
		if w.tokens[label] == "" {
			t.Fatalf("%s: no token %q", r.Name, label)
		}
		rec = w.serveService(r.Request.Method, r.Request.Path, w.tokens[label], body)
	} else if r.As == "" {
		rec = w.serve(r.Request.Method, r.Request.Path, nil, false, body)
	} else {
		if w.sessions[r.As] == nil {
			t.Fatalf("%s: no session of %q", r.Name, r.As)
		}
		rec = w.serve(r.Request.Method, r.Request.Path, w.sessions[r.As], r.Request.Method != "GET", body)
	}
	var got any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		got = rec.Body.String()
	}
	return rec.Code, got
}

// v190Mask replaces, in today's answer, the two values the recorder replaced
// in v1.9.0's, by the same rule: an issued token is random, and the last use of
// the account's tokens is the wall clock. A value of another shape stays, and
// so is reported as a difference.
func v190Mask(name string, got any) {
	m, ok := got.(map[string]any)
	if !ok {
		return
	}
	switch name {
	case "write_service_token_issue_admin":
		if s, _ := m["token"].(string); strings.HasPrefix(s, auth.ServiceTokenPrefix) {
			m["token"] = "<token>"
		}
	case "write_service_account_put_admin":
		tokens, _ := m["tokens"].([]any)
		for _, x := range tokens {
			tk, _ := x.(map[string]any)
			if s, _ := tk["last_used_at"].(string); s != "" {
				if _, err := time.Parse(time.RFC3339Nano, s); err == nil {
					tk["last_used_at"] = "<last_used_at>"
				}
			}
		}
	}
}

// DEP-24: with automated deployment off, as an upgrade leaves it, every
// response v1.9.0 recorded is reproduced: the requests are replayed in the
// recorded order on a copy of its database, reads first and then the writes,
// and each answer has the same status and the same fields with the same
// values. The allow-list of differences is empty, so there is none: an added
// field fails the test like a removed or a changed one.
func TestDEP24_V190ResponsesAreUnchangedWhileOff(t *testing.T) {
	w := newV190World(t)
	ctx := context.Background()
	checkOff := func(when string) {
		t.Helper()
		if mode, err := settings.LoadAutomationMode(ctx, w.st); err != nil || mode != settings.AutomationOff {
			t.Errorf("%s: automated deployment is %q (%v), want off", when, mode, err)
		}
		if _, err := w.st.GetSetting(ctx, settings.KeyAutomatedDeployment); !errors.Is(err, store.ErrNotFound) {
			t.Errorf("%s: the settings row %s: %v, want none", when, settings.KeyAutomatedDeployment, err)
		}
	}
	checkOff("after the upgrade")
	writes := 0
	for _, r := range w.responses {
		status, got := w.send(t, r)
		if r.Request.Method != "GET" {
			writes++
		}
		if status != r.Status {
			t.Errorf("%s: %s %s answered %d, v1.9.0 answered %d (%s)", r.Name, r.Request.Method, r.Request.Path, status, r.Status, jsonText(got))
			continue
		}
		v190Mask(r.Name, got)
		var diffs []v110Diff
		v110DiffJSON("", r.Response, got, &diffs)
		for _, d := range diffs {
			t.Errorf("%s: %s %s differs from v1.9.0: %s", r.Name, r.Request.Method, r.Request.Path, d)
		}
	}
	if writes != 45 {
		t.Errorf("%d of the replayed requests are writes, want 45", writes)
	}
	checkOff("after v1.9.0's writes")
	t.Logf("compared %d recorded v1.9.0 responses (%d writes)", len(w.responses), writes)
}

// DEP-24 (contract): no route, parameter, request field, response code or
// response field of v1.9.0's api/openapi.yaml is missing from today's, and no
// request that v1.9.0 accepted now needs more. (The contract tests check that
// today's file and the handlers agree.) Today's file may equal v1.9.0's.
func TestDEP24_NothingOfTheV190ContractIsRemoved(t *testing.T) {
	oldPath, curPath := findUp(t, v190Dir+"/openapi.yaml"), findUp(t, "api/openapi.yaml")
	old, cur := contractShape(t, oldPath), contractShape(t, curPath)
	routes := 0
	var missing []string
	for k := range old {
		if strings.HasPrefix(k, "route ") {
			routes++
		}
		if !cur[k] {
			missing = append(missing, k)
		}
	}
	if routes != 61 {
		t.Fatalf("%d routes found in v1.9.0's contract, want 61; the walk is not reading it", routes)
	}
	sort.Strings(missing)
	if len(missing) > 0 {
		t.Errorf("%d items of v1.9.0's api/openapi.yaml are not in today's file:\n%s", len(missing), strings.Join(missing, "\n"))
	}
	oldReq := contractRequired(t, oldPath)
	if len(oldReq) < 20 {
		t.Fatalf("only %d required items found in v1.9.0's contract; the walk is not reading it", len(oldReq))
	}
	var gained []string
	for k := range contractRequired(t, curPath) {
		if !oldReq[k] && v110GainedByAnExistingRequest(old, k) {
			gained = append(gained, k)
		}
	}
	sort.Strings(gained)
	if len(gained) > 0 {
		t.Errorf("%d request items are required in today's file and were not in v1.9.0's:\n%s", len(gained), strings.Join(gained, "\n"))
	}
}

// DEP-23: an upgrade gives no existing service account a scope. The scopes
// stored for each account are the ones v1.9.0 stored, and each token still
// passes the check of exactly those scopes. The check runs for every scope
// today's code knows, so a scope added after v1.9.0 must refuse both accounts,
// "reporter" included, which held every scope v1.9.0 had.
func TestDEP23_UpgradedAccountsHoldNoNewScope(t *testing.T) {
	v190Scopes := []string{"state:read", "pressure:write", "deployments:write", "holds:release", "weights:write"}
	want := map[string][]string{"reporter": v190Scopes, "viewer": {"state:read"}}

	w := newV190World(t)
	accounts, err := w.st.ListServiceAccounts(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	got := map[string][]string{}
	for _, a := range accounts {
		got[a.Name] = a.Scopes
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("scopes after the upgrade %v, v1.9.0 stored %v", got, want)
	}

	all := auth.Scopes()
	for _, s := range v190Scopes {
		if !slices.Contains(all, s) {
			t.Errorf("the scope %s of v1.9.0 is gone", s)
		}
	}
	ok := http.HandlerFunc(func(rw http.ResponseWriter, _ *http.Request) { rw.WriteHeader(http.StatusNoContent) })
	for name, scopes := range want {
		for _, s := range all {
			req := httptest.NewRequest("GET", auth.IntegrationPrefix+"probe", nil)
			req.Header.Set("Authorization", "Bearer "+w.tokens[name])
			rec := httptest.NewRecorder()
			w.auth.ServiceRoute(s, ok).ServeHTTP(rec, req)
			code := http.StatusForbidden
			if slices.Contains(scopes, s) {
				code = http.StatusNoContent
			}
			if rec.Code != code {
				t.Errorf("%s on a route of scope %s: %d, want %d", name, s, rec.Code, code)
			}
		}
	}
}
