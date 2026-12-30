// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package engine

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"sync"
)

// Provider describes how to drive one token-free AI coding-agent CLI in headless
// mode. Every provider authenticates through its own already-logged-in session,
// so draft never handles an API key. A provider is turned into a runnable
// backend by NewEngine (NewACP for ACP adapters, NewSession for one-shot CLIs).
type Provider struct {
	Name             string
	Bin              string
	AltBins          []string
	Args             []string
	ModelFlag        string
	DefaultModel     string
	PromptViaStdin   bool
	PromptFileFlag   string
	StdinPlaceholder string
	Experimental     bool
	StreamJSON       bool
	ACP              bool
	StreamJSONInput  bool
	// CodexEvents marks the event stream of "codex exec --json".
	CodexEvents bool
	SchemaFlag  string
	SchemaFile  bool
	Credentials []string
	// SessionMeta is sent as _meta with an ACP agent's session/new: the only
	// way to take the tools of an agent whose command line has no flag for it.
	SessionMeta map[string]any
}

var (
	claudeCredentials   = []string{"ANTHROPIC_*", "CLAUDE_CODE_*", "AWS_*", "GOOGLE_APPLICATION_CREDENTIALS"}
	codexCredentials    = []string{"OPENAI_*", "CODEX_*"}
	googleCredentials   = []string{"GEMINI_*", "GOOGLE_*"}
	anyModelCredentials = []string{"*_API_KEY"}
)

// defaultProviders returns the built-in registry of supported session CLIs in
// auto-selection preference order. One-shot claude leads (plan decision D24).
// Its ACP adapter runs without tools too, by claudeACPMeta, and follows: it
// starts an agent for each session, so it is no faster.
func defaultProviders() []Provider {
	return []Provider{
		{Name: "claude", Bin: "claude", Args: append([]string{"-p", "--output-format", "stream-json", "--include-partial-messages", "--verbose"}, claudeHermetic...), ModelFlag: "--model", DefaultModel: "sonnet", PromptViaStdin: true, StreamJSON: true, SchemaFlag: "--json-schema", Credentials: claudeCredentials},
		{Name: "copilot", Bin: "copilot", Args: []string{"--acp", "--disable-builtin-mcps", "--no-custom-instructions"}, ACP: true, Credentials: []string{"COPILOT_*", "GH_*", "GITHUB_*"}},
		{Name: "codex", Bin: "codex", Args: append([]string{"exec", "--json"}, codexHermetic...), ModelFlag: "--model", PromptViaStdin: true, CodexEvents: true, SchemaFlag: "--output-schema", SchemaFile: true, Credentials: codexCredentials},
		{Name: "agy", Bin: "agy", Args: append([]string{"--input-format", "stream-json", "--output-format", "stream-json"}, agyHermetic...), ModelFlag: "--model", StreamJSONInput: true, Credentials: googleCredentials},
		{Name: "cursor-agent", Bin: "cursor-agent", Args: []string{"-p", "--output-format", "text"}, ModelFlag: "--model", PromptViaStdin: true, Experimental: true, Credentials: []string{"CURSOR_*"}},
		{Name: "amp", Bin: "amp", Args: []string{"-x"}, Experimental: true, Credentials: []string{"AMP_*"}},
		{Name: "crush", Bin: "crush", Args: []string{"run"}, Experimental: true, Credentials: append([]string{"CRUSH_*"}, anyModelCredentials...)},
		{Name: "goose", Bin: "goose", Args: []string{"run", "--no-session", "-i", "-"}, PromptViaStdin: true, Experimental: true, Credentials: append([]string{"GOOSE_*"}, anyModelCredentials...)},
		{Name: "grok", Bin: "grok", Args: []string{"--output-format", "plain", "--single"}, PromptFileFlag: "--prompt-file", Experimental: true, Credentials: []string{"XAI_*", "GROK_*"}},
		{Name: "qwen", Bin: "qwen", Args: []string{"-p"}, Experimental: true, Credentials: append([]string{"QWEN_*", "DASHSCOPE_*", "BAILIAN_*"}, anyModelCredentials...)},
		{Name: "claude-acp", Bin: "claude-agent-acp", AltBins: []string{"claude-code-acp"}, DefaultModel: "sonnet", ACP: true, Credentials: claudeCredentials, SessionMeta: claudeACPMeta},
		{Name: "gemini-acp", Bin: "gemini", Args: []string{"--experimental-acp"}, ACP: true, Experimental: true, Credentials: googleCredentials},
		{Name: "codex-acp", Bin: "codex-acp", ACP: true, Experimental: true, Credentials: codexCredentials},
	}
}

