// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/engine"
)

// scripted fails with each of errs in turn, then answers.
type scripted struct {
	name  string
	errs  []error
	calls int
}

func (s *scripted) Name() string { return s.name }
func (s *scripted) Generate(context.Context, engine.Request) (engine.Result, error) {
	s.calls++
	if s.calls <= len(s.errs) {
		return engine.Result{}, s.errs[s.calls-1]
	}
	return engine.Result{Text: "ok from " + s.name}, nil
}

func status(code int) error { return &engine.HTTPError{Engine: "x", StatusCode: code} }

// recordWaits replaces the retry sleep, recording each wait and returning
// result.
func recordWaits(t *testing.T, result error) *[]time.Duration {
	t.Helper()
	var waits []time.Duration
	orig := sleep
	sleep = func(_ context.Context, d time.Duration) error {
		waits = append(waits, d)
		return result
	}
	t.Cleanup(func() { sleep = orig })
	return &waits
}

func TestRetryKeepsTheEngine(t *testing.T) {
	cases := []struct {
		name string
		err  error
		wait time.Duration
	}{
		{"503", status(http.StatusServiceUnavailable), transientWait},
		{"429 without Retry-After", status(http.StatusTooManyRequests), defaultRateLimitWait},
		{"429 with Retry-After", &engine.HTTPError{StatusCode: http.StatusTooManyRequests, RetryAfter: 5 * time.Second}, 5 * time.Second},
		{"429 at the cap", &engine.HTTPError{StatusCode: http.StatusTooManyRequests, RetryAfter: maxRateLimitWait}, maxRateLimitWait},
	}
	for _, c := range cases {
		waits := recordWaits(t, nil)
		primary := &scripted{name: "primary", errs: []error{c.err}}
		fallback := &scripted{name: "fallback"}
		r := NewRunner(config.Config{}, []engine.Engine{primary, fallback}, nil)
		res, err := r.generate(context.Background(), engine.Request{})
		if err != nil || res.Text != "ok from primary" || fallback.calls != 0 {
			t.Errorf("%s: res = %q, err = %v, fallback calls = %d; want the primary's answer on its retry", c.name, res.Text, err, fallback.calls)
		}
		if len(*waits) != 1 || (*waits)[0] != c.wait {
			t.Errorf("%s: waits = %v, want [%v]", c.name, *waits, c.wait)
		}
	}
}

// One lost Ollama model process ended a 43-minute offline run on 2026-12-24,
// though Ollama had a new one answering seconds later.
func TestALostOllamaProcessIsTriedAgain(t *testing.T) {
	waits := recordWaits(t, nil)
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.URL.Path != "/api/generate" {
			return
		}
		if calls++; calls == 1 {
			http.Error(w, `{"error":"Post \"http://127.0.0.1:59081/v1/completions\": EOF"}`, http.StatusInternalServerError)
			return
		}
		_, _ = w.Write([]byte(`{"response":"the opening","done":true}`))
	}))
	defer srv.Close()
	cfg := config.Config{OllamaHost: srv.URL, OllamaModel: "m", CallTimeout: 5 * time.Second}
	r := NewRunner(cfg, []engine.Engine{engine.NewOllama(cfg)}, nil)
	res, err := r.generate(context.Background(), engine.Request{Prompt: "p"})
	if err != nil || res.Text != "the opening" || calls != 2 {
		t.Errorf("res = %q, err = %v, calls = %d; want the second call's answer", res.Text, err, calls)
	}
	if len(*waits) != 1 || (*waits)[0] != transientWait {
		t.Errorf("waits = %v, want [%v]", *waits, transientWait)
	}
}

// One retry, not a loop: a backend still failing after it falls back.
func TestRetryOnceThenFallBack(t *testing.T) {
	recordWaits(t, nil)
	primary := &scripted{name: "primary", errs: []error{status(http.StatusBadGateway), status(http.StatusBadGateway)}}
	fallback := &scripted{name: "fallback"}
	r := NewRunner(config.Config{}, []engine.Engine{primary, fallback}, nil)
	res, err := r.generate(context.Background(), engine.Request{})
	if err != nil || res.Text != "ok from fallback" || primary.calls != 2 {
		t.Errorf("res = %q, err = %v, primary calls = %d; want two tries, then the fallback", res.Text, err, primary.calls)
	}
}

// A server asking for more than the cap is out for longer than one call
// should wait, so the chain falls back without waiting; so does an error
// that is not worth a retry.
func TestNoRetryWithoutAReason(t *testing.T) {
	for name, err := range map[string]error{
		"long Retry-After": &engine.HTTPError{StatusCode: http.StatusTooManyRequests, RetryAfter: maxRateLimitWait + time.Second},
		"500":              status(http.StatusInternalServerError),
		"plain":            errors.New("exit status 1"),
	} {
		waits := recordWaits(t, nil)
		primary := &scripted{name: "primary", errs: []error{err}}
		r := NewRunner(config.Config{}, []engine.Engine{primary, &scripted{name: "fallback"}}, nil)
		if res, _ := r.generate(context.Background(), engine.Request{}); res.Text != "ok from fallback" || primary.calls != 1 || len(*waits) != 0 {
			t.Errorf("%s: res = %q, primary calls = %d, waits = %v; want a fall back with no wait", name, res.Text, primary.calls, *waits)
		}
	}
}

