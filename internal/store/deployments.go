// SPDX-License-Identifier: MIT

package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

// The five tables of automated deployment requests
// (docs/design/deployment-requests.md, section E). The rules (who may ask,
// what an answer may be, which report is stale) are the callers'; the methods
// here enforce only what must hold inside one transaction. The JSON documents
// are opaque text, decoded by internal/deployform.

// ErrRequestOpen is returned when a hold already has an open request (DEP-11).
var ErrRequestOpen = errors.New("store: hold already has an open deployment request")

// The actions of a deployment request.
const (
	DeploymentDeploy   = "deploy"
	DeploymentUndeploy = "undeploy"
)

// The phases of a deployment request. The first three are open.
const (
	DeploymentScheduled  = "scheduled"
	DeploymentDue        = "due"
	DeploymentInProgress = "in_progress"
	DeploymentSucceeded  = "succeeded"
	DeploymentFailed     = "failed"
	DeploymentCancelled  = "cancelled"
)

// Why a request was cancelled: deployment_requests.end_reason.
const (
	DeploymentEndHolder          = "holder"
	DeploymentEndAdmin           = "admin"
	DeploymentEndReplaced        = "replaced"
	DeploymentEndHoldReleased    = "hold_released"
	DeploymentEndHoldReleasing   = "hold_releasing"
	DeploymentEndHoldTransferred = "hold_transferred"
)

// openDeployment is the condition of the index deployment_requests_one_open.
const openDeployment = `phase IN ('scheduled', 'due', 'in_progress')`

// latestOfHold is the condition that the row r is the latest request of its
// hold: by the time it was stored, then by id. An id is drawn before the
// integration service is asked, so ids alone do not follow the order of storing.
const latestOfHold = `NOT EXISTS (SELECT 1 FROM deployment_requests later WHERE later.hold_id = r.hold_id
	AND (later.created_at, later.id) > (r.created_at, r.id))`

// ---- deployment_form ----

// DeploymentForm is the single row of deployment_form.
type DeploymentForm struct {
	Revision       int64
	FormatVersion  int
	DefinitionJSON string
	UpdatedBy      *int64
	UpdatedAt      time.Time
}

// GetDeploymentForm returns the saved form, or ErrNotFound when none is saved.
func (q *queries) GetDeploymentForm(ctx context.Context) (DeploymentForm, error) {
	f, err := scanDeploymentForm(q.db.QueryRowContext(ctx,
		`SELECT revision, format_version, definition_json, updated_by, updated_at FROM deployment_form`))
	return f, mapErr(err)
}

// SaveDeploymentForm replaces the form and returns it with its new revision:
// 1 for the first save, one more for each later one.
func (q *queries) SaveDeploymentForm(ctx context.Context, formatVersion int, definitionJSON string, by *int64, now time.Time) (DeploymentForm, error) {
	f, err := scanDeploymentForm(q.db.QueryRowContext(ctx, `INSERT INTO deployment_form
		(id, revision, format_version, definition_json, updated_by, updated_at) VALUES (1, 1, ?, ?, ?, ?)
		ON CONFLICT (id) DO UPDATE SET revision = revision + 1, format_version = excluded.format_version,
		definition_json = excluded.definition_json, updated_by = excluded.updated_by, updated_at = excluded.updated_at
		RETURNING revision, format_version, definition_json, updated_by, updated_at`,
		formatVersion, definitionJSON, nullInt(by), FormatTime(now)))
	return f, mapErr(err)
}

func scanDeploymentForm(r rowScanner) (DeploymentForm, error) {
	var (
		f  DeploymentForm
		by sql.NullInt64
		at string
	)
	err := r.Scan(&f.Revision, &f.FormatVersion, &f.DefinitionJSON, &by, &at)
	if err != nil {
		return f, err
	}
	f.UpdatedBy = nullInt64Ptr(by)
	f.UpdatedAt, err = ParseTime(at)
	return f, err
}

// ---- deployment_testers ----

