// SPDX-License-Identifier: MIT

package deployform

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// sampleFields has every type, a preset, and Replicas shown only for "next".
const sampleFields = `[
	{"key":"channel","label":"Channel","type":"choice","required":true,"choices":["stable","next"]},
	{"key":"replicas","label":"Replicas","type":"choice","required":true,"choices":["1","3"],"show_when":{"field":"channel","any_of":["next"]}},
	{"key":"build","label":"Build","type":"text","required":true,"presets":[{"key":"latest_passed","label":"Latest that passed checks"}]},
	{"key":"note","label":"Note","type":"text"},
	{"key":"access_code","label":"Access code","type":"secret"},
	{"key":"keep_logs","label":"Keep logs","type":"checkbox"}]`

func parseAnswers(t *testing.T, s string) map[string]Answer {
	t.Helper()
	var a map[string]Answer
	if err := decode("answers", s, &a); err != nil {
		t.Fatalf("%v: %s", err, s)
	}
	return a
}

func toJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// wantProblems checks which fields are refused.
func wantProblems(t *testing.T, f Form, answers string, keys ...string) map[string]string {
	t.Helper()
	clean, problems := f.CheckAnswers(parseAnswers(t, answers))
	got := []string{}
	for k := range problems {
		got = append(got, k)
	}
	slices.Sort(got)
	slices.Sort(keys)
	if !slices.Equal(got, keys) {
		t.Errorf("%s: refused %v, want %v", answers, problems, keys)
	}
	if (len(keys) > 0) != (clean == nil) {
		t.Errorf("%s: answers %v beside %d problems", answers, clean, len(problems))
	}
	return problems
}

func TestDEP3_PresetAndTypedTextAreDistinctOnTheWire(t *testing.T) {
	f := validForm(t, sampleFields)
	check := func(answer, wantKind string) {
		t.Helper()
		clean, problems := f.CheckAnswers(parseAnswers(t, `{"channel":{"choice":"stable"},"build":`+answer+`}`))
		if problems != nil {
			t.Fatalf("%s refused: %v", answer, problems)
		}
		// What the service receives, and what the request keeps.
		_, kept := f.Keep(clean)
		want := `{"` + wantKind + `":"latest_passed"}`
		if got := toJSON(t, clean["build"]); got != want {
			t.Errorf("%s is sent as %s, want %s", answer, got, want)
		}
		if got := toJSON(t, kept["build"]); got != want {
			t.Errorf("%s is kept as %s, want %s", answer, got, want)
		}
	}
	check(`{"preset":"latest_passed"}`, "preset")
	check(`{"text":"latest_passed"}`, "text")
	wantProblems(t, f, `{"channel":{"choice":"stable"},"build":{"preset":"latest_passed","text":"latest_passed"}}`, "build")
	wantProblems(t, f, `{"channel":{"choice":"stable"},"build":{"preset":"other"}}`, "build")
}

func TestDEP4_HiddenFieldIsRefusedAndNeverRequired(t *testing.T) {
	f := validForm(t, sampleFields)
	const build = `"build":{"text":"207"}`
	// Hidden: not required, and refused when it has an answer, a valid one too.
	wantProblems(t, f, `{"channel":{"choice":"stable"},`+build+`}`)
	wantProblems(t, f, `{"channel":{"choice":"stable"},"replicas":{"choice":"3"},`+build+`}`, "replicas")
	// Shown: required, and accepted.
	wantProblems(t, f, `{"channel":{"choice":"next"},`+build+`}`, "replicas")
	wantProblems(t, f, `{"channel":{"choice":"next"},"replicas":{"choice":"3"},`+build+`}`)
	// A hidden secret or checkbox may have no answer either, not even a blank one.
	g := validForm(t, `[`+channelField+`,
		{"key":"access_code","label":"Access code","type":"secret","show_when":{"field":"channel","any_of":["next"]}},
		{"key":"keep_logs","label":"Keep logs","type":"checkbox","required":true,"show_when":{"field":"channel","any_of":["next"]}}]`)
	wantProblems(t, g, `{"channel":{"choice":"stable"}}`)
	wantProblems(t, g, `{"channel":{"choice":"stable"},"access_code":{"secret":""},"keep_logs":{"checked":false}}`, "access_code", "keep_logs")
}

