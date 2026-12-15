// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package engine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/config"
)

func TestCapturedClaudeAuthenticationFailureIsTyped(t *testing.T) {
	data, err := os.ReadFile("testdata/provider-errors/claude-auth.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	_, _, _, err = parseStreamJSON(strings.NewReader(string(data)), nil)
	if Classify(err) != Auth || err.Error() != "Not logged in · Please run /login" {
		t.Fatalf("error = %v, class = %v; want the original message and Auth", err, Classify(err))
	}
}

func TestClaudeStructuredFailureClasses(t *testing.T) {
	cases := []struct {
		code   string
		status int
		want   Class
	}{
		{"authentication_failed", 0, Auth}, {"oauth_org_not_allowed", 0, Auth},
		{"rate_limit", 0, RateLimited}, {"overloaded", 0, Transient},
		{"server_error", 0, Unclassified}, {"model_not_found", 0, Unclassified},
		{"unknown", 0, Unclassified}, {"future_code", 0, Unclassified},
		{"", 401, Auth}, {"", 403, Auth}, {"", 429, RateLimited},
		{"", 502, Transient}, {"", 503, Transient}, {"", 504, Transient},
		{"", 529, Transient}, {"", 500, Unclassified},
	}
	for _, tc := range cases {
		t.Run(fmt.Sprintf("%s/%d", tc.code, tc.status), func(t *testing.T) {
			assistant, _ := json.Marshal(map[string]any{"type": "assistant", "error": tc.code})
			result, _ := json.Marshal(map[string]any{"type": "result", "is_error": true, "api_error_status": tc.status, "result": "diagnostic wording may change"})
			_, _, _, err := parseStreamJSON(strings.NewReader(string(assistant)+"\n"+string(result)), nil)
			if err == nil || Classify(err) != tc.want || err.Error() != "diagnostic wording may change" {
				t.Fatalf("error = %v, class = %v; want %v", err, Classify(err), tc.want)
			}
			if tc.want == RateLimited {
				var he *HTTPError
				if !errors.As(err, &he) || he.StatusCode != 429 {
					t.Fatalf("rate limit lost its HTTP status: %v", err)
				}
			}
		})
	}
}

func TestClaudeSuccessfulResultClearsRecoveredFailure(t *testing.T) {
	data := `{"type":"assistant","error":"authentication_failed"}` + "\n" + `{"type":"result","is_error":false,"result":"answer"}`
	text, _, _, err := parseStreamJSON(strings.NewReader(data), nil)
	if err != nil || text != "answer" {
		t.Fatalf("text=%q err=%v", text, err)
	}
}

func TestClaudeAssistantFailureWithoutAResultIsNotAnAnswer(t *testing.T) {
	_, _, _, err := parseStreamJSON(strings.NewReader(`{"type":"assistant","error":"authentication_failed"}`), nil)
	if Classify(err) != Auth {
		t.Fatalf("error=%v, want Auth", err)
	}
}

func TestUnknownProviderTextDoesNotSetTheFailureClass(t *testing.T) {
	_, _, _, err := parseStreamJSON(strings.NewReader(`{"type":"result","is_error":true,"result":"rate limit: log in; 503"}`), nil)
	if err == nil || Classify(err) != Unclassified {
		t.Fatalf("error=%v, class=%v", err, Classify(err))
	}
}

func TestACPAuthenticationCodeIsTyped(t *testing.T) {
	err := fmt.Errorf("session/new: %w", &acpError{Code: -32000, Message: "wording is irrelevant"})
	if Classify(err) != Auth {
		t.Fatalf("class=%v, want Auth", Classify(err))
	}
	if Classify(&acpError{Code: -32603, Message: "Authentication required"}) != Unclassified {
		t.Fatal("classified an unrelated protocol code by its text")
	}
}

// EOF must not invent ACP's authentication code or discard its cause.
func TestACPTransportFailurePreservesItsCause(t *testing.T) {
	c := &acpConn{pending: map[int64]chan acpMessage{}, done: make(chan struct{})}
	cause := errors.New("transport closed")
	c.stdin = acpFailingTransport{c: c, err: cause}
	err := c.call(context.Background(), "session/new", nil, nil)
	if !errors.Is(err, cause) || Classify(err) != Unclassified {
		t.Fatalf("error=%v, class=%v; want original transport failure", err, Classify(err))
	}
}

type acpFailingTransport struct {
	c   *acpConn
	err error
}

func (w acpFailingTransport) Write(p []byte) (int, error) { w.c.fail(w.err); return len(p), nil }
func (acpFailingTransport) Close() error                  { return nil }

func TestSessionPreservesStructuredFailureOnNonzeroExit(t *testing.T) {
	data, err := os.ReadFile("testdata/provider-errors/claude-auth.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("HELPER_OUTPUT", string(data))
	withExec("stream-json-failure", func() {
		s, _ := NewSession("claude", config.Config{})
		_, err := s.Generate(context.Background(), Request{Prompt: "x"})
		if Classify(err) != Auth {
			t.Fatalf("class=%v, error=%v", Classify(err), err)
		}
	})
}
