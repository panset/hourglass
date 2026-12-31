// SPDX-License-Identifier: MIT

package deployform

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// The field types.
const (
	TypeText     = "text"
	TypeChoice   = "choice"
	TypeSecret   = "secret"
	TypeCheckbox = "checkbox"
)

// Limits of a definition and of an answer. Lengths are in characters.
const (
	MaxFields  = 50
	MaxChoices = 50 // of one choice field
	MaxPresets = 50 // of one text field
	MaxLabel   = 80
	MaxHelp    = 300
	MaxAnswer  = 500 // a text or a secret; so also a choice and a default text
)

var keyPattern = regexp.MustCompile(`^[a-z][a-z0-9_]{0,39}$`)

const keyRule = "use lower-case letters, digits and underscores, starting with a letter, up to 40 characters"

// DefinitionError says what is wrong with a form definition. Field is the
// place in the request, such as fields[2].show_when.field; Message names the
// field by its label.
type DefinitionError struct {
	Field   string
	Message string
}

func (e *DefinitionError) Error() string { return e.Message }

// Validate checks a definition an admin wants to save (DEP-2 to DEP-5) and
// returns it as it is to be stored. The error is a *DefinitionError for the
// first problem found.
func (f Form) Validate() (Form, error) {
	if len(f.Fields) > MaxFields {
		return Form{}, &DefinitionError{"fields", fmt.Sprintf("A form has at most %d fields.", MaxFields)}
	}
	out := Form{Fields: append([]Field{}, f.Fields...)} // never nil: an empty form is [] in JSON
	byKey := map[string]int{}
	for i := range out.Fields {
		if err := out.checkField(i, byKey); err != nil {
			return Form{}, err
		}
		byKey[out.Fields[i].Key] = i
	}
	for i := range out.Fields {
		if err := out.checkCondition(i, byKey); err != nil {
			return Form{}, err
		}
	}
	for i := range out.Fields {
		if err := out.checkLoop(i, byKey); err != nil {
			return Form{}, err
		}
	}
	return out, nil
}

// refuse names field i by its label, or by its place while it has no usable one.
func (f Form) refuse(i int, member, format string, args ...any) error {
	name := f.Fields[i].Label
	if labelProblem(name) != "" {
		name = fmt.Sprintf("Field %d", i+1)
	}
	return &DefinitionError{fmt.Sprintf("fields[%d].%s", i, member), name + ": " + fmt.Sprintf(format, args...) + "."}
}

func labelProblem(s string) string {
	switch {
	case strings.TrimSpace(s) == "":
		return "enter a label"
	case utf8.RuneCountInString(s) > MaxLabel:
		return fmt.Sprintf("use a label of %d characters or fewer", MaxLabel)
	}
	return ""
}

func keyProblem(s string) string {
	switch {
	case s == "":
		return "enter a key"
	case !keyPattern.MatchString(s):
		return "the key is not valid: " + keyRule
	}
	return ""
}

// checkField checks everything of field i but its condition. byKey holds the
// fields before it.
func (f Form) checkField(i int, byKey map[string]int) error {
	fd := &f.Fields[i]
	if p := labelProblem(fd.Label); p != "" {
		return f.refuse(i, "label", "%s", p)
	}
	if p := keyProblem(fd.Key); p != "" {
		return f.refuse(i, "key", "%s", p)
	}
	if j, taken := byKey[fd.Key]; taken {
		return f.refuse(i, "key", "%s already uses the key %q", f.Fields[j].Label, fd.Key)
	}
	if utf8.RuneCountInString(fd.Help) > MaxHelp {
		return f.refuse(i, "help", "use a help text of %d characters or fewer", MaxHelp)
	}
	switch fd.Type {
	case TypeText, TypeChoice, TypeSecret, TypeCheckbox:
	default:
		return f.refuse(i, "type", "the type must be text, choice, secret or checkbox")
	}
	if fd.Type == TypeSecret && fd.Required {
		return f.refuse(i, "required", "a secret cannot be required, because a blank one means the service's default")
	}
	if err := f.checkChoices(i); err != nil {
		return err
	}
	if err := f.checkPresets(i); err != nil {
		return err
	}
	return f.checkDefault(i)
}

func (f Form) checkChoices(i int) error {
	fd := f.Fields[i]
	if fd.Type != TypeChoice {
		if len(fd.Choices) > 0 {
			return f.refuse(i, "choices", "only a choice field has choices")
		}
		return nil
	}
	if len(fd.Choices) == 0 {
		return f.refuse(i, "choices", "enter at least one choice")
	}
	if len(fd.Choices) > MaxChoices {
		return f.refuse(i, "choices", "use %d choices or fewer", MaxChoices)
	}
	for n, c := range fd.Choices {
		at := fmt.Sprintf("choices[%d]", n)
		switch {
		case strings.TrimSpace(c) == "":
			return f.refuse(i, at, "a choice cannot be blank")
		case utf8.RuneCountInString(c) > MaxAnswer:
			return f.refuse(i, at, "use choices of %d characters or fewer", MaxAnswer)
		case slices.Contains(fd.Choices[:n], c):
			return f.refuse(i, at, "%q is listed twice", c)
		}
	}
	return nil
}

