// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package engine

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/sebastienrousseau/draft/config"
)

func TestEachErrorHasItsClass(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want Class
	}{
		{"nil", nil, Unclassified},
		{"plain", errors.New("claude: exit status 1"), Unclassified},
		{"refused", fmt.Errorf("x: %w", ErrRefused), Refused},
		{"429", &HTTPError{StatusCode: http.StatusTooManyRequests}, RateLimited},
		{"401", &HTTPError{StatusCode: http.StatusUnauthorized}, Auth},
		{"403", &HTTPError{StatusCode: http.StatusForbidden}, Auth},
		{"502", &HTTPError{StatusCode: http.StatusBadGateway}, Transient},
		{"503", &HTTPError{StatusCode: http.StatusServiceUnavailable}, Transient},
		{"504", &HTTPError{StatusCode: http.StatusGatewayTimeout}, Transient},
		{"500", &HTTPError{StatusCode: http.StatusInternalServerError}, Unclassified},
		{"400", &HTTPError{StatusCode: http.StatusBadRequest}, Unclassified},
		{"wrapped 429", fmt.Errorf("outer: %w", &HTTPError{StatusCode: http.StatusTooManyRequests}), RateLimited},
		{"ACP 429", &acpError{Code: -32029}, RateLimited},
		{"ACP starting", &acpError{Code: -32002}, Transient},
		{"ACP overloaded", &acpError{Code: -32003}, Transient},
		{"ACP unknown", &acpError{Code: 32029}, Unclassified},
		{"ACP status", &acpError{Code: -1, Data: []byte(`{"status":503,"httpStatus":429}`)}, Transient},
		{"ACP httpStatus", &acpError{Code: -1, Data: []byte(`{"httpStatus":429}`)}, RateLimited},
		{"ACP no status", &acpError{Code: -1, Data: []byte(`{}`)}, Unclassified},
		{"ACP damaged data", &acpError{Code: -1, Data: []byte(`{`)}, Unclassified},
		{"no key", &signInError{msg: "KEY is not set"}, Auth},
	}
	for _, c := range cases {
		if got := Classify(c.err); got != c.want {
			t.Errorf("%s: Classify = %v, want %v", c.name, got, c.want)
		}
	}
}

// The typed errors must read exactly as the strings they replace, which
// users and logs already see.
func TestHTTPErrorKeepsItsMessage(t *testing.T) {
	e := &HTTPError{Engine: "ollama", Status: "503 Service Unavailable", Body: "busy"}
	if got := e.Error(); got != "ollama http 503 Service Unavailable: busy" {
		t.Errorf("Error() = %q", got)
	}
}

func TestRetryAfterReadsSecondsAndDates(t *testing.T) {
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	cases := []struct {
		header string
		want   time.Duration
	}{
		{"", 0},
		{"7", 7 * time.Second},
		{"-3", 0},
		{"soon", 0},
		{now.Add(20 * time.Second).Format(http.TimeFormat), 20 * time.Second},
		{now.Add(-time.Minute).Format(http.TimeFormat), 0},
	}
	for _, c := range cases {
		if got := parseRetryAfter(c.header, now); got != c.want {
			t.Errorf("parseRetryAfter(%q) = %v, want %v", c.header, got, c.want)
		}
	}
}

func TestAPIClassifiesItsFailures(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Retry-After", "9")
		http.Error(w, "slow down", http.StatusTooManyRequests)
	}))
	defer srv.Close()
	t.Setenv("ANTHROPIC_API_KEY", "k")
	a := apiEngineTo(t, "api:anthropic", srv.URL, config.Config{})
	_, err := a.Generate(context.Background(), Request{Prompt: "p"})
	var he *HTTPError
	if !errors.As(err, &he) || Classify(err) != RateLimited || he.RetryAfter != 9*time.Second {
		t.Fatalf("err = %v (%#v), want a 429 with Retry-After 9s", err, he)
	}

	t.Setenv(a.provider.keyEnv, "")
	if _, err := a.Generate(context.Background(), Request{Prompt: "p"}); Classify(err) != Auth {
		t.Errorf("missing key: Classify(%v) = %v, want Auth", err, Classify(err))
	}
}

func TestOllamaClassifiesItsFailures(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "loading", http.StatusServiceUnavailable)
	}))
	defer srv.Close()
	o := &Ollama{timeout: 2 * time.Second, host: srv.URL, client: newOllamaClient(), extract: "m", write: "m", edit: "m"}
	o.ensureOnce.Do(func() {})
	_, err := o.Generate(context.Background(), Request{Prompt: "p"})
	if Classify(err) != Transient || err.Error() != "ollama http 503 Service Unavailable: loading" {
		t.Errorf("err = %q, class %v; want the old message, classed Transient", err, Classify(err))
	}
}

