// SPDX-License-Identifier: MIT

package api

// NFR (spec, "Scale and performance"): up to 200 users, 100 setups and
// 5-minute polling; any API call answers in under 500 ms on that data.
//
// TestNFR_ApiUnder500msAtSpecScale seeds a data set of that shape and times
// every GET route of the route table through the real router.
//
//   - Default run (CI): a reduced data set of the same shape, twice at two
//     sizes. Every route must run the same number of SQL statements at both
//     sizes (a per-row query creeping back makes the count grow with the data
//     set) and answer inside a generous time bound.
//   - Full size: HOURGLASS_SCALE_TEST=1 seeds 200 users, 100 setups, 100 active
//     holds and 18 days of 5-minute polls (518,400 usage samples and ledger
//     debits; seeding takes about half a minute), requires every route under
//     500 ms and logs each route's time and one collector poll's time. See
//     CONTRIBUTING.md.

import (
	"context"
	"fmt"
	"net/http/httptest"
	"os"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/panset/hourglass/internal/reported"
	"github.com/panset/hourglass/internal/settings"
	"github.com/panset/hourglass/internal/store"
)

// scaleShape is the size of a seeded data set.
type scaleShape struct{ users, setups, holds, days int }

var (
	fullScale    = scaleShape{users: 200, setups: 100, holds: 100, days: 18}
	reducedSmall = scaleShape{users: 12, setups: 6, holds: 6, days: 1}
	reducedLarge = scaleShape{users: 48, setups: 24, holds: 24, days: 1}
)

type scaleEnv struct {
	b         *backend
	devs      []sess
	hold      sess  // a developer who holds setups
	holdID    int64 // one active hold owned by that developer
	requestID int64 // a deployment request of that hold
	admin     sess
	free      sess   // a developer with no hold
	mgr       sess   // a manager + developer whose team is every developer (manager roles, MGR-9)
	svc       string // a service token with every scope
	polls     int
	seeded    time.Duration
}

