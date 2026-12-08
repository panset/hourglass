// SPDX-License-Identifier: MIT

package settings

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

// The manager settings are a group of their own in the settings table, next
// to Settings rather than in it: they are not metering settings, and Settings
// writes every key of keyOrder to GET /admin/settings, which the API contract
// extends separately (MGR-7). Load ignores the key, so a database that has
// the row still loads its Settings unchanged.

// KeyManagerTakeBack stores what a manager can take back (B1-B3).
const KeyManagerTakeBack = "manager_take_back"

// TakeBackMode is the take-back setting's value.
type TakeBackMode string

const (
	// TakeBackAssignedOnly (value 1, the default, B1): a manager takes back
	// at most the unspent part of what they assigned.
	TakeBackAssignedOnly TakeBackMode = "assigned_only"
	// TakeBackAnythingLeft (value 2, B2): a manager can also take back what
	// is left of a person's own tokens, allowance included.
	TakeBackAnythingLeft TakeBackMode = "anything_left"
)

// Valid reports whether m is one of the two values.
func (m TakeBackMode) Valid() bool {
	return m == TakeBackAssignedOnly || m == TakeBackAnythingLeft
}

// Managers is the manager settings group.
type Managers struct {
	TakeBack TakeBackMode
}

// DefaultManagers is what an absent row reads as: assigned_only (B3). An
// upgrade writes nothing.
func DefaultManagers() Managers { return Managers{TakeBack: TakeBackAssignedOnly} }

// Validate checks every field.
func (m Managers) Validate() error {
	if !m.TakeBack.Valid() {
		return fieldErr(KeyManagerTakeBack, "must be %q or %q", TakeBackAssignedOnly, TakeBackAnythingLeft)
	}
	return nil
}

// LoadManagers reads the manager settings. A missing key takes its default; a
// stored value that cannot be decoded or is not one of the values is an
// error.
func LoadManagers(ctx context.Context, r Reader) (Managers, error) {
	rows, err := r.AllSettings(ctx)
	if err != nil {
		return Managers{}, err
	}
	m := DefaultManagers()
	for _, row := range rows {
		if row.Key != KeyManagerTakeBack {
			continue
		}
		var v string
		if err := json.Unmarshal([]byte(row.ValueJSON), &v); err != nil {
			return Managers{}, fmt.Errorf("stored setting %q: %w", row.Key, err)
		}
		m.TakeBack = TakeBackMode(v)
		if err := m.Validate(); err != nil {
			return Managers{}, fmt.Errorf("stored setting %q: %w", row.Key, err)
		}
	}
	return m, nil
}

// SaveManagers validates next and writes only the keys whose JSON value
// differs from old, attributing them to actorID at at. It returns the changes
// in the shape Save does, so the API audits both groups in one
// settings.update entry.
func SaveManagers(ctx context.Context, w Writer, old, next Managers, actorID int64, at time.Time) ([]Change, error) {
	if err := next.Validate(); err != nil {
		return nil, err
	}
	before, err := json.Marshal(string(old.TakeBack))
	if err != nil {
		return nil, err
	}
	after, err := json.Marshal(string(next.TakeBack))
	if err != nil {
		return nil, err
	}
	if string(before) == string(after) {
		return nil, nil
	}
	if err := w.PutSetting(ctx, KeyManagerTakeBack, string(after), &actorID, at); err != nil {
		return nil, fmt.Errorf("save %q: %w", KeyManagerTakeBack, err)
	}
	return []Change{{Key: KeyManagerTakeBack, Before: string(before), After: string(after)}}, nil
}
