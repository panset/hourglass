// SPDX-License-Identifier: MIT

// Package api is the HTTP layer: one http.ServeMux with every route of
// api/openapi.yaml behind the middleware its access level needs, plus
// recovery, request logging, CORS and Cache-Control.
//
// Handlers live in three places so parallel work never collides:
//
//	handlers_user.go         the "any role" data routes (me, pressure, setups, acquire, release)
//	handlers_admin.go        the admin routes
//	handlers_team.go         the manager routes and the admin team routes (manager roles)
//	preapproval.go           the pre-approval admin routes and the sign-in approval step
//	handlers_service.go      the service-account admin routes
//	handlers_integration.go  the /api/v1/integration/ routes (service tokens)
//	handlers_automation.go   the admin routes of automated deployment
//	handlers_deployments.go  a holder's deployment requests
//	health.go                GET /healthz
//	branding.go              the public branding routes (name, logo, icons)
//
// The /auth/* routes, GET /api/v1/auth/methods and GET /api/v1/session are
// served by internal/auth.
package api

import (
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/panset/hourglass/internal/api/apierr"
	"github.com/panset/hourglass/internal/auth"
	"github.com/panset/hourglass/internal/branding"
	"github.com/panset/hourglass/internal/collector"
	"github.com/panset/hourglass/internal/deployments"
	"github.com/panset/hourglass/internal/events"
	"github.com/panset/hourglass/internal/holds"
	"github.com/panset/hourglass/internal/ledger"
	"github.com/panset/hourglass/internal/reported"
	"github.com/panset/hourglass/internal/store"
)

// Clock supplies the time.
type Clock interface{ Now() time.Time }

// Runtime holds the names of the configured extensions, for the read-only
// "runtime" part of the settings and collector responses (names only, never
// config blocks or secrets). Empty Provider means none is configured.
type Runtime struct {
	Provider       string
	PressureSource string
	MeteringPolicy string
	Hooks          []string
	OIDCIssuer     string // the issuer URL (not a secret); empty when OIDC is not configured
	// ReportedProviderMaxAge and ReportedPressureMaxAge are the max_age of
	// the `reported` provider and pressure source; zero means that extension
	// is not the configured one, and its report route answers not_configured.
	ReportedProviderMaxAge time.Duration
	ReportedPressureMaxAge time.Duration
}

// Deps is everything a handler may use. Handlers read it through the *API
// receiver (a.d). Fields a handler does not need may be nil in tests; New
// itself needs Store, Auth and Logger.
type Deps struct {
	Store     *store.Store
	Auth      *auth.Service
	Holds     *holds.Service
	Ledger    *ledger.Service
	Events    *events.Dispatcher
	Collector *collector.Collector // LastPoll() is the in-memory poll view
	Clock     Clock
	Location  *time.Location // the configured time zone (month boundary, YYYY-MM-DD days)
	Logger    *slog.Logger
	Runtime   Runtime
	// Preapprovals is the sign-in approval step; the list route reads its
	// file overlay. Nil means no file entries.
	Preapprovals *Preapprover
	// Deployments calls the integration service that answers deployment
	// requests. Nil means no receiver is configured.
	Deployments *deployments.Service
	// Branding is the product name and images the branding routes serve
	// (docs/design/branding.md). Nil means the built-in set.
	Branding *branding.Set
	// Fallback serves every path that is not under /api/ or /auth/ and is
	// not /healthz (the UI, later). Nil means a plain 404.
	Fallback http.Handler
}

// API holds the dependencies; handler methods hang off it.
type API struct {
	d        Deps
	reported *reported.Service
}

// New builds the router. It panics when a route of the table has no handler
// (a programming error, caught by the tests).
func New(d Deps) http.Handler {
	h, _ := build(d)
	return h
}

// registrar is the only way to add a handler to the public listener's mux:
// it records every pattern, and registrar.register holds the only
// Handle call in this package that the source scan in registration_test.go
// allows. Auth routes arrive through the same function value.
type registrar struct {
	mux      *http.ServeMux
	patterns []string
}

