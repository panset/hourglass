// SPDX-License-Identifier: MIT

// Package branding holds the product name and the images a deployment shows
// to its users (docs/design/branding.md, BRAND-1 to BRAND-5): the built-in
// set, or the operator's own from the `branding` config block. Only what a
// person sees is replaced. Binary names, environment variables, cookies,
// metrics and headers keep their names.
package branding

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// DefaultName is the product name shown when branding.name is not set.
const DefaultName = "Hourglass"

// MaxAssetBytes is the largest image file accepted. The images are held in
// memory and served on every page load, so they are kept small.
const MaxAssetBytes = 1 << 20

// The built-in icon set (D68).
var (
	//go:embed assets/favicon.ico
	defaultFavicon []byte
	//go:embed assets/favicon.svg
	defaultFaviconScalable []byte
	//go:embed assets/apple-touch-icon.png
	defaultAppleTouchIcon []byte
)

// Media types of the accepted image formats.
const (
	typeSVG  = "image/svg+xml"
	typePNG  = "image/png"
	typeJPEG = "image/jpeg"
	typeWebP = "image/webp"
	typeICO  = "image/x-icon"
)

// byExt maps a file extension to its media type.
var byExt = map[string]string{
	".svg": typeSVG, ".png": typePNG, ".jpg": typeJPEG, ".jpeg": typeJPEG, ".webp": typeWebP, ".ico": typeICO,
}

// Asset is one image, ready to serve.
type Asset struct {
	ContentType string
	Data        []byte
	ETag        string // a quoted strong validator over Data
	Custom      bool   // false: the built-in image
}

func newAsset(contentType string, data []byte, custom bool) Asset {
	sum := sha256.Sum256(data)
	return Asset{ContentType: contentType, Data: data, ETag: `"` + hex.EncodeToString(sum[:8]) + `"`, Custom: custom}
}

// Set is the branding of one running server.
type Set struct {
	// Name is the product name shown in the UI.
	Name string
	// Logo is drawn beside the name. When it is not custom the UI draws the
	// built-in mark itself, in the text colour; the image here is the same shape.
	Logo Asset
	// Favicon is the browser tab icon every browser can show.
	Favicon Asset
	// FaviconScalable is the tab icon browsers prefer when they can draw a
	// vector image. A custom favicon replaces both.
	FaviconScalable Asset
	// AppleTouchIcon is the home-screen icon (180 px PNG).
	AppleTouchIcon Asset
	// LoginImage is the large image beside the sign-in form
	// (docs/design/login-page-ux.md). When it is not custom the UI decides
	// what to draw there; the image here is the built-in mark.
	LoginImage Asset
	// Warnings are things the operator should know that do not stop the
	// start, one sentence each; the caller logs them.
	Warnings []string
}

// Options are the values of the `branding` config block: a name and four
// file paths. Every empty field keeps the built-in value.
type Options struct {
	Name           string
	Logo           string
	Favicon        string
	AppleTouchIcon string
	LoginImage     string
}

// Default returns the built-in branding.
func Default() *Set {
	return &Set{
		Name:            DefaultName,
		Logo:            newAsset(typeSVG, defaultFaviconScalable, false),
		Favicon:         newAsset(typeICO, defaultFavicon, false),
		FaviconScalable: newAsset(typeSVG, defaultFaviconScalable, false),
		AppleTouchIcon:  newAsset(typePNG, defaultAppleTouchIcon, false),
		LoginImage:      newAsset(typeSVG, defaultFaviconScalable, false),
	}
}

