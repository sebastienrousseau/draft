// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package engine

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/sebastienrousseau/draft/internal/proc"
)

// Provider describes how to drive one token-free AI coding-agent CLI in headless
// mode. Every provider authenticates through its own already-logged-in session,
// so draft never handles an API key. A provider is turned into a runnable
// backend by NewSession.
type Provider struct {
	// Name is the stable identifier used on the command line and in the UI.
	Name string
	// Bin is the executable looked up on PATH.
	Bin string
	// Args are fixed arguments placed before the model flag and prompt.
	Args []string
	// ModelFlag, when non-empty, is the flag used to pass a model (e.g.
	// "--model"). Providers without it always use their session's default model.
	ModelFlag string
	// DefaultModel is applied when the user does not override the model and the
	// provider supports ModelFlag.
	DefaultModel string
	// PromptViaStdin sends the prompt on stdin instead of as a positional
	// argument. When false, StdinPlaceholder (if set) is still appended.
	PromptViaStdin bool
	// PromptFileFlag, when non-empty, writes the prompt to a private file
	// inside the call's sandbox directory and passes its path with this flag
	// (e.g. "--prompt-file"). It is the second-best delivery after stdin, and
	// far better than argv: a positional prompt carries the verbatim source
	// text into the process listing, where any local user can read it.
	PromptFileFlag string
	// StdinPlaceholder is appended as a positional argument when the prompt is
	// delivered on stdin and the CLI needs a marker (e.g. "-").
	StdinPlaceholder string
	// Experimental marks a provider whose headless invocation is derived from
	// its --help but whose article output has not been verified end to end. Such
	// providers are skipped by auto-selection unless the user opts in with
	// --experimental; they can always be forced with --engine <name>.
	Experimental bool
	// StreamJSON parses the Claude Code stream-json event format instead of raw
	// text, forwarding token deltas as they arrive for a smooth live preview.
	StreamJSON bool
	// ACP drives the agent over the Agent Client Protocol instead of a
	// one-shot headless invocation: one long-lived process, a fresh session
	// per call, and a typed stop reason instead of an exit status. Bin and
	// Args start the agent; the prompt fields are ignored.
	ACP bool
	// StreamJSONInput delivers the prompt as a single NDJSON user event on
	// stdin (the "agy" turn protocol) and parses the NDJSON result event back.
	// Like PromptViaStdin it keeps the prompt out of argv, but the provider's
	// stream drives the turn rather than reading a raw prompt.
	StreamJSONInput bool
	// SchemaFlag, when non-empty, is the flag that holds the answer to a
	// JSON Schema, which makes the provider SchemaCapable. With SchemaFile
	// the flag takes the path of a file in the call's sandbox directory
	// (Codex --output-schema); without it, the schema itself (Claude
	// --json-schema).
	SchemaFlag string
	SchemaFile bool
	// Credentials are the environment variables the provider may sign in
	// with, in the pattern syntax of credentialPatterns. Every other token in
	// the user's environment is withheld from it.
	Credentials []string
}

// defaultProviders is the built-in registry of supported session CLIs, in
// auto-selection preference order. The first non-experimental one found on PATH becomes the
// default online backend. Invocations were derived from each CLI's own --help.
//
// claude, copilot, codex and agy are verified end to end (they return clean
// Markdown through this abstraction) and run without tools. The rest are
// Experimental: either their output has not been verified for a full article,
// or, for cursor-agent and grok, they run with whatever tools their own
// configuration allows, because no restriction has been checked against them.
// Auto-selection skips them unless --experimental is set.
//
// The prompt is kept out of argv wherever the CLI allows it, because a
// positional prompt is visible in a process listing — along with the verbatim
// source text it quotes — to any other user on the machine.
//
// Confirmed reading stdin: claude, codex ("Reading prompt from stdin..."),
// cursor-agent (answered a stdin prompt), and goose, whose `run -i <FILE>`
// documents "Use - for stdin" (an earlier note here recorded goose as
// argv-only, which its own --help contradicts).
//
// Confirmed to accept a prompt file: grok, via `--prompt-file <PATH>`
// ("Single-turn prompt from a file").
//
// Confirmed NOT to read stdin: copilot (ignored a stdin prompt entirely).
// agy offers only --input-format stream-json, an NDJSON turn protocol rather
// than a plain prompt, so it keeps argv until that is implemented.
// Unverifiable when checked: amp (out of credits), qwen (no auth configured),
// crush (no provider configured) — their documentation suggests stdin support,
// but guessing here would break a working provider, so they keep argument
// delivery until someone can run them.
// Each provider keeps the credentials it signs in with. claude also keeps
// the cloud credentials behind its Bedrock and Vertex modes; the multi-model
// CLIs keep every model API key, since any one may be the one configured.
var (
	claudeCredentials   = []string{"ANTHROPIC_*", "CLAUDE_CODE_*", "AWS_*", "GOOGLE_APPLICATION_CREDENTIALS"}
	codexCredentials    = []string{"OPENAI_*", "CODEX_*"}
	googleCredentials   = []string{"GEMINI_*", "GOOGLE_*"}
	anyModelCredentials = []string{"*_API_KEY"}
)

