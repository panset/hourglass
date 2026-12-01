// SPDX-License-Identifier: MIT

package app

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/panset/hourglass/internal/app/runhook"
	"github.com/panset/hourglass/pkg/hourglasstest"
)

const brandLogoSVG = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 8 8"><circle cx="4" cy="4" r="4"/></svg>`

// BRAND-1: a server with no branding block answers as Hourglass with its
// built-in icons, and says nothing about branding in the log.
func TestBRAND1_ServerWithoutBrandingIsHourglass(t *testing.T) {
	cfg, db := writeConfig(t, "")
	r := start(t, cfg, db)
	if code, body := get(t, r.base+"/api/v1/branding"); code != 200 || !strings.Contains(body, `"name":"Hourglass"`) || !strings.Contains(body, `"logo_url":null`) || !strings.Contains(body, `"login_image_url":null`) {
		t.Errorf("GET /api/v1/branding = %d %s", code, body)
	}
	for _, p := range []string{"/api/v1/branding/favicon", "/api/v1/branding/favicon-scalable", "/api/v1/branding/apple-touch-icon", "/api/v1/branding/logo", "/api/v1/branding/login-image"} {
		if code, body := get(t, r.base+p); code != 200 || body == "" {
			t.Errorf("GET %s = %d, %d bytes", p, code, len(body))
		}
	}
	if strings.Contains(r.out.String(), "custom branding") {
		t.Error("the log reports custom branding for a default server")
	}
}

// BRAND-2, BRAND-3: the branding block of the config file reaches the API: the
// name, the logo's address and the file itself, and the log says what was
// replaced.
func TestBRAND2_ConfiguredBrandingIsServed(t *testing.T) {
	logo := filepath.Join(t.TempDir(), "logo.svg")
	if err := os.WriteFile(logo, []byte(brandLogoSVG), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, db := writeConfig(t, fmt.Sprintf("branding: {name: Northwind, logo: %q}\n", logo))
	r := start(t, cfg, db)
	if code, body := get(t, r.base+"/api/v1/branding"); code != 200 || !strings.Contains(body, `"name":"Northwind"`) || !strings.Contains(body, `"logo_url":"/api/v1/branding/logo"`) {
		t.Errorf("GET /api/v1/branding = %d %s", code, body)
	}
	resp, err := http.Get(r.base + "/api/v1/branding/logo")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 || resp.Header.Get("Content-Type") != "image/svg+xml" || string(body) != brandLogoSVG {
		t.Errorf("GET /api/v1/branding/logo = %d %s %q", resp.StatusCode, resp.Header.Get("Content-Type"), body)
	}
	line := r.out.logLine(t, "custom branding")
	if line["name"] != "Northwind" || line["custom_logo"] != true || line["custom_favicon"] != false || line["custom_apple_touch_icon"] != false || line["custom_login_image"] != false {
		t.Errorf("log line: %v", line)
	}
}

// BRAND-2: a branding file that is missing or is not the image it claims to
// be stops the start before the database exists; a rebrand is never half applied.
func TestBRAND2_BadBrandingFileStopsTheStartBeforeTheDatabaseIsCreated(t *testing.T) {
	registerFakes()
	notAnImage := filepath.Join(t.TempDir(), "favicon.png")
	if err := os.WriteFile(notAnImage, []byte("not an image"), 0o600); err != nil {
		t.Fatal(err)
	}
	for name, tc := range map[string]struct{ extra, want string }{
		"missing logo":            {fmt.Sprintf("branding: {logo: %q}\n", filepath.Join(t.TempDir(), "none.svg")), "branding.logo"},
		"favicon is not an image": {fmt.Sprintf("branding: {name: Northwind, favicon: %q}\n", notAnImage), "branding.favicon"},
	} {
		cfg, db := writeConfig(t, tc.extra)
		err := Run(context.Background(), runhook.Options{
			ConfigPath: cfg, DefaultPressureSource: testPressure, DefaultMeteringPolicy: testPolicy,
			Stdout: io.Discard, Stderr: io.Discard,
		})
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Fatalf("%s: Run = %v, want an error naming %s", name, err, tc.want)
		}
		if _, serr := os.Stat(db); !os.IsNotExist(serr) {
			t.Errorf("%s: the database was created: %v", name, serr)
		}
	}
}

