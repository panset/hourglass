-- SPDX-License-Identifier: MIT
-- Manager roles (docs/design/manager-roles.md; MGR-1, MGR-2, MGR-8, D108).
-- One file on purpose: the runner applies each file in one transaction with
-- its schema_migrations row, so the whole upgrade commits or nothing does and
-- a failure leaves schema version 8, which v1.6.1 still opens.
-- Order matters: the ledger rebuild references transfers, so the new tables
-- come before it.

-- 1. user_roles gains 'manager'. SQLite cannot alter a CHECK, so the table is
--    copied with every row kept. Nothing references user_roles, and it has no
--    index or trigger besides its primary key.
CREATE TABLE user_roles_new (
    user_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    role    TEXT NOT NULL CHECK (role IN ('developer', 'admin', 'manager')),
    PRIMARY KEY (user_id, role)
);
INSERT INTO user_roles_new (user_id, role) SELECT user_id, role FROM user_roles ORDER BY rowid;
DROP TABLE user_roles;
ALTER TABLE user_roles_new RENAME TO user_roles;

-- 2. New tables. No ON DELETE CASCADE: users are never deleted, and a future
--    delete must fail rather than drop history.
CREATE TABLE reporting_lines (
    user_id    INTEGER PRIMARY KEY REFERENCES users (id),   -- at most one manager each
    manager_id INTEGER NOT NULL REFERENCES users (id),
    created_by INTEGER REFERENCES users (id),
    created_at TEXT NOT NULL,
    CHECK (user_id <> manager_id)
);
CREATE INDEX reporting_lines_manager ON reporting_lines (manager_id);

-- A row exists once an admin has set an amount ("set", even to 0); no row
-- means "never set" and counts as 0. Removing the manager role deletes it.
CREATE TABLE manager_monthly_tokens (
    user_id    INTEGER PRIMARY KEY REFERENCES users (id),
    amount_mt  INTEGER NOT NULL CHECK (amount_mt >= 0),
    updated_by INTEGER REFERENCES users (id),
    updated_at TEXT NOT NULL
);

CREATE TABLE transfers (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    period     TEXT NOT NULL CHECK (period GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]'),
    direction  TEXT NOT NULL CHECK (direction IN ('assignment', 'takeback')),
    kind       TEXT NOT NULL CHECK (kind IN ('own', 'team')),
    manager_id INTEGER NOT NULL REFERENCES users (id),   -- the acting manager
    user_id    INTEGER NOT NULL REFERENCES users (id),   -- the team member
    amount_mt  INTEGER NOT NULL CHECK (amount_mt > 0),
    reason     TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL,
    CHECK (manager_id <> user_id),
    CHECK (direction = 'assignment' OR reason <> '')      -- MGR-7: take-back needs a reason
);
CREATE INDEX transfers_net ON transfers (period, user_id, manager_id, kind, direction, amount_mt);
CREATE TRIGGER transfers_no_update BEFORE UPDATE ON transfers
BEGIN
    SELECT RAISE(ABORT, 'transfers are append-only');
END;
CREATE TRIGGER transfers_no_delete BEFORE DELETE ON transfers
BEGIN
    SELECT RAISE(ABORT, 'transfers are append-only');
END;
CREATE TRIGGER transfers_no_replace BEFORE INSERT ON transfers
WHEN NEW.id IS NOT NULL AND EXISTS (SELECT 1 FROM transfers WHERE id = NEW.id)
BEGIN
    SELECT RAISE(ABORT, 'transfers are append-only');
END;

CREATE TABLE team_token_ledger (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    manager_id  INTEGER NOT NULL REFERENCES users (id),  -- whose team tokens
    period      TEXT NOT NULL CHECK (period GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]'),
    type        TEXT NOT NULL CHECK (type IN ('monthly', 'grant', 'assignment', 'takeback', 'expiry')),
    amount_mt   INTEGER NOT NULL,
    transfer_id INTEGER REFERENCES transfers (id),
    actor_id    INTEGER REFERENCES users (id),
    reason      TEXT NOT NULL DEFAULT '',
    created_at  TEXT NOT NULL,
    CHECK ((type IN ('assignment', 'takeback')) = (transfer_id IS NOT NULL))
);
CREATE INDEX team_token_ledger_manager_period ON team_token_ledger (manager_id, period, type, amount_mt);
CREATE INDEX team_token_ledger_period_type ON team_token_ledger (period, type);
CREATE TRIGGER team_token_ledger_no_update BEFORE UPDATE ON team_token_ledger
BEGIN
    SELECT RAISE(ABORT, 'team token ledger is append-only');