// The class is printed in the warning a retry logs.
func TestEveryErrorClassHasAName(t *testing.T) {
	for c, want := range map[Class]string{
		Unclassified: "unclassified", Transient: "transient", RateLimited: "rate limited",
		Auth: "not signed in", Refused: "refused", ModelMissing: "model not pulled",
	} {
		if got := c.String(); got != want {
			t.Errorf("%d.String() = %q, want %q", c, got, want)
		}
	}
}

// Ollama answers 404 on /api/generate when the model is not pulled. That is
// no reason to wait or retry, and the user needs the command that fixes it
// (F55): it used to fail as unclassified with no hint.
func TestClassifyOllamaModelNotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, `{"error":"model 'gemma3:4b' not found"}`, http.StatusNotFound)
	}))
	defer srv.Close()
	o := &Ollama{timeout: 2 * time.Second, host: srv.URL, client: newOllamaClient(), extract: "x", write: "gemma3:4b", edit: "x"}
	o.ensureOnce.Do(func() {})
	_, err := o.Generate(context.Background(), Request{Kind: KindWrite, Prompt: "p"})
	if Classify(err) != ModelMissing {
		t.Fatalf("Classify(%v) = %v, want ModelMissing", err, Classify(err))
	}
	for _, want := range []string{"ollama http 404", "model 'gemma3:4b' not found", "ollama pull gemma3:4b"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("err = %q, want it to contain %q", err, want)
		}
	}
	var he *HTTPError
	if !errors.As(err, &he) || he.StatusCode != http.StatusNotFound {
		t.Errorf("err = %#v, want the HTTPError kept underneath", err)
	}
}

// Only Ollama knows a 404 means a missing model: another backend's 404 is
// still unclassified.
func TestA404ElsewhereIsUnclassified(t *testing.T) {
	if c := Classify(&HTTPError{StatusCode: http.StatusNotFound}); c != Unclassified {
		t.Errorf("Classify(404) = %v, want Unclassified", c)
	}
}

// lostRunnerBody is Ollama 0.40.22's answer on 2026-12-24 when its model
// process was gone partway through a 7,827-token prompt.
const lostRunnerBody = `{"error":"Post \"http://127.0.0.1:59081/v1/completions\": EOF"}`

// Ollama starts a new model process on the next call, so losing one is worth
// a retry. Every other 500 is about the request, which would fail again.
func TestClassifyOllamaRunnerLost(t *testing.T) {
	for _, c := range []struct {
		name, body string
		status     int
		want       Class
	}{
		{"process gone", lostRunnerBody, http.StatusInternalServerError, Transient},
		{"connection reset", `{"error":"Post \"http://127.0.0.1:59081/v1/completions\": read tcp 127.0.0.1:59672->127.0.0.1:59081: read: connection reset by peer"}`, http.StatusInternalServerError, Transient},
		{"repeat abort", `{"error":"token repeat limit reached"}`, http.StatusInternalServerError, Unclassified},
		{"another failed call to the process", `{"error":"Post \"http://127.0.0.1:59081/v1/completions\": context canceled"}`, http.StatusInternalServerError, Unclassified},
		{"EOF from elsewhere", `{"error":"unexpected EOF"}`, http.StatusInternalServerError, Unclassified},
		{"not JSON", "EOF", http.StatusInternalServerError, Unclassified},
		{"another status", lostRunnerBody, http.StatusBadRequest, Unclassified},
	} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, c.body, c.status)
		}))
		o := &Ollama{timeout: 2 * time.Second, host: srv.URL, client: newOllamaClient(), extract: "m", write: "m", edit: "m"}
		o.ensureOnce.Do(func() {})
		_, err := o.Generate(context.Background(), Request{Prompt: "p"})
		srv.Close()
		if got := Classify(err); got != c.want {
			t.Errorf("%s: Classify(%v) = %v, want %v", c.name, err, got, c.want)
		}
		var he *HTTPError
		if !errors.As(err, &he) || he.StatusCode != c.status || !strings.HasPrefix(err.Error(), he.Error()) {
			t.Errorf("%s: err = %#v, want the HTTPError and its message kept", c.name, err)
		}
		if named := strings.Contains(err.Error(), "model process ended"); named != (c.want == Transient) {
			t.Errorf("%s: err = %q; the lost process should be named only when it was lost", c.name, err)
		}
	}
}