// brandPNGHeader is enough of a PNG for the loader's content check.
const brandPNGHeader = "\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x00\x00\x01\x00\x00\x00\x01\x08\x06\x00\x00\x00\x1f\x15\xc4\x89"

// brandingSeen is what a browser gets from the branding routes: the JSON and,
// per image route, the media type, the validator and the bytes.
func brandingSeen(t *testing.T, base string) map[string]string {
	t.Helper()
	seen := map[string]string{}
	for _, p := range []string{"/api/v1/branding", "/api/v1/branding/logo", "/api/v1/branding/favicon",
		"/api/v1/branding/favicon-scalable", "/api/v1/branding/apple-touch-icon", "/api/v1/branding/login-image"} {
		resp, err := http.Get(base + p)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != 200 {
			t.Fatalf("GET %s = %d %s", p, resp.StatusCode, body)
		}
		seen[p] = resp.Header.Get("Content-Type") + " " + resp.Header.Get("ETag") + " " + string(body)
	}
	return seen
}

// BRAND-2: the branding is configuration and files, never data. A database
// written by release v1.1.0, which knew nothing of branding, is upgraded by a
// start with a branding block and serves the operator's name and images; a
// restart on the same files serves exactly the same, validators included, so
// a browser's kept copies stay good; and the upgrade leaves no trace of the
// branding in the database, so nothing there can go stale or be lost.
func TestBRAND2_BrandingSurvivesAnUpgradeAndARestart(t *testing.T) {
	cfg, db, _, before := copyV110Database(t)
	dir := t.TempDir()
	file := func(name, data string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	logo, icon, touch := file("logo.svg", brandLogoSVG), file("favicon.png", brandPNGHeader), file("touch.png", brandPNGHeader+"\x00")
	hero := file("hero.png", brandPNGHeader+"\x00\x00")
	f, err := os.OpenFile(cfg, os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	fmt.Fprintf(f, "branding: {name: Northwind, logo: %q, favicon: %q, apple_touch_icon: %q, login_image: %q}\n", logo, icon, touch, hero)
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	clock := hourglasstest.NewFakeClock(time.Date(2026, 11, 4, 12, 0, 0, 0, time.UTC))

	// The upgrade: the new code's first start on the old release's database.
	r := startWithClock(t, cfg, db, clock)
	waitForFirstPoll(t, db, len(before.rows["collector_runs"]))
	first := brandingSeen(t, r.base)
	if got := first["/api/v1/branding"]; !strings.Contains(got, `"name":"Northwind"`) || !strings.Contains(got, `"logo_url":"/api/v1/branding/logo"`) ||
		!strings.Contains(got, `"login_image_url":"/api/v1/branding/login-image"`) {
		t.Errorf("after the upgrade, GET /api/v1/branding = %s", got)
	}
	for p, want := range map[string]string{
		"/api/v1/branding/logo":             "image/svg+xml",
		"/api/v1/branding/favicon":          "image/png",
		"/api/v1/branding/favicon-scalable": "image/png",
		"/api/v1/branding/apple-touch-icon": "image/png",
		"/api/v1/branding/login-image":      "image/png",
	} {
		if !strings.HasPrefix(first[p], want+" \"") {
			t.Errorf("after the upgrade, %s = %.40q, want a %s with a validator", p, first[p], want)
		}
	}
	if !strings.HasSuffix(first["/api/v1/branding/logo"], brandLogoSVG) || !strings.HasSuffix(first["/api/v1/branding/favicon"], brandPNGHeader) {
		t.Error("after the upgrade, the images served are not the operator's files")
	}
	if err := r.stop(); err != nil {
		t.Fatal(err)
	}

	// The restart: the same configuration, files and database.
	r = startWithClock(t, cfg, db, clock)
	second := brandingSeen(t, r.base)
	if !reflect.DeepEqual(first, second) {
		t.Errorf("the branding changed across a restart:\n before: %.200q\n after:  %.200q", first, second)
	}
	if err := r.stop(); err != nil {
		t.Fatal(err)
	}

	// Nothing of the branding is in the database: no table for it, and the
	// name appears in no row.
	after := dumpTables(t, db, nil)
	for tb, rows := range after.rows {
		if strings.Contains(strings.ToLower(tb), "brand") {
			t.Errorf("the database has a table %q", tb)
		}
		for _, row := range rows {
			if strings.Contains(row, "Northwind") || strings.Contains(row, dir) {
				t.Errorf("table %s holds branding: %.120s", tb, row)
			}
		}
	}
}
