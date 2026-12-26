// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package config resolves runtime configuration from command-line flags,
// environment variables, an optional draft.toml config file, and sensible
// defaults, in that order of precedence.
package config

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/sebastienrousseau/draft/frontmatter"
	"github.com/sebastienrousseau/draft/rules"
	"github.com/sebastienrousseau/draft/skeleton"
)

// Engine selection sentinels. Any other value names a specific session provider
// (claude, codex, agy, copilot, cursor-agent, amp, crush, goose, grok, ...).
const (
	// EngineAuto picks the first installed session provider and falls back to
	// the configured Ollama service if a call fails. This is the default.
	EngineAuto = "auto"
	// EngineOllama selects the configured Ollama service without a session CLI.
	// An explicit OLLAMA_HOST may select a remote service.
	EngineOllama = "ollama"
	// EngineLocal selects the OpenAI-compatible server at LocalURL, which
	// must be on this machine: llama.cpp's llama-server, mlx_lm.server or
	// oMLX. It is local like Ollama, so an offline run may use it.
	EngineLocal = "api:local"
	// LocalURL is DRAFT_LOCAL_URL's default: llama-server's and
	// mlx_lm.server's default port.
	LocalURL = "http://127.0.0.1:8080/v1"
)

// Defaults captured as constants so they are documented in one place.
//
// All three Ollama stages default to qwen3.5:4b, the model P1.55 measured
// best on an 8 GB machine (gemma3:4b failed one of two papers with a token
// repeat limit). On a memory-constrained machine a single shared model avoids
// loading another weight set between extraction and writing. This choice does not certify a hardware profile or guarantee
// that the model follows the writing rules.
const (
	// DefaultReader is the fast plain-text reader; see internal/pdf.Readers.
	DefaultReader = "pdftotext"

	DefaultOllamaModel        = "qwen3.5:4b"
	DefaultExtractModel       = "qwen3.5:4b"
	DefaultEditModel          = "qwen3.5:4b"
	DefaultContextLen         = 8192
	DefaultPredictLen         = 6000
	DefaultWriteRetries       = 2
	DefaultMaxContinue        = 3
	DefaultExtractConcurrency = 4
	OllamaHost                = "http://127.0.0.1:11434"
	FocusBlock                = 25 * time.Minute
	// DefaultCallTimeout bounds a single generation call. Generation is slow —
	// a full article on a small local model can run for many minutes — so the
	// ceiling is generous; its job is only to stop a wedged provider CLI or a
	// black-holed HTTP connection from hanging the run forever. Set
	// DRAFT_CALL_TIMEOUT=0 to disable it.
	DefaultCallTimeout = 30 * time.Minute
)

// Upper bounds for the numeric environment variables. A floor alone leaves a
// fat-fingered or hostile value free to exhaust memory or spawn a process per
// section, so every tunable is clamped at both ends.
const (
	maxContextLen         = 1 << 20
	maxPredictLen         = 1 << 20
	maxWriteRetries       = 10
	maxContinue           = 20
	maxExtractConcurrency = 32
	maxCallTimeoutSecs    = 24 * 60 * 60
)

