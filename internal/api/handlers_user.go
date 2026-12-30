// SPDX-License-Identifier: MIT

package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/panset/hourglass/internal/api/apierr"
	"github.com/panset/hourglass/internal/auth"
	"github.com/panset/hourglass/internal/holds"
	"github.com/panset/hourglass/internal/ledger"
	"github.com/panset/hourglass/internal/metering"
	"github.com/panset/hourglass/internal/rules"
	"github.com/panset/hourglass/internal/settings"
	"github.com/panset/hourglass/internal/store"
	"github.com/panset/hourglass/internal/weights"
)

// Handlers of the "any role" data routes (HOLD-1, HOLD-2, SET-6, LED-2, UI-6).
// Each runs behind the role middleware chain (role, password guard, CSRF), so
// auth.UserFrom(r.Context()) is an active user with at least one role. Every
// number is computed here or in the service packages (UI-1); the response
// shapes are the schemas of api/openapi.yaml.

// userCaller returns the signed-in user. The middleware guarantees one; a miss is
// answered as 401 rather than a panic.
func userCaller(w http.ResponseWriter, r *http.Request) (*auth.User, bool) {
	u, ok := auth.UserFrom(r.Context())
	if !ok {
		apierr.WriteCode(w, apierr.Unauthenticated, "sign in required")
		return nil, false
	}
	return u, true
}

// ---- GET /api/v1/me ----

type burningJSON struct {
	HoldID    int64   `json:"hold_id"`
	SetupID   int64   `json:"setup_id"`
	SetupName string  `json:"setup_name"`
	Weight    float64 `json:"weight"`
	// WeightSource is where Weight comes from (A3, C2); never null for an
	// active hold.
	WeightSource string  `json:"weight_source"`
	Multiplier   float64 `json:"multiplier"`
	TokensHour   float64 `json:"tokens_per_hour"`
}

type meJSON struct {
	Period            string        `json:"period"`
	PeriodEndsAt      string        `json:"period_ends_at"`
	Balance           *float64      `json:"balance_tokens"`
	Allowance         float64       `json:"allowance_tokens"`
	Granted           float64       `json:"granted_tokens"`
	Carryover         float64       `json:"carryover_tokens"`
	Debited           float64       `json:"debited_tokens"`
	BurnPerHour       float64       `json:"burn_per_hour_tokens"`
	Burning           []burningJSON `json:"burning"`
	Projection        string        `json:"projection"`
	ProjectedRunoutAt *string       `json:"projected_runout_at"`
	HoldCount         int           `json:"hold_count"`
	HoldLimit         int           `json:"hold_limit"`
	Enforcement       bool          `json:"enforcement"`
	Overdrawn         bool          `json:"overdrawn"`
	// CanAcquire and CannotAcquireReason come from holds.AcquireBlock, the rule
	// Acquire itself applies (UI-1): the UI shows them and decides nothing.
	CanAcquire          bool    `json:"can_acquire"`
	CannotAcquireReason *string `json:"cannot_acquire_reason"`
	// Manager roles (MGR-10, MGR-12). HasOwnTokens is false for the local
	// admin and for a user who cannot acquire (manager only), whose balance is
	// then null and allowance 0. The UI treats its absence as an older API.
	HasOwnTokens          bool                `json:"has_own_tokens"`
	AssignedToYou         float64             `json:"assigned_to_you_tokens"`
	TakenBackFromYou      float64             `json:"taken_back_from_you_tokens"`
	Manager               *userRefView        `json:"manager"`
	TeamTokens            *meTeamTokensJSON   `json:"team_tokens"`
	LatestTakeback        *latestTakebackJSON `json:"latest_takeback"`
	ManagerCanTakeBackAll bool                `json:"manager_can_take_back_allowance"`
}

// meTeamTokensJSON is the top bar's second figure for a manager.
type meTeamTokensJSON struct {
	Left float64 `json:"left_tokens"`
}

// latestTakebackJSON is the take-back notice of My usage (V5): the newest
// take-back from the caller this period, while less than takebackNoticeAge old.
type latestTakebackJSON struct {
	ActorName     *string `json:"actor_name"`
	ActorRelation *string `json:"actor_relation"`
	Amount        float64 `json:"amount_tokens"`
	At            string  `json:"at"`
	Reason        *string `json:"reason"`
}

// takebackNoticeAge is how long the take-back notice shows (UX §6.1).
const takebackNoticeAge = 7 * 24 * time.Hour

// Values of actor_relation: where the actor of an assignment or take-back
// stands above the person, against the current reporting lines.
const (
	relDirectManager   = "direct_manager"
	relManagersManager = "managers_manager"
	relHigher          = "higher"
)

// actorRelation places actor on chain (the person's managers, nearest first);
// nil when the actor is not on it (any more).
func actorRelation(chain []int64, actor int64) *string {
	for i, id := range chain {
		if id != actor {
			continue
		}
		rel := relHigher
		switch i {
		case 0:
			rel = relDirectManager
		case 1:
			rel = relManagersManager
		}
		return &rel
	}
	return nil
}

// Projection values of the Me schema.
const (
	projectionDate         = "date"
	projectionNotThisMonth = "not_this_month"
	projectionNotBurning   = "not_burning"
)

