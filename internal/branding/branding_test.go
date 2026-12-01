// SPDX-License-Identifier: MIT

package branding

import (
	"bytes"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A 1x1 PNG, enough for content detection.
var tinyPNG = []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x00\x00\x01\x00\x00\x00\x01\x08\x06\x00\x00\x00\x1f\x15\xc4\x89")

const tinySVG = `<?xml version="1.0"?><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1 1"/>`

func write(t *testing.T, name string, data []byte) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestBRAND1_DefaultIsTheBuiltInSet(t *testing.T) {
	for name, s := range map[string]*Set{"Default": Default(), "Load of nothing": mustLoad(t, Options{})} {
		if s.Name != "Hourglass" {
			t.Errorf("%s: name = %q, want Hourglass", name, s.Name)
		}
		for slot, tc := range map[string]struct {
			a  Asset
			ct string
		}{
			"logo":             {s.Logo, "image/svg+xml"},
			"favicon":          {s.Favicon, "image/x-icon"},
			"favicon scalable": {s.FaviconScalable, "image/svg+xml"},
			"apple touch icon": {s.AppleTouchIcon, "image/png"},
			"login image":      {s.LoginImage, "image/svg+xml"},
		} {
			if tc.a.Custom || tc.a.ContentType != tc.ct || len(tc.a.Data) == 0 || !strings.HasPrefix(tc.a.ETag, `"`) {
				t.Errorf("%s: %s = custom %v, %s, %d bytes, etag %s; want built-in %s",
					name, slot, tc.a.Custom, tc.a.ContentType, len(tc.a.Data), tc.a.ETag, tc.ct)
			}
			// The embedded files are what they are served as.
			if tc.ct != "image/svg+xml" && http.DetectContentType(tc.a.Data) != tc.ct {
				t.Errorf("%s: built-in %s is %s, want %s", name, slot, http.DetectContentType(tc.a.Data), tc.ct)
			}
		}
	}
}

func mustLoad(t *testing.T, o Options) *Set {
	t.Helper()
	s, err := Load(o)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestBRAND2_LoadReplacesOnlyWhatIsSet(t *testing.T) {
	def := Default()

	s := mustLoad(t, Options{Name: "  Northwind "})
	if s.Name != "Northwind" {
		t.Errorf("name = %q, want Northwind", s.Name)
	}
	if s.Logo.Custom || s.Favicon.Custom || s.FaviconScalable.Custom || s.AppleTouchIcon.Custom || s.LoginImage.Custom {
		t.Error("a name alone made an image custom")
	}

	s = mustLoad(t, Options{Logo: write(t, "logo.svg", []byte(tinySVG))})
	if s.Name != DefaultName {
		t.Errorf("name = %q, want the default", s.Name)
	}
	if !s.Logo.Custom || s.Logo.ContentType != "image/svg+xml" || string(s.Logo.Data) != tinySVG || s.Logo.ETag == def.Logo.ETag {
		t.Errorf("logo = %+v", s.Logo)
	}
	if s.Favicon.Custom || s.AppleTouchIcon.Custom || s.LoginImage.Custom {
		t.Error("a logo alone replaced an icon or the sign-in image")
	}

	s = mustLoad(t, Options{LoginImage: write(t, "hero.png", tinyPNG)})
	if !s.LoginImage.Custom || s.LoginImage.ContentType != "image/png" || !bytes.Equal(s.LoginImage.Data, tinyPNG) {
		t.Errorf("login image = %+v", s.LoginImage)
	}
	if s.Logo.Custom || s.Favicon.Custom || s.AppleTouchIcon.Custom {
		t.Error("a sign-in image alone replaced the logo or an icon")
	}

	s = mustLoad(t, Options{AppleTouchIcon: write(t, "touch.PNG", tinyPNG)})
	if !s.AppleTouchIcon.Custom || s.AppleTouchIcon.ContentType != "image/png" || s.Favicon.Custom {
		t.Errorf("apple touch icon = %+v, favicon custom = %v", s.AppleTouchIcon, s.Favicon.Custom)
	}
}

// One favicon file fills both tab icon slots: a browser that prefers the
// vector slot must not show the built-in icon of a rebranded deployment.
func TestBRAND4_ACustomFaviconFillsBothTabIconSlots(t *testing.T) {
	s := mustLoad(t, Options{Favicon: write(t, "favicon.png", tinyPNG)})
	for slot, a := range map[string]Asset{"favicon": s.Favicon, "favicon scalable": s.FaviconScalable} {
		if !a.Custom || a.ContentType != "image/png" || !bytes.Equal(a.Data, tinyPNG) {
			t.Errorf("%s = custom %v, %s, %d bytes; want the custom PNG", slot, a.Custom, a.ContentType, len(a.Data))
		}
	}
	if s.AppleTouchIcon.Custom || s.Logo.Custom {
		t.Error("a favicon replaced the home-screen icon or the logo")
	}
}

func TestBRAND2_LoadRefusesABadFile(t *testing.T) {
	big := append(append([]byte{}, tinyPNG...), make([]byte, MaxAssetBytes)...)
	for name, tc := range map[string]struct {
		o    Options
		want string
	}{
		"missing file":             {Options{Logo: filepath.Join(t.TempDir(), "none.svg")}, "branding.logo"},
		"wrong extension, logo":    {Options{Logo: write(t, "logo.gif", []byte("GIF89a"))}, "must be one of .svg, .png, .jpg, .jpeg, .webp"},
		"wrong extension, icon":    {Options{Favicon: write(t, "favicon.jpg", tinyPNG)}, "must be one of .ico, .png, .svg"},
		"sign-in image is an icon": {Options{LoginImage: write(t, "hero.ico", tinyPNG)}, "must be one of .svg, .png, .jpg, .jpeg, .webp"},
		"touch icon is not a PNG":  {Options{AppleTouchIcon: write(t, "touch.svg", []byte(tinySVG))}, "must be one of .png"},
		"empty file":               {Options{Favicon: write(t, "favicon.png", nil)}, "is empty"},
		"too large":                {Options{Logo: write(t, "logo.png", big)}, "is larger than"},
		"sign-in image too large":  {Options{LoginImage: write(t, "hero.png", big)}, "save a photo as JPEG or WebP"},
		"PNG that is text":         {Options{Favicon: write(t, "favicon.png", []byte("not an image"))}, "is not image/png"},
		"ICO that is a PNG":        {Options{Favicon: write(t, "favicon.ico", tinyPNG)}, "is not image/x-icon"},
		"SVG without an svg tag":   {Options{Logo: write(t, "logo.svg", []byte("<html></html>"))}, "is not an SVG image"},
	} {
		_, err := Load(tc.o)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: err = %v, want one containing %q", name, err, tc.want)
		}
	}
}

// BRAND-7: an SVG that a browser cannot scale (no viewBox on its root) is
// accepted with a warning naming the setting; one with a viewBox, and a
// bitmap, give none. The viewBox of an inner element does not count.
func TestBRAND7_AnSVGThatCannotScaleIsAWarningNotAnError(t *testing.T) {
	fixed := `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="100"><svg viewBox="0 0 1 1"/></svg>`
	s := mustLoad(t, Options{Logo: write(t, "logo.svg", []byte(fixed)), LoginImage: write(t, "hero.svg", []byte(fixed))})
	if len(s.Warnings) != 2 || !strings.Contains(s.Warnings[0], "branding.logo") || !strings.Contains(s.Warnings[1], "branding.login_image") ||
		!strings.Contains(s.Warnings[0], "no viewBox") {
		t.Errorf("warnings = %q, want one for the logo and one for the sign-in image", s.Warnings)
	}
	if !s.Logo.Custom || !s.LoginImage.Custom {
		t.Error("an SVG with no viewBox was not accepted")
	}
	s = mustLoad(t, Options{Logo: write(t, "logo.svg", []byte(tinySVG)), LoginImage: write(t, "hero.png", tinyPNG)})
	if len(s.Warnings) != 0 {
		t.Errorf("warnings = %q, want none", s.Warnings)
	}
}