// DeploymentTester is a row of deployment_testers.
type DeploymentTester struct {
	UserID  int64
	AddedBy *int64
	AddedAt time.Time
}

// AddDeploymentTester names a tester. Naming one twice returns ErrConflict.
func (q *queries) AddDeploymentTester(ctx context.Context, userID int64, by *int64, now time.Time) error {
	_, err := q.db.ExecContext(ctx, `INSERT INTO deployment_testers (user_id, added_by, added_at) VALUES (?, ?, ?)`,
		userID, nullInt(by), FormatTime(now))
	return mapErr(err)
}

// RemoveDeploymentTester removes a tester, or returns ErrNotFound.
func (q *queries) RemoveDeploymentTester(ctx context.Context, userID int64) error {
	res, err := q.db.ExecContext(ctx, `DELETE FROM deployment_testers WHERE user_id = ?`, userID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// ListDeploymentTesters returns the testers in the order they were added.
func (q *queries) ListDeploymentTesters(ctx context.Context) ([]DeploymentTester, error) {
	return collect(ctx, q.db, func(r rowScanner) (DeploymentTester, error) {
		var (
			d  DeploymentTester
			by sql.NullInt64
			at string
		)
		err := r.Scan(&d.UserID, &by, &at)
		if err != nil {
			return d, err
		}
		d.AddedBy = nullInt64Ptr(by)
		d.AddedAt, err = ParseTime(at)
		return d, err
	}, `SELECT user_id, added_by, added_at FROM deployment_testers ORDER BY added_at, user_id`)
}

// IsDeploymentTester reports whether the user is a tester.
func (q *queries) IsDeploymentTester(ctx context.Context, userID int64) (bool, error) {
	var yes bool
	err := q.db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM deployment_testers WHERE user_id = ?)`, userID).Scan(&yes)
	return yes, err
}

// ---- deployment_request_ids, deployment_requests ----

// DeploymentRequest is a row of deployment_requests.
type DeploymentRequest struct {
	ID                 int64 // from NextDeploymentRequestID
	Replaces           *int64
	HoldID             int64
	SetupID            int64
	UserID             int64
	Action             string
	Phase              string
	RunAt              *time.Time // nil: submitted for now
	DueAt              *time.Time // nil while scheduled
	ReleaseWhenDeleted bool
	FormatVersion      int // of FormJSON, AnswersJSON and ResolvedJSON
	FormJSON           string
	AnswersJSON        string // never holds a secret (DEP-5)
	StatusMessage      string
	StatusObservedAt   *time.Time // nil before the first report
	StatusReceivedAt   *time.Time
	StatusService      string     // service account name
	ResolvedJSON       string     // empty when none was reported
	ConfirmedAt        *time.Time // the first poll that agreed with a success; never cleared
	EndReason          string     // a DeploymentEnd value, only when cancelled
	EndedBy            *int64
	EndNote            string // the admin's reason
	CreatedMode        string // testing or on
	CreatedAt          time.Time
	UpdatedAt          time.Time
	EndedAt            *time.Time
}

// Open reports whether the request has not ended.
func (r DeploymentRequest) Open() bool {
	return r.Phase == DeploymentScheduled || r.Phase == DeploymentDue || r.Phase == DeploymentInProgress
}

const deploymentRequestCols = `id, replaces, hold_id, setup_id, user_id, action, phase, run_at, due_at,
	release_when_deleted, format_version, form_json, answers_json, status_message, status_observed_at,
	status_received_at, status_service, resolved_json, confirmed_at, end_reason, ended_by, end_note, created_mode,
	created_at, updated_at, ended_at`

func scanDeploymentRequest(r rowScanner) (DeploymentRequest, error) {
	var (
		d                                        DeploymentRequest
		replaces, endedBy                        sql.NullInt64
		runAt, dueAt, observed, received, ended  sql.NullString
		confirmed                                sql.NullString
		message, service, resolved, reason, note sql.NullString
		created, updated                         string
	)
	err := r.Scan(&d.ID, &replaces, &d.HoldID, &d.SetupID, &d.UserID, &d.Action, &d.Phase, &runAt, &dueAt,
		&d.ReleaseWhenDeleted, &d.FormatVersion, &d.FormJSON, &d.AnswersJSON, &message, &observed,
		&received, &service, &resolved, &confirmed, &reason, &endedBy, &note, &d.CreatedMode,
		&created, &updated, &ended)
	if err != nil {
		return d, err
	}
	d.Replaces, d.EndedBy = nullInt64Ptr(replaces), nullInt64Ptr(endedBy)
	d.StatusMessage, d.StatusService, d.ResolvedJSON = message.String, service.String, resolved.String
	d.EndReason, d.EndNote = reason.String, note.String
	for _, c := range []struct {
		from sql.NullString
		to   **time.Time
	}{{runAt, &d.RunAt}, {dueAt, &d.DueAt}, {observed, &d.StatusObservedAt}, {received, &d.StatusReceivedAt},
		{confirmed, &d.ConfirmedAt}, {ended, &d.EndedAt}} {
		if *c.to, err = parseNullTime(c.from); err != nil {
			return d, err
		}
	}
	if d.CreatedAt, err = ParseTime(created); err != nil {
		return d, err
	}
	d.UpdatedAt, err = ParseTime(updated)
	return d, err
}

// NextDeploymentRequestID draws the id of one submit attempt. An id is never
// handed out twice, also not after its row was pruned. It is a method of Store
// only: the row must be committed before the integration service is called, so
// that an attempt that ends badly still uses its id up.
func (s *Store) NextDeploymentRequestID(ctx context.Context) (int64, error) {
	res, err := s.db.ExecContext(ctx, `INSERT INTO deployment_request_ids DEFAULT VALUES`)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// InsertDeploymentRequest stores a new request, scheduled or due. The columns
// of its status, its confirmation and its end are not written. CreatedAt is
// the time it is stored, and becomes updated_at too. It returns ErrRequestOpen
// when the hold already has an open request.
func (q *queries) InsertDeploymentRequest(ctx context.Context, d DeploymentRequest) error {
	if d.Phase != DeploymentScheduled && d.Phase != DeploymentDue {
		return fmt.Errorf("store: a deployment request cannot start as %q", d.Phase)
	}
	at := FormatTime(d.CreatedAt)
	_, err := q.db.ExecContext(ctx, `INSERT INTO deployment_requests (id, replaces, hold_id, setup_id, user_id,
		action, phase, run_at, due_at, release_when_deleted, format_version, form_json, answers_json,
		created_mode, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		d.ID, nullInt(d.Replaces), d.HoldID, d.SetupID, d.UserID, d.Action, d.Phase, nullTime(d.RunAt), nullTime(d.DueAt),
		boolInt(d.ReleaseWhenDeleted), d.FormatVersion, d.FormJSON, d.AnswersJSON, d.CreatedMode, at, at)
	// The primary key has a code of its own, so this can only be the one
	// unique index of the table.
	var se *sqlite.Error
	if errors.As(err, &se) && se.Code() == sqlite3.SQLITE_CONSTRAINT_UNIQUE {
		return ErrRequestOpen
	}
	return mapErr(err)
}

// GetDeploymentRequest returns a request by id, or ErrNotFound.
func (q *queries) GetDeploymentRequest(ctx context.Context, id int64) (DeploymentRequest, error) {
	return q.oneDeploymentRequest(ctx, `WHERE id = ?`, id)
}

// LatestDeploymentRequest returns the hold's latest request, open or ended,
// or ErrNotFound when it has none.
func (q *queries) LatestDeploymentRequest(ctx context.Context, holdID int64) (DeploymentRequest, error) {
	return q.oneDeploymentRequest(ctx, `WHERE hold_id = ? ORDER BY created_at DESC, id DESC LIMIT 1`, holdID)
}

func (q *queries) oneDeploymentRequest(ctx context.Context, where string, args ...any) (DeploymentRequest, error) {
	d, err := scanDeploymentRequest(q.db.QueryRowContext(ctx,
		`SELECT `+deploymentRequestCols+` FROM deployment_requests `+where, args...))
	return d, mapErr(err)
}

// ListOpenDeploymentRequests returns every open request, oldest id first.
func (q *queries) ListOpenDeploymentRequests(ctx context.Context) ([]DeploymentRequest, error) {
	return collect(ctx, q.db, scanDeploymentRequest,
		`SELECT `+deploymentRequestCols+` FROM deployment_requests WHERE `+openDeployment+` ORDER BY id`)
}

// HasOpenDeploymentRequest reports whether any request is open: while one is,
// the integration routes keep answering with the mode off (DEP-1).
func (q *queries) HasOpenDeploymentRequest(ctx context.Context) (bool, error) {
	var yes bool
	err := q.db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM deployment_requests WHERE `+openDeployment+`)`).Scan(&yes)
	return yes, err
}

// LatestDeploymentRequestsOfUser returns the latest request, open or ended, of
// each of the user's active holds, by hold id. A hold with none is left out.
func (q *queries) LatestDeploymentRequestsOfUser(ctx context.Context, userID int64) (map[int64]DeploymentRequest, error) {
	rows, err := collect(ctx, q.db, scanDeploymentRequest, `SELECT `+deploymentRequestCols+` FROM deployment_requests
		WHERE hold_id IN (SELECT id FROM holds WHERE user_id = ? AND released_at IS NULL)
		ORDER BY created_at, id`, userID)
	if err != nil {
		return nil, err
	}
	out := map[int64]DeploymentRequest{}
	for _, d := range rows {
		out[d.HoldID] = d // the latest comes last
	}
	return out, nil
}

// LastEndedDeploymentRequests returns the request that ended last on each
// setup, by setup id, whatever ended it.
func (q *queries) LastEndedDeploymentRequests(ctx context.Context) ([]DeploymentRequest, error) {
	return q.lastEndedDeploymentRequests(ctx, `ended_at IS NOT NULL`)
}

// LastDeploymentResults is LastEndedDeploymentRequests without the requests
// that were only changed: those live on as the request that replaced them
// (DEP-16, D146).
func (q *queries) LastDeploymentResults(ctx context.Context) ([]DeploymentRequest, error) {
	return q.lastEndedDeploymentRequests(ctx, `ended_at IS NOT NULL AND end_reason IS NOT '`+DeploymentEndReplaced+`'`)
}

func (q *queries) lastEndedDeploymentRequests(ctx context.Context, which string) ([]DeploymentRequest, error) {
	return collect(ctx, q.db, scanDeploymentRequest, `SELECT `+deploymentRequestCols+` FROM (
		SELECT *, ROW_NUMBER() OVER (PARTITION BY setup_id ORDER BY ended_at DESC, id DESC) AS nth
		FROM deployment_requests WHERE `+which+`) WHERE nth = 1 ORDER BY setup_id`)
}

// CountTesterDeploymentRequests counts the requests made while the mode was
// testing that succeeded and that failed (DEP-29).
func (q *queries) CountTesterDeploymentRequests(ctx context.Context) (succeeded, failed int, err error) {
	err = q.db.QueryRowContext(ctx, `SELECT COUNT(*) FILTER (WHERE phase = 'succeeded'), COUNT(*) FILTER (WHERE phase = 'failed')
		FROM deployment_requests WHERE created_mode = 'testing'`).Scan(&succeeded, &failed)
	return succeeded, failed, err
}

// MakeDeploymentRequestsDue moves every scheduled request whose time has come
// to due, with run_at as due_at, and returns them as they now are, earliest
// first. The caller queues their events in the same transaction (A3).
func (tx *Tx) MakeDeploymentRequestsDue(ctx context.Context, now time.Time) ([]DeploymentRequest, error) {
	ids, err := collect(ctx, tx.db, scanID,
		`SELECT id FROM deployment_requests WHERE phase = 'scheduled' AND run_at <= ? ORDER BY run_at, id`, FormatTime(now))
	if err != nil {
		return nil, err
	}
	return tx.updateDeploymentRequests(ctx, ids, `phase = 'due', due_at = run_at, updated_at = ?`, FormatTime(now))
}

// DeploymentStatus is one accepted report of the integration service.
type DeploymentStatus struct {
	Phase        string // in_progress, succeeded or failed
	Message      string
	ObservedAt   time.Time
	ReceivedAt   time.Time
	Service      string // service account name
	ResolvedJSON string // empty leaves the stored value as it is
}

// SetDeploymentStatus records a report on a request that is due or in
// progress and returns the request. In any other phase it changes nothing and
// returns ErrConflict. It does not compare observed times: that is the
// caller's rule, run in the same transaction.
func (q *queries) SetDeploymentStatus(ctx context.Context, id int64, st DeploymentStatus) (DeploymentRequest, error) {
	received := FormatTime(st.ReceivedAt)
	var ended any
	switch st.Phase {
	case DeploymentInProgress:
	case DeploymentSucceeded, DeploymentFailed:
		ended = received
	default:
		return DeploymentRequest{}, fmt.Errorf("store: a report cannot make a deployment request %q", st.Phase)
	}
	d, err := scanDeploymentRequest(q.db.QueryRowContext(ctx, `UPDATE deployment_requests SET phase = ?, status_message = ?,
		status_observed_at = ?, status_received_at = ?, status_service = ?, resolved_json = COALESCE(?, resolved_json),
		updated_at = ?, ended_at = ? WHERE id = ? AND phase IN ('due', 'in_progress') RETURNING `+deploymentRequestCols,
		st.Phase, nullStr(st.Message), FormatTime(st.ObservedAt), received, nullStr(st.Service), nullStr(st.ResolvedJSON),
		received, ended, id))
	return d, q.deploymentRefusal(ctx, id, err)
}

// CancelDeploymentRequest cancels a request whose phase is one of from, and
// returns it. In any other phase it changes nothing and returns ErrConflict.
// by is nil when nobody asked; note is the admin's reason.
func (q *queries) CancelDeploymentRequest(ctx context.Context, id int64, from []string, reason string, by *int64, note string, now time.Time) (DeploymentRequest, error) {
	at := FormatTime(now)
	args := []any{reason, nullInt(by), nullStr(note), at, at, id}
	marks := "NULL" // an empty from matches no phase
	for _, p := range from {
		marks += ", ?"
		args = append(args, p)
	}
	d, err := scanDeploymentRequest(q.db.QueryRowContext(ctx, `UPDATE deployment_requests SET phase = 'cancelled',
		end_reason = ?, ended_by = ?, end_note = ?, updated_at = ?, ended_at = ?
		WHERE id = ? AND `+openDeployment+` AND phase IN (`+marks+`) RETURNING `+deploymentRequestCols, args...))
	return d, q.deploymentRefusal(ctx, id, err)
}

// deploymentRefusal explains an update that matched no row: ErrNotFound when
// there is no such request, ErrConflict when its phase forbids the change.
func (q *queries) deploymentRefusal(ctx context.Context, id int64, err error) error {
	if !errors.Is(err, sql.ErrNoRows) {
		return mapErr(err)
	}
	if _, err := q.GetDeploymentRequest(ctx, id); err != nil {
		return err
	}
	return ErrConflict
}

// CancelOpenDeploymentRequestsForHold ends the open request of a hold that is
// released (hold_released), handed over (hold_transferred) or waiting to be
// released (hold_releasing), and returns what it ended. A request in progress
// survives hold_releasing: the hold is still the holder's (A7). It is a method
// of Tx because it belongs in the transaction that changes the hold; the
// caller queues the events after the commit.
func (tx *Tx) CancelOpenDeploymentRequestsForHold(ctx context.Context, holdID int64, reason string, now time.Time) ([]DeploymentRequest, error) {
	which := openDeployment
	switch reason {
	case DeploymentEndHoldReleased, DeploymentEndHoldTransferred:
	case DeploymentEndHoldReleasing:
		which = `phase IN ('scheduled', 'due')`
	default:
		return nil, fmt.Errorf("store: %q is not a change of a hold", reason)
	}
	ids, err := collect(ctx, tx.db, scanID,
		`SELECT id FROM deployment_requests WHERE hold_id = ? AND `+which+` ORDER BY id`, holdID)
	if err != nil {
		return nil, err
	}
	at := FormatTime(now)
	return tx.updateDeploymentRequests(ctx, ids, `phase = 'cancelled', end_reason = ?, updated_at = ?, ended_at = ?`, reason, at, at)
}

func (tx *Tx) updateDeploymentRequests(ctx context.Context, ids []int64, set string, args ...any) ([]DeploymentRequest, error) {
	var out []DeploymentRequest
	for _, id := range ids {
		d, err := scanDeploymentRequest(tx.db.QueryRowContext(ctx,
			`UPDATE deployment_requests SET `+set+` WHERE id = ? RETURNING `+deploymentRequestCols,
			append(append([]any{}, args...), id)...))
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, nil
}

// HoldsToReleaseAfterUndeploy returns the ids of the active holds whose latest
// request is an undeploy that succeeded with "release when deleted". The poll
// releases those whose setup it does not report (A6).
func (q *queries) HoldsToReleaseAfterUndeploy(ctx context.Context) ([]int64, error) {
	return collect(ctx, q.db, scanID, `SELECT r.hold_id FROM deployment_requests r JOIN holds h ON h.id = r.hold_id
		WHERE h.released_at IS NULL AND r.action = 'undeploy' AND r.phase = 'succeeded' AND r.release_when_deleted = 1
		AND `+latestOfHold+`
		ORDER BY r.hold_id`)
}

// DeploymentRequestsToConfirm returns the successes a poll that started at
// polledAt can confirm, by id: not confirmed yet, reported before that poll,
// and the latest request of an active hold, one pending release included. The
// caller confirms those whose setup is as the request wanted it (A5).
func (q *queries) DeploymentRequestsToConfirm(ctx context.Context, polledAt time.Time) ([]DeploymentRequest, error) {
	return collect(ctx, q.db, scanDeploymentRequest, `SELECT `+deploymentRequestCols+` FROM deployment_requests AS r
		WHERE phase = 'succeeded' AND confirmed_at IS NULL AND status_received_at < ?
		AND hold_id IN (SELECT id FROM holds WHERE released_at IS NULL)
		AND `+latestOfHold+`
		ORDER BY id`, FormatTime(polledAt))
}

// ConfirmDeploymentRequests records that the poll of polledAt agreed with
// these successes. A request that is confirmed already, or did not succeed, is
// left as it is. updated_at does not move: the request itself did not change.
// It is a method of Tx because the poll chooses the ids in the same
// transaction.
func (tx *Tx) ConfirmDeploymentRequests(ctx context.Context, ids []int64, polledAt time.Time) error {
	for _, id := range ids {
		if _, err := tx.db.ExecContext(ctx, `UPDATE deployment_requests SET confirmed_at = ?
			WHERE id = ? AND confirmed_at IS NULL AND phase = 'succeeded'`, FormatTime(polledAt), id); err != nil {
			return err
		}
	}
	return nil
}

func scanID(r rowScanner) (int64, error) {
	var id int64
	err := r.Scan(&id)
	return id, err
}

// ---- deployment_calls ----

// The kinds and outcomes of a call to the integration service.
const (
	DeploymentCallSubmit = "submit"
	DeploymentCallChange = "change"
	DeploymentCallTest   = "test"

	DeploymentCallAccepted     = "accepted"
	DeploymentCallRefused      = "refused"
	DeploymentCallNotDelivered = "not_delivered"
)

// DeploymentCall is a row of deployment_calls: how one call ended, never what
// was sent. Message is Hourglass's own text, never the service's (D147).
type DeploymentCall struct {
	ID         int64
	At         time.Time
	Kind       string
	Action     string
	RequestID  *int64 // nil for a test
	SetupName  string // empty for a test
	UserID     *int64
	Outcome    string
	Reason     string // why it was not delivered
	Message    string
	DurationMS int64
}

// InsertDeploymentCall records a call and returns its id.
func (q *queries) InsertDeploymentCall(ctx context.Context, c DeploymentCall) (int64, error) {
	res, err := q.db.ExecContext(ctx, `INSERT INTO deployment_calls
		(at, kind, action, request_id, setup_name, user_id, outcome, reason, message, duration_ms)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, FormatTime(c.At), c.Kind, c.Action, nullInt(c.RequestID),
		nullStr(c.SetupName), nullInt(c.UserID), c.Outcome, nullStr(c.Reason), nullStr(c.Message), c.DurationMS)
	if err != nil {
		return 0, mapErr(err)
	}
	return res.LastInsertId()
}