// getMe is GET /api/v1/me. Balance and debits come from the ledger sums of
// the current period (LED-2); the burn is weight x current multiplier summed
// over the user's metering holds; the projection is
// metering.ProjectedRunOut over the last 24 hours of debits.
func (a *API) getMe(w http.ResponseWriter, r *http.Request) {
	u, ok := userCaller(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	l, err := a.loadLab(ctx)
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	period := ledger.PeriodOf(l.now, a.d.Location)
	periodEnd := ledger.NextBoundary(l.now, a.d.Location)
	me := meJSON{
		Period:       period,
		PeriodEndsAt: ts(periodEnd),
		Burning:      []burningJSON{},
		Projection:   projectionNotBurning,
		Enforcement:  l.set.Enforcement,
	}
	if auth.IsLocalAdmin(u.User) {
		// No balance, no allowance, cannot hold (LED-1).
		me.CannotAcquireReason = nullIfEmpty(holds.AcquireBlock(true, l.set.Enforcement, 0, 0, 0))
		writeJSON(w, http.StatusOK, me)
		return
	}
	if err := a.meTeamFields(r, u, period, l.now, &me); err != nil {
		a.writeError(w, r, err)
		return
	}
	st := a.d.Store
	sum := func(typ string) int64 {
		n, e := st.SumLedger(ctx, u.ID, period, typ)
		if e != nil && err == nil {
			err = e
		}
		return n
	}
	balance, granted, carry, debits, allowance := sum(""), sum(string(ledger.TypeGrant)), sum(string(ledger.TypeCarryover)),
		sum(string(ledger.TypeDebit)), sum(string(ledger.TypeAllowance))
	burn24, err2 := st.SumDebitsSince(ctx, u.ID, l.now.Add(-24*time.Hour))
	if err == nil {
		err = err2
	}
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	if allowance <= 0 {
		allowance = l.set.DefaultAllowanceMT
	}
	count, err := st.CountActiveHolds(ctx, u.ID)
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	all, err := st.UserHolds(ctx, u.ID)
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	var active []store.Hold
	for _, h := range all {
		if h.ReleasedAt == nil {
			active = append(active, h)
		}
	}
	d, err := a.loadHoldData(ctx, active)
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	var burnMT int64
	for _, h := range active {
		if h.MeteringStartedAt == nil {
			continue
		}
		s := d.setups[h.SetupID]
		sw, err := l.holdWeight(h, s, d)
		if err != nil {
			a.writeError(w, r, err)
			return
		}
		mt := metering.HourlyCostMT(sw.weight, l.mult)
		burnMT += mt
		me.Burning = append(me.Burning, burningJSON{HoldID: h.ID, SetupID: h.SetupID, SetupName: s.Name,
			Weight: sw.weight, WeightSource: *sw.source, Multiplier: l.mult, TokensHour: tokens(mt)})
	}
	b := tokens(balance)
	me.Balance, me.Allowance, me.Granted, me.Carryover, me.Debited = &b, tokens(allowance), tokens(granted), tokens(carry), tokens(-debits)
	me.BurnPerHour = tokens(burnMT)
	me.HoldCount, me.HoldLimit = count, l.set.MaxHoldsPerUser
	me.Overdrawn = balance <= 0
	if reason := holds.AcquireRoleBlock(u.Roles); reason != "" {
		// A user who cannot acquire (manager only) has no own tokens (MGR-12):
		// no balance and no allowance, before the default-allowance fallback
		// above could show one (R10). The rule is the one Acquire applies.
		me.Balance, me.Allowance, me.Overdrawn = nil, 0, false
		me.CanAcquire, me.CannotAcquireReason = false, &reason
		writeJSON(w, http.StatusOK, me)
		return
	}
	me.HasOwnTokens = true
	reason := holds.AcquireBlock(false, l.set.Enforcement, balance, count, l.set.MaxHoldsPerUser)
	me.CanAcquire, me.CannotAcquireReason = reason == "", nullIfEmpty(reason)
	if at, ok := metering.ProjectedRunOut(balance, burn24, l.now); ok {
		if at.Before(periodEnd) {
			me.Projection, me.ProjectedRunoutAt = projectionDate, tsPtr(&at)
		} else {
			me.Projection = projectionNotThisMonth
		}
	}
	writeJSON(w, http.StatusOK, me)
}

// meTeamFields fills the manager-roles fields of GET /api/v1/me for a user
// other than the local admin: the sums of assignments and take-backs this
// period, the manager, the team tokens of a manager, the take-back notice and
// the value-2 line. A constant number of statements.
func (a *API) meTeamFields(r *http.Request, u *auth.User, period string, now time.Time, me *meJSON) error {
	ctx := r.Context()
	st := a.d.Store
	in, err := st.SumLedger(ctx, u.ID, period, string(ledger.TypeAssignment))
	if err != nil {
		return err
	}
	out, err := st.SumLedger(ctx, u.ID, period, string(ledger.TypeTakeback))
	if err != nil {
		return err
	}
	me.AssignedToYou, me.TakenBackFromYou = tokens(in), tokens(-out)
	chain, err := st.ChainUp(ctx, u.ID)
	if err != nil {
		return err
	}
	if len(chain) > 0 {
		m, err := st.GetUser(ctx, chain[0])
		if err != nil {
			return err
		}
		me.Manager = &userRefView{ID: m.ID, DisplayName: userDisplayName(m)}
		mgrs, err := settings.LoadManagers(ctx, st)
		if err != nil {
			return err
		}
		me.ManagerCanTakeBackAll = mgrs.TakeBack == settings.TakeBackAnythingLeft
	}
	if u.HasRole(store.RoleManager) {
		left, err := st.TeamTokensLeft(ctx, u.ID, period)
		if err != nil {
			return err
		}
		me.TeamTokens = &meTeamTokensJSON{Left: tokens(left)}
	}
	e, err := st.LatestLedgerOfType(ctx, u.ID, period, string(ledger.TypeTakeback), now.Add(-takebackNoticeAge))
	switch {
	case err == nil:
		n := &latestTakebackJSON{Amount: tokens(-e.AmountMT), At: ts(e.CreatedAt), Reason: nullIfEmpty(e.Reason)}
		if e.ActorID != nil {
			au, err := st.GetUser(ctx, *e.ActorID)
			if err != nil {
				return err
			}
			n.ActorName = nullIfEmpty(userDisplayName(au))
			n.ActorRelation = actorRelation(chain, *e.ActorID)
		}
		me.LatestTakeback = n
	case !errors.Is(err, store.ErrNotFound):
		return err
	}
	return nil
}

// ---- GET /api/v1/me/holds ----

// listMyHolds is GET /api/v1/me/holds[?state=active|released], newest first.
func (a *API) listMyHolds(w http.ResponseWriter, r *http.Request) {
	u, ok := userCaller(w, r)
	if !ok {
		return
	}
	state := r.URL.Query().Get("state")
	if state != "" && state != "active" && state != "released" {
		apierr.WriteField(w, http.StatusBadRequest, apierr.Validation, "state must be active or released", "state")
		return
	}
	ctx := r.Context()
	rows, err := a.d.Store.UserHolds(ctx, u.ID)
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	var keep []store.Hold
	for _, h := range rows {
		if state == "" || (state == "active") == (h.ReleasedAt == nil) {
			keep = append(keep, h)
		}
	}
	l, err := a.loadLab(ctx)
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	views, err := a.holdViews(ctx, l, keep)
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	access, err := a.d.Deployments.AccessOf(ctx, u.ID)
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	for i := range views {
		if views[i].Active {
			views[i].holdAutomationJSON = holdAutomationOf(access, views[i].ID)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"holds": views})
}

// ---- GET /api/v1/me/ledger ----

type ledgerEntryJSON struct {
	ID           int64    `json:"id"`
	CreatedAt    string   `json:"created_at"`
	Period       string   `json:"period"`
	Type         string   `json:"type"`
	Amount       float64  `json:"amount_tokens"`
	BalanceAfter float64  `json:"balance_after_tokens"`
	Multiplier   *float64 `json:"multiplier"`
	SetupName    *string  `json:"setup_name"`
	HoldID       *int64   `json:"hold_id"`
	ActorName    *string  `json:"actor_name"`
	Reason       *string  `json:"reason"`
	EntryCount   int      `json:"entry_count"`
	// The weights of the polls a debit stands for (C1); null when unknown
	// and for entries that are not debits.
	WeightMin     *float64 `json:"weight_min"`
	WeightMax     *float64 `json:"weight_max"`
	WeightSources []string `json:"weight_sources"`
	// ActorRelation is set on assignment and takeback entries only (MGR-10):
	// where the actor stands above the user now, or null when not on the
	// user's chain of managers. Other entries leave it out, as before.
	ActorRelation json.RawMessage `json:"actor_relation,omitempty"`
}

// Ledger view parameters (design A4).
const (
	ledgerRollupDay = "day"
	ledgerMaxLimit  = 200
)

// ledgerQuery is the parsed rollup, limit and cursor of GET /api/v1/me/ledger.
// A zero limit means no paging; a zero cursor means the first page.
type ledgerQuery struct {
	rollup string
	limit  int
	cursor int64
}

// ledgerCursor is the encoding of next_cursor: the decimal id of the last
// entry of the page, so a cursor means "entries of this view whose id is
// lower than this". Clients treat it as opaque.
var ledgerCursor = regexp.MustCompile(`^[1-9][0-9]{0,18}$`)

// ledgerLimit is the accepted spelling of limit: decimal digits only, so a
// sign, a decimal point or a space is 400 (the value is then checked 1..200).
var ledgerLimit = regexp.MustCompile(`^[0-9]+$`)

// parseLedgerQuery validates the view parameters; a parameter that is present
// with an empty value counts as given (and is invalid). On a bad value it
// writes 400 validation naming the parameter and returns false.
func parseLedgerQuery(w http.ResponseWriter, r *http.Request) (ledgerQuery, bool) {
	q := r.URL.Query()
	var lq ledgerQuery
	bad := func(field, msg string) (ledgerQuery, bool) {
		apierr.WriteField(w, http.StatusBadRequest, apierr.Validation, msg, field)
		return ledgerQuery{}, false
	}
	if q.Has("rollup") {
		if lq.rollup = q.Get("rollup"); lq.rollup != ledgerRollupDay {
			return bad("rollup", "rollup must be day")
		}
	}
	if q.Has("limit") {
		v := q.Get("limit")
		n, err := strconv.Atoi(v)
		if !ledgerLimit.MatchString(v) || err != nil || n < 1 || n > ledgerMaxLimit {
			return bad("limit", "limit must be an integer from 1 to 200")
		}
		lq.limit = n
	}
	if q.Has("cursor") {
		if lq.limit == 0 {
			return bad("cursor", "cursor requires limit")
		}
		v := q.Get("cursor")
		n, err := strconv.ParseInt(v, 10, 64)
		if !ledgerCursor.MatchString(v) || err != nil {
			return bad("cursor", "cursor is not a next_cursor of this route")
		}
		lq.cursor = n
	}
	return lq, true
}

// ledgerViewEntry is one entry of a ledger view before it is formatted: a
// stored row, or (rollup=day) the debit rows of one hold and local day
// merged. row is the newest row the entry stands for; balance is the running
// sum of the view up to and including the entry.
type ledgerViewEntry struct {
	row      store.LedgerEntry
	amountMT int64
	count    int
	merged   bool
	balance  int64
}

// ledgerView builds the entries of a view from a period's rows in id order
// and returns them in id order with their running balances (design A4). With
// rollup=day every debit row with a hold, raw or rolled up, is merged with
// the other debit rows of the same hold and local day (in loc) into one entry
// at the position, id and created_at of the newest of them; every other row
// is an entry of its own. Without rollup every row is an entry. An entry's
// count is the number of polls it stands for: a row's rollup_count, else 1.
func ledgerView(rows []store.LedgerEntry, rollup string, loc *time.Location) []ledgerViewEntry {
	polls := func(e store.LedgerEntry) int {
		if e.RollupCount > 0 {
			return e.RollupCount
		}
		return 1
	}
	type dayKey struct {
		hold int64
		day  string
	}
	out := make([]ledgerViewEntry, 0, len(rows))
	group := map[dayKey]int{} // index into out
	for _, e := range rows {
		if rollup == ledgerRollupDay && e.Type == string(ledger.TypeDebit) && e.HoldID != nil {
			k := dayKey{*e.HoldID, e.CreatedAt.In(loc).Format("2006-01-02")}
			if i, ok := group[k]; ok {
				g := &out[i]
				g.row, g.amountMT, g.count, g.merged = e, g.amountMT+e.AmountMT, g.count+polls(e), true
				continue
			}
			group[k] = len(out)
		}
		out = append(out, ledgerViewEntry{row: e, amountMT: e.AmountMT, count: polls(e)})
	}
	// A merged entry sits at its newest row's id: restore id order.
	sort.Slice(out, func(i, j int) bool { return out[i].row.ID < out[j].row.ID })
	var running int64
	for i := range out {
		running += out[i].amountMT
		out[i].balance = running
	}
	return out
}

// debitWeightWindows names, for every debit entry with a hold, the usage
// samples its weights come from (C1): the one poll of a raw row (the
// collector writes a debit at its sample's poll time), and the hold's local
// day (in loc) for a row rolled up in storage or an entry merged by
// rollup=day. Each window is keyed by the entry's id.
func debitWeightWindows(view []ledgerViewEntry, loc *time.Location) []store.WeightWindow {
	out := make([]store.WeightWindow, 0, len(view))
	for _, ve := range view {
		e := ve.row
		if e.Type != string(ledger.TypeDebit) || e.HoldID == nil {
			continue
		}
		w := store.WeightWindow{Key: e.ID, HoldID: *e.HoldID, From: e.CreatedAt, To: e.CreatedAt.Add(time.Millisecond)}
		if ve.merged || e.RollupCount > 0 {
			y, m, d := e.CreatedAt.In(loc).Date()
			w.From, w.To = time.Date(y, m, d, 0, 0, 0, 0, loc), time.Date(y, m, d+1, 0, 0, 0, 0, loc)
		}
		out = append(out, w)
	}
	return out
}

// weightSourceOrder is the order of weight_sources (C1): policy first, then
// the order of the resolver's table (A1).
var weightSourceOrder = []weights.Source{weights.SourcePolicy, weights.SourceOverride, weights.SourceReported,
	weights.SourceRule, weights.SourceDefault}

// entryWeights is the weight range and sources of an entry that stands for
// polls charged polls (C1). Partial data shows as unknown: the range is null
// unless a charged sample was found for every poll, and the sources are null
// when the range is or when any of those samples has no source.
func entryWeights(agg store.WeightAggregate, polls int) (lo, hi *float64, sources []string) {
	if agg.Count != polls {
		return nil, nil, nil
	}
	lo, hi = &agg.Min, &agg.Max
	if agg.NullSources > 0 {
		return lo, hi, nil
	}
	has := map[string]bool{}
	for _, s := range agg.Sources {
		has[s] = true
	}
	sources = []string{}
	for _, s := range weightSourceOrder {
		if has[string(s)] {
			sources = append(sources, string(s))
		}
	}
	return lo, hi, sources
}

// availablePeriods lists the user's periods with ledger entries, newest
// first, always including the current one (the Month select needs it).
func (a *API) availablePeriods(r *http.Request, userID int64, current string) ([]string, error) {
	ps, err := a.d.Store.LedgerPeriods(r.Context(), userID)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(ps)+1)
	has := false
	for _, p := range ps {
		has = has || p == current
	}
	if !has {
		out = append(out, current)
	}
	out = append(out, ps...)
	// A period after the current one (clock moved back) sorts first.
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j] > out[j-1]; j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out, nil
}

