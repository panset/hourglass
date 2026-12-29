// SPDX-License-Identifier: MIT

package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
)

// Migration 0009_manager_roles (MGR-1, MGR-2, MGR-8, UPG-4, D108): one file,
// one transaction; every existing row, id, index and trigger is kept.

// tableColumns lists the columns of every table except sqlite_* ones.
func tableColumns(t *testing.T, db *sql.DB) map[string][]string {
	t.Helper()
	out := map[string][]string{}
	rows := must(db.Query(`SELECT name FROM sqlite_master WHERE type = 'table' AND name NOT LIKE 'sqlite_%'`))
	var tables []string
	for rows.Next() {
		var n string
		rows.Scan(&n)
		tables = append(tables, n)
	}
	rows.Close()
	for _, tb := range tables {
		r := must(db.Query(`SELECT name FROM pragma_table_info(?) ORDER BY cid`, tb))
		for r.Next() {
			var c string
			r.Scan(&c)
			out[tb] = append(out[tb], c)
		}
		r.Close()
	}
	return out
}

// dumpRows renders every row of each table, in the given columns only, as
// sorted text: the comparison ignores physical order and new columns.
func dumpRows(t *testing.T, db *sql.DB, cols map[string][]string) map[string][]string {
	t.Helper()
	out := map[string][]string{}
	for tb, cs := range cols {
		rows, err := db.Query(`SELECT ` + strings.Join(cs, ", ") + ` FROM ` + tb)
		if err != nil {
			t.Fatalf("dump %s: %v", tb, err)
		}
		for rows.Next() {
			vals := make([]any, len(cs))
			ptrs := make([]any, len(cs))
			for i := range vals {
				ptrs[i] = &vals[i]
			}
			if err := rows.Scan(ptrs...); err != nil {
				t.Fatal(err)
			}
			parts := make([]string, len(cs))
			for i, v := range vals {
				if b, ok := v.([]byte); ok {
					v = string(b)
				}
				parts[i] = fmt.Sprintf("%s=%v", cs[i], v)
			}
			out[tb] = append(out[tb], strings.Join(parts, "|"))
		}
		rows.Close()
		sort.Strings(out[tb])
	}
	return out
}

// schemaSQL returns the CREATE text of the indexes and triggers of tables,
// by name.
func schemaSQL(t *testing.T, db *sql.DB, tables ...string) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, tb := range tables {
		rows := must(db.Query(`SELECT type || ':' || name, sql FROM sqlite_master
			WHERE tbl_name = ? AND type IN ('index', 'trigger') AND sql IS NOT NULL`, tb))
		for rows.Next() {
			var n, s string
			rows.Scan(&n, &s)
			out[n] = s
		}
		rows.Close()
	}
	return out
}

func masterDump(t *testing.T, db *sql.DB) []string {
	t.Helper()
	rows := must(db.Query(`SELECT type, name, tbl_name, COALESCE(sql, '') FROM sqlite_master ORDER BY type, name`))
	defer rows.Close()
	var out []string
	for rows.Next() {
		var a, b, c, d string
		rows.Scan(&a, &b, &c, &d)
		out = append(out, a+"|"+b+"|"+c+"|"+d)
	}
	return out
}

func ledgerSeq(t *testing.T, db *sql.DB) int64 {
	t.Helper()
	var n sql.NullInt64
	db.QueryRow(`SELECT seq FROM sqlite_sequence WHERE name = 'ledger'`).Scan(&n)
	return n.Int64
}

func execErr(db *sql.DB, q string, args ...any) error {
	_, err := db.Exec(q, args...)
	return err
}

