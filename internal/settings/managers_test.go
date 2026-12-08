// SPDX-License-Identifier: MIT

package settings

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/panset/hourglass/internal/store"
)

// MGR-7 (B3): no row reads as assigned_only, and loading the metering
// settings ignores the key.
func TestMGR7_LoadManagersDefaultWithoutRow(t *testing.T) {
	f := &fake{rows: []store.Setting{{Key: KeyDefaultAllowance, ValueJSON: "250"}}}
	m, err := LoadManagers(context.Background(), f)
	if err != nil || m.TakeBack != TakeBackAssignedOnly || m != DefaultManagers() {
		t.Fatalf("LoadManagers without a row = %+v, %v", m, err)
	}
	f.rows = append(f.rows, store.Setting{Key: KeyManagerTakeBack, ValueJSON: `"anything_left"`})
	m, err = LoadManagers(context.Background(), f)
	if err != nil || m.TakeBack != TakeBackAnythingLeft {
		t.Fatalf("LoadManagers with anything_left = %+v, %v", m, err)
	}
	s, err := Load(context.Background(), f)
	if err != nil || s.DefaultAllowanceMT != 250000 {
		t.Fatalf("Load with the managers row = %+v, %v", s, err)
	}
	for _, bad := range []string{`"everything"`, `1`, `not json`} {
		f.rows = []store.Setting{{Key: KeyManagerTakeBack, ValueJSON: bad}}
		if _, err := LoadManagers(context.Background(), f); err == nil {
			t.Errorf("LoadManagers accepted stored %s", bad)
		}
	}
}

// MGR-7: SaveManagers writes only a change, attributed to the actor, and
// returns it in the Change shape Save uses.
func TestMGR7_SaveManagersChangeList(t *testing.T) {
	ctx := context.Background()
	at := time.Date(2026, 12, 7, 9, 0, 0, 0, time.UTC)
	f := &fake{}
	ch, err := SaveManagers(ctx, f, DefaultManagers(), DefaultManagers(), 7, at)
	if err != nil || len(ch) != 0 || len(f.puts) != 0 {
		t.Fatalf("unchanged save: %v %v %v", ch, err, f.puts)
	}
	ch, err = SaveManagers(ctx, f, DefaultManagers(), Managers{TakeBack: TakeBackAnythingLeft}, 7, at)
	want := []Change{{Key: KeyManagerTakeBack, Before: `"assigned_only"`, After: `"anything_left"`}}
	if err != nil || !reflect.DeepEqual(ch, want) {
		t.Fatalf("changed save: %+v %v", ch, err)
	}
	if f.puts[KeyManagerTakeBack] != `"anything_left"` || f.by[KeyManagerTakeBack] != 7 {
		t.Fatalf("stored %v by %v", f.puts, f.by)
	}
	_, err = SaveManagers(ctx, f, DefaultManagers(), Managers{TakeBack: "everything"}, 7, at)
	var fe *FieldError
	if !errors.As(err, &fe) || fe.Field != KeyManagerTakeBack {
		t.Fatalf("invalid save error %v", err)
	}
}

// MGR-7 against the real store: the saved value loads back, and the metering
// settings are untouched by it.
func TestMGR7_ManagersRoundTripInStore(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(t.TempDir() + "/h.db")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	admin, err := st.CreateLocalAdmin(ctx, "admin", "x", false, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	before, _ := Load(ctx, st)
	if _, err := SaveManagers(ctx, st, DefaultManagers(), Managers{TakeBack: TakeBackAnythingLeft}, admin.ID, time.Now()); err != nil {
		t.Fatal(err)
	}
	m, err := LoadManagers(ctx, st)
	if err != nil || m.TakeBack != TakeBackAnythingLeft {
		t.Fatalf("round trip %+v %v", m, err)
	}
	after, err := Load(ctx, st)
	if err != nil || !reflect.DeepEqual(before, after) {
		t.Fatalf("Settings changed by the managers key: %+v vs %+v (%v)", before, after, err)
	}
}
