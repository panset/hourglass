// SPDX-License-Identifier: MIT

package store

import (
	"context"
	"database/sql"
)

// LatestAllowancePeriod returns the newest period (YYYY-MM) that holds an
// allowance entry for any user, or "" when the ledger has none. The ledger
// service derives the last opened period from it (no separate state).
func (q *queries) LatestAllowancePeriod(ctx context.Context) (string, error) {
	var p sql.NullString
	err := q.db.QueryRowContext(ctx, `SELECT MAX(period) FROM ledger WHERE type = 'allowance'`).Scan(&p)
	return p.String, err
}

// LatestOpenedPeriod returns the last opened period: the newer of the newest
// allowance period in the ledger and the newest monthly period in the team
// token ledger, or "" when neither has a row. Without the team side a lab
// whose only role holders are managers would never roll over (MGR-5). On a
// database without team rows it equals LatestAllowancePeriod.
func (q *queries) LatestOpenedPeriod(ctx context.Context) (string, error) {
	var p sql.NullString
	err := q.db.QueryRowContext(ctx, `SELECT MAX(p) FROM (
		SELECT MAX(period) AS p FROM ledger WHERE type = 'allowance'
		UNION ALL
		SELECT MAX(period) FROM team_token_ledger WHERE type = 'monthly')`).Scan(&p)
	return p.String, err
}

// CountLedger counts a user's entries of one type in a period.
func (q *queries) CountLedger(ctx context.Context, userID int64, period, typ string) (int, error) {
	var n int
	err := q.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM ledger WHERE user_id = ? AND period = ? AND type = ?`,
		userID, period, typ).Scan(&n)
	return n, err
}

// ListRoleHolders returns the users that have at least one role and are not
// the local admin account, ordered by id.
func (q *queries) ListRoleHolders(ctx context.Context) ([]User, error) {
	return collect(ctx, q.db, scanUser, `SELECT `+userCols+` FROM users
		WHERE auth_source <> 'local' AND EXISTS (SELECT 1 FROM user_roles r WHERE r.user_id = users.id)
		ORDER BY id`)
}
