// SPDX-License-Identifier: MIT

package deployform

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Answer is a submitted answer: exactly one member is set, and it says what
// kind of thing the answer is, so a preset is never mistaken for typed text
// (DEP-3). It can hold a secret: never store or log it, use Form.Keep.
type Answer struct {
	Choice  *string `json:"choice,omitempty"`
	Text    *string `json:"text,omitempty"`
	Preset  *string `json:"preset,omitempty"`
	Secret  *string `json:"secret,omitempty"`
	Checked *bool   `json:"checked,omitempty"`
}

// single reports whether exactly one member is set.
func (a Answer) single() bool {
	n := 0
	for _, set := range []bool{a.Choice != nil, a.Text != nil, a.Preset != nil, a.Secret != nil, a.Checked != nil} {
		if set {
			n++
		}
	}
	return n == 1
}

// Shown says for each field key whether the field is shown with these
// answers (DEP-4): it has no condition, or its controlling field is shown and
// answered with one of the condition's values. A checkbox without an answer is
// not ticked. The form must have passed Validate.
func (f Form) Shown(answers map[string]Answer) map[string]bool {
	byKey := make(map[string]Field, len(f.Fields))
	for _, fd := range f.Fields {
		byKey[fd.Key] = fd
	}
	shown := make(map[string]bool, len(f.Fields))
	var visit func(key string) bool
	visit = func(key string) bool {
		if s, done := shown[key]; done {
			return s
		}
		shown[key] = false // ends a loop, which Validate refuses
		c := byKey[key].ShowWhen
		if c == nil {
			shown[key] = true
		} else if visit(c.Field) {
			v, ok := controlValue(byKey[c.Field], answers)
			shown[key] = ok && slices.Contains(c.AnyOf, v)
		}
		return shown[key]
	}
	for _, fd := range f.Fields {
		visit(fd.Key)
	}
	return shown
}

// controlValue is a field's answer as a condition compares it.
func controlValue(fd Field, answers map[string]Answer) (string, bool) {
	a, given := answers[fd.Key]
	switch {
	case !given:
		return "false", fd.Type == TypeCheckbox
	case !a.single():
		return "", false
	case fd.Type == TypeChoice && a.Choice != nil:
		return *a.Choice, true
	case fd.Type == TypeCheckbox && a.Checked != nil:
		return strconv.FormatBool(*a.Checked), true
	}
	return "", false
}

// CheckAnswers applies the server's rules to submitted answers (DEP-4, DEP-5).
// It returns the answers to send: text trimmed, blank text and blank secrets
// left out. When any answer is refused it returns instead a message per field
// key. No message repeats a submitted value.
func (f Form) CheckAnswers(answers map[string]Answer) (clean map[string]Answer, problems map[string]string) {
	clean, problems = map[string]Answer{}, map[string]string{}
	known := map[string]bool{}
	shown := f.Shown(answers)
	for _, fd := range f.Fields {
		known[fd.Key] = true
		a, given := answers[fd.Key]
		if !shown[fd.Key] {
			if given {
				problems[fd.Key] = "This field is not shown, so it cannot have an answer."
			}
			continue
		}
		if given {
			var problem string
			if a, given, problem = fd.checkAnswer(a); problem != "" {
				problems[fd.Key] = problem
				continue
			}
		}
		switch {
		case fd.Required && fd.Type == TypeCheckbox && (!given || !*a.Checked):
			problems[fd.Key] = "This box must be ticked."
		case fd.Required && !given:
			problems[fd.Key] = "This field is required."
		case given:
			clean[fd.Key] = a
		}
	}
	for key := range answers {
		if !known[key] {
			problems[key] = "The form has no such field."
		}
	}
	if len(problems) > 0 {
		return nil, problems
	}
	return clean, nil
}

// checkAnswer checks one answer against its field. given is false when the
// answer is blank and so counts as none.
func (fd Field) checkAnswer(a Answer) (out Answer, given bool, problem string) {
	const wrongKind = "The answer is not of this field's type."
	if !a.single() {
		return a, false, wrongKind
	}
	tooLong := fmt.Sprintf("Use %d characters or fewer.", MaxAnswer)
	switch {
	case fd.Type == TypeChoice && a.Choice != nil:
		if !slices.Contains(fd.Choices, *a.Choice) {
			return a, false, "Choose one of the listed values."
		}
	case fd.Type == TypeText && a.Preset != nil:
		if !hasPreset(fd, *a.Preset) {
			return a, false, "Choose one of the listed values."
		}
	case fd.Type == TypeText && a.Text != nil:
		s := strings.TrimSpace(*a.Text)
		if utf8.RuneCountInString(s) > MaxAnswer {
			return a, false, tooLong
		}
		return Answer{Text: &s}, s != "", ""
	case fd.Type == TypeSecret && a.Secret != nil:
		if strings.TrimSpace(*a.Secret) == "" {
			return a, false, ""
		}
		if utf8.RuneCountInString(*a.Secret) > MaxAnswer {
			return a, false, tooLong
		}
	case fd.Type == TypeCheckbox && a.Checked != nil:
	default:
		return a, false, wrongKind
	}
	return a, true, ""
}

// Keep returns what a request stores of the form and of the answers
// CheckAnswers returned: the fields that were shown, and the answers with
// every shown secret replaced by whether one was given (DEP-2, DEP-5).
func (f Form) Keep(clean map[string]Answer) (Snapshot, map[string]StoredAnswer) {
	snap := Snapshot{Fields: []SnapshotField{}}
	kept := map[string]StoredAnswer{}
	shown := f.Shown(clean)
	for _, fd := range f.Fields {
		if !shown[fd.Key] {
			continue
		}
		snap.Fields = append(snap.Fields, SnapshotField{Key: fd.Key, Label: fd.Label, Type: fd.Type, Presets: fd.Presets})
		a, given := clean[fd.Key]
		if fd.Type == TypeSecret {
			kept[fd.Key] = StoredAnswer{SecretGiven: &given}
		} else if given {
			kept[fd.Key] = StoredAnswer{Choice: a.Choice, Text: a.Text, Preset: a.Preset, Checked: a.Checked}
		}
	}
	return snap, kept
}
