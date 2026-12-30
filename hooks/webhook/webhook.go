// SPDX-License-Identifier: MIT

// Package webhook is a Hook that POSTs each event as JSON to a URL, so
// automation can be added without writing Go. Register it by importing:
//
//	import _ "github.com/panset/hourglass/hooks/webhook"
//
// Config:
//
//	{"url": "https://example.test/hook", "secret": "shared-secret",
//	 "types": ["hold.acquired", "hold.released"]}
//
// url is required (http or https). secret is optional. types is optional and
// defaults to every event (an explicit empty list sends nothing); unknown types are rejected at construction.
//
// Each request is a POST of the Event JSON (see hourglass.Event.MarshalJSON)
// with Content-Type application/json and an X-Hourglass-Event header holding
// the event type. When a secret is set, X-Hourglass-Signature holds
// "sha256=" plus the hex HMAC-SHA256 of the body keyed with the secret. Any
// non-2xx status or transport error is returned as an error carrying the
// status code and at most the first 200 bytes of the response body (secret
// redacted before the cut); transport errors are a generic class such as
// "connection failed" or "timeout" that never includes the URL or host, so a
// vetoing endpoint's message can be shown for hold.acquiring. Redirects are
// not followed. The secret never appears in errors.
//
// With "deployment_requests": true the hook is also the
// hourglass.DeploymentReceiver, the service that answers deployment requests.
// Each request is a POST of the DeploymentCall JSON to the same URL, signed the
// same way, with X-Hourglass-Event: deployment_request.submit. The service
// decides in the body of a 2xx answer:
//
//	{"accepted": true}
//	{"accepted": false, "message": "...", "fields": {"<field key>": "..."}}
//
// Anything else is "not delivered". Its error holds the reason and the status
// code, never anything the far end wrote, because the far end was given the
// developer's secrets. Such a hook gets the deployment_request.* events
// whatever types says.
package webhook

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/panset/hourglass/pkg/hourglass"
)

// Name is the registered name of the hook.
const Name = "webhook"

const (
	maxBody         = 200
	safetyTimeout   = 60 * time.Second // the core applies 30 s through the context
	maxReply        = 64 << 10         // of an answer to a deployment request
	eventHeader     = "X-Hourglass-Event"
	signatureHeader = "X-Hourglass-Signature"
)

func init() {
	hourglass.RegisterHook(Name, New)
}

type config struct {
	URL    string   `json:"url"`
	Secret string   `json:"secret"`
	Types  []string `json:"types"`
	// DeploymentRequests makes the hook the deployment receiver.
	DeploymentRequests bool `json:"deployment_requests"`
}

type hook struct {
	url    string
	secret []byte
	types  map[string]bool // nil means all
	client *http.Client
}

