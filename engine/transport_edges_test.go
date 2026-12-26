// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package engine

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/sebastienrousseau/draft/config"
)

// A request JSON cannot encode (a NaN temperature) is refused before any
// byte is sent, by the hosted API and by Ollama alike.
func TestARequestThatCannotBeEncodedIsNeverSent(t *testing.T) {
	t.Setenv("OPENAI_API_KEY", "k")
	var calls atomic.Int64
	count := func(http.ResponseWriter, *http.Request) { calls.Add(1) }
	var unsupported *json.UnsupportedValueError

	srv := serve(t, count)
	a := apiEngineTo(t, "api:openai", srv+"/v1", config.Config{})
	if _, err := a.Generate(context.Background(), Request{Prompt: "p", Temperature: math.NaN()}); !errors.As(err, &unsupported) {
		t.Errorf("api err = %v", err)
	}
	withEnsureStub(t)
	o := ollamaFor(t, count)
	if _, err := o.Generate(context.Background(), Request{Prompt: "p", Temperature: math.NaN()}); !errors.As(err, &unsupported) {
		t.Errorf("ollama err = %v", err)
	}
	if n := calls.Load(); n != 0 {
		t.Errorf("%d request(s) reached a server", n)
	}
}

// An endpoint that is not a URL is a configuration error reported as one,
// and to the schema probe it means "no".
func TestAMalformedEndpointIsAnError(t *testing.T) {
	t.Setenv("OPENAI_API_KEY", "k")
	a := apiEngineTo(t, "api:openai", "http://bad host", config.Config{})
	if _, err := a.Generate(context.Background(), Request{Prompt: "p"}); err == nil || !strings.Contains(err.Error(), "invalid character") {
		t.Errorf("api err = %v", err)
	}
	withEnsureStub(t)
	if SupportsSchema(NewOllama(configWithHost("http://bad host"))) {
		t.Error("a malformed host must not be treated as schema-capable")
	}
}

// A body cut short of its declared length is a read error, not a shorter
// answer.
func TestAPITruncatedBodyIsAnError(t *testing.T) {
	t.Setenv("OPENAI_API_KEY", "k")
	srv := serve(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", "1000")
		_, _ = io.WriteString(w, `{"choices":[`)
	})
	a := apiEngineTo(t, "api:openai", srv, config.Config{})
	if _, err := a.Generate(context.Background(), Request{Prompt: "p"}); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("err = %v, want unexpected EOF", err)
	}
}

func TestOpenAIErrorFieldIsTheError(t *testing.T) {
	if _, _, _, err := parseOpenAI([]byte(`{"error":{"message":"quota exceeded"}}`)); err == nil || err.Error() != "quota exceeded" {
		t.Errorf("err = %v", err)
	}
}

// A stream that ends without a done line keeps everything it carried.
func TestOllamaStreamWithoutDoneKeepsItsText(t *testing.T) {
	res, err := readOllamaStream(strings.NewReader(`{"response":"half"}`+"\n"+`{"response":" an answer"}`+"\n"), nil)
	if err != nil || res.Text != "half an answer" || res.Truncated {
		t.Errorf("res = %+v, err = %v", res, err)
	}
}

// A schema that cannot be encoded or staged stops the call before the CLI
// starts, so it never runs without the shape it was meant to answer in.
func TestSessionSchemaThatCannotBeStagedStopsTheCall(t *testing.T) {
	withExec("echo-args", func() {
		s, _ := NewSession("codex", config.Config{})
		_, err := s.Generate(context.Background(), Request{Prompt: "p", Schema: map[string]any{"x": math.NaN()}})
		if err == nil || !strings.Contains(err.Error(), "could not encode the schema") {
			t.Errorf("err = %v", err)
		}
	})
	s, _ := NewSession("codex", config.Config{})
	if _, err := s.schemaArgs(filepath.Join(t.TempDir(), "gone"), testSchema); err == nil || !strings.Contains(err.Error(), "could not stage the schema") {
		t.Errorf("err = %v", err)
	}
}

// A command whose output is already taken cannot be read, and is not started.
func TestSessionCollectNeedsTheCommandsOutput(t *testing.T) {
	s, _ := NewSession("codex", config.Config{})
	cmd := exec.Command("definitely-not-run")
	cmd.Stdout = io.Discard
	if _, err := s.collect(context.Background(), cmd, nil); err == nil || !strings.Contains(err.Error(), "Stdout already set") {
		t.Errorf("err = %v", err)
	}
	if cmd.Process != nil {
		t.Error("the command was started")
	}
}

// serve runs handler on a test server for the length of the test.
func serve(t *testing.T, handler http.HandlerFunc) string {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return srv.URL
}

// A generation that gives up while every slot is taken returns its context
// error and sends nothing.
func TestOllamaGenerateGivesUpWaitingForASlot(t *testing.T) {
	withEnsureStub(t)
	var calls atomic.Int64
	o := ollamaFor(t, func(http.ResponseWriter, *http.Request) { calls.Add(1) })
	o.slots = make(chan struct{}, 1)
	o.slots <- struct{}{}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := o.Generate(ctx, Request{Prompt: "p"}); !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v, want context.Canceled", err)
	}
	if n := calls.Load(); n != 0 {
		t.Errorf("%d request(s) reached the server", n)
	}
}

// Ollama ends a looping generation with an in-stream error; that one, and
// only that one, is a repeat abort the pipeline may skip past.
func TestARepeatAbortIsTyped(t *testing.T) {
	_, err := readOllamaStream(strings.NewReader(`{"response":"a a a"}`+"\n"+`{"error":"prediction aborted, token repeat limit reached"}`+"\n"), nil)
	if !errors.Is(err, ErrRepeatAbort) || !strings.Contains(err.Error(), "token repeat limit reached") {
		t.Errorf("err = %v", err)
	}
	if _, err := readOllamaStream(strings.NewReader(`{"error":"model runner has unexpectedly stopped"}`+"\n"), nil); err == nil || errors.Is(err, ErrRepeatAbort) {
		t.Errorf("another error typed as a repeat abort: %v", err)
	}
}