// Config is the fully-resolved run configuration shared across packages.
type Config struct {
	Engine string // "auto", "ollama", or a session provider name
	// Per-stage engine overrides. Empty means "use Engine". Extraction is a
	// dozen cheap, mechanical calls per paper while writing is one
	// quality-critical call, so routing them separately lets a local model do
	// the bulk without spending session quota on it.
	ExtractEngine string // DRAFT_EXTRACT_ENGINE
	WriteEngine   string // DRAFT_WRITE_ENGINE
	EditEngine    string // DRAFT_EDIT_ENGINE

	Reader string // DRAFT_READER: a document reader, as internal/pdf.Readers
	OCR    OCR    // where the olmocr and auto readers send pages (ocr.go)

	// Style is the editorial policy the writer follows and the validator
	// enforces: word band, banned vocabulary, language variant. It defaults
	// to draft's house style and is replaced by a --style / DRAFT_STYLE file.
	Style rules.Style
	// StylePath is the file the style was loaded from, for display and doctor.
	StylePath string
	// Skeleton is the shape the article takes, from --skeleton /
	// DRAFT_SKELETON or the config file's skeleton key: a built-in name, a
	// name under ~/.config/draft/skeletons/, or a .json path. SkeletonErr
	// says why the one asked for could not be loaded, which stops the run
	// rather than silently writing another shape.
	Skeleton    skeleton.Skeleton
	SkeletonErr error

	Model        string // session-provider model override ("" = provider default)
	OllamaModel  string // writing model for the Ollama backend
	ExtractModel string // claim-extraction model for the Ollama backend
	EditModel    string // surgical-review model for the Ollama backend

	ContextLength      int
	PredictLength      int
	WriteRetries       int
	MaxContinue        int // max length-driven continuations for a single generation
	ExtractConcurrency int // parallel claim-extraction workers (session engines only)
	ForceNew           bool
	Merge              bool // combine every input into one draft instead of queueing
	Resume             bool // carry on from an earlier attempt: its ledger and finished writing steps
	KeepArtifacts      bool // keep prompt/ledger files beside a successful draft
	Experimental       bool // let auto-selection consider experimental providers
	// StrictNumbers blocks a save when the article carries a number that
	// appears in no verified claim, instead of only warning.
	StrictNumbers bool
	// SecondGate runs an opt-in semantic second pass over the verified claims:
	// a local model judges whether each claim's quote actually supports it, and
	// unsupported claims are dropped before writing. Off by default; the
	// verbatim gate is always the primary check.
	SecondGate bool
	// Offline runs with no network: Ollama on loopback only, every helper
	// process sandboxed, anything that needs the network refused
	// (offline.go, ADR 0023). --offline or DRAFT_OFFLINE.
	Offline bool
	// LocalURL is the OpenAI-compatible base URL the api:local engine posts
	// to, ending /v1 (DRAFT_LOCAL_URL); LocalModel is the model it asks
	// for, or "" for the one the server loaded (DRAFT_LOCAL_MODEL).
	LocalURL   string
	LocalModel string
	// MemoryBudget caps a local run's memory: the model server's footprint
	// plus the swap added during the run, as a fraction of physical memory
	// ("1/3") or a size ("2.6G"); "" sets none (internal/memguard).
	// DRAFT_MEMORY_BUDGET. MemoryProcess is the pgrep -f pattern that finds
	// the model server, "" for Ollama's runner; DRAFT_MEMORY_PROCESS.
	MemoryBudget, MemoryProcess string
	// WriteMode is how the article is written: "sections" (one call per
	// section, then the opening), "whole" (one call), or "" for sections
	// when the writer is local and whole otherwise (pipeline/sections.go).
	// DRAFT_WRITE_MODE.
	WriteMode string
	// NoPool drafts from this run's own extraction only, instead of adding
	// the verified claims every earlier run of the same section found
	// (internal/claimpool). --no-pool or DRAFT_NO_POOL.
	NoPool bool
	// NoFallback stops at the first engine's failure instead of falling
	// back to the next one, so a run that must come from one backend never
	// comes from another. --no-fallback.
	NoFallback bool
	// StructuredOutput sends claim extraction to an engine that can hold its
	// output to claims.Schema() as JSON under that schema, instead of the
	// CLAIM: text records. On by default offline: on qwen3.5:4b on 8 GB it
	// kept 131 verified claims against 72 and 306 against 218 on two full
	// papers (P1.57). Online engines were not measured with it, so there it
	// stays opt-in. DRAFT_STRUCTURED_OUTPUT overrides either default.
	StructuredOutput bool
	// SentencePicks has a schema-held extraction answer with the numbers of
	// the sentences that state a finding, and draft copies them, instead of
	// the model writing each claim and its quote (internal/picks). It
	// needs StructuredOutput. On by default offline, where writing is what
	// an extraction waits for. DRAFT_SENTENCE_PICKS overrides the default.
	SentencePicks bool
	// References is how the run treats the references its sources cite.
	References ReferenceConfig

	// SignCert and SignKey are PEM paths for a C2PA signing certificate chain
	// (leaf first) and its private key. When both are set and c2patool is
	// installed, draft signs each article's manifest into a detached .c2pa
	// credential beside the set. Empty (the default) leaves the manifest an
	// unsigned definition, exactly as before. SignAlg overrides the default
	// signature algorithm (es256).
	SignCert   string
	SignKey    string
	SignAlg    string
	OllamaHost string

	// CallTimeout bounds a single generation call (0 = no timeout).
	CallTimeout time.Duration

	HomeDir    string
	SourcesDir string
	DraftsDir  string
	// CacheDir holds cached claim extractions, addressed by content. Empty
	// disables caching entirely.
	CacheDir string

	// Site is the publisher identity stamped into generated frontmatter:
	// the [site] section of a config file, overridden by DRAFT_SITE_*. It is
	// empty unless one of them sets it.
	Site frontmatter.Site

	// Version is the release of draft that is running, set by the binary
	// rather than read from the environment. It is written into every
	// article's provenance, so a reader can tell which draft made it.
	Version string

	// Warnings records configuration problems that were recovered from rather
	// than fatal: an unreadable home directory, an out-of-range tunable, a
	// non-loopback Ollama host. The CLI prints them to stderr so a silent
	// fallback is never mistaken for the configuration the user asked for.
	Warnings []string
}