// seedScale fills the database as 5-minute polling would have: per poll one
// collector run and pressure sample, and per active hold a usage sample and a
// ledger debit. Holds are spread two per user over the first users.
func seedScale(t *testing.T, sh scaleShape) *scaleEnv {
	t.Helper()
	start := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	now := start.Add(time.Duration(sh.days) * 24 * time.Hour)
	b := newBackend(t, backendOpts{start: now,
		runtime: Runtime{ReportedProviderMaxAge: 10 * time.Minute, ReportedPressureMaxAge: 10 * time.Minute}})
	ctx := context.Background()
	t0 := time.Now()
	e := &scaleEnv{b: b}
	// Pending users in proportion to the size, so a per-user query in the
	// status=pending path changes the statement count between the two sizes.
	pending := max(2, sh.users/6)
	for i := 0; i < sh.users-pending; i++ {
		role := store.RoleDeveloper
		if i%40 == 0 {
			role = store.RoleAdmin
		}
		e.devs = append(e.devs, b.newUser(fmt.Sprintf("user-%03d", i), store.StatusActive, role))
	}
	for i := 0; i < pending; i++ {
		b.newUser(fmt.Sprintf("pending-%03d", i), store.StatusPending)
	}
	tiers := []string{"t1", "t2", "t3"}
	var setupIDs []int64
	for i := 0; i < sh.setups; i++ {
		id, err := b.st.CreateSetup(ctx, store.Setup{Name: fmt.Sprintf("lab-%03d", i), Enabled: true,
			Labels: map[string]string{"tier": tiers[i%3], "site": fmt.Sprintf("s%d", i%4)}, DetailsJSON: `{"note":"x"}`})
		if err != nil {
			t.Fatal(err)
		}
		setupIDs = append(setupIDs, id)
	}
	type hh struct{ id, user int64 }
	var hs []hh
	for i := 0; i < sh.holds; i++ {
		u := e.devs[i/2].user.ID
		h, err := b.st.CreateHold(ctx, setupIDs[i], u, start)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := b.st.SetMeteringStarted(ctx, h.ID, start); err != nil {
			t.Fatal(err)
		}
		hs = append(hs, hh{h.ID, u})
	}
	for p := start.Add(5 * time.Minute); !p.After(now); p = p.Add(5 * time.Minute) {
		e.polls++
	}
	for p := start.Add(5 * time.Minute); !p.After(now); {
		end := p.Add(24 * time.Hour)
		err := b.st.Tx(ctx, func(tx *store.Tx) error {
			for ; p.Before(end) && !p.After(now); p = p.Add(5 * time.Minute) {
				run, err := tx.StartCollectorRun(ctx, p)
				if err != nil {
					return err
				}
				if err := tx.FinishCollectorRun(ctx, run, p.Add(time.Second), true, ""); err != nil {
					return err
				}
				if err := tx.InsertPressureSample(ctx, store.PressureSample{PolledAt: p, Source: "inventory", Raw: 0.8, Smoothed: 0.8, Multiplier: 2}); err != nil {
					return err
				}
				for _, h := range hs {
					hid := h.id
					if _, err := tx.InsertUsageSample(ctx, store.UsageSample{HoldID: hid, PolledAt: p, Weight: 2, Pressure: 0.8, Multiplier: 2, DebitMT: 333, Reason: "metering"}); err != nil {
						return err
					}
					if _, err := tx.AppendLedger(ctx, store.LedgerEntry{UserID: h.user, Period: "2026-11", Type: "debit", AmountMT: -333, HoldID: &hid}, "2026-11", p); err != nil {
						return err
					}
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	e.seeded = time.Since(t0)
	e.hold, e.admin, e.free = e.devs[1], e.devs[0], e.devs[len(e.devs)-1]
	for _, h := range hs {
		if h.user == e.hold.user.ID {
			e.holdID = h.id
			break
		}
	}
	// Automated deployment on, with a form and a request of the caller.
	if err := b.st.PutSetting(ctx, settings.KeyAutomatedDeployment, `"on"`, nil, now); err != nil {
		t.Fatal(err)
	}
	b.saveForm(neutralFields)
	h, err := b.st.GetHold(ctx, e.holdID)
	if err != nil {
		t.Fatal(err)
	}
	if e.requestID, err = b.st.NextDeploymentRequestID(ctx); err != nil {
		t.Fatal(err)
	}
	if err := b.st.InsertDeploymentRequest(ctx, store.DeploymentRequest{ID: e.requestID, HoldID: h.ID, SetupID: h.SetupID, UserID: h.UserID,
		Action: store.DeploymentUndeploy, Phase: store.DeploymentDue, DueAt: &now, FormatVersion: 1, FormJSON: `{"fields":[]}`,
		AnswersJSON: `{}`, CreatedMode: "on", CreatedAt: now}); err != nil {
		t.Fatal(err)
	}
	// Manager roles: a manager over every developer, half of them through a
	// sub-manager, with team tokens, an assignment and a take-back, so the
	// team routes read real rows and their statement count can be compared
	// between the two sizes.
	e.mgr = b.newUser("scale-manager", store.StatusActive, store.RoleDeveloper, store.RoleManager)
	sub := b.newUser("scale-sub-manager", store.StatusActive, store.RoleManager)
	if err := b.st.SetReportingLine(ctx, sub.user.ID, e.mgr.user.ID, nil, b.clk.Now()); err != nil {
		t.Fatal(err)
	}
	for i, d := range e.devs {
		m := e.mgr.user.ID
		if i%2 == 1 {
			m = sub.user.ID
		}
		if err := b.st.SetReportingLine(ctx, d.user.ID, m, nil, b.clk.Now()); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := b.led.GrantTeam(ctx, b.admin.ID, e.mgr.user.ID, 100000, "scale"); err != nil {
		t.Fatal(err)
	}
	if _, err := b.led.Assign(ctx, e.mgr.user.ID, e.devs[2].user.ID, "own", 5000, "scale"); err != nil {
		t.Fatal(err)
	}
	if _, err := b.led.Assign(ctx, e.mgr.user.ID, sub.user.ID, "team", 5000, "scale"); err != nil {
		t.Fatal(err)
	}
	if _, err := b.led.TakeBack(ctx, e.mgr.user.ID, e.devs[2].user.ID, "own", 1000, "scale", nil); err != nil {
		t.Fatal(err)
	}
	// A stored pressure report and a deployment report naming every other setup.
	e.svc = b.mintServiceAccount("scale-svc", allScopes()...).token
	rep := reported.New(b.st, b.clk)
	var dep []reported.Deployment
	for i := 0; i < sh.setups; i += 2 {
		dep = append(dep, reported.Deployment{Setup: fmt.Sprintf("lab-%03d", i), Labels: map[string]string{"cluster": "c1"}})
	}
	if _, err := rep.SubmitDeployments(ctx, "scale-svc", nil, dep); err != nil {
		t.Fatal(err)
	}
	if _, err := rep.SubmitPressure(ctx, "scale-svc", 0.8, nil); err != nil {
		t.Fatal(err)
	}
	return e
}

type scaleRoute struct {
	who   string
	s     *sess
	path  string
	token string // a service token, for the integration routes
}

// scaleRoutes is every GET route of the route table, each with the caller its
// access level needs, plus the filtered variants the dashboard uses.
func (e *scaleEnv) scaleRoutes() []scaleRoute {
	var out []scaleRoute
	for _, r := range routes {
		if r.Method != "GET" {
			continue
		}
		// Integration routes take a service token, not a session.
		if r.Access == AccessService {
			out = append(out, scaleRoute{who: "svc", path: r.Pattern, token: e.svc})
			continue
		}
		path := r.Pattern
		switch path {
		case "/api/v1/holds/{id}/transfer-recipients":
			path = strings.ReplaceAll(path, "{id}", fmt.Sprint(e.holdID)) + "?q=user"
		case "/api/v1/deployment-requests/{id}":
			path = strings.ReplaceAll(path, "{id}", fmt.Sprint(e.requestID))
		case "/api/v1/me/ledger", "/api/v1/me/usage":
			path += "?period=2026-11"
		}
		who, s := "dev", &e.hold
		switch r.Access {
		case AccessAdmin:
			who, s = "admin", &e.admin
		case AccessManager:
			who, s = "manager", &e.mgr
		case AccessPublic:
			who, s = "none", nil
		}
		path = strings.ReplaceAll(path, "{id}", fmt.Sprint(e.mgr.user.ID))
		out = append(out, scaleRoute{who: who, s: s, path: path})
		switch path {
		case "/api/v1/setups":
			out = append(out, scaleRoute{who: who, s: s, path: path + "?selector=tier%3Dt2"}, scaleRoute{who: "admin", s: &e.admin, path: path})
		case "/api/v1/admin/users":
			out = append(out, scaleRoute{who: who, s: s, path: path + "?status=pending"})
		}
	}
	return out
}

// timeRoute serves path n times and returns the sorted times, the status of
// the last answer and the statements one request ran.
func (e *scaleEnv) timeRoute(r scaleRoute, n int) (ds []time.Duration, code, size int, stmts int64) {
	for i := 0; i < n; i++ {
		before := e.b.st.StatementCount()
		t1 := time.Now()
		var rec *httptest.ResponseRecorder
		if r.token != "" {
			rec = e.b.serveService("GET", r.path, r.token, "")
		} else {
			rec = e.b.serve("GET", r.path, r.s, false, "")
		}
		ds = append(ds, time.Since(t1))
		code, size, stmts = rec.Code, rec.Body.Len(), e.b.st.StatementCount()-before
	}
	sort.Slice(ds, func(i, j int) bool { return ds[i] < ds[j] })
	return ds, code, size, stmts
}

func isAPIDataRoute(p string) bool {
	return len(p) > 8 && p[:8] == "/api/v1/" && p != "/api/v1/auth/methods"
}

func TestNFR_ApiUnder500msAtSpecScale(t *testing.T) {
	full := os.Getenv("HOURGLASS_SCALE_TEST") != ""
	if full {
		runFullScale(t)
		return
	}
	small, large := seedScale(t, reducedSmall), seedScale(t, reducedLarge)
	for i, r := range small.scaleRoutes() {
		lr := large.scaleRoutes()[i]
		_, c1, _, n1 := small.timeRoute(r, 1)
		ds, c2, _, n2 := large.timeRoute(lr, 3)
		if isAPIDataRoute(r.path) && (c1 != 200 || c2 != 200) {
			t.Errorf("%s %s: status %d / %d", r.who, r.path, c1, c2)
		}
		if n1 != n2 {
			t.Errorf("%s %s runs %d statements on %d users / %d setups and %d on %d / %d: a per-row query has crept in",
				r.who, r.path, n1, reducedSmall.users, reducedSmall.setups, n2, reducedLarge.users, reducedLarge.setups)
		}
		if ds[2] > 400*time.Millisecond { // generous: the data set is tiny
			t.Errorf("%s %s took %s on the reduced data set", r.who, r.path, ds[2])
		}
	}
}

func runFullScale(t *testing.T) {
	e := seedScale(t, fullScale)
	t.Logf("seeded %d users, %d setups, %d holds, %d polls (%d usage samples) in %s",
		fullScale.users, fullScale.setups, fullScale.holds, e.polls, e.polls*fullScale.holds, e.seeded.Round(time.Second))
	for _, r := range e.scaleRoutes() {
		ds, code, size, stmts := e.timeRoute(r, 7)
		flag := ""
		if ds[len(ds)-1] > 500*time.Millisecond {
			flag = "  OVER 500ms"
			t.Errorf("%s %s: worst %s is over 500 ms", r.who, r.path, ds[len(ds)-1])
		}
		if isAPIDataRoute(r.path) && code != 200 {
			t.Errorf("%s %s: status %d", r.who, r.path, code)
		}
		t.Logf("%-5s %-44s %d %8d B %3d stmts  best %6.1f ms  median %6.1f ms  worst %6.1f ms%s", r.who, r.path, code, size, stmts,
			ms(ds[0]), ms(ds[len(ds)/2]), ms(ds[len(ds)-1]), flag)
	}
	// One acquire as a write, then one collector poll over the full data.
	ctx := context.Background()
	sid, err := e.b.st.CreateSetup(ctx, store.Setup{Name: "lab-free", Enabled: true, Labels: map[string]string{}, DetailsJSON: `{}`})
	if err != nil {
		t.Fatal(err)
	}
	t1 := time.Now()
	rec := e.b.serve("POST", fmt.Sprintf("/api/v1/setups/%d/acquire", sid), &e.free, true, "")
	t.Logf("dev   POST acquire %d in %.1f ms", rec.Code, ms(time.Since(t1)))
	t1 = time.Now()
	e.b.clk.Advance(5 * time.Minute)
	err = e.b.col.RunOnce(ctx)
	t.Logf("collector poll over %d holds: err=%v in %.1f ms", fullScale.holds, err, ms(time.Since(t1)))
	if err != nil {
		t.Error(err)
	}
	// The start-up rebuild of every balance cache (LED-2), which also ends each rollover.
	t1 = time.Now()
	rep, err := e.b.led.RepairBalances(ctx)
	t.Logf("rebuild of %d balance caches: err=%v changed=%d in %.1f ms", fullScale.users, err, rep.Changed, ms(time.Since(t1)))
	if err != nil || rep.Changed != 0 {
		t.Errorf("rebuild at full scale: %+v %v (the caches should already be right)", rep, err)
	}
}

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }
