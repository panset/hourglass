// SPDX-License-Identifier: MIT

package deployform

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
)

func parseForm(t *testing.T, fields string) Form {
	t.Helper()
	f, err := LoadForm(FormFormat, `{"fields":`+fields+`}`)
	if err != nil {
		t.Fatalf("%v: %s", err, fields)
	}
	return f
}

// validForm parses and validates a form.
func validForm(t *testing.T, fields string) Form {
	t.Helper()
	f, err := parseForm(t, fields).Validate()
	if err != nil {
		t.Fatalf("%v: %s", err, fields)
	}
	return f
}

func wantRefused(t *testing.T, fields, field, label string) {
	t.Helper()
	_, err := parseForm(t, fields).Validate()
	var de *DefinitionError
	if !errors.As(err, &de) {
		t.Fatalf("got %v, want a refusal at %s: %s", err, field, fields)
	}
	if de.Field != field || !strings.HasPrefix(de.Message, label+": ") {
		t.Errorf("refused at %q with %q, want at %q naming %q", de.Field, de.Message, field, label)
	}
}

const (
	channelField = `{"key":"channel","label":"Channel","type":"choice","choices":["stable","next"]}`
	secretField  = `{"key":"access_code","label":"Access code","type":"secret"}`
)

func TestDEP2_FormSaveNamesTheInvalidField(t *testing.T) {
	// one is a form of a single field "Build" with more members.
	one := func(typ, more string) string {
		return `[{"key":"build","label":"Build","type":"` + typ + `"` + more + `}]`
	}
	dependent := func(cond string) string {
		return `[` + channelField + `,` + secretField + `,{"key":"note","label":"Note","type":"text"},{"key":"build","label":"Build","type":"text","show_when":` + cond + `}]`
	}
	list := func(n int, item string) string {
		out := make([]string, n)
		for i := range out {
			out[i] = strings.ReplaceAll(item, "#", fmt.Sprint(i))
		}
		return "[" + strings.Join(out, ",") + "]"
	}
	for _, c := range []struct{ name, fields, field, label string }{
		{"duplicate key", `[` + channelField + `,{"key":"channel","label":"Build","type":"text"}]`, "fields[1].key", "Build"},
		{"no key", `[{"key":"","label":"Build","type":"text"}]`, "fields[0].key", "Build"},
		{"bad key", `[{"key":"Build-No","label":"Build","type":"text"}]`, "fields[0].key", "Build"},
		{"key of 41", `[{"key":"` + strings.Repeat("a", 41) + `","label":"Build","type":"text"}]`, "fields[0].key", "Build"},
		{"no label", `[` + channelField + `,{"key":"build","label":" ","type":"text"}]`, "fields[1].label", "Field 2"},
		{"label of 81", `[{"key":"build","label":"` + strings.Repeat("é", 81) + `","type":"text"}]`, "fields[0].label", "Field 1"},
		{"help of 301", one("text", `,"help":"`+strings.Repeat("x", 301)+`"`), "fields[0].help", "Build"},
		{"unknown type", one("number", ""), "fields[0].type", "Build"},
		{"choice with no values", one("choice", ""), "fields[0].choices", "Build"},
		{"51 choices", one("choice", `,"choices":`+list(51, `"#"`)), "fields[0].choices", "Build"},
		{"repeated choice", one("choice", `,"choices":["1","3","1"]`), "fields[0].choices[2]", "Build"},
		{"blank choice", one("choice", `,"choices":["1"," "]`), "fields[0].choices[1]", "Build"},
		{"choice of 501", one("choice", `,"choices":["`+strings.Repeat("x", 501)+`"]`), "fields[0].choices[0]", "Build"},
		{"choices on a text", one("text", `,"choices":["1"]`), "fields[0].choices", "Build"},
		{"presets on a choice", one("choice", `,"choices":["1"],"presets":[{"key":"a","label":"A"}]`), "fields[0].presets", "Build"},
		{"presets on a secret", one("secret", `,"presets":[{"key":"a","label":"A"}]`), "fields[0].presets", "Build"},
		{"51 presets", one("text", `,"presets":`+list(51, `{"key":"a#","label":"A"}`)), "fields[0].presets", "Build"},
		{"bad preset key", one("text", `,"presets":[{"key":"A","label":"A"}]`), "fields[0].presets[0].key", "Build"},
		{"preset without a label", one("text", `,"presets":[{"key":"a","label":""}]`), "fields[0].presets[0].label", "Build"},
		{"repeated preset key", one("text", `,"presets":[{"key":"a","label":"A"},{"key":"a","label":"B"}]`), "fields[0].presets[1].key", "Build"},
		{"default not a choice", one("choice", `,"choices":["1"],"default":"2"`), "fields[0].default", "Build"},
		{"default of a choice not a string", one("choice", `,"choices":["1"],"default":1`), "fields[0].default", "Build"},
		{"default of an unknown preset", one("text", `,"default":{"preset":"a"}`), "fields[0].default", "Build"},
		{"default with another member", one("text", `,"presets":[{"key":"a","label":"A"}],"default":{"preset":"a","text":"b"}`), "fields[0].default", "Build"},
		{"default of a text not a string", one("text", `,"default":true`), "fields[0].default", "Build"},
		{"default text of 501", one("text", `,"default":"`+strings.Repeat("x", 501)+`"`), "fields[0].default", "Build"},
		{"default of a checkbox a string", one("checkbox", `,"default":"true"`), "fields[0].default", "Build"},
		{"secret with a default", one("secret", `,"default":"x"`), "fields[0].default", "Build"},
		{"condition on a missing field", dependent(`{"field":"replicas","any_of":["3"]}`), "fields[3].show_when.field", "Build"},
		{"condition without a field", dependent(`{"field":"","any_of":["3"]}`), "fields[3].show_when.field", "Build"},
		{"condition on a secret", dependent(`{"field":"access_code","any_of":["x"]}`), "fields[3].show_when.field", "Build"},
		{"condition on a text", dependent(`{"field":"note","any_of":["x"]}`), "fields[3].show_when.field", "Build"},
		{"condition without values", dependent(`{"field":"channel","any_of":[]}`), "fields[3].show_when.any_of", "Build"},
		{"condition on a value the field does not have", dependent(`{"field":"channel","any_of":["next","beta"]}`), "fields[3].show_when.any_of[1]", "Build"},
	} {
		t.Run(c.name, func(t *testing.T) { wantRefused(t, c.fields, c.field, c.label) })
	}

	_, err := parseForm(t, list(51, `{"key":"a#","label":"A","type":"text"}`)).Validate()
	var de *DefinitionError
	if !errors.As(err, &de) || de.Field != "fields" {
		t.Errorf("51 fields: %v", err)
	}
	validForm(t, list(50, `{"key":"a#","label":"A","type":"text"}`))
}

func TestDEP5_RequiredSecretIsRefusedAndNamed(t *testing.T) {
	wantRefused(t, `[`+channelField+`,{"key":"access_code","label":"Access code","type":"secret","required":true}]`, "fields[1].required", "Access code")
	validForm(t, `[`+secretField+`]`)
}

func TestDEP4_ConditionOnItselfOrInALoopIsRefused(t *testing.T) {
	field := func(key, label, on string) string {
		cond := ""
		if on != "" {
			cond = `,"show_when":{"field":"` + on + `","any_of":["1"]}`
		}
		return `{"key":"` + key + `","label":"` + label + `","type":"choice","choices":["1"]` + cond + `}`
	}
	form := func(fs ...string) string { return "[" + strings.Join(fs, ",") + "]" }
	// Both refusals name the same member, so the message tells them apart.
	refused := func(fields, at, label, message string) {
		t.Helper()
		wantRefused(t, fields, at, label)
		if _, err := parseForm(t, fields).Validate(); err.Error() != label+": "+message+"." {
			t.Errorf("refused with %q, want %q", err, label+": "+message+".")
		}
	}
	refused(form(field("a", "A", "a")), "fields[0].show_when.field", "A", "a field cannot depend on itself")
	refused(form(field("a", "A", "b"), field("b", "B", "a")), "fields[0].show_when.field", "A", "the conditions form a loop (A, B, A)")
	refused(form(field("a", "A", "c"), field("b", "B", "a"), field("c", "C", "b")), "fields[0].show_when.field", "A", "the conditions form a loop (A, C, B, A)")
	// The field named is in the loop, not one that only hangs on it.
	refused(form(field("d", "D", "a"), field("a", "A", "b"), field("b", "B", "a")), "fields[1].show_when.field", "A", "the conditions form a loop (A, B, A)")
	// A chain is no loop, in any order, nor are two fields on one.
	validForm(t, form(field("c", "C", "b"), field("b", "B", "a"), field("a", "A", ""), field("d", "D", "a")))
}

// A valid definition is stored in one form, whatever the request's spelling.
func TestValidateNormalizesTheDefinition(t *testing.T) {
	got, err := json.Marshal(validForm(t, `[
		{"key":"build","label":"Build","type":"text","presets":[{"key":"a","label":"A"}],"default":{ "Preset" : "a" }},
		{"key":"channel","label":"Channel","type":"choice","choices":["1"],"default":null},
		{"key":"keep_logs","label":"Keep logs","type":"checkbox","presets":[],"default": true }]`))
	const want = `{"fields":[` +
		`{"key":"build","label":"Build","type":"text","required":false,"presets":[{"key":"a","label":"A"}],"default":{"preset":"a"}},` +
		`{"key":"channel","label":"Channel","type":"choice","required":false,"choices":["1"]},` +
		`{"key":"keep_logs","label":"Keep logs","type":"checkbox","required":false,"default":true}]}`
	if err != nil || string(got) != want {
		t.Errorf("stored as %s (%v), want %s", got, err, want)
	}
	empty, err := Form{}.Validate()
	if b, _ := json.Marshal(empty); err != nil || string(b) != `{"fields":[]}` {
		t.Errorf("a form with no fields: %s, %v", b, err)
	}
}
