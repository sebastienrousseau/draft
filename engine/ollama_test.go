// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package engine

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/sebastienrousseau/draft/config"
	"sync"
	"sync/atomic"
)

func ollamaFor(t *testing.T, handler http.HandlerFunc) *Ollama {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return NewOllama(config.Config{OllamaHost: srv.URL, OllamaModel: "gemma3:4b", ExtractModel: "gemma3:4b", EditModel: "gemma3:4b"})
}

func TestOllamaGenerateSuccess(t *testing.T) {
	o := ollamaFor(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"response":"# Hi","done":false}` + "\n"))
		w.Write([]byte(`{"response":" there","done":false}` + "\n"))
		w.Write([]byte(`{"response":"","done":true,"done_reason":"stop"}` + "\n"))
	})
	var streamed strings.Builder
	res, err := o.Generate(context.Background(), Request{Kind: KindWrite, OnChunk: func(c string) { streamed.WriteString(c) }})
	if err != nil {
		t.Fatal(err)
	}
	if res.Text != "# Hi there" {
		t.Errorf("text = %q", res.Text)
	}
	if res.Truncated {
		t.Error("should not be truncated on done_reason stop")
	}
	if streamed.String() != "# Hi there" {
		t.Errorf("streamed = %q", streamed.String())
	}
}

func TestOllamaHonoursNumPredictAndKeepAlive(t *testing.T) {
	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewDecoder(r.Body).Decode(&gotBody)
		w.Write([]byte(`{"response":"ok","done":true,"done_reason":"stop"}` + "\n"))
	}))
	t.Cleanup(srv.Close)
	o := NewOllama(config.Config{OllamaHost: srv.URL, OllamaModel: "gemma3:4b", ExtractModel: "gemma3:4b", EditModel: "gemma3:4b", PredictLength: 6000})

	// A per-request cap below the engine default must win; keep_alive must be set.
	if _, err := o.Generate(context.Background(), Request{Kind: KindWrite, NumPredict: 1500}); err != nil {
		t.Fatal(err)
	}
	if gotBody["keep_alive"] == nil {
		t.Error("request should set keep_alive to hold the model resident")
	}
	opts, _ := gotBody["options"].(map[string]any)
	if got, _ := opts["num_predict"].(float64); got != 1500 {
		t.Errorf("num_predict = %v, want 1500 (per-request cap)", got)
	}

	// A cap at or above the default leaves the engine default in place.
	if _, err := o.Generate(context.Background(), Request{Kind: KindWrite, NumPredict: 9000}); err != nil {
		t.Fatal(err)
	}
	opts, _ = gotBody["options"].(map[string]any)
	if got, _ := opts["num_predict"].(float64); got != 6000 {
		t.Errorf("num_predict = %v, want 6000 (engine default retained)", got)
	}
}

func TestALengthStopMarksTheAnswerTruncated(t *testing.T) {
	o := ollamaFor(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"response":"partial","done":true,"done_reason":"length"}` + "\n"))
	})
	res, err := o.Generate(context.Background(), Request{Kind: KindWrite})
	if err != nil {
		t.Fatal(err)
	}
	if !res.Truncated {
		t.Error("done_reason length should set Truncated")
	}
}