// DEP-4: which fields are shown over chains of conditions.
func TestDEP4_ShownFollowsChainsOfConditions(t *testing.T) {
	// replicas <- channel; keep_logs <- replicas; note <- keep_logs ticked;
	// build <- keep_logs not ticked. Listed out of order on purpose.
	f := validForm(t, `[
		{"key":"note","label":"Note","type":"text","show_when":{"field":"keep_logs","any_of":["true"]}},
		{"key":"build","label":"Build","type":"text","show_when":{"field":"keep_logs","any_of":["false"]}},
		{"key":"keep_logs","label":"Keep logs","type":"checkbox","show_when":{"field":"replicas","any_of":["2","3"]}},
		{"key":"replicas","label":"Replicas","type":"choice","choices":["1","2","3"],"show_when":{"field":"channel","any_of":["next"]}},
		{"key":"channel","label":"Channel","type":"choice","choices":["stable","next"]}]`)
	for _, c := range []struct{ name, answers, shown string }{
		{"nothing answered", `{}`, "channel"},
		{"condition not met", `{"channel":{"choice":"stable"}}`, "channel"},
		{"first link", `{"channel":{"choice":"next"}}`, "channel replicas"},
		{"second link not met", `{"channel":{"choice":"next"},"replicas":{"choice":"1"}}`, "channel replicas"},
		{"any of the values", `{"channel":{"choice":"next"},"replicas":{"choice":"2"},"keep_logs":{"checked":true}}`, "channel keep_logs note replicas"},
		{"whole chain, ticked", `{"channel":{"choice":"next"},"replicas":{"choice":"3"},"keep_logs":{"checked":true}}`, "channel keep_logs note replicas"},
		{"whole chain, not ticked", `{"channel":{"choice":"next"},"replicas":{"choice":"3"},"keep_logs":{"checked":false}}`, "build channel keep_logs replicas"},
		{"no answer to a checkbox is not ticked", `{"channel":{"choice":"next"},"replicas":{"choice":"3"}}`, "build channel keep_logs replicas"},
		{"broken at the first link, later answers left over", `{"channel":{"choice":"stable"},"replicas":{"choice":"3"},"keep_logs":{"checked":true}}`, "channel"},
		{"an answer of another kind satisfies nothing", `{"channel":{"text":"next"}}`, "channel"},
	} {
		got := []string{}
		for k, yes := range f.Shown(parseAnswers(t, c.answers)) {
			if yes {
				got = append(got, k)
			}
		}
		slices.Sort(got)
		if s := strings.Join(got, " "); s != c.shown {
			t.Errorf("%s: shown %q, want %q", c.name, s, c.shown)
		}
	}
}

func TestCheckAnswers(t *testing.T) {
	f := validForm(t, sampleFields)
	const ok = `"channel":{"choice":"stable"},"build":{"text":"207"}`
	long := strings.Repeat("é", 500)
	for _, c := range []struct {
		name, answers string
		refused       []string
	}{
		{"all required missing", `{}`, []string{"channel", "build"}},
		{"blank required text", `{"channel":{"choice":"stable"},"build":{"text":"  "}}`, []string{"build"}},
		{"unknown field", `{` + ok + `,"other":{"text":"x"}}`, []string{"other"}},
		{"not one of the choices", `{"channel":{"choice":"beta"},"build":{"text":"207"}}`, []string{"channel"}},
		{"member of another type", `{"channel":{"text":"stable"},"build":{"choice":"207"},"access_code":{"text":"x"},"keep_logs":{"choice":"true"}}`,
			[]string{"channel", "build", "access_code", "keep_logs"}},
		{"no member", `{` + ok + `,"note":{}}`, []string{"note"}},
		{"null member", `{` + ok + `,"note":{"text":null}}`, []string{"note"}},
		{"500 characters", `{` + ok + `,"note":{"text":" ` + long + ` "},"access_code":{"secret":"` + long + `"}}`, nil},
		{"501 characters", `{` + ok + `,"note":{"text":"` + long + `x"},"access_code":{"secret":"` + long + `x"}}`, []string{"note", "access_code"}},
	} {
		t.Run(c.name, func(t *testing.T) { wantProblems(t, f, c.answers, c.refused...) })
	}

	g := validForm(t, `[{"key":"keep_logs","label":"Keep logs","type":"checkbox","required":true}]`)
	wantProblems(t, g, `{}`, "keep_logs")
	wantProblems(t, g, `{"keep_logs":{"checked":false}}`, "keep_logs")
	wantProblems(t, g, `{"keep_logs":{"checked":true}}`)
}

