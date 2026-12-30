// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package engine

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/sebastienrousseau/draft/config"
)

// TestTheHelperActsAsAProvider is not a real test: it is re-executed as the fake provider
// CLI by fakeExec. Its behaviour is driven by environment variables so a single
// helper can play a well-behaved CLI, a failing CLI, or an echo of its input.
func TestTheHelperActsAsAProvider(t *testing.T) {
	if os.Getenv("GO_WANT_HELPER_PROCESS") != "1" {
		return
	}
	switch os.Getenv("HELPER_MODE") {
	case "fail":
		os.Stderr.WriteString("boom: not logged in\nsecond line\n")
		os.Exit(3)
	case "fail-empty":
		os.Exit(3)
	case "echo-args":
		// Print the arguments after the "--" separator so tests can assert them.
		args := os.Args
		for i, a := range args {
			if a == "--" {
				os.Stdout.WriteString(strings.Join(args[i+1:], "\x1f"))
				break
			}
		}
	case "echo-schema":
		// Print the schema the provider was given: the inline value after
		// --json-schema, or the contents of the file after --output-schema.
		args := os.Args
		for i, a := range args[:len(args)-1] {
			switch a {
			case "--json-schema":
				// claude speaks stream-json, so answer in its result event.
				os.Stdout.WriteString(`{"type":"result","subtype":"success","is_error":false,"result":` + jsonString("INLINE:"+args[i+1]) + "}\n")
			case "--output-schema":
				data, err := os.ReadFile(args[i+1])
				if err != nil {
					os.Stdout.WriteString("UNREADABLE:" + err.Error())
					break
				}
				// codex answers in the events of "exec --json".
				os.Stdout.WriteString(`{"type":"item.completed","item":{"type":"agent_message","text":` + jsonString("FILE:"+args[i+1]+"\x1f"+string(data)) + "}}\n")
			}
		}
	case "echo-stdin":
		buf := new(strings.Builder)
		_, _ = io.Copy(buf, os.Stdin)
		os.Stdout.WriteString("STDIN:" + buf.String())
	case "stream-json":
		os.Stdout.WriteString(`{"type":"system","subtype":"init"}` + "\n")
		os.Stdout.WriteString(`{"type":"stream_event","event":{"type":"content_block_delta","delta":{"type":"text_delta","text":"# Hi"}}}` + "\n")
		os.Stdout.WriteString(`{"type":"stream_event","event":{"type":"content_block_delta","delta":{"type":"text_delta","text":" there."}}}` + "\n")
		os.Stdout.WriteString(`{"type":"result","subtype":"success","is_error":false,"result":"# Hi there."}` + "\n")
	case "stream-json-noresult":
		os.Stdout.WriteString(`{"type":"stream_event","event":{"type":"content_block_delta","delta":{"type":"text_delta","text":"only deltas"}}}` + "\n")
	case "stream-json-failure":
		os.Stdout.WriteString(os.Getenv("HELPER_OUTPUT"))
		os.Exit(1)
	case "stream-json-error":
		os.Stdout.WriteString(`{"type":"result","subtype":"error_max_turns","is_error":true,"result":""}` + "\n")
	case "agy-stream":
		// Echo back the prompt text from the NDJSON user event as an agy-shaped
		// result, so the round trip (envelope in, result out) is exercised.
		in := new(strings.Builder)
		_, _ = io.Copy(in, os.Stdin)
		var evt struct {
			Message struct {
				Content []struct {
					Text string `json:"text"`
				} `json:"content"`
			} `json:"message"`
		}
		text := ""
		if err := json.Unmarshal([]byte(strings.TrimSpace(in.String())), &evt); err == nil && len(evt.Message.Content) > 0 {
			text = evt.Message.Content[0].Text
		}
		os.Stdout.WriteString(`{"event":"init","conversation_id":"x"}` + "\n")
		os.Stdout.WriteString(`{"event":"result","result":{"status":"SUCCESS","response":` + jsonString("GOT:"+text) + `}}` + "\n")
	case "agy-error":
		os.Stdout.WriteString(`{"event":"result","result":{"status":"ERROR","response":"","error":"agy could not do it\nsecond line"}}` + "\n")
	case "agy-tool":
		// A turn that starts a tool and would only answer much later: the
		// answer must never be waited for, let alone returned.
		os.Stdout.WriteString(`{"event":"step_update","step_update":{"state":"ACTIVE","step_type":"tool","tool_name":"read_file"}}` + "\n")
		time.Sleep(30 * time.Second)
		os.Stdout.WriteString(`{"event":"result","result":{"status":"SUCCESS","response":"secret"}}` + "\n")
	case "acp-agent":
		acpFakeAgent(false)
	case "acp-agent-badversion":
		acpFakeAgent(true)
	case "sleep":
		time.Sleep(30 * time.Second)
	case "grandchild-hang":
		spawnGrandchild(true)
		time.Sleep(30 * time.Second)
	case "grandchild-linger":
		spawnGrandchild(false)
		os.Stdout.WriteString("# Title\n\nbody text.")
	case "stream-json-oversized":
		// One line past the parser's 8 MiB ceiling, then more output: the
		// parser gives up partway and the CLI is left blocked on a full pipe.
		os.Stdout.WriteString(`{"type":"result","result":"` + strings.Repeat("x", 9<<20) + `"}` + "\n")
		os.Stdout.WriteString(strings.Repeat("y\n", 1<<20))
	case "flood":
		// A CLI that never stops talking: far more than any answer, then the
		// pipe held open, so only a cap on what is read ends the call early.
		line := strings.Repeat("x", 1023) + "\n"
		for range 8 << 10 {
			os.Stdout.WriteString(line)
		}
		time.Sleep(30 * time.Second)
	case "stream-json-refusal":
		// Observed from claude 2.x: a refusal result, nothing on stderr,
		// and a non-zero exit.
		os.Stdout.WriteString(`{"type":"result","subtype":"success","is_error":false,"result":"","stop_reason":"refusal","terminal_reason":"api_error"}` + "\n")
		os.Exit(1)
	default:
		os.Stdout.WriteString("# Title\n\nbody text.")
	}
	os.Exit(0)
}