func TestOllamaStreamError(t *testing.T) {
	o := ollamaFor(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"error":"model not found"}` + "\n"))
	})
	if _, err := o.Generate(context.Background(), Request{}); err == nil || !strings.Contains(err.Error(), "model not found") {
		t.Errorf("expected stream error, got %v", err)
	}
}

func TestOllamaHTTPError(t *testing.T) {
	o := ollamaFor(t, func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "bad request", http.StatusBadRequest)
	})
	if _, err := o.Generate(context.Background(), Request{}); err == nil || !strings.Contains(err.Error(), "ollama http") {
		t.Errorf("expected http error, got %v", err)
	}
}

func TestAClosedOllamaServerIsUnreachable(t *testing.T) {
	o := NewOllama(config.Config{OllamaHost: "http://127.0.0.1:0"})
	if _, err := o.Generate(context.Background(), Request{}); err == nil || !strings.Contains(err.Error(), "unreachable") {
		t.Errorf("expected unreachable error, got %v", err)
	}
}

func TestOllamaModelForKind(t *testing.T) {
	o := NewOllama(config.Config{OllamaModel: "w", ExtractModel: "e", EditModel: "d"})
	cases := map[Kind]string{KindWrite: "w", KindExtract: "e", KindEdit: "d"}
	for k, want := range cases {
		if got := o.modelFor(k); got != want {
			t.Errorf("modelFor(%d) = %q, want %q", k, got, want)
		}
	}
}

func TestOllamaBadJSON(t *testing.T) {
	o := ollamaFor(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("this is not json\n"))
	})
	if _, err := o.Generate(context.Background(), Request{}); err == nil {
		t.Error("malformed stream line should error")
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestOllamaTimeoutRequestAndStreamReadErrors(t *testing.T) {
	o := ollamaFor(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"response":"ok","done":true}` + "\n"))
	})
	o.timeout = time.Second
	if _, err := o.Generate(context.Background(), Request{}); err != nil {
		t.Fatalf("bounded Ollama request failed: %v", err)
	}

	o.host = "://invalid"
	if _, err := o.Generate(context.Background(), Request{}); err == nil {
		t.Error("invalid host should fail request construction")
	}

	o.host = "http://ollama.test"
	o.client = &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(&errReader{data: `{"response":"partial"}`}),
			Header:     make(http.Header),
		}, nil
	})}
	res, err := o.Generate(context.Background(), Request{})
	if !errors.Is(err, errBrokenPipe) || res.Text != "partial" {
		t.Fatalf("stream read failure = (%q, %v)", res.Text, err)
	}
}

func TestOllamaSelfStartsOnceAcrossConcurrentCalls(t *testing.T) {
	var calls int32
	orig := ensureRunning
	ensureRunning = func(string) error { atomic.AddInt32(&calls, 1); return errors.New("no server") }
	defer func() { ensureRunning = orig }()

	// Point at a dead address so Generate fails fast after the ensure attempt.
	o := &Ollama{timeout: 2 * time.Second, host: "http://127.0.0.1:0", client: newOllamaClient(), extract: "m", write: "m", edit: "m"}
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = o.Generate(context.Background(), Request{Kind: KindExtract, Prompt: "x"})
		}()
	}
	wg.Wait()
	if got := atomic.LoadInt32(&calls); got != 1 {
		t.Errorf("ensureRunning called %d times across concurrent calls, want exactly 1", got)
	}
}

func TestOllamaSchemaAndGBNF(t *testing.T) {
	var gotBody map[string]any
	o := ollamaFor(t, func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		_, _ = w.Write([]byte(`{"response":"[]","done":true,"done_reason":"stop"}` + "\n"))
	})
	schema := map[string]any{
		"type":  "array",
		"items": map[string]any{"type": "string"},
	}
	res, err := o.Generate(context.Background(), Request{Kind: KindExtract, Schema: schema})
	if err != nil || res.Text != "[]" {
		t.Fatalf("Generate with Schema = (%q, %v)", res.Text, err)
	}
	if gotBody["format"] == nil {
		t.Error("expected format field in payload when Schema is set")
	}
	opts, _ := gotBody["options"].(map[string]any)
	if g, _ := opts["grammar"].(string); !strings.HasPrefix(g, "root ::=") {
		t.Errorf("expected GBNF grammar in options, got %q", g)
	}

	// Calling a second time reuses the cached GBNF grammar without recompiling.
	if _, err := o.Generate(context.Background(), Request{Kind: KindExtract, Schema: schema}); err != nil {
		t.Fatalf("second Generate with cached Schema: %v", err)
	}
	// Unmarshallable schema value falls back to FromJSONSchema directly.
	if _, err := o.cachedGrammar(map[string]any{"type": func() {}}); err == nil {
		t.Error("unmarshallable schema should fail")
	}

	// An unsupported schema must fail fast before contacting the server.
	if _, err := o.Generate(context.Background(), Request{Kind: KindExtract, Schema: map[string]any{"type": "number"}}); err == nil {
		t.Error("unsupported schema type should return a gbnf error")
	}
}

