// SPDX-License-Identifier: MIT

// Package deployments carries deployment requests to the integration service
// (docs/design/deployment-requests.md, sections C and F) and decides who may
// ask for one (section D1). It logs outcomes and ids, never a body, an answer or the text of a receiver's error.
package deployments

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"github.com/panset/hourglass/internal/deployform"
	"github.com/panset/hourglass/internal/store"
	"github.com/panset/hourglass/pkg/hourglass"
)

const (
	// CallTimeout is how long the integration service has to answer.
	CallTimeout = 30 * time.Second
	// MaxMessage bounds, in characters, each text of the service a person sees.
	MaxMessage = 500
	// logTimeout bounds the write of the call's row, also during a shutdown.
	logTimeout = 5 * time.Second

	refusedMessage = "Automation did not accept this request."
)

// Receiver is the configured hook that answers deployment requests.
type Receiver interface {
	hourglass.Hook
	hourglass.DeploymentReceiver
}

// FindReceiver returns the one receiver among the configured hooks, or nil.
// Two are an error that names both.
func FindReceiver(hooks []hourglass.Hook) (Receiver, error) {
	var found Receiver
	at := 0
	for i, h := range hooks {
		r, ok := h.(Receiver)
		if !ok {
			continue
		}
		if found != nil {
			return nil, fmt.Errorf("hooks[%d] (%s) and hooks[%d] (%s) both receive deployment requests; only one hook may",
				at, found.Name(), i, h.Name())
		}
		found, at = r, i
	}
	return found, nil
}

// Deps is what the service needs.
type Deps struct {
	Store    *store.Store
	Receiver Receiver // nil when no hook is one
	Clock    interface{ Now() time.Time }
	Logger   *slog.Logger  // nil discards
	Timeout  time.Duration // of a call; 0 means CallTimeout
	// After is how Run waits between passes; nil means time.After.
	After func(time.Duration) <-chan time.Time
}

// Service makes the calls to the integration service and keeps the requests.
type Service struct {
	d Deps
	// Set once by Connect.
	events Emitter
	poll   func() PollView
	// ctx is the context of every call. It belongs to the process, so a
	// browser that goes away cancels nothing and a shutdown cancels all.
	ctx  context.Context
	stop context.CancelFunc
}

// New returns a service that makes calls until Close. Without a receiver it
// logs a warning when the mode is not off.
func New(d Deps) *Service {
	if d.Logger == nil {
		d.Logger = slog.New(slog.DiscardHandler)
	}
	if d.Timeout == 0 {
		d.Timeout = CallTimeout
	}
	if d.After == nil {
		d.After = time.After
	}
	s := &Service{d: d}
	s.ctx, s.stop = context.WithCancel(context.Background())
	s.warnWithoutReceiver()
	return s
}

// Close cancels the calls in flight, which end as not delivered, and every
// later one. Close it before the store: each call still writes its row.
func (s *Service) Close() { s.stop() }

// ReceiverName returns the name of the configured receiver; ok is false when
// there is none.
func (s *Service) ReceiverName() (name string, ok bool) {
	if s.d.Receiver == nil {
		return "", false
	}
	return s.d.Receiver.Name(), true
}

// Result is how a call ended. Its texts are redacted, and shown only to the
// person who typed the answers: the call's row does not keep them (D147).
type Result struct {
	Outcome string // a store.DeploymentCall* outcome
	// Message and Fields are what the service wrote with a refusal; Message is
	// never empty then. Fields holds only keys of the form.
	Message string
	Fields  map[string]string
	// Reason is a hourglass.Receiver* reason, set only when not delivered.
	Reason     string
	HTTPStatus int // only when Reason is "status"
	Duration   time.Duration
}

// Call puts one request to the integration service and logs how it ended in
// deployment_calls. kind is a store.DeploymentCall* kind; form is the form the
// answers were given to, empty for an undeploy. It takes no context on purpose:
// see Service.ctx. There must be a receiver.
//
// This is the only place that sees what the receiver returned.
func (s *Service) Call(kind string, call hourglass.DeploymentCall, form deployform.Form) Result {
	secrets := newRedactor(call.Request.Answers) // before the receiver has the map
	at, started := s.d.Clock.Now(), time.Now()
	answer, err := s.receive(call)
	res := Result{Duration: time.Since(started)}
	switch {
	case err != nil:
		res.Outcome = store.DeploymentCallNotDelivered
		res.Reason, res.HTTPStatus = err.Reason, err.HTTPStatus
	case answer.Accepted:
		res.Outcome = store.DeploymentCallAccepted
	default:
		res.Outcome = store.DeploymentCallRefused
		if res.Message = secrets.text(answer.Message, MaxMessage); res.Message == "" {
			res.Message = refusedMessage
		}
		for _, fd := range form.Fields {
			if m := secrets.text(answer.Fields[fd.Key], MaxMessage); m != "" {
				if res.Fields == nil {
					res.Fields = map[string]string{}
				}
				res.Fields[fd.Key] = m
			}
		}
	}
	s.log(kind, call, at, res)
	return res
}