var (
	userHomeDir  = os.UserHomeDir
	getwd        = os.Getwd
	tempDir      = os.TempDir
	absPath      = filepath.Abs
	userCacheDir = os.UserCacheDir
)

// Load builds a Config from defaults, overlays environment variables, then
// overlays the already-parsed flag values passed in from the caller.
func Load(flags Flags) Config {
	var warnings []string
	warn := func(format string, args ...any) {
		warnings = append(warnings, fmt.Sprintf(format, args...))
	}

	home := resolveHome(warn)
	fc := loadFileConfig(warn)
	c := Config{
		Engine:             env("DRAFT_ENGINE", fc.get("engine", EngineAuto)),
		ExtractEngine:      env("DRAFT_EXTRACT_ENGINE", fc.get("extract-engine", "")),
		WriteEngine:        env("DRAFT_WRITE_ENGINE", fc.get("write-engine", "")),
		EditEngine:         env("DRAFT_EDIT_ENGINE", fc.get("edit-engine", "")),
		Reader:             env("DRAFT_READER", fc.get("reader", DefaultReader)),
		Model:              env("DRAFT_MODEL_SESSION", env("DRAFT_CLAUDE_MODEL", fc.get("model", ""))),
		OllamaModel:        env("DRAFT_WRITE_MODEL", env("DRAFT_MODEL", fc.get("write-model", DefaultOllamaModel))),
		ExtractModel:       env("DRAFT_EXTRACT_MODEL", env("DRAFT_MODEL", fc.get("extract-model", DefaultExtractModel))),
		EditModel:          env("DRAFT_EDIT_MODEL", env("DRAFT_MODEL", fc.get("edit-model", DefaultEditModel))),
		ContextLength:      envInt(warn, "DRAFT_NUM_CTX", DefaultContextLen, 512, maxContextLen),
		PredictLength:      envInt(warn, "DRAFT_NUM_PREDICT", DefaultPredictLen, 1024, maxPredictLen),
		WriteRetries:       envInt(warn, "DRAFT_WRITE_RETRIES", DefaultWriteRetries, 0, maxWriteRetries),
		MaxContinue:        envInt(warn, "DRAFT_MAX_CONTINUE", DefaultMaxContinue, 0, maxContinue),
		ExtractConcurrency: envInt(warn, "DRAFT_EXTRACT_CONCURRENCY", DefaultExtractConcurrency, 1, maxExtractConcurrency),
		OllamaHost:         resolveOllamaHost(warn),
		CallTimeout:        resolveCallTimeout(warn),
		HomeDir:            home,
		SourcesDir:         resolveDir(warn, "DRAFT_SOURCES_DIR", home, fc.dir(warn, "sources-dir", home, filepath.Join(home, "Drop", "Drafts", "Sources"))),
		DraftsDir:          resolveDir(warn, "DRAFT_DRAFTS_DIR", home, fc.dir(warn, "out", home, filepath.Join(home, "Drop", "Drafts"))),
		CacheDir:           resolveDir(warn, "DRAFT_CACHE_DIR", home, defaultCacheDir(home)),
		Site:               fc.site().WithEnv(),
	}

	// Flags win over environment.
	c.applyBackendFlags(flags)
	c.OCR = resolveOCR(warn, c.OllamaHost, c.Reader)
	c.Style, c.StylePath = resolveStyle(warn, firstNonEmpty(flags.Style, firstNonEmpty(os.Getenv("DRAFT_STYLE"), fc.get("style", ""))), home)
	c.ContextLength = flagInt(warn, "--num-ctx", flags.ContextLength, c.ContextLength, 512, maxContextLen)
	c.PredictLength = flagInt(warn, "--num-predict", flags.PredictLength, c.PredictLength, 1024, maxPredictLen)
	if d := strings.TrimSpace(flags.DraftsDir); d != "" {
		c.DraftsDir = absDir(warn, "--out", expandHome(d, home))
	}
	if d := strings.TrimSpace(flags.SourcesDir); d != "" {
		c.SourcesDir = absDir(warn, "--sources-dir", expandHome(d, home))
	}
	c.applySwitches(flags)
	named := firstNonEmpty(flags.Skeleton, firstNonEmpty(os.Getenv("DRAFT_SKELETON"), fc.get("skeleton", "")))
	c.Skeleton, c.SkeletonErr = skeleton.Load(expandSkeleton(firstNonEmpty(named, c.defaultSkeleton(flags)), home), skeletonDir())
	c.References = loadReferences(warn, flags, home)
	c.applyOffline()
	c.SignCert = env("DRAFT_C2PA_CERT", fc.get("c2pa-cert", ""))
	c.SignKey = env("DRAFT_C2PA_KEY", fc.get("c2pa-key", ""))
	c.SignAlg = env("DRAFT_C2PA_ALG", fc.get("c2pa-alg", ""))
	c.Warnings = warnings
	return c
}

