// SPDX-License-Identifier: MIT

// Package apierr writes the API's single error shape,
// {"error": {"code": "...", "message": "..."}}, with the codes listed in
// api/openapi.yaml (ErrorCode). Auth and the API handlers share it.
package apierr

import (
	"encoding/json"
	"net/http"
)

// Error codes (api/openapi.yaml components.schemas.ErrorCode).
const (
	Unauthenticated        = "unauthenticated"          // 401
	NoRole                 = "no_role"                  // 403
	Forbidden              = "forbidden"                // 403
	CSRF                   = "csrf"                     // 403
	PasswordChangeRequired = "password_change_required" // 403
	NotFound               = "not_found"                // 404
	Validation             = "validation"               // 400
	InvalidSelector        = "invalid_selector"         // 400
	InsufficientTokens     = "insufficient_tokens"      // 409
	HoldLimit              = "hold_limit"               // 409
	SetupHeld              = "setup_held"               // 409
	SetupDisabled          = "setup_disabled"           // 409
	HookVeto               = "hook_veto"                // 409
	HasActiveHold          = "has_active_hold"          // 409
	LastAdmin              = "last_admin"               // 409
	SelfDemote             = "self_demote"              // 409
	LocalAdminProtected    = "local_admin_protected"    // 409
	Conflict               = "conflict"                 // 409
	StaleReport            = "stale_report"             // 409
	NotConfigured          = "not_configured"           // 409
	// Manager roles (docs/design/manager-roles.md, MGR-2 to MGR-12).
	TeamTokensInsufficient = "team_tokens_insufficient" // 409
	ExceedsMax             = "exceeds_max"              // 409
	NothingToTakeBack      = "nothing_to_take_back"     // 409
	SettingChanged         = "setting_changed"          // 409
	KindUnavailable        = "kind_unavailable"         // 409
	HasTeamMembers         = "has_team_members"         // 409
	HierarchyCycle         = "hierarchy_cycle"          // 409
	HierarchyTooDeep       = "hierarchy_too_deep"       // 409
	NotAManager            = "not_a_manager"            // 409
	NoOwnTokens            = "no_own_tokens"            // 409
	// Automated deployment requests (docs/design/deployment-requests.md, G).
	FormChanged           = "form_changed"           // 409
	SetupNotHeld          = "setup_not_held"         // 409
	NotHolder             = "not_holder"             // 403
	HoldEnded             = "hold_ended"             // 409
	RequestOpen           = "request_open"           // 409
	DeploymentRefused     = "deployment_refused"     // 409
	AutomationUnavailable = "automation_unavailable" // 409
	RequestEnded          = "request_ended"          // 409

	RateLimited = "rate_limited" // 429
	Internal    = "internal"     // 500
)

var statusOf = map[string]int{
	Unauthenticated:        http.StatusUnauthorized,
	NoRole:                 http.StatusForbidden,
	Forbidden:              http.StatusForbidden,
	CSRF:                   http.StatusForbidden,
	PasswordChangeRequired: http.StatusForbidden,
	NotFound:               http.StatusNotFound,
	Validation:             http.StatusBadRequest,
	InvalidSelector:        http.StatusBadRequest,
	InsufficientTokens:     http.StatusConflict,
	HoldLimit:              http.StatusConflict,
	SetupHeld:              http.StatusConflict,
	SetupDisabled:          http.StatusConflict,
	HookVeto:               http.StatusConflict,
	HasActiveHold:          http.StatusConflict,
	LastAdmin:              http.StatusConflict,
	SelfDemote:             http.StatusConflict,
	LocalAdminProtected:    http.StatusConflict,
	Conflict:               http.StatusConflict,
	StaleReport:            http.StatusConflict,
	NotConfigured:          http.StatusConflict,
	TeamTokensInsufficient: http.StatusConflict,
	ExceedsMax:             http.StatusConflict,
	NothingToTakeBack:      http.StatusConflict,
	SettingChanged:         http.StatusConflict,
	KindUnavailable:        http.StatusConflict,
	HasTeamMembers:         http.StatusConflict,
	HierarchyCycle:         http.StatusConflict,
	HierarchyTooDeep:       http.StatusConflict,
	NotAManager:            http.StatusConflict,
	NoOwnTokens:            http.StatusConflict,
	FormChanged:            http.StatusConflict,
	SetupNotHeld:           http.StatusConflict,
	NotHolder:              http.StatusForbidden,
	HoldEnded:              http.StatusConflict,
	RequestOpen:            http.StatusConflict,
	DeploymentRefused:      http.StatusConflict,
	AutomationUnavailable:  http.StatusConflict,
	RequestEnded:           http.StatusConflict,
	RateLimited:            http.StatusTooManyRequests,
	Internal:               http.StatusInternalServerError,
}

// Status returns the HTTP status for a code (500 for an unknown code).
func Status(code string) int {
	if s, ok := statusOf[code]; ok {
		return s
	}
	return http.StatusInternalServerError
}

// Body is the JSON error document.
type Body struct {
	Error Detail `json:"error"`
}

// Detail is the inner error object. Field is set for validation errors and
// for a conflict that names the request entry at fault. Details carries the
// figures some codes come with (api/openapi.yaml ErrorDetails); it is absent
// for every other error, so the v1.6.1 error shape is unchanged.
type Detail struct {
	Code    string         `json:"code"`
	Message string         `json:"message"`
	Field   string         `json:"field,omitempty"`
	Details map[string]any `json:"details,omitempty"`
}

// Write sends {"error": {"code", "message"}} with the given status.
func Write(w http.ResponseWriter, status int, code, message string) {
	WriteField(w, status, code, message, "")
}

// WriteField is Write with the optional "field" member (validation errors).
func WriteField(w http.ResponseWriter, status int, code, message, field string) {
	WriteDetails(w, status, code, message, field, nil)
}

// WriteDetails is WriteField with the optional "details" object; a nil or
// empty map leaves it out.
func WriteDetails(w http.ResponseWriter, status int, code, message, field string, details map[string]any) {
	h := w.Header()
	h.Set("Content-Type", "application/json")
	h.Set("Cache-Control", "no-store")
	h.Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(Body{Error: Detail{Code: code, Message: message, Field: field, Details: details}})
}

// WriteCode is Write with the status taken from Status(code).
func WriteCode(w http.ResponseWriter, code, message string) {
	Write(w, Status(code), code, message)
}
