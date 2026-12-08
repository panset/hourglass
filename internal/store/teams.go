// SPDX-License-Identifier: MIT

package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
)

// Teams (manager roles, MGR-2 to MGR-8): reporting lines, the walks over them,
// monthly team token amounts, transfers and the team token ledger. The ledger
// service is the only writer of transfers and the team token ledger.

// Transfer directions and kinds, and team token ledger types, as stored.
const (
	TransferAssignment = "assignment"
	TransferTakeback   = "takeback"

	KindOwn  = "own"
	KindTeam = "team"

	TeamMonthly    = "monthly"
	TeamGrant      = "grant"
	TeamAssignment = "assignment"
	TeamTakeback   = "takeback"
	TeamExpiry     = "expiry"
)

// MaxChainLength is the longest reporting chain, in lines, a placement may
// create (MGR-2, review R7). The walks stop at MaxChainLength+1 levels, which
// a valid hierarchy never reaches, so membership and cycle checks are exact
// and a cycle planted by hand still terminates.
const MaxChainLength = 63

// walkCap is the depth at which the recursive walks stop.
const walkCap = MaxChainLength + 1

// Hierarchy errors returned by CheckPlacement.
var (
	// ErrHierarchyCycle: the placement would make someone report to
	// themselves, directly or through their own team.
	ErrHierarchyCycle = errors.New("store: reporting line would create a cycle")
	// ErrHierarchyTooDeep: the placement would make a chain longer than
	// MaxChainLength lines.
	ErrHierarchyTooDeep = errors.New("store: reporting chain would be too deep")
)

// ReportingLine says who a user reports to (one per user, by schema).
type ReportingLine struct {
	UserID    int64
	ManagerID int64
	CreatedBy *int64
	CreatedAt time.Time
}

func scanLine(r rowScanner) (ReportingLine, error) {
	var (
		l  ReportingLine
		by sql.NullInt64
		at string
	)
	if err := r.Scan(&l.UserID, &l.ManagerID, &by, &at); err != nil {
		return l, err
	}
	l.CreatedBy = nullInt64Ptr(by)
	var err error
	l.CreatedAt, err = ParseTime(at)
	return l, err
}

// GetReportingLine returns the line of userID, or ErrNotFound when the user
// has no manager.
func (q *queries) GetReportingLine(ctx context.Context, userID int64) (ReportingLine, error) {
	l, err := scanLine(q.db.QueryRowContext(ctx, `SELECT user_id, manager_id, created_by, created_at
		FROM reporting_lines WHERE user_id = ?`, userID))
	return l, mapErr(err)
}

// ListReportingLines returns every line, ordered by user id: the whole forest
// in one statement (the admin Teams view assembles the tree in Go).
func (q *queries) ListReportingLines(ctx context.Context) ([]ReportingLine, error) {
	return collect(ctx, q.db, scanLine, `SELECT user_id, manager_id, created_by, created_at
		FROM reporting_lines ORDER BY user_id`)
}

// SetReportingLine makes userID report to managerID, replacing any earlier
// line. It does not check the hierarchy rules: callers run CheckPlacement and
// the role and status checks in the same transaction first.
func (q *queries) SetReportingLine(ctx context.Context, userID, managerID int64, createdBy *int64, now time.Time) error {
	_, err := q.db.ExecContext(ctx, `INSERT INTO reporting_lines (user_id, manager_id, created_by, created_at)
		VALUES (?, ?, ?, ?) ON CONFLICT (user_id) DO UPDATE SET
		manager_id = excluded.manager_id, created_by = excluded.created_by, created_at = excluded.created_at`,
		userID, managerID, nullInt(createdBy), FormatTime(now))
	return mapErr(err)
}

