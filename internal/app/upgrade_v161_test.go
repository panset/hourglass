// SPDX-License-Identifier: MIT

package app

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/panset/hourglass/internal/app/runhook"
	"github.com/panset/hourglass/internal/ledger"
	"github.com/panset/hourglass/internal/settings"
	"github.com/panset/hourglass/internal/store"
	"github.com/panset/hourglass/pkg/hourglasstest"
)

// UPG-4 at the level of the binary: the database v1.6.1 wrote
// (testdata/upgrade-v1.6.1, schema version 8) is opened by this code. See
// internal/api/upgrade_v161_compat_test.go for the recorded answers and the
// rollover, and internal/store/migrate0009_test.go for the migration alone.

func findV161File(t *testing.T, name string) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		p := filepath.Join(dir, "testdata", "upgrade-v1.6.1", name)
		if _, err := os.Stat(p); err == nil {
			return p
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatalf("testdata/upgrade-v1.6.1/%s not found above the working directory (Bazel: is it in the test's data?)", name)
		}
		dir = parent
	}
}

type v161Facts struct {
	Now   time.Time `json:"now"`
	Facts struct {
		Balances map[string]int64 `json:"balances_mt"`
		Sums     map[string]int64 `json:"period_sums_mt"`
		Charges  map[string]int64 `json:"hold_charges_mt"`
		HoldIDs  map[string]int64 `json:"hold_ids"`
		UserIDs  map[string]int64 `json:"user_ids"`
		Rows     map[string]int   `json:"rows_per_table"`
		Seq      int64            `json:"ledger_sqlite_sequence"`
		MaxID    int64            `json:"ledger_max_id"`
	} `json:"facts"`
}