// Load reads the files o names and returns the branding to serve. A file that
// cannot be read, is empty, is larger than MaxAssetBytes, has an extension
// the setting does not accept, or does not hold what its extension says is an
// error: the server must not start with half of a rebrand.
func Load(o Options) (*Set, error) {
	s := Default()
	if n := strings.TrimSpace(o.Name); n != "" {
		s.Name = n
	}
	if o.Logo != "" {
		a, err := readAsset("branding.logo", o.Logo, ".svg", ".png", ".jpg", ".jpeg", ".webp")
		if err != nil {
			return nil, err
		}
		s.Logo = a
		s.warnIfFixedSize("branding.logo", o.Logo, a)
	}
	if o.Favicon != "" {
		a, err := readAsset("branding.favicon", o.Favicon, ".ico", ".png", ".svg")
		if err != nil {
			return nil, err
		}
		// One file fills both tab icon slots, so no browser falls back to
		// the built-in icon for the slot the operator did not think of.
		s.Favicon, s.FaviconScalable = a, a
	}
	if o.AppleTouchIcon != "" {
		a, err := readAsset("branding.apple_touch_icon", o.AppleTouchIcon, ".png")
		if err != nil {
			return nil, err
		}
		s.AppleTouchIcon = a
	}
	if o.LoginImage != "" {
		a, err := readAsset("branding.login_image", o.LoginImage, ".svg", ".png", ".jpg", ".jpeg", ".webp")
		if errors.Is(err, errTooLarge) {
			// The usual cause: a photo saved as PNG (docs/design/login-page-ux.md).
			return nil, fmt.Errorf("%w; save a photo as JPEG or WebP", err)
		}
		if err != nil {
			return nil, err
		}
		s.LoginImage = a
		s.warnIfFixedSize("branding.login_image", o.LoginImage, a)
	}
	return s, nil
}

// errTooLarge marks a file over MaxAssetBytes.
var errTooLarge = errors.New("the file is too large")

// svgRoot matches the opening tag of the root element of an SVG file.
var svgRoot = regexp.MustCompile(`(?s)<svg\b[^>]*>`)

// warnIfFixedSize notes an SVG whose root has no viewBox: a browser cannot
// scale it, so it is drawn at its own fixed size wherever the UI wants it
// larger or smaller. It still works, so it is a warning and not an error.
func (s *Set) warnIfFixedSize(setting, path string, a Asset) {
	if a.ContentType != typeSVG {
		return
	}
	if root := svgRoot.Find(a.Data); root != nil && !bytes.Contains(root, []byte("viewBox")) {
		s.Warnings = append(s.Warnings, fmt.Sprintf("%s: %s has no viewBox on its <svg> element, so it cannot be scaled and is drawn at its own size", setting, path))
	}
}

// readAsset reads one image file for the named setting.
func readAsset(setting, path string, exts ...string) (Asset, error) {
	ext := strings.ToLower(filepath.Ext(path))
	allowed := false
	for _, e := range exts {
		allowed = allowed || e == ext
	}
	if !allowed {
		return Asset{}, fmt.Errorf("%s: %s: the file must be one of %s", setting, path, strings.Join(exts, ", "))
	}
	f, err := os.Open(path)
	if err != nil {
		return Asset{}, fmt.Errorf("%s: %w", setting, err)
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, MaxAssetBytes+1))
	if err != nil {
		return Asset{}, fmt.Errorf("%s: %s: %w", setting, path, err)
	}
	switch {
	case len(data) == 0:
		return Asset{}, fmt.Errorf("%s: %s is empty", setting, path)
	case len(data) > MaxAssetBytes:
		return Asset{}, fmt.Errorf("%s: %s is larger than %d bytes: %w", setting, path, MaxAssetBytes, errTooLarge)
	}
	ct := byExt[ext]
	if err := checkContent(ct, data); err != nil {
		return Asset{}, fmt.Errorf("%s: %s: %w", setting, path, err)
	}
	return newAsset(ct, data, true), nil
}

// checkContent confirms data is the format its extension claims, so a renamed
// file fails at start and not as a broken image in every browser.
func checkContent(contentType string, data []byte) error {
	if contentType == typeSVG {
		if !bytes.Contains(data, []byte("<svg")) {
			return errors.New("the file is not an SVG image (no <svg element)")
		}
		return nil
	}
	if got := http.DetectContentType(data); got != contentType {
		return fmt.Errorf("the file is not %s (it looks like %s)", contentType, got)
	}
	return nil
}
