// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package engine

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/internal/proc"
)

// execCommand builds the command used to invoke a provider CLI. It is a package
// variable so tests can substitute a fake command without spawning processes.
var execCommand = exec.CommandContext

// providerCommand builds the command that runs p in dir: its environment
// stripped of draft's configuration and every credential but p's own, and its
// lifetime bounded by ctx together with anything it starts.
func providerCommand(ctx context.Context, p Provider, dir string, args ...string) *exec.Cmd {
	bin, _ := resolveProviderBin(p)
	cmd := execCommand(ctx, bin, args...)
	cmd.Dir = dir
	// Filter whatever environment the command already carries, rather than
	// replacing it: exec.CommandContext leaves Env nil to mean "inherit", but
	// a caller that has set one deliberately must keep it.
	if cmd.Env == nil {
		cmd.Env = os.Environ()
	}
	cmd.Env = sessionEnv(cmd.Env, p.Credentials)
	proc.Bound(cmd)
	return cmd
}

// mkTempDir is os.MkdirTemp, as a variable so the failure path is testable.
var mkTempDir = os.MkdirTemp

// Session generates text by driving a token-free agent CLI (Claude, Codex,
// Gemini, Copilot, Cursor, Amp, Crush, Goose, Grok, Qwen, ...) in headless
// mode. Authentication comes entirely from the CLI's own logged-in session.
type Session struct {
	provider Provider
	model    string
	timeout  time.Duration
}

// NewSession builds a Session for a named provider, applying the configured
// model override (falling back to the provider's default). It returns false if
// the provider name is unknown.
func NewSession(name string, cfg config.Config) (*Session, bool) {
	p, ok := LookupProvider(name)
	if !ok {
		return nil, false
	}
	model := strings.TrimSpace(cfg.Model)
	if model == "" {
		model = p.DefaultModel
	}
	return &Session{provider: p, model: model, timeout: cfg.CallTimeout}, true
}

// Name implements Engine, returning the provider name.
func (s *Session) Name() string { return s.provider.Name }

// Generate runs the provider CLI once and returns its assistant text, streaming
// output to req.OnChunk as it arrives. The large grounded prompt is delivered
// on stdin when the provider supports it (avoiding ARG_MAX limits) and as a
// positional argument otherwise.
func (s *Session) Generate(ctx context.Context, req Request) (Result, error) {
	// Bound the call so a wedged provider CLI cannot hang the run forever.
	// The ceiling is generous (see config.DefaultCallTimeout); it exists to
	// catch a hang, not to cut short a slow but healthy generation.
	if s.timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, s.timeout)
		defer cancel()
	}

	// Run the provider in an empty directory of our own, never the user's.
	//
	// A provider CLI started in the working directory loads whatever agent
	// configuration lives there — CLAUDE.md, AGENTS.md, .mcp.json, project
	// settings — and draft's prompts carry verbatim text from a third-party
	// document. Inheriting that context both widens the blast radius of a
	// crafted source and pays for MCP server startup on every one of the
	// dozen-plus calls a paper costs.
	dir, err := mkTempDir("", "draft-session-")
	if err != nil {
		return Result{}, fmt.Errorf("%s: could not create an isolated working directory: %w", s.provider.Name, err)
	}
	defer func() { _ = os.RemoveAll(dir) }()

	args, promptFile, err := s.stageArgs(dir, req)
	if err != nil {
		return Result{}, err
	}
	cmd := providerCommand(ctx, s.provider, dir, args...)
	s.deliverPrompt(cmd, req.Prompt, promptFile)
	return s.collect(ctx, cmd, req.OnChunk)
}

// SupportsSchema implements SchemaCapable for a provider whose CLI can hold
// its answer to a JSON Schema (see Provider.SchemaFlag).
func (s *Session) SupportsSchema() bool { return s.provider.SchemaFlag != "" }