// checkLedgersAppendOnly asserts the append-only triggers of the three
// ledgers on a migrated database (I9): no update, no delete (bar the
// compaction exception for raw debits), no replace.
func checkLedgersAppendOnly(t *testing.T, s *Store) {
	t.Helper()
	db := s.sqldb
	a := newUser(t, s, "ao-mgr")
	b := newUser(t, s, "ao-dev")
	tr := must(s.InsertTransfer(ctx, Transfer{Period: "2026-11", Direction: TransferAssignment, Kind: KindOwn,
		ManagerID: a.ID, UserID: b.ID, AmountMT: 1000}, t0))
	te := must(s.AppendTeamLedger(ctx, TeamLedgerEntry{ManagerID: a.ID, Period: "2026-11", Type: TeamAssignment,
		AmountMT: -1000, TransferID: &tr.ID}, t0))
	le := must(s.AppendLedger(ctx, LedgerEntry{UserID: b.ID, Period: "2026-11", Type: "assignment", AmountMT: 1000,
		TransferID: &tr.ID}, "2026-11", t0))
	for _, c := range []struct {
		table, msg string
		id         int64
	}{
		{"ledger", "ledger is append-only", le.ID},
		{"team_token_ledger", "team token ledger is append-only", te.ID},
		{"transfers", "transfers are append-only", tr.ID},
	} {
		if err := execErr(db, `UPDATE `+c.table+` SET amount_mt = 1 WHERE id = ?`, c.id); err == nil || !strings.Contains(err.Error(), c.msg) {
			t.Errorf("%s: update not refused: %v", c.table, err)
		}
		if err := execErr(db, `DELETE FROM `+c.table+` WHERE id = ?`, c.id); err == nil || !strings.Contains(err.Error(), c.msg) {
			t.Errorf("%s: delete not refused: %v", c.table, err)
		}
		if err := execErr(db, `INSERT OR REPLACE INTO `+c.table+` SELECT * FROM `+c.table+` WHERE id = ?`, c.id); err == nil || !strings.Contains(err.Error(), c.msg) {
			t.Errorf("%s: replace not refused: %v", c.table, err)
		}
	}
}

// MGR-8: a fresh database gets the four tables, the new types and CHECKs,
// and the append-only triggers on all three ledgers.
func TestMGR8_Migration0009OnEmptyDatabase(t *testing.T) {
	s := openTemp(t)
	var v int
	s.sqldb.QueryRow(`SELECT MAX(version) FROM schema_migrations`).Scan(&v)
	if v != SchemaVersion() || v < 9 {
		t.Fatalf("version %d, SchemaVersion %d", v, SchemaVersion())
	}
	m := newUser(t, s, "m")
	u := newUser(t, s, "u")
	if err := s.SetUserRoles(ctx, m.ID, []string{RoleManager, RoleDeveloper}); err != nil {
		t.Fatalf("manager role refused: %v", err)
	}
	if err := s.SetUserRoles(ctx, u.ID, []string{"auditor"}); err == nil {
		t.Fatal("unknown role accepted")
	}
	if err := execErr(s.sqldb, `INSERT INTO ledger (user_id, period, type, amount_mt, created_at) VALUES (?, '2026-11', 'assignment', 5, 'x')`, u.ID); err == nil {
		t.Error("assignment ledger row without transfer_id accepted")
	}
	if err := execErr(s.sqldb, `INSERT INTO team_token_ledger (manager_id, period, type, amount_mt, created_at) VALUES (?, '2026-11', 'takeback', 5, 'x')`, m.ID); err == nil {
		t.Error("takeback team row without transfer_id accepted")
	}
	if _, err := s.InsertTransfer(ctx, Transfer{Period: "2026-11", Direction: TransferTakeback, Kind: KindOwn,
		ManagerID: m.ID, UserID: u.ID, AmountMT: 5}, t0); err == nil {
		t.Error("take-back transfer with an empty reason accepted")
	}
	if _, err := s.InsertTransfer(ctx, Transfer{Period: "2026-11", Direction: TransferAssignment, Kind: KindOwn,
		ManagerID: m.ID, UserID: m.ID, AmountMT: 5}, t0); err == nil {
		t.Error("transfer to oneself accepted")
	}
	if err := s.SetReportingLine(ctx, m.ID, m.ID, nil, t0); err == nil {
		t.Error("reporting line to oneself accepted")
	}
	if err := s.UpsertMonthlyTokens(ctx, m.ID, -1, nil, t0); err == nil {
		t.Error("negative monthly amount accepted")
	}
	checkLedgersAppendOnly(t, s)
}