func defaultProviders() []Provider {
	return []Provider{
		{Name: "claude", Bin: "claude", Args: append([]string{"-p", "--output-format", "stream-json", "--include-partial-messages", "--verbose"}, claudeHermetic...), ModelFlag: "--model", DefaultModel: "sonnet", PromptViaStdin: true, StreamJSON: true, SchemaFlag: "--json-schema", Credentials: claudeCredentials},
		// copilot is driven over the Agent Client Protocol, not `copilot -p`:
		// the -p path takes the prompt as a positional argument, which puts the
		// verbatim source text into the process listing. ACP delivers it in a
		// JSON-RPC frame on stdin, and reports a typed stop reason.
		{Name: "copilot", Bin: "copilot", Args: []string{"--acp", "--disable-builtin-mcps", "--no-custom-instructions"}, ACP: true, Credentials: []string{"COPILOT_*", "GH_*", "GITHUB_*"}},
		{Name: "codex", Bin: "codex", Args: append([]string{"exec"}, codexHermetic...), ModelFlag: "--model", PromptViaStdin: true, SchemaFlag: "--output-schema", SchemaFile: true, Credentials: codexCredentials},
		// agy is driven over its stream-json turn protocol, not `agy -p`: the -p
		// path takes the prompt as a positional argument, exposing the source
		// text in the process listing. The prompt goes on stdin as one NDJSON
		// user event, and the NDJSON result event is parsed back.
		{Name: "agy", Bin: "agy", Args: append([]string{"--input-format", "stream-json", "--output-format", "stream-json"}, agyHermetic...), ModelFlag: "--model", StreamJSONInput: true, Credentials: googleCredentials},
		// cursor-agent and grok produce clean articles but keep their own tools:
		// no restriction has been checked against either with the canary, so
		// auto mode must not choose them for the user (S-H1).
		{Name: "cursor-agent", Bin: "cursor-agent", Args: []string{"-p", "--output-format", "text"}, ModelFlag: "--model", PromptViaStdin: true, Experimental: true, Credentials: []string{"CURSOR_*"}},
		{Name: "amp", Bin: "amp", Args: []string{"-x"}, Experimental: true, Credentials: []string{"AMP_*"}},
		{Name: "crush", Bin: "crush", Args: []string{"run"}, Experimental: true, Credentials: append([]string{"CRUSH_*"}, anyModelCredentials...)},
		{Name: "goose", Bin: "goose", Args: []string{"run", "--no-session", "-i", "-"}, PromptViaStdin: true, Experimental: true, Credentials: append([]string{"GOOSE_*"}, anyModelCredentials...)},
		{Name: "grok", Bin: "grok", Args: []string{"--output-format", "plain", "--single"}, PromptFileFlag: "--prompt-file", Experimental: true, Credentials: []string{"XAI_*", "GROK_*"}},
		{Name: "qwen", Bin: "qwen", Args: []string{"-p"}, Experimental: true, Credentials: append([]string{"QWEN_*", "DASHSCOPE_*", "BAILIAN_*"}, anyModelCredentials...)},
		// Agent Client Protocol transports. claude-acp is verified end to end
		// against @zed-industries/claude-code-acp 0.16; the others speak the
		// same protocol per their documentation but their output has not
		// been checked for a full article.
		{Name: "claude-acp", Bin: "claude-code-acp", DefaultModel: "sonnet", ACP: true, Credentials: claudeCredentials},
		{Name: "gemini-acp", Bin: "gemini", Args: []string{"--experimental-acp"}, ACP: true, Experimental: true, Credentials: googleCredentials},
		{Name: "codex-acp", Bin: "codex-acp", ACP: true, Experimental: true, Credentials: codexCredentials},
	}
}