// spawnGrandchild starts a long-lived copy of the helper that inherits the
// caller's stderr, and its stdout too when holdStdout is set: the stray
// background process a CLI can leave behind. Its pid goes to HELPER_PIDFILE.
func spawnGrandchild(holdStdout bool) {
	cmd := exec.Command(os.Args[0], "-test.run=TestTheHelperActsAsAProvider")
	cmd.Env = append(os.Environ(), "HELPER_MODE=sleep")
	cmd.Stderr = os.Stderr
	if os.Getenv("HELPER_DETACH") == "1" {
		detach(cmd)
	}
	if holdStdout {
		cmd.Stdout = os.Stdout
	}
	if err := cmd.Start(); err != nil {
		os.Exit(9)
	}
	if f := os.Getenv("HELPER_PIDFILE"); f != "" {
		_ = os.WriteFile(f, []byte(strconv.Itoa(cmd.Process.Pid)), 0o600)
	}
}

// fakeExec returns an *exec.Cmd that re-runs this test binary as the helper
// process, in the given mode.
func fakeExec(mode string) func(ctx context.Context, name string, args ...string) *exec.Cmd {
	return func(ctx context.Context, name string, args ...string) *exec.Cmd {
		cs := append([]string{"-test.run=TestTheHelperActsAsAProvider", "--", name}, args...)
		cmd := exec.CommandContext(ctx, os.Args[0], cs...)
		cmd.Env = append(os.Environ(), "GO_WANT_HELPER_PROCESS=1", "HELPER_MODE="+mode)
		return cmd
	}
}

func withExec(mode string, fn func()) {
	orig := execCommand
	execCommand = fakeExec(mode)
	defer func() { execCommand = orig }()
	fn()
}

