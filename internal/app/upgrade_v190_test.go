// SPDX-License-Identifier: MIT

package app

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/panset/hourglass/internal/settings"
	"github.com/panset/hourglass/internal/store"
	"github.com/panset/hourglass/pkg/hourglass"
	"github.com/panset/hourglass/pkg/hourglasstest"
)

// DEP-30 at the level of the binary: the database v1.9.0 wrote
// (testdata/upgrade-v1.9.0, schema version 11) is opened by the application's
// Run. See internal/store/migrate0012_test.go for the migration alone and
// internal/api/upgrade_v190_compat_test.go for the recorded answers.

func readV190File(t *testing.T, name string) []byte {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		b, err := os.ReadFile(filepath.Join(dir, "testdata", "upgrade-v1.9.0", name))
		if err == nil {
			return b
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatalf("testdata/upgrade-v1.9.0/%s not found above the working directory (Bazel: is it in the test's data?)", name)
		}
		dir = parent
	}
}

// The configuration the fixture was recorded with, in v1.9.0's keys only.
const v190Config = `timezone: Europe/Berlin
provider: {type: reported, config: {max_age: 10m}}
pressure: {type: reported, config: {max_age: 15m}}
metering: {type: default}
`

// Stand-ins for the bundled extensions of that configuration, which this
// package may not import. The provider and the pressure source read the
// reports stored in the database (storedreports_test.go), so the first poll
// sees the deployments v1.9.0 last saw. The policy decides as the bundled
// default does.
type (
	v190Provider struct{ storedProvider }
	v190Pressure struct{ storedPressure }
)

func (v190Provider) Name() string { return "reported" }
func (v190Pressure) Name() string { return "reported" }

var registerV190Once sync.Once

func registerV190Extensions() {
	registerV190Once.Do(func() {
		hourglass.RegisterProvider("reported", func(json.RawMessage) (hourglass.ResourceProvider, error) { return v190Provider{}, nil })
		hourglass.RegisterPressureSource("reported", func(json.RawMessage) (hourglass.PressureSource, error) { return v190Pressure{}, nil })
		hourglass.RegisterMeteringPolicy("default", func(json.RawMessage) (hourglass.MeteringPolicy, error) {
			p := hourglasstest.NewFakePolicy()
			p.SetName("default")
			p.SetFunc(func(h hourglass.HoldState, s hourglass.Snapshot) hourglass.Decision {
				return hourglass.Decision{Reason: "test reason", Meter: h.Hold.MeteringStartedAt != nil || h.Allocation != nil ||
					s.Time.Sub(h.Hold.AcquiredAt) >= 2*time.Hour}
			})
			return p, nil
		})
	})
}

type v190Doc struct {
	Now   time.Time `json:"now"`
	Facts struct {
		Balances map[string]int64 `json:"balances_mt"`
		Sums     map[string]int64 `json:"period_sums_mt"`
		Charges  map[string]int64 `json:"hold_charges_mt"`
		HoldIDs  map[string]int64 `json:"hold_ids"`
		UserIDs  map[string]int64 `json:"user_ids"`
		Rows     map[string]int   `json:"rows_per_table"`
	} `json:"facts"`
}

// v190State is everything an upgrade could change in the file.
type v190State struct {
	version   int
	master    []string // every schema object with its SQL
	dump      tableDump
	sequences map[string]int64
}

func readV190State(t *testing.T, db string) v190State {
	t.Helper()
	// The last connection of a stopped Run can still be closing, which locks the
	// file; see TestDEP30_FailedMigration0012LeavesTheDatabaseAsItWas. The helpers
	// below append "?mode=ro" to the path and set no busy timeout, so the path
	// brings one, and "unused" takes in what they append.
	db += "?mode=ro&_pragma=busy_timeout(10000)&unused="
	return v190State{schemaVersion(t, db), masterSQL(t, db), dumpTables(t, db, nil), sqliteSequences(t, db)}
}

