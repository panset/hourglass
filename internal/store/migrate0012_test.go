// SPDX-License-Identifier: MIT

package store

import (
	"database/sql"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
)

// Migration 0012_deployment_requests (DEP-30, D127), run on the database that
// release v1.9.0 wrote (testdata/upgrade-v1.9.0, schema version 11).

// copyV190Database copies the fixture into a temporary directory.
func copyV190Database(t *testing.T) string {
	t.Helper()
	dir := must(os.Getwd())
	for {
		b, err := os.ReadFile(filepath.Join(dir, "testdata", "upgrade-v1.9.0", "hourglass.sqlite3"))
		if err == nil {
			path := filepath.Join(t.TempDir(), "hourglass.sqlite3")
			if err := os.WriteFile(path, b, 0o600); err != nil {
				t.Fatal(err)
			}
			return path
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("testdata/upgrade-v1.9.0/hourglass.sqlite3 not found above the working directory (Bazel: is it in the test's data?)")
		}
		dir = parent
	}
}

// databaseState is everything a migration could change.
type databaseState struct {
	version int
	master  []string            // every object with its SQL
	columns map[string][]string // by table
	rows    map[string][]string // by table, in columns
}

// readState reads the state without the store, so nothing is migrated. With
// columns given, rows are read in those tables and columns only.
func readState(t *testing.T, path string, columns map[string][]string) databaseState {
	t.Helper()
	db := must(sql.Open("sqlite", "file:"+path+"?mode=ro"))
	defer db.Close()
	st := databaseState{master: masterDump(t, db), columns: tableColumns(t, db)}
	if columns == nil {
		columns = st.columns
	}
	st.rows = dumpRows(t, db, columns)
	if err := db.QueryRow(`SELECT MAX(version) FROM schema_migrations`).Scan(&st.version); err != nil {
		t.Fatal(err)
	}
	return st
}

// lastObjectOf0012 is the name of the object 0012 creates last.
func lastObjectOf0012(t *testing.T) string {
	t.Helper()
	s := openAtVersion(t, filepath.Join(t.TempDir(), "h.db"), 12)
	defer s.Close()
	var name string
	if err := s.sqldb.QueryRow(`SELECT name FROM sqlite_master ORDER BY rowid DESC LIMIT 1`).Scan(&name); err != nil {
		t.Fatal(err)
	}
	return name
}

// DEP-30: 0012 adds five tables and two indexes. The SQL of every object
// v1.9.0 had is byte for byte what it was, and so is every row.
func TestDEP30_Migration0012OnlyAdds(t *testing.T) {
	path := copyV190Database(t)
	before := readState(t, path, nil)
	if before.version != 11 || len(before.rows["holds"]) == 0 || len(before.rows["ledger"]) == 0 {
		t.Fatalf("the fixture is not the one expected: version %d, %d holds, %d ledger rows",
			before.version, len(before.rows["holds"]), len(before.rows["ledger"]))
	}
	s := must(Open(path))
	var integrity string
	var violations int
	s.sqldb.QueryRow(`PRAGMA integrity_check`).Scan(&integrity)
	s.sqldb.QueryRow(`SELECT COUNT(*) FROM pragma_foreign_key_check`).Scan(&violations)
	if integrity != "ok" || violations != 0 {
		t.Errorf("after 0012: integrity %q, %d foreign-key violations", integrity, violations)
	}
	s.Close()
	after := readState(t, path, before.columns)

	had := map[string]bool{}
	for _, o := range before.master {
		had[o] = true
	}
	var added []string
	for _, o := range after.master {
		if had[o] {
			delete(had, o)
			continue
		}
		p := strings.SplitN(o, "|", 4)
		added = append(added, p[0]+" "+p[1])
	}
	for o := range had {
		t.Errorf("an object of v1.9.0 is gone or its SQL changed: %s", o)
	}
	sort.Strings(added)
	if want := []string{
		"index deployment_requests_one_open",
		"index deployment_requests_phase_run_at",
		"table deployment_calls",
		"table deployment_form",
		"table deployment_request_ids",
		"table deployment_requests",
		"table deployment_testers",
	}; !reflect.DeepEqual(added, want) {
		t.Errorf("0012 added %q, want %q", added, want)
	}

	for tb, want := range before.rows {
		got := after.rows[tb]
		if tb == "schema_migrations" {
			// The one new row, whatever it sorts next to; the others as before.
			var old []string
			for _, r := range got {
				if !strings.HasPrefix(r, "version=12|name=deployment_requests|") {
					old = append(old, r)
				}
			}
			if len(got) != len(want)+1 {
				t.Errorf("schema_migrations: %d rows, want one more than %d", len(got), len(want))
			}
			got = old
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: rows changed by 0012 (%d before, %d after)", tb, len(want), len(got))
		}
	}
	full := readState(t, path, nil)
	for tb := range full.columns {
		if _, old := before.columns[tb]; !old && len(full.rows[tb]) != 0 {
			t.Errorf("the new table %s has %d rows", tb, len(full.rows[tb]))
		}
	}
}

// DEP-30: 0012 only adds, so bad rows cannot make it fail. An index that
// already has the name of the last object it creates does, after every other
// statement has run. The database is then as it was, and opens once the index
// is gone.
func TestDEP30_FailedMigration0012LeavesTheDatabaseAsItWas(t *testing.T) {
	name := lastObjectOf0012(t)
	path := copyV190Database(t)
	plant := func(stmt string) {
		db := must(sql.Open("sqlite", "file:"+path))
		defer db.Close()
		must(db.Exec(stmt))
	}
	plant(`CREATE INDEX ` + name + ` ON users (email)`)
	before := readState(t, path, nil)

	s, err := Open(path)
	if err == nil {
		s.Close()
		t.Fatal("Open succeeded over an object with a clashing name")
	}
	if !strings.Contains(err.Error(), "migration 0012_deployment_requests") || !strings.Contains(err.Error(), name) {
		t.Fatalf("Open = %v, want a failure of migration 0012_deployment_requests at %s", err, name)
	}
	after := readState(t, path, nil)
	if after.version != 11 {
		t.Errorf("schema version %d after the failure, want 11", after.version)
	}
	for tb := range after.columns {
		if strings.HasPrefix(tb, "deployment_") {
			t.Errorf("table %s was left behind", tb)
		}
	}
	if !reflect.DeepEqual(after, before) {
		t.Error("the failed migration changed the schema or a row")
	}

	plant(`DROP INDEX ` + name)
	s, err = Open(path)
	if err != nil {
		t.Fatalf("Open without the clashing index: %v", err)
	}
	s.Close()
}

// DEP-30: a second start applies nothing. The rows of schema_migrations hold
// the time each migration was applied, so one applied again would show.
func TestDEP30_SecondStartAppliesNothing(t *testing.T) {
	path := copyV190Database(t)
	must(Open(path)).Close()
	first := readState(t, path, nil)
	if first.version != SchemaVersion() {
		t.Fatalf("schema version %d after the first start, want %d", first.version, SchemaVersion())
	}
	must(Open(path)).Close()
	if second := readState(t, path, nil); !reflect.DeepEqual(second, first) {
		t.Error("the second start changed the database")
	}
}
