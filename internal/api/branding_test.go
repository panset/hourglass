// SPDX-License-Identifier: MIT

package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/panset/hourglass/internal/auth"
	"github.com/panset/hourglass/internal/branding"
	"github.com/panset/hourglass/internal/store"
)

// Files of a rebranded deployment. The PNG is a header only, which is enough
// for the loader's content check.
var (
	brandPNG = []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x00\x00\x01\x00\x00\x00\x01\x08\x06\x00\x00\x00\x1f\x15\xc4\x89")
	brandSVG = []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 8 8"><circle cx="4" cy="4" r="4"/></svg>`)
)

// customBranding loads a rebrand through the real loader: a name, an SVG
// logo, a PNG tab icon and a PNG home-screen icon.
func customBranding(t *testing.T) *branding.Set {
	t.Helper()
	dir := t.TempDir()
	file := func(name string, data []byte) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, data, 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	s, err := branding.Load(branding.Options{
		Name:           "Northwind",
		Logo:           file("logo.svg", brandSVG),
		Favicon:        file("favicon.png", brandPNG),
		AppleTouchIcon: file("touch.png", append(append([]byte{}, brandPNG...), 0)),
	})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func brandGet(b *backend, path string, hdr ...string) *httptest.ResponseRecorder {
	req := httptest.NewRequest("GET", path, nil)
	for i := 0; i+1 < len(hdr); i += 2 {
		req.Header.Set(hdr[i], hdr[i+1])
	}
	rec := httptest.NewRecorder()
	b.h.ServeHTTP(rec, req)
	return rec
}

func brandJSON(t *testing.T, b *backend) (name string, logoURL any) {
	t.Helper()
	rec := brandGet(b, "/api/v1/branding")
	var v map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil || rec.Code != 200 || len(v) != 2 {
		t.Fatalf("GET /api/v1/branding = %d %s (%v)", rec.Code, rec.Body, err)
	}
	if cc := rec.Header().Get("Cache-Control"); cc != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store like every JSON answer", cc)
	}
	name, _ = v["name"].(string)
	return name, v["logo_url"]
}

// BRAND-1: with no branding block the name is Hourglass, there is no custom
// logo, and the images are the built-in set.
func TestBRAND1_DefaultBrandingIsHourglass(t *testing.T) {
	b := newBackend(t, backendOpts{})
	if name, logo := brandJSON(t, b); name != "Hourglass" || logo != nil {
		t.Errorf("branding = %q, logo_url %v; want Hourglass and null", name, logo)
	}
	def := branding.Default()
	for path, want := range map[string]branding.Asset{
		"/api/v1/branding/logo":             def.Logo,
		"/api/v1/branding/favicon":          def.Favicon,
		"/api/v1/branding/favicon-scalable": def.FaviconScalable,
		"/api/v1/branding/apple-touch-icon": def.AppleTouchIcon,
	} {
		rec := brandGet(b, path)
		if rec.Code != 200 || rec.Header().Get("Content-Type") != want.ContentType || !bytes.Equal(rec.Body.Bytes(), want.Data) {
			t.Errorf("%s = %d %s, %d bytes; want the built-in %s", path, rec.Code, rec.Header().Get("Content-Type"), rec.Body.Len(), want.ContentType)
		}
	}
}

// BRAND-3, BRAND-4: a rebranded server answers with the operator's name, says
// where the logo is, and serves the operator's files. The tab icon fills both
// icon routes.
func TestBRAND3_CustomBrandingIsServed(t *testing.T) {
	b := newBackend(t, backendOpts{branding: customBranding(t)})
	if name, logo := brandJSON(t, b); name != "Northwind" || logo != "/api/v1/branding/logo" {
		t.Errorf("branding = %q, logo_url %v; want Northwind and /api/v1/branding/logo", name, logo)
	}
	touch := append(append([]byte{}, brandPNG...), 0)
	for path, want := range map[string]struct {
		ct   string
		data []byte
	}{
		"/api/v1/branding/logo":             {"image/svg+xml", brandSVG},
		"/api/v1/branding/favicon":          {"image/png", brandPNG},
		"/api/v1/branding/favicon-scalable": {"image/png", brandPNG},
		"/api/v1/branding/apple-touch-icon": {"image/png", touch},
	} {
		rec := brandGet(b, path)
		if rec.Code != 200 || rec.Header().Get("Content-Type") != want.ct || !bytes.Equal(rec.Body.Bytes(), want.data) {
			t.Errorf("%s = %d %s, %d bytes; want the operator's %s", path, rec.Code, rec.Header().Get("Content-Type"), rec.Body.Len(), want.ct)
		}
	}
}