// New is the factory registered under "webhook".
func New(raw json.RawMessage) (hourglass.Hook, error) {
	var c config
	if t := bytes.TrimSpace(raw); len(t) == 0 || string(t) == "null" {
		return nil, errors.New(`webhook: config "url" is required`)
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&c); err != nil {
		return nil, fmt.Errorf("webhook: invalid config: %w", err)
	}
	if dec.More() {
		return nil, errors.New("webhook: invalid config: trailing data")
	}
	if c.URL == "" {
		return nil, errors.New(`webhook: config "url" is required`)
	}
	u, err := url.Parse(c.URL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		// The URL is not echoed: it may carry credentials.
		return nil, errors.New(`webhook: config "url" must be an absolute http or https URL`)
	}
	h := &hook{
		url:    c.URL,
		secret: []byte(c.Secret),
		client: &http.Client{
			Timeout: safetyTimeout,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
	if c.Types != nil {
		known := map[string]bool{}
		for _, t := range hourglass.EventTypes() {
			known[t] = true
		}
		h.types = map[string]bool{}
		for _, t := range c.Types {
			if !known[t] {
				return nil, fmt.Errorf("webhook: unknown event type %q in types (known: %s)", t,
					strings.Join(hourglass.EventTypes(), ", "))
			}
			h.types[t] = true
		}
	}
	if c.DeploymentRequests {
		return &receiver{h}, nil
	}
	return h, nil
}

func (h *hook) Name() string { return Name }

// Handle posts the event unless its type is filtered out.
func (h *hook) Handle(ctx context.Context, e hourglass.Event) error {
	if h.types != nil && !h.types[e.Type] {
		return nil
	}
	body, err := json.Marshal(e)
	if err != nil {
		return fmt.Errorf("webhook: encode event: %w", err)
	}
	resp, err := h.post(ctx, e.Type, body)
	if err != nil {
		// Transport error text can hold the URL or host:port, so only a generic class is returned.
		return fmt.Errorf("webhook: POST failed: %s", transportClass(ctx, err))
	}
	defer resp.Body.Close()
	// Read past the cut by len(secret) so a secret straddling byte maxBody is
	// seen whole and redacted before the excerpt is truncated.
	snippet, _ := io.ReadAll(io.LimitReader(resp.Body, int64(maxBody+len(h.secret))))
	if success(resp) {
		return nil
	}
	msg := string(snippet)
	if len(h.secret) > 0 {
		msg = strings.ReplaceAll(msg, string(h.secret), "[redacted]")
	}
	if len(msg) > maxBody {
		msg = msg[:maxBody]
	}
	msg = strings.TrimSpace(msg)
	if msg == "" {
		return fmt.Errorf("webhook: endpoint returned status %d", resp.StatusCode)
	}
	return fmt.Errorf("webhook: endpoint returned status %d: %s", resp.StatusCode, msg)
}

// post sends one signed body. Its error can hold the URL: never pass it on.
func (h *hook) post(ctx context.Context, typ string, body []byte) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, h.url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(eventHeader, typ)
	if len(h.secret) > 0 {
		mac := hmac.New(sha256.New, h.secret)
		mac.Write(body)
		req.Header.Set(signatureHeader, "sha256="+hex.EncodeToString(mac.Sum(nil)))
	}
	return h.client.Do(req)
}

// receiver is a hook whose config says deployment_requests: true.
type receiver struct{ *hook }

// Handle is hook.Handle, but the events about deployment requests pass the
// types filter, and their errors carry no text of the far end: it can hold the
// secrets of the request the event is about.
func (r *receiver) Handle(ctx context.Context, e hourglass.Event) error {
	if !strings.HasPrefix(e.Type, "deployment_request.") {
		return r.hook.Handle(ctx, e)
	}
	body, err := json.Marshal(e)
	if err != nil {
		return fmt.Errorf("webhook: encode event: %w", err)
	}
	resp, err := r.post(ctx, e.Type, body)
	if err != nil {
		return fmt.Errorf("webhook: POST failed: %s", transportClass(ctx, err))
	}
	resp.Body.Close()
	if !success(resp) {
		return fmt.Errorf("webhook: endpoint returned status %d", resp.StatusCode)
	}
	return nil
}

func success(resp *http.Response) bool { return resp.StatusCode >= 200 && resp.StatusCode < 300 }

// ReceiveDeploymentRequest implements hourglass.DeploymentReceiver.
func (r *receiver) ReceiveDeploymentRequest(ctx context.Context, call hourglass.DeploymentCall) (hourglass.DeploymentAnswer, error) {
	var none hourglass.DeploymentAnswer
	body, err := json.Marshal(call)
	if err != nil { // the encoder's text could quote what it was given
		return none, &hourglass.ReceiverError{Reason: hourglass.ReceiverUnreachable, Detail: "the request could not be encoded"}
	}
	resp, err := r.post(ctx, hourglass.DeploymentSubmitType, body)
	if err != nil {
		return none, &hourglass.ReceiverError{Reason: transportReason(ctx, err)}
	}
	defer resp.Body.Close()
	if !success(resp) {
		return none, &hourglass.ReceiverError{Reason: hourglass.ReceiverStatus, HTTPStatus: resp.StatusCode}
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxReply+1))
	if err != nil && transportReason(ctx, err) == hourglass.ReceiverTimeout {
		return none, &hourglass.ReceiverError{Reason: hourglass.ReceiverTimeout}
	}
	var reply struct {
		Accepted *bool             `json:"accepted"`
		Message  string            `json:"message"`
		Fields   map[string]string `json:"fields"`
	}
	if err != nil || len(raw) > maxReply || json.Unmarshal(raw, &reply) != nil || reply.Accepted == nil {
		return none, &hourglass.ReceiverError{Reason: hourglass.ReceiverInvalidReply}
	}
	out := hourglass.DeploymentAnswer{Accepted: *reply.Accepted, Message: r.withhold(reply.Message)}
	if len(reply.Fields) > 0 {
		out.Fields = make(map[string]string, len(reply.Fields))
		for k, v := range reply.Fields {
			out.Fields[k] = r.withhold(v)
		}
	}
	return out, nil
}

// withhold replaces a text that repeats the signing secret, as a whole: cutting
// only the secret out could split a secret of the request that overlaps it,
// which the core then could no longer find to redact.
func (h *hook) withhold(s string) string {
	if len(h.secret) > 0 && strings.Contains(s, string(h.secret)) {
		return "[redacted]"
	}
	return s
}

// transportReason is transportClass as a reason of hourglass.ReceiverError. A
// call that was canceled got no answer in the time it had.
func transportReason(ctx context.Context, err error) string {
	switch transportClass(ctx, err) {
	case "timeout", "canceled":
		return hourglass.ReceiverTimeout
	case "TLS certificate error":
		return hourglass.ReceiverCertificate
	}
	var cve *tls.CertificateVerificationError
	if errors.As(err, &cve) {
		return hourglass.ReceiverCertificate
	}
	return hourglass.ReceiverUnreachable
}

// transportClass names a transport failure without echoing its text.
func transportClass(ctx context.Context, err error) string {
	var ne net.Error
	switch {
	case errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &ne) && ne.Timeout()):
		return "timeout"
	case errors.Is(err, context.Canceled) || ctx.Err() != nil:
		return "canceled"
	}
	var cie x509.CertificateInvalidError
	var uae x509.UnknownAuthorityError
	var he x509.HostnameError
	if errors.As(err, &cie) || errors.As(err, &uae) || errors.As(err, &he) {
		return "TLS certificate error"
	}
	var op *net.OpError
	if errors.As(err, &op) {
		return "connection failed"
	}
	return "request failed"
}