// fillVersion8 writes rows into the tables of a version-8 database with raw
// SQL where the store's methods already expect the new schema, and compacts
// part of the ledger so that sqlite_sequence is above the highest id.
func fillVersion8(t *testing.T, s *Store) (users []User) {
	t.Helper()
	for _, sub := range []string{"dev", "both", "none"} {
		users = append(users, newUser(t, s, sub))
	}
	must(0, s.SetUserRoles(ctx, users[0].ID, []string{RoleDeveloper}))
	must(0, s.SetUserRoles(ctx, users[1].ID, []string{RoleDeveloper, RoleAdmin}))
	must(0, s.SetUserRoles(ctx, users[0].ID, []string{RoleDeveloper})) // gaps in user_roles rowids
	setup := newSetup(t, s, "lab-01")
	// The v8 table predates the transfer_to column read by CreateHold.
	res := must(s.sqldb.Exec("INSERT INTO holds (setup_id, user_id, acquired_at) VALUES (?, ?, ?)", setup, users[0].ID, FormatTime(t0)))
	h := Hold{ID: must(res.LastInsertId())}
	must(s.InsertUsageSample(ctx, UsageSample{HoldID: h.ID, PolledAt: t0, Weight: 1, Pressure: 0.5, Multiplier: 1, DebitMT: 167, Reason: "r"}))
	must(0, s.PutSetting(ctx, "default_allowance", "250", &users[1].ID, t0))
	must(s.AppendAudit(ctx, AuditEntry{ActorID: &users[1].ID, Action: "user.roles", Target: "user:1"}, t0))
	raw := func(user int64, period, typ string, amount int64, hold any, rollup any) {
		must(s.sqldb.Exec(`INSERT INTO ledger (user_id, period, type, amount_mt, hold_id, actor_id, reason, created_at, rollup_count)
			VALUES (?, ?, ?, ?, ?, NULL, '', ?, ?)`, user, period, typ, amount, hold, FormatTime(t0), rollup))
	}
	for _, u := range users[:2] {
		raw(u.ID, "2026-10", "allowance", 300000, nil, nil)
		raw(u.ID, "2026-10", "expiry", -300000, nil, nil)
		raw(u.ID, "2026-11", "allowance", 300000, nil, nil)
	}
	raw(users[1].ID, "2026-11", "grant", -5000, nil, nil)
	for i := 0; i < 6; i++ {
		raw(users[0].ID, "2026-11", "debit", -100, h.ID, nil)
	}
	// Compaction (D69): a roll-up replaces the last four raw debits and one
	// written after it, so the highest id is gone and sqlite_sequence is
	// above every remaining id.
	must(s.sqldb.Exec(`INSERT INTO ledger_compaction (one) VALUES (1)`))
	raw(users[0].ID, "2026-11", "debit", -500, h.ID, 5)
	raw(users[0].ID, "2026-11", "debit", -100, h.ID, nil)
	must(s.sqldb.Exec(`DELETE FROM ledger WHERE id = (SELECT MAX(id) FROM ledger)`))
	must(s.sqldb.Exec(`DELETE FROM ledger WHERE id IN (SELECT id FROM ledger
		WHERE type = 'debit' AND rollup_count IS NULL ORDER BY id DESC LIMIT 4)`))
	must(s.sqldb.Exec(`DELETE FROM ledger_compaction`))
	for _, u := range users {
		must(s.sqldb.Exec(`UPDATE users SET balance_mt = (SELECT COALESCE(SUM(amount_mt), 0) FROM ledger WHERE user_id = ? AND period = '2026-11') WHERE id = ?`, u.ID, u.ID))
	}
	return users
}