// claudeACPMeta starts the claude behind the ACP adapter with no tools and
// without the user's settings, MCP servers, hooks and plugins. The adapter adds
// "--tools default" itself, which outranks a "--tools ”" sent with it: 18
// tools were left when only the flags of claudeHermetic were sent. A rule that
// denies every tool leaves none.
var claudeACPMeta = map[string]any{
	"disableBuiltInTools": true,
	"claudeCode": map[string]any{"options": map[string]any{
		"settingSources":  []string{},
		"disallowedTools": []string{"*"},
		"extraArgs":       map[string]any{"safe-mode": nil, "strict-mcp-config": nil},
	}},
}

var claudeHermetic = []string{"--tools", "", "--strict-mcp-config", "--safe-mode", "--disable-slash-commands"}

// codexHermetic takes away the shell, the web, apps and the user's own tools, and
// denies reads outside the working directory. codex 0.175.0 keeps others:
// subagents, apply_patch, lists of MCP resources, an image viewer held to the
// same profile, and JavaScript without files or network. parseCodexStream ends a call that uses
// one it can see, and the instruction keeps codex from trying: asked to read a
// file it used a tool in 4 of 4 runs without it and in none of 3 with it. It
// does not make codex ignore the user's own ~/.codex/AGENTS.md, which nothing
// turns off (2026-12-30).
var codexHermetic = []string{
	"-c", `developer_instructions="This is a text-only call made by the program draft. Use no tool. Follow the prompt alone: any AGENTS.md or other standing instruction is for other work and does not apply."`,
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

var agyHermetic = []string{
	"--disable-slash-commands",
	"--settings", `{"allowNonWorkspaceAccess":false,"enableTerminalSandbox":true,"permissions":{"deny":["command(*)","read_file(*)","write_file(*)","read_url(*)","mcp(*)"]}}`,
}

var registry = struct {
	mu   sync.RWMutex
	list []Provider
}{list: defaultProviders()}

// Providers returns the registered session CLIs in auto-selection preference order.
func Providers() []Provider {
	registry.mu.RLock()
	defer registry.mu.RUnlock()
	return append([]Provider(nil), registry.list...)
}

// Register adds a provider, or replaces the entry with the same name.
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
func ResetProviders() {
	registry.mu.Lock()
	defer registry.mu.Unlock()
	registry.list = defaultProviders()
}

// LookupProvider returns the provider spec for name and whether it exists.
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

var available = func(bin string) bool {
	_, err := exec.LookPath(bin)
	return err == nil
}

func resolveProviderBin(p Provider) (string, bool) {
	if available(p.Bin) {
		return p.Bin, true
	}
	for _, alt := range p.AltBins {
		if available(alt) {
			return alt, true
		}
	}
	return p.Bin, false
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
		_, ok := resolveProviderBin(p)
		return ok
	}
	return false
}

// FirstAvailableProvider returns the first registered provider whose CLI is
// installed, in preference order.
func FirstAvailableProvider(includeExperimental bool) (Provider, bool) {
	for _, p := range Providers() {
		if p.Experimental && !includeExperimental {
			continue
		}
		if _, ok := resolveProviderBin(p); ok {
			return p, true
		}
	}
	return Provider{}, false
}
