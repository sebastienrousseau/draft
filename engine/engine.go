// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package engine abstracts text generation over interchangeable backends:
//
//   - Session providers (Claude, Codex, Gemini, Copilot, Cursor, Amp, Crush,
//     Goose, Grok, Qwen, ...), each driven through its own CLI in headless mode
//     using the user's already-authenticated session — no API token.
//   - Ollama, the local HTTP server, used offline or when no session CLI is
//     available.
//
// Callers depend only on the Engine interface, so the pipeline is identical
// regardless of which backend actually runs.
package engine

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/sebastienrousseau/draft/config"
)

// Kind identifies the pipeline stage a request belongs to, letting a backend
// pick an appropriate model (Ollama uses a small model to extract and a larger
// one to write; a session provider uses one model throughout).
type Kind int

// Generation stages a Request can belong to.
const (
	KindExtract Kind = iota // per-section claim extraction
	KindWrite               // full article generation
	KindEdit                // surgical review edits
)

// Request is a single generation call.
type Request struct {
	Kind        Kind
	Prompt      string
	Temperature float64
	// NumPredict caps the output tokens for this call (0 = the engine's default).
	// The pipeline sizes it to the article's word budget so a sparse claim ledger
	// cannot pad a local model toward its token ceiling. Session providers, which
	// manage their own generation, ignore it.
	NumPredict int
	// Schema, if non-nil, constrains the model's output to a JSON Schema
	// (passed as format to Ollama and compiled to a GBNF grammar via
	// internal/gbnf).
	Schema map[string]any
	// OnChunk, if set, receives streamed text as it arrives for live preview.
	OnChunk func(string)
	// Choices are the sentences whose numbers the prompt asks for, when it
	// asks for numbers. Rules chooses among them; a model reads them in Prompt.
	Choices []string
}

// ErrRefused reports that the model declined to answer a prompt. It is a
// verdict on the text, not on the backend: the provider is up, logged in and
// answering, and it will answer the next prompt. Callers must not treat it as
// an outage. The pipeline keeps the engine and, for claim extraction, records
// the section as having no claims.
var ErrRefused = errors.New("the model declined to answer this prompt")

// ErrRepeatAbort reports that a local server stopped generating because
// the model kept repeating itself (Ollama's "token repeat limit reached").
// Like a refusal it is a verdict on one prompt, not on the backend: the
// next prompt is answered as usual.
var ErrRepeatAbort = errors.New("the model looped on this prompt and was stopped")

// ErrToolUse reports that an agent ran a tool during a call. draft grants
// none, and declines every permission request, but an agent can still run a
// tool its own configuration auto-approves. Its answer is discarded rather
// than trusted: a tool that read the disk could have put anything in it.
var ErrToolUse = errors.New("the agent ran a tool, which draft does not allow; its answer was discarded")

// Usage is what a generation call cost, as far as the backend reports it. A
// local model reports tokens and no price; a session provider may report both
// or neither. Zero means "not reported", never "free" — the pipeline sums what
// it is given and says so, rather than implying a total it cannot stand behind.
type Usage struct {
	InputTokens  int
	OutputTokens int
	// CostUSD is the provider's own charge for the call in US dollars, when it
	// reports one. Local models leave it zero.
	CostUSD float64
	// Reported records whether the backend gave any usage at all, so a run
	// that summed only silent calls can say "not reported" instead of "0".
	Reported bool
}

// anthropicUsage is the usage object of Anthropic's Messages API, which
// Claude Code's result event repeats. input_tokens counts only the prompt
// after the last cache breakpoint; a prompt served from or written to the
// cache is counted in the other two fields. A Claude Code call reported 2
// input tokens of a 52,626-token prompt that way, so all three are summed.
type anthropicUsage struct {
	InputTokens         int `json:"input_tokens"`
	CacheCreationTokens int `json:"cache_creation_input_tokens"`
	CacheReadTokens     int `json:"cache_read_input_tokens"`
	OutputTokens        int `json:"output_tokens"`
}

// usage converts u, with any provider-reported cost, to a Usage. Anything
// non-zero counts as reported.
func (u anthropicUsage) usage(costUSD float64) Usage {
	in := u.InputTokens + u.CacheCreationTokens + u.CacheReadTokens
	return Usage{InputTokens: in, OutputTokens: u.OutputTokens, CostUSD: costUSD,
		Reported: in > 0 || u.OutputTokens > 0 || costUSD > 0}
}

