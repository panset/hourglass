// SPDX-License-Identifier: MIT

package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/panset/hourglass/internal/api/apierr"
	"github.com/panset/hourglass/internal/auth"
	"github.com/panset/hourglass/internal/ledger"
	"github.com/panset/hourglass/internal/metering"
	"github.com/panset/hourglass/internal/settings"
	"github.com/panset/hourglass/internal/store"
)

// Handlers of manager roles (docs/design/manager-roles.md, MGR-1 to MGR-13):
//
//	GET  /api/v1/team, /api/v1/team/ledger          a manager's own team (x-roles: manager)
//	POST /api/v1/team/assignments, /team/takebacks  Assign and Take back (x-roles: manager)
//	GET  /api/v1/admin/teams, /admin/teams/{id}/ledger
//	POST /api/v1/admin/teams/{id}/members           Add people
//	PUT  /api/v1/admin/users/{id}/manager           Move and Remove
//	PUT  /api/v1/admin/teams/{id}/monthly-tokens    monthly team tokens
//
// Every rule about tokens lives in internal/ledger (Assign, TakeBack,
// GrantTeam, SetMonthlyTokens, the take-back formula); the hierarchy checks
// that need the walks are store.CheckPlacement. Handlers validate input, map
// errors and shape the replies. Every team query is rooted at the caller, so
// a manager can never read anyone outside their team (V3).

// ---- errors ----

// classifyTeam maps the manager-roles errors of internal/ledger and the store
// to the API's codes, with their details (api/openapi.yaml ErrorDetails).
func classifyTeam(err error) (code, msg, field string, details map[string]any, ok bool) {
	var (
		ins *ledger.TeamTokensInsufficientError
		exc *ledger.ExceedsMaxError
		not *ledger.NothingToTakeBackError
		chg *ledger.SettingChangedError
	)
	switch {
	case errors.As(err, &ins):
		return apierr.TeamTokensInsufficient, fmt.Sprintf("only %s team tokens are left", fmtTokens(ins.LeftMT)), "",
			map[string]any{"team_tokens_left": tokens(ins.LeftMT)}, true
	case errors.As(err, &exc):
		return apierr.ExceedsMax, fmt.Sprintf("at most %s tokens can be taken back now", fmtTokens(exc.MaxMT)), "",
			map[string]any{"max_tokens": tokens(exc.MaxMT), "mode": string(exc.Mode)}, true
	case errors.As(err, &not):
		return apierr.NothingToTakeBack, "there is nothing to take back from this person now", "",
			map[string]any{"reason_code": not.ReasonCode, "mode": string(not.Mode)}, true
	case errors.As(err, &chg):
		return apierr.SettingChanged, "the take-back setting has changed since the dialog was opened", "",
			map[string]any{"max_tokens": tokens(chg.MaxMT), "mode": string(chg.Mode), "reason_code": nullIfEmpty(chg.ReasonCode)}, true
	case errors.Is(err, ledger.ErrNotManager):
		return apierr.Forbidden, "you are not a manager", "", nil, true
	case errors.Is(err, ledger.ErrNotAManager):
		return apierr.NotAManager, "that user does not have the manager role", "", nil, true
	case errors.Is(err, ledger.ErrNotInTeam):
		return apierr.NotFound, "not found", "", nil, true
	case errors.Is(err, ledger.ErrSelf):
		return apierr.Validation, "you cannot assign to or take back from yourself", "user_id", nil, true
	case errors.Is(err, ledger.ErrKindUnavailable):
		return apierr.KindUnavailable, "this person has no tokens of that kind", "", nil, true
	case errors.Is(err, ledger.ErrBadKind):
		return apierr.Validation, "kind must be own or team", "kind", nil, true
	case errors.Is(err, ledger.ErrNotPositive):
		return apierr.Validation, "amount_tokens must be above zero", "amount_tokens", nil, true
	case errors.Is(err, ledger.ErrNegativeAmount):
		return apierr.Validation, "amount_tokens must not be negative", "amount_tokens", nil, true
	case errors.Is(err, ledger.ErrReasonTooLong):
		return apierr.Validation, fmt.Sprintf("reason must be at most %d characters", ledger.MaxReasonLen), "reason", nil, true
	case errors.Is(err, ledger.ErrNoOwnTokens):
		return apierr.NoOwnTokens, "this user has no own tokens: they hold neither the developer nor the admin role", "", nil, true
	case errors.Is(err, store.ErrHierarchyCycle):
		return apierr.HierarchyCycle, "this would make someone report to themselves", "", nil, true
	case errors.Is(err, store.ErrHierarchyTooDeep):
		return apierr.HierarchyTooDeep, fmt.Sprintf("teams can be at most %d levels deep", store.MaxChainLength), "",
			map[string]any{"max_depth": store.MaxChainLength}, true
	}
	return "", "", "", nil, false
}

// fmtTokens renders milli-tokens for a message: up to three decimals, no
// trailing zeros.
func fmtTokens(mt int64) string { return strconv.FormatFloat(tokens(mt), 'f', -1, 64) }

// ---- shared views ----

// userRefView names a user: {id, display_name}.
type userRefView struct {
	ID          int64  `json:"id"`
	DisplayName string `json:"display_name"`
}

// hasOwnTokens: the user can acquire and so has own tokens (MGR-12): not the
// local admin, and developer or admin.
func hasOwnTokens(u store.User, roles []string) bool {
	return u.AuthSource != store.AuthLocal && store.IsAcquirer(roles)
}

// teamFig is one manager's team token figures in a period, from the grouped
// team ledger rows. Every amount is positive except leftMT, the sum.
type teamFig struct {
	leftMT, monthlyMT, grantMT   int64
	assignedInMT, takenBackOutMT int64 // by managers above
	assignedOutMT, takenBackInMT int64 // by the owner
	expiredMT                    int64
	maxMonthlyID, maxExpiryID    int64
}

// creditsNow is store.CreditsNow in grouped form: no monthly row since the
// latest expiry of the period (MGR-4).
func (f teamFig) creditsNow() bool { return f.maxMonthlyID <= f.maxExpiryID }

// teamBook holds the team token figures and monthly amounts of a set of
// managers.
type teamBook struct {
	figs    map[int64]*teamFig
	monthly map[int64]store.MonthlyTokens
}

func newTeamBook(flows []store.TeamFlow, monthly []store.MonthlyTokens) teamBook {
	b := teamBook{figs: map[int64]*teamFig{}, monthly: map[int64]store.MonthlyTokens{}}
	for _, m := range monthly {
		b.monthly[m.UserID] = m
	}
	for _, f := range flows {
		x := b.fig(f.ManagerID)
		x.leftMT += f.AmountMT
		switch f.Type {
		case store.TeamMonthly:
			x.monthlyMT += f.AmountMT
			x.maxMonthlyID = max(x.maxMonthlyID, f.MaxID)
		case store.TeamGrant:
			x.grantMT += f.AmountMT
		case store.TeamAssignment:
			if f.In {
				x.assignedInMT += f.AmountMT
			} else {
				x.assignedOutMT -= f.AmountMT
			}
		case store.TeamTakeback:
			if f.In {
				x.takenBackInMT += f.AmountMT
			} else {
				x.takenBackOutMT -= f.AmountMT
			}
		case store.TeamExpiry:
			x.expiredMT -= f.AmountMT
			x.maxExpiryID = max(x.maxExpiryID, f.MaxID)
		}
	}
	return b
}

// fig returns the figures of a manager (zero when they have no rows).
func (b teamBook) fig(id int64) *teamFig {
	x, ok := b.figs[id]
	if !ok {
		x = &teamFig{}
		b.figs[id] = x
	}
	return x
}

// monthlyOf is the stored monthly amount and whether one is set.
func (b teamBook) monthlyOf(id int64) (int64, bool) {
	m, ok := b.monthly[id]
	return m.AmountMT, ok
}

