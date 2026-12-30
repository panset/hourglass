// SPDX-License-Identifier: MIT

// Package deployform is the deployment form and what a request keeps of it
// (docs/design/deployment-requests.md, sections B and E), and a request as
// readers and events give it (C2, C3). It is pure: it reads no database (it
// takes stored rows as arguments), does no HTTP, and imports none of the
// packages that use it.
package deployform

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

// The format versions this code writes. Each stored document is read by one
// Load function that switches on the version stored beside it, so a later
// format adds a case and every earlier one still loads (DEP-30).
const (
	// FormFormat is deployment_form.format_version.
	FormFormat = 1
	// RequestFormat is deployment_requests.format_version. It covers the
	// snapshot, the answers and the resolved values.
	RequestFormat = 1
)

// Form is a form definition.
type Form struct {
	Fields []Field `json:"fields"`
}

// Field is one field of a form.
type Field struct {
	Key      string          `json:"key"`
	Label    string          `json:"label"`
	Type     string          `json:"type"` // text, choice, secret or checkbox
	Required bool            `json:"required"`
	Help     string          `json:"help,omitempty"`
	Choices  []string        `json:"choices,omitempty"`
	Presets  []Preset        `json:"presets,omitempty"`
	Default  json.RawMessage `json:"default,omitempty"` // a string, a boolean or {"preset": key}
	ShowWhen *Condition      `json:"show_when,omitempty"`
}

// Preset is a named alternative to typing a text.
type Preset struct {
	Key   string `json:"key"`
	Label string `json:"label"`
}

// Condition shows a field only when another field has one of the values.
type Condition struct {
	Field string   `json:"field"`
	AnyOf []string `json:"any_of"`
}

// Snapshot is what a request keeps of the form it was submitted with.
type Snapshot struct {
	Fields []SnapshotField `json:"fields"`
}

// SnapshotField is one field that was shown when the request was submitted.
type SnapshotField struct {
	Key     string   `json:"key"`
	Label   string   `json:"label"`
	Type    string   `json:"type"`
	Presets []Preset `json:"presets,omitempty"`
}

// StoredAnswer is an answer as a request keeps it: exactly one member is set.
// It has no member for a secret's value, only for whether one was given (DEP-5).
type StoredAnswer struct {
	Choice      *string `json:"choice,omitempty"`
	Text        *string `json:"text,omitempty"`
	Preset      *string `json:"preset,omitempty"`
	Checked     *bool   `json:"checked,omitempty"`
	SecretGiven *bool   `json:"secret_given,omitempty"`
}

// LoadForm reads deployment_form.definition_json.
func LoadForm(version int, doc string) (Form, error) {
	switch version {
	case 1:
		var f Form
		err := decode("form definition", doc, &f)
		return f, err
	}
	return Form{}, unknownFormat("form definition", version)
}

// LoadSnapshot reads deployment_requests.form_json.
func LoadSnapshot(version int, doc string) (Snapshot, error) {
	switch version {
	case 1:
		var s Snapshot
		err := decode("saved form", doc, &s)
		return s, err
	}
	return Snapshot{}, unknownFormat("saved form", version)
}

// LoadAnswers reads deployment_requests.answers_json: an answer per field key.
func LoadAnswers(version int, doc string) (map[string]StoredAnswer, error) {
	switch version {
	case 1:
		var a map[string]StoredAnswer
		err := decode("saved answers", doc, &a)
		return a, err
	}
	return nil, unknownFormat("saved answers", version)
}

// LoadResolved reads deployment_requests.resolved_json: a value per field key.
// An empty document means the integration service reported none.
func LoadResolved(version int, doc string) (map[string]string, error) {
	switch version {
	case 1:
		if doc == "" {
			return nil, nil
		}
		var r map[string]string
		err := decode("resolved values", doc, &r)
		return r, err
	}
	return nil, unknownFormat("resolved values", version)
}

func unknownFormat(what string, version int) error {
	return fmt.Errorf("deployform: %s has unknown format version %d", what, version)
}

// decode is strict: a member this format does not have means the document was
// written in another format, and dropping it would lose data silently. Its
// errors leave the decoder's text out, which could quote a stored value.
func decode(what, doc string, v any) error {
	dec := json.NewDecoder(bytes.NewReader([]byte(doc)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return fmt.Errorf("deployform: %s is not a valid document of its format", what)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return fmt.Errorf("deployform: %s has data after its end", what)
	}
	return nil
}