// ListDeploymentCalls returns the latest calls, newest first.
func (q *queries) ListDeploymentCalls(ctx context.Context, limit int) ([]DeploymentCall, error) {
	return q.deploymentCalls(ctx, `ORDER BY id DESC LIMIT ?`, limit)
}

// LastDeploymentTestCall returns the latest test request, or ErrNotFound.
func (q *queries) LastDeploymentTestCall(ctx context.Context) (DeploymentCall, error) {
	cs, err := q.deploymentCalls(ctx, `WHERE kind = 'test' ORDER BY id DESC LIMIT 1`)
	if err != nil {
		return DeploymentCall{}, err
	}
	if len(cs) == 0 {
		return DeploymentCall{}, ErrNotFound
	}
	return cs[0], nil
}

func (q *queries) deploymentCalls(ctx context.Context, tail string, args ...any) ([]DeploymentCall, error) {
	return collect(ctx, q.db, func(r rowScanner) (DeploymentCall, error) {
		var (
			c                      DeploymentCall
			at                     string
			request, user          sql.NullInt64
			setup, reason, message sql.NullString
		)
		err := r.Scan(&c.ID, &at, &c.Kind, &c.Action, &request, &setup, &user, &c.Outcome, &reason, &message, &c.DurationMS)
		if err != nil {
			return c, err
		}
		c.RequestID, c.UserID = nullInt64Ptr(request), nullInt64Ptr(user)
		c.SetupName, c.Reason, c.Message = setup.String, reason.String, message.String
		c.At, err = ParseTime(at)
		return c, err
	}, `SELECT id, at, kind, action, request_id, setup_name, user_id, outcome, reason, message, duration_ms
		FROM deployment_calls `+tail, args...)
}

