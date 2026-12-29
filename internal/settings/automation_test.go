// SPDX-License-Identifier: MIT

package settings

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/panset/hourglass/internal/store"
)

// DEP-1: a new database has no row for the mode, and that reads as off. Only a
// save writes one, and the metering settings ignore it.
func TestDEP1_ModeIsOffWithNoRow(t *testing.T) {
	ctx := context.Background()
	at := time.Date(2026, 12, 29, 9, 0, 0, 0, time.UTC)
	st, err := store.Open(filepath.Join(t.TempDir(), "h.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if _, err := st.GetSetting(ctx, KeyAutomatedDeployment); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("a new database has a row for the mode (%v)", err)
	}
	if m, err := LoadAutomationMode(ctx, st); err != nil || m != AutomationOff {
		t.Fatalf("mode with no row = %q, %v; want off", m, err)
	}
	admin, err := st.CreateLocalAdmin(ctx, "admin", "hash", false, at)
	if err != nil {
		t.Fatal(err)
	}
	if ch, err := SaveAutomationMode(ctx, st, AutomationOff, AutomationOff, admin.ID, at); err != nil || ch != nil {
		t.Errorf("saving off over off = %+v, %v; want no change", ch, err)
	}
	if _, err := st.GetSetting(ctx, KeyAutomatedDeployment); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("saving no change wrote a row (%v)", err)
	}
	old := AutomationOff
	for _, next := range []AutomationMode{AutomationTesting, AutomationOn, AutomationOff} {
		ch, err := SaveAutomationMode(ctx, st, old, next, admin.ID, at)
		want := Change{Key: KeyAutomatedDeployment, Before: `"` + string(old) + `"`, After: `"` + string(next) + `"`}
		if err != nil || ch == nil || *ch != want {
			t.Fatalf("save %s = %+v, %v; want %+v", next, ch, err, want)
		}
		if m, err := LoadAutomationMode(ctx, st); err != nil || m != next {
			t.Errorf("mode after saving %s = %q, %v", next, m, err)
		}
		old = next
	}
	var fe *FieldError
	if _, err := SaveAutomationMode(ctx, st, AutomationOff, "always", admin.ID, at); !errors.As(err, &fe) || fe.Field != KeyAutomatedDeployment {
		t.Errorf("an unknown mode was not refused: %v", err)
	}
	if _, err := Load(ctx, st); err != nil {
		t.Errorf("Load with a row for the mode: %v", err)
	}
	for _, bad := range []string{`"always"`, `""`, `null`, `1`, `not json`} {
		if m, err := LoadAutomationMode(ctx, &fake{rows: []store.Setting{{Key: KeyAutomatedDeployment, ValueJSON: bad}}}); err == nil {
			t.Errorf("stored %s read as %q", bad, m)
		}
	}
}