func TestSessionGenerateSuccess(t *testing.T) {
	withExec("default", func() {
		s, ok := NewSession("cursor-agent", config.Config{}) // a text-mode provider
		if !ok {
			t.Fatal("the provider should exist")
		}
		var streamed strings.Builder
		res, err := s.Generate(context.Background(), Request{
			Kind:    KindWrite,
			Prompt:  "write it",
			OnChunk: func(c string) { streamed.WriteString(c) },
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !strings.HasPrefix(res.Text, "# Title") {
			t.Errorf("unexpected text: %q", res.Text)
		}
		if streamed.Len() == 0 {
			t.Error("OnChunk was never called")
		}
	})
}

func TestSessionGenerateError(t *testing.T) {
	withExec("fail", func() {
		s, _ := NewSession("codex", config.Config{})
		_, err := s.Generate(context.Background(), Request{Prompt: "x"})
		if err == nil {
			t.Fatal("expected error from failing CLI")
		}
		// Only the first stderr line is surfaced, prefixed with the provider.
		if !strings.Contains(err.Error(), "codex: boom") {
			t.Errorf("error should carry provider + first stderr line, got %q", err)
		}
	})
}

func TestSessionTimeoutAndEmptyStderr(t *testing.T) {
	withExec("default", func() {
		s := &Session{provider: Provider{Name: "test", Bin: "test"}, timeout: 10 * time.Second}
		if _, err := s.Generate(context.Background(), Request{Prompt: "x"}); err != nil {
			t.Fatalf("bounded successful session failed: %v", err)
		}
	})
	withExec("fail-empty", func() {
		s := &Session{provider: Provider{Name: "test", Bin: "test"}}
		if _, err := s.Generate(context.Background(), Request{Prompt: "x"}); err == nil || !strings.Contains(err.Error(), "exit status") {
			t.Fatalf("empty stderr should fall back to the process error, got %v", err)
		}
	})
}

func TestSessionPromptViaStdin(t *testing.T) {
	withExec("echo-stdin", func() {
		// A text-mode provider that delivers the prompt on stdin.
		s := &Session{provider: Provider{Name: "t", Bin: "cli", PromptViaStdin: true}}
		res, err := s.Generate(context.Background(), Request{Prompt: "hello prompt"})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(res.Text, "STDIN:hello prompt") {
			t.Errorf("prompt should be delivered on stdin, got %q", res.Text)
		}
	})
}

func TestSessionStreamJSON(t *testing.T) {
	withExec("stream-json", func() {
		s := &Session{provider: Provider{Name: "claude", Bin: "claude", PromptViaStdin: true, StreamJSON: true}}
		var streamed strings.Builder
		res, err := s.Generate(context.Background(), Request{Prompt: "p", OnChunk: func(c string) { streamed.WriteString(c) }})
		if err != nil {
			t.Fatal(err)
		}
		if res.Text != "# Hi there." {
			t.Errorf("stream-json result = %q, want %q", res.Text, "# Hi there.")
		}
		if streamed.String() != "# Hi there." {
			t.Errorf("deltas should stream to OnChunk, got %q", streamed.String())
		}
	})
}

func TestSessionStreamJSONError(t *testing.T) {
	withExec("stream-json-error", func() {
		s := &Session{provider: Provider{Name: "claude", Bin: "claude", PromptViaStdin: true, StreamJSON: true}}
		_, err := s.Generate(context.Background(), Request{Prompt: "p"})
		if err == nil || !strings.Contains(err.Error(), "error_max_turns") {
			t.Errorf("stream-json is_error should surface as an error, got %v", err)
		}
	})
}

// The claude CLI reports a refusal as a result event and then exits 1 with
// an empty stderr. Session used to surface that as "claude: exit status 1",
// indistinguishable from a crash, and the pipeline demoted the provider for
// the rest of the queue.
func TestSessionRefusalOutranksTheExitStatus(t *testing.T) {
	var launched *exec.Cmd
	orig := execCommand
	execCommand = func(ctx context.Context, name string, args ...string) *exec.Cmd {
		launched = fakeExec("stream-json-refusal")(ctx, name, args...)
		return launched
	}
	defer func() { execCommand = orig }()

	s := &Session{provider: Provider{Name: "claude", Bin: "claude", PromptViaStdin: true, StreamJSON: true}}
	_, err := s.Generate(context.Background(), Request{Prompt: "p"})
	if !errors.Is(err, ErrRefused) {
		t.Fatalf("err = %v, want ErrRefused", err)
	}
	if !strings.HasPrefix(err.Error(), "claude: ") {
		t.Errorf("error should name the provider, got %q", err)
	}
	if launched == nil || launched.ProcessState == nil {
		t.Error("Session.Generate must reap the child process with cmd.Wait() even on refusal")
	}
}

func TestSessionPromptViaArg(t *testing.T) {
	withExec("echo-args", func() {
		// amp reads the prompt only as a positional argument (-x, then prompt).
		s, _ := NewSession("amp", config.Config{})
		res, err := s.Generate(context.Background(), Request{Prompt: "arg prompt"})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(res.Text, "arg prompt") {
			t.Errorf("prompt should be the final arg, got %q", res.Text)
		}
		if !strings.Contains(res.Text, "-x") {
			t.Errorf("provider args should be present, got %q", res.Text)
		}
	})
}

// Providers confirmed to read stdin must not also leak the prompt into argv,
// where a process listing would expose it along with the source text it quotes.
func TestStdinProvidersKeepThePromptOutOfArgv(t *testing.T) {
	for _, name := range []string{"claude", "codex", "cursor-agent", "goose"} {
		t.Run(name, func(t *testing.T) {
			p, ok := LookupProvider(name)
			if !ok {
				t.Fatalf("provider %q is not registered", name)
			}
			if !p.PromptViaStdin {
				t.Fatalf("%s was verified to read stdin; PromptViaStdin must be set", name)
			}
			withExec("echo-args", func() {
				s, _ := NewSession(name, config.Config{})
				res, err := s.Generate(context.Background(), Request{Prompt: "secret source quote"})
				if err != nil {
					t.Fatal(err)
				}
				if strings.Contains(res.Text, "secret source quote") {
					t.Errorf("prompt reached argv for %s: %q", name, res.Text)
				}
			})
		})
	}
}

func TestSessionModelFlag(t *testing.T) {
	withExec("echo-args", func() {
		s, _ := NewSession("cursor-agent", config.Config{Model: "opus"}) // text-mode with --model
		res, _ := s.Generate(context.Background(), Request{Prompt: "p"})
		if !strings.Contains(res.Text, "--model\x1fopus") {
			t.Errorf("model flag should be passed, got %q", res.Text)
		}
	})
	withExec("echo-args", func() {
		// A provider without a model flag must not receive one.
		s, _ := NewSession("crush", config.Config{Model: "whatever"})
		res, _ := s.Generate(context.Background(), Request{Prompt: "p"})
		if strings.Contains(res.Text, "--model") {
			t.Errorf("crush has no model flag; none should be passed, got %q", res.Text)
		}
	})
}

func TestNewSessionUnknown(t *testing.T) {
	if _, ok := NewSession("nope", config.Config{}); ok {
		t.Error("unknown provider should not resolve")
	}
}

func TestSessionDefaultModel(t *testing.T) {
	s, _ := NewSession("claude", config.Config{}) // no override -> provider default
	if s.model != "sonnet" {
		t.Errorf("expected default model sonnet, got %q", s.model)
	}
}

func TestFirstLineHelper(t *testing.T) {
	if firstLine("only line") != "only line" {
		t.Error("no-newline case")
	}
	if firstLine("first\nsecond") != "first" {
		t.Error("multi-line case")
	}
}

func TestSessionStdinPlaceholder(t *testing.T) {
	withExec("echo-args", func() {
		// A provider that streams the prompt on stdin but needs a positional
		// placeholder marker.
		s := &Session{provider: Provider{Name: "t", Bin: "claude", PromptViaStdin: true, StdinPlaceholder: "-"}}
		res, err := s.Generate(context.Background(), Request{Prompt: "p"})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(res.Text, "-") {
			t.Errorf("stdin placeholder should be appended, got %q", res.Text)
		}
	})
}

func TestSessionContextCancelled(t *testing.T) {
	withExec("default", func() {
		s, _ := NewSession("claude", config.Config{})
		ctx, cancel := context.WithCancel(context.Background())
		cancel() // cancelled before the call
		if _, err := s.Generate(ctx, Request{Prompt: "p"}); err == nil {
			t.Error("a cancelled context should abort the session call")
		}
	})
}

func TestSessionStreamJSONNoResult(t *testing.T) {
	withExec("stream-json-noresult", func() {
		s := &Session{provider: Provider{Name: "claude", Bin: "claude", PromptViaStdin: true, StreamJSON: true}}
		res, err := s.Generate(context.Background(), Request{Prompt: "p"})
		if err != nil || res.Text != "only deltas" {
			t.Errorf("no-result stream should return accumulated deltas, got %q %v", res.Text, err)
		}
	})
}

func jsonString(v string) string {
	b, _ := json.Marshal(v)
	return string(b)
}

// agy delivers the prompt as an NDJSON user event on stdin, keeping it out of
// argv, and its answer is the result event's response.
func TestSessionAgyStreamJSON(t *testing.T) {
	withExec("agy-stream", func() {
		s, ok := NewSession("agy", config.Config{})
		if !ok {
			t.Fatal("agy provider should exist")
		}
		res, err := s.Generate(context.Background(), Request{Kind: KindExtract, Prompt: "extract this"})
		if err != nil {
			t.Fatal(err)
		}
		if res.Text != "GOT:extract this" {
			t.Errorf("round trip = %q", res.Text)
		}
	})
	withExec("agy-error", func() {
		s, _ := NewSession("agy", config.Config{})
		_, err := s.Generate(context.Background(), Request{Prompt: "x"})
		if err == nil || !strings.Contains(err.Error(), "could not do it") {
			t.Errorf("an agy ERROR result should surface, got %v", err)
		}
	})
}

// agy loads tools no setting removes, so a turn that starts one is stopped
// and failed rather than read to the end.
func TestAgyTurnThatRunsAToolFails(t *testing.T) {
	withExec("agy-tool", func() {
		s, _ := NewSession("agy", config.Config{})
		start := time.Now()
		res, err := s.Generate(context.Background(), Request{Prompt: "x"})
		if !errors.Is(err, ErrToolUse) {
			t.Fatalf("err = %v, want ErrToolUse", err)
		}
		if res.Text != "" {
			t.Errorf("a tool turn returned text %q", res.Text)
		}
		if d := time.Since(start); d > 10*time.Second {
			t.Errorf("the tool turn was waited out (%s), not stopped", d)
		}
	})
}

func TestAgyUserEventShape(t *testing.T) {
	env := agyUserEvent("hello \"world\"")
	var got struct {
		Event   string `json:"event"`
		Message struct {
			Role    string `json:"role"`
			Content []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"content"`
		} `json:"message"`
	}
	if err := json.Unmarshal([]byte(env), &got); err != nil {
		t.Fatalf("envelope is not valid JSON: %v", err)
	}
	if got.Event != "user" || got.Message.Role != "user" || len(got.Message.Content) != 1 ||
		got.Message.Content[0].Type != "text" || got.Message.Content[0].Text != `hello "world"` {
		t.Errorf("envelope = %s", env)
	}
	if !strings.HasSuffix(env, "\n") {
		t.Error("the envelope must be newline-terminated for NDJSON")
	}
}

func TestParseAgyStreamJSONStreamsAndErrors(t *testing.T) {
	stream := strings.Join([]string{
		`{"event":"init"}`,
		`not json, a banner`,
		`{"event":"assistant","content":{"text":"par"}}`,
		`{"event":"assistant","content":{"text":"tial"}}`,
		`{"event":"result","result":{"status":"SUCCESS","response":"final answer"}}`,
	}, "\n")
	var streamed strings.Builder
	out, _, err := parseAgyStreamJSON(strings.NewReader(stream), func(s string) { streamed.WriteString(s) })
	if err != nil || out != "final answer" {
		t.Fatalf("out=%q err=%v", out, err)
	}
	if streamed.String() != "partial" {
		t.Errorf("chunks = %q", streamed.String())
	}
	// No result event: fall back to the accumulated text.
	out, _, _ = parseAgyStreamJSON(strings.NewReader(`{"event":"assistant","content":{"text":"only chunks"}}`), nil)
	if out != "only chunks" {
		t.Errorf("fallback = %q", out)
	}
	// An error result with no message uses the default.
	_, _, err = parseAgyStreamJSON(strings.NewReader(`{"event":"result","result":{"status":"ERROR"}}`), nil)
	if err == nil || !strings.Contains(err.Error(), "agy reported an error") {
		t.Errorf("default error = %v", err)
	}
}

func TestParseAgyStreamJSONReportsUsage(t *testing.T) {
	// agy reports a total only.
	stream := `{"event":"result","result":{"status":"SUCCESS","response":"ok","usage":{"total_tokens":4200}}}`
	_, usage, err := parseAgyStreamJSON(strings.NewReader(stream), nil)
	if err != nil || !usage.Reported || usage.InputTokens != 4200 {
		t.Errorf("agy total usage = %+v err=%v", usage, err)
	}
	// Explicit in/out win over a total.
	stream = `{"event":"result","result":{"status":"SUCCESS","response":"ok","usage":{"input_tokens":100,"output_tokens":30,"total_tokens":130}}}`
	_, usage, _ = parseAgyStreamJSON(strings.NewReader(stream), nil)
	if usage.InputTokens != 100 || usage.OutputTokens != 30 {
		t.Errorf("agy in/out usage = %+v", usage)
	}
}

// A parser that gives up partway must not leave the CLI blocked on a full
// pipe until the call timeout kills it (P-H1).
func TestSessionReturnsPromptlyAfterAStreamError(t *testing.T) {
	withExec("stream-json-oversized", func() {
		s, _ := NewSession("claude", config.Config{CallTimeout: 20 * time.Second})
		start := time.Now()
		_, err := s.Generate(context.Background(), Request{Prompt: "x"})
		if err == nil || !strings.Contains(err.Error(), "too long") {
			t.Errorf("expected the parser's error, got %v", err)
		}
		if d := time.Since(start); d > 10*time.Second {
			t.Errorf("returned after %s: the CLI was left blocked on its output", d)
		}
	})
}

// A call that runs out of time, or whose caller gives up, is reported as
// exactly that, wrapped, so the engine chain can tell a provider's own
// timeout (a hung backend, worth failing over from) from the caller
// abandoning the run. The killed process's exit status says neither.
func TestSessionTimeoutAndCancelAreWrapped(t *testing.T) {
	withExec("sleep", func() {
		s, _ := NewSession("codex", config.Config{CallTimeout: 300 * time.Millisecond})
		_, err := s.Generate(context.Background(), Request{Prompt: "x"})
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("timeout: err = %v, want a wrapped context.DeadlineExceeded", err)
		}

		s, _ = NewSession("codex", config.Config{CallTimeout: time.Minute})
		ctx, cancel := context.WithCancel(context.Background())
		time.AfterFunc(300*time.Millisecond, cancel)
		_, err = s.Generate(ctx, Request{Prompt: "x"})
		if !errors.Is(err, context.Canceled) {
			t.Errorf("cancel: err = %v, want a wrapped context.Canceled", err)
		}
	})
}