// ---- retention ----

// PruneDeployments deletes the calls made before cutoff, the requests that
// ended before it and the request ids drawn before it, and returns how many
// rows went. An open request is never deleted, and neither is the latest request
// of a hold that has not ended, however old: a hold is released from it when
// its setup is gone (DEP-19). Once a later request exists or the hold has
// ended, it goes like any other. An id row has no time of its
// own; ids only grow, so every id up to the highest one seen on a call or a
// request from before cutoff is older than cutoff too.
func (q *queries) PruneDeployments(ctx context.Context, cutoff time.Time) (int64, error) {
	at := FormatTime(cutoff)
	var total int64
	err := q.atomic(ctx, func(q *queries) error {
		for _, stmt := range []string{ // the ids first: they are dated by the other two
			`DELETE FROM deployment_request_ids WHERE id <= (SELECT MAX(id) FROM (
				SELECT request_id AS id FROM deployment_calls WHERE at < ?1
				UNION ALL SELECT id FROM deployment_requests WHERE created_at < ?1))`,
			`DELETE FROM deployment_calls WHERE at < ?1`,
			`DELETE FROM deployment_requests AS r WHERE ended_at < ?1
				AND NOT (hold_id IN (SELECT id FROM holds WHERE released_at IS NULL) AND ` + latestOfHold + `)`,
		} {
			res, err := q.db.ExecContext(ctx, stmt, at)
			if err != nil {
				return err
			}
			n, err := res.RowsAffected()
			if err != nil {
				return err
			}
			total += n
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return total, nil
}