type teamTokensPartsView struct {
	Monthly            float64 `json:"monthly_tokens"`
	Granted            float64 `json:"granted_tokens"`
	AssignedToOwner    float64 `json:"assigned_to_owner_tokens"`
	TakenBackFromOwner float64 `json:"taken_back_from_owner_tokens"`
	AssignedByOwner    float64 `json:"assigned_by_owner_tokens"`
	TakenBackByOwner   float64 `json:"taken_back_by_owner_tokens"`
	Expired            float64 `json:"expired_tokens"`
}

// teamTokensView is TeamTokens: a manager's team tokens with the parts that
// add up to left_tokens (UX §3.1).
type teamTokensView struct {
	Left        float64             `json:"left_tokens"`
	MonthlySet  bool                `json:"monthly_set"`
	MonthlyNext float64             `json:"monthly_next_tokens"`
	RefillAt    string              `json:"refill_at"`
	Parts       teamTokensPartsView `json:"parts"`
}

func (b teamBook) tokensView(id int64, refillAt time.Time) teamTokensView {
	f := b.fig(id)
	amount, set := b.monthlyOf(id)
	return teamTokensView{Left: tokens(f.leftMT), MonthlySet: set, MonthlyNext: tokens(amount), RefillAt: ts(refillAt),
		Parts: teamTokensPartsView{Monthly: tokens(f.monthlyMT), Granted: tokens(f.grantMT),
			AssignedToOwner: tokens(f.assignedInMT), TakenBackFromOwner: tokens(f.takenBackOutMT),
			AssignedByOwner: tokens(f.assignedOutMT), TakenBackByOwner: tokens(f.takenBackInMT), Expired: tokens(f.expiredMT)}}
}

// forest is the reporting lines as parent and child maps.
type forest struct {
	parent   map[int64]int64
	children map[int64][]int64
}

func newForest(lines []store.ReportingLine) forest {
	f := forest{parent: map[int64]int64{}, children: map[int64][]int64{}}
	for _, l := range lines {
		f.parent[l.UserID] = l.ManagerID
		f.children[l.ManagerID] = append(f.children[l.ManagerID], l.UserID)
	}
	return f
}

// memberCount is the size of team(id): everyone below id at any depth. A
// cycle planted by hand is walked once.
func (f forest) memberCount(id int64) int {
	seen := map[int64]bool{id: true}
	stack := append([]int64(nil), f.children[id]...)
	n := 0
	for len(stack) > 0 {
		x := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if seen[x] {
			continue
		}
		seen[x] = true
		n++
		stack = append(stack, f.children[x]...)
	}
	return n
}

// teamState is what the AdminUser view needs of teams: every reporting line,
// the team figures of every manager in the period and the names of the
// managers the listed users report to.
type teamState struct {
	forest   forest
	book     teamBook
	names    map[int64]string
	refillAt time.Time
}

// loadTeamState reads the team data of the AdminUser view in a constant
// number of statements (three, plus one per listed user whose manager is not
// among users, which only the single-user responses have).
func (a *API) loadTeamState(ctx context.Context, period string, users []store.User) (*teamState, error) {
	st := a.d.Store
	lines, err := st.ListReportingLines(ctx)
	if err != nil {
		return nil, err
	}
	flows, err := st.TeamLedgerFlows(ctx, period, nil)
	if err != nil {
		return nil, err
	}
	monthly, err := st.ListMonthlyTokens(ctx, nil)
	if err != nil {
		return nil, err
	}
	t := &teamState{forest: newForest(lines), book: newTeamBook(flows, monthly), names: map[int64]string{},
		refillAt: ledger.NextBoundary(a.d.Clock.Now(), a.d.Location)}
	for _, u := range users {
		t.names[u.ID] = userDisplayName(u)
	}
	for _, u := range users {
		m, ok := t.forest.parent[u.ID]
		if !ok {
			continue
		}
		if _, known := t.names[m]; !known {
			mu, err := st.GetUser(ctx, m)
			if err != nil {
				return nil, err
			}
			t.names[m] = userDisplayName(mu)
		}
	}
	return t, nil
}

func (t *teamState) managerOf(id int64) *userRefView {
	m, ok := t.forest.parent[id]
	if !ok {
		return nil
	}
	return &userRefView{ID: m, DisplayName: t.names[m]}
}

// adminUserTeam is AdminUser.team: a manager's team figures for the Users
// page (Team column, Grant panel, the T6 confirmation).
type adminUserTeam struct {
	Left              float64 `json:"left_tokens"`
	MonthlySet        bool    `json:"monthly_set"`
	Monthly           float64 `json:"monthly_tokens"`
	MonthlyNext       float64 `json:"monthly_next_tokens"`
	CreditsNowIfSaved bool    `json:"credits_now_if_saved"`
	DirectReportCount int     `json:"direct_report_count"`
	MemberCount       int     `json:"member_count"`
}

func (t *teamState) userTeam(id int64) *adminUserTeam {
	f := t.book.fig(id)
	amount, set := t.book.monthlyOf(id)
	return &adminUserTeam{Left: tokens(f.leftMT), MonthlySet: set, Monthly: tokens(f.monthlyMT), MonthlyNext: tokens(amount),
		CreditsNowIfSaved: f.creditsNow(), DirectReportCount: len(t.forest.children[id]), MemberCount: t.forest.memberCount(id)}
}

// ---- GET /api/v1/team ----

type takeBackView struct {
	Max        *float64 `json:"max_tokens"`
	ReasonCode *string  `json:"reason_code"`
}

type takeBackPairView struct {
	Own  takeBackView `json:"own"`
	Team takeBackView `json:"team"`
}

type dayHighView struct {
	Date   string  `json:"date"`
	Tokens float64 `json:"tokens"`
}

type memberDaysView struct {
	Debited []float64    `json:"debited_tokens"`
	Average float64      `json:"average_tokens"`
	Highest *dayHighView `json:"highest"`
	Total   float64      `json:"total_tokens"`
}

// memberBurnView is TeamMember.team_burn: what everyone below a member burns
// now, at every level, the member not counted. It is the per-row form of
// cards.burn_per_hour_tokens (the same hourly metering cost, summed in
// milli-tokens and converted once).
type memberBurnView struct {
	BurnPerHour   float64 `json:"burn_per_hour_tokens"`
	PeopleBurning int     `json:"people_burning"`
	TotalPerHour  float64 `json:"total_burn_per_hour_tokens"`
}

type memberTeamView struct {
	Left              float64 `json:"left_tokens"`
	MonthlySet        bool    `json:"monthly_set"`
	Monthly           float64 `json:"monthly_tokens"`
	MonthlyNext       float64 `json:"monthly_next_tokens"`
	DirectReportCount int     `json:"direct_report_count"`
	MemberCount       int     `json:"member_count"`
	YouAssignedNet    float64 `json:"you_assigned_net_tokens"`
}

// hiddenManagerName stands for any manager outside the viewer's view (V3): the
// viewer, their tree and the managers above them are named, nobody else.
const hiddenManagerName = "Another manager"

type actorTokensView struct {
	ActorID     int64   `json:"actor_id,omitempty"`
	DisplayName string  `json:"display_name"`
	Tokens      float64 `json:"tokens"`
}

type memberMonthView struct {
	Allowance         float64           `json:"allowance_tokens"`
	Granted           float64           `json:"granted_tokens"`
	AssignedToThem    []actorTokensView `json:"assigned_to_them"`
	TakenBackFromThem []actorTokensView `json:"taken_back_from_them"`
	YouAssigned       float64           `json:"you_assigned_tokens"`
	YouTookBack       float64           `json:"you_took_back_tokens"`
}