// Add accumulates another call's usage into this one.
func (u *Usage) Add(other Usage) {
	u.InputTokens += other.InputTokens
	u.OutputTokens += other.OutputTokens
	u.CostUSD += other.CostUSD
	u.Reported = u.Reported || other.Reported
}

// Result is the outcome of a generation call.
type Result struct {
	Text string
	// Truncated is true when the backend stopped because it hit a length limit
	// rather than finishing, signalling the pipeline to continue generation.
	Truncated bool
	// Usage is what the call cost, when the backend reports it.
	Usage Usage
}

// Engine is a text-generation backend.
type Engine interface {
	// Name is a short human label shown in the UI (e.g. "claude" or "ollama").
	Name() string
	// Generate runs one request, honouring ctx for cancellation and timeout.
	Generate(ctx context.Context, req Request) (Result, error)
}

// SchemaCapable is implemented by an engine that holds its output to
// Request.Schema, rather than ignoring the field. The pipeline sends a schema,
// and the JSON form of a prompt, only to an engine that reports true.
type SchemaCapable interface {
	SupportsSchema() bool
}

// SupportsSchema reports whether e constrains its output to Request.Schema.
func SupportsSchema(e Engine) bool {
	s, ok := e.(SchemaCapable)
	return ok && s.SupportsSchema()
}

// Chain resolves the ordered list of engines to try for a run, honouring the
// configured mode. The pipeline uses the first that succeeds and sticks with it.
//
//   - "ollama": just the local backend.
//   - a provider name: that session provider, then Ollama.
//   - "auto" (default): every installed session provider in preference order,
//     then Ollama.
//
// It deliberately does not probe the network up front: a flaky connectivity
// check must never be what downgrades an online machine to the local model.
// Instead, if a session call fails (the provider is offline or not logged in),
// the pipeline advances to the next engine in the chain and stays there.
func Chain(cfg config.Config) []Engine { return ChainFor(cfg, KindWrite) }

// ChainFor resolves the chain for one request kind, honouring that kind's
// override and falling back to cfg.Engine when it is unset.
//
// The workload is lopsided: extraction is one cheap, mechanical call per
// section, while writing is a single quality-critical call. Routing them
// separately lets a local model do the dozen extractions — free, offline, and
// no session quota — while the article itself is written by the best backend
// available.
func ChainFor(cfg config.Config, kind Kind) []Engine {
	chain := chainForName(cfg, engineNameFor(cfg, kind))
	if cfg.NoFallback {
		return chain[:1]
	}
	return chain
}

// NameFor reports which configured engine serves a request kind, before any
// chain is built. Callers use it to tell whether two kinds resolve to the same
// backend, and to display the routing.
func NameFor(cfg config.Config, kind Kind) string { return engineNameFor(cfg, kind) }

// engineNameFor is the configured engine for a kind, or the global default.
func engineNameFor(cfg config.Config, kind Kind) string {
	var override string
	switch kind {
	case KindExtract:
		override = cfg.ExtractEngine
	case KindWrite:
		override = cfg.WriteEngine
	case KindEdit:
		override = cfg.EditEngine
	}
	if strings.TrimSpace(override) != "" {
		return override
	}
	return cfg.Engine
}

// autoChain is every installed provider, in preference order, leaving out
// the experimental ones unless they were asked for.
func autoChain(cfg config.Config) []Engine {
	var chain []Engine
	for _, p := range Providers() {
		if p.Experimental && !cfg.Experimental {
			continue
		}
		if _, ok := resolveProviderBin(p); !ok {
			continue
		}
		if e, ok := NewEngine(p.Name, cfg); ok {
			chain = append(chain, e)
		}
	}
	return chain
}

func chainForName(cfg config.Config, name string) []Engine {
	ollama := NewOllama(cfg)
	switch name {
	case config.EngineOllama:
		return []Engine{ollama}
	case config.EngineRules:
		return []Engine{Rules{}}
	case config.EngineAuto, "":
		return append(autoChain(cfg), ollama)
	default:
		if e, ok := NewEngine(name, cfg); ok {
			return []Engine{e, ollama}
		}
		// An unknown name reaching here means Validate was not called. Fall
		// back rather than panic, but never pretend the requested engine ran:
		// Validate is what turns a typo into a clean exit.
		return []Engine{ollama}
	}
}

