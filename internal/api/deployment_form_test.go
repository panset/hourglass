// SPDX-License-Identifier: MIT

package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/panset/hourglass/internal/api/apierr"
	"github.com/panset/hourglass/internal/store"
)

// The admin's deployment form over HTTP (docs/design/deployment-requests.md,
// B1 and G). The rules themselves are tested in internal/deployform.

const (
	adminFormPath   = "/api/v1/admin/automation/form"
	auditFormAction = "automation.form_replace"
)

// neutralFields is the design's sample form: every type, a preset, a condition.
const neutralFields = `[
	{"key":"channel","label":"Channel","type":"choice","required":true,"choices":["stable","next"],"default":"stable","help":"Which line to install."},
	{"key":"replicas","label":"Replicas","type":"choice","required":true,"choices":["1","3"],"show_when":{"field":"channel","any_of":["next"]}},
	{"key":"build","label":"Build","type":"text","required":true,"presets":[{"key":"latest_passed","label":"Latest that passed checks"}],"default":{"preset":"latest_passed"}},
	{"key":"access_code","label":"Access code","type":"secret","required":false},
	{"key":"keep_logs","label":"Keep logs","type":"checkbox","required":false,"default":false}]`

func formBody(revision int64, fields string) string {
	return fmt.Sprintf(`{"revision":%d,"fields":%s}`, revision, fields)
}

// wantForm asserts what the admin reads.
func (e *adEnv) wantForm(revision int64, fields string) {
	e.t.Helper()
	got := uWantOK(e.t, e.get(adminFormPath), 200)
	if want := jsonObj(e.t, formBody(revision, fields)); !reflect.DeepEqual(got, want) {
		e.t.Errorf("the form reads %v, want %v", got, want)
	}
}

func TestDEP2_FormIsSavedWholeInTheAdminsOrder(t *testing.T) {
	e := newAdEnv(t)
	e.wantForm(0, `[]`)
	put := uWantOK(t, e.send("PUT", adminFormPath, formBody(0, neutralFields)), 200)
	if want := jsonObj(t, formBody(1, neutralFields)); !reflect.DeepEqual(put, want) {
		t.Errorf("the save answered %v, want %v", put, want)
	}
	e.wantForm(1, neutralFields)
	const reordered = `[{"key":"keep_logs","label":"Keep logs","type":"checkbox","required":true},{"key":"build","label":"Build","type":"text","required":false}]`
	uWantOK(t, e.send("PUT", adminFormPath, formBody(1, reordered)), 200)
	e.wantForm(2, reordered)
	// A form with no fields is a saved form.
	uWantOK(t, e.send("PUT", adminFormPath, formBody(2, `[]`)), 200)
	e.wantForm(3, `[]`)
}

func TestDEP2_FormSaveNamesTheInvalidField(t *testing.T) {
	e := newAdEnv(t)
	uWantOK(t, e.send("PUT", adminFormPath, formBody(0, neutralFields)), 200)
	const channel = `{"key":"channel","label":"Channel","type":"choice","choices":["stable","next"]}`
	for _, c := range []struct{ name, fields, field, label string }{
		{"duplicate key", `[` + channel + `,{"key":"channel","label":"Build","type":"text"}]`, "fields[1].key", "Build"},
		{"choice with no values", `[{"key":"replicas","label":"Replicas","type":"choice","choices":[]}]`, "fields[0].choices", "Replicas"},
		{"condition on a missing field", `[` + channel + `,{"key":"build","label":"Build","type":"text","show_when":{"field":"replicas","any_of":["3"]}}]`,
			"fields[1].show_when.field", "Build"},
		{"condition on itself", `[{"key":"channel","label":"Channel","type":"choice","choices":["stable"],"show_when":{"field":"channel","any_of":["stable"]}}]`,
			"fields[0].show_when.field", "Channel"},
		{"conditions in a loop", `[{"key":"channel","label":"Channel","type":"choice","choices":["next"],"show_when":{"field":"replicas","any_of":["3"]}},
			{"key":"replicas","label":"Replicas","type":"choice","choices":["3"],"show_when":{"field":"channel","any_of":["next"]}}]`,
			"fields[0].show_when.field", "Channel"},
		{"condition on a secret", `[{"key":"access_code","label":"Access code","type":"secret"},{"key":"build","label":"Build","type":"text","show_when":{"field":"access_code","any_of":["x"]}}]`,
			"fields[1].show_when.field", "Build"},
		{"secret with a default", `[{"key":"access_code","label":"Access code","type":"secret","default":"x"}]`, "fields[0].default", "Access code"},
	} {
		t.Run(c.name, func(t *testing.T) {
			field, msg := adErr(t, e.send("PUT", adminFormPath, formBody(1, c.fields)), 400, apierr.Validation)
			if field != c.field || !strings.HasPrefix(msg, c.label+": ") {
				t.Errorf("field %q, message %q; want field %q and a message that names %q", field, msg, c.field, c.label)
			}
		})
	}
	if _, msg := adErr(t, e.send("PUT", adminFormPath, `{"revision":1}`), 400, apierr.Validation); msg != "fields is required" {
		t.Errorf("a save without fields: %q", msg)
	}
	e.wantForm(1, neutralFields)
	if n := len(e.audits(auditFormAction)); n != 1 {
		t.Errorf("%d audit entries, want the one of the valid save", n)
	}
}

func TestDEP5_RequiredSecretIsRefusedAndNamed(t *testing.T) {
	e := newAdEnv(t)
	field, msg := adErr(t, e.send("PUT", adminFormPath, formBody(0, `[{"key":"build","label":"Build","type":"text"},
		{"key":"access_code","label":"Access code","type":"secret","required":true}]`)), 400, apierr.Validation)
	if field != "fields[1].required" || !strings.Contains(msg, "Access code") {
		t.Errorf("field %q, message %q", field, msg)
	}
	e.wantForm(0, `[]`)
}