// DeleteReportingLine removes userID's line and reports whether one existed.
func (q *queries) DeleteReportingLine(ctx context.Context, userID int64) (bool, error) {
	res, err := q.db.ExecContext(ctx, `DELETE FROM reporting_lines WHERE user_id = ?`, userID)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// CountDirectReports counts the users who report to managerID directly.
func (q *queries) CountDirectReports(ctx context.Context, managerID int64) (int, error) {
	var n int
	err := q.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reporting_lines WHERE manager_id = ?`, managerID).Scan(&n)
	return n, err
}

// TeamRow is one member of a manager's team: the member, their direct
// manager and the depth below the root manager (1 for a direct report).
type TeamRow struct {
	UserID    int64
	ManagerID int64
	Depth     int
}

// TeamDown returns team(managerID): everyone below the manager at any depth,
// ordered by depth then user id (MGR-2, H3). The walk stops at the cap, so a
// cycle planted by hand still terminates; rows may then repeat.
func (q *queries) TeamDown(ctx context.Context, managerID int64) ([]TeamRow, error) {
	return collect(ctx, q.db, func(r rowScanner) (TeamRow, error) {
		var t TeamRow
		return t, r.Scan(&t.UserID, &t.ManagerID, &t.Depth)
	}, `WITH RECURSIVE team (user_id, manager_id, depth) AS (
			SELECT user_id, manager_id, 1 FROM reporting_lines WHERE manager_id = ?1
			UNION ALL
			SELECT r.user_id, r.manager_id, t.depth + 1
			FROM reporting_lines r JOIN team t ON r.manager_id = t.user_id
			WHERE t.depth < ?2
		)
		SELECT user_id, manager_id, depth FROM team ORDER BY depth, user_id`, managerID, walkCap)
}

// ChainUp returns userID's managers, nearest first: the manager, the
// manager's manager and so on (at most the walk cap).
func (q *queries) ChainUp(ctx context.Context, userID int64) ([]int64, error) {
	return collect(ctx, q.db, func(r rowScanner) (int64, error) {
		var id int64
		return id, r.Scan(&id)
	}, `WITH RECURSIVE up (id, depth) AS (
			SELECT manager_id, 1 FROM reporting_lines WHERE user_id = ?1
			UNION ALL
			SELECT r.manager_id, u.depth + 1 FROM reporting_lines r JOIN up u ON r.user_id = u.id
			WHERE u.depth < ?2
		)
		SELECT id FROM up ORDER BY depth`, userID, walkCap)
}

// InTeam reports whether userID is in team(managerID): whether managerID is
// on userID's chain up. One walk on the primary key, O(depth).
func (q *queries) InTeam(ctx context.Context, managerID, userID int64) (bool, error) {
	var in bool
	err := q.db.QueryRowContext(ctx, `WITH RECURSIVE up (id, depth) AS (
			SELECT manager_id, 1 FROM reporting_lines WHERE user_id = ?1
			UNION ALL
			SELECT r.manager_id, u.depth + 1 FROM reporting_lines r JOIN up u ON r.user_id = u.id
			WHERE u.depth < ?3
		)
		SELECT EXISTS (SELECT 1 FROM up WHERE id = ?2)`, userID, managerID, walkCap).Scan(&in)
	return in, err
}

// TeamHeight is the depth of the deepest member of team(userID): 0 for
// someone with no reports.
func (q *queries) TeamHeight(ctx context.Context, userID int64) (int, error) {
	var h sql.NullInt64
	err := q.db.QueryRowContext(ctx, `WITH RECURSIVE team (user_id, depth) AS (
			SELECT user_id, 1 FROM reporting_lines WHERE manager_id = ?1
			UNION ALL
			SELECT r.user_id, t.depth + 1 FROM reporting_lines r JOIN team t ON r.manager_id = t.user_id
			WHERE t.depth < ?2
		)
		SELECT MAX(depth) FROM team`, userID, walkCap).Scan(&h)
	return int(h.Int64), err
}

// CheckPlacement applies the hierarchy rules that need the walks to "userID
// reports to managerID" (MGR-2, I4, I5): ErrHierarchyCycle when managerID is
// the user or is in the user's team, ErrHierarchyTooDeep when a chain through
// the user would get longer than MaxChainLength lines. The role, status and
// local-admin checks are the caller's. Run it in the write transaction that
// writes the line.
func (q *queries) CheckPlacement(ctx context.Context, userID, managerID int64) error {
	if userID == managerID {
		return ErrHierarchyCycle
	}
	up, err := q.ChainUp(ctx, managerID)
	if err != nil {
		return err
	}
	for _, id := range up {
		if id == userID {
			return ErrHierarchyCycle
		}
	}
	h, err := q.TeamHeight(ctx, userID)
	if err != nil {
		return err
	}
	if len(up)+1+h > MaxChainLength {
		return ErrHierarchyTooDeep
	}
	return nil
}

// UsersWithRole returns the non-local users that hold role, ordered by id.
func (q *queries) UsersWithRole(ctx context.Context, role string) ([]User, error) {
	return collect(ctx, q.db, scanUser, `SELECT `+userCols+` FROM users
		WHERE auth_source <> 'local' AND EXISTS (SELECT 1 FROM user_roles r WHERE r.user_id = users.id AND r.role = ?)
		ORDER BY id`, role)
}

// ---- monthly team tokens ----

// MonthlyTokens is a manager's start-of-month team token amount. A row means
// an admin set an amount (even 0); no row means never set (counts as 0).
type MonthlyTokens struct {
	UserID    int64
	AmountMT  int64
	UpdatedBy *int64
	UpdatedAt time.Time
}

func scanMonthly(r rowScanner) (MonthlyTokens, error) {
	var (
		m  MonthlyTokens
		by sql.NullInt64
		at string
	)
	if err := r.Scan(&m.UserID, &m.AmountMT, &by, &at); err != nil {
		return m, err
	}
	m.UpdatedBy = nullInt64Ptr(by)
	var err error
	m.UpdatedAt, err = ParseTime(at)
	return m, err
}

// GetMonthlyTokens returns a manager's amount, or ErrNotFound when none was
// ever set (or it was deleted with the role).
func (q *queries) GetMonthlyTokens(ctx context.Context, userID int64) (MonthlyTokens, error) {
	m, err := scanMonthly(q.db.QueryRowContext(ctx, `SELECT user_id, amount_mt, updated_by, updated_at
		FROM manager_monthly_tokens WHERE user_id = ?`, userID))
	return m, mapErr(err)
}

// UpsertMonthlyTokens sets a manager's amount.
func (q *queries) UpsertMonthlyTokens(ctx context.Context, userID, amountMT int64, updatedBy *int64, now time.Time) error {
	_, err := q.db.ExecContext(ctx, `INSERT INTO manager_monthly_tokens (user_id, amount_mt, updated_by, updated_at)
		VALUES (?, ?, ?, ?) ON CONFLICT (user_id) DO UPDATE SET
		amount_mt = excluded.amount_mt, updated_by = excluded.updated_by, updated_at = excluded.updated_at`,
		userID, amountMT, nullInt(updatedBy), FormatTime(now))
	return mapErr(err)
}

// DeleteMonthlyTokens removes a manager's amount (the role was removed, T6)
// and reports whether one existed.
func (q *queries) DeleteMonthlyTokens(ctx context.Context, userID int64) (bool, error) {
	res, err := q.db.ExecContext(ctx, `DELETE FROM manager_monthly_tokens WHERE user_id = ?`, userID)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// ListMonthlyTokens returns the amounts of the given managers (every stored
// amount when ids is empty), ordered by user id. Managers with no row are
// absent.
func (q *queries) ListMonthlyTokens(ctx context.Context, ids []int64) ([]MonthlyTokens, error) {
	query := `SELECT user_id, amount_mt, updated_by, updated_at FROM manager_monthly_tokens`
	var args []any
	if len(ids) > 0 {
		query += ` WHERE user_id IN (` + placeholders(len(ids)) + `)`
		args = int64Args(ids)
	}
	return collect(ctx, q.db, scanMonthly, query+` ORDER BY user_id`, args...)
}

// RefillAmounts returns the stored amounts above zero of the current non-local
// managers, ordered by user id: who the month rollover refills (MGR-5).
func (q *queries) RefillAmounts(ctx context.Context) ([]MonthlyTokens, error) {
	return collect(ctx, q.db, scanMonthly, `SELECT m.user_id, m.amount_mt, m.updated_by, m.updated_at
		FROM manager_monthly_tokens m JOIN users u ON u.id = m.user_id
		WHERE m.amount_mt > 0 AND u.auth_source <> 'local'
		AND EXISTS (SELECT 1 FROM user_roles r WHERE r.user_id = m.user_id AND r.role = 'manager')
		ORDER BY m.user_id`)
}

// ---- transfers ----

// Transfer is one Assign or Take back (MGR-8). ManagerID is the acting
// manager and UserID the team member; AmountMT is positive.
type Transfer struct {
	ID        int64
	Period    string
	Direction string // TransferAssignment or TransferTakeback
	Kind      string // KindOwn or KindTeam
	ManagerID int64
	UserID    int64
	AmountMT  int64
	Reason    string
	CreatedAt time.Time
}

const transferCols = `id, period, direction, kind, manager_id, user_id, amount_mt, reason, created_at`

func scanTransfer(r rowScanner) (Transfer, error) {
	var (
		t  Transfer
		at string
	)
	if err := r.Scan(&t.ID, &t.Period, &t.Direction, &t.Kind, &t.ManagerID, &t.UserID, &t.AmountMT, &t.Reason, &at); err != nil {
		return t, err
	}
	var err error
	t.CreatedAt, err = ParseTime(at)
	return t, err
}

// InsertTransfer appends a transfer; CreatedAt is set from now.
func (q *queries) InsertTransfer(ctx context.Context, t Transfer, now time.Time) (Transfer, error) {
	res, err := q.db.ExecContext(ctx, `INSERT INTO transfers (period, direction, kind, manager_id, user_id, amount_mt, reason, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		t.Period, t.Direction, t.Kind, t.ManagerID, t.UserID, t.AmountMT, t.Reason, FormatTime(now))
	if err != nil {
		return Transfer{}, mapErr(err)
	}
	id, _ := res.LastInsertId()
	return q.GetTransfer(ctx, id)
}

// GetTransfer returns a transfer by id.
func (q *queries) GetTransfer(ctx context.Context, id int64) (Transfer, error) {
	t, err := scanTransfer(q.db.QueryRowContext(ctx, `SELECT `+transferCols+` FROM transfers WHERE id = ?`, id))
	return t, mapErr(err)
}

// ListTransfers returns the transfers of a period in id order.
func (q *queries) ListTransfers(ctx context.Context, period string) ([]Transfer, error) {
	return collect(ctx, q.db, scanTransfer, `SELECT `+transferCols+` FROM transfers WHERE period = ? ORDER BY id`, period)
}

// liveTransfer restricts a query over transfers t to the ones still standing
// in the member's balance (B4, B6): a transfer written before the member's
// latest in-period own-token reset (kind own) or in-period team token expiry
// (kind team, the manager role removed, T6) no longer counts, because that
// event removed what it moved. A transfer with no row of its own (never
// written by the services) is taken as standing. Ids, not times, order the events: the transfer's
// row in the member's ledger against the latest reset or expiry row.
const liveTransfer = `(
	(t.kind = 'own' AND COALESCE((SELECT l.id FROM ledger l WHERE l.transfer_id = t.id AND l.user_id = t.user_id), 9223372036854775807) >
		COALESCE((SELECT MAX(r.id) FROM ledger r WHERE r.user_id = t.user_id AND r.period = t.period AND r.type = 'reset'), 0))
	OR (t.kind = 'team' AND COALESCE((SELECT l.id FROM team_token_ledger l WHERE l.transfer_id = t.id AND l.manager_id = t.user_id), 9223372036854775807) >
		COALESCE((SELECT MAX(r.id) FROM team_token_ledger r WHERE r.manager_id = t.user_id AND r.period = t.period AND r.type = 'expiry'), 0))
	)`

// TransferNet is net(M, U, kind) in a period (section 5.1): what managerID
// assigned to userID minus what they took back, counting only transfers that
// still stand (liveTransfer), and whether any such assignment exists (the
// never_assigned reason code).
func (q *queries) TransferNet(ctx context.Context, period string, managerID, userID int64, kind string) (netMT int64, assigned bool, err error) {
	err = q.db.QueryRowContext(ctx, `SELECT
		COALESCE(SUM(CASE t.direction WHEN 'assignment' THEN t.amount_mt ELSE -t.amount_mt END), 0),
		COALESCE(SUM(t.direction = 'assignment'), 0) > 0
		FROM transfers t WHERE t.period = ? AND t.user_id = ? AND t.manager_id = ? AND t.kind = ? AND `+liveTransfer,
		period, userID, managerID, kind).Scan(&netMT, &assigned)
	return netMT, assigned, err
}

// TransferSum is the total and count of one (member, manager, kind,
// direction) group of transfers in a period.
type TransferSum struct {
	UserID    int64
	ManagerID int64
	Kind      string
	Direction string
	AmountMT  int64
	Count     int
}

// TransferSums groups a period's transfers to the given members by (member,
// manager, kind, direction), in one statement however many members there are.
func (q *queries) TransferSums(ctx context.Context, period string, userIDs []int64) ([]TransferSum, error) {
	return q.transferSums(ctx, period, userIDs, "")
}

// TransferLiveSums is TransferSums over the transfers that still stand
// (liveTransfer): the figures the take-back maximum is computed from.
func (q *queries) TransferLiveSums(ctx context.Context, period string, userIDs []int64) ([]TransferSum, error) {
	return q.transferSums(ctx, period, userIDs, " AND "+liveTransfer)
}

func (q *queries) transferSums(ctx context.Context, period string, userIDs []int64, extra string) ([]TransferSum, error) {
	if len(userIDs) == 0 {
		return nil, nil
	}
	return collect(ctx, q.db, func(r rowScanner) (TransferSum, error) {
		var s TransferSum
		return s, r.Scan(&s.UserID, &s.ManagerID, &s.Kind, &s.Direction, &s.AmountMT, &s.Count)
	}, `SELECT t.user_id, t.manager_id, t.kind, t.direction, SUM(t.amount_mt), COUNT(*) FROM transfers t
		WHERE t.period = ? AND t.user_id IN (`+placeholders(len(userIDs))+`)`+extra+`
		GROUP BY t.user_id, t.manager_id, t.kind, t.direction ORDER BY t.user_id, t.manager_id, t.kind, t.direction`,
		append([]any{period}, int64Args(userIDs)...)...)
}

// ---- team token ledger ----

// TeamLedgerEntry is a row of the append-only team token ledger. AmountMT is
// signed; TransferID is set exactly for assignment and takeback rows.
type TeamLedgerEntry struct {
	ID         int64
	ManagerID  int64
	Period     string
	Type       string
	AmountMT   int64
	TransferID *int64
	ActorID    *int64
	Reason     string
	CreatedAt  time.Time
}

const teamLedgerCols = `id, manager_id, period, type, amount_mt, transfer_id, actor_id, reason, created_at`

func scanTeamLedger(r rowScanner) (TeamLedgerEntry, error) {
	var (
		e            TeamLedgerEntry
		transfer, by sql.NullInt64
		at           string
	)
	if err := r.Scan(&e.ID, &e.ManagerID, &e.Period, &e.Type, &e.AmountMT, &transfer, &by, &e.Reason, &at); err != nil {
		return e, err
	}
	e.TransferID, e.ActorID = nullInt64Ptr(transfer), nullInt64Ptr(by)
	var err error
	e.CreatedAt, err = ParseTime(at)
	return e, err
}

// AppendTeamLedger appends a team token ledger row; CreatedAt is set from now.
func (q *queries) AppendTeamLedger(ctx context.Context, e TeamLedgerEntry, now time.Time) (TeamLedgerEntry, error) {
	res, err := q.db.ExecContext(ctx, `INSERT INTO team_token_ledger
		(manager_id, period, type, amount_mt, transfer_id, actor_id, reason, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		e.ManagerID, e.Period, e.Type, e.AmountMT, nullInt(e.TransferID), nullInt(e.ActorID), e.Reason, FormatTime(now))
	if err != nil {
		return TeamLedgerEntry{}, mapErr(err)
	}
	id, _ := res.LastInsertId()
	out, err := scanTeamLedger(q.db.QueryRowContext(ctx, `SELECT `+teamLedgerCols+` FROM team_token_ledger WHERE id = ?`, id))
	return out, mapErr(err)
}

// ListTeamLedger returns a manager's team token rows for a period in append
// order.
func (q *queries) ListTeamLedger(ctx context.Context, managerID int64, period string) ([]TeamLedgerEntry, error) {
	return collect(ctx, q.db, scanTeamLedger, `SELECT `+teamLedgerCols+` FROM team_token_ledger
		WHERE manager_id = ? AND period = ? ORDER BY id`, managerID, period)
}

// TeamTokensLeft is left(M, P): the sum of a manager's team token rows in a
// period. One lookup on the covering index; there is no cache.
func (q *queries) TeamTokensLeft(ctx context.Context, managerID int64, period string) (int64, error) {
	var n sql.NullInt64
	err := q.db.QueryRowContext(ctx, `SELECT SUM(amount_mt) FROM team_token_ledger WHERE manager_id = ? AND period = ?`,
		managerID, period).Scan(&n)
	return n.Int64, err
}

// CountTeamLedger counts a manager's team token rows of one type in a period.
func (q *queries) CountTeamLedger(ctx context.Context, managerID int64, period, typ string) (int, error) {
	var n int
	err := q.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM team_token_ledger WHERE manager_id = ? AND period = ? AND type = ?`,
		managerID, period, typ).Scan(&n)
	return n, err
}

// TeamLedgerSum is the total of one (manager, type) group in a period.
type TeamLedgerSum struct {
	ManagerID int64
	Type      string
	AmountMT  int64
}

// TeamLedgerSums groups a period's team token rows by (manager, type) for the
// given managers (every manager when ids is empty), in one statement.
func (q *queries) TeamLedgerSums(ctx context.Context, period string, ids []int64) ([]TeamLedgerSum, error) {
	query := `SELECT manager_id, type, SUM(amount_mt) FROM team_token_ledger WHERE period = ?`
	args := []any{period}
	if len(ids) > 0 {
		query += ` AND manager_id IN (` + placeholders(len(ids)) + `)`
		args = append(args, int64Args(ids)...)
	}
	return collect(ctx, q.db, func(r rowScanner) (TeamLedgerSum, error) {
		var s TeamLedgerSum
		return s, r.Scan(&s.ManagerID, &s.Type, &s.AmountMT)
	}, query+` GROUP BY manager_id, type ORDER BY manager_id, type`, args...)
}

// TeamClosingBalances returns, for every manager id with team token rows in a
// period, the period's sum, ordered by manager id. The rollover expires the
// positive ones; the ids are not limited to current managers, so nothing is
// stranded.
func (q *queries) TeamClosingBalances(ctx context.Context, period string) ([]TeamLedgerSum, error) {
	return collect(ctx, q.db, func(r rowScanner) (TeamLedgerSum, error) {
		var s TeamLedgerSum
		return s, r.Scan(&s.ManagerID, &s.AmountMT)
	}, `SELECT manager_id, SUM(amount_mt) FROM team_token_ledger WHERE period = ?
		GROUP BY manager_id ORDER BY manager_id`, period)
}

// CreditsNow reports whether a first amount set for managerID now would be
// credited at once: no monthly row in period since the manager last became a
// manager, that is since the latest expiry written in the same period (a
// role-removal expiry is the only one ever written in the current period;
// month-end expiries go into the closing period). MGR-4, O3.
func (q *queries) CreditsNow(ctx context.Context, managerID int64, period string) (bool, error) {
	var ok bool
	err := q.db.QueryRowContext(ctx, `SELECT NOT EXISTS (
		SELECT 1 FROM team_token_ledger m
		WHERE m.manager_id = ?1 AND m.period = ?2 AND m.type = 'monthly'
		AND m.id > COALESCE((SELECT MAX(e.id) FROM team_token_ledger e
			WHERE e.manager_id = ?1 AND e.period = ?2 AND e.type = 'expiry'), 0))`, managerID, period).Scan(&ok)
	return ok, err
}

func placeholders(n int) string {
	if n <= 0 {
		return ""
	}
	return strings.Repeat("?, ", n-1) + "?"
}

func int64Args(ids []int64) []any {
	out := make([]any, len(ids))
	for i, id := range ids {
		out[i] = id
	}
	return out
}

// ---- grouped reads for the team views (added by task S2, MGR-9) ----

// TeamFlow is the total of one (manager, type, direction) group of a period's
// team token rows: In says the rows added to the manager's team tokens
// (amount above zero). MaxID is the newest row of the group, which tells
// whether a first amount set now would be credited at once (CreditsNow, in
// grouped form).
type TeamFlow struct {
	ManagerID int64
	Type      string
	In        bool
	AmountMT  int64
	Count     int
	MaxID     int64
}

// TeamLedgerFlows groups a period's team token rows by (manager, type,
// direction) for the given managers (every manager when ids is empty), in
// one statement. Rows of amount 0 count as out.
func (q *queries) TeamLedgerFlows(ctx context.Context, period string, ids []int64) ([]TeamFlow, error) {
	query := `SELECT manager_id, type, amount_mt > 0, SUM(amount_mt), COUNT(*), MAX(id) FROM team_token_ledger WHERE period = ?`
	args := []any{period}
	if len(ids) > 0 {
		query += ` AND manager_id IN (` + placeholders(len(ids)) + `)`
		args = append(args, int64Args(ids)...)
	}
	return collect(ctx, q.db, func(r rowScanner) (TeamFlow, error) {
		var f TeamFlow
		return f, r.Scan(&f.ManagerID, &f.Type, &f.In, &f.AmountMT, &f.Count, &f.MaxID)
	}, query+` GROUP BY manager_id, type, amount_mt > 0 ORDER BY manager_id, type`, args...)
}

// TeamLedgerPeriods lists the periods in which a manager has team token rows,
// newest first.
func (q *queries) TeamLedgerPeriods(ctx context.Context, managerID int64) ([]string, error) {
	return collect(ctx, q.db, func(r rowScanner) (string, error) {
		var p string
		return p, r.Scan(&p)
	}, `SELECT DISTINCT period FROM team_token_ledger WHERE manager_id = ? ORDER BY period DESC`, managerID)
}

// LedgerTypeSum is the total of one (user, type) group of a period's ledger
// rows.
type LedgerTypeSum struct {
	UserID   int64
	Type     string
	AmountMT int64
}

// LedgerTypeSums groups a period's ledger rows of the given users by (user,
// type), in one statement however many users there are.
func (q *queries) LedgerTypeSums(ctx context.Context, period string, userIDs []int64) ([]LedgerTypeSum, error) {
	if len(userIDs) == 0 {
		return nil, nil
	}
	return collect(ctx, q.db, func(r rowScanner) (LedgerTypeSum, error) {
		var s LedgerTypeSum
		return s, r.Scan(&s.UserID, &s.Type, &s.AmountMT)
	}, `SELECT user_id, type, SUM(amount_mt) FROM ledger WHERE period = ? AND user_id IN (`+placeholders(len(userIDs))+`)
		GROUP BY user_id, type ORDER BY user_id, type`, append([]any{period}, int64Args(userIDs)...)...)
}

// LatestLedgerOfType returns the newest ledger row of one type for a user in
// a period written at or after since, or ErrNotFound (the take-back notice of
// GET /api/v1/me, MGR-10).
func (q *queries) LatestLedgerOfType(ctx context.Context, userID int64, period, typ string, since time.Time) (LedgerEntry, error) {
	e, err := scanLedger(q.db.QueryRowContext(ctx, `SELECT `+ledgerCols+` FROM ledger
		WHERE user_id = ? AND period = ? AND type = ? AND created_at >= ? ORDER BY id DESC LIMIT 1`,
		userID, period, typ, FormatTime(since)))
	return e, mapErr(err)
}
