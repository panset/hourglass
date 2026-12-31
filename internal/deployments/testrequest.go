// SPDX-License-Identifier: MIT

package deployments

import (
	"context"
	"errors"

	"github.com/panset/hourglass/internal/deployform"
	"github.com/panset/hourglass/internal/store"
	"github.com/panset/hourglass/pkg/hourglass"
)

// NotReadyError says what is missing before a request can be sent, or before
// the mode can leave off.
type NotReadyError struct{ NoReceiver, NoForm bool }

// Error names what is missing, as the end of a sentence.
func (e *NotReadyError) Error() string {
	const form, receiver = "no form is saved", "no hook in the config file receives deployment requests"
	switch {
	case e.NoReceiver && e.NoForm:
		return form + ", and " + receiver
	case e.NoReceiver:
		return receiver
	}
	return form
}

// AnswersError is answers the form refuses.
type AnswersError struct {
	Form     deployform.Form
	Problems map[string]string // as deployform.Form.CheckAnswers returns them
}

func (e *AnswersError) Error() string { return "the answers do not fit the form" }

// Test sends the answers as a developer's submit would, marked as a test
// (DEP-28). It works in every mode, needs no hold, and stores nothing but the
// call's row; the caller audits it (D148). ctx covers reading the form, not the call.
func (s *Service) Test(ctx context.Context, user hourglass.User, answers map[string]deployform.Answer) (Result, error) {
	row, err := s.d.Store.GetDeploymentForm(ctx)
	noForm := errors.Is(err, store.ErrNotFound)
	if err != nil && !noForm {
		return Result{}, err
	}
	if noForm || s.d.Receiver == nil {
		return Result{}, &NotReadyError{NoReceiver: s.d.Receiver == nil, NoForm: noForm}
	}
	form, err := deployform.LoadForm(row.FormatVersion, row.DefinitionJSON)
	if err != nil {
		return Result{}, err
	}
	clean, problems := form.CheckAnswers(answers)
	if problems != nil {
		return Result{}, &AnswersError{Form: form, Problems: problems}
	}
	return s.Call(store.DeploymentCallTest, hourglass.DeploymentCall{Test: true, Time: s.d.Clock.Now(), User: &user,
		Request: hourglass.DeploymentRequest{Action: hourglass.DeploymentDeploy, Answers: ToAnswers(clean)}}, form), nil
}