func TestOllamaProfileFallbackResolvesInstalledModel(t *testing.T) {
	var gotModel string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/tags" {
			_, _ = w.Write([]byte(`{"models":[{"name":"qwen3.5:4b"}]}`))
			return
		}
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		gotModel, _ = body["model"].(string)
		_, _ = w.Write([]byte(`{"response":"ok","done":true,"done_reason":"stop"}` + "\n"))
	}))
	t.Cleanup(srv.Close)

	o := NewOllama(config.Config{
		OllamaHost:      srv.URL,
		OllamaModel:     "qwen3.5:9b",
		ExtractModel:    "qwen3.5:9b",
		EditModel:       "qwen3.5:9b",
		ProfileFallback: "qwen3.5:4b",
	})
	// What is recorded is what answers, asked before or after (F136).
	if got := ModelFor(config.Config{OllamaModel: "qwen3.5:9b"}, o, KindWrite); got != "qwen3.5:4b" {
		t.Errorf("ModelFor = %q, want the fallback", got)
	}
	if _, err := o.Generate(context.Background(), Request{Kind: KindWrite}); err != nil {
		t.Fatal(err)
	}
	if gotModel != "qwen3.5:4b" {
		t.Errorf("model = %q, want fallback qwen3.5:4b", gotModel)
	}

	// When /api/tags fails, the primary model stays untouched.
	bad := NewOllama(config.Config{
		OllamaHost:      "http://127.0.0.1:0",
		OllamaModel:     "qwen3.5:9b",
		ProfileFallback: "qwen3.5:4b",
	})
	bad.resolveProfileFallback()
	if bad.write != "qwen3.5:9b" {
		t.Errorf("write = %q after unreachable tags", bad.write)
	}
}

// The header wait has to outlast a cold model load, which took over a minute
// on an 8 GB machine; at 60 seconds the first extraction of a run failed
// while the server was still loading.
func TestOllamaWaitsLongEnoughForAColdModelLoad(t *testing.T) {
	tr, ok := newOllamaClient().Transport.(*http.Transport)
	if !ok {
		t.Fatal("the Ollama client has no *http.Transport")
	}
	if tr.ResponseHeaderTimeout < 2*time.Minute {
		t.Errorf("ResponseHeaderTimeout = %v; a cold model load can take longer", tr.ResponseHeaderTimeout)
	}
	if tr.ResponseHeaderTimeout > 10*time.Minute {
		t.Errorf("ResponseHeaderTimeout = %v; a silent server should still be caught", tr.ResponseHeaderTimeout)
	}
}

// A schema is compiled once: the next request sends what the first one kept.
func TestAGrammarIsCompiledOnce(t *testing.T) {
	o := NewOllama(config.Config{})
	req := Request{Kind: KindExtract, Prompt: "p", Schema: map[string]any{"type": "string"}}
	if _, err := o.requestBody(req); err != nil {
		t.Fatal(err)
	}
	if len(o.grammars) != 1 {
		t.Fatalf("kept %d grammars, want 1", len(o.grammars))
	}
	for key := range o.grammars {
		o.grammars[key] = "kept"
	}
	body, err := o.requestBody(req)
	if err != nil || !strings.Contains(string(body), `"grammar":"kept"`) {
		t.Errorf("the kept grammar was not used: %v %s", err, body)
	}
}

type wrappedOllama struct{ Engine }

func TestModelForNamesEachKindsModel(t *testing.T) {
	cfg := config.Config{OllamaModel: "w", ExtractModel: "x", EditModel: "e"}
	o := NewOllama(cfg)
	for kind, want := range map[Kind]string{KindWrite: "w", KindExtract: "x", KindEdit: "e"} {
		if got := ModelFor(cfg, o, kind); got != want {
			t.Errorf("ModelFor(%v) = %q, want %q", kind, got, want)
		}
	}
	if got := ModelFor(cfg, wrappedOllama{o}, KindEdit); got != "e" {
		t.Errorf("ModelFor(a wrapped Ollama) = %q, want its edit model", got)
	}
	if got := ModelFor(cfg, nil, KindWrite); got != "" {
		t.Errorf("ModelFor(nil) = %q", got)
	}
}
