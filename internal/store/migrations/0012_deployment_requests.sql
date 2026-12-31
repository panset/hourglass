-- SPDX-License-Identifier: MIT
-- Automated deployment requests (docs/design/deployment-requests.md, section
-- E; DEP-30). Only new tables and indexes: no existing object or row is
-- touched. One file, because a migration is all or nothing per file, and a
-- half-applied schema would be refused by the release before it. The mode is a
-- row of settings; none is written here, and no row reads as off.

-- Single row: every save replaces it and adds one to revision. No row means
-- no form is saved.
CREATE TABLE deployment_form (
    id              INTEGER PRIMARY KEY CHECK (id = 1),
    revision        INTEGER NOT NULL,
    format_version  INTEGER NOT NULL,            -- of definition_json
    definition_json TEXT NOT NULL,
    updated_by      INTEGER REFERENCES users (id),
    updated_at      TEXT NOT NULL
);

-- One committed row per submit attempt: the source of request ids.
-- AUTOINCREMENT never hands an id out twice, pruned ones included.
CREATE TABLE deployment_request_ids (
    id INTEGER PRIMARY KEY AUTOINCREMENT
);

CREATE TABLE deployment_testers (
    user_id  INTEGER PRIMARY KEY REFERENCES users (id),
    added_by INTEGER REFERENCES users (id),
    added_at TEXT NOT NULL
);

-- id comes from deployment_request_ids and replaces names an earlier request.
-- Neither is a foreign key: the rows they name are pruned independently.
-- answers_json never holds a secret, only whether one was given.
CREATE TABLE deployment_requests (
    id                   INTEGER PRIMARY KEY,
    replaces             INTEGER,
    hold_id              INTEGER NOT NULL REFERENCES holds (id),
    setup_id             INTEGER NOT NULL REFERENCES setups (id),
    user_id              INTEGER NOT NULL REFERENCES users (id),
    action               TEXT NOT NULL CHECK (action IN ('deploy', 'undeploy')),
    phase                TEXT NOT NULL CHECK (phase IN ('scheduled', 'due', 'in_progress', 'succeeded', 'failed', 'cancelled')),
    run_at               TEXT,                   -- null: submitted for now
    due_at               TEXT,                   -- null while scheduled
    release_when_deleted INTEGER NOT NULL DEFAULT 0,
    format_version       INTEGER NOT NULL,       -- of form_json, answers_json and resolved_json
    form_json            TEXT NOT NULL,
    answers_json         TEXT NOT NULL,
    status_message       TEXT,
    status_observed_at   TEXT,
    status_received_at   TEXT,
    status_service       TEXT,                   -- service account name
    resolved_json        TEXT,
    confirmed_at         TEXT,                   -- the first successful poll that agreed with a success; never cleared
    end_reason           TEXT,
    ended_by             INTEGER REFERENCES users (id),
    end_note             TEXT,
    created_mode         TEXT NOT NULL CHECK (created_mode IN ('testing', 'on')),
    created_at           TEXT NOT NULL,
    updated_at           TEXT NOT NULL,
    ended_at             TEXT
);

-- The outcome of each call to the integration service, never what was sent.
CREATE TABLE deployment_calls (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    at          TEXT NOT NULL,
    kind        TEXT NOT NULL CHECK (kind IN ('submit', 'change', 'test')),
    action      TEXT NOT NULL CHECK (action IN ('deploy', 'undeploy')),
    request_id  INTEGER,                         -- null for a test
    setup_name  TEXT,                            -- null for a test
    user_id     INTEGER REFERENCES users (id),
    outcome     TEXT NOT NULL CHECK (outcome IN ('accepted', 'refused', 'not_delivered')),
    reason      TEXT,
    message     TEXT,
    duration_ms INTEGER NOT NULL
);

-- At most one open request per hold (DEP-11).
CREATE UNIQUE INDEX deployment_requests_one_open ON deployment_requests (hold_id)
    WHERE phase IN ('scheduled', 'due', 'in_progress');
-- The loop that makes scheduled requests due. Keep this the last statement:
-- the failed-migration tests plant an index with its name.
CREATE INDEX deployment_requests_phase_run_at ON deployment_requests (phase, run_at);