type teamMemberView struct {
	ID                int64            `json:"id"`
	DisplayName       string           `json:"display_name"`
	Email             string           `json:"email"`
	ManagerID         int64            `json:"manager_id"`
	Depth             int              `json:"depth"`
	Roles             []string         `json:"roles"`
	HasOwnTokens      bool             `json:"has_own_tokens"`
	IsManager         bool             `json:"is_manager"`
	HasNoRole         bool             `json:"has_no_role"`
	TokensLeft        *float64         `json:"tokens_left"`
	Overdrawn         bool             `json:"overdrawn"`
	BurnPerHour       float64          `json:"burn_per_hour_tokens"`
	Burning           []burningJSON    `json:"burning"`
	Projection        string           `json:"projection"`
	ProjectedRunoutAt *string          `json:"projected_runout_at"`
	Days              memberDaysView   `json:"days"`
	Team              *memberTeamView  `json:"team"`
	TeamBurn          *memberBurnView  `json:"team_burn"`
	ThisMonth         memberMonthView  `json:"this_month"`
	TakeBack          takeBackPairView `json:"take_back"`
	sortName          string
}

type subTeamView struct {
	ID          int64  `json:"id"`
	DisplayName string `json:"display_name"`
	MemberCount int    `json:"member_count"`
}

type teamCardsView struct {
	BurnPerHour       float64       `json:"burn_per_hour_tokens"`
	PeopleHolding     int           `json:"people_holding"`
	SetupsHeld        int           `json:"setups_held"`
	MemberCount       int           `json:"member_count"`
	DirectReportCount int           `json:"direct_report_count"`
	SubTeams          []subTeamView `json:"sub_teams"`
}

type teamViewerView struct {
	Manager      *userRefView `json:"manager"`
	HasOwnTokens bool         `json:"has_own_tokens"`
}

type teamView struct {
	Period       string           `json:"period"`
	PeriodEndsAt string           `json:"period_ends_at"`
	Dates        []string         `json:"dates"`
	TakeBackMode string           `json:"take_back_mode"`
	Viewer       teamViewerView   `json:"viewer"`
	TeamTokens   teamTokensView   `json:"team_tokens"`
	Cards        teamCardsView    `json:"cards"`
	Members      []teamMemberView `json:"members"`
}

// transferBook is a period's transfers to a set of members, grouped.
type transferBook map[transferKey]store.TransferSum

type transferKey struct {
	user, manager   int64
	kind, direction string
}

func newTransferBook(sums []store.TransferSum) transferBook {
	b := transferBook{}
	for _, s := range sums {
		b[transferKey{s.UserID, s.ManagerID, s.Kind, s.Direction}] = s
	}
	return b
}

// net is net(M, U, kind) and whether M assigned anything of the kind to U.
func (b transferBook) net(manager, user int64, kind string) (int64, bool) {
	in := b[transferKey{user, manager, kind, store.TransferAssignment}]
	out := b[transferKey{user, manager, kind, store.TransferTakeback}]
	return in.AmountMT - out.AmountMT, in.Count > 0
}

// periodDays are the local days of period up to and including today (the
// whole month for a past period).
func periodDays(period string, now time.Time, loc *time.Location) []store.DayRange {
	year, month, err := ledger.ParsePeriod(period)
	if err != nil {
		return nil
	}
	last := time.Date(year, month+1, 0, 0, 0, 0, 0, loc).Day()
	if ledger.PeriodOf(now, loc) == period {
		last = now.In(loc).Day()
	}
	out := make([]store.DayRange, 0, last)
	for d := 1; d <= last; d++ {
		s := time.Date(year, month, d, 0, 0, 0, 0, loc)
		out = append(out, store.DayRange{Day: s.Format("2006-01-02"), Start: s, End: time.Date(year, month, d+1, 0, 0, 0, 0, loc)})
	}
	return out
}