// UPG-4 / MGR-8: from version 8, with rows in the tables and a compacted
// ledger, every row and id is identical, sqlite_sequence is kept, the index and
// trigger SQL of ledger and user_roles is unchanged, the triggers hold on all
// three ledgers and the compaction delete exception still works.
func TestUPG4_Migration0009FromVersion8KeepsEveryRow(t *testing.T) {
	path := filepath.Join(t.TempDir(), "h.db")
	s := openAtVersion(t, path, 8)
	users := fillVersion8(t, s)
	beforeCols := tableColumns(t, s.sqldb)
	before := dumpRows(t, s.sqldb, beforeCols)
	beforeSQL := schemaSQL(t, s.sqldb, "ledger", "user_roles")
	seq := ledgerSeq(t, s.sqldb)
	var maxID int64
	s.sqldb.QueryRow(`SELECT MAX(id) FROM ledger`).Scan(&maxID)
	if seq <= maxID {
		t.Fatalf("fixture: sequence %d is not above the highest id %d", seq, maxID)
	}
	s.sqldb.Close()

	s = must(Open(path))
	defer func() { s.Close() }()
	var v int
	var ic string
	s.sqldb.QueryRow(`SELECT MAX(version) FROM schema_migrations`).Scan(&v)
	s.sqldb.QueryRow(`PRAGMA integrity_check`).Scan(&ic)
	if v != SchemaVersion() || ic != "ok" {
		t.Fatalf("after upgrade: version %d, integrity %q", v, ic)
	}
	after := dumpRows(t, s.sqldb, beforeCols)
	for tb, want := range before {
		got := after[tb]
		if tb == "schema_migrations" {
			if len(got) != len(want)+4 {
				t.Errorf("schema_migrations: %d rows, want %d", len(got), len(want)+4)
			}
			continue
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s changed by the migration:\nbefore %v\nafter  %v", tb, want, got)
		}
	}
	var nonNull int
	s.sqldb.QueryRow(`SELECT COUNT(*) FROM ledger WHERE transfer_id IS NOT NULL`).Scan(&nonNull)
	if nonNull != 0 {
		t.Errorf("transfer_id set on %d old rows", nonNull)
	}
	for _, tb := range []string{"reporting_lines", "manager_monthly_tokens", "transfers", "team_token_ledger"} {
		var n int
		s.sqldb.QueryRow(`SELECT COUNT(*) FROM ` + tb).Scan(&n)
		if n != 0 {
			t.Errorf("new table %s has %d rows", tb, n)
		}
	}
	if got := ledgerSeq(t, s.sqldb); got != seq {
		t.Errorf("ledger sequence %d, want %d", got, seq)
	}
	if got := schemaSQL(t, s.sqldb, "ledger", "user_roles"); !reflect.DeepEqual(got, beforeSQL) {
		t.Errorf("index and trigger SQL changed:\nbefore %v\nafter  %v", beforeSQL, got)
	}
	// The next id continues after the sequence, never reusing a compacted id.
	e := must(s.AppendLedger(ctx, LedgerEntry{UserID: users[0].ID, Period: "2026-11", Type: "grant", AmountMT: 1}, "2026-11", t0))
	if e.ID != seq+1 {
		t.Errorf("next ledger id %d, want %d", e.ID, seq+1)
	}
	if rep := must(s.RebuildBalances(ctx, "2026-11")); rep.Changed != 0 {
		t.Errorf("balance caches moved: %+v", rep)
	}
	// The compaction exception: a raw debit may be deleted while the marker
	// exists, nothing else may.
	var debit, allowance int64
	s.sqldb.QueryRow(`SELECT MIN(id) FROM ledger WHERE type = 'debit'`).Scan(&debit)
	s.sqldb.QueryRow(`SELECT MIN(id) FROM ledger WHERE type = 'allowance'`).Scan(&allowance)
	if err := execErr(s.sqldb, `DELETE FROM ledger WHERE id = ?`, debit); err == nil {
		t.Error("debit deleted without the compaction marker")
	}
	must(s.sqldb.Exec(`INSERT INTO ledger_compaction (one) VALUES (1)`))
	if err := execErr(s.sqldb, `DELETE FROM ledger WHERE id = ?`, allowance); err == nil {
		t.Error("allowance deleted during compaction")
	}
	if err := execErr(s.sqldb, `DELETE FROM ledger WHERE id = ?`, debit); err != nil {
		t.Errorf("compaction could not delete a raw debit: %v", err)
	}
	must(s.sqldb.Exec(`DELETE FROM ledger_compaction`))
	checkLedgersAppendOnly(t, s)
}

