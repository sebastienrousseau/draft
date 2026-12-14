// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package engine

import "net/http"

// sessionFailureError keeps a CLI's human diagnostic while exposing its
// structured cause to Classify and the chain's bounded retry handling.
type sessionFailureError struct {
	message string
	cause   error
}

func (e *sessionFailureError) Error() string { return e.message }
func (e *sessionFailureError) Unwrap() error { return e.cause }

// sessionFailure uses only the documented Claude stream fields. A category
// without a known routing meaning stays unclassified, whatever its text says.
func sessionFailure(code string, status int, message string) error {
	failure := &sessionFailureError{message: message}
	if status != 0 {
		failure.cause = &HTTPError{StatusCode: status}
		return failure
	}
	switch code {
	case "authentication_failed", "oauth_org_not_allowed":
		failure.cause = &signInError{msg: message}
	case "rate_limit":
		failure.cause = &HTTPError{StatusCode: http.StatusTooManyRequests}
	case "overloaded":
		failure.cause = &HTTPError{StatusCode: 529}
	}
	return failure
}

// assistantFailure also catches a CLI that exits after its structured error
// without sending a final result. A later result remains authoritative.
func (st *streamState) assistantFailure(code string) {
	if code != "" {
		st.failureCode, st.result, st.isError = code, code, true
	}
}
