// SPDX-License-Identifier: MIT

package deployform

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func readGolden(t *testing.T, name string, v any) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, v); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
}

func ptr[T any](v T) *T { return &v }

// DEP-30: a form and a request saved in format 1 load with every value they
// have. The golden files are what a release has written: never edit them, add
// new files for a new format. The versions are written out here on purpose, so
// this still tests format 1 when FormFormat and RequestFormat have moved on.
func TestDEP30_FormatOneFormAndRequestStillLoad(t *testing.T) {
	var savedForm struct {
		Version    int             `json:"format_version"`
		Definition json.RawMessage `json:"definition_json"`
	}
	readGolden(t, "form_v1.json", &savedForm)
	var savedRequest struct {
		Version  int             `json:"format_version"`
		Form     json.RawMessage `json:"form_json"`
		Answers  json.RawMessage `json:"answers_json"`
		Resolved json.RawMessage `json:"resolved_json"`
	}
	readGolden(t, "request_v1.json", &savedRequest)
	if savedForm.Version != 1 || savedRequest.Version != 1 {
		t.Fatalf("the golden files are of format %d and %d, want 1", savedForm.Version, savedRequest.Version)
	}
	passed := []Preset{{Key: "latest_passed", Label: "Latest that passed checks"}}

	form, err := LoadForm(savedForm.Version, string(savedForm.Definition))
	wantForm := Form{Fields: []Field{
		{Key: "channel", Label: "Channel", Type: "choice", Required: true, Help: "Which line to install.",
			Choices: []string{"stable", "next"}, Default: json.RawMessage(`"stable"`)},
		{Key: "replicas", Label: "Replicas", Type: "choice", Required: true, Choices: []string{"1", "3"},
			ShowWhen: &Condition{Field: "channel", AnyOf: []string{"next"}}},
		{Key: "build", Label: "Build", Type: "text", Required: true, Presets: passed,
			Default: json.RawMessage(`{"preset": "latest_passed"}`)},
		{Key: "access_code", Label: "Access code", Type: "secret"},
		{Key: "keep_logs", Label: "Keep logs", Type: "checkbox", Default: json.RawMessage(`false`)},
	}}
	if err != nil || !reflect.DeepEqual(form, wantForm) {
		t.Errorf("form = %+v, %v\nwant %+v", form, err, wantForm)
	}

	snap, err := LoadSnapshot(savedRequest.Version, string(savedRequest.Form))
	wantSnap := Snapshot{Fields: []SnapshotField{
		{Key: "channel", Label: "Channel", Type: "choice"},
		{Key: "replicas", Label: "Replicas", Type: "choice"},
		{Key: "build", Label: "Build", Type: "text", Presets: passed},
		{Key: "note", Label: "Note", Type: "text"},
		{Key: "access_code", Label: "Access code", Type: "secret"},
		{Key: "keep_logs", Label: "Keep logs", Type: "checkbox"},
	}}
	if err != nil || !reflect.DeepEqual(snap, wantSnap) {
		t.Errorf("snapshot = %+v, %v\nwant %+v", snap, err, wantSnap)
	}

	answers, err := LoadAnswers(savedRequest.Version, string(savedRequest.Answers))
	wantAnswers := map[string]StoredAnswer{
		"channel":     {Choice: ptr("next")},
		"replicas":    {Choice: ptr("3")},
		"build":       {Preset: ptr("latest_passed")},
		"note":        {Text: ptr("latest_passed")},
		"access_code": {SecretGiven: ptr(true)},
		"keep_logs":   {Checked: ptr(false)},
	}
	if err != nil || !reflect.DeepEqual(answers, wantAnswers) {
		t.Errorf("answers = %+v, %v\nwant %+v", answers, err, wantAnswers)
	}

	resolved, err := LoadResolved(savedRequest.Version, string(savedRequest.Resolved))
	if err != nil || !reflect.DeepEqual(resolved, map[string]string{"build": "build-207"}) {
		t.Errorf("resolved = %v, %v", resolved, err)
	}
	if resolved, err := LoadResolved(1, ""); err != nil || resolved != nil {
		t.Errorf("no resolved values = %v, %v", resolved, err)
	}
}

// A document of a format this code does not know, or that does not fit its
// format, is an error, never a half-read value.
func TestDEP30_UnknownFormatIsAnError(t *testing.T) {
	load := map[string]func(int, string) error{
		"form":     func(v int, d string) error { _, err := LoadForm(v, d); return err },
		"snapshot": func(v int, d string) error { _, err := LoadSnapshot(v, d); return err },
		"answers":  func(v int, d string) error { _, err := LoadAnswers(v, d); return err },
		"resolved": func(v int, d string) error { _, err := LoadResolved(v, d); return err },
	}
	for name, f := range load {
		for _, v := range []int{0, 2} {
			if err := f(v, `{}`); err == nil || !strings.Contains(err.Error(), "unknown format version") {
				t.Errorf("%s: format %d: %v", name, v, err)
			}
		}
		for _, doc := range []string{`{} {}`, `{`, `[]`} {
			if f(1, doc) == nil {
				t.Errorf("%s: loaded %s", name, doc)
			}
		}
	}
	if _, err := LoadForm(1, `{"fields": [], "pages": []}`); err == nil {
		t.Error("a form with a member format 1 does not have was loaded")
	}
	// A stored secret would be a leak (DEP-5): it does not load, and the error
	// does not repeat it.
	if _, err := LoadAnswers(1, `{"access_code": {"secret": "hunter2"}}`); err == nil || strings.Contains(err.Error(), "hunter2") {
		t.Errorf("answers holding a secret: %v", err)
	}
}
