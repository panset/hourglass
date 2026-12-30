// SPDX-License-Identifier: MIT

package deployments

import (
	"bytes"
	"encoding/json"
	"html"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/panset/hourglass/pkg/hourglass"
)

const redacted = "[redacted]"

// redactor takes the secrets of one submission out of what the service wrote
// (DEP-5, design F).
type redactor struct{ needles []string }

// newRedactor collects every secret of the answers: as sent, without the space
// around it, and in the escaped forms a service that quotes its input may use.
func newRedactor(answers map[string]hourglass.FieldAnswer) redactor {
	var r redactor
	for _, a := range answers {
		if a.Secret == nil {
			continue
		}
		for _, s := range []string{*a.Secret, strings.TrimSpace(*a.Secret)} {
			h := html.EscapeString(s)
			r.needles = append(r.needles, s, jsonEscape(s, true), jsonEscape(s, false), unquoted(strconv.Quote(s)),
				unquoted(strconv.QuoteToASCII(s)), h, strings.ReplaceAll(strings.ReplaceAll(h, "&#34;", "&quot;"), "&#39;", "&#x27;"),
				url.QueryEscape(s), url.PathEscape(s))
		}
	}
	slices.Sort(r.needles)
	r.needles = slices.DeleteFunc(slices.Compact(r.needles), func(s string) bool { return s == "" })
	return r
}

// redact replaces every secret in s. All of them are found in the text as it
// came before any is replaced, so two that overlap leave no part of either.
func (r redactor) redact(s string) string {
	hidden := make([]bool, len(s))
	for _, n := range r.needles {
		for from := 0; ; {
			i := strings.Index(s[from:], n)
			if i < 0 {
				break
			}
			i += from
			for j := i; j < i+len(n); j++ {
				hidden[j] = true
			}
			from = i + 1
		}
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		switch {
		case !hidden[i]:
			b.WriteByte(s[i])
		case i == 0 || !hidden[i-1]:
			b.WriteString(redacted)
		}
	}
	return b.String()
}

// text redacts s first, and only then trims and cuts it: a secret that the cut
// would split is gone before the cut.
func (r redactor) text(s string, limit int) string {
	return cut(strings.TrimSpace(r.redact(s)), limit)
}

// cut keeps the first n characters of s.
func cut(s string, n int) string {
	for i := range s {
		if n == 0 {
			return s[:i]
		}
		n--
	}
	return s
}

func unquoted(s string) string { return s[1 : len(s)-1] }

func jsonEscape(s string, escapeHTML bool) string {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(escapeHTML)
	if err := enc.Encode(s); err != nil {
		return s // a string always encodes
	}
	return unquoted(strings.TrimSuffix(b.String(), "\n"))
}
