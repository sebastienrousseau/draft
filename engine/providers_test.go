// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package engine

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/sebastienrousseau/draft/config"
)

func withAvailable(installed map[string]bool, fn func()) {
	orig := available
	available = func(bin string) bool { return installed[bin] }
	defer func() { available = orig }()
	fn()
}

func TestOnlyAKnownProviderIsFound(t *testing.T) {
	if p, ok := LookupProvider("claude"); !ok || p.Bin != "claude" {
		t.Errorf("claude lookup failed: %+v %v", p, ok)
	}
	if _, ok := LookupProvider("missing"); ok {
		t.Error("missing provider should not resolve")
	}
}

func TestProviderNamesKeepTheirOrder(t *testing.T) {
	names := ProviderNames()
	if len(names) != len(Providers()) || names[0] != "claude" {
		t.Errorf("unexpected provider names: %v", names)
	}
}

// One-shot claude is started with no tools. Its ACP adapter keeps its own
// tools and the user's settings, and can run an allowed one before draft fails
// the turn, so auto reaches it last of the engines it may pick (D24).
func TestAutoTriesOneShotClaudeBeforeItsAdapter(t *testing.T) {
	all := map[string]bool{"claude-agent-acp": true, "claude": true, "copilot": true, "codex": true, "agy": true}
	withAvailable(all, func() {
		got := names(Chain(config.Config{Engine: config.EngineAuto}))
		want := []string{"claude", "copilot", "codex", "agy", "claude-acp"}
		if len(got) < len(want) || !slices.Equal(got[:len(want)], want) {
			t.Errorf("Chain(auto) = %v, want it to start %v", got, want)
		}
	})
	// The adapter's older name still finds it when nothing else is installed.
	withAvailable(map[string]bool{"claude-code-acp": true}, func() {
		if p, ok := FirstAvailableProvider(false); !ok || p.Name != "claude-acp" {
			t.Errorf("FirstAvailableProvider = %+v, %v; want claude-acp by its older name", p, ok)
		}
	})
}

func TestClaudeUsesBareWhenAPIKeyIsSet(t *testing.T) {
	var capturedArgs []string
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(ctx context.Context, name string, args ...string) *exec.Cmd {
		capturedArgs = append([]string(nil), args...)
		return fakeExec("default")(ctx, name, args...)
	}

	t.Setenv("ANTHROPIC_API_KEY", "")
	s, _ := NewSession("claude", config.Config{})
	_, _ = s.Generate(t.Context(), Request{Prompt: "hello"})
	if containsRun(capturedArgs, []string{"--bare"}) {
		t.Errorf("keyless claude must not pass --bare: %v", capturedArgs)
	}

	t.Setenv("ANTHROPIC_API_KEY", "sk-ant-test")
	_, _ = s.Generate(t.Context(), Request{Prompt: "hello"})
	if !containsRun(capturedArgs, []string{"--bare"}) {
		t.Errorf("keyed claude must pass --bare: %v", capturedArgs)
	}
}

func TestClassifyACPErrors(t *testing.T) {
	cases := []struct {
		err  *acpError
		want Class
	}{
		{&acpError{Code: -32000, Message: "auth required"}, Auth},
		{&acpError{Code: -32029, Message: "rate limit"}, RateLimited},
		{&acpError{Code: -32002, Message: "gateway timeout"}, Transient},
		{&acpError{Code: -32603, Message: "429", Data: []byte(`{"status":429}`)}, RateLimited},
		{&acpError{Code: -32603, Message: "503", Data: []byte(`{"httpStatus":503}`)}, Transient},
		{&acpError{Code: -32603, Message: "other", Data: []byte(`{}`)}, Unclassified},
	}
	for _, c := range cases {
		if got := Classify(c.err); got != c.want {
			t.Errorf("Classify(%v) = %v, want %v", c.err, got, c.want)
		}
	}
}