// UPG-4 (R1): a foreign-key violation planted in ledger (written with foreign
// keys off) makes Open fail at 0009 and leaves the database exactly at
// version 8: same sqlite_master, user_roles still refuses 'manager', the
// ledger triggers in place.
func TestUPG4_Migration0009AllOrNothing(t *testing.T) {
	path := filepath.Join(t.TempDir(), "h.db")
	s := openAtVersion(t, path, 8)
	fillVersion8(t, s)
	s.sqldb.Close()
	raw := must(sql.Open("sqlite", "file:"+path+"?_pragma=foreign_keys(0)"))
	must(raw.Exec(`INSERT INTO ledger (user_id, period, type, amount_mt, reason, created_at) VALUES (999, '2026-11', 'grant', 1, 'planted', 'x')`))
	beforeMaster := masterDump(t, raw)
	beforeRows := dumpRows(t, raw, tableColumns(t, raw))
	raw.Close()

	if _, err := Open(path); err == nil || !strings.Contains(err.Error(), "migration 0009_manager_roles") {
		t.Fatalf("Open = %v, want a failure of migration 0009_manager_roles", err)
	}
	raw = must(sql.Open("sqlite", "file:"+path+"?_pragma=foreign_keys(1)"))
	defer raw.Close()
	var v int
	raw.QueryRow(`SELECT MAX(version) FROM schema_migrations`).Scan(&v)
	if v != 8 {
		t.Fatalf("version %d after the failed upgrade, want 8", v)
	}
	if got := masterDump(t, raw); !reflect.DeepEqual(got, beforeMaster) {
		t.Errorf("sqlite_master changed by the failed upgrade")
	}
	if got := dumpRows(t, raw, tableColumns(t, raw)); !reflect.DeepEqual(got, beforeRows) {
		t.Errorf("rows changed by the failed upgrade")
	}
	if err := execErr(raw, `INSERT INTO user_roles (user_id, role) VALUES (1, 'manager')`); err == nil {
		t.Error("user_roles accepts 'manager' after the failed upgrade")
	}
}

