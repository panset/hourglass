// SPDX-License-Identifier: MIT

package deployments

import (
	"context"
	"slices"
	"time"

	"github.com/panset/hourglass/internal/deployform"
	"github.com/panset/hourglass/internal/holds"
	"github.com/panset/hourglass/internal/store"
)

// What one user may do now, for the responses the pages are built from
// (docs/design/deployment-requests.md, section D3; DEP-1).

// Access answers for one user, from what AccessOf read.
type Access struct {
	Available    bool  // the feature is available to the user
	FormRevision int64 // of the saved form; set only when Available

	s      *Service
	now    time.Time
	latest map[int64]store.DeploymentRequest // by hold; open ones only unless Available
	ended  map[int64]store.DeploymentRequest // the last one ended, by setup; only when Available
}

// HoldAccess is what applies to one of the user's own active holds.
type HoldAccess struct {
	// CanDeploy and CanUndeploy are the checks of section A2 short of the form
	// and the integration service.
	CanDeploy, CanUndeploy bool
	Request                *store.DeploymentRequest // the latest; nil when there is none to show
	Overdue                bool
	CanChange, CanCancel   bool // of Request
}

// AccessOf reads what the user may do. The number of queries does not depend
// on the number of setups or holds.
func (s *Service) AccessOf(ctx context.Context, userID int64) (*Access, error) {
	st := s.d.Store
	a := &Access{s: s, now: s.d.Clock.Now()}
	var err error
	if a.Available, err = s.Available(ctx, st, userID); err != nil {
		return nil, err
	}
	if a.latest, err = st.LatestDeploymentRequestsOfUser(ctx, userID); err != nil {
		return nil, err
	}
	if !a.Available { // only an open request still shows (section D2)
		for id, r := range a.latest {
			if !r.Open() {
				delete(a.latest, id)
			}
		}
		return a, nil
	}
	form, err := st.GetDeploymentForm(ctx)
	if err != nil {
		return nil, err
	}
	a.FormRevision = form.Revision
	ended, err := st.LastEndedDeploymentRequests(ctx)
	if err != nil {
		return nil, err
	}
	a.ended = make(map[int64]store.DeploymentRequest, len(ended))
	for _, r := range ended {
		a.ended[r.SetupID] = r
	}
	return a, nil
}

// deployed is Service.Deployed with what was read.
func (a *Access) deployed(setup store.Setup) (deployed, known bool) {
	if last, ok := a.ended[setup.ID]; ok {
		return a.s.Deployed(setup.Name, &last)
	}
	return a.s.Deployed(setup.Name, nil)
}

// CanAcquireAndDeploy reports whether a deploy would pass the check of the
// deployed state right after the user acquires this free setup.
func (a *Access) CanAcquireAndDeploy(setup store.Setup) bool {
	if !a.Available {
		return false
	}
	deployed, known := a.deployed(setup)
	return known && !deployed
}

// OpenRequest returns the open request of one of the user's active holds, or nil.
func (a *Access) OpenRequest(holdID int64) *store.DeploymentRequest {
	if r, ok := a.latest[holdID]; ok && r.Open() {
		return &r
	}
	return nil
}

// Hold returns what applies to the user's own active hold on setup, or nil
// when nothing does.
func (a *Access) Hold(h store.Hold, setup store.Setup) *HoldAccess {
	out := &HoldAccess{}
	if r, ok := a.latest[h.ID]; ok {
		out.Request, out.Overdue = &r, deployform.Overdue(r, a.now)
		out.CanCancel = holderCanCancel(r, a.now)
	}
	if !a.Available {
		if out.Request == nil {
			return nil
		}
		return out
	}
	deployed, known := a.deployed(setup)
	if !known || holds.Pending(h) {
		return out
	}
	if r := out.Request; r != nil && r.Open() {
		// A change passes the same checks as a new request (section A4).
		out.CanChange = r.Phase == store.DeploymentScheduled && deployed == (r.Action == store.DeploymentUndeploy)
		return out
	}
	out.CanDeploy, out.CanUndeploy = !deployed, deployed
	return out
}

// Requests returns every open request, oldest first, and the last result of
// each setup: the request that ended last, leaving out those that were only
// changed (DEP-16, D146). It answers in every mode.
func (s *Service) Requests(ctx context.Context) (open, last []store.DeploymentRequest, err error) {
	if open, err = s.d.Store.ListOpenDeploymentRequests(ctx); err != nil {
		return nil, nil, err
	}
	if last, err = s.d.Store.LastDeploymentResults(ctx); err != nil {
		return nil, nil, err
	}
	// One that ended between the two reads is listed once.
	open = slices.DeleteFunc(open, func(o store.DeploymentRequest) bool {
		return slices.ContainsFunc(last, func(l store.DeploymentRequest) bool { return l.ID == o.ID })
	})
	return open, last, nil
}

// holderCanCancel reports whether the holder can cancel the request: while it
// is scheduled, or due and overdue (section A4).
func holderCanCancel(r store.DeploymentRequest, now time.Time) bool {
	return r.Phase == store.DeploymentScheduled || deployform.Overdue(r, now)
}