func (f Form) checkPresets(i int) error {
	fd := f.Fields[i]
	if fd.Type != TypeText && len(fd.Presets) > 0 {
		return f.refuse(i, "presets", "only a text field has presets")
	}
	if len(fd.Presets) > MaxPresets {
		return f.refuse(i, "presets", "use %d presets or fewer", MaxPresets)
	}
	for n, p := range fd.Presets {
		if s := labelProblem(p.Label); s != "" {
			return f.refuse(i, fmt.Sprintf("presets[%d].label", n), "preset %d: %s", n+1, s)
		}
		at := fmt.Sprintf("presets[%d].key", n)
		if s := keyProblem(p.Key); s != "" {
			return f.refuse(i, at, "preset %q: %s", p.Label, s)
		}
		if slices.ContainsFunc(fd.Presets[:n], func(q Preset) bool { return q.Key == p.Key }) {
			return f.refuse(i, at, "another preset uses the key %q", p.Key)
		}
	}
	return nil
}

// checkDefault checks the default and rewrites it in its one stored form.
func (f Form) checkDefault(i int) error {
	fd := &f.Fields[i]
	raw := bytes.TrimSpace(fd.Default)
	if len(raw) == 0 || string(raw) == "null" {
		fd.Default = nil
		return nil
	}
	var v any
	switch fd.Type {
	case TypeSecret:
		return f.refuse(i, "default", "a secret cannot have a default")
	case TypeCheckbox:
		var b bool
		if json.Unmarshal(raw, &b) != nil {
			return f.refuse(i, "default", "the default must be true or false")
		}
		v = b
	case TypeChoice:
		var s string
		if json.Unmarshal(raw, &s) != nil || !slices.Contains(fd.Choices, s) {
			return f.refuse(i, "default", "the default must be one of the choices")
		}
		v = s
	case TypeText:
		if raw[0] == '{' {
			var p struct {
				Preset string `json:"preset"`
			}
			if decode("default", string(raw), &p) != nil || !hasPreset(*fd, p.Preset) {
				return f.refuse(i, "default", "the default must be one of the field's presets")
			}
			v = p
			break
		}
		var s string
		if json.Unmarshal(raw, &s) != nil {
			return f.refuse(i, "default", "the default must be a text or a preset")
		}
		if utf8.RuneCountInString(s) > MaxAnswer {
			return f.refuse(i, "default", "use a default of %d characters or fewer", MaxAnswer)
		}
		v = s
	}
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	fd.Default = b
	return nil
}

func hasPreset(fd Field, key string) bool {
	return slices.ContainsFunc(fd.Presets, func(p Preset) bool { return p.Key == key })
}

func (f Form) checkCondition(i int, byKey map[string]int) error {
	c := f.Fields[i].ShowWhen
	if c == nil {
		return nil
	}
	const at = "show_when.field"
	if c.Field == "" {
		return f.refuse(i, at, "choose the field that decides when this one shows")
	}
	if c.Field == f.Fields[i].Key {
		return f.refuse(i, at, "a field cannot depend on itself")
	}
	j, ok := byKey[c.Field]
	if !ok {
		return f.refuse(i, at, "it depends on the field %q, which the form does not have", c.Field)
	}
	on := f.Fields[j]
	var values []string
	switch on.Type {
	case TypeChoice:
		values = on.Choices
	case TypeCheckbox:
		values = []string{"true", "false"}
	default:
		return f.refuse(i, at, "it can depend only on a choice or a checkbox, and %s is neither", on.Label)
	}
	if len(c.AnyOf) == 0 {
		return f.refuse(i, "show_when.any_of", "choose at least one value of %s", on.Label)
	}
	for n, v := range c.AnyOf {
		if !slices.Contains(values, v) {
			return f.refuse(i, fmt.Sprintf("show_when.any_of[%d]", n), "%q is not a value of %s", v, on.Label)
		}
	}
	return nil
}

// checkLoop follows the conditions from field i. Each field has at most one,
// so a loop through i comes back to i within as many steps as there are fields.
func (f Form) checkLoop(i int, byKey map[string]int) error {
	path := []string{f.Fields[i].Label}
	for j, n := i, 0; f.Fields[j].ShowWhen != nil && n < len(f.Fields); n++ {
		j = byKey[f.Fields[j].ShowWhen.Field]
		path = append(path, f.Fields[j].Label)
		if j == i {
			return f.refuse(i, "show_when.field", "the conditions form a loop (%s)", strings.Join(path, ", "))
		}
	}
	return nil
}