// NewEngine builds the backend for a registered provider, choosing the
// transport the provider declares: an ACP agent for one marked ACP, a
// one-shot headless invocation otherwise. It returns false for an unknown
// name.
func NewEngine(name string, cfg config.Config) (Engine, bool) {
	if _, isAPI := isAPIName(name); isAPI {
		if e, ok := NewAPIEngine(name, cfg); ok {
			return e, true
		}
		return nil, false
	}
	if p, ok := LookupProvider(name); ok && p.ACP {
		return NewACP(name, cfg)
	}
	return NewSession(name, cfg)
}

// Validate reports whether cfg names an engine that exists. Chain has to
// degrade to Ollama on an unknown name — it returns no error — so without this
// check `--engine claud` silently produces a local-model run that the user
// believes came from Claude. Call it once, before Chain.
func Validate(cfg config.Config) error {
	for _, s := range engineSettings(cfg) {
		if err := validateName(s.setting, s.name); err != nil {
			return err
		}
	}
	return nil
}

// engineSetting is one place an engine can be named, and the name there.
type engineSetting struct{ setting, name string }

// engineSettings lists every engine setting in cfg, named as the user
// would set it.
func engineSettings(cfg config.Config) []engineSetting {
	return []engineSetting{
		{"--engine / DRAFT_ENGINE", cfg.Engine},
		{"--extract-engine / DRAFT_EXTRACT_ENGINE", cfg.ExtractEngine},
		{"--write-engine / DRAFT_WRITE_ENGINE", cfg.WriteEngine},
		{"DRAFT_EDIT_ENGINE", cfg.EditEngine},
	}
}

// CheckInstalled reports a setting that forces a CLI provider whose binary
// is not on PATH. Chain would fall back to Ollama past it, and a run the
// user asked to come from that provider would come from a local model
// instead. Ollama is not checked, since its host may be remote, nor an API
// engine, which has no binary; an unknown name is Validate's to report.
func CheckInstalled(cfg config.Config) error {
	for _, s := range engineSettings(cfg) {
		p, ok := LookupProvider(s.name)
		if _, installed := resolveProviderBin(p); ok && !installed {
			return fmt.Errorf("%s: %s is not installed (%s is not on PATH); install it or choose another engine (draft --doctor lists those installed)",
				s.setting, p.Name, p.Bin)
		}
	}
	return nil
}

// validateName reports an engine name that does not exist, naming which
// setting carried it — "unknown engine" alone leaves the user hunting through
// four places for the typo.
func validateName(setting, name string) error {
	switch name {
	case config.EngineAuto, config.EngineOllama, config.EngineRules, "":
		return nil
	}
	if provider, ok := isAPIName(name); ok {
		if _, known := apiProviders[provider]; known {
			return nil
		}
		return fmt.Errorf("%s: unknown api provider %q (want %s)",
			setting, provider, strings.Join(prefixed(APIPrefix, APIProviderNames()), ", "))
	}
	if _, ok := LookupProvider(name); ok {
		return nil
	}
	return fmt.Errorf("%s: unknown engine %q (want %s, %s, %s, one of: %s, or %s)",
		setting, name, config.EngineAuto, config.EngineOllama, config.EngineRules,
		strings.Join(ProviderNames(), ", "), strings.Join(prefixed(APIPrefix, APIProviderNames()), ", "))
}

// ModelFor is the model e answers requests of kind with. Ollama can serve each
// kind with its own, and a memory profile can fall back to another that is
// installed; what is recorded must be the one that answered.
func ModelFor(cfg config.Config, e Engine, kind Kind) string {
	if o, ok := e.(*Ollama); ok {
		return o.settledModel(kind)
	}
	if e != nil && e.Name() == config.EngineOllama { // one that wraps it
		return NewOllama(cfg).modelFor(kind)
	}
	return ResolveModel(cfg, e)
}

// ResolveModel returns the model label the given engine will use, for display.
func ResolveModel(cfg config.Config, e Engine) string {
	if e == nil {
		return ""
	}
	if e.Name() == "ollama" {
		return cfg.OllamaModel
	}
	if m, ok := e.(interface{ resolvedModel() string }); ok {
		return m.resolvedModel()
	}
	if cfg.Model != "" {
		return cfg.Model
	}
	if p, ok := LookupProvider(e.Name()); ok && p.DefaultModel != "" {
		return p.DefaultModel
	}
	return "session default"
}