// Not passing a tool-granting flag is not the same as granting no tools. An
// agent CLI started with no flags loads the user's own configuration, and with
// it built-in tools, hooks, plugins and MCP servers: run with draft's old
// flags, claude read a file outside its sandbox directory on request and
// printed it, so a crafted PDF could have it paraphrase ~/.ssh into a claim.
// Where a CLI can be told to take no tools, it is; each list below was checked
// by asking the CLI to read a canary file outside its working directory.

// claudeHermetic leaves claude no tools and none of the user's
// customisations. --bare would be stricter but reads only ANTHROPIC_API_KEY,
// breaking the logged-in session draft relies on; --safe-mode disables hooks,
// plugins, MCP servers and CLAUDE.md while keeping that session. The empty
// --tools value is a deliberate argument, not a missing one.
var claudeHermetic = []string{"--tools", "", "--strict-mcp-config", "--safe-mode", "--disable-slash-commands"}

// codexHermetic removes codex's shell and every other built-in tool, ignores
// the user's config.toml, rules and project instructions, and adds a
// permissions profile that denies reads outside the working directory in case
// a tool survives a future release. "read-only" alone is not enough: it stops
// writes, not reads, and codex under it read the canary file. Project docs are
// off because loading them walks up from the working directory, which the
// profile denies, and codex would refuse to start.
var codexHermetic = []string{
	"--ignore-user-config", "--ignore-rules", "--ephemeral", "--skip-git-repo-check",
	"-c", `approval_policy="never"`,
	"-c", "project_doc_max_bytes=0",
	"-c", `web_search="disabled"`,
	"--disable", "shell_tool", "--disable", "unified_exec", "--disable", "apps",
	"--disable", "browser_use", "--disable", "browser_use_external",
	"--disable", "computer_use", "--disable", "hooks",
	"--disable", "image_generation", "--disable", "plugins",
	"-c", `default_permissions="draft"`,
	"-c", `permissions.draft.extends=":read-only"`,
	"-c", `permissions.draft.filesystem={":root"="deny", ":minimal"="read", ":tmpdir"="deny", ":slash_tmp"="deny", ":workspace_roots"={"."="read"}}`,
}

// agyHermetic overrides, for this session only, the user's settings that
// widen agy's reach: run with draft's old flags and the user's
// allowNonWorkspaceAccess, agy read the canary file and printed it. --settings
// rejects a key it does not know, so a rename fails loudly rather than
// silently dropping a restriction. No setting removes agy's web, browser and
// subagent tools; parseAgyStreamJSON fails any turn that starts one.
var agyHermetic = []string{
	"--disable-slash-commands",
	"--settings", `{"allowNonWorkspaceAccess":false,"enableTerminalSandbox":true,"permissions":{"deny":["command(*)","read_file(*)","write_file(*)","read_url(*)","mcp(*)"]}}`,
}

// registry holds the provider table behind a lock.
//
// It used to be an exported slice, and LookupProvider's comment documented
// that callers may append to it. For a package meant to be embedded that is a
// data race the detector can only catch by luck: a consumer registering a
// provider while a run is in flight races every Chain, LookupProvider and
// FirstAvailableProvider call at once. For a library the public surface is the
// product, so the table is reached only through these accessors.
var registry = struct {
	mu   sync.RWMutex
	list []Provider
}{list: defaultProviders()}

// Providers returns the registered session CLIs in auto-selection preference
// order. The result is a copy: mutating it does not change the registry, and
// Register is the supported way to extend it.
func Providers() []Provider {
	registry.mu.RLock()
	defer registry.mu.RUnlock()
	return append([]Provider(nil), registry.list...)
}