// Cancelling during the wait stops there: no retry, no fall back.
func TestRetryWaitHonoursCancellation(t *testing.T) {
	recordWaits(t, context.Canceled)
	primary := &scripted{name: "primary", errs: []error{status(http.StatusServiceUnavailable)}}
	fallback := &scripted{name: "fallback"}
	r := NewRunner(config.Config{}, []engine.Engine{primary, fallback}, nil)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := r.generateOn(ctx, engine.Request{}, r.chainFor(engine.KindWrite)); err == nil || primary.calls != 0 {
		t.Errorf("err = %v, primary calls = %d; a cancelled run must not call", err, primary.calls)
	}
	ctx2, cancel2 := context.WithCancel(context.Background())
	sleep = func(context.Context, time.Duration) error { cancel2(); return context.Canceled }
	_, err := r.generate(ctx2, engine.Request{})
	if cls := engine.Classify(err); cls != engine.Transient || primary.calls != 1 || fallback.calls != 0 {
		t.Errorf("err = %v, primary calls = %d, fallback calls = %d; want the first failure, unretried", err, primary.calls, fallback.calls)
	}
}

// Waiting cannot sign the user in, so an engine that said they are not is
// not tried again, even after the rehabilitation delay. The chain returns
// to the best engine that can still answer.
func TestSignedOutEngineIsNotRehabilitated(t *testing.T) {
	now := time.Now()
	orig := timeNow
	timeNow = func() time.Time { return now }
	defer func() { timeNow = orig }()

	signedOut := &scripted{name: "signed-out", errs: []error{status(http.StatusUnauthorized)}}
	flaky := &scripted{name: "flaky", errs: []error{errors.New("exit status 1")}}
	last := &scripted{name: "last"}
	r := NewRunner(config.Config{}, []engine.Engine{signedOut, flaky, last}, nil)
	if res, err := r.generate(context.Background(), engine.Request{}); err != nil || res.Text != "ok from last" {
		t.Fatalf("res = %q, err = %v", res.Text, err)
	}
	now = now.Add(rehabilitationDelay + time.Minute)
	res, err := r.generate(context.Background(), engine.Request{})
	if err != nil || res.Text != "ok from flaky" || signedOut.calls != 1 {
		t.Errorf("res = %q, err = %v, signed-out calls = %d; want flaky rehabilitated and the signed-out engine left alone", res.Text, err, signedOut.calls)
	}
}

// With every engine above the cursor signed out there is nothing to go back
// to.
func TestRehabilitateSkipsWhenAllAboveAreSignedOut(t *testing.T) {
	c := &chainState{engines: make([]engine.Engine, 2), cur: 1, demotedAt: time.Unix(1, 0), signedOut: map[int]bool{0: true}}
	if c.rehabilitate(time.Unix(1, 0).Add(rehabilitationDelay)) || c.cur != 1 {
		t.Errorf("rehabilitated to %d past a signed-out engine", c.cur)
	}
}

func TestSleepEndsWhenTheRunIsCancelled(t *testing.T) {
	if err := sleep(context.Background(), time.Millisecond); err != nil {
		t.Errorf("sleep = %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := sleep(ctx, time.Hour); !errors.Is(err, context.Canceled) {
		t.Errorf("sleep on a cancelled context = %v", err)
	}
}

// Waiting cannot pull a model either, so a backend missing its model is not
// tried again after the rehabilitation delay.
func TestEngineMissingItsModelIsNotRehabilitated(t *testing.T) {
	now := time.Now()
	orig := timeNow
	timeNow = func() time.Time { return now }
	defer func() { timeNow = orig }()

	missing := &scripted{name: "missing", errs: []error{&engine.ModelMissingError{Model: "m", Err: &engine.HTTPError{Engine: "x", StatusCode: http.StatusNotFound}}}}
	flaky := &scripted{name: "flaky", errs: []error{errors.New("exit status 1")}}
	last := &scripted{name: "last"}
	r := NewRunner(config.Config{}, []engine.Engine{missing, flaky, last}, nil)
	if res, err := r.generate(context.Background(), engine.Request{}); err != nil || res.Text != "ok from last" {
		t.Fatalf("res = %q, err = %v", res.Text, err)
	}
	now = now.Add(rehabilitationDelay + time.Minute)
	res, err := r.generate(context.Background(), engine.Request{})
	if err != nil || res.Text != "ok from flaky" || missing.calls != 1 {
		t.Errorf("res = %q, err = %v, missing calls = %d; want flaky rehabilitated and the engine missing its model left alone", res.Text, err, missing.calls)
	}
}
