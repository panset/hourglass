// SPDX-License-Identifier: MIT

package store

import (
	"context"
	"database/sql"
	"strings"
	"time"
)

// UsageSample is a row of usage_samples. DebitMT is the positive amount
// charged for the sample.
type UsageSample struct {
	ID           int64
	HoldID       int64
	PolledAt     time.Time
	Weight       float64
	RuleSelector string // empty when null
	Pressure     float64
	Multiplier   float64
	DebitMT      int64
	Reason       string
	// WeightSource is override, reported, rule, default or policy; empty when
	// null (samples written before migration 0008). RuleSelector is set only
	// when the source is rule.
	WeightSource string
}

// DayTotal is the sum of debits for one UTC calendar day (YYYY-MM-DD).
type DayTotal struct {
	Day     string
	DebitMT int64
}

// InsertUsageSample inserts a sample idempotently on (hold_id, polled_at)
// (MET-5) and reports whether a row was inserted.
func (q *queries) InsertUsageSample(ctx context.Context, s UsageSample) (bool, error) {
	res, err := q.db.ExecContext(ctx, `INSERT INTO usage_samples
		(hold_id, polled_at, weight, rule_selector, pressure, multiplier, debit_mt, reason, weight_source)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?) ON CONFLICT (hold_id, polled_at) DO NOTHING`,
		s.HoldID, FormatTime(s.PolledAt), s.Weight, nullStr(s.RuleSelector), s.Pressure, s.Multiplier, s.DebitMT, s.Reason,
		nullStr(s.WeightSource))
	if err != nil {
		return false, mapErr(err)
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// ListUsageSamples returns a hold's samples in time order.
func (q *queries) ListUsageSamples(ctx context.Context, holdID int64) ([]UsageSample, error) {
	return collect(ctx, q.db, func(r rowScanner) (UsageSample, error) {
		var (
			s    UsageSample
			at   string
			rule sql.NullString
			src  sql.NullString
		)
		err := r.Scan(&s.ID, &s.HoldID, &at, &s.Weight, &rule, &s.Pressure, &s.Multiplier, &s.DebitMT, &s.Reason, &src)
		if err != nil {
			return s, err
		}
		s.RuleSelector = rule.String
		s.WeightSource = src.String
		s.PolledAt, err = ParseTime(at)
		return s, err
	}, `SELECT id, hold_id, polled_at, weight, rule_selector, pressure, multiplier, debit_mt, reason, weight_source
		FROM usage_samples WHERE hold_id = ? ORDER BY polled_at`, holdID)
}

// DailyDebits returns per-UTC-day sums of a user's sampled debits with
// from <= polled_at < to, in day order.
func (q *queries) DailyDebits(ctx context.Context, userID int64, from, to time.Time) ([]DayTotal, error) {
	return collect(ctx, q.db, func(r rowScanner) (DayTotal, error) {
		var d DayTotal
		return d, r.Scan(&d.Day, &d.DebitMT)
	}, `SELECT substr(u.polled_at, 1, 10) AS day, SUM(u.debit_mt)
		FROM usage_samples u JOIN holds h ON h.id = u.hold_id
		WHERE h.user_id = ? AND u.polled_at >= ? AND u.polled_at < ?
		GROUP BY day ORDER BY day`, userID, FormatTime(from), FormatTime(to))
}

// SumDebitsSince sums a user's sampled debits with polled_at >= since.
func (q *queries) SumDebitsSince(ctx context.Context, userID int64, since time.Time) (int64, error) {
	var n sql.NullInt64
	err := q.db.QueryRowContext(ctx, `SELECT SUM(u.debit_mt) FROM usage_samples u
		JOIN holds h ON h.id = u.hold_id WHERE h.user_id = ? AND u.polled_at >= ?`,
		userID, FormatTime(since)).Scan(&n)
	return n.Int64, err
}

// PruneUsageSamples deletes samples polled before cutoff and returns the count.
func (q *queries) PruneUsageSamples(ctx context.Context, cutoff time.Time) (int64, error) {
	res, err := q.db.ExecContext(ctx, `DELETE FROM usage_samples WHERE polled_at < ?`, FormatTime(cutoff))
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// Grouped reads for the team views (MGR-9): one statement per figure,
// however many members a team has.

// SumDebitsSinceByUser sums the sampled debits of each given user with
// polled_at >= since, in one statement (users without debits are absent).
func (q *queries) SumDebitsSinceByUser(ctx context.Context, userIDs []int64, since time.Time) (map[int64]int64, error) {
	out := map[int64]int64{}
	if len(userIDs) == 0 {
		return out, nil
	}
	rows, err := q.db.QueryContext(ctx, `SELECT h.user_id, SUM(u.debit_mt) FROM usage_samples u
		JOIN holds h ON h.id = u.hold_id
		WHERE u.polled_at >= ? AND h.user_id IN (`+placeholders(len(userIDs))+`)
		GROUP BY h.user_id`, append([]any{FormatTime(since)}, int64Args(userIDs)...)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id, n int64
		if err := rows.Scan(&id, &n); err != nil {
			return nil, err
		}
		out[id] = n
	}
	return out, rows.Err()
}

// DayRange is one local day: its label (YYYY-MM-DD) and its start and end
// instants. The caller computes them in the configured zone, so the query is
// exact for any offset, half-hour zones and DST days included.
type DayRange struct {
	Day        string
	Start, End time.Time
}

// UserDayDebit is what one user was debited on one day, positive.
type UserDayDebit struct {
	UserID  int64
	Day     string
	DebitMT int64
}

// DailyLedgerDebits sums the debit rows of a period per user and local day, in
// one statement: the days are a VALUES list joined on created_at. Users and
// days without debits are absent. Rows are ordered by user then day.
func (q *queries) DailyLedgerDebits(ctx context.Context, period string, days []DayRange, userIDs []int64) ([]UserDayDebit, error) {
	if len(days) == 0 || len(userIDs) == 0 {
		return nil, nil
	}
	var (
		vals strings.Builder
		args []any
	)
	for i, d := range days {
		if i > 0 {
			vals.WriteString(", ")
		}
		vals.WriteString("(?, ?, ?)")
		args = append(args, d.Day, FormatTime(d.Start), FormatTime(d.End))
	}
	args = append(args, period)
	args = append(args, int64Args(userIDs)...)
	return collect(ctx, q.db, func(r rowScanner) (UserDayDebit, error) {
		var d UserDayDebit
		return d, r.Scan(&d.UserID, &d.Day, &d.DebitMT)
	}, `WITH days (d, s, e) AS (VALUES `+vals.String()+`)
		SELECT l.user_id, days.d, -SUM(l.amount_mt) FROM ledger l
		JOIN days ON l.created_at >= days.s AND l.created_at < days.e
		WHERE l.period = ? AND l.type = 'debit' AND l.user_id IN (`+placeholders(len(userIDs))+`)
		GROUP BY l.user_id, days.d ORDER BY l.user_id, days.d`, args...)
}