func TestFirstAvailableProvider(t *testing.T) {
	// amp and crush are experimental; without opt-in none qualify.
	withAvailable(map[string]bool{"amp": true, "crush": true}, func() {
		if _, ok := FirstAvailableProvider(false); ok {
			t.Error("experimental providers should be skipped without opt-in")
		}
		p, ok := FirstAvailableProvider(true)
		if !ok || p.Name != "amp" { // amp precedes crush in preference order
			t.Errorf("expected amp first with opt-in, got %+v %v", p, ok)
		}
	})
	// copilot is verified (non-experimental) and qualifies by default.
	withAvailable(map[string]bool{"copilot": true}, func() {
		if p, ok := FirstAvailableProvider(false); !ok || p.Name != "copilot" {
			t.Errorf("copilot should qualify by default, got %+v %v", p, ok)
		}
	})
	withAvailable(map[string]bool{}, func() {
		if _, ok := FirstAvailableProvider(false); ok {
			t.Error("no providers installed should yield ok=false")
		}
	})
}

func TestChainAutoSkipsExperimental(t *testing.T) {
	// amp is experimental, so auto skips it unless opted in.
	withAvailable(map[string]bool{"claude": true, "amp": true}, func() {
		chain := Chain(config.Config{Engine: config.EngineAuto})
		if names(chain)[0] != "claude" || names(chain)[len(chain)-1] != "ollama" {
			t.Errorf("unexpected chain: %v", names(chain))
		}
		for _, n := range names(chain) {
			if n == "amp" {
				t.Error("experimental amp should be skipped in default auto mode")
			}
		}
		// With opt-in, amp joins the chain.
		chain = Chain(config.Config{Engine: config.EngineAuto, Experimental: true})
		got := names(chain)
		if len(got) != 3 || got[0] != "claude" || got[1] != "amp" || got[2] != "ollama" {
			t.Errorf("experimental opt-in chain wrong: %v", got)
		}
	})
}

func TestChainAutoNoProviders(t *testing.T) {
	withAvailable(map[string]bool{}, func() {
		chain := Chain(config.Config{Engine: config.EngineAuto})
		if len(chain) != 1 || chain[0].Name() != "ollama" {
			t.Errorf("expected ollama-only chain, got %d engines", len(chain))
		}
	})
}

func TestChainForcedProvider(t *testing.T) {
	chain := Chain(config.Config{Engine: "grok"})
	if len(chain) != 2 || chain[0].Name() != "grok" || chain[1].Name() != "ollama" {
		t.Errorf("forced provider chain wrong: %v", names(chain))
	}
}

func TestChainForcedUnknownProvider(t *testing.T) {
	chain := Chain(config.Config{Engine: "does-not-exist"})
	if len(chain) != 1 || chain[0].Name() != "ollama" {
		t.Errorf("unknown provider should fall back to ollama-only, got %v", names(chain))
	}
}

func TestOllamaModeUsesOllamaOnly(t *testing.T) {
	chain := Chain(config.Config{Engine: config.EngineOllama})
	if len(chain) != 1 || chain[0].Name() != "ollama" {
		t.Errorf("ollama mode should be ollama-only, got %v", names(chain))
	}
}

func TestTheModelOverrideBeatsTheDefault(t *testing.T) {
	if got := ResolveModel(config.Config{}, nil); got != "" {
		t.Errorf("nil engine should give empty model, got %q", got)
	}
	claude, _ := NewSession("claude", config.Config{})
	if got := ResolveModel(config.Config{}, claude); got != "sonnet" {
		t.Errorf("claude default model = %q, want sonnet", got)
	}
	if got := ResolveModel(config.Config{Model: "opus"}, claude); got != "opus" {
		t.Errorf("override model = %q, want opus", got)
	}
	crush, _ := NewSession("crush", config.Config{})
	if got := ResolveModel(config.Config{}, crush); got != "session default" {
		t.Errorf("crush (no default) = %q, want 'session default'", got)
	}
	ollama := NewOllama(config.Config{OllamaModel: "gemma3:4b"})
	if got := ResolveModel(config.Config{OllamaModel: "gemma3:4b"}, ollama); got != "gemma3:4b" {
		t.Errorf("ollama model = %q, want gemma3:4b", got)
	}
}