// BRAND-4: an image may be kept by the browser and revalidated (the one
// exception to no-store under /api/), cannot run script when opened as a page,
// and HEAD works.
func TestBRAND4_ImagesRevalidateAndAreInert(t *testing.T) {
	b := newBackend(t, backendOpts{branding: customBranding(t)})
	for _, path := range []string{"/api/v1/branding/logo", "/api/v1/branding/favicon", "/api/v1/branding/favicon-scalable", "/api/v1/branding/apple-touch-icon"} {
		rec := brandGet(b, path)
		h := rec.Header()
		etag := h.Get("ETag")
		if h.Get("Cache-Control") != "no-cache" || etag == "" {
			t.Errorf("%s: Cache-Control %q, ETag %q; want no-cache and a validator", path, h.Get("Cache-Control"), etag)
		}
		if h.Get("X-Content-Type-Options") != "nosniff" || h.Get("Content-Security-Policy") != brandAssetCSP {
			t.Errorf("%s: nosniff %q, CSP %q", path, h.Get("X-Content-Type-Options"), h.Get("Content-Security-Policy"))
		}
		if again := brandGet(b, path, "If-None-Match", etag); again.Code != http.StatusNotModified || again.Body.Len() != 0 {
			t.Errorf("%s with its ETag = %d and %d bytes, want 304 and none", path, again.Code, again.Body.Len())
		}
		if stale := brandGet(b, path, "If-None-Match", `"0000"`); stale.Code != 200 {
			t.Errorf("%s with another ETag = %d, want 200", path, stale.Code)
		}
		head := httptest.NewRecorder()
		b.h.ServeHTTP(head, httptest.NewRequest("HEAD", path, nil))
		if head.Code != 200 || head.Body.Len() != 0 || head.Header().Get("ETag") != etag {
			t.Errorf("HEAD %s = %d, %d bytes, ETag %q", path, head.Code, head.Body.Len(), head.Header().Get("ETag"))
		}
	}
	// The logo and the tab icon are different files, so their validators differ.
	if a, c := brandGet(b, "/api/v1/branding/logo").Header().Get("ETag"), brandGet(b, "/api/v1/branding/favicon").Header().Get("ETag"); a == c {
		t.Errorf("two different images share the ETag %s", a)
	}
}

// BRAND-5: the branding routes answer everyone the same way, signed in or
// not: the sign-in and not-authorized pages show the name and logo.
func TestBRAND5_BrandingIsPublicAndTheSameForEveryone(t *testing.T) {
	b := newBackend(t, backendOpts{branding: customBranding(t)})
	pending := b.newUser("brand-pending", store.StatusPending)
	dev := b.newUser("brand-dev", store.StatusActive, store.RoleDeveloper)
	for _, path := range []string{"/api/v1/branding", "/api/v1/branding/logo", "/api/v1/branding/favicon", "/api/v1/branding/favicon-scalable", "/api/v1/branding/apple-touch-icon"} {
		anon := brandGet(b, path)
		if anon.Code != 200 {
			t.Errorf("%s without a session = %d %s", path, anon.Code, anon.Body)
		}
		for who, s := range map[string]sess{"a pending user": pending, "a developer": dev} {
			rec := brandGet(b, path, "Cookie", auth.SessionCookie+"="+s.cookie)
			if rec.Code != 200 || !bytes.Equal(rec.Body.Bytes(), anon.Body.Bytes()) {
				t.Errorf("%s as %s = %d, body differs from the anonymous answer: %v", path, who, rec.Code, !bytes.Equal(rec.Body.Bytes(), anon.Body.Bytes()))
			}
		}
		// Only reading is offered.
		post := httptest.NewRecorder()
		b.h.ServeHTTP(post, httptest.NewRequest("POST", path, nil))
		if post.Code == 200 {
			t.Errorf("POST %s = 200", path)
		}
	}
}
