-- SPDX-License-Identifier: MIT
-- An offer belongs to this hold only. A later holder cannot inherit it.
ALTER TABLE holds ADD COLUMN transfer_to INTEGER REFERENCES users(id);
