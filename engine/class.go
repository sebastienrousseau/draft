// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package engine

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"
)

// Class is what a failed call says about its backend, and so what the
// pipeline does next: retry it, fall back past it, or keep it. It is decided
// from typed errors only. Structured session errors and ACP authentication
// codes are routed like API errors; free text stays Unclassified rather than
// routing the queue on wording a provider may change in any release.
type Class int

const (
	// Unclassified falls back to the next engine and tries this one again
	// once the chain's rehabilitation delay has passed.
	Unclassified Class = iota
	// Transient is a gateway or an overloaded server (HTTP 502, 503, 504),
	// or an Ollama model process that ended mid-call: worth one more try
	// after a short wait before falling back.
	Transient
	// RateLimited is HTTP 429: worth one more try after the delay the server
	// asks for, within a cap.
	RateLimited
	// Auth is a backend that will not answer until the user signs in or sets
	// a key. Waiting cannot fix it, so it falls back and is not tried again.
	Auth
	// Refused is the model declining this prompt: see ErrRefused.
	Refused
	// ModelMissing is a local model that was never pulled. Like Auth, only
	// the user can fix it, so it falls back and is not tried again.
	ModelMissing
)

func (c Class) String() string {
	switch c {
	case Transient:
		return "transient"
	case RateLimited:
		return "rate limited"
	case Auth:
		return "not signed in"
	case Refused:
		return "refused"
	case ModelMissing:
		return "model not pulled"
	}
	return "unclassified"
}

// Classify reports the class of err.
func Classify(err error) Class {
	if errors.Is(err, ErrRefused) {
		return Refused
	}
	if isAuthenticationError(err) {
		return Auth
	}
	var missing *ModelMissingError
	if errors.As(err, &missing) {
		return ModelMissing
	}
	var lost *runnerLostError
	if errors.As(err, &lost) {
		return Transient
	}
	var rpc *acpError
	if errors.As(err, &rpc) {
		if cls := classifyACPError(rpc); cls != Unclassified {
			return cls
		}
	}
	var he *HTTPError
	if !errors.As(err, &he) {
		return Unclassified
	}
	return classifyHTTPStatus(he.StatusCode)
}

func classifyHTTPStatus(code int) Class {
	switch code {
	case http.StatusTooManyRequests:
		return RateLimited
	case http.StatusUnauthorized, http.StatusForbidden:
		return Auth
	case http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout, 529:
		return Transient
	}
	return Unclassified
}

func classifyACPError(rpc *acpError) Class {
	switch rpc.Code {
	case -32029:
		return RateLimited
	case -32002, -32003:
		return Transient
	}
	var meta struct {
		Status     int `json:"status"`
		HTTPStatus int `json:"httpStatus"`
	}
	if len(rpc.Data) > 0 && json.Unmarshal(rpc.Data, &meta) == nil {
		if meta.Status > 0 {
			return classifyHTTPStatus(meta.Status)
		}
		if meta.HTTPStatus > 0 {
			return classifyHTTPStatus(meta.HTTPStatus)
		}
	}
	return Unclassified
}

// isAuthenticationError recognises credentials absent locally and ACP's
// authentication-required response. Transport failures never carry that code.
func isAuthenticationError(err error) bool {
	var signIn *signInError
	var rpc *acpError
	return errors.As(err, &signIn) || (errors.As(err, &rpc) && rpc.Code == -32000)
}

// HTTPError is a backend's answer with a status outside 2xx. Its message is
// the one draft printed before the status was kept as a number.
type HTTPError struct {
	Engine     string
	StatusCode int
	Status     string
	Body       string
	// RetryAfter is the server's Retry-After, or zero when it sent none.
	RetryAfter time.Duration
}

func (e *HTTPError) Error() string {
	return e.Engine + " http " + e.Status + ": " + e.Body
}

// newHTTPError reads resp's status and Retry-After into an HTTPError.
func newHTTPError(engine string, resp *http.Response, body string) *HTTPError {
	return &HTTPError{
		Engine:     engine,
		StatusCode: resp.StatusCode,
		Status:     resp.Status,
		Body:       body,
		RetryAfter: parseRetryAfter(resp.Header.Get("Retry-After"), time.Now()),
	}
}

// parseRetryAfter reads a Retry-After header, in seconds or as an HTTP date
// (RFC 9110, 10.2.3). Anything else, or a time already past, is zero.
func parseRetryAfter(v string, now time.Time) time.Duration {
	if v == "" {
		return 0
	}
	if secs, err := strconv.Atoi(v); err == nil {
		return time.Duration(max(secs, 0)) * time.Second
	}
	at, err := http.ParseTime(v)
	if err != nil {
		return 0
	}
	return max(at.Sub(now), 0)
}

// ModelMissingError is Ollama's 404 from /api/generate: the server is up
// but Model was never pulled. Only Ollama raises it, because only there does
// a 404 on that endpoint mean exactly this; another backend's 404 stays
// unclassified.
type ModelMissingError struct {
	Model string
	Err   *HTTPError
}

func (e *ModelMissingError) Error() string {
	return e.Err.Error() + "; run: ollama pull " + e.Model
}

func (e *ModelMissingError) Unwrap() error { return e.Err }

// runnerLostError is Ollama's 500 when the process holding the model ended
// during the call, as when the system kills it for memory. Ollama starts
// another on the next call, so unlike its other 500s this one is Transient.
type runnerLostError struct{ err *HTTPError }

func (e *runnerLostError) Error() string {
	return e.err.Error() + "; Ollama's model process ended during the call, often for lack of memory"
}

func (e *runnerLostError) Unwrap() error { return e.err }

// signInError is a backend that cannot be called without the user's key.
type signInError struct{ msg string }

func (e *signInError) Error() string { return e.msg }