// copyV190Database writes v1.9.0's database to a new config's database path.
func copyV190Database(t *testing.T) (cfg, db string, doc v190Doc, before v190State) {
	t.Helper()
	registerV190Extensions()
	if err := json.Unmarshal(readV190File(t, "responses.json"), &doc); err != nil {
		t.Fatal(err)
	}
	cfg, db = writeConfig(t, v190Config)
	if err := os.WriteFile(db, readV190File(t, "hourglass.sqlite3"), 0o600); err != nil {
		t.Fatal(err)
	}
	before = readV190State(t, db)
	if before.version != 11 {
		t.Fatalf("the fixture is at schema %d, want 11", before.version)
	}
	if len(before.dump.columns) != len(doc.Facts.Rows) || len(doc.Facts.Rows) == 0 {
		t.Fatalf("%d tables in the fixture, %d recorded", len(before.dump.columns), len(doc.Facts.Rows))
	}
	for tb, n := range doc.Facts.Rows {
		if len(before.dump.rows[tb]) != n {
			t.Fatalf("table %s: %d rows in the fixture, %d recorded", tb, len(before.dump.rows[tb]), n)
		}
	}
	return cfg, db, doc, before
}

// addedRows returns the rows of got that are not in want, and fails on every
// row of want that is gone or changed. Equal rows are counted, not merged.
func addedRows(t *testing.T, what, table string, want, got []string) []string {
	t.Helper()
	left := map[string]int{}
	for _, r := range want {
		left[r]++
	}
	var added []string
	for _, r := range got {
		if left[r] > 0 {
			left[r]--
		} else {
			added = append(added, r)
		}
	}
	for r, n := range left {
		if n > 0 {
			t.Errorf("%s: table %s: a row of v1.9.0 is gone or changed: %s", what, table, r)
		}
	}
	return added
}

// DEP-30: the application's Run, started on a copy of v1.9.0's database with
// v1.9.0's configuration, migrates it and keeps every row of every table, holds
// in every state included. A restart applies nothing and keeps them too.
//
// The clock stands where the fixture ends, so nothing is due: no charge, no
// rollover, no compaction, no prune. The rows a start of v1.9.0 itself adds
// then are the only ones allowed besides the migration's own: the seed marker
// of the first start on a database without it (SET-7), and one successful run
// of the collector per start.
func TestDEP30_V190DatabaseUpgradesAtStartAndKeepsEveryRow(t *testing.T) {
	cfg, db, doc, before := copyV190Database(t)
	for state, where := range map[string]string{
		"active, never deployed":      `released_at IS NULL AND release_requested_at IS NULL AND transfer_to IS NULL AND deployed_at IS NULL`,
		"active, deployed":            `released_at IS NULL AND release_requested_at IS NULL AND transfer_to IS NULL AND deployed_at IS NOT NULL`,
		"pending release":             `released_at IS NULL AND release_requested_at IS NOT NULL`,
		"offered for transfer":        `released_at IS NULL AND transfer_to IS NOT NULL`,
		"released":                    `released_at IS NOT NULL`,
		"taken over from another one": `previous_hold_id IS NOT NULL`,
	} {
		if countWhere(t, db, `SELECT COUNT(*) FROM holds WHERE `+where) == 0 {
			t.Errorf("the fixture has no hold that is %s", state)
		}
	}
	now := store.FormatTime(doc.Now)

	var afterFirst v190State
	for i, what := range []string{"first start", "restart"} {
		starts := i + 1
		r := startWithClock(t, cfg, db, hourglasstest.NewFakeClock(doc.Now))
		if code, body := get(t, r.base+"/healthz"); code != 200 || !strings.Contains(body, `"database":"ok"`) {
			t.Fatalf("%s: healthz: %d %s", what, code, body)
		}
		waitForFirstPoll(t, db, len(before.dump.rows["collector_runs"])+i)
		if err := r.stop(); err != nil {
			t.Fatal(err)
		}
		if out := r.out.String(); strings.Contains(out, "some were wrong") {
			t.Errorf("%s: a balance cache had to be repaired:\n%s", what, out)
		}
		after := readV190State(t, db)

		if after.version != store.SchemaVersion() || after.version < 12 {
			t.Fatalf("%s: schema version %d, want %d, at least 12", what, after.version, store.SchemaVersion())
		}
		for tb, cols := range before.dump.columns {
			if !reflect.DeepEqual(after.dump.columns[tb], cols) {
				t.Errorf("%s: table %s has the columns %v, had %v", what, tb, after.dump.columns[tb], cols)
				continue
			}
			added := addedRows(t, what, tb, before.dump.rows[tb], after.dump.rows[tb])
			var want []string
			switch tb {
			case "schema_migrations":
				if len(added) != after.version-before.version {
					t.Errorf("%s: %d migrations applied, want %d: %v", what, len(added), after.version-before.version, added)
				}
				continue
			case "settings":
				want = []string{`string:seed_state|string:{"state":"existing_database"}|<nil>:<nil>|string:` + now}
			case "collector_runs":
				for n := 1; n <= starts; n++ {
					want = append(want, fmt.Sprintf("int64:%d|string:%s|string:%s|int64:1|string:", len(before.dump.rows[tb])+n, now, now))
				}
			}
			if !reflect.DeepEqual(added, want) {
				t.Errorf("%s: table %s: added rows %q, want %q", what, tb, added, want)
			}
		}
		for tb := range after.dump.columns {
			if _, old := before.dump.columns[tb]; !old && len(after.dump.rows[tb]) != 0 {
				t.Errorf("%s: the new table %s has %d rows, want none", what, tb, len(after.dump.rows[tb]))
			}
		}
		// An id that was used before the upgrade is never handed out again. The
		// poll offers each metered hold's sample of this moment once more; the
		// stored one stays, but SQLite counts the refused insert.
		for tb, seq := range before.sequences {
			if tb == "collector_runs" {
				seq += int64(starts)
			}
			if got := after.sequences[tb]; got != seq && (tb != "usage_samples" || got < seq) {
				t.Errorf("%s: sqlite_sequence of %s is %d, want %d", what, tb, got, seq)
			}
		}
		checkV190ReadsBack(t, what, db, doc)
		if i == 0 {
			afterFirst = after
		} else if !reflect.DeepEqual(after.dump.rows["schema_migrations"], afterFirst.dump.rows["schema_migrations"]) ||
			!reflect.DeepEqual(after.master, afterFirst.master) {
			t.Error("the restart applied a migration or changed the schema")
		}
	}
}

