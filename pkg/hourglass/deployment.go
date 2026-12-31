// SPDX-License-Identifier: MIT

package hourglass

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

// DeploymentReceiver is implemented by a Hook that answers deployment
// requests. It is optional, and at most one configured hook may implement it.
//
// The call is made while a developer waits, with a 30-second limit; a receiver
// must return when ctx ends. It is not an event: no other hook sees it and
// nothing about it is stored as a delivery. The answers can hold secrets, which
// a receiver must not log or put in an error.
//
// An error means the call was not delivered. A *ReceiverError says why. The
// core shows and stores its Reason and HTTPStatus, and no other text of any
// error.
type DeploymentReceiver interface {
	ReceiveDeploymentRequest(ctx context.Context, call DeploymentCall) (DeploymentAnswer, error)
}

// The actions of a deployment request.
const (
	DeploymentDeploy   = "deploy"
	DeploymentUndeploy = "undeploy"
)

// DeploymentSubmitType is the "type" of a DeploymentCall's JSON form. It is
// not an event type and is not in EventTypes.
const DeploymentSubmitType = "deployment_request.submit"

// DeploymentCall is one deployment request, put to the receiver to accept or
// refuse.
type DeploymentCall struct {
	// Test marks a request an admin sends to check the receiver: validate it
	// and do nothing else. Its request id is 0, and Setup and Hold are nil.
	Test    bool
	Time    time.Time
	Request DeploymentRequest
	User    *User
	Setup   *Setup
	Hold    *Hold
}

// DeploymentRequest is what is asked for.
type DeploymentRequest struct {
	ID                 int64      // never used twice; 0 for a test
	Replaces           *int64     // the scheduled request this one would replace
	Action             string     // DeploymentDeploy or DeploymentUndeploy
	RunAt              *time.Time // nil means now
	ReleaseWhenDeleted bool
	Answers            map[string]FieldAnswer // by field key
}

// FieldAnswer is the answer to one field of the form. Exactly one member is
// set, so a preset is never mistaken for typed text.
type FieldAnswer struct {
	Choice  *string `json:"choice,omitempty"`
	Text    *string `json:"text,omitempty"`
	Preset  *string `json:"preset,omitempty"` // the preset's key
	Secret  *string `json:"secret,omitempty"` // never log or store it
	Checked *bool   `json:"checked,omitempty"`
}

// DeploymentAnswer is the receiver's decision.
type DeploymentAnswer struct {
	Accepted bool
	Message  string            // why it was refused, for the developer
	Fields   map[string]string // a message per field key
}

// The reasons of a ReceiverError.
const (
	ReceiverUnreachable  = "unreachable"   // no connection
	ReceiverTimeout      = "timeout"       // no answer in time
	ReceiverCertificate  = "certificate"   // the TLS certificate was not accepted
	ReceiverStatus       = "status"        // an HTTP status that is not a success
	ReceiverInvalidReply = "invalid_reply" // an answer that is not a decision
)

// ReceiverError says why a deployment request was not delivered.
type ReceiverError struct {
	Reason     string // one of the Receiver* constants
	HTTPStatus int    // for ReceiverStatus only
	// Detail is for the receiver's own tests and callers. It must hold nothing
	// the far end wrote. The core neither shows, stores nor logs it.
	Detail string
}

func (e *ReceiverError) Error() string {
	s := "deployment request not delivered: " + e.Reason
	if e.HTTPStatus != 0 {
		s += fmt.Sprintf(" %d", e.HTTPStatus)
	}
	if e.Detail != "" {
		s += ": " + e.Detail
	}
	return s
}

// msTime is a time as the API writes it: UTC, with milliseconds.
type msTime time.Time

func (t msTime) MarshalJSON() ([]byte, error) {
	return json.Marshal(time.Time(t).UTC().Format("2006-01-02T15:04:05.000Z"))
}

type deploymentCallJSON struct {
	Type    string                `json:"type"`
	Time    msTime                `json:"time"`
	Test    bool                  `json:"test"`
	Request deploymentRequestJSON `json:"request"`
	User    *userJSON             `json:"user"`
	Setup   *setupJSON            `json:"setup"`
	Hold    *holdJSON             `json:"hold"`
}

type deploymentRequestJSON struct {
	ID                 int64                  `json:"id"`
	Replaces           *int64                 `json:"replaces"`
	Action             string                 `json:"action"`
	RunAt              *msTime                `json:"run_at"`
	ReleaseWhenDeleted bool                   `json:"release_when_deleted"`
	Answers            map[string]FieldAnswer `json:"answers"`
}

// MarshalJSON encodes the call as the webhook hook sends it. It holds the
// secrets of the request in the clear.
//
//	{
//	  "type": "deployment_request.submit",
//	  "time": "2026-01-02T03:04:05.000Z",
//	  "test": false,
//	  "request": {"id": 41, "replaces": null, "action": "deploy",
//	              "run_at": "..." | null,                      // null: now
//	              "release_when_deleted": false,
//	              "answers": {"<field key>": {"choice": "..."}}}, // always an object
//	  "user": {...}, "setup": {...} | null, "hold": {...} | null // as in an Event
//	}
func (c DeploymentCall) MarshalJSON() ([]byte, error) {
	r := c.Request
	j := deploymentCallJSON{
		Type: DeploymentSubmitType, Time: msTime(c.Time), Test: c.Test,
		Request: deploymentRequestJSON{ID: r.ID, Replaces: r.Replaces, Action: r.Action, RunAt: (*msTime)(r.RunAt),
			ReleaseWhenDeleted: r.ReleaseWhenDeleted, Answers: r.Answers},
		User: userToJSON(c.User), Setup: setupToJSON(c.Setup), Hold: holdToJSON(c.Hold),
	}
	if j.Request.Answers == nil {
		j.Request.Answers = map[string]FieldAnswer{}
	}
	return json.Marshal(j)
}