// listMyLedger is GET /api/v1/me/ledger[?period=YYYY-MM][&rollup=day]
// [&limit=N[&cursor=C]], newest first (by id). Without rollup every stored
// row is an entry, and without limit every entry is returned, as before the
// parameters existed (LED-11). The running balance of an entry is the sum of
// the view's entries of the period up to it in id order (LED-2, LED-14), so
// it is computed over the whole period before the page is cut. The cursor
// applies to the view's entries after merging, never to stored rows (LED-13).
func (a *API) listMyLedger(w http.ResponseWriter, r *http.Request) {
	u, ok := userCaller(w, r)
	if !ok {
		return
	}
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
	rows, err := st.ListLedger(ctx, u.ID, period)
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	periods, err := a.availablePeriods(r, u.ID, current)
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	mults, err := st.DebitMultipliers(ctx, u.ID, period)
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	setups, err := st.ListSetups(ctx, false)
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	setupName := make(map[int64]string, len(setups))
	for _, s := range setups {
		setupName[s.ID] = s.Name
	}
	view := ledgerView(rows, lq.rollup, a.d.Location)
	// The page: newest first, below the cursor, at most limit entries.
	end := len(view) // view[:end] are the entries below the cursor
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
	aggs, err := st.DebitWeightAggregates(ctx, debitWeightWindows(view[begin:end], a.d.Location))
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	actors := map[int64]string{}
	holdSetup := map[int64]string{}
	var chain []int64 // the user's managers, read once when an entry needs them
	chainRead := false
	entries := make([]ledgerEntryJSON, 0, end-begin)
	for i := end - 1; i >= begin; i-- {
		ve := view[i]
		e := ve.row
		v := ledgerEntryJSON{ID: e.ID, CreatedAt: ts(e.CreatedAt), Period: e.Period, Type: e.Type,
			Amount: tokens(ve.amountMT), BalanceAfter: tokens(ve.balance), HoldID: e.HoldID, EntryCount: ve.count}
		if !ve.merged {
			v.Reason = nullIfEmpty(e.Reason)
		}
		// A multiplier is one poll's (LED-12, LED-15): none for an entry that
		// stands for more than one.
		if m, ok := mults[e.ID]; ok && ve.count == 1 {
			v.Multiplier = &m
		}
		if agg, ok := aggs[e.ID]; ok {
			v.WeightMin, v.WeightMax, v.WeightSources = entryWeights(agg, ve.count)
		}
		if e.HoldID != nil {
			name, seen := holdSetup[*e.HoldID]
			if !seen {
				h, err := st.GetHold(ctx, *e.HoldID)
				if err != nil {
					a.writeError(w, r, err)
					return
				}
				name = setupName[h.SetupID]
				holdSetup[*e.HoldID] = name
			}
			v.SetupName = nullIfEmpty(name)
		}
		if e.ActorID != nil && !ve.merged {
			name, seen := actors[*e.ActorID]
			if !seen {
				au, err := st.GetUser(ctx, *e.ActorID)
				if err != nil {
					a.writeError(w, r, err)
					return
				}
				name = userDisplayName(au)
				actors[*e.ActorID] = name
			}
			v.ActorName = nullIfEmpty(name)
		}
		if e.Type == string(ledger.TypeAssignment) || e.Type == string(ledger.TypeTakeback) {
			if !chainRead {
				if chain, err = st.ChainUp(ctx, u.ID); err != nil {
					a.writeError(w, r, err)
					return
				}
				chainRead = true
			}
			v.ActorRelation = json.RawMessage("null")
			if e.ActorID != nil {
				if rel := actorRelation(chain, *e.ActorID); rel != nil {
					v.ActorRelation = json.RawMessage(strconv.Quote(*rel))
				}
			}
		}
		entries = append(entries, v)
	}
	writeJSON(w, http.StatusOK, map[string]any{"period": period, "available_periods": periods, "entries": entries,
		"next_cursor": next})
}

