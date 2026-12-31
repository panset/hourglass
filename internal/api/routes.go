// SPDX-License-Identifier: MIT

package api

import "github.com/panset/hourglass/internal/auth"

// Access is the who-column of the spec's HTTP API table, spelled like the
// x-roles values of api/openapi.yaml.
type Access string

// Access levels.
const (
	AccessPublic     Access = "public"      // no session needed
	AccessSession    Access = "session"     // any signed-in user, even one with no role
	AccessRole       Access = "role"        // at least one role (AUTH-4)
	AccessAdmin      Access = "admin"       // the admin role
	AccessManager    Access = "manager"     // the manager role (MGR-1); admin alone does not pass
	AccessLocalAdmin Access = "local-admin" // the permanent local admin account
	AccessService    Access = "service"     // a service token with the route's Scope, only under /api/v1/integration/ (SVC-1)
)

// Route is one operation of api/openapi.yaml.
type Route struct {
	Method      string
	Pattern     string // ServeMux path pattern, e.g. /api/v1/setups/{id}/acquire
	Access      Access
	OperationID string
	Scope       string // AccessService only: the scope the token needs (SVC-3)
}

// StateChanging reports whether the route requires the CSRF token (AUTH-3):
// every method except GET, HEAD and OPTIONS, except the public pre-session
// sign-in call, which has no session to carry a token, and the integration
// routes, which never read a cookie (SVC-2).
func (r Route) StateChanging() bool {
	if r.Access == AccessPublic || r.Access == AccessService {
		return false
	}
	return r.Method != "GET" && r.Method != "HEAD" && r.Method != "OPTIONS"
}