// Register adds a provider, or replaces the entry with the same name. A
// provider needs at least a name and a binary to be runnable; anything less
// would fail later, at the point of a generation call, with a far worse
// message.
func Register(p Provider) error {
	if strings.TrimSpace(p.Name) == "" {
		return errors.New("provider needs a name")
	}
	if strings.TrimSpace(p.Bin) == "" {
		return fmt.Errorf("provider %q needs a binary to look up on PATH", p.Name)
	}
	registry.mu.Lock()
	defer registry.mu.Unlock()
	for i := range registry.list {
		if registry.list[i].Name == p.Name {
			registry.list[i] = p
			return nil
		}
	}
	registry.list = append(registry.list, p)
	return nil
}

// ResetProviders restores the built-in table, discarding anything registered.
// It exists so a test that registers a provider can undo it.
func ResetProviders() {
	registry.mu.Lock()
	defer registry.mu.Unlock()
	registry.list = defaultProviders()
}

// LookupProvider returns the provider spec for name and whether it exists.
//
// It scans rather than consulting an index built at init: the registry is
// extensible, and an index would silently disagree with it the moment a caller
// registered a provider. Ten entries make the scan free.
func LookupProvider(name string) (Provider, bool) {
	registry.mu.RLock()
	defer registry.mu.RUnlock()
	for _, p := range registry.list {
		if p.Name == name {
			return p, true
		}
	}
	return Provider{}, false
}

// ProviderNames returns every registered provider name in preference order.
func ProviderNames() []string {
	registry.mu.RLock()
	defer registry.mu.RUnlock()
	names := make([]string, len(registry.list))
	for i, p := range registry.list {
		names[i] = p.Name
	}
	return names
}

// available reports whether the provider's CLI is installed on PATH. It is a
// variable so tests can simulate installed or missing binaries.
var available = func(bin string) bool {
	_, err := exec.LookPath(bin)
	return err == nil
}

// IsAvailable reports whether the provider binary for name (or ollama) is installed on PATH.
func IsAvailable(name string) bool {
	if name == "auto" {
		return true
	}
	if name == "ollama" {
		return available("ollama")
	}
	if p, ok := LookupProvider(name); ok {
		return available(p.Bin)
	}
	return false
}

// FirstAvailableProvider returns the first registered provider whose CLI is
// installed, in preference order. Experimental providers are considered only
// when includeExperimental is true.
func FirstAvailableProvider(includeExperimental bool) (Provider, bool) {
	for _, p := range Providers() {
		if p.Experimental && !includeExperimental {
			continue
		}
		if available(p.Bin) {
			return p, true
		}
	}
	return Provider{}, false
}

var dialTimeout = net.DialTimeout

// startCommand builds the background server command; a variable so the
// reaping path can be exercised without a real Ollama install.
var startCommand = exec.Command

// ollamaStartWait is how long EnsureOllamaRunning waits for a server it
// started to answer; a variable so tests need not wait the full time.
var ollamaStartWait = 3 * time.Second

// IsOnline probes public DNS endpoints with a short timeout to check for network connectivity.
var IsOnline = func() bool {
	conn, err := dialTimeout("tcp", "1.1.1.1:53", 300*time.Millisecond)
	if err == nil {
		_ = conn.Close()
		return true
	}
	conn2, err2 := dialTimeout("tcp", "8.8.8.8:53", 300*time.Millisecond)
	if err2 == nil {
		_ = conn2.Close()
		return true
	}
	return false
}

// probeClient builds the bounded clients used for health and model queries.
// A factory lets tests verify deadlines without waiting for a network timeout.
var probeClient = func(timeout time.Duration) *http.Client {
	return &http.Client{Timeout: timeout}
}

// IsOllamaRunning reports whether a local Ollama server is responding at host.
func IsOllamaRunning(host string) bool {
	if host == "" {
		host = "http://127.0.0.1:11434"
	}
	url := strings.TrimRight(host, "/") + "/api/tags"
	client := probeClient(500 * time.Millisecond)
	resp, err := client.Get(url)
	if err != nil {
		return false
	}
	_ = resp.Body.Close()
	return resp.StatusCode >= 200 && resp.StatusCode < 500
}

// ollamaTag is one pulled model as /api/tags lists it; Size is its
// weights on disk, in bytes.
type ollamaTag struct {
	Name string `json:"name"`
	Size int64  `json:"size"`
}