// ---- GET /api/v1/me/usage ----

type usageDayJSON struct {
	Date    string  `json:"date"`
	Debited float64 `json:"debited_tokens"`
}

// getMyUsage is GET /api/v1/me/usage[?period=YYYY-MM]: tokens debited per
// calendar day in the configured timezone, zero days included. The current
// period lists days up to today; a past period lists the whole month; a
// future period lists none (api/openapi.yaml).
func (a *API) getMyUsage(w http.ResponseWriter, r *http.Request) {
	u, ok := userCaller(w, r)
	if !ok {
		return
	}
	now := a.d.Clock.Now()
	loc := a.d.Location
	current := ledger.PeriodOf(now, loc)
	period, ok := periodParam(w, r, current)
	if !ok {
		return
	}
	year, month, _ := ledger.ParsePeriod(period)
	from, to := ledger.PeriodStart(period, loc), ledger.PeriodStart(ledger.NextPeriod(period), loc)
	entries, err := a.d.Store.DebitEntries(r.Context(), u.ID, from, to)
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	perDay := map[string]int64{}
	var total int64
	for _, e := range entries {
		perDay[e.At.In(loc).Format("2006-01-02")] += e.MT
		total += e.MT
	}
	last := time.Date(year, month+1, 0, 0, 0, 0, 0, loc).Day() // days in the month
	switch {
	case period == current:
		last = now.In(loc).Day()
	case period > current:
		last = 0
	}
	days := make([]usageDayJSON, 0, last)
	for d := 1; d <= last; d++ {
		key := time.Date(year, month, d, 0, 0, 0, 0, loc).Format("2006-01-02")
		days = append(days, usageDayJSON{Date: key, Debited: tokens(perDay[key])})
	}
	periods, err := a.availablePeriods(r, u.ID, current)
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"period": period, "available_periods": periods,
		"total_debited_tokens": tokens(total), "days": days})
}