// routes is the single source for registration (New) and for the contract
// test against api/openapi.yaml. Order follows the spec's HTTP API table.
var routes = []Route{
	{"GET", "/auth/oidc/start", AccessPublic, "oidcStart", ""},
	{"GET", "/auth/callback", AccessPublic, "oidcCallback", ""},
	{"POST", "/auth/local", AccessPublic, "localSignIn", ""},
	{"POST", "/auth/local/password", AccessLocalAdmin, "changeLocalPassword", ""},
	{"POST", "/auth/logout", AccessSession, "logout", ""},
	{"GET", "/healthz", AccessPublic, "getHealth", ""},
	{"GET", "/api/v1/auth/methods", AccessPublic, "getAuthMethods", ""},
	// Branding (docs/design/branding.md): public, because the sign-in page shows it.
	{"GET", "/api/v1/branding", AccessPublic, "getBranding", ""},
	{"GET", "/api/v1/branding/logo", AccessPublic, "getBrandingLogo", ""},
	{"GET", "/api/v1/branding/favicon", AccessPublic, "getBrandingFavicon", ""},
	{"GET", "/api/v1/branding/favicon-scalable", AccessPublic, "getBrandingFaviconScalable", ""},
	{"GET", "/api/v1/branding/apple-touch-icon", AccessPublic, "getBrandingAppleTouchIcon", ""},
	{"GET", "/api/v1/branding/login-image", AccessPublic, "getBrandingLoginImage", ""},
	{"GET", "/api/v1/session", AccessSession, "getSession", ""},
	{"GET", "/api/v1/me", AccessRole, "getMe", ""},
	{"GET", "/api/v1/me/holds", AccessRole, "listMyHolds", ""},
	{"GET", "/api/v1/me/ledger", AccessRole, "listMyLedger", ""},
	{"GET", "/api/v1/me/usage", AccessRole, "getMyUsage", ""},
	{"GET", "/api/v1/pressure", AccessRole, "getPressure", ""},
	{"GET", "/api/v1/setups", AccessRole, "listSetups", ""},
	{"POST", "/api/v1/setups/{id}/acquire", AccessRole, "acquireSetup", ""},
	{"GET", "/api/v1/holds/{id}/transfer-recipients", AccessRole, "listTransferRecipients", ""},
	{"POST", "/api/v1/holds/{id}/transfer", AccessRole, "transferHold", ""},
	{"POST", "/api/v1/holds/{id}/release", AccessRole, "releaseHold", ""},
	// Deployment requests of a hold (docs/design/deployment-requests.md, G).
	{"GET", "/api/v1/deployment-form", AccessRole, "getDeploymentForm", ""},
	{"POST", "/api/v1/setups/{id}/deployment-requests", AccessRole, "createDeploymentRequest", ""},
	{"GET", "/api/v1/deployment-requests/{id}", AccessRole, "getDeploymentRequest", ""},
	{"POST", "/api/v1/deployment-requests/{id}/cancel", AccessRole, "cancelDeploymentRequest", ""},
	// Manager roles (docs/design/manager-roles.md): a manager's own team.
	{"GET", "/api/v1/team", AccessManager, "getTeam", ""},
	{"GET", "/api/v1/team/ledger", AccessManager, "listTeamLedger", ""},
	{"POST", "/api/v1/team/assignments", AccessManager, "createTeamAssignment", ""},
	{"POST", "/api/v1/team/takebacks", AccessManager, "createTeamTakeback", ""},
	{"GET", "/api/v1/admin/users", AccessAdmin, "listAdminUsers", ""},
	{"PUT", "/api/v1/admin/users/{id}/roles", AccessAdmin, "setUserRoles", ""},
	{"POST", "/api/v1/admin/users/{id}/reject", AccessAdmin, "rejectUser", ""},
	{"POST", "/api/v1/admin/users/{id}/grants", AccessAdmin, "grantTokens", ""},
	{"POST", "/api/v1/admin/users/{id}/reset", AccessAdmin, "resetBalance", ""},
	// Teams, admin side (docs/design/manager-roles.md, MGR-2, MGR-4).
	{"PUT", "/api/v1/admin/users/{id}/manager", AccessAdmin, "setUserManager", ""},
	{"GET", "/api/v1/admin/teams", AccessAdmin, "listAdminTeams", ""},
	{"GET", "/api/v1/admin/teams/{id}/ledger", AccessAdmin, "listAdminTeamLedger", ""},
	{"POST", "/api/v1/admin/teams/{id}/members", AccessAdmin, "addTeamMembers", ""},
	{"PUT", "/api/v1/admin/teams/{id}/monthly-tokens", AccessAdmin, "setTeamMonthlyTokens", ""},
	// Pre-approved SSO users (docs/design/ledger-labels-onboarding.md, D3).
	{"GET", "/api/v1/admin/preapprovals", AccessAdmin, "listPreapprovals", ""},
	{"POST", "/api/v1/admin/preapprovals", AccessAdmin, "addPreapprovals", ""},
	{"DELETE", "/api/v1/admin/preapprovals/{id}", AccessAdmin, "deletePreapproval", ""},
	{"POST", "/api/v1/admin/setups", AccessAdmin, "createSetup", ""},
	{"PUT", "/api/v1/admin/setups/{id}", AccessAdmin, "updateSetup", ""},
	{"DELETE", "/api/v1/admin/setups/{id}", AccessAdmin, "deleteSetup", ""},
	{"GET", "/api/v1/admin/rules", AccessAdmin, "getRules", ""},
	{"PUT", "/api/v1/admin/rules", AccessAdmin, "replaceRules", ""},
	{"GET", "/api/v1/admin/settings", AccessAdmin, "getSettings", ""},
	{"PUT", "/api/v1/admin/settings", AccessAdmin, "updateSettings", ""},
	{"GET", "/api/v1/admin/collector", AccessAdmin, "getCollector", ""},
	{"GET", "/api/v1/admin/audit", AccessAdmin, "listAudit", ""},
	// Service accounts (docs/design/integration-api.md, SVC-6).
	{"GET", "/api/v1/admin/service-accounts", AccessAdmin, "listServiceAccounts", ""},
	{"POST", "/api/v1/admin/service-accounts", AccessAdmin, "createServiceAccount", ""},
	{"PUT", "/api/v1/admin/service-accounts/{id}", AccessAdmin, "updateServiceAccount", ""},
	{"POST", "/api/v1/admin/service-accounts/{id}/tokens", AccessAdmin, "issueServiceToken", ""},
	{"DELETE", "/api/v1/admin/service-accounts/{id}/tokens/{tokenId}", AccessAdmin, "revokeServiceToken", ""},
	{"DELETE", "/api/v1/admin/service-accounts/{id}", AccessAdmin, "deleteServiceAccount", ""},
	// Automated deployment requests, admin side (docs/design/deployment-requests.md, G).
	{"GET", "/api/v1/admin/automation", AccessAdmin, "getAutomation", ""},
	{"PUT", "/api/v1/admin/automation/mode", AccessAdmin, "setAutomationMode", ""},
	{"POST", "/api/v1/admin/automation/testers", AccessAdmin, "addAutomationTester", ""},
	{"DELETE", "/api/v1/admin/automation/testers/{id}", AccessAdmin, "removeAutomationTester", ""},
	{"GET", "/api/v1/admin/automation/form", AccessAdmin, "getAutomationForm", ""},
	{"PUT", "/api/v1/admin/automation/form", AccessAdmin, "replaceAutomationForm", ""},
	{"POST", "/api/v1/admin/automation/test-request", AccessAdmin, "sendTestRequest", ""},
	{"GET", "/api/v1/admin/automation/requests", AccessAdmin, "listAutomationRequests", ""},
	// Integration routes: a service token with the scope, nothing else (SVC-1 to SVC-3).
	{"PUT", "/api/v1/integration/pressure", AccessService, "reportPressure", auth.ScopePressureWrite},
	{"PUT", "/api/v1/integration/deployments", AccessService, "reportDeployments", auth.ScopeDeploymentsWrite},
	{"GET", "/api/v1/integration/state", AccessService, "getIntegrationState", auth.ScopeStateRead},
	{"POST", "/api/v1/integration/holds/{id}/release", AccessService, "serviceReleaseHold", auth.ScopeHoldsRelease},
	{"PUT", "/api/v1/integration/weights", AccessService, "reportWeights", auth.ScopeWeightsWrite},
	{"GET", "/api/v1/integration/deployment-requests", AccessService, "listOpenDeploymentRequests", auth.ScopeDeploymentRequestsRead},
	{"POST", "/api/v1/integration/deployment-requests/{id}/status", AccessService, "reportDeploymentStatus", auth.ScopeDeploymentRequestsWrite},
}

// Routes returns a copy of the route table.
func Routes() []Route { return append([]Route(nil), routes...) }

// authServed are the operations internal/auth mounts itself through
// (*auth.Service).Register, with its own middleware chain. New skips them
// when registering handlers; they stay in the table so the contract test and
// the router test see every route.
var authServed = map[string]bool{
	"oidcStart": true, "oidcCallback": true, "localSignIn": true,
	"changeLocalPassword": true, "logout": true, "getAuthMethods": true, "getSession": true,
}
