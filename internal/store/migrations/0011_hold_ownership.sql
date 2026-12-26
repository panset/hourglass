-- SPDX-License-Identifier: MIT
-- Offer versions are scoped to a hold. Cancelling must not reset the counter.
ALTER TABLE holds ADD COLUMN offer_version INTEGER;
ALTER TABLE holds ADD COLUMN previous_hold_id INTEGER REFERENCES holds(id) CHECK (previous_hold_id < id);
ALTER TABLE holds ADD COLUMN setup_acquired_at TEXT;
CREATE UNIQUE INDEX holds_successor ON holds(previous_hold_id) WHERE previous_hold_id IS NOT NULL;

-- Databases that ran the first transfer implementation can have outstanding
-- offers and completed handoffs. Keep the original clock for metering policy.
UPDATE holds SET offer_version = 1 WHERE transfer_to IS NOT NULL;
UPDATE holds
SET previous_hold_id = json_extract(a.before_json, '$.hold_id'),
    setup_acquired_at = acquired_at,
    acquired_at = a.created_at,
    metering_started_at = max(metering_started_at, a.created_at)
FROM audit_log AS a
WHERE a.action = 'hold.transfer' AND holds.id = json_extract(a.after_json, '$.hold_id');