// ---- GET /api/v1/pressure ----

type bandStepJSON struct {
	From       float64 `json:"from"`
	Multiplier float64 `json:"multiplier"`
}

type pressurePointJSON struct {
	At         string  `json:"at"`
	Raw        float64 `json:"raw"`
	Smoothed   float64 `json:"smoothed"`
	Multiplier float64 `json:"multiplier"`
}

// pressureHistory is how far back GET /api/v1/pressure reports samples.
const pressureHistory = 7 * 24 * time.Hour

// getPressure is GET /api/v1/pressure: the latest sample, the bands from the
// settings, 7 days of history and the setup counts for the card.
func (a *API) getPressure(w http.ResponseWriter, r *http.Request) {
	if _, ok := userCaller(w, r); !ok {
		return
	}
	ctx := r.Context()
	l, err := a.loadLab(ctx)
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	samples, err := a.d.Store.PressureSince(ctx, l.now.Add(-pressureHistory))
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	history := make([]pressurePointJSON, len(samples))
	for i, s := range samples {
		history[i] = pressurePointJSON{At: ts(s.PolledAt), Raw: s.Raw, Smoothed: s.Smoothed, Multiplier: s.Multiplier}
	}
	steps := make([]bandStepJSON, len(l.set.Bands.Steps))
	for i, s := range l.set.Bands.Steps {
		steps[i] = bandStepJSON{From: s.From, Multiplier: s.Multiplier}
	}
	out := map[string]any{
		"raw": 0.0, "smoothed": 0.0, "multiplier": l.mult,
		"bands":      map[string]any{"base": l.set.Bands.Base, "steps": steps},
		"source":     a.d.Runtime.PressureSource,
		"updated_at": (*string)(nil),
		"history":    history,
	}
	if s := l.sample; s != nil {
		out["raw"], out["smoothed"], out["source"] = s.Raw, s.Smoothed, s.Source
		out["updated_at"] = ts(s.PolledAt)
	}
	setups, err := a.d.Store.ListSetups(ctx, true)
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	deployed := 0
	for _, s := range setups {
		if l.reported(s) {
			deployed++
		}
	}
	out["setups_enabled"], out["setups_deployed"] = len(setups), deployed
	writeJSON(w, http.StatusOK, out)
}