func TestAnInstalledEngineIsAvailable(t *testing.T) {
	if !IsAvailable("auto") {
		t.Error("auto should always be available")
	}
	withAvailable(map[string]bool{"claude": true, "ollama": true}, func() {
		if !IsAvailable("claude") {
			t.Error("claude should be available when installed")
		}
		if !IsAvailable("ollama") {
			t.Error("ollama should be available when installed")
		}
		if IsAvailable("codex") {
			t.Error("codex should not be available when not installed")
		}
		if IsAvailable("unknown") {
			t.Error("unknown providers should not be available")
		}
	})
}

func TestNetworkAndOllamaHelpers(t *testing.T) {
	origDial := dialTimeout
	defer func() { dialTimeout = origDial }()

	newConn := func() net.Conn {
		client, server := net.Pipe()
		_ = server.Close()
		return client
	}

	dialTimeout = func(_, _ string, _ time.Duration) (net.Conn, error) {
		return newConn(), nil
	}
	if !IsOnline() {
		t.Error("a successful primary probe should report online")
	}

	probes := 0
	dialTimeout = func(_, _ string, _ time.Duration) (net.Conn, error) {
		probes++
		if probes == 1 {
			return nil, errors.New("primary unavailable")
		}
		return newConn(), nil
	}
	if !IsOnline() || probes != 2 {
		t.Errorf("fallback probe should report online after two attempts, got %d", probes)
	}

	dialTimeout = func(_, _ string, _ time.Duration) (net.Conn, error) {
		return nil, errors.New("offline")
	}
	if IsOnline() {
		t.Error("failed primary and fallback probes should report offline")
	}

	if IsOllamaRunning("http://127.0.0.1:59999") {
		t.Error("unreachable host should return false for IsOllamaRunning")
	}
}

func TestEnsureOllamaRunning(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer ts.Close()

	if err := EnsureOllamaRunning(ts.URL); err != nil {
		t.Errorf("EnsureOllamaRunning on running host failed: %v", err)
	}

	withAvailable(map[string]bool{"ollama": false}, func() {
		if err := EnsureOllamaRunning("http://127.0.0.1:59998"); err == nil {
			t.Error("EnsureOllamaRunning without binary should return error")
		}
	})
}

func TestOllamaDefaultHostAndStartFailure(t *testing.T) {
	_ = IsOllamaRunning("")

	withAvailable(map[string]bool{"ollama": true}, func() {
		t.Setenv("PATH", t.TempDir())
		if err := EnsureOllamaRunning("http://127.0.0.1:1"); err == nil || !strings.Contains(err.Error(), "failed to start") {
			t.Fatalf("missing executable start error = %v", err)
		}
	})
}

func TestEnsureOllamaRunningStartsServer(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake Ollama process is a POSIX shell script")
	}

	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if requests.Add(1) == 1 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	binDir := t.TempDir()
	ollamaPath := filepath.Join(binDir, "ollama")
	if err := os.WriteFile(ollamaPath, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))

	if err := EnsureOllamaRunning(server.URL); err != nil {
		t.Fatalf("EnsureOllamaRunning should recover after starting Ollama: %v", err)
	}
	if requests.Load() < 2 {
		t.Fatalf("expected readiness to be checked again, got %d request(s)", requests.Load())
	}
}

func names(engs []Engine) []string {
	out := make([]string, len(engs))
	for i, e := range engs {
		out[i] = e.Name()
	}
	return out
}

// The table used to be an exported slice that callers were invited to append
// to, which races every read of it in a concurrent program.
func TestRegistryIsConcurrencySafe(t *testing.T) {
	t.Cleanup(ResetProviders)

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_ = Register(Provider{Name: fmt.Sprintf("probe-%d", i), Bin: "probe"})
		}(i)
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = Providers()
			_ = ProviderNames()
			_, _ = LookupProvider("claude")
			_, _ = FirstAvailableProvider(true)
		}()
	}
	wg.Wait()

	if _, ok := LookupProvider("probe-0"); !ok {
		t.Error("a registered provider is not visible")
	}
}