// applyBackendFlags overlays the flags that choose a backend, a reader and a
// session model; an empty flag leaves the environment's value in place.
func (c *Config) applyBackendFlags(flags Flags) {
	c.Engine = override(flags.Engine, c.Engine)
	c.ExtractEngine = override(flags.ExtractEngine, c.ExtractEngine)
	c.WriteEngine = override(flags.WriteEngine, c.WriteEngine)
	c.Reader = override(flags.Reader, c.Reader)
	c.Model = override(flags.Model, c.Model)
}

// override is flag when it is set, else current.
func override(flag, current string) string {
	if flag != "" {
		return flag
	}
	return current
}

// applySwitches sets the on/off behaviours, each from its flag or its
// environment variable.
func (c *Config) applySwitches(flags Flags) {
	c.ForceNew = flags.ForceNew
	c.Merge = flags.Merge
	c.Resume = flags.Resume
	c.KeepArtifacts = flags.KeepArtifacts
	c.Experimental = flags.Experimental || envBool("DRAFT_EXPERIMENTAL")
	c.StrictNumbers = flags.StrictNumbers || envBool("DRAFT_STRICT_NUMBERS")
	c.SecondGate = flags.SecondGate || envBool("DRAFT_SECOND_GATE")
	c.Offline = flags.Offline || envBool("DRAFT_OFFLINE")
	c.StructuredOutput = envBoolDefault("DRAFT_STRUCTURED_OUTPUT", c.Offline)
	c.SentencePicks = envBoolDefault("DRAFT_SENTENCE_PICKS", c.Offline)
	c.NoFallback = flags.NoFallback
	c.NoPool = flags.NoPool || envBool("DRAFT_NO_POOL")
	c.WriteMode = strings.ToLower(env("DRAFT_WRITE_MODE", ""))
	c.resolveLocal()
	if flags.NoCache || envBool("DRAFT_NO_CACHE") {
		c.CacheDir = ""
	}
}

// resolveStyle loads the house-style file at path. With no path, or one that
// cannot be loaded, it is the default house style and no path.
func resolveStyle(warn func(string, ...any), path, home string) (rules.Style, string) {
	if path == "" {
		return rules.DefaultStyle(), ""
	}
	st, err := rules.LoadStyle(expandHome(path, home))
	if err != nil {
		warn("style file: %v; using the default house style", err)
		return rules.DefaultStyle(), ""
	}
	return st, path
}

// resolveHome returns the directory the Sources and Drafts trees hang off.
// os.UserHomeDir fails when HOME is unset — routine under systemd, cron and in
// containers, which is exactly where draft's --json mode is meant to run. The
// old code discarded that error, leaving HomeDir empty and turning SourcesDir
// and DraftsDir into RELATIVE paths, so drafts were silently written into
// whatever directory the process happened to start in. Fall back to an
// absolute path instead, and say so.
func resolveHome(warn func(string, ...any)) string {
	home, err := userHomeDir()
	if err == nil && home != "" {
		return home
	}
	if wd, wdErr := getwd(); wdErr == nil && wd != "" {
		warn("home directory unavailable (%v); using the working directory %s for Sources and Drafts", err, wd)
		return wd
	}
	tmp := tempDir()
	warn("home directory and working directory both unavailable (%v); using %s for Sources and Drafts", err, tmp)
	return tmp
}