// stageArgs builds the provider's arguments for one call: its fixed flags,
// the model, and, staged inside the sandbox directory dir, the prompt file
// and the schema where the provider takes them. It returns the prompt file's
// path, or "" when the prompt goes another way.
func (s *Session) stageArgs(dir string, req Request) (args []string, promptFile string, err error) {
	args = append([]string{}, s.provider.Args...)
	if s.provider.Name == "claude" && strings.TrimSpace(os.Getenv("ANTHROPIC_API_KEY")) != "" {
		args = append(args, "--bare")
	}
	if s.provider.ModelFlag != "" && s.model != "" && s.model != "default" {
		args = append(args, s.provider.ModelFlag, s.model)
	}
	schema, err := s.schemaArgs(dir, req.Schema)
	if err != nil {
		return nil, "", err
	}
	args = append(args, schema...)
	// Deliver the prompt without putting it in argv wherever the CLI allows:
	// a positional prompt puts the verbatim source text into the process
	// listing for every other user on the machine to read.
	if s.provider.PromptViaStdin || s.provider.PromptFileFlag == "" {
		return args, "", nil
	}
	promptFile = filepath.Join(dir, "prompt.txt")
	if err := os.WriteFile(promptFile, []byte(req.Prompt), 0o600); err != nil {
		return nil, "", fmt.Errorf("%s: could not stage the prompt: %w", s.provider.Name, err)
	}
	return append(args, s.provider.PromptFileFlag, promptFile), promptFile, nil
}

// schemaArgs is the flag and value that hold the answer to schema, or nothing
// when there is no schema or the provider cannot take one. A file schema is
// written into the call's own sandbox directory, which is removed with it.
func (s *Session) schemaArgs(dir string, schema map[string]any) ([]string, error) {
	if schema == nil || s.provider.SchemaFlag == "" {
		return nil, nil
	}
	data, err := json.Marshal(schema)
	if err != nil {
		return nil, fmt.Errorf("%s: could not encode the schema: %w", s.provider.Name, err)
	}
	if !s.provider.SchemaFile {
		return []string{s.provider.SchemaFlag, string(data)}, nil
	}
	path := filepath.Join(dir, "schema.json")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return nil, fmt.Errorf("%s: could not stage the schema: %w", s.provider.Name, err)
	}
	return []string{s.provider.SchemaFlag, path}, nil
}

// deliverPrompt hands the prompt to cmd the way the provider reads it: as a
// stream-json event, on stdin, from the staged file, or, last, as argv.
func (s *Session) deliverPrompt(cmd *exec.Cmd, prompt, promptFile string) {
	switch {
	case s.provider.StreamJSONInput:
		cmd.Stdin = strings.NewReader(agyUserEvent(prompt))
	case s.provider.PromptViaStdin:
		cmd.Stdin = strings.NewReader(prompt)
		if s.provider.StdinPlaceholder != "" {
			cmd.Args = append(cmd.Args, s.provider.StdinPlaceholder)
		}
	case promptFile == "":
		cmd.Args = append(cmd.Args, prompt)
	}
}

// collect starts cmd and gathers its answer. proc.Bound has already capped
// the reads as well as the process: WaitDelay after ctx is done, the output is
// closed under the parser, so even a stray process that left the process
// group cannot keep the call waiting on output it holds open.
func (s *Session) collect(ctx context.Context, cmd *exec.Cmd, onChunk func(string)) (Result, error) {
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return Result{}, err
	}
	stderr := &limitedBuffer{limit: 8 * 1024}
	cmd.Stderr = stderr
	if err := cmd.Start(); err != nil {
		return Result{}, err
	}

	res, streamErr := s.parse(&cappedReader{r: stdout, left: providerOutputLimit}, onChunk)
	stopEarly(cmd, streamErr)
	// A parser that gave up partway leaves the CLI blocked on a full pipe,
	// where it would sit until the call timeout. Drain it so the CLI can exit.
	_, _ = io.Copy(io.Discard, stdout)
	waitErr := cmd.Wait()
	// The CLI exited cleanly and its output is complete; a background process
	// it left behind still holding stderr does not make the answer wrong.
	if errors.Is(waitErr, exec.ErrWaitDelay) && ctx.Err() == nil {
		waitErr = nil
	}
	// A cancelled or timed-out call is reported as exactly that, wrapped, so
	// callers can tell it from a sick provider with errors.Is. The stderr
	// text and exit status of a process that was killed say nothing useful.
	if ctx.Err() != nil {
		return Result{}, fmt.Errorf("%s: %w", s.provider.Name, ctx.Err())
	}
	// A refusal is reported in the stream, not on stderr: the CLI writes a
	// result whose stop_reason is "refusal", then exits non-zero with nothing
	// else to say. Read the stream's verdict before the exit status, or the
	// caller sees a bare "exit status 1" and mistakes a declined prompt for a
	// dead provider. A tool turn was killed, so its exit status says nothing.
	if isStreamVerdict(streamErr) {
		return Result{}, fmt.Errorf("%s: %w", s.provider.Name, streamErr)
	}
	if waitErr != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = waitErr.Error()
		}
		return Result{}, fmt.Errorf("%s: %s", s.provider.Name, firstLine(msg))
	}
	if streamErr != nil {
		return Result{}, fmt.Errorf("%s: %s", s.provider.Name, firstLine(streamErr.Error()))
	}
	return res, nil
}