// getTeam is GET /api/v1/team (MGR-9, MGR-10, V1, V2): the caller's team at
// any depth with every figure My team shows. It runs a constant number of
// statements however big the team is, outside a transaction (a write
// transaction would take the write lock and serialise the page with the
// collector); figures may come from slightly different instants, which is
// display only, because every write re-checks.
func (a *API) getTeam(w http.ResponseWriter, r *http.Request) {
	u, ok := userCaller(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	if a.d.Ledger != nil {
		if err := a.d.Ledger.EnsureRolledOver(ctx); err != nil {
			a.writeError(w, r, err)
			return
		}
	}
	v, err := a.teamView(ctx, u)
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func (a *API) teamView(ctx context.Context, viewer *auth.User) (teamView, error) {
	st := a.d.Store
	s, err := a.loadAdminState(ctx, noLedgerStats, "")
	if err != nil {
		return teamView{}, err
	}
	loc := a.d.Location
	period, now := s.period, s.now
	refill := ledger.NextBoundary(now, loc)
	rows, err := st.TeamDown(ctx, viewer.ID)
	if err != nil {
		return teamView{}, err
	}
	all, err := st.ListUsers(ctx, "")
	if err != nil {
		return teamView{}, err
	}
	users := make(map[int64]store.User, len(all))
	for _, x := range all {
		users[x.ID] = x
	}
	// The members, each once (a cycle planted by hand may repeat rows), never
	// the viewer.
	type member struct {
		row   store.TeamRow
		user  store.User
		roles []string
	}
	members := map[int64]*member{}
	var ids []int64
	children := map[int64][]int64{}
	for _, row := range rows {
		if row.UserID == viewer.ID || members[row.UserID] != nil {
			continue
		}
		mu, ok := users[row.UserID]
		if !ok {
			continue
		}
		roles := s.roles[row.UserID]
		if roles == nil {
			roles = []string{}
		}
		members[row.UserID] = &member{row: row, user: mu, roles: roles}
		ids = append(ids, row.UserID)
		children[row.ManagerID] = append(children[row.ManagerID], row.UserID)
	}
	managerIDs := []int64{viewer.ID}
	for _, id := range ids {
		if store.HasRole(members[id].roles, store.RoleManager) {
			managerIDs = append(managerIDs, id)
		}
	}
	typeSums, err := st.LedgerTypeSums(ctx, period, ids)
	if err != nil {
		return teamView{}, err
	}
	sums := map[int64]map[string]int64{}
	for _, x := range typeSums {
		if sums[x.UserID] == nil {
			sums[x.UserID] = map[string]int64{}
		}
		sums[x.UserID][x.Type] += x.AmountMT
	}
	burn24, err := st.SumDebitsSinceByUser(ctx, ids, now.Add(-24*time.Hour))
	if err != nil {
		return teamView{}, err
	}
	days := periodDays(period, now, loc)
	daily, err := st.DailyLedgerDebits(ctx, period, days, ids)
	if err != nil {
		return teamView{}, err
	}
	perDay := map[int64]map[string]int64{}
	for _, d := range daily {
		if perDay[d.UserID] == nil {
			perDay[d.UserID] = map[string]int64{}
		}
		perDay[d.UserID][d.Day] += d.DebitMT
	}
	flows, err := st.TeamLedgerFlows(ctx, period, managerIDs)
	if err != nil {
		return teamView{}, err
	}
	monthly, err := st.ListMonthlyTokens(ctx, managerIDs)
	if err != nil {
		return teamView{}, err
	}
	book := newTeamBook(flows, monthly)
	tsums, err := st.TransferSums(ctx, period, ids)
	if err != nil {
		return teamView{}, err
	}
	transfers := newTransferBook(tsums)
	liveSums, err := st.TransferLiveSums(ctx, period, ids)
	if err != nil {
		return teamView{}, err
	}
	live := newTransferBook(liveSums)
	mgrs, err := settings.LoadManagers(ctx, st)
	if err != nil {
		return teamView{}, err
	}
	mode := mgrs.TakeBack
	var viewerManager *userRefView
	if line, err := st.GetReportingLine(ctx, viewer.ID); err == nil {
		viewerManager = &userRefView{ID: line.ManagerID, DisplayName: userDisplayName(users[line.ManagerID])}
	} else if !errors.Is(err, store.ErrNotFound) {
		return teamView{}, err
	}

	dates := make([]string, len(days))
	for i, d := range days {
		dates[i] = d.Day
	}
	countBelow := func(id int64) int {
		n, stack, seen := 0, append([]int64(nil), children[id]...), map[int64]bool{}
		for len(stack) > 0 {
			x := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			if seen[x] {
				continue
			}
			seen[x] = true
			n++
			stack = append(stack, children[x]...)
		}
		return n
	}
	nameOf := func(id int64) string { return userDisplayName(users[id]) }
	chainUp, err := st.ChainUp(ctx, viewer.ID)
	if err != nil {
		return teamView{}, err
	}
	seeAs := teamSight(viewer.ID, ids, chainUp)
	actorList := func(id int64, direction string) []actorTokensView {
		out := []actorTokensView{}
		var hiddenMT int64
		for k, x := range transfers {
			if k.user == id && k.kind == store.KindOwn && k.direction == direction && x.AmountMT != 0 {
				if !seeAs(k.manager) {
					hiddenMT += x.AmountMT
					continue
				}
				out = append(out, actorTokensView{ActorID: k.manager, DisplayName: nameOf(k.manager), Tokens: tokens(x.AmountMT)})
			}
		}
		if hiddenMT != 0 {
			out = append(out, actorTokensView{DisplayName: hiddenManagerName, Tokens: tokens(hiddenMT)})
		}
		sort.Slice(out, func(i, j int) bool {
			if out[i].Tokens != out[j].Tokens {
				return out[i].Tokens > out[j].Tokens
			}
			return out[i].ActorID < out[j].ActorID
		})
		return out
	}
	takeBack := func(kind ledger.Kind, net int64, assigned bool, balOrLeft int64) takeBackView {
		m := ledger.TakeBackMax(kind, mode, net, balOrLeft)
		mt := tokens(m)
		return takeBackView{Max: &mt, ReasonCode: nullIfEmpty(ledger.TakeBackReason(kind, mode, assigned, net, balOrLeft))}
	}

	view := teamView{Period: period, PeriodEndsAt: ts(refill), Dates: dates, TakeBackMode: string(mode),
		Viewer:     teamViewerView{Manager: viewerManager, HasOwnTokens: hasOwnTokens(viewer.User, viewer.Roles)},
		TeamTokens: book.tokensView(viewer.ID, refill),
		Cards:      teamCardsView{SubTeams: []subTeamView{}, MemberCount: len(ids), DirectReportCount: len(children[viewer.ID])},
		Members:    make([]teamMemberView, 0, len(ids))}
	var cardBurn int64
	burnMT := map[int64]int64{}
	views := map[int64]teamMemberView{}
	for _, id := range ids {
		m := members[id]
		mv := teamMemberView{ID: id, DisplayName: userDisplayName(m.user), Email: m.user.Email, ManagerID: m.row.ManagerID,
			Depth: m.row.Depth, Roles: m.roles, HasOwnTokens: hasOwnTokens(m.user, m.roles),
			IsManager: store.HasRole(m.roles, store.RoleManager), HasNoRole: len(m.roles) == 0,
			Burning: []burningJSON{}, Projection: projectionNotBurning}
		mv.sortName = strings.ToLower(mv.DisplayName)
		// Burning now: the member's metering holds (as GET /api/v1/me).
		var ownMT int64
		for _, h := range s.holdsByUser[id] {
			if h.MeteringStartedAt == nil {
				continue
			}
			x := s.setups[h.SetupID]
			ls, sampled := s.samples[h.ID]
			sw := activeWeight(s.resolve(x), ls, sampled)
			hmt := metering.HourlyCostMT(sw.weight, s.multiplier)
			ownMT += hmt
			mv.Burning = append(mv.Burning, burningJSON{HoldID: h.ID, SetupID: h.SetupID, SetupName: x.Name,
				Weight: sw.weight, WeightSource: *sw.source, Multiplier: s.multiplier, TokensHour: tokens(hmt)})
		}
		mv.BurnPerHour = tokens(ownMT)
		burnMT[id] = ownMT
		cardBurn += ownMT
		if n := len(s.holdsByUser[id]); n > 0 {
			view.Cards.PeopleHolding++
			view.Cards.SetupsHeld += n
		}
		var balance int64
		for _, x := range sums[id] {
			balance += x
		}
		if mv.HasOwnTokens {
			b := tokens(balance)
			mv.TokensLeft, mv.Overdrawn = &b, balance <= 0
			if at, ok := metering.ProjectedRunOut(balance, burn24[id], now); ok {
				if at.Before(refill) {
					mv.Projection, mv.ProjectedRunoutAt = projectionDate, tsPtr(&at)
				} else {
					mv.Projection = projectionNotThisMonth
				}
			}
		}
		// Tokens per day, aligned with dates.
		mv.Days = memberDaysView{Debited: make([]float64, len(days))}
		var total int64
		for i, d := range days {
			mt := perDay[id][d.Day]
			total += mt
			mv.Days.Debited[i] = tokens(mt)
			if mt > 0 && (mv.Days.Highest == nil || tokens(mt) > mv.Days.Highest.Tokens) {
				mv.Days.Highest = &dayHighView{Date: d.Day, Tokens: tokens(mt)}
			}
		}
		mv.Days.Total = tokens(total)
		if len(days) > 0 {
			mv.Days.Average = tokens(total / int64(len(days)))
		}
		// This month.
		youIn, youOut := int64(0), int64(0)
		for _, kind := range []string{store.KindOwn, store.KindTeam} {
			youIn += transfers[transferKey{id, viewer.ID, kind, store.TransferAssignment}].AmountMT
			youOut += transfers[transferKey{id, viewer.ID, kind, store.TransferTakeback}].AmountMT
		}
		mv.ThisMonth = memberMonthView{Allowance: tokens(sums[id][string(ledger.TypeAllowance)]),
			Granted: tokens(sums[id][string(ledger.TypeGrant)]), AssignedToThem: actorList(id, store.TransferAssignment),
			TakenBackFromThem: actorList(id, store.TransferTakeback), YouAssigned: tokens(youIn), YouTookBack: tokens(youOut)}
		// What the viewer can take back now (section 5).
		if mv.HasOwnTokens {
			net, assigned := live.net(viewer.ID, id, store.KindOwn)
			mv.TakeBack.Own = takeBack(ledger.KindOwn, net, assigned, balance)
		}
		if mv.IsManager {
			f := book.fig(id)
			net, assigned := live.net(viewer.ID, id, store.KindTeam)
			mv.TakeBack.Team = takeBack(ledger.KindTeam, net, assigned, f.leftMT)
			amount, set := book.monthlyOf(id)
			mv.Team = &memberTeamView{Left: tokens(f.leftMT), MonthlySet: set, Monthly: tokens(f.monthlyMT),
				MonthlyNext: tokens(amount), DirectReportCount: len(children[id]), MemberCount: countBelow(id),
				YouAssignedNet: tokens(net)}
		}
		views[id] = mv
	}
	view.Cards.BurnPerHour = tokens(cardBurn)
	// Each member's team burn: everyone below them, from the burn already summed.
	for _, id := range ids {
		if len(children[id]) == 0 {
			continue
		}
		var teamMT int64
		burning := 0
		stack, seen := append([]int64(nil), children[id]...), map[int64]bool{id: true}
		for len(stack) > 0 {
			x := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			if seen[x] {
				continue
			}
			seen[x] = true
			teamMT += burnMT[x]
			if burnMT[x] > 0 {
				burning++
			}
			stack = append(stack, children[x]...)
		}
		mv := views[id]
		mv.TeamBurn = &memberBurnView{BurnPerHour: tokens(teamMT), PeopleBurning: burning, TotalPerHour: tokens(burnMT[id] + teamMT)}
		views[id] = mv
	}
	// "By manager" order: depth first from the viewer; at each level the
	// managers first, then the others, each by display name ignoring case.
	order := func(list []int64) []int64 {
		out := append([]int64(nil), list...)
		sort.SliceStable(out, func(i, j int) bool {
			x, y := views[out[i]], views[out[j]]
			if x.IsManager != y.IsManager {
				return x.IsManager
			}
			if x.sortName != y.sortName {
				return x.sortName < y.sortName
			}
			return x.ID < y.ID
		})
		return out
	}
	placed := map[int64]bool{}
	var walk func(id int64)
	walk = func(id int64) {
		for _, c := range order(children[id]) {
			if placed[c] {
				continue
			}
			placed[c] = true
			view.Members = append(view.Members, views[c])
			walk(c)
		}
	}
	walk(viewer.ID)
	for _, c := range order(children[viewer.ID]) {
		if views[c].IsManager {
			view.Cards.SubTeams = append(view.Cards.SubTeams, subTeamView{ID: c, DisplayName: views[c].DisplayName, MemberCount: countBelow(c)})
		}
	}
	return view, nil
}

// ---- team token ledger (GET /api/v1/team/ledger, GET /api/v1/admin/teams/{id}/ledger) ----

// teamLedgerEntryView is TeamLedgerEntry. direction and expiry_cause are
// explicit so the UI never infers meaning from the sign of an amount:
// direction says whether the owner's team tokens rose (in) or fell (out),
// expiry_cause tells a month-end expiry from one at role removal (T6).
type teamLedgerEntryView struct {
	ID           int64                `json:"id"`
	CreatedAt    string               `json:"created_at"`
	Period       string               `json:"period"`
	Type         string               `json:"type"`
	Direction    string               `json:"direction"`
	ExpiryCause  *string              `json:"expiry_cause"`
	Amount       float64              `json:"amount_tokens"`
	BalanceAfter float64              `json:"balance_after_tokens"`
	Counterpart  *teamCounterpartView `json:"counterpart"`
	Kind         *string              `json:"kind"`
	ActorName    *string              `json:"actor_name"`
	Reason       *string              `json:"reason"`
	FirstAmount  bool                 `json:"first_amount"`
	EntryCount   int                  `json:"entry_count"`
}

// Team ledger directions and expiry causes.
const (
	teamDirIn            = "in"
	teamDirOut           = "out"
	expiryCauseMonthEnd  = "month_end"
	expiryCauseRoleRemov = "role_removed"
)

type teamViewEntry struct {
	row         store.TeamLedgerEntry
	amountMT    int64
	count       int
	merged      bool
	balance     int64
	counterpart int64 // 0: none
	kind        string
	direction   string
}

// teamLedgerView builds the entries of a team ledger view in id order with
// their running balances. Rows of amount 0 (the marker expiry written when the
// manager role is removed with nothing left) are left out: they change
// nothing. With rollup=day the entries of one type, direction, counterpart,
// kind and local day are merged at the position of the newest.
func teamLedgerView(rows []store.TeamLedgerEntry, transfers map[int64]store.Transfer, owner int64, rollup string, loc *time.Location) []teamViewEntry {
	type key struct {
		typ, dir, kind, day string
		counterpart         int64
	}
	out := make([]teamViewEntry, 0, len(rows))
	group := map[key]int{}
	for _, e := range rows {
		if e.AmountMT == 0 {
			continue
		}
		ve := teamViewEntry{row: e, amountMT: e.AmountMT, count: 1, direction: teamDirOut}
		if e.AmountMT > 0 {
			ve.direction = teamDirIn
		}
		if e.TransferID != nil {
			if tr, ok := transfers[*e.TransferID]; ok {
				ve.kind = tr.Kind
				ve.counterpart = tr.UserID
				if tr.UserID == owner {
					ve.counterpart = tr.ManagerID
				}
			}
		}
		if rollup == ledgerRollupDay {
			k := key{e.Type, ve.direction, ve.kind, e.CreatedAt.In(loc).Format("2006-01-02"), ve.counterpart}
			if i, ok := group[k]; ok {
				g := &out[i]
				g.row, g.amountMT, g.count, g.merged = e, g.amountMT+e.AmountMT, g.count+1, true
				continue
			}
			group[k] = len(out)
		}
		out = append(out, ve)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].row.ID < out[j].row.ID })
	var running int64
	for i := range out {
		running += out[i].amountMT
		out[i].balance = running
	}
	return out
}

