// SPDX-License-Identifier: MIT

package api

import (
	"bytes"
	"net/http"
	"time"

	"github.com/panset/hourglass/internal/branding"
)

// brandingLogoPath is where a UI loads the operator's logo from.
const brandingLogoPath = "/api/v1/branding/logo"

// brandAssetCSP keeps an image opened as a page of its own inert: an SVG can
// carry script, and these files are served from the origin that holds the
// session cookie. Inline style stays allowed because an SVG may style itself.
const brandAssetCSP = "default-src 'none'; style-src 'unsafe-inline'; sandbox"

// brandingResponse is the openapi Branding schema.
type brandingResponse struct {
	Name    string  `json:"name"`
	LogoURL *string `json:"logo_url"` // null: no custom logo, the UI draws its own mark
}

// getBranding is GET /api/v1/branding (BRAND-3): the product name and, when
// the operator set one, where the logo is. Public: the sign-in page shows it.
func (a *API) getBranding(w http.ResponseWriter, r *http.Request) {
	res := brandingResponse{Name: a.d.Branding.Name}
	if a.d.Branding.Logo.Custom {
		u := brandingLogoPath
		res.LogoURL = &u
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