// ---- GET /api/v1/setups ----

type holderJSON struct {
	OfferVersion    int64   `json:"offer_version,omitempty"`
	TransferTo      string  `json:"transfer_to,omitempty"`
	TransferOffered bool    `json:"transfer_offered,omitempty"`
	UserID          int64   `json:"user_id"`
	HoldID          int64   `json:"hold_id"`
	Name            string  `json:"name"`
	Balance         float64 `json:"balance_tokens"`
	Over            bool    `json:"overdrawn"`
	IsYou           bool    `json:"is_you"`
	// ReleaseRequestedAt is set while a release the holder asked for waits for
	// the setup to be torn down (HOLD-6); the UI shows "Releasing".
	ReleaseRequestedAt *string `json:"release_requested_at"`
}

type setupAdminJSON struct {
	Enabled     bool    `json:"enabled"`
	LastSeenAt  *string `json:"last_seen_at"`
	MatchedRule *string `json:"matched_rule_selector"`
	setupWeightAdminJSON
}

// setupWeightAdminJSON is the weight part of a setup's admin block (C2),
// shared by the Setups list and the admin setup views.
type setupWeightAdminJSON struct {
	ReportedWeight           *float64 `json:"reported_weight"`
	ReportedWeightNotApplied *string  `json:"reported_weight_not_applied"`
	WeightOverride           *float64 `json:"weight_override"`
}

func setupWeightAdmin(res weights.Result, s store.Setup) setupWeightAdminJSON {
	return setupWeightAdminJSON{ReportedWeight: res.Reported, ReportedWeightNotApplied: nullIfEmpty(string(res.NotApplied)),
		WeightOverride: s.WeightOverride}
}

type setupJSON struct {
	ID     int64             `json:"id"`
	Name   string            `json:"name"`
	Labels map[string]string `json:"labels"`
	Weight float64           `json:"weight"`
	// WeightSource and WeightAttributes are the resolver's (A3, C2).
	WeightSource     string            `json:"weight_source"`
	WeightAttributes map[string]string `json:"weight_attributes"`
	State            string            `json:"state"`
	Holder           *holderJSON       `json:"holder"`
	HeldSince        *string           `json:"held_since"`
	Deployed         bool              `json:"deployed"`
	Metering         *meteringJSON     `json:"metering"`
	CostPerHour      costJSON          `json:"cost_per_hour_tokens"`
	Details          any               `json:"details"`
	Admin            *setupAdminJSON   `json:"admin"`
	// Automation is what the caller may do with automated deployment here;
	// absent when nothing applies (DEP-1).
	Automation *setupAutomationJSON `json:"automation,omitempty"`
}

type labelValueJSON struct {
	Value string `json:"value"`
	// Selector is the term that selects exactly the setups with this value, or
	// null when the value cannot be written in a selector (rules.LabelTerm).
	Selector *string `json:"selector"`
}

type labelKeyJSON struct {
	Key    string           `json:"key"`
	Values []labelValueJSON `json:"values"`
}