// withCurrent merges the current period into a newest-first period list.
func withCurrent(ps []string, current string) []string {
	out := make([]string, 0, len(ps)+1)
	has := false
	for _, p := range ps {
		has = has || p == current
	}
	if !has {
		out = append(out, current)
	}
	out = append(out, ps...)
	sort.SliceStable(out, func(i, j int) bool { return out[i] > out[j] })
	return out
}

// teamSight reports who a manager may be shown by name (V3): themselves, the
// people in their tree and the managers above them in their own chain.
func teamSight(viewer int64, tree, chainUp []int64) func(int64) bool {
	seen := map[int64]bool{viewer: true}
	for _, id := range tree {
		seen[id] = true
	}
	for _, id := range chainUp {
		seen[id] = true
	}
	return func(id int64) bool { return seen[id] }
}

// teamCounterpartView is a ledger entry's other person; a manager outside the
// viewer's view has no id and the name hiddenManagerName.
type teamCounterpartView struct {
	ID          int64  `json:"id,omitempty"`
	DisplayName string `json:"display_name"`
}

// writeTeamLedger answers a team ledger page for the owner's team tokens,
// shaped and paged like GET /api/v1/me/ledger.
//
// A nil sees names everyone (the admin routes); otherwise the people of a
// transfer it does not name are shown as hiddenManagerName (V3).
func (a *API) writeTeamLedger(w http.ResponseWriter, r *http.Request, owner int64, sees func(int64) bool) {
	current := ledger.PeriodOf(a.d.Clock.Now(), a.d.Location)
	period, ok := periodParam(w, r, current)
	if !ok {
		return
	}
	lq, ok := parseLedgerQuery(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	st := a.d.Store
	rows, err := st.ListTeamLedger(ctx, owner, period)
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	ps, err := st.TeamLedgerPeriods(ctx, owner)
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	trs, err := st.ListTransfers(ctx, period)
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	transfers := make(map[int64]store.Transfer, len(trs))
	for _, t := range trs {
		transfers[t.ID] = t
	}
	all, err := st.ListUsers(ctx, "")
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	names := make(map[int64]string, len(all))
	for _, u := range all {
		names[u.ID] = userDisplayName(u)
	}
	view := teamLedgerView(rows, transfers, owner, lq.rollup, a.d.Location)
	end := len(view)
	if lq.cursor > 0 {
		end = sort.Search(len(view), func(i int) bool { return view[i].row.ID >= lq.cursor })
	}
	begin := 0
	var next *string
	if lq.limit > 0 && end > lq.limit {
		begin = end - lq.limit
		c := strconv.FormatInt(view[begin].row.ID, 10)
		next = &c
	}
	entries := make([]teamLedgerEntryView, 0, end-begin)
	for i := end - 1; i >= begin; i-- {
		ve := view[i]
		e := ve.row
		v := teamLedgerEntryView{ID: e.ID, CreatedAt: ts(e.CreatedAt), Period: e.Period, Type: e.Type, Direction: ve.direction,
			Amount: tokens(ve.amountMT), BalanceAfter: tokens(ve.balance), Kind: nullIfEmpty(ve.kind), EntryCount: ve.count,
			FirstAmount: e.Type == store.TeamMonthly && e.ActorID != nil}
		if e.Type == store.TeamExpiry {
			cause := expiryCauseMonthEnd
			if e.Reason == ledger.RoleRemovedReason {
				cause = expiryCauseRoleRemov
			}
			v.ExpiryCause = &cause
		}
		if ve.counterpart != 0 {
			if sees == nil || sees(ve.counterpart) {
				v.Counterpart = &teamCounterpartView{ID: ve.counterpart, DisplayName: names[ve.counterpart]}
			} else {
				v.Counterpart = &teamCounterpartView{DisplayName: hiddenManagerName}
			}
		}
		if !ve.merged {
			v.Reason = nullIfEmpty(e.Reason)
			if e.ActorID != nil {
				v.ActorName = nullIfEmpty(names[*e.ActorID])
				// The actor of a transfer is one of its two people; an admin's
				// grant or role removal keeps its name.
				if sees != nil && e.TransferID != nil && !sees(*e.ActorID) {
					v.ActorName = nullIfEmpty(hiddenManagerName)
				}
			}
		}
		entries = append(entries, v)
	}
	writeJSON(w, http.StatusOK, map[string]any{"period": period, "available_periods": withCurrent(ps, current),
		"entries": entries, "next_cursor": next})
}

// listTeamLedger is GET /api/v1/team/ledger: the caller's own team tokens.
func (a *API) listTeamLedger(w http.ResponseWriter, r *http.Request) {
	u, ok := userCaller(w, r)
	if !ok {
		return
	}
	st := a.d.Store
	rows, err := st.TeamDown(r.Context(), u.ID)
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	chain, err := st.ChainUp(r.Context(), u.ID)
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	tree := make([]int64, 0, len(rows))
	for _, row := range rows {
		tree = append(tree, row.UserID)
	}
	a.writeTeamLedger(w, r, u.ID, teamSight(u.ID, tree, chain))
}

// listAdminTeamLedger is GET /api/v1/admin/teams/{id}/ledger: any user's team
// tokens (a former manager's history included); 404 for an unknown user.
func (a *API) listAdminTeamLedger(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if _, err := a.d.Store.GetUser(r.Context(), id); err != nil {
		a.writeError(w, r, err)
		return
	}
	a.writeTeamLedger(w, r, id, nil)
}

// ---- POST /api/v1/team/assignments, /api/v1/team/takebacks ----

type transferView struct {
	ID        int64   `json:"id"`
	Direction string  `json:"direction"`
	Kind      string  `json:"kind"`
	UserID    int64   `json:"user_id"`
	Amount    float64 `json:"amount_tokens"`
	Reason    string  `json:"reason"`
	CreatedAt string  `json:"created_at"`
}

type assignRequest struct {
	UserID *int64   `json:"user_id"`
	Kind   *string  `json:"kind"`
	Amount *float64 `json:"amount_tokens"`
	Reason *string  `json:"reason"`
}

type takebackRequest struct {
	assignRequest
	SeenMode *string `json:"seen_mode"`
}

// parseTransfer validates the shared fields; it writes the 400 itself.
func parseTransfer(w http.ResponseWriter, caller int64, in assignRequest) (int64, ledger.Kind, int64, string, bool) {
	bad := func(field, msg string) (int64, ledger.Kind, int64, string, bool) {
		apierr.WriteField(w, http.StatusBadRequest, apierr.Validation, msg, field)
		return 0, "", 0, "", false
	}
	if in.UserID == nil || *in.UserID <= 0 {
		return bad("user_id", "user_id is required")
	}
	if *in.UserID == caller {
		return bad("user_id", "you cannot assign to or take back from yourself")
	}
	if in.Kind == nil || !ledger.Kind(*in.Kind).Valid() {
		return bad("kind", "kind must be own or team")
	}
	if in.Amount == nil {
		return bad("amount_tokens", "amount_tokens is required")
	}
	mt, err := milliFromTokens(*in.Amount)
	if err != nil {
		return bad("amount_tokens", "amount_tokens is out of range")
	}
	if mt <= 0 {
		return bad("amount_tokens", "amount_tokens must be above zero")
	}
	reason := ""
	if in.Reason != nil {
		reason = *in.Reason
	}
	return *in.UserID, ledger.Kind(*in.Kind), mt, reason, true
}

func writeTransfer(w http.ResponseWriter, t store.Transfer) {
	writeJSON(w, http.StatusCreated, map[string]any{"transfer": transferView{ID: t.ID, Direction: t.Direction, Kind: t.Kind,
		UserID: t.UserID, Amount: tokens(t.AmountMT), Reason: t.Reason, CreatedAt: ts(t.CreatedAt)}})
}

// createTeamAssignment is POST /api/v1/team/assignments (MGR-6, A1-A3): from
// the caller's team tokens to anyone in their team, at any depth. Someone
// outside the team is 404 not_found, whether or not they exist.
func (a *API) createTeamAssignment(w http.ResponseWriter, r *http.Request) {
	u, ok := userCaller(w, r)
	if !ok {
		return
	}
	var body assignRequest
	if !decodeJSON(w, r, &body) {
		return
	}
	target, kind, mt, reason, ok := parseTransfer(w, u.ID, body)
	if !ok {
		return
	}
	if a.d.Ledger == nil {
		a.writeError(w, r, errors.New("api: ledger service is not configured"))
		return
	}
	t, err := a.d.Ledger.Assign(r.Context(), u.ID, target, kind, mt, reason)
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	writeTransfer(w, t)
}

// createTeamTakeback is POST /api/v1/team/takebacks (MGR-7, B1-B7). The reason
// is required. seen_mode is the setting the dialog showed; it is compared for
// own tokens only.
func (a *API) createTeamTakeback(w http.ResponseWriter, r *http.Request) {
	u, ok := userCaller(w, r)
	if !ok {
		return
	}
	var body takebackRequest
	if !decodeJSON(w, r, &body) {
		return
	}
	target, kind, mt, reason, ok := parseTransfer(w, u.ID, body.assignRequest)
	if !ok {
		return
	}
	if strings.TrimSpace(reason) == "" {
		apierr.WriteField(w, http.StatusBadRequest, apierr.Validation, "reason is required", "reason")
		return
	}
	var seen *ledger.Mode
	if body.SeenMode != nil {
		m := ledger.Mode(*body.SeenMode)
		if !m.Valid() {
			apierr.WriteField(w, http.StatusBadRequest, apierr.Validation, "seen_mode must be assigned_only or anything_left", "seen_mode")
			return
		}
		seen = &m
	}
	if a.d.Ledger == nil {
		a.writeError(w, r, errors.New("api: ledger service is not configured"))
		return
	}
	t, err := a.d.Ledger.TakeBack(r.Context(), u.ID, target, kind, mt, reason, seen)
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	writeTransfer(w, t)
}

// ---- GET /api/v1/admin/teams ----

type adminTeamView struct {
	TeamTokens        teamTokensView `json:"team_tokens"`
	MonthlySet        bool           `json:"monthly_set"`
	Monthly           float64        `json:"monthly_tokens"`
	MonthlyNext       float64        `json:"monthly_next_tokens"`
	CreditsNowIfSaved bool           `json:"credits_now_if_saved"`
	DirectReportCount int            `json:"direct_report_count"`
	MemberCount       int            `json:"member_count"`
}

type adminTeamPersonView struct {
	ID          int64          `json:"id"`
	DisplayName string         `json:"display_name"`
	Email       string         `json:"email"`
	Roles       []string       `json:"roles"`
	ManagerID   *int64         `json:"manager_id"`
	HasNoRole   bool           `json:"has_no_role"`
	TokensLeft  *float64       `json:"tokens_left"`
	Overdrawn   bool           `json:"overdrawn"`
	Team        *adminTeamView `json:"team"`
	sortName    string
}

type notInTeamView struct {
	ID          int64    `json:"id"`
	DisplayName string   `json:"display_name"`
	Email       string   `json:"email"`
	Roles       []string `json:"roles"`
	sortName    string
}

type adminTeamsCards struct {
	Managers            int     `json:"managers"`
	ManagersWithMembers int     `json:"managers_with_members"`
	MonthlyThisMonth    float64 `json:"monthly_this_month_tokens"`
	MonthlyNextMonth    float64 `json:"monthly_next_month_tokens"`
	NotInTeam           int     `json:"not_in_team"`
}

// listAdminTeams is GET /api/v1/admin/teams (MGR-2, MGR-4): the whole forest
// in one plain read of the reporting lines, assembled here, with every
// manager's figures. people holds every manager and everyone with a
// manager; not_in_team every active user with a role, outside any team, who
// is not a manager.
func (a *API) listAdminTeams(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if a.d.Ledger != nil {
		if err := a.d.Ledger.EnsureRolledOver(ctx); err != nil {
			a.writeError(w, r, err)
			return
		}
	}
	st := a.d.Store
	now := a.d.Clock.Now()
	period := ledger.PeriodOf(now, a.d.Location)
	refill := ledger.NextBoundary(now, a.d.Location)
	all, err := st.ListUsers(ctx, "")
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	roles, err := st.AllUserRoles(ctx)
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	t, err := a.loadTeamState(ctx, period, all)
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	out := struct {
		Period       string                `json:"period"`
		PeriodEndsAt string                `json:"period_ends_at"`
		Cards        adminTeamsCards       `json:"cards"`
		People       []adminTeamPersonView `json:"people"`
		NotInTeam    []notInTeamView       `json:"not_in_team"`
	}{Period: period, PeriodEndsAt: ts(refill), People: []adminTeamPersonView{}, NotInTeam: []notInTeamView{}}
	for _, u := range all {
		rs := roles[u.ID]
		if rs == nil {
			rs = []string{}
		}
		local := u.AuthSource == store.AuthLocal
		isManager := !local && store.HasRole(rs, store.RoleManager)
		mgr, hasLine := t.forest.parent[u.ID]
		if !isManager && !hasLine {
			if !local && u.Status == store.StatusActive && len(rs) > 0 {
				out.NotInTeam = append(out.NotInTeam, notInTeamView{ID: u.ID, DisplayName: userDisplayName(u), Email: u.Email,
					Roles: rs, sortName: strings.ToLower(userDisplayName(u))})
			}
			continue
		}
		p := adminTeamPersonView{ID: u.ID, DisplayName: userDisplayName(u), Email: u.Email, Roles: rs, HasNoRole: len(rs) == 0,
			sortName: strings.ToLower(userDisplayName(u))}
		if hasLine {
			m := mgr
			p.ManagerID = &m
		}
		if hasOwnTokens(u, rs) {
			b := tokens(u.BalanceMT)
			p.TokensLeft, p.Overdrawn = &b, u.BalanceMT <= 0
		}
		if isManager {
			f := t.book.fig(u.ID)
			amount, set := t.book.monthlyOf(u.ID)
			p.Team = &adminTeamView{TeamTokens: t.book.tokensView(u.ID, refill), MonthlySet: set, Monthly: tokens(f.monthlyMT),
				MonthlyNext: tokens(amount), CreditsNowIfSaved: f.creditsNow(), DirectReportCount: len(t.forest.children[u.ID]),
				MemberCount: t.forest.memberCount(u.ID)}
			out.Cards.Managers++
			if len(t.forest.children[u.ID]) > 0 {
				out.Cards.ManagersWithMembers++
			}
			out.Cards.MonthlyThisMonth += tokens(f.monthlyMT)
			out.Cards.MonthlyNextMonth += tokens(amount)
		}
		out.People = append(out.People, p)
	}
	sort.SliceStable(out.People, func(i, j int) bool {
		if out.People[i].sortName != out.People[j].sortName {
			return out.People[i].sortName < out.People[j].sortName
		}
		return out.People[i].ID < out.People[j].ID
	})
	sort.SliceStable(out.NotInTeam, func(i, j int) bool {
		if out.NotInTeam[i].sortName != out.NotInTeam[j].sortName {
			return out.NotInTeam[i].sortName < out.NotInTeam[j].sortName
		}
		return out.NotInTeam[i].ID < out.NotInTeam[j].ID
	})
	out.Cards.NotInTeam = len(out.NotInTeam)
	writeJSON(w, http.StatusOK, out)
}

// ---- hierarchy writes (admin) ----

// decodeExpected reads a required "id or null" member: absent is an error,
// null is "no manager".
func decodeExpected(raw json.RawMessage) (id *int64, ok bool) {
	if len(raw) == 0 {
		return nil, false
	}
	if string(raw) == "null" {
		return nil, true
	}
	var n int64
	if json.Unmarshal(raw, &n) != nil || n <= 0 {
		return nil, false
	}
	return &n, true
}

func sameManager(a, b *int64) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func idOrNil(p *int64) any {
	if p == nil {
		return nil
	}
	return *p
}

// currentManager is the stored manager of userID, nil for none.
func currentManager(ctx context.Context, tx *store.Tx, userID int64) (*int64, error) {
	l, err := tx.GetReportingLine(ctx, userID)
	if errors.Is(err, store.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &l.ManagerID, nil
}

// placeable is I6: a person placed in a team is active with a role and is not
// the local admin. It returns the refusal message, or "".
func placeable(u store.User, roles []string) string {
	switch {
	case u.AuthSource == store.AuthLocal:
		return "the local admin cannot be placed in a team"
	case u.Status != store.StatusActive:
		return "only an active user can be placed in a team"
	case len(roles) == 0:
		return "a user with no role cannot be placed in a team"
	}
	return ""
}

// checkPlacement runs the walks of "userID reports to managerID" and turns
// their refusals into API errors with details.
func checkPlacement(ctx context.Context, tx *store.Tx, userID, managerID int64, field string) error {
	err := tx.CheckPlacement(ctx, userID, managerID)
	switch {
	case errors.Is(err, store.ErrHierarchyCycle):
		return adminRefuseWith(apierr.HierarchyCycle, "this would make someone report to themselves, directly or through their team",
			field, map[string]any{"user_id": userID, "manager_id": managerID})
	case errors.Is(err, store.ErrHierarchyTooDeep):
		return adminRefuseWith(apierr.HierarchyTooDeep, fmt.Sprintf("teams can be at most %d levels deep", store.MaxChainLength),
			field, map[string]any{"max_depth": store.MaxChainLength})
	}
	return err
}

// requireManager loads the named manager: 404 when unknown, 409
// not_a_manager without the manager role (or for the local admin).
func requireManager(ctx context.Context, tx *store.Tx, id int64) error {
	m, err := tx.GetUser(ctx, id)
	if err != nil {
		return err
	}
	roles, err := tx.GetUserRoles(ctx, id)
	if err != nil {
		return err
	}
	if m.AuthSource == store.AuthLocal || !store.HasRole(roles, store.RoleManager) {
		return adminRefuse(apierr.NotAManager, "that user does not have the manager role")
	}
	return nil
}

// addTeamMembers is POST /api/v1/admin/teams/{id}/members (MGR-2, Add
// people): all or nothing. Each person is checked in request order against
// the lines already written in the same transaction: the expected current
// manager (a stale dialog is 409 conflict and nothing is written), I6, the
// cycle check and the depth cap. Someone already in this team is a no-op.
func (a *API) addTeamMembers(w http.ResponseWriter, r *http.Request) {
	caller, ok := adminCaller(w, r)
	if !ok {
		return
	}
	managerID, ok := pathID(w, r)
	if !ok {
		return
	}
	var body struct {
		People *[]struct {
			UserID   *int64          `json:"user_id"`
			Expected json.RawMessage `json:"expected_manager_id"`
		} `json:"people"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	if body.People == nil || len(*body.People) == 0 || len(*body.People) > 200 {
		apierr.WriteField(w, http.StatusBadRequest, apierr.Validation, "people must list 1 to 200 entries", "people")
		return
	}
	type entry struct {
		user     int64
		expected *int64
	}
	entries := make([]entry, len(*body.People))
	seen := map[int64]bool{}
	for i, p := range *body.People {
		if p.UserID == nil || *p.UserID <= 0 {
			apierr.WriteField(w, http.StatusBadRequest, apierr.Validation, "user_id is required", fmt.Sprintf("people[%d].user_id", i))
			return
		}
		if seen[*p.UserID] {
			apierr.WriteField(w, http.StatusBadRequest, apierr.Validation, "a person is listed twice", fmt.Sprintf("people[%d].user_id", i))
			return
		}
		seen[*p.UserID] = true
		exp, ok := decodeExpected(p.Expected)
		if !ok {
			apierr.WriteField(w, http.StatusBadRequest, apierr.Validation,
				"expected_manager_id is required: the manager the dialog showed, or null", fmt.Sprintf("people[%d].expected_manager_id", i))
			return
		}
		entries[i] = entry{*p.UserID, exp}
	}
	ctx := r.Context()
	now := a.d.Clock.Now()
	var added, moved int
	err := a.d.Store.Tx(ctx, func(tx *store.Tx) error {
		added, moved = 0, 0
		if err := requireManager(ctx, tx, managerID); err != nil {
			return err
		}
		for i, e := range entries {
			field := fmt.Sprintf("people[%d].user_id", i)
			u, err := tx.GetUser(ctx, e.user)
			if errors.Is(err, store.ErrNotFound) {
				return adminRefuseWith(apierr.NotFound, "not found", field, nil)
			}
			if err != nil {
				return err
			}
			cur, err := currentManager(ctx, tx, e.user)
			if err != nil {
				return err
			}
			if !sameManager(cur, e.expected) {
				return adminRefuseWith(apierr.Conflict, userDisplayName(u)+" was moved since the list was loaded; nobody was added",
					fmt.Sprintf("people[%d].expected_manager_id", i), map[string]any{"current_manager_id": idOrNil(cur)})
			}
			roles, err := tx.GetUserRoles(ctx, e.user)
			if err != nil {
				return err
			}
			if msg := placeable(u, roles); msg != "" {
				return adminRefuseWith(apierr.Conflict, msg, field, nil)
			}
			if cur != nil && *cur == managerID {
				continue
			}
			if err := checkPlacement(ctx, tx, e.user, managerID, field); err != nil {
				return err
			}
			if err := tx.SetReportingLine(ctx, e.user, managerID, &caller.ID, now); err != nil {
				return err
			}
			if cur == nil {
				added++
			} else {
				moved++
			}
			if err := putAudit(ctx, tx, caller.ID, auditUserManager, targetID("user", e.user),
				map[string]any{"manager_id": idOrNil(cur)}, map[string]any{"manager_id": managerID}, now); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		a.adminFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"added": added, "moved": moved})
}

// setUserManager is PUT /api/v1/admin/users/{id}/manager (MGR-2, Move and
// Remove): manager_id null removes the line. expected_manager_id is the
// manager the dialog showed; a mismatch is 409 conflict and nothing is
// written. Unchanged is 200 with no audit row.
func (a *API) setUserManager(w http.ResponseWriter, r *http.Request) {
	caller, ok := adminCaller(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var body struct {
		ManagerID json.RawMessage `json:"manager_id"`
		Expected  json.RawMessage `json:"expected_manager_id"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	next, ok := decodeExpected(body.ManagerID)
	if !ok {
		apierr.WriteField(w, http.StatusBadRequest, apierr.Validation, "manager_id is required: a user id, or null for no manager", "manager_id")
		return
	}
	expected, ok := decodeExpected(body.Expected)
	if !ok {
		apierr.WriteField(w, http.StatusBadRequest, apierr.Validation,
			"expected_manager_id is required: the manager the dialog showed, or null", "expected_manager_id")
		return
	}
	if next != nil && *next == id {
		apierr.WriteField(w, http.StatusBadRequest, apierr.Validation, "a user cannot report to themselves", "manager_id")
		return
	}
	ctx := r.Context()
	now := a.d.Clock.Now()
	err := a.d.Store.Tx(ctx, func(tx *store.Tx) error {
		u, err := tx.GetUser(ctx, id)
		if err != nil {
			return err
		}
		if auth.IsLocalAdmin(u) {
			return adminRefuse(apierr.LocalAdminProtected, "the local admin cannot be placed in a team")
		}
		cur, err := currentManager(ctx, tx, id)
		if err != nil {
			return err
		}
		if !sameManager(cur, expected) {
			return adminRefuseWith(apierr.Conflict, userDisplayName(u)+" has been moved since the list was loaded",
				"expected_manager_id", map[string]any{"current_manager_id": idOrNil(cur)})
		}
		if sameManager(cur, next) {
			return nil
		}
		if next == nil {
			if _, err := tx.DeleteReportingLine(ctx, id); err != nil {
				return err
			}
		} else {
			if err := requireManager(ctx, tx, *next); err != nil {
				return err
			}
			roles, err := tx.GetUserRoles(ctx, id)
			if err != nil {
				return err
			}
			if msg := placeable(u, roles); msg != "" {
				return adminRefuseWith(apierr.Conflict, msg, "", nil)
			}
			if err := checkPlacement(ctx, tx, id, *next, ""); err != nil {
				return err
			}
			if err := tx.SetReportingLine(ctx, id, *next, &caller.ID, now); err != nil {
				return err
			}
		}
		return putAudit(ctx, tx, caller.ID, auditUserManager, targetID("user", id),
			map[string]any{"manager_id": idOrNil(cur)}, map[string]any{"manager_id": idOrNil(next)}, now)
	})
	if err != nil {
		a.adminFail(w, r, err)
		return
	}
	a.writeUser(w, r, http.StatusOK, id)
}

// setTeamMonthlyTokens is PUT /api/v1/admin/teams/{id}/monthly-tokens (MGR-4,
// T2): the amount every month starts with. The first amount since the user
// last became a manager is also credited at once (credited_now_tokens, and
// applies_from null); any other change applies from the next month start
// (applies_from).
func (a *API) setTeamMonthlyTokens(w http.ResponseWriter, r *http.Request) {
	caller, ok := adminCaller(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var body struct {
		Amount *float64 `json:"amount_tokens"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	if body.Amount == nil {
		apierr.WriteField(w, http.StatusBadRequest, apierr.Validation, "amount_tokens is required", "amount_tokens")
		return
	}
	mt, err := milliFromTokens(*body.Amount)
	if err != nil || mt < 0 {
		apierr.WriteField(w, http.StatusBadRequest, apierr.Validation, "amount_tokens must be zero or more", "amount_tokens")
		return
	}
	if a.d.Ledger == nil {
		a.writeError(w, r, errors.New("api: ledger service is not configured"))
		return
	}
	ctx := r.Context()
	if _, err := a.d.Store.GetUser(ctx, id); err != nil {
		a.writeError(w, r, err)
		return
	}
	res, err := a.d.Ledger.SetMonthlyTokens(ctx, caller.ID, id, mt)
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	flows, err := a.d.Store.TeamLedgerFlows(ctx, res.Period, []int64{id})
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	f := newTeamBook(flows, nil).fig(id)
	var applies *string
	if res.CreditedNowMT == 0 {
		at := ts(ledger.PeriodStart(ledger.NextPeriod(res.Period), a.d.Location))
		applies = &at
	}
	writeJSON(w, http.StatusOK, map[string]any{"credited_now_tokens": tokens(res.CreditedNowMT), "applies_from": applies,
		"monthly_set": true, "monthly_tokens": tokens(f.monthlyMT), "monthly_next_tokens": tokens(res.AmountMT)})
}