// findV161File walks up from the test's directory (Bazel: its runfiles) to
// testdata/upgrade-v1.6.1/<name>. A missing file fails the test.
func findV161File(t *testing.T, name string) string {
	t.Helper()
	dir := must(os.Getwd())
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

// UPG-4: the database written by v1.6.1 opens with this store. Every row of
// every table it had is unchanged, ids and the ledger sequence are kept, the
// recorded balances and per-period sums hold, no cache needs repair, and the
// new tables are empty. (The full upgrade test, with recorded responses and
// the rollover, is S4's.)
func TestUPG4_Migration0009OnV161Fixture(t *testing.T) {
	raw := must(os.ReadFile(findV161File(t, "hourglass.sqlite3")))
	var rec struct {
		Facts struct {
			Balances map[string]int64 `json:"balances_mt"`
			Sums     map[string]int64 `json:"period_sums_mt"`
			Seq      int64            `json:"ledger_sqlite_sequence"`
			MaxID    int64            `json:"ledger_max_id"`
			Rows     map[string]int   `json:"rows_per_table"`
			UserIDs  map[string]int64 `json:"user_ids"`
		} `json:"facts"`
	}
	if err := json.Unmarshal(must(os.ReadFile(findV161File(t, "responses.json"))), &rec); err != nil {
		t.Fatal(err)
	}
	f := rec.Facts
	if len(f.Balances) != 11 || f.Rows["ledger"] != 71 || f.Seq != 124 {
		t.Fatalf("the recorded facts look wrong: %+v", f)
	}
	path := filepath.Join(t.TempDir(), "hourglass.sqlite3")
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	old := must(sql.Open("sqlite", "file:"+path+"?mode=ro"))
	beforeCols := tableColumns(t, old)
	before := dumpRows(t, old, beforeCols)
	beforeSQL := schemaSQL(t, old, "ledger", "user_roles")
	var v int
	old.QueryRow(`SELECT MAX(version) FROM schema_migrations`).Scan(&v)
	old.Close()
	if v != 8 {
		t.Fatalf("fixture at version %d, want 8", v)
	}

	s := must(Open(path))
	defer s.Close()
	s.sqldb.QueryRow(`SELECT MAX(version) FROM schema_migrations`).Scan(&v)
	var ic string
	s.sqldb.QueryRow(`PRAGMA integrity_check`).Scan(&ic)
	if v != SchemaVersion() || ic != "ok" {
		t.Fatalf("after upgrade: version %d, integrity %q", v, ic)
	}
	var fk int
	s.sqldb.QueryRow(`SELECT COUNT(*) FROM pragma_foreign_key_check`).Scan(&fk)
	if fk != 0 {
		t.Errorf("%d foreign-key violations after the upgrade", fk)
	}
	after := dumpRows(t, s.sqldb, beforeCols)
	for tb, want := range before {
		if tb == "schema_migrations" {
			if len(after[tb]) != len(want)+4 {
				t.Errorf("schema_migrations: %d rows, want %d", len(after[tb]), len(want)+4)
			}
			continue
		}
		if !reflect.DeepEqual(after[tb], want) {
			t.Errorf("%s changed by the migration (%d rows before, %d after)", tb, len(want), len(after[tb]))
		}
		if n, ok := f.Rows[tb]; ok && n != len(after[tb]) {
			t.Errorf("%s: %d rows, recorded %d", tb, len(after[tb]), n)
		}
	}
	for _, tb := range []string{"reporting_lines", "manager_monthly_tokens", "transfers", "team_token_ledger"} {
		var n int
		s.sqldb.QueryRow(`SELECT COUNT(*) FROM ` + tb).Scan(&n)
		if n != 0 {
			t.Errorf("new table %s has %d rows", tb, n)
		}
	}
	var maxID int64
	s.sqldb.QueryRow(`SELECT MAX(id) FROM ledger`).Scan(&maxID)
	if got := ledgerSeq(t, s.sqldb); got != f.Seq || maxID != f.MaxID {
		t.Errorf("ledger sequence %d, max id %d; recorded %d, %d", got, maxID, f.Seq, f.MaxID)
	}
	if got := schemaSQL(t, s.sqldb, "ledger", "user_roles"); !reflect.DeepEqual(got, beforeSQL) {
		t.Errorf("index and trigger SQL of ledger and user_roles changed")
	}
	for id, want := range f.Balances {
		var uid int64
		fmt.Sscan(id, &uid)
		if got := must(s.GetUser(ctx, uid)).BalanceMT; got != want {
			t.Errorf("user %s: balance %d, recorded %d", id, got, want)
		}
	}
	for key, want := range f.Sums {
		uid, period, _ := strings.Cut(key, "/")
		var id int64
		fmt.Sscan(uid, &id)
		if got := must(s.SumLedger(ctx, id, period, "")); got != want {
			t.Errorf("sum %s = %d, recorded %d", key, got, want)
		}
	}
	if rep := must(s.RebuildBalances(ctx, "2026-11")); rep.Changed != 0 {
		t.Errorf("balance caches need repair after the upgrade: %+v", rep)
	}
	if p := must(s.LatestOpenedPeriod(ctx)); p != must(s.LatestAllowancePeriod(ctx)) || p != "2026-11" {
		t.Errorf("LatestOpenedPeriod %q on v1.6.1 data, want the allowance period 2026-11", p)
	}
	if n := must(s.CountOverdrawn(ctx)); n != 0 {
		// The fixture has no acquirer at or below zero in November.
		t.Errorf("CountOverdrawn = %d", n)
	}
	s.Close()
	s = must(Open(path)) // reopen: nothing to run
	defer s.Close()
	var n int
	s.sqldb.QueryRow(`SELECT COUNT(*) FROM schema_migrations`).Scan(&n)
	if n != SchemaVersion() {
		t.Errorf("schema_migrations rows = %d after reopen", n)
	}
}