// labelIndexBuilder collects the distinct label keys and values of the setups
// the caller may see (SET-8).
type labelIndexBuilder map[string]map[string]struct{}

func (b labelIndexBuilder) add(labels map[string]string) {
	for k, v := range labels {
		if b[k] == nil {
			b[k] = map[string]struct{}{}
		}
		b[k][v] = struct{}{}
	}
}

// build returns the index sorted by key with sorted values; [] when empty.
func (b labelIndexBuilder) build() []labelKeyJSON {
	out := make([]labelKeyJSON, 0, len(b))
	for k, set := range b {
		vals := make([]string, 0, len(set))
		for v := range set {
			vals = append(vals, v)
		}
		sort.Strings(vals)
		kj := labelKeyJSON{Key: k, Values: make([]labelValueJSON, 0, len(vals))}
		for _, v := range vals {
			lv := labelValueJSON{Value: v}
			if t, ok := rules.LabelTerm(k, v); ok {
				lv.Selector = &t
			}
			kj.Values = append(kj.Values, lv)
		}
		out = append(out, kj)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out
}

// listSetups is GET /api/v1/setups[?selector=]. Every user with a role sees
// every enabled setup and the holder's balance by design; admins also get
// disabled setups and the admin sub-object. The summary counts ignore the
// selector.
func (a *API) listSetups(w http.ResponseWriter, r *http.Request) {
	u, ok := userCaller(w, r)
	if !ok {
		return
	}
	var sel *rules.Selector
	if raw := r.URL.Query().Get("selector"); strings.TrimSpace(raw) != "" {
		s, err := rules.Parse(raw)
		if err != nil {
			apierr.WriteField(w, http.StatusBadRequest, apierr.InvalidSelector, err.Error(), "selector")
			return
		}
		sel = &s
	}
	ctx := r.Context()
	isAdmin := u.HasRole(store.RoleAdmin)
	l, err := a.loadLab(ctx)
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	rows, err := a.d.Store.ListSetups(ctx, !isAdmin)
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	active, err := a.d.Store.ActiveHolds(ctx)
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	holdOf := make(map[int64]store.Hold, len(active))
	for _, h := range active {
		holdOf[h.SetupID] = h
	}
	holders, err := a.usersByID(ctx) // the setups list shows holders only, not charges
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	access, err := a.d.Deployments.AccessOf(ctx, u.ID)
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	keys := l.set.DisplayLabelKeys
	if keys == nil {
		keys = []string{}
	}
	index := labelIndexBuilder{}
	var summary struct{ Enabled, Deployed, Free int }
	list := make([]setupJSON, 0, len(rows))
	for _, s := range rows {
		index.add(s.Labels) // before the selector filter: the index ignores the selector
		rep := l.reported(s)
		h, held := holdOf[s.ID]
		if s.Enabled {
			summary.Enabled++
			if rep {
				summary.Deployed++
			}
			if !held {
				summary.Free++
			}
		}
		if sel != nil && !sel.Matches(s.Labels) {
			continue
		}
		res, err := l.resolve(s)
		if err != nil {
			a.writeError(w, r, err)
			return
		}
		wt := res.Weight
		v := setupJSON{ID: s.ID, Name: s.Name, Labels: labelsNonNil(s.Labels), Weight: wt,
			WeightSource: string(res.Source), WeightAttributes: res.Attributes, State: "free",
			Deployed: rep, CostPerHour: l.cost(wt), Details: detailsJSON(s.DetailsJSON)}
		switch {
		case held:
			v.State = "held"
			hu := holders[h.UserID]
			at := ts(h.AcquiredAt)
			m := meteringOf(h, l.view)
			v.HeldSince, v.Metering = &at, &m
			v.Holder = &holderJSON{UserID: h.UserID, HoldID: h.ID, Name: userDisplayName(hu), Balance: tokens(hu.BalanceMT),
				Over: hu.BalanceMT <= 0, IsYou: h.UserID == u.ID,
				ReleaseRequestedAt: tsPtr(h.ReleaseRequestedAt)}
			if h.TransferTo != nil {
				if h.UserID == u.ID || *h.TransferTo == u.ID {
					v.Holder.OfferVersion = h.OfferVersion
				}
				if h.UserID == u.ID {
					v.Holder.TransferTo = userDisplayName(holders[*h.TransferTo])
				}
				v.Holder.TransferOffered = *h.TransferTo == u.ID
			}
			if h.UserID == u.ID {
				v.Automation = ownHoldAutomation(access, h, s)
			}
		case !s.Enabled:
			v.State = "disabled"
		case access.CanAcquireAndDeploy(s):
			v.Automation = &setupAutomationJSON{CanAcquireAndDeploy: true}
		}
		if isAdmin {
			adm := &setupAdminJSON{Enabled: s.Enabled, MatchedRule: nullIfEmpty(res.RuleSelector),
				setupWeightAdminJSON: setupWeightAdmin(res, s)}
			if t, ok := l.view.LastSeen[s.Name]; ok {
				adm.LastSeenAt = tsPtr(&t)
			}
			v.Admin = adm
		}
		list = append(list, v)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"setups": list, "display_label_keys": keys, "label_index": index.build(),
		// Prices may change even for a setup with no reported weight yet (C2).
		"reported_weights_enabled": l.set.ReportedWeights.Enabled,
		"summary":                  map[string]int{"enabled": summary.Enabled, "deployed": summary.Deployed, "free": summary.Free},
		// The policy interface has no describe method, so there is no text to show.
		"metering_description": nil,
		"pricing":              l.pricing(),
	})
}

