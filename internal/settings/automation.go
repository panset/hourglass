// SPDX-License-Identifier: MIT

package settings

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

// The mode of automated deployment (DEP-1) is kept outside Settings, as the
// manager settings are, and outside GET and PUT /admin/settings altogether, so
// those answer as they did before the feature existed.

// KeyAutomatedDeployment stores the AutomationMode.
const KeyAutomatedDeployment = "automated_deployment"

// AutomationMode says who can ask for a deployment.
type AutomationMode string

const (
	// AutomationOff: nobody. What an absent row reads as.
	AutomationOff AutomationMode = "off"
	// AutomationTesting: only the testers an admin has named.
	AutomationTesting AutomationMode = "testing"
	// AutomationOn: everyone who can acquire.
	AutomationOn AutomationMode = "on"
)

// Valid reports whether m is one of the three values.
func (m AutomationMode) Valid() bool {
	return m == AutomationOff || m == AutomationTesting || m == AutomationOn
}

// LoadAutomationMode reads the mode: off when there is no row. An install and
// an upgrade write none. A stored value that is not a mode is an error.
func LoadAutomationMode(ctx context.Context, r Reader) (AutomationMode, error) {
	rows, err := r.AllSettings(ctx)
	if err != nil {
		return "", err
	}
	for _, row := range rows {
		if row.Key != KeyAutomatedDeployment {
			continue
		}
		var m AutomationMode
		if err := json.Unmarshal([]byte(row.ValueJSON), &m); err != nil {
			return "", fmt.Errorf("stored setting %q: %w", row.Key, err)
		}
		if !m.Valid() {
			return "", fmt.Errorf("stored setting %q: unknown value %q", row.Key, m)
		}
		return m, nil
	}
	return AutomationOff, nil
}

// SaveAutomationMode validates next and writes it when it differs from old. It
// returns the change for the audit log, or nil when there is none. What must be
// in place before the mode leaves off is the caller's check.
func SaveAutomationMode(ctx context.Context, w Writer, old, next AutomationMode, actorID int64, at time.Time) (*Change, error) {
	if !next.Valid() {
		return nil, fieldErr(KeyAutomatedDeployment, "must be %q, %q or %q", AutomationOff, AutomationTesting, AutomationOn)
	}
	if old == next {
		return nil, nil
	}
	before, err := json.Marshal(old)
	if err != nil {
		return nil, err
	}
	after, err := json.Marshal(next)
	if err != nil {
		return nil, err
	}
	if err := w.PutSetting(ctx, KeyAutomatedDeployment, string(after), &actorID, at); err != nil {
		return nil, fmt.Errorf("save %q: %w", KeyAutomatedDeployment, err)
	}
	return &Change{Key: KeyAutomatedDeployment, Before: string(before), After: string(after)}, nil
}