func TestProvidersReturnsACopy(t *testing.T) {
	got := Providers()
	if len(got) == 0 {
		t.Fatal("Providers() is empty")
	}
	got[0].Name = "mutated"
	if fresh := Providers(); fresh[0].Name == "mutated" {
		t.Error("mutating the returned slice changed the registry")
	}
}

func TestRegisterReplacesByName(t *testing.T) {
	t.Cleanup(ResetProviders)
	before := len(Providers())
	if err := Register(Provider{Name: "claude", Bin: "elsewhere"}); err != nil {
		t.Fatal(err)
	}
	if got := len(Providers()); got != before {
		t.Errorf("registry grew to %d; a same-name provider should replace", got)
	}
	p, _ := LookupProvider("claude")
	if p.Bin != "elsewhere" {
		t.Errorf("Bin = %q, want the replacement", p.Bin)
	}
}

// A provider missing either field would fail at the point of a generation
// call, with a far worse message than this.
func TestRegisterRejectsAnUnrunnableProvider(t *testing.T) {
	t.Cleanup(ResetProviders)
	for _, p := range []Provider{{}, {Name: "  "}, {Name: "x"}, {Name: "x", Bin: " "}} {
		if err := Register(p); err == nil {
			t.Errorf("Register(%+v) = nil, want an error", p)
		}
	}
}

func TestOllamaModelsListsPulledModels(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/tags" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(`{"models":[{"name":"gemma3:4b"},{"name":"qwen3:latest"}]}`))
	}))
	defer srv.Close()
	got, err := OllamaModels(srv.URL + "/")
	if err != nil || strings.Join(got, ",") != "gemma3:4b,qwen3:latest" {
		t.Errorf("OllamaModels = %v, %v", got, err)
	}
}

func TestOllamaModelsReportsFailures(t *testing.T) {
	for name, h := range map[string]http.HandlerFunc{
		"status": func(w http.ResponseWriter, _ *http.Request) { http.Error(w, "x", http.StatusInternalServerError) },
		"json":   func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("not json")) },
	} {
		srv := httptest.NewServer(h)
		if _, err := OllamaModels(srv.URL); err == nil {
			t.Errorf("%s: want an error", name)
		}
		srv.Close()
	}
	if _, err := OllamaModels("http://127.0.0.1:59999"); err == nil {
		t.Error("unreachable host: want an error")
	}
}

func TestOllamaModelSizesAndUnload(t *testing.T) {
	var unloaded string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/tags":
			_, _ = w.Write([]byte(`{"models":[{"name":"qwen3.5:4b","size":4000000000},{"name":"qwen3.5:0.8b","size":1300000000}]}`))
		case "/api/generate":
			b, _ := io.ReadAll(r.Body)
			unloaded = string(b)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	sizes, err := OllamaModelSizes(srv.URL)
	if err != nil || sizes["qwen3.5:4b"] != 4000000000 || sizes["qwen3.5:0.8b"] != 1300000000 {
		t.Errorf("OllamaModelSizes = %v, %v", sizes, err)
	}
	if err := UnloadOllama(srv.URL, "qwen3.5:4b"); err != nil || unloaded != `{"keep_alive":0,"model":"qwen3.5:4b"}` {
		t.Errorf("UnloadOllama sent %s, %v", unloaded, err)
	}
	if _, err := OllamaModelSizes("http://127.0.0.1:59999"); err == nil {
		t.Error("unreachable host: want an error")
	}
	if err := UnloadOllama("http://127.0.0.1:59999", "m"); err == nil {
		t.Error("unreachable host: want an error")
	}
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { http.Error(w, "x", http.StatusNotFound) }))
	defer bad.Close()
	if err := UnloadOllama(bad.URL, "m"); err == nil {
		t.Error("a refused unload: want an error")
	}
}
