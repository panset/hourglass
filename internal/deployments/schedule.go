// SPDX-License-Identifier: MIT

package deployments

import (
	"context"
	"time"

	"github.com/panset/hourglass/internal/deployform"
	"github.com/panset/hourglass/internal/store"
)

// DueEvery is how often scheduled requests are looked at, in real time. A
// request must become due within 10 seconds of its time (DEP-13); half of that
// leaves room for a slow pass and for the delivery.
const DueEvery = 5 * time.Second

// Run makes scheduled requests due when their time comes, until ctx ends. The
// first pass is at once, for the requests whose time passed while Hourglass
// was down. Call Connect first, and stop Run before the event queue and the
// store close. The schedule is rows in the database; nothing is kept here.
func (s *Service) Run(ctx context.Context) error {
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		began := time.Now()
		if err := s.RunOnce(ctx); err != nil && ctx.Err() == nil {
			s.d.Logger.Error("scheduled deployment requests could not be made due", "err", err)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-s.d.After(DueEvery - time.Since(began)): // a slow pass does not delay the next
		}
	}
}

// RunOnce makes every scheduled request whose time has come due, whatever the
// mode, and queues deployment_request.due for each inside the transaction. So
// a cancel, which commits later, is never queued ahead of it. An event whose
// transaction then fails is harmless: the next pass makes the request due
// again (section A3).
func (s *Service) RunOnce(ctx context.Context) error {
	// Without an open request there is nothing to take the write lock for.
	if open, err := s.d.Store.HasOpenDeploymentRequest(ctx); err != nil || !open {
		return err
	}
	return s.d.Store.Tx(ctx, func(tx *store.Tx) error {
		now := s.d.Clock.Now()
		due, err := tx.MakeDeploymentRequestsDue(ctx, now)
		if err != nil {
			return err
		}
		for _, req := range due {
			who, err := s.partiesOf(ctx, tx, req)
			if err != nil {
				return err
			}
			e, err := deployform.DueEvent(req, who.user, who.setup, who.hold, now)
			if err != nil { // one unreadable request does not hold up the others
				s.d.Logger.Error("a deployment event could not be built", "request_id", req.ID, "err", err)
				continue
			}
			s.emit(e)
			s.d.Logger.Info("deployment request due", "request_id", req.ID)
		}
		return nil
	})
}