func (r *registrar) register(pattern string, h http.Handler) {
	r.patterns = append(r.patterns, pattern)
	r.mux.Handle(pattern, h)
}

func build(d Deps) (http.Handler, *registrar) {
	if d.Store == nil || d.Auth == nil {
		panic("api: Store and Auth are required")
	}
	if d.Logger == nil {
		d.Logger = slog.New(slog.DiscardHandler)
	}
	if d.Clock == nil {
		d.Clock = systemClock{}
	}
	if d.Location == nil {
		d.Location = time.UTC
	}
	if d.Branding == nil {
		d.Branding = branding.Default()
	}
	if d.Deployments == nil {
		d.Deployments = deployments.New(deployments.Deps{Store: d.Store, Clock: d.Clock, Logger: d.Logger})
	}
	connectDeployments(d)
	a := &API{d: d, reported: reported.New(d.Store, d.Clock)}
	reg := &registrar{mux: http.NewServeMux()}
	d.Auth.Register(reg.register)
	hs := a.handlers()
	for _, r := range routes {
		if authServed[r.OperationID] {
			continue
		}
		h, ok := hs[r.OperationID]
		if !ok {
			panic(fmt.Sprintf("api: no handler for operation %s", r.OperationID))
		}
		reg.register(r.Method+" "+r.Pattern, a.guard(r, h))
	}
	// Anything else under /api/ or /auth/ is a JSON not_found, never HTML.
	reg.register("/api/", http.HandlerFunc(notFound))
	reg.register("/auth/", http.HandlerFunc(notFound))
	if d.Fallback != nil {
		reg.register("/", d.Fallback)
	} else {
		reg.register("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.NotFound(w, r) }))
	}

	// Outermost first: log, recover, no-store, CORS, session, last-login hook.
	var h http.Handler = reg.mux
	h = a.trackLocalLogin(h)
	h = d.Auth.Authenticate(h)
	h = d.Auth.CORS(h)
	h = noStore(h)
	h = a.recoverer(h)
	h = a.logRequests(h)
	return h, reg
}

// guard wraps a handler in the middleware chain of an access level. Role,
// admin and manager routes get the role check, then the forced-password-change guard,
// then CSRF on state-changing methods (so 401 comes before 403, and CSRF is
// only checked for a caller that is allowed in at all). Service routes get
// the bearer token and the route's scope, and nothing that reads a cookie.
func (a *API) guard(r Route, h http.Handler) http.Handler {
	switch r.Access {
	case AccessPublic:
		return h
	case AccessRole:
		return a.d.Auth.RoleRoute(h)
	case AccessAdmin:
		return a.d.Auth.AdminRoute(h)
	case AccessManager:
		return a.d.Auth.ManagerRoute(h)
	case AccessService:
		if !strings.HasPrefix(r.Pattern, auth.IntegrationPrefix) {
			panic("api: service route " + r.Pattern + " is outside " + auth.IntegrationPrefix)
		}
		return a.d.Auth.ServiceRoute(r.Scope, h)
	default:
		panic("api: access level " + string(r.Access) + " is only served by internal/auth")
	}
}

// handlers maps operation ids to handler methods. Each later task replaces
// the body of its own stubs; this map is not edited by them.
func (a *API) handlers() map[string]http.HandlerFunc {
	return map[string]http.HandlerFunc{
		"getHealth": a.getHealth,
		// branding.go
		"getBranding":                a.getBranding,
		"getBrandingLogo":            a.brandAsset(func(s *branding.Set) branding.Asset { return s.Logo }),
		"getBrandingFavicon":         a.brandAsset(func(s *branding.Set) branding.Asset { return s.Favicon }),
		"getBrandingFaviconScalable": a.brandAsset(func(s *branding.Set) branding.Asset { return s.FaviconScalable }),
		"getBrandingAppleTouchIcon":  a.brandAsset(func(s *branding.Set) branding.Asset { return s.AppleTouchIcon }),
		"getBrandingLoginImage":      a.brandAsset(func(s *branding.Set) branding.Asset { return s.LoginImage }),
		// handlers_user.go
		"getMe":                  a.getMe,
		"listMyHolds":            a.listMyHolds,
		"listMyLedger":           a.listMyLedger,
		"getMyUsage":             a.getMyUsage,
		"getPressure":            a.getPressure,
		"listSetups":             a.listSetups,
		"acquireSetup":           a.acquireSetup,
		"releaseHold":            a.releaseHold,
		"listTransferRecipients": a.listTransferRecipients,
		"transferHold":           a.transferHold,
		// handlers_admin.go
		"listAdminUsers": a.listAdminUsers,
		"setUserRoles":   a.setUserRoles,
		"rejectUser":     a.rejectUser,
		"grantTokens":    a.grantTokens,
		"resetBalance":   a.resetBalance,
		// handlers_team.go
		"getTeam":              a.getTeam,
		"listTeamLedger":       a.listTeamLedger,
		"createTeamAssignment": a.createTeamAssignment,
		"createTeamTakeback":   a.createTeamTakeback,
		"setUserManager":       a.setUserManager,
		"listAdminTeams":       a.listAdminTeams,
		"listAdminTeamLedger":  a.listAdminTeamLedger,
		"addTeamMembers":       a.addTeamMembers,
		"setTeamMonthlyTokens": a.setTeamMonthlyTokens,
		// preapproval.go
		"listPreapprovals":  a.listPreapprovals,
		"addPreapprovals":   a.addPreapprovals,
		"deletePreapproval": a.deletePreapproval,
		"createSetup":       a.createSetup,
		"updateSetup":       a.updateSetup,
		"deleteSetup":       a.deleteSetup,
		"getRules":          a.getRules,
		"replaceRules":      a.replaceRules,
		"getSettings":       a.getSettings,
		"updateSettings":    a.updateSettings,
		"getCollector":      a.getCollector,
		"listAudit":         a.listAudit,
		// handlers_service.go
		"listServiceAccounts":  a.listServiceAccounts,
		"createServiceAccount": a.createServiceAccount,
		"updateServiceAccount": a.updateServiceAccount,
		"deleteServiceAccount": a.deleteServiceAccount,
		"issueServiceToken":    a.issueServiceToken,
		"revokeServiceToken":   a.revokeServiceToken,
		// handlers_integration.go
		"reportPressure":      a.reportPressure,
		"reportDeployments":   a.reportDeployments,
		"getIntegrationState": a.getIntegrationState,
		"serviceReleaseHold":  a.serviceReleaseHold,

		"listOpenDeploymentRequests": a.listOpenDeploymentRequests,
		"reportDeploymentStatus":     a.reportDeploymentStatus,
		// handlers_weights.go
		"reportWeights": a.reportWeights,
		// handlers_automation.go
		"getAutomation":          a.getAutomation,
		"setAutomationMode":      a.setAutomationMode,
		"addAutomationTester":    a.addAutomationTester,
		"removeAutomationTester": a.removeAutomationTester,
		"getAutomationForm":      a.getAutomationForm,
		"replaceAutomationForm":  a.replaceAutomationForm,
		"sendTestRequest":        a.sendTestRequest,
		"listAutomationRequests": a.listAutomationRequests,
		// handlers_deployments.go
		"getDeploymentForm":       a.getDeploymentForm,
		"createDeploymentRequest": a.createDeploymentRequest,
		"getDeploymentRequest":    a.getDeploymentRequest,
		"cancelDeploymentRequest": a.cancelDeploymentRequest,
	}
}

type systemClock struct{}

func (systemClock) Now() time.Time { return time.Now() }

func notFound(w http.ResponseWriter, _ *http.Request) {
	apierr.WriteCode(w, apierr.NotFound, "not found")
}

// isAPIPath reports whether a path belongs to the JSON API surface.
func isAPIPath(p string) bool {
	return p == "/healthz" || strings.HasPrefix(p, "/api/") || strings.HasPrefix(p, "/auth/")
}
