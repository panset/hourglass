// SPDX-License-Identifier: MIT

package holds

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/panset/hourglass/internal/store"
	"github.com/panset/hourglass/pkg/hourglass"
)

// Transfer never lets a holder assign charges unilaterally. The owner
// offers to one account, either party can cancel, and only that account
// can accept. Pending offers do not reserve capacity for the recipient.
func (s *Service) Transfer(ctx context.Context, actor, id int64, action, email string, version int64) error {
	email = strings.TrimSpace(email)
	if action != "offer" && email != "" {
		return refuse(CodeValidation, "Provide an email only when offering a transfer.")
	}
	if action == "offer" && version != 0 {
		return refuse(CodeValidation, "Do not send an offer version when creating an offer.")
	}
	if action == "accept" {
		return s.acceptTransfer(ctx, actor, id, version)
	}
	return s.d.Store.Tx(ctx, func(tx *store.Tx) error {
		h, err := transferHold(ctx, tx, id)
		if err != nil {
			return err
		}
		if actor != h.UserID && !(action == "cancel" && h.TransferTo != nil && *h.TransferTo == actor) {
			return refuse(CodeForbidden, "You cannot change this transfer.")
		}
		switch action {
		case "cancel":
			if h.TransferTo == nil {
				return refuse(CodeConflict, "There is no pending transfer.")
			}
			if err := checkOffer(h, version); err != nil {
				return err
			}
			return tx.SetTransferRecipient(ctx, id, nil)
		case "offer":
			if h.TransferTo != nil {
				return refuse(CodeConflict, "Cancel the current transfer before offering another.")
			}
			if email == "" {
				return refuse(CodeValidation, "Enter the recipient’s sign-in email.")
			}
			recipient, err := tx.ActiveUserByEmail(ctx, email)
			if errors.Is(err, store.ErrNotFound) {
				return refuse(CodeValidation, "Enter the email of an eligible teammate.")
			}
			if err != nil {
				return err
			}
			if recipient.ID == actor {
				return refuse(CodeValidation, "Choose someone other than yourself.")
			}
			roles, err := tx.GetUserRoles(ctx, recipient.ID)
			if err != nil {
				return err
			}
			if !store.IsAcquirer(roles) {
				return refuse(CodeValidation, "Enter the email of an eligible teammate.")
			}
			setup, err := tx.GetSetup(ctx, h.SetupID)
			if err != nil {
				return err
			}
			if !setup.Enabled {
				return refuse(CodeSetupDisabled, "This setup is disabled.")
			}
			return tx.SetTransferRecipient(ctx, id, &recipient.ID)
		default:
			return refuse(CodeValidation, "Choose offer, accept or cancel.")
		}
	})
}

func transferHold(ctx context.Context, tx *store.Tx, id int64) (Hold, error) {
	h, err := tx.GetHold(ctx, id)
	if errors.Is(err, store.ErrNotFound) {
		return Hold{}, refuse(CodeNotFound, "Hold not found.")
	}
	if err != nil {
		return Hold{}, err
	}
	if h.ReleasedAt != nil || Pending(h) {
		return Hold{}, refuse(CodeConflict, "This hold is released or awaiting release.")
	}
	return h, nil
}

func checkOffer(h Hold, version int64) error {
	if version <= 0 {
		return refuse(CodeValidation, "An offer version is required.")
	}
	if h.OfferVersion != version {
		return refuse(CodeConflict, "This offer has changed. Review the latest transfer on the Setups page.")
	}
	return nil
}

func (s *Service) acceptTransfer(ctx context.Context, actor, id, version int64) error {
	var prev, next Hold
	var user *hourglass.User
	var setup *hourglass.Setup

	// Check twice: a release, cancellation, poll, or another acquisition
	// can commit while a veto hook runs outside the write transaction.
	check := func(tx *store.Tx) error {
		h, err := transferHold(ctx, tx, id)
		if err != nil {
			return err
		}
		if h.TransferTo == nil || *h.TransferTo != actor {
			return refuse(CodeForbidden, "This transfer is not available to you.")
		}
		if err := checkOffer(h, version); err != nil {
			return err
		}
		u, err := tx.GetUser(ctx, actor)
		if err != nil {
			return err
		}
		roles, err := tx.GetUserRoles(ctx, actor)
		if err != nil {
			return err
		}
		if u.Status != store.StatusActive || u.AuthSource != store.AuthOIDC || !store.IsAcquirer(roles) {
			return refuse(CodeForbidden, "You cannot acquire setups.")
		}
		row, err := tx.GetSetup(ctx, h.SetupID)
		if err != nil {
			return err
		}
		if !row.Enabled {
			return refuse(CodeSetupDisabled, "This setup is disabled.")
		}
		if _, err := checkCapacity(ctx, tx, u); err != nil {
			return err
		}
		prev, user, setup = h, hgUser(u, roles), hgSetup(row)
		return nil
	}
	if err := s.d.Store.Tx(ctx, check); err != nil {
		return err
	}
	if err := s.vetoAcquire(ctx, user, setup, s.d.Clock.Now()); err != nil {
		return err
	}

	var now time.Time
	var ended []hourglass.Event
	err := s.d.Store.Tx(ctx, func(tx *store.Tx) error {
		if err := check(tx); err != nil {
			return err
		}
		now = s.d.Clock.Now().UTC().Truncate(time.Millisecond)
		// Separate hold IDs preserve history and make stale release requests
		// harmless. No reader can observe the setup free between owners.
		if err := tx.ReleaseHold(ctx, id, &prev.UserID, "Ownership transferred", now); err != nil {
			return err
		}
		// An open deployment request was the previous holder's, with their
		// answers. It ends with their hold (DEP-20).
		old, err := tx.GetHold(ctx, id)
		if err != nil {
			return err
		}
		if ended, err = s.endRequests(ctx, tx, old, store.DeploymentEndHoldTransferred, now); err != nil {
			return err
		}
		next, err = tx.ContinueHold(ctx, prev, actor, now)
		if err != nil {
			return err
		}
		snapshot := func(h Hold) string {
			b, _ := json.Marshal(map[string]any{"setup": setup.Name, "hold_id": h.ID, "user_id": h.UserID})
			return string(b)
		}
		_, err = tx.AppendAudit(ctx, store.AuditEntry{ActorID: &actor, Action: "hold.transfer",
			Target: fmt.Sprintf("hold:%d", id), BeforeJSON: snapshot(prev), AfterJSON: snapshot(next)}, now)
		return err
	})
	if err != nil {
		return err
	}
	s.emitAll(ended)
	s.emit(hourglass.Event{Type: hourglass.EventHoldTransferred, Time: now, User: user, Setup: setup,
		Hold: hgHold(next, setup.Name), Data: map[string]any{"previous_hold_id": id, "previous_user_id": prev.UserID}})
	return nil
}