// stopEarly kills a CLI rather than draining it when nothing more it says is
// wanted: a turn that started a tool may still be running it, and a CLI past
// the output cap could keep writing until the call times out.
func stopEarly(cmd *exec.Cmd, streamErr error) {
	if errors.Is(streamErr, ErrToolUse) || errors.Is(streamErr, ErrOutputTooLarge) {
		_ = proc.Kill(cmd)
	}
}

// isStreamVerdict reports whether the stream itself said why the call
// failed, which then outranks the CLI's exit status.
func isStreamVerdict(err error) bool {
	var failure *sessionFailureError
	return errors.Is(err, ErrRefused) || errors.Is(err, ErrToolUse) || errors.Is(err, ErrOutputTooLarge) || errors.As(err, &failure)
}

// parse reads the CLI's answer in whichever output format it speaks.
func (s *Session) parse(r io.Reader, onChunk func(string)) (res Result, err error) {
	switch {
	case s.provider.StreamJSONInput:
		res.Text, res.Usage, err = parseAgyStreamJSON(r, onChunk)
	case s.provider.StreamJSON:
		res.Text, res.Truncated, res.Usage, err = parseStreamJSON(r, onChunk)
	case s.provider.CodexEvents:
		res.Text, res.Usage, err = parseCodexStream(r, onChunk)
	default:
		res.Text, err = streamAll(r, onChunk)
	}
	res.Text = strings.TrimSpace(res.Text)
	return res, err
}

// parseStreamJSON reads the Claude Code stream-json event stream, forwarding
// each text delta to onChunk as it arrives (for a live preview) and returning
// the complete assistant text. The authoritative final `result` is preferred
// over the accumulated deltas; an error result is surfaced as an error.
//
// It also reports whether the model stopped on a length limit, read from the
// message_delta event's stop_reason. Without that the pipeline's continuation
// machinery could never fire for a session provider, and a length-limited stop
// would surface much later as a "article appears truncated" rule violation
// costing a full rewrite.
//
// A stop reason of "refusal", on the message_delta event or on the final
// result, is returned as ErrRefused. The model produced no answer because it
// declined the prompt; that is not a provider error and is never reported as
// one.
func parseStreamJSON(r io.Reader, onChunk func(string)) (text string, truncated bool, usage Usage, err error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(nil, 8*1024*1024)
	st := streamState{onChunk: onChunk}
	for scanner.Scan() {
		var ev streamEvent
		if err := json.Unmarshal(scanner.Bytes(), &ev); err != nil {
			continue // ignore non-JSON or partial lines
		}
		st.apply(ev)
	}
	return st.finish(scanner.Err())
}

// streamEvent is the part of one stream-json line parseStreamJSON reads.
type streamEvent struct {
	Type  string `json:"type"`
	Event struct {
		Type  string `json:"type"`
		Delta struct {
			Type       string `json:"type"`
			Text       string `json:"text"`
			StopReason string `json:"stop_reason"`
		} `json:"delta"`
	} `json:"event"`
	Subtype        string         `json:"subtype"`
	IsError        bool           `json:"is_error"`
	Error          string         `json:"error"`
	APIErrorStatus int            `json:"api_error_status"`
	Result         string         `json:"result"`
	StopReason     string         `json:"stop_reason"`
	TotalCost      float64        `json:"total_cost_usd"`
	Usage          anthropicUsage `json:"usage"`
}

