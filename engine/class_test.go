// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package engine

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/sebastienrousseau/draft/config"
)

func TestClassify(t *testing.T) {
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

func TestRetryAfter(t *testing.T) {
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
	o := &Ollama{host: srv.URL, client: newOllamaClient(), extract: "m", write: "m", edit: "m"}
	o.ensureOnce.Do(func() {})
	_, err := o.Generate(context.Background(), Request{Prompt: "p"})
	if Classify(err) != Transient || err.Error() != "ollama http 503 Service Unavailable: loading" {
		t.Errorf("err = %q, class %v; want the old message, classed Transient", err, Classify(err))
	}
}

// The class is printed in the warning a retry logs.
func TestClassString(t *testing.T) {
	for c, want := range map[Class]string{
		Unclassified: "unclassified", Transient: "transient", RateLimited: "rate limited",
		Auth: "not signed in", Refused: "refused",
	} {
		if got := c.String(); got != want {
			t.Errorf("%d.String() = %q, want %q", c, got, want)
		}
	}
}