// DEP-5: no message repeats a submitted value.
func TestDEP5_AnswerMessagesNeverRepeatAValue(t *testing.T) {
	const value = "zq81-example"
	f := validForm(t, sampleFields)
	for _, member := range []string{"choice", "text", "preset", "secret"} {
		in := map[string]Answer{}
		for _, fd := range f.Fields {
			in[fd.Key] = parseAnswers(t, `{"x":{"`+member+`":"`+value+`"}}`)["x"]
		}
		in["access_code"] = Answer{Secret: ptr(value + strings.Repeat("x", 500))}
		_, problems := f.CheckAnswers(in)
		if len(problems) == 0 || strings.Contains(toJSON(t, problems), value) {
			t.Errorf("%s: messages %v", member, problems)
		}
	}
}

// B2, B3: blank answers are not sent, and a request keeps the shown fields and
// never a secret.
func TestKeepStripsSecretsAndHiddenFields(t *testing.T) {
	f := validForm(t, sampleFields)
	run := func(answers, wantSent, wantKept string) Snapshot {
		t.Helper()
		clean, problems := f.CheckAnswers(parseAnswers(t, answers))
		if problems != nil {
			t.Fatalf("%s refused: %v", answers, problems)
		}
		snap, kept := f.Keep(clean)
		if got := toJSON(t, clean); got != wantSent {
			t.Errorf("sent %s, want %s", got, wantSent)
		}
		if got := toJSON(t, kept); got != wantKept {
			t.Errorf("kept %s, want %s", got, wantKept)
		}
		// What is kept loads again as the stored format.
		back, err := LoadAnswers(RequestFormat, toJSON(t, kept))
		if err != nil || !reflect.DeepEqual(back, kept) {
			t.Errorf("kept answers load as %v, %v", back, err)
		}
		if s, err := LoadSnapshot(RequestFormat, toJSON(t, snap)); err != nil || !reflect.DeepEqual(s, snap) {
			t.Errorf("the snapshot loads as %v, %v", s, err)
		}
		return snap
	}
	snap := run(`{"channel":{"choice":"stable"},"build":{"text":" 207 "},"note":{"text":" "},"access_code":{"secret":" "}}`,
		`{"build":{"text":"207"},"channel":{"choice":"stable"}}`,
		`{"access_code":{"secret_given":false},"build":{"text":"207"},"channel":{"choice":"stable"}}`)
	const wantSnap = `{"fields":[{"key":"channel","label":"Channel","type":"choice"},` +
		`{"key":"build","label":"Build","type":"text","presets":[{"key":"latest_passed","label":"Latest that passed checks"}]},` +
		`{"key":"note","label":"Note","type":"text"},{"key":"access_code","label":"Access code","type":"secret"},` +
		`{"key":"keep_logs","label":"Keep logs","type":"checkbox"}]}`
	if got := toJSON(t, snap); got != wantSnap {
		t.Errorf("snapshot %s, want %s", got, wantSnap)
	}
	run(`{"channel":{"choice":"next"},"replicas":{"choice":"3"},"build":{"preset":"latest_passed"},"access_code":{"secret":" s3 "},"keep_logs":{"checked":true}}`,
		`{"access_code":{"secret":" s3 "},"build":{"preset":"latest_passed"},"channel":{"choice":"next"},"keep_logs":{"checked":true},"replicas":{"choice":"3"}}`,
		`{"access_code":{"secret_given":true},"build":{"preset":"latest_passed"},"channel":{"choice":"next"},"keep_logs":{"checked":true},"replicas":{"choice":"3"}}`)
}