// streamState is what parseStreamJSON has gathered so far.
type streamState struct {
	onChunk                      func(string)
	acc                          strings.Builder
	result                       string
	haveResult, isError, refused bool
	truncated                    bool
	usage                        Usage
	failureCode                  string
	failureStatus                int
}

func (st *streamState) apply(ev streamEvent) {
	switch ev.Type {
	case "stream_event":
		st.streamEvent(ev)
	case "result":
		st.resultEvent(ev)
	case "assistant":
		st.assistantFailure(ev.Error)
	}
}

// streamEvent takes a text delta, or the message's stop reason.
func (st *streamState) streamEvent(ev streamEvent) {
	d := ev.Event.Delta
	switch ev.Event.Type {
	case "content_block_delta":
		if d.Type != "text_delta" || d.Text == "" {
			return
		}
		st.acc.WriteString(d.Text)
		if st.onChunk != nil {
			st.onChunk(d.Text)
		}
	case "message_delta":
		st.truncated = st.truncated || isLengthStop(d.StopReason)
		st.refused = st.refused || isRefusal(d.StopReason)
	}
}

// resultEvent takes the final result, which also carries the usage.
func (st *streamState) resultEvent(ev streamEvent) {
	st.result, st.haveResult, st.isError = ev.Result, true, ev.IsError
	st.failureStatus = ev.APIErrorStatus
	if u := ev.Usage.usage(ev.TotalCost); u.Reported {
		st.usage = u
	}
	st.refused = st.refused || isRefusal(ev.StopReason)
	if st.isError && st.result == "" {
		st.result = ev.Subtype
	}
}

// finish is the answer the stream gave: the final result is preferred over
// the deltas, and a refusal or an error result is returned as an error.
func (st *streamState) finish(scanErr error) (string, bool, Usage, error) {
	switch {
	case scanErr != nil:
		return st.acc.String(), st.truncated, st.usage, scanErr
	case st.refused:
		return "", st.truncated, st.usage, ErrRefused
	case st.isError && st.result == "":
		return "", st.truncated, st.usage, sessionFailure(st.failureCode, st.failureStatus, "provider reported an error")
	case st.isError:
		return "", st.truncated, st.usage, sessionFailure(st.failureCode, st.failureStatus, st.result)
	case st.haveResult && strings.TrimSpace(st.result) != "":
		return st.result, st.truncated, st.usage, nil
	}
	return st.acc.String(), st.truncated, st.usage, nil
}

// isLengthStop reports whether a stop reason means the model ran out of room
// rather than finishing. Providers spell it differently; match all the forms
// in use so a new one degrades to "not truncated" rather than misreporting.
func isLengthStop(reason string) bool {
	switch strings.ToLower(strings.TrimSpace(reason)) {
	case "max_tokens", "max_output_tokens", "length":
		return true
	}
	return false
}

// isRefusal reports whether a stop reason means the model declined the prompt.
func isRefusal(reason string) bool {
	return strings.EqualFold(strings.TrimSpace(reason), "refusal")
}

// streamAll reads r to completion, forwarding each chunk to onChunk if set,
// and returns the accumulated text. A read error other than EOF is returned
// rather than swallowed: silently treating a broken pipe as a complete
// response is how a half-written article reaches the validator looking whole.
func streamAll(r io.Reader, onChunk func(string)) (string, error) {
	var out strings.Builder
	buf := make([]byte, 4096)
	reader := bufio.NewReader(r)
	for {
		n, readErr := reader.Read(buf)
		if n > 0 {
			chunk := string(buf[:n])
			out.WriteString(chunk)
			if onChunk != nil {
				onChunk(chunk)
			}
		}
		if readErr != nil {
			if errors.Is(readErr, io.EOF) {
				return out.String(), nil
			}
			return out.String(), readErr
		}
	}
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return strings.TrimSpace(s[:i])
	}
	return s
}