// checkV190ReadsBack: today's store reads the recorded balances, period sums
// and hold charges; the file is sound; and automated deployment is off.
func checkV190ReadsBack(t *testing.T, what, db string, doc v190Doc) {
	t.Helper()
	st, err := store.Open(db)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	ctx := context.Background()
	bal, sums := map[string]int64{}, map[string]int64{}
	for _, id := range doc.Facts.UserIDs {
		u, err := st.GetUser(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		bal[fmt.Sprint(id)] = u.BalanceMT
		for _, p := range []string{"2026-10", "2026-11", "2026-12"} {
			k := fmt.Sprintf("%d/%s", id, p)
			if sums[k], err = st.SumLedger(ctx, id, p, ""); err != nil {
				t.Fatal(err)
			}
		}
	}
	var holdIDs []int64
	for _, id := range doc.Facts.HoldIDs {
		holdIDs = append(holdIDs, id)
	}
	ch, err := st.HoldCharges(ctx, holdIDs)
	if err != nil {
		t.Fatal(err)
	}
	charges := map[string]int64{}
	for id, mt := range ch {
		charges[fmt.Sprint(id)] = mt
	}
	for _, c := range []struct {
		name      string
		got, want map[string]int64
	}{{"balances", bal, doc.Facts.Balances}, {"period sums", sums, doc.Facts.Sums}, {"hold charges", charges, doc.Facts.Charges}} {
		if len(c.want) == 0 || !reflect.DeepEqual(c.got, c.want) {
			t.Errorf("%s: %s %v, v1.9.0 recorded %v", what, c.name, c.got, c.want)
		}
	}
	if mode, err := settings.LoadAutomationMode(ctx, st); err != nil || mode != settings.AutomationOff {
		t.Errorf("%s: automated deployment is %q (%v), want off", what, mode, err)
	}
	checkSound(t, what, db)
}

func checkSound(t *testing.T, what, db string) {
	t.Helper()
	h, err := sql.Open("sqlite", "file:"+db+"?mode=ro")
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()
	var integrity string
	var violations int
	if err := h.QueryRow(`PRAGMA integrity_check`).Scan(&integrity); err != nil {
		t.Fatal(err)
	}
	if err := h.QueryRow(`SELECT COUNT(*) FROM pragma_foreign_key_check`).Scan(&violations); err != nil {
		t.Fatal(err)
	}
	if integrity != "ok" || violations != 0 {
		t.Errorf("%s: integrity %q, %d foreign-key violations", what, integrity, violations)
	}
}

// DEP-30: when migration 0012 fails at its last statement, Run returns an error
// that names it and never serves, and the file is as v1.9.0 left it: schema,
// rows, id sequences and version. The failure is an index planted under the
// name of the last object 0012 creates; once it is gone, the same start works.
func TestDEP30_FailedMigration0012LeavesTheDatabaseAsItWas(t *testing.T) {
	const last = "deployment_requests_phase_run_at"
	cfg, db, doc, _ := copyV190Database(t)
	exec := func(q string) {
		t.Helper()
		h, err := sql.Open("sqlite", "file:"+db)
		if err != nil {
			t.Fatal(err)
		}
		defer h.Close()
		if _, err := h.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	exec(`CREATE INDEX ` + last + ` ON users (email)`)
	before := readV190State(t, db)

	for _, what := range []string{"first attempt", "second attempt"} {
		out := startFailing(t, cfg, db)
		if !strings.Contains(out, "migration 0012_deployment_requests") || !strings.Contains(out, last) {
			t.Errorf("%s: Run's error does not name migration 0012_deployment_requests and %s: %s", what, last, out)
		}
		if strings.Contains(out, "http listening") {
			t.Errorf("%s: the application served on a database it could not migrate", what)
		}
		after := readV190State(t, db)
		if after.version != 11 {
			t.Errorf("%s: schema version %d, want 11 (v1.9.0 refuses anything above)", what, after.version)
		}
		if !reflect.DeepEqual(after.master, before.master) {
			t.Errorf("%s: the schema changed\nbefore %v\nafter  %v", what, before.master, after.master)
		}
		if !reflect.DeepEqual(after.dump, before.dump) {
			t.Errorf("%s: a column or a row changed", what)
		}
		if !reflect.DeepEqual(after.sequences, before.sequences) {
			t.Errorf("%s: sqlite_sequence changed: %v, was %v", what, after.sequences, before.sequences)
		}
		checkSound(t, what, db)
	}

	exec(`DROP INDEX ` + last)
	r := startWithClock(t, cfg, db, hourglasstest.NewFakeClock(doc.Now))
	if err := r.stop(); err != nil {
		t.Fatal(err)
	}
	// This start is stopped during its first poll. database/sql then rolls the
	// cancelled transaction back on a goroutine of its own, so the last
	// connection of Run can still be closing after Run has returned, and SQLite
	// locks the file while that close folds the write-ahead log into it. The busy
	// timeout (that of store.Open) waits for the close; both reads below use this
	// handle, because a handle without one fails at once with SQLITE_BUSY.
	h, err := sql.Open("sqlite", "file:"+db+"?mode=ro&_pragma=busy_timeout(10000)")
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()
	var v int
	if err := h.QueryRow(`SELECT MAX(version) FROM schema_migrations`).Scan(&v); err != nil {
		t.Fatal(err)
	}
	if v != store.SchemaVersion() {
		t.Errorf("schema version %d once the index is gone, want %d", v, store.SchemaVersion())
	}
	// The planted name was the last one, so every other statement had run.
	rs, err := h.Query(`SELECT name FROM sqlite_master WHERE name LIKE 'deployment%' ORDER BY rowid`)
	if err != nil {
		t.Fatal(err)
	}
	defer rs.Close()
	var names []string
	for rs.Next() {
		var n string
		if err := rs.Scan(&n); err != nil {
			t.Fatal(err)
		}
		names = append(names, n)
	}
	if len(names) == 0 || names[len(names)-1] != last {
		t.Errorf("%s is not the last object 0012 creates: %v", last, names)
	}
}