// pricingJSON is what every cost_per_hour_tokens of one GET /api/v1/setups
// response was computed with, so the page can explain a price without a second
// request (UI-18, D94).
type pricingJSON struct {
	Multiplier     float64  `json:"multiplier"`
	PeakMultiplier float64  `json:"peak_multiplier"`
	Pressure       *float64 `json:"pressure"` // nil before the first successful poll
}

func (l *lab) pricing() pricingJSON {
	p := pricingJSON{Multiplier: l.mult, PeakMultiplier: l.peakMult}
	if l.sample != nil {
		smoothed := l.sample.Smoothed
		p.Pressure = &smoothed
	}
	return p
}

// ---- POST /api/v1/setups/{id}/acquire, POST /api/v1/holds/{id}/release ----

// holdResponse writes one hold as the response of acquire/release.
func (a *API) holdResponse(w http.ResponseWriter, r *http.Request, status int, h store.Hold) {
	l, err := a.loadLab(r.Context())
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	views, err := a.holdViews(r.Context(), l, []store.Hold{h})
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	writeJSON(w, status, views[0])
}

// acquireSetup is POST /api/v1/setups/{id}/acquire (HOLD-1). The refusals and
// their order are internal/holds'; the local admin is refused as forbidden.
func (a *API) acquireSetup(w http.ResponseWriter, r *http.Request) {
	u, ok := userCaller(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if a.d.Holds == nil {
		a.writeError(w, r, errors.New("api: holds service is not configured"))
		return
	}
	h, err := a.d.Holds.Acquire(r.Context(), u.ID, id)
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	a.holdResponse(w, r, http.StatusCreated, h)
}

// listTransferRecipients exposes matching names and emails only to the
// owner of an active hold. The offer still resolves and checks the email.
func (a *API) listTransferRecipients(w http.ResponseWriter, r *http.Request) {
	u, ok := userCaller(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	h, err := a.d.Store.GetHold(ctx, id)
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	if h.UserID != u.ID {
		apierr.WriteCode(w, apierr.Forbidden, "Only the owner can search for recipients.")
		return
	}
	if h.ReleasedAt != nil || holds.Pending(h) || h.TransferTo != nil {
		apierr.WriteCode(w, apierr.Conflict, "This hold is not available for a new transfer.")
		return
	}
	query := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	if query == "" {
		apierr.WriteField(w, http.StatusBadRequest, apierr.Validation, "Enter a name or email.", "q")
		return
	}
	candidates, err := a.d.Store.TransferCandidates(ctx, u.ID)
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	type recipient struct {
		Name  string `json:"name"`
		Email string `json:"email"`
	}
	matches := []recipient{}
	for _, candidate := range candidates {
		name := userDisplayName(candidate)
		if strings.Contains(strings.ToLower(name), query) || strings.Contains(strings.ToLower(candidate.Email), query) {
			matches = append(matches, recipient{Name: name, Email: candidate.Email})
		}
	}
	w.Header().Set("Cache-Control", "private, no-store")
	writeJSON(w, http.StatusOK, map[string]any{"recipients": matches})
}

func (a *API) transferHold(w http.ResponseWriter, r *http.Request) {
	u, ok := userCaller(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req struct {
		Action       string `json:"action"`
		Email        string `json:"email"`
		OfferVersion int64  `json:"offer_version"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	if a.d.Holds == nil {
		a.writeError(w, r, errors.New("api: holds service is not configured"))
		return
	}
	if err := a.d.Holds.Transfer(r.Context(), u.ID, id, req.Action, req.Email, req.OfferVersion); err != nil {
		a.writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type releaseRequest struct {
	Force  bool   `json:"force"`
	Reason string `json:"reason"`
}

// releaseHold is POST /api/v1/holds/{id}/release (HOLD-2: owner release and
// admin force-release). The body is optional; an empty one is a normal
// release. Who may do what is decided by internal/holds.
func (a *API) releaseHold(w http.ResponseWriter, r *http.Request) {
	u, ok := userCaller(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req releaseRequest
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, MaxBodyBytes+1))
	switch {
	case err != nil:
		apierr.Write(w, http.StatusBadRequest, apierr.Validation, "request body could not be read")
		return
	case len(bytes.TrimSpace(body)) > 0:
		r.Body = io.NopCloser(bytes.NewReader(body))
		if !decodeJSON(w, r, &req) {
			return
		}
	}
	if a.d.Holds == nil {
		a.writeError(w, r, errors.New("api: holds service is not configured"))
		return
	}
	h, err := a.d.Holds.Release(r.Context(), u.ID, id, holds.ReleaseOpts{Force: req.Force, Reason: req.Reason})
	if err != nil {
		var he *holds.Error
		if errors.As(err, &he) && he.Code == holds.CodeValidation {
			// The only validation refusal of a release is the missing reason.
			apierr.WriteField(w, http.StatusBadRequest, apierr.Validation, he.Message, "reason")
			return
		}
		a.writeError(w, r, err)
		return
	}
	status := http.StatusOK
	if holds.Pending(h) {
		status = http.StatusAccepted // HOLD-6: released once the setup is torn down
	}
	a.holdResponse(w, r, status, h)
}