END;
CREATE TRIGGER team_token_ledger_no_delete BEFORE DELETE ON team_token_ledger
BEGIN
    SELECT RAISE(ABORT, 'team token ledger is append-only');
END;
CREATE TRIGGER team_token_ledger_no_replace BEFORE INSERT ON team_token_ledger
WHEN NEW.id IS NOT NULL AND EXISTS (SELECT 1 FROM team_token_ledger WHERE id = NEW.id)
BEGIN
    SELECT RAISE(ABORT, 'team token ledger is append-only');
END;

-- 3. ledger gains the types 'assignment' and 'takeback' and the column
--    transfer_id. Rebuilt with every row, id and column kept. The
--    AUTOINCREMENT high-water mark is carried over so an id removed by
--    compaction (D69) is never reused. users.balance_mt is not touched: no
--    period's sum changes. Indexes and triggers are recreated exactly as 0002,
--    0003 and 0006 left them; no new index (nothing reads ledger by transfer).
DROP TRIGGER ledger_no_update;
DROP TRIGGER ledger_no_delete;
DROP TRIGGER ledger_no_replace;

CREATE TABLE ledger_new (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id      INTEGER NOT NULL REFERENCES users (id),
    period       TEXT NOT NULL CHECK (period GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]'),
    type         TEXT NOT NULL CHECK (type IN ('allowance', 'grant', 'debit', 'expiry', 'carryover', 'reset',
                                               'assignment', 'takeback')),
    amount_mt    INTEGER NOT NULL,
    hold_id      INTEGER REFERENCES holds (id),
    actor_id     INTEGER REFERENCES users (id),
    reason       TEXT NOT NULL DEFAULT '',
    created_at   TEXT NOT NULL,
    rollup_count INTEGER,
    transfer_id  INTEGER REFERENCES transfers (id),
    CHECK ((type IN ('assignment', 'takeback')) = (transfer_id IS NOT NULL))
);

INSERT INTO ledger_new (id, user_id, period, type, amount_mt, hold_id, actor_id, reason, created_at, rollup_count)
    SELECT id, user_id, period, type, amount_mt, hold_id, actor_id, reason, created_at, rollup_count
    FROM ledger ORDER BY id;

INSERT INTO sqlite_sequence (name, seq)
    SELECT 'ledger_new', 0 WHERE NOT EXISTS (SELECT 1 FROM sqlite_sequence WHERE name = 'ledger_new');
UPDATE sqlite_sequence
    SET seq = MAX(seq, COALESCE((SELECT seq FROM sqlite_sequence WHERE name = 'ledger'), 0))
    WHERE name = 'ledger_new';

DROP TABLE ledger;
ALTER TABLE ledger_new RENAME TO ledger;

CREATE INDEX ledger_user_period_type ON ledger (user_id, period, type, amount_mt);
CREATE INDEX ledger_hold_type ON ledger (hold_id, type, amount_mt);
CREATE INDEX ledger_period_type ON ledger (period, type, amount_mt);
CREATE INDEX ledger_raw_debit_created ON ledger (created_at)
    WHERE type = 'debit' AND rollup_count IS NULL AND hold_id IS NOT NULL;
CREATE INDEX ledger_raw_debit_hold ON ledger (hold_id, created_at)
    WHERE type = 'debit' AND rollup_count IS NULL AND hold_id IS NOT NULL;

CREATE TRIGGER ledger_no_update BEFORE UPDATE ON ledger
BEGIN
    SELECT RAISE(ABORT, 'ledger is append-only');
END;
CREATE TRIGGER ledger_no_delete BEFORE DELETE ON ledger
WHEN OLD.type <> 'debit' OR NOT EXISTS (SELECT 1 FROM ledger_compaction)
BEGIN
    SELECT RAISE(ABORT, 'ledger is append-only');
END;
CREATE TRIGGER ledger_no_replace BEFORE INSERT ON ledger
WHEN NEW.id IS NOT NULL AND EXISTS (SELECT 1 FROM ledger WHERE id = NEW.id)
BEGIN
    SELECT RAISE(ABORT, 'ledger is append-only');
END;