// resolveOllamaHost validates OLLAMA_HOST. An unparseable or non-HTTP value is
// rejected in favour of the default rather than being concatenated into a
// request URL, and a host that is not loopback is reported: draft is documented
// as working offline, so a remote Ollama means every prompt — including the
// verbatim source text — leaves the machine.
func resolveOllamaHost(warn func(string, ...any)) string {
	raw := env("OLLAMA_HOST", OllamaHost)
	if raw == OllamaHost {
		return raw
	}
	// A bare "host:port" is what the ollama CLI itself accepts; normalise it
	// rather than rejecting a form users reasonably expect to work.
	probe := raw
	if !strings.Contains(probe, "://") {
		probe = "http://" + probe
	}
	u, err := url.Parse(probe)
	if err != nil || u.Host == "" {
		warn("OLLAMA_HOST %q is not a valid URL; using %s", raw, OllamaHost)
		return OllamaHost
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		warn("OLLAMA_HOST %q does not use http or https; using %s", raw, OllamaHost)
		return OllamaHost
	}
	if !isLoopback(u.Hostname()) {
		warn("OLLAMA_HOST %q is not loopback: prompts and source text will be sent to %s", raw, u.Host)
	}
	return strings.TrimRight(u.String(), "/")
}

func isLoopback(host string) bool {
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// resolveCallTimeout reads DRAFT_CALL_TIMEOUT as a whole number of seconds.
// An explicit 0 disables the bound.
func resolveCallTimeout(warn func(string, ...any)) time.Duration {
	raw := strings.TrimSpace(os.Getenv("DRAFT_CALL_TIMEOUT"))
	if raw == "" {
		return DefaultCallTimeout
	}
	secs, err := strconv.Atoi(raw)
	if err != nil || secs < 0 || secs > maxCallTimeoutSecs {
		warn("DRAFT_CALL_TIMEOUT %q is not a whole number of seconds in [0, %d]; using %s", raw, maxCallTimeoutSecs, DefaultCallTimeout)
		return DefaultCallTimeout
	}
	return time.Duration(secs) * time.Second
}

// Flags holds the raw command-line values before they are merged into a Config.
type Flags struct {
	// Review says the run enhances an existing article (--review).
	Review        bool
	Engine        string
	ExtractEngine string
	WriteEngine   string
	Reader        string
	Style         string
	Skeleton      string
	Model         string
	ContextLength int
	PredictLength int
	// DraftsDir and SourcesDir override where finished drafts are written and
	// where bare filenames are resolved from. Empty means the default.
	DraftsDir     string
	SourcesDir    string
	ForceNew      bool
	Merge         bool
	Resume        bool
	KeepArtifacts bool
	Experimental  bool
	StrictNumbers bool
	NoCache       bool
	NoPool        bool
	SecondGate    bool
	// ResolveRefs to Discover set ReferenceConfig (config/references.go).
	ResolveRefs        bool
	AllowUncheckedRefs bool
	Bib                string
	Zotero             string
	CheckCitations     bool
	Discover           int
	Offline            bool
	NoFallback         bool
}

// defaultCacheDir is the per-user cache location, following the platform
// convention rather than putting scratch data in the drafts tree — a cache is
// reproducible from the sources and must never look like output.
func defaultCacheDir(home string) string {
	if dir, err := userCacheDir(); err == nil && dir != "" {
		return filepath.Join(dir, "draft", "extract")
	}
	return filepath.Join(home, ".cache", "draft", "extract")
}

// resolveDir reads a directory from the environment, expanding a leading ~ and
// making the result absolute. draft used to hardcode both trees under the home
// directory with no flag and no variable, which made it unusable from CI, from
// a container, or as a library whose caller chooses where output goes.
func resolveDir(warn func(string, ...any), name, home, fallback string) string {
	raw := strings.TrimSpace(os.Getenv(name))
	if raw == "" {
		return fallback
	}
	return absDir(warn, name, expandHome(raw, home))
}

// expandHome resolves a leading ~ against home, which a shell does not do for
// a quoted value or for an environment variable.
func expandHome(path, home string) string {
	if path == "~" {
		return home
	}
	if strings.HasPrefix(path, "~/") {
		return filepath.Join(home, path[2:])
	}
	return path
}

// absDir makes path absolute. A relative Drafts directory writes into whatever
// directory the process happened to start in, which is the silent-misplacement
// bug resolveHome exists to prevent; refuse to reintroduce it by accident.
func absDir(warn func(string, ...any), setting, path string) string {
	abs, err := absPath(path)
	if err != nil {
		warn("%s %q could not be resolved to an absolute path (%v); ignoring it", setting, path, err)
		return path
	}
	return abs
}

// firstNonEmpty returns the first non-empty of its arguments.
func firstNonEmpty(a, b string) string {
	if strings.TrimSpace(a) != "" {
		return a
	}
	return b
}