// receive calls the receiver and returns within the time limit even when the
// receiver does not. The error it returns holds only a known reason and a
// status code: no text of the receiver's error and no panic value.
func (s *Service) receive(call hourglass.DeploymentCall) (hourglass.DeploymentAnswer, *hourglass.ReceiverError) {
	type result struct {
		answer hourglass.DeploymentAnswer
		err    *hourglass.ReceiverError
	}
	ctx, cancel := context.WithTimeout(s.ctx, s.d.Timeout)
	defer cancel()
	done := make(chan result, 1)
	go func() {
		defer func() {
			if recover() != nil { // the value can hold an answer, so it is dropped
				s.d.Logger.Error("the deployment receiver panicked", "request_id", call.Request.ID)
				done <- result{err: &hourglass.ReceiverError{Reason: hourglass.ReceiverInvalidReply}}
			}
		}()
		a, err := s.d.Receiver.ReceiveDeploymentRequest(ctx, call)
		done <- result{a, reasonOf(ctx, err)}
	}()
	select {
	case r := <-done:
		return r.answer, r.err
	case <-ctx.Done():
		return hourglass.DeploymentAnswer{}, &hourglass.ReceiverError{Reason: hourglass.ReceiverTimeout}
	}
}

// reasonOf reduces a receiver's error to a known reason and a status code.
func reasonOf(ctx context.Context, err error) *hourglass.ReceiverError {
	if err == nil {
		return nil
	}
	var re *hourglass.ReceiverError
	if errors.As(err, &re) && re != nil {
		switch re.Reason {
		case hourglass.ReceiverUnreachable, hourglass.ReceiverTimeout, hourglass.ReceiverCertificate, hourglass.ReceiverInvalidReply:
			return &hourglass.ReceiverError{Reason: re.Reason}
		case hourglass.ReceiverStatus:
			if re.HTTPStatus >= 100 && re.HTTPStatus <= 999 {
				return &hourglass.ReceiverError{Reason: re.Reason, HTTPStatus: re.HTTPStatus}
			}
			return &hourglass.ReceiverError{Reason: hourglass.ReceiverInvalidReply}
		}
	}
	if ctx.Err() != nil || errors.Is(err, context.DeadlineExceeded) {
		return &hourglass.ReceiverError{Reason: hourglass.ReceiverTimeout}
	}
	return &hourglass.ReceiverError{Reason: hourglass.ReceiverUnreachable}
}

// log writes the call's row and one log line. Neither has any text of the
// service: of a refusal the row says only that the call was refused, because a
// secret the service repeats in a changed form cannot be recognised (D147). A
// row that cannot be written does not change how the call ended.
func (s *Service) log(kind string, call hourglass.DeploymentCall, at time.Time, res Result) {
	row := store.DeploymentCall{At: at, Kind: kind, Action: call.Request.Action, Outcome: res.Outcome,
		Reason: res.Reason, DurationMS: res.Duration.Milliseconds()}
	if res.HTTPStatus != 0 {
		row.Message = "HTTP " + strconv.Itoa(res.HTTPStatus)
	}
	if call.Request.ID != 0 {
		row.RequestID = &call.Request.ID
	}
	if call.User != nil {
		row.UserID = &call.User.ID
	}
	if call.Setup != nil {
		row.SetupName = call.Setup.Name
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(s.ctx), logTimeout)
	defer cancel()
	if _, err := s.d.Store.InsertDeploymentCall(ctx, row); err != nil {
		s.d.Logger.Error("a deployment call could not be recorded", "kind", kind, "request_id", call.Request.ID, "err", err)
	}
	attrs := []any{"kind", kind, "action", row.Action, "request_id", call.Request.ID, "outcome", res.Outcome,
		"duration_ms", row.DurationMS}
	if res.Reason != "" {
		attrs = append(attrs, "reason", res.Reason)
	}
	if res.HTTPStatus != 0 {
		attrs = append(attrs, "http_status", res.HTTPStatus)
	}
	s.d.Logger.Info("deployment call", attrs...)
}

// ToAnswers turns checked answers into what the receiver gets. Nothing is
// shared, so a receiver that keeps or changes them changes nothing here.
func ToAnswers(clean map[string]deployform.Answer) map[string]hourglass.FieldAnswer {
	out := make(map[string]hourglass.FieldAnswer, len(clean))
	for k, a := range clean {
		out[k] = hourglass.FieldAnswer{Choice: clone(a.Choice), Text: clone(a.Text), Preset: clone(a.Preset),
			Secret: clone(a.Secret), Checked: clone(a.Checked)}
	}
	return out
}

func clone[T any](p *T) *T {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}
