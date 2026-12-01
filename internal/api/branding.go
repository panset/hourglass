// SPDX-License-Identifier: MIT

package api

import (
	"bytes"
	"net/http"
	"time"

	"github.com/panset/hourglass/internal/branding"
)

// Where a UI loads the operator's logo and sign-in image from.
const (
	brandingLogoPath       = "/api/v1/branding/logo"
	brandingLoginImagePath = "/api/v1/branding/login-image"
)

// brandAssetCSP keeps an image opened as a page of its own inert: an SVG can
// carry script, and these files are served from the origin that holds the
// session cookie. Inline style stays allowed because an SVG may style itself.
const brandAssetCSP = "default-src 'none'; style-src 'unsafe-inline'; sandbox"

// brandingResponse is the openapi Branding schema.
type brandingResponse struct {
	Name    string  `json:"name"`
	LogoURL *string `json:"logo_url"` // null: no custom logo, the UI draws its own mark
	// LoginImageURL is null when the operator set no sign-in image; the UI
	// then decides what to draw beside the sign-in form.
	LoginImageURL *string `json:"login_image_url"`
	// LogoType and LoginImageType are the media types of the operator's
	// files, null with their URL. A UI needs them before the image loads: a
	// vector image may be scaled up, a bitmap must not be.
	LogoType       *string `json:"logo_type"`
	LoginImageType *string `json:"login_image_type"`
}

// getBranding is GET /api/v1/branding (BRAND-3, BRAND-7): the product name
// and, for each the operator set, where the logo and the sign-in image are. Public: the sign-in page shows it.
func (a *API) getBranding(w http.ResponseWriter, r *http.Request) {
	res := brandingResponse{Name: a.d.Branding.Name}
	if a.d.Branding.Logo.Custom {
		u, ct := brandingLogoPath, a.d.Branding.Logo.ContentType
		res.LogoURL, res.LogoType = &u, &ct
	}
	if a.d.Branding.LoginImage.Custom {
		u, ct := brandingLoginImagePath, a.d.Branding.LoginImage.ContentType
		res.LoginImageURL, res.LoginImageType = &u, &ct
	}
	writeJSON(w, http.StatusOK, res)
}

// brandAsset serves one image of the branding set (BRAND-4). The images are
// the same for every caller and carry no user data, so unlike the rest of the
// API they may be kept by the browser: it revalidates with the ETag and gets
// a 304 until the operator changes the file and restarts.
func (a *API) brandAsset(pick func(*branding.Set) branding.Asset) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		as := pick(a.d.Branding)
		h := w.Header()
		h.Set("Content-Type", as.ContentType)
		h.Set("Cache-Control", "no-cache")
		h.Set("ETag", as.ETag)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Content-Security-Policy", brandAssetCSP)
		http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(as.Data))
	}
}