// ollamaTags reads the models a local Ollama server at host has pulled.
func ollamaTags(host string) ([]ollamaTag, error) {
	client := probeClient(2 * time.Second)
	resp, err := client.Get(strings.TrimRight(host, "/") + "/api/tags")
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ollama http %s", resp.Status)
	}
	var tags struct {
		Models []ollamaTag `json:"models"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxErrorBodyBytes)).Decode(&tags); err != nil {
		return nil, fmt.Errorf("reading ollama's model list: %w", err)
	}
	return tags.Models, nil
}

// OllamaModels lists the models a local Ollama server at host has pulled,
// by the names Ollama gives them ("gemma3:4b", "qwen3:latest").
func OllamaModels(host string) ([]string, error) {
	tags, err := ollamaTags(host)
	names := make([]string, 0, len(tags))
	for _, m := range tags {
		names = append(names, m.Name)
	}
	return names, err
}

// OllamaModelSizes maps each pulled model to its size on disk, the least
// memory it takes once loaded.
func OllamaModelSizes(host string) (map[string]int64, error) {
	tags, err := ollamaTags(host)
	sizes := make(map[string]int64, len(tags))
	for _, m := range tags {
		sizes[m.Name] = m.Size
	}
	return sizes, err
}

// UnloadOllama asks the Ollama server at host to free model's memory now,
// rather than when its keep-alive ends.
func UnloadOllama(host, model string) error {
	body, _ := json.Marshal(map[string]any{"model": model, "keep_alive": 0}) // a string and a number cannot fail
	resp, err := probeClient(10*time.Second).Post(strings.TrimRight(host, "/")+"/api/generate", "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("ollama http %s", resp.Status)
	}
	return nil
}

// EnsureOllamaRunning checks if Ollama is running at host. If not, it attempts to launch
// `ollama serve` in the background and waits up to ollamaStartWait for it to become
// responsive. A server it starts that never answers is stopped again, so a wrong
// host cannot leave an orphaned server behind every run.
func EnsureOllamaRunning(host string) error {
	if IsOllamaRunning(host) {
		return nil
	}
	if err := checkAutostartHost(host); err != nil {
		return err
	}
	if !available("ollama") {
		return fmt.Errorf("ollama is not installed on PATH; please install Ollama from https://ollama.com")
	}
	cmd := startCommand("ollama", "serve")
	// The server is meant to outlive this run, so it must not share draft's
	// process group, where interrupting draft would stop it too. It is
	// deliberately not bound: nothing should kill a healthy server on cancel.
	proc.Detach(cmd)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to start 'ollama serve': %w", err)
	}
	// Reap the child when it exits. draft does not own a healthy server's
	// lifetime (it is left running for the next run), but a started process
	// that is never waited on becomes a zombie held by this process.
	exited := make(chan struct{})
	go func() { _ = cmd.Wait(); close(exited) }()
	if waitForOllama(host, ollamaStartWait) {
		return nil
	}
	stopUnanswered(cmd, exited)
	return fmt.Errorf("started 'ollama serve' but server at %s did not respond within %s", host, ollamaStartWait)
}

// checkAutostartHost refuses a host no started server could answer on. Port 0
// asks the OS for any free port, so `ollama serve` would bind somewhere the
// client never looks and run forever.
func checkAutostartHost(host string) error {
	u, err := url.Parse(host)
	if err == nil && u.Port() == "0" {
		return fmt.Errorf("ollama host %s uses port 0, so a started server could never be reached; set a real port", host)
	}
	return nil
}

var pollSleep = time.Sleep

// waitForOllama polls host until it answers or wait elapses.
func waitForOllama(host string, wait time.Duration) bool {
	deadline := time.Now().Add(wait)
	for time.Now().Before(deadline) {
		pollSleep(250 * time.Millisecond)
		if IsOllamaRunning(host) {
			return true
		}
	}
	return false
}

// stopUnanswered kills a server draft started that never answered, and waits
// briefly for the reaper so the caller returns with the process gone.
func stopUnanswered(cmd *exec.Cmd, exited <-chan struct{}) {
	_ = cmd.Process.Kill()
	select {
	case <-exited:
	case <-time.After(2 * time.Second):
	}
}