func TestDEP2_FormChangeIsAuditedWithBeforeAndAfter(t *testing.T) {
	e := newAdEnv(t)
	other := e.user("ana", store.StatusActive, store.RoleAdmin)
	const second = `[{"key":"build","label":"Build","type":"text","required":false}]`
	uWantOK(t, e.send("PUT", adminFormPath, formBody(0, neutralFields)), 200)
	uWantOK(t, e.do("PUT", adminFormPath, &other, true, formBody(1, second)), 200)
	rows := e.audits(auditFormAction)
	if len(rows) != 2 {
		t.Fatalf("%d audit entries, want 2", len(rows))
	}
	fields := func(s string) ujobj { return jsonObj(t, `{"fields":`+s+`}`) }
	first, last := rows[1], rows[0]
	if first.BeforeJSON != "" || !reflect.DeepEqual(jsonObj(t, first.AfterJSON), fields(neutralFields)) {
		t.Errorf("first save: before %q, after %s", first.BeforeJSON, first.AfterJSON)
	}
	if !reflect.DeepEqual(jsonObj(t, last.BeforeJSON), fields(neutralFields)) || !reflect.DeepEqual(jsonObj(t, last.AfterJSON), fields(second)) {
		t.Errorf("second save: before %s, after %s", last.BeforeJSON, last.AfterJSON)
	}
	if last.ActorID == nil || *last.ActorID != other.user.ID || last.Target != "automation:form" {
		t.Errorf("second save: actor %v, target %q", last.ActorID, last.Target)
	}
}

func TestDEP2_FormSavedMeanwhileIsNotOverwritten(t *testing.T) {
	e := newAdEnv(t)
	other := e.user("ana", store.StatusActive, store.RoleAdmin)
	const a = `[{"key":"build","label":"Build","type":"text","required":false}]`
	const b = `[{"key":"keep_logs","label":"Keep logs","type":"checkbox","required":false}]`
	refused := func(rec *httptest.ResponseRecorder) {
		t.Helper()
		if _, msg := adErr(t, rec, 409, apierr.FormChanged); msg != "The saved form has changed since you opened it." {
			t.Errorf("message %q", msg)
		}
	}
	// Two admins write the first form.
	uWantOK(t, e.send("PUT", adminFormPath, formBody(0, a)), 200)
	refused(e.do("PUT", adminFormPath, &other, true, formBody(0, b)))
	e.wantForm(1, a)
	// Two saves from one revision, and one from a revision that never was.
	uWantOK(t, e.do("PUT", adminFormPath, &other, true, formBody(1, b)), 200)
	refused(e.send("PUT", adminFormPath, formBody(1, a)))
	refused(e.send("PUT", adminFormPath, formBody(9, a)))
	e.wantForm(2, b)
	// A save that does not say what it was made from.
	for _, body := range []string{`{"fields":[]}`, `{"revision":null,"fields":[]}`} {
		if field, _ := adErr(t, e.send("PUT", adminFormPath, body), 400, apierr.Validation); field != "revision" {
			t.Errorf("%s: field %q, want revision", body, field)
		}
	}
	e.wantForm(2, b)
	if n := len(e.audits(auditFormAction)); n != 2 {
		t.Errorf("%d audit entries, want 2: a refused save leaves none", n)
	}
	// At the same moment: exactly one of the saves made from a revision passes.
	for rev := int64(2); rev < 12; rev++ {
		const savers = 4
		codes := make([]int, savers)
		var wg sync.WaitGroup
		for i := range savers {
			wg.Add(1)
			go func() {
				defer wg.Done()
				codes[i] = e.send("PUT", adminFormPath, formBody(rev, a)).Code
			}()
		}
		wg.Wait()
		count := map[int]int{}
		for _, c := range codes {
			count[c]++
		}
		if count[200] != 1 || count[409] != savers-1 {
			t.Fatalf("saves at once from revision %d answered %v, want one 200 and the rest 409", rev, codes)
		}
	}
}

// DEP-2: a user without the admin role neither reads the definition nor
// changes it.
func TestDEP2_OnlyAnAdminReadsOrSavesTheForm(t *testing.T) {
	f := newPermFix(t)
	doc, err := json.Marshal(jsonObj(t, `{"fields":`+neutralFields+`}`))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.st.SaveDeploymentForm(uBg, 1, string(doc), nil, f.clk.Now()); err != nil {
		t.Fatal(err)
	}
	for _, a := range f.actors {
		for _, op := range []string{"getAutomationForm", "replaceAutomationForm"} {
			t.Run(a.name+"/"+op, func(t *testing.T) {
				before, err := f.st.GetDeploymentForm(uBg)
				if err != nil {
					t.Fatal(err)
				}
				rec := f.send(a, f.probe(op, a, modeDefault))
				if a.isAdmin() && !a.mustChange {
					if rec.Code != http.StatusOK {
						t.Fatalf("admin refused: %d %s", rec.Code, rec.Body)
					}
					return
				}
				want := http.StatusForbidden
				if !a.signedIn() {
					want = http.StatusUnauthorized
				}
				if rec.Code != want || strings.Contains(rec.Body.String(), "channel") {
					t.Errorf("%d %s, want %d and nothing of the form", rec.Code, rec.Body, want)
				}
				if after, err := f.st.GetDeploymentForm(uBg); err != nil || after.Revision != before.Revision {
					t.Errorf("a refused call changed the form (%v)", err)
				}
			})
		}
	}
}