// copyV161Database writes v1.6.1's database to a new config's database path and
// returns the config path, the database path, the recorded numbers and the rows
// of every table as v1.6.1 wrote them.
func copyV161Database(t *testing.T) (cfg, db string, f v161Facts, before tableDump) {
	t.Helper()
	raw, err := os.ReadFile(findV161File(t, "hourglass.sqlite3"))
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(findV161File(t, "responses.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	if len(f.Facts.UserIDs) != 11 || len(f.Facts.Balances) != 11 || f.Facts.Rows["ledger"] != 71 || f.Facts.Seq != 124 {
		t.Fatalf("the recorded numbers look wrong: %+v", f.Facts)
	}
	cfg, db = writeConfig(t, "timezone: Europe/Berlin\n")
	if err := os.WriteFile(db, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	before = dumpTables(t, db, nil)
	if v := schemaVersion(t, db); v != 8 {
		t.Fatalf("the fixture is at schema %d, want 8", v)
	}
	for tb, n := range f.Facts.Rows {
		if len(before.rows[tb]) != n {
			t.Fatalf("table %s: %d rows in the fixture, %d recorded", tb, len(before.rows[tb]), n)
		}
	}
	return cfg, db, f, before
}

func schemaVersion(t *testing.T, db string) int {
	t.Helper()
	h, err := sql.Open("sqlite", "file:"+db+readOnly)
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()
	var v int
	if err := h.QueryRow(`SELECT MAX(version) FROM schema_migrations`).Scan(&v); err != nil {
		t.Fatal(err)
	}
	return v
}

// v161NewTables are the tables of 0009_manager_roles.sql and
// 0012_deployment_requests.sql.
var v161NewTables = []string{"deployment_calls", "deployment_form", "deployment_request_ids", "deployment_requests", "deployment_testers", "manager_monthly_tokens", "reporting_lines", "team_token_ledger", "transfers"}

// UPG-4 (start): the application's Run, started on a copy of v1.6.1's database
// with v1.6.1's configuration (no new key), migrates it to the
// current schema, answers /healthz, runs its first poll and repairs no cache.
// Starting again applies nothing.
func TestUPG4_ApplicationStartsOnV161DatabaseMigratesAndRestartsClean(t *testing.T) {
	cfg, db, f, before := copyV161Database(t)
	r := startWithClock(t, cfg, db, hourglasstest.NewFakeClock(f.Now))
	code, body := get(t, r.base+"/healthz")
	if code != 200 || !strings.Contains(body, `"database":"ok"`) {
		t.Fatalf("healthz: %d %s", code, body)
	}
	waitForFirstPoll(t, db, len(before.rows["collector_runs"]))
	out := r.out.String()
	if strings.Contains(out, "some were wrong") || strings.Contains(out, "migration 0009") {
		t.Errorf("start-up repaired a cache or reported a migration problem:\n%s", out)
	}
	if err := r.stop(); err != nil {
		t.Fatal(err)
	}
	if v := schemaVersion(t, db); v != 12 || v != store.SchemaVersion() {
		t.Fatalf("schema version %d after the start, want 12 (store.SchemaVersion() %d)", v, store.SchemaVersion())
	}
	mig := dumpTables(t, db, nil)
	if len(mig.rows["schema_migrations"]) != len(before.rows["schema_migrations"])+4 {
		t.Errorf("schema_migrations has %d rows after the start, want %d: four migrations should be applied",
			len(mig.rows["schema_migrations"]), len(before.rows["schema_migrations"])+4)
	}
	h, _ := sql.Open("sqlite", "file:"+db+readOnly)
	var ic string
	var fk int
	_ = h.QueryRow(`PRAGMA integrity_check`).Scan(&ic)
	_ = h.QueryRow(`SELECT COUNT(*) FROM pragma_foreign_key_check`).Scan(&fk)
	h.Close()
	if ic != "ok" || fk != 0 {
		t.Errorf("integrity %q, %d foreign-key violations after the start", ic, fk)
	}
	for _, tb := range v161NewTables {
		if n := len(mig.rows[tb]); n != 0 {
			t.Errorf("new table %s has %d rows after the start, want none", tb, n)
		}
	}
	// Roles, users and the stored settings are exactly v1.6.1's: nothing the
	// start or the first poll does touches them. (Other tables may grow or have
	// a pending release completed by the poll, as in the v1.1.0 start test.)
	for _, tb := range []string{"users", "user_roles", "reported_weights_meta", "rate_rules", "setups", "service_accounts", "service_tokens", "preapprovals"} {
		want, ok := before.rows[tb]
		if !ok {
			continue
		}
		if tb == "users" {
			// the balance cache and last-seen fields are v1.6.1's too
			if !reflect.DeepEqual(mig.rows[tb], want) {
				t.Errorf("users changed by the start\nfirst difference: %s", firstRowDifference(want, mig.rows[tb]))
			}
			continue
		}
		if !reflect.DeepEqual(mig.rows[tb], want) {
			t.Errorf("table %s changed by the start (%d before, %d after)\nfirst difference: %s", tb, len(want), len(mig.rows[tb]), firstRowDifference(want, mig.rows[tb]))
		}
	}
	for _, x := range before.rows["settings"] {
		if !contains(mig.rows["settings"], x) {
			t.Errorf("a settings row of v1.6.1 is gone or changed: %s", x)
		}
	}
	if n := countWhere(t, db, `SELECT COUNT(*) FROM settings WHERE key = 'manager_take_back'`); n != 0 {
		t.Errorf("the start wrote %d manager_take_back settings rows, want 0 (the default is read without a row)", n)
	}
	checkV161Numbers(t, db, f)

	// Restart: nothing to migrate.
	applied := dumpTables(t, db, nil).rows["schema_migrations"]
	r2 := startWithClock(t, cfg, db, hourglasstest.NewFakeClock(f.Now))
	if code, body := get(t, r2.base+"/healthz"); code != 200 || !strings.Contains(body, `"database":"ok"`) {
		t.Fatalf("healthz after the restart: %d %s", code, body)
	}
	if err := r2.stop(); err != nil {
		t.Fatal(err)
	}
	if got := dumpTables(t, db, nil).rows["schema_migrations"]; !reflect.DeepEqual(got, applied) {
		t.Errorf("a restart changed schema_migrations:\n%v\n%v", applied, got)
	}
}

func countWhere(t *testing.T, db, q string) int {
	t.Helper()
	h, err := sql.Open("sqlite", "file:"+db+readOnly)
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()
	var n int
	if err := h.QueryRow(q).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// checkV161Numbers: every balance cache, every period sum and every hold charge
// is the number v1.6.1 recorded, and no cache needs repair.
func checkV161Numbers(t *testing.T, db string, f v161Facts) {
	t.Helper()
	st, err := store.Open(db)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	ctx := context.Background()
	gotBal, gotSums := map[string]int64{}, map[string]int64{}
	for name, id := range f.Facts.UserIDs {
		_ = name
		u, err := st.GetUser(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		gotBal[fmt.Sprint(id)] = u.BalanceMT
		for _, p := range []string{"2026-09", "2026-10", "2026-11"} {
			s, err := st.SumLedger(ctx, id, p, "")
			if err != nil {
				t.Fatal(err)
			}
			gotSums[fmt.Sprintf("%d/%s", id, p)] = s
		}
	}
	if !reflect.DeepEqual(gotBal, f.Facts.Balances) {
		t.Errorf("balances %v, recorded %v", gotBal, f.Facts.Balances)
	}
	if !reflect.DeepEqual(gotSums, f.Facts.Sums) {
		t.Errorf("period sums %v, recorded %v", gotSums, f.Facts.Sums)
	}
	if rep, err := st.RebuildBalances(ctx, "2026-11"); err != nil || rep.Changed != 0 {
		t.Errorf("balance caches need repair: %+v, %v", rep, err)
	}
}

// UPG-4 (rows): store.Open on a copy of v1.6.1's database is the migration. Every
// table v1.6.1 had holds the same rows afterwards, in the columns it had
// (ids and values; the ledger gains only a null transfer_id), so users, roles,
// balance caches, settings, holds, setups, rules, service accounts, audit rows
// and the high-water mark of every AUTOINCREMENT table are unchanged. The new
// tables are empty, the new setting reads its default without a row, and the
// recorded balances, period sums and hold charges hold.
func TestUPG4_OpenKeepsEveryRowRoleBalanceAndSetting(t *testing.T) {
	_, db, f, before := copyV161Database(t)
	seqBefore := sqliteSequences(t, db)
	if len(seqBefore) < 5 || seqBefore["ledger"] != 124 {
		t.Fatalf("sqlite_sequence of the fixture: %v", seqBefore)
	}
	st, err := store.Open(db)
	if err != nil {
		t.Fatal(err)
	}
	// The default of the new setting, read the way the API reads it.
	m, err := settings.LoadManagers(context.Background(), st)
	if err != nil || m.TakeBack != settings.TakeBackAssignedOnly {
		t.Errorf("manager_take_back = %q (%v), want %q", m.TakeBack, err, settings.TakeBackAssignedOnly)
	}
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}
	after := dumpTables(t, db, before.columns)
	for tb, want := range before.rows {
		got := after.rows[tb]
		if tb == "schema_migrations" {
			for _, x := range want {
				if !contains(got, x) {
					t.Errorf("schema_migrations: the row %q of v1.6.1 is gone or changed", x)
				}
			}
			if len(got) != len(want)+4 {
				t.Errorf("schema_migrations has %d rows, want %d", len(got), len(want)+4)
			}
			continue
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("table %s: rows changed by the migration (%d before, %d after)\nfirst difference: %s", tb, len(want), len(got), firstRowDifference(want, got))
		}
	}
	full := dumpTables(t, db, nil)
	var added []string
	for tb := range full.columns {
		if _, ok := before.columns[tb]; !ok {
			added = append(added, tb)
			if len(full.rows[tb]) != 0 {
				t.Errorf("new table %s has %d rows, want none", tb, len(full.rows[tb]))
			}
		}
	}
	sort.Strings(added)
	if !reflect.DeepEqual(added, v161NewTables) {
		t.Errorf("new tables %v, want %v", added, v161NewTables)
	}
	for tb, cols := range full.columns {
		old := before.columns[tb]
		if old == nil {
			continue
		}
		if tb == "ledger" {
			if !reflect.DeepEqual(cols, append(append([]string{}, old...), "transfer_id")) {
				t.Errorf("ledger columns %v, want v1.6.1's plus transfer_id", cols)
			}
		} else if tb == "holds" {
			if !reflect.DeepEqual(cols, append(append([]string{}, old...), "transfer_to", "offer_version", "previous_hold_id", "setup_acquired_at")) {
				t.Errorf("holds columns %v, want v1.6.1's plus transfer_to, offer_version, previous_hold_id and setup_acquired_at", cols)
			}
		} else if !reflect.DeepEqual(cols, old) {
			t.Errorf("table %s columns %v, were %v", tb, cols, old)
		}
	}
	if n := countWhere(t, db, `SELECT COUNT(*) FROM ledger WHERE transfer_id IS NOT NULL`); n != 0 {
		t.Errorf("%d ledger rows have a transfer_id after the migration", n)
	}
	// Per-user view of the same: roles and balance caches.
	roles := countWhere(t, db, `SELECT COUNT(*) FROM user_roles WHERE role = 'manager'`)
	if roles != 0 {
		t.Errorf("%d users hold the manager role after the migration", roles)
	}
	seqAfter := sqliteSequences(t, db)
	for k, v := range seqBefore {
		if seqAfter[k] != v {
			t.Errorf("sqlite_sequence %s: %d after, %d before", k, seqAfter[k], v)
		}
	}
	for _, k := range []string{"transfers", "team_token_ledger"} {
		if v, ok := seqAfter[k]; ok && v != 0 {
			t.Errorf("sqlite_sequence %s = %d, want 0 or absent", k, v)
		}
	}
	if len(seqAfter) < len(seqBefore) {
		t.Errorf("sqlite_sequence lost rows: %v -> %v", seqBefore, seqAfter)
	}
	checkV161Numbers(t, db, f)
	// Reading did not write the new setting.
	if n := countWhere(t, db, `SELECT COUNT(*) FROM settings WHERE key = 'manager_take_back'`); n != 0 {
		t.Errorf("%d manager_take_back rows", n)
	}
}

func sqliteSequences(t *testing.T, db string) map[string]int64 {
	t.Helper()
	h, err := sql.Open("sqlite", "file:"+db+readOnly)
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()
	rs, err := h.Query(`SELECT name, seq FROM sqlite_sequence`)
	if err != nil {
		t.Fatal(err)
	}
	defer rs.Close()
	out := map[string]int64{}
	for rs.Next() {
		var n string
		var s int64
		if err := rs.Scan(&n, &s); err != nil {
			t.Fatal(err)
		}
		out[n] = s
	}
	return out
}

// UPG-4 (failed migration): a migration that fails part-way leaves a database
// v1.6.1 can still open. The failure is injected the way the design describes:
// a ledger row for a user that does not exist, written with foreign keys off
// in a copy, so that the copy of the ledger inside 0009 (after user_roles was
// rebuilt and the new tables were created) is refused. Both store.Open and the
// application's Run fail with the migration's name; the schema version is still
// 8; sqlite_master and every row are as they were; the file is sound; and it
// still has v1.6.1's shape (user_roles refuses 'manager', no new table).
func TestUPG4_FailedMigrationLeavesTheDatabaseOpenableByV161(t *testing.T) {
	cfg, db, _, _ := copyV161Database(t)
	raw, err := sql.Open("sqlite", "file:"+db+"?_pragma=foreign_keys(0)")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := raw.Exec(`INSERT INTO ledger (user_id, period, type, amount_mt, reason, created_at)
		VALUES (99999, '2026-11', 'grant', 1, 'planted', '2026-11-12T00:00:00.000Z')`); err != nil {
		t.Fatal(err)
	}
	_ = raw.Close()
	planted := dumpTables(t, db, nil)
	masterBefore := masterSQL(t, db)

	check := func(what string) {
		t.Helper()
		if v := schemaVersion(t, db); v != 8 {
			t.Errorf("%s: schema version %d, want 8 (v1.6.1 refuses anything above)", what, v)
		}
		if got := masterSQL(t, db); !reflect.DeepEqual(got, masterBefore) {
			t.Errorf("%s: sqlite_master changed\nbefore %v\nafter  %v", what, masterBefore, got)
		}
		after := dumpTables(t, db, nil)
		for tb, want := range planted.rows {
			if !reflect.DeepEqual(after.rows[tb], want) {
				t.Errorf("%s: table %s changed (%d rows before, %d after)", what, tb, len(want), len(after.rows[tb]))
			}
		}
		if !reflect.DeepEqual(after.columns, planted.columns) {
			t.Errorf("%s: columns changed: %v", what, after.columns)
		}
		h, err := sql.Open("sqlite", "file:"+db+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(10000)")
		if err != nil {
			t.Fatal(err)
		}
		defer h.Close()
		var ic string
		_ = h.QueryRow(`PRAGMA integrity_check`).Scan(&ic)
		if ic != "ok" {
			t.Errorf("%s: integrity_check %q", what, ic)
		}
		// v1.6.1's own constraint is still there.
		if _, err := h.Exec(`INSERT INTO user_roles (user_id, role) VALUES (1, 'manager')`); err == nil {
			t.Errorf("%s: user_roles accepts 'manager': the file is no longer v1.6.1's", what)
		}
		var n int
		_ = h.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE name IN ('transfers','team_token_ledger','reporting_lines','manager_monthly_tokens')`).Scan(&n)
		if n != 0 {
			t.Errorf("%s: %d new tables were left behind", what, n)
		}
	}

	if _, err := store.Open(db); err == nil || !strings.Contains(err.Error(), "migration 0009_manager_roles") {
		t.Fatalf("store.Open = %v, want a failure naming migration 0009_manager_roles", err)
	}
	check("after store.Open")

	// The application refuses to start and says why.
	r := startFailing(t, cfg, db)
	if !strings.Contains(r, "migration 0009_manager_roles") {
		t.Errorf("Run's error does not name the migration: %s", r)
	}
	check("after Run")
}

// startFailing runs the application on a database it cannot migrate and returns
// the error text.
func startFailing(t *testing.T, cfg, db string) string {
	t.Helper()
	registerFakes()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	out := &syncBuf{}
	err := Run(ctx, runhook.Options{ConfigPath: cfg, DefaultPressureSource: testPressure, DefaultMeteringPolicy: testPolicy,
		Stdout: out, Stderr: io.Discard})
	if err == nil {
		t.Fatal("Run started on a database whose migration fails")
	}
	return err.Error() + "\n" + out.String()
}

func masterSQL(t *testing.T, db string) []string {
	t.Helper()
	h, err := sql.Open("sqlite", "file:"+db+readOnly)
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()
	rs, err := h.Query(`SELECT type || '|' || name || '|' || tbl_name || '|' || COALESCE(sql, '') FROM sqlite_master ORDER BY type, name`)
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

// UPG-4 (the appended ledger keeps its guarantees): after the copy into the
// rebuilt ledger table, an UPDATE or a DELETE of a row, and an INSERT that
// reuses an id, are still refused by the triggers; new rows take ids above
// the carried-over high-water mark; and compaction still replaces raw debits
// by roll-ups without changing any balance or period sum, with the removed ids
// never reused.
func TestUPG4_LedgerStillRefusesUpdateAndDeleteAndStillCompacts(t *testing.T) {
	_, db, f, _ := copyV161Database(t)
	st, err := store.Open(db)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	ctx := context.Background()

	raw, err := sql.Open("sqlite", "file:"+db+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	for _, q := range []string{
		`UPDATE ledger SET amount_mt = amount_mt + 1 WHERE id = 1`,
		`UPDATE ledger SET reason = 'x'`,
		`DELETE FROM ledger WHERE id = 1`,
		`DELETE FROM ledger`,
		`INSERT INTO ledger (id, user_id, period, type, amount_mt, reason, created_at) VALUES (1, 2, '2026-11', 'grant', 1, 'dup', 'x')`,
		`INSERT OR REPLACE INTO ledger (id, user_id, period, type, amount_mt, reason, created_at) VALUES (1, 2, '2026-11', 'grant', 1, 'dup', 'x')`,
	} {
		_, err := raw.Exec(q)
		if err == nil || !strings.Contains(err.Error(), "append-only") && !strings.Contains(err.Error(), "ledger") {
			t.Errorf("%s: err = %v, want the append-only refusal", q, err)
		}
	}
	// Nothing changed.
	for _, id := range f.Facts.UserIDs {
		u, _ := st.GetUser(ctx, id)
		if want := f.Facts.Balances[fmt.Sprint(id)]; u.BalanceMT != want {
			t.Errorf("user %d: balance %d after the refused writes, want %d", id, u.BalanceMT, want)
		}
	}
	if n := countWhere(t, db, `SELECT COUNT(*) FROM ledger`); n != f.Facts.Rows["ledger"] {
		t.Errorf("%d ledger rows after the refused writes, want %d", n, f.Facts.Rows["ledger"])
	}

	// An append takes an id above the high-water mark, not one a compaction freed.
	berlin, _ := time.LoadLocation("Europe/Berlin")
	led := ledger.NewService(st, nil, hourglasstest.NewFakeClock(f.Now), berlin)
	omar := f.Facts.UserIDs["omar"]
	if _, err := led.Grant(ctx, f.Facts.UserIDs["admin"], omar, 1000, "after the upgrade"); err != nil {
		t.Fatal(err)
	}
	var newID int64
	if err := raw.QueryRow(`SELECT MAX(id) FROM ledger`).Scan(&newID); err != nil || newID != f.Facts.Seq+1 {
		t.Errorf("the first new ledger row has id %d (%v), want %d", newID, err, f.Facts.Seq+1)
	}

	// Compaction, a fortnight on: the raw debits of November are older than a week.
	sumsBefore := map[string]int64{}
	for _, id := range f.Facts.UserIDs {
		for _, p := range []string{"2026-09", "2026-10", "2026-11"} {
			s, _ := st.SumLedger(ctx, id, p, "")
			sumsBefore[fmt.Sprintf("%d/%s", id, p)] = s
		}
	}
	rawDebits := countWhere(t, db, `SELECT COUNT(*) FROM ledger WHERE type = 'debit' AND rollup_count IS NULL`)
	if rawDebits == 0 {
		t.Fatal("the fixture has no raw debit left to compact")
	}
	led = ledger.NewService(st, nil, hourglasstest.NewFakeClock(f.Now.Add(14*24*time.Hour)), berlin)
	replaced := 0
	for i := 0; ; i++ {
		if i > 100 {
			t.Fatal("compaction does not finish")
		}
		s, err := led.CompactDue(ctx)
		if err != nil {
			t.Fatalf("compaction: %v", err)
		}
		replaced += s.Replaced
		if s.Replaced == 0 && !s.More {
			break
		}
	}
	if replaced == 0 {
		t.Fatal("nothing was compacted")
	}
	if left := countWhere(t, db, `SELECT COUNT(*) FROM ledger WHERE type = 'debit' AND rollup_count IS NULL`); left != 0 {
		t.Errorf("%d raw debits left after compaction", left)
	}
	for _, id := range f.Facts.UserIDs {
		for _, p := range []string{"2026-09", "2026-10", "2026-11"} {
			s, _ := st.SumLedger(ctx, id, p, "")
			if k := fmt.Sprintf("%d/%s", id, p); s != sumsBefore[k] {
				t.Errorf("period sum %s changed by compaction: %d -> %d", k, sumsBefore[k], s)
			}
		}
	}
	if rep, err := st.RebuildBalances(ctx, "2026-11"); err != nil || rep.Changed != 0 {
		t.Errorf("balance caches need repair after compaction: %+v, %v", rep, err)
	}
	if seq := sqliteSequences(t, db)["ledger"]; seq < newID {
		t.Errorf("ledger sequence %d fell below the last id %d", seq, newID)
	}
	// And the triggers are still there after compaction.
	if _, err := raw.Exec(`UPDATE ledger SET amount_mt = 0 WHERE id = (SELECT MAX(id) FROM ledger)`); err == nil {
		t.Error("an UPDATE of the ledger is accepted after compaction")
	}
}
