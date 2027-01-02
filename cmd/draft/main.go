// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

// Command draft turns research PDFs into grounded, body-only Markdown article
// drafts. When the machine is online it writes with the first installed AI
// coding-agent CLI (Claude, Codex, Gemini, Copilot, Cursor, Amp, Crush, Goose,
// Grok, Qwen, ...) using that tool's own logged-in session — no API token.
// Offline, it falls back to a local Ollama model. Pass one or more sources;
// each becomes its own draft, processed as a queue in a full-screen dashboard.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/frontmatter"
	"github.com/sebastienrousseau/draft/internal/extractcache"
	"github.com/sebastienrousseau/draft/internal/pdf"
	"github.com/sebastienrousseau/draft/internal/tui"
	"github.com/sebastienrousseau/draft/pipeline"
)

// version must have a constant initializer so the linker can replace it with
// "-X main.version=…" (see .goreleaser.yaml). Development and go-install
// builds resolve their version from module build information during init.
var version = "dev"

var (
	readBuildInfo = debug.ReadBuildInfo
	// clearExtractCache is a variable so the failure path is testable on every
	// platform: reading a plain file as a directory errors on Unix and
	// succeeds on Windows, so a test cannot portably provoke it for real.
	clearExtractCache = extractcache.Clear
	runTeaProgram     = func(m tea.Model, opts ...tea.ProgramOption) (tea.Model, error) {
		return tea.NewProgram(m, opts...).Run()
	}
)

func init() {
	version = resolveVersion(version)
}

func resolveVersion(linked string) string {
	if linked != "" && linked != "dev" {
		return linked
	}
	return buildVersion()
}

func buildVersion() string {
	if info, ok := readBuildInfo(); ok {
		if v := info.Main.Version; v != "" && v != "(devel)" {
			return strings.TrimPrefix(v, "v")
		}
	}
	return "dev"
}

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

// run is the testable core of the command: it parses argv, plans jobs, and
// dispatches to the headless runner or the TUI, returning a process exit code.
func run(argv []string, stdout, stderr io.Writer) int {
	if sub := subcommand(argv); sub != nil {
		return sub(argv[1:], stdout, stderr)
	}
	var o options
	fs := newFlagSet(&o, stderr)
	if code, stop := parseFlags(fs, argv); stop {
		return code
	}
	o.args = fs.Args()
	if code, done := runInfo(o, stdout, stderr); done {
		return code
	}
	if code, done := runOnFile(o, stdout, stderr); done {
		return code
	}

	cfg := o.config()
	cfg.Version = version
	if o.clearCache {
		return runClearCache(stdout, stderr)
	}
	if code := checkConfig(cfg, stderr); code != 0 {
		return code
	}
	if o.doctor {
		return runDoctor(cfg, defaultProbes(), stdout)
	}
	if code := checkRunnable(cfg, o, stderr); code != 0 {
		return code
	}

	jobs, code := jobsFor(cfg, o, stderr)
	if code != 0 {
		return code
	}
	return runJobs(o, cfg, jobs, stdout, stderr)
}

// parseFlags reads args into fs, options and files in any order, and
// distinguishes an explicit help request from invalid usage. Package flag
// stops at the first file, so "draft paper.pdf --out dir" looked for a
// research file named "--out". A file whose name starts with "-" goes after
// "--".
func parseFlags(fs *flag.FlagSet, args []string) (int, bool) {
	var files []string
	for {
		if err := fs.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return 0, true
			}
			return 2, true
		}
		rest := fs.Args()
		read := len(args) - len(rest)
		if len(rest) == 0 || (read > 0 && args[read-1] == "--") {
			files = append(files, rest...)
			break
		}
		files = append(files, rest[0])
		args = rest[1:]
	}
	// Leaves the files in fs.Args; no option is left to go wrong.
	_ = fs.Parse(append([]string{"--"}, files...))
	return 0, false
}

// commandFlags is a command's flag set. Its help opens with how the command is
// called, which package flag leaves out, and then lists its options.
func commandFlags(command, usage string, stderr io.Writer) *flag.FlagSet {
	fs := flag.NewFlagSet(command, flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprintln(stderr, usage)
		fs.PrintDefaults()
	}
	return fs
}

// checkRunnable refuses a run with no sources, or one whose forced engine
// is not installed, before any work, with exit 2.
func checkRunnable(cfg config.Config, o options, stderr io.Writer) int {
	if len(o.args) == 0 {
		usage(stderr)
		return 2
	}
	if err := checkBudget(cfg, o); err != nil {
		fmt.Fprintln(stderr, "draft:", err)
		return 2
	}
	if err := engine.CheckInstalled(cfg); err != nil {
		fmt.Fprintln(stderr, "draft:", err)
		return 2
	}
	return 0
}

// options is everything the command line sets: the configuration flags, the
// mode switches, and the source arguments left after them.
type options struct {
	flags                                                    config.Flags
	showVersion, headless, jsonOut, dryRun                   bool
	requireSignature, refreshCurated, verbose                bool
	clearCache, doctor, manPage, trustConfig, stats          bool
	reviewPath, frontmatterPath, completionShell, verifyPath string
	attestPath, reviewedBy, seoPath, format, role, trustList string
	venue                                                    string
	anonymous                                                bool
	requireReviews, decisionsPath, reportKind                string
	budget                                                   time.Duration
	minBattery                                               int
	args                                                     []string
	// decisions are the verdicts draft review --tui made, applied like a
	// --decisions file.
	decisions []byte
}

// config is the configuration o asks for. A review is told apart, because the
// article it enhances keeps the article's rules offline too.
func (o options) config() config.Config {
	o.flags.Review = o.reviewPath != ""
	return config.Load(o.flags)
}

// newFlagSet declares every flag, storing each into o.
func newFlagSet(o *options, stderr io.Writer) *flag.FlagSet {
	fs := flag.NewFlagSet("draft", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() { usage(stderr) }
	addProviderFlags(fs, &o.flags)
	fs.StringVar(&o.flags.Style, "style", "", "JSON house-style file: word band, banned vocabulary, language")
	fs.StringVar(&o.flags.Model, "claude-model", "", "deprecated alias for --model")
	fs.IntVar(&o.flags.ContextLength, "num-ctx", 0, "least Ollama context (default 8192); a call that needs more gets it")
	fs.IntVar(&o.flags.PredictLength, "num-predict", 0, "Ollama max output tokens (default 6000)")
	fs.StringVar(&o.flags.DraftsDir, "out", "", "directory to write drafts into (default ~/Drop/Drafts)")
	fs.StringVar(&o.flags.SourcesDir, "sources-dir", "", "directory bare filenames resolve against (default ~/Drop/Drafts/Sources)")
	fs.BoolVar(&o.flags.ForceNew, "force-new", false, "accepted for old scripts, no effect: a second article of the day is saved as \"-2\"")
	fs.BoolVar(&o.flags.Merge, "merge", false, "combine all sources into one draft instead of queueing")
	fs.BoolVar(&o.flags.Resume, "resume", false, "carry on from an earlier attempt: its verified ledger and finished writing steps")
	fs.BoolVar(&o.flags.KeepArtifacts, "keep-artifacts", false, "keep prompt/ledger files beside a successful draft")
	fs.BoolVar(&o.flags.Experimental, "experimental", false, "let auto mode use experimental (unverified) providers")
	fs.BoolVar(&o.flags.StrictNumbers, "strict-numbers", false, "fail a draft that contains a number found in no verified claim")
	fs.BoolVar(&o.flags.SecondGate, "second-gate", false, "run an opt-in semantic second pass; drop verified claims a local model finds unsupported by their quote")
	fs.StringVar(&o.flags.Entailment, "entailment", "", "warn where a claim, or a sentence of the article, contradicts its evidence: local or none")
	fs.IntVar(&o.flags.Refine, "refine", 0, "run up to N (max 4) gated critique-and-edit rounds, rejecting any regression")
	fs.BoolVar(&o.flags.ResolveRefs, "resolve-refs", false, "check cited references with arXiv, Crossref and OpenAlex, sending their entries, so the article can cite them")
	fs.BoolVar(&o.flags.AllowUncheckedRefs, "allow-unchecked-refs", false, "let the article cite references that could not be checked")
	fs.StringVar(&o.flags.Skeleton, "skeleton", "", "article shape: article (default; digest with --offline), landscape, related-work, brief, explainer, digest, or a .json file")
	fs.StringVar(&o.flags.Bib, "bib", "", "BibTeX file you vouch for, which resolves the references it describes offline")
	fs.StringVar(&o.flags.Zotero, "zotero", "", "Zotero data folder whose library resolves references offline")
	fs.IntVar(&o.flags.Discover, "discover", 0, "also read up to N of the works the verified claims cite, or that cite the source, through their own verified claims (needs --resolve-refs, --bib or --zotero)")
	fs.BoolVar(&o.flags.CheckCitations, "check-citations", false, "check that each cited work's text supports the claim citing it; remove a citation its full text does not")
	fs.StringVar(&o.format, "format", "", "also write the article as pdf (default), html, docx and/or latex, comma-separated, each bound to the manifest, or none")
	fs.StringVar(&o.venue, "venue", "", "LaTeX venue template with --format latex: generic, arxiv, iclr2026, neurips2026, cvpr2026, acl2026 or ieee-conf")
	fs.BoolVar(&o.anonymous, "anonymous", false, "with --format latex: omit author and affiliation for double-blind submission")
	fs.BoolVar(&o.flags.NoCache, "no-cache", false, "ignore cached claim extractions and re-extract everything")
	fs.BoolVar(&o.flags.NoPool, "no-pool", false, "draft from this run's claims only, not those earlier runs of the same sections found")
	fs.BoolVar(&o.clearCache, "clear-cache", false, "delete every cached claim extraction and exit")
	fs.StringVar(&o.reviewPath, "review", "", "enhance an existing draft with surgical edits grounded in the sources")
	fs.StringVar(&o.frontmatterPath, "frontmatter", "", "generate/regenerate frontmatter and combined final article from a Markdown draft")
	fs.StringVar(&o.frontmatterPath, "combine", "", "alias for --frontmatter")
	fs.StringVar(&o.flags.FrontmatterProfile, "frontmatter-profile", "", "frontmatter schema: jekyll-report (default), hugo, astro, ghost or none")
	fs.BoolVar(&o.refreshCurated, "refresh-curated", false, "with --frontmatter: regenerate title, subtitle, description and excerpt, printing changed fields")
	fs.BoolVar(&o.headless, "print", false, "run without the TUI; print draft paths to stdout")
	fs.BoolVar(&o.jsonOut, "json", false, "run without the TUI; print one JSON object per job to stdout")
	fs.BoolVar(&o.stats, "stats", false, "summarise the cost and time of runs from the records --json wrote, per engine, and exit")
	addVerifyAndAttestFlags(fs, o)
	fs.StringVar(&o.seoPath, "seo", "", "check final articles against Google Search guidance, and exit")
	fs.StringVar(&o.completionShell, "completion", "", "print a shell completion script: bash, zsh, or fish")
	fs.DurationVar(&o.budget, "budget", 0, "with --print or --json: stop between two model calls once this long has passed, such as 20m; --resume carries on")
	fs.IntVar(&o.minBattery, "min-battery", 0, "with --print or --json: pause between model calls when battery percentage on DC falls below this floor")
	fs.BoolVar(&o.dryRun, "dry-run", false, "report what a run would do, without calling a model")
	fs.BoolVar(&o.doctor, "doctor", false, "check that this machine can run draft, and exit")
	fs.BoolVar(&o.trustConfig, "trust-config", false, "trust ./draft.toml as it now stands, and exit")
	fs.BoolVar(&o.manPage, "man", false, "print a roff manual page on stdout and exit")
	fs.BoolVar(&o.showVersion, "version", false, "print version and exit")
	return fs
}

func addVerifyAndAttestFlags(fs *flag.FlagSet, o *options) {
	fs.StringVar(&o.verifyPath, "verify", "", "check an article or directory of sets against provenance, and exit")
	fs.StringVar(&o.reportKind, "report", "", "with --verify: emit a provenance inventory: art50 (CSV, or HTML with --format html)")
	fs.BoolVar(&o.verbose, "verbose", false, "with --verify <dir>: print each set's full verification report")
	fs.BoolVar(&o.verbose, "v", false, "shorthand for --verbose")
	fs.BoolVar(&o.requireSignature, "require-signature", false, "with --verify: fail a set that has no valid signed credential")
	fs.StringVar(&o.requireReviews, "require-reviews", "", "with --verify: fail unless this text was reviewed in each of these comma-separated roles")
	fs.StringVar(&o.trustList, "trust-list", "", "with --verify: a PEM file of trusted roots the credential must chain to")
	fs.StringVar(&o.attestPath, "attest", "", "record that --reviewed-by reviewed an article as it now stands, and exit")
	fs.StringVar(&o.reviewedBy, "reviewed-by", "", "with --attest: the person taking editorial responsibility")
	fs.StringVar(&o.role, "role", "", "with --attest: the role the reviewer answers for, such as editor or legal")
	fs.StringVar(&o.decisionsPath, "decisions", "", "with --attest: apply a decisions file saved from draft review --html; refused while a sentence is flagged")
}

// runInfo handles the modes that print something about draft itself and
// exit: --version, --man and --completion.
func runInfo(o options, stdout, stderr io.Writer) (code int, done bool) {
	switch {
	case o.showVersion:
		fmt.Fprintln(stdout, "draft "+version)
		return 0, true
	case o.manPage:
		if err := writeManPage(stdout, version, time.Now()); err != nil {
			fmt.Fprintln(stderr, "draft:", err)
			return 1, true
		}
		return 0, true
	case o.completionShell != "":
		if !writeCompletion(stdout, o.completionShell, engine.ProviderNames()) {
			fmt.Fprintf(stderr, "draft: unknown shell %q (want bash, zsh, or fish)\n", o.completionShell)
			return 2, true
		}
		return 0, true
	}
	return 0, false
}

// runOnFile handles the modes that work on an existing file and need no run
// configuration: --verify, --seo, --trust-config, and --frontmatter, which reads
// only the publisher identity.
func runOnFile(o options, stdout, stderr io.Writer) (code int, done bool) {
	switch {
	case o.verifyPath != "":
		return runVerifyCLI(o, stdout, stderr), true
	case o.seoPath != "":
		return runSEO(o, stdout, stderr), true
	case o.attestPath != "":
		return runAttest(o, stdout, stderr), true
	case o.frontmatterPath != "":
		return runFrontmatter(o, stdout, stderr), true
	case o.trustConfig:
		return runTrustConfig(stdout, stderr), true
	case o.stats:
		return runStats(o.args, o.jsonOut, stdout, stderr), true
	}
	return 0, false
}

func runClearCache(stdout, stderr io.Writer) int {
	// Read the configured location before --no-cache can blank it, so
	// `--clear-cache --no-cache` still clears the right directory.
	if err := clearExtractCache(config.Load(config.Flags{}).CacheDir); err != nil {
		fmt.Fprintln(stderr, "draft:", err)
		return 1
	}
	fmt.Fprintln(stdout, "cleared the claim-extraction cache")
	return 0
}

// checkConfig reports what config.Load recovered from and rejects what it
// cannot run with, returning a non-zero exit code to stop on.
func checkConfig(cfg config.Config, stderr io.Writer) int {
	// Resolution problems that were recovered from — an unreadable home
	// directory, an out-of-range tunable, a non-loopback Ollama host — are
	// reported rather than applied in silence.
	for _, w := range cfg.Warnings {
		fmt.Fprintln(stderr, "draft: warning:", w)
	}
	// A misspelled provider name would otherwise degrade to Ollama without a
	// word, producing a local-model draft the user believes came from Claude.
	if err := engine.Validate(cfg); err != nil {
		fmt.Fprintln(stderr, "draft:", err)
		return 2
	}
	if err := cfg.RulesError(); err != nil {
		fmt.Fprintln(stderr, "draft:", err)
		return 2
	}
	if err := pdf.ValidateReader(cfg.Reader); err != nil {
		fmt.Fprintln(stderr, "draft:", err)
		return 2
	}
	if cfg.ProfileErr != nil {
		fmt.Fprintln(stderr, "draft: --profile:", cfg.ProfileErr)
		return 2
	}
	if cfg.EntailmentErr != nil {
		fmt.Fprintln(stderr, "draft: --entailment:", cfg.EntailmentErr)
		return 2
	}
	if err := frontmatter.ValidateProfile(cfg.FrontmatterProfile); err != nil {
		fmt.Fprintln(stderr, "draft: --frontmatter-profile:", err)
		return 2
	}
	if cfg.SkeletonErr != nil {
		fmt.Fprintln(stderr, "draft: --skeleton:", cfg.SkeletonErr)
		return 2
	}
	if code := checkOffline(cfg, stderr); code != 0 {
		return code
	}
	return checkMemoryBudget(cfg, stderr, liveProbe(cfg), engine.OllamaModelSizes)
}

// runJobs runs the queue in the mode the flags chose: a dry run, JSON or
// plain headless output, or the TUI.
func runJobs(o options, cfg config.Config, jobs []pipeline.Job, stdout, stderr io.Writer) int {
	ctx, stop := jobContext(cfg, stderr)
	defer stop()
	ctx, done := withSlicePolicy(ctx, cfg, o.budget, o.minBattery, sampleFor(o.budget, o.minBattery), unloadOllama)
	defer done()
	// One Runner for the whole queue. Constructing one per job reset the
	// fallback cursor every time, so a dead provider was retried — and
	// re-reported — once per paper instead of once per run.
	runner := pipeline.NewRoutedRunner(cfg, nil)
	defer func() { _ = runner.Close() }()

	var failures int
	switch {
	case o.dryRun:
		failures = runDryRun(ctx, cfg, runner, jobs, stdout, stderr)
	case o.jsonOut:
		failures = runHeadlessJSON(ctx, cfg, runner, jobs, stdout, stderr)
	case o.headless:
		failures = runHeadless(ctx, cfg, runner, jobs, stdout, stderr)
	default:
		if err := runTUI(ctx, stop, cfg, runner, jobs, offersEngineChoice(o, cfg)); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
	}
	if failures > 0 {
		return 1
	}
	return 0
}

// runTUI launches the full-screen dashboard. It is separated from main so the
// job-planning logic around it stays testable. cancel is invoked when the user
// quits so background pipeline work stops promptly.
func runTUI(ctx context.Context, cancel context.CancelFunc, cfg config.Config, runner *pipeline.Runner, jobs []pipeline.Job, selectEngine bool) error {
	defer cancel()
	tui.Version = version
	m := tui.New(ctx, cancel, cfg, runner, jobs, selectEngine)
	_, err := runTeaProgram(m, tea.WithContext(ctx))
	return err
}

// buildJobs resolves each argument to an absolute source path and groups them
// into jobs: one per source by default, a single merged job with --merge, or a
// single review job when reviewPath is set (enhance that draft from the sources).
func buildJobs(cfg config.Config, args []string, reviewPath string) ([]pipeline.Job, error) {
	sources, origins, err := locateSources(cfg, args)
	if err != nil {
		return nil, err
	}
	if reviewPath != "" {
		if len(sources) == 0 {
			return nil, fmt.Errorf("--review needs at least one source to ground the edits")
		}
		abs, err := filepath.Abs(reviewPath)
		if err != nil {
			return nil, err
		}
		if _, err := os.Stat(abs); err != nil {
			return nil, fmt.Errorf("draft to review not found: %s", reviewPath)
		}
		return []pipeline.Job{{Sources: sources, ReviewPath: abs, Origins: origins}}, nil
	}
	if cfg.Merge {
		return []pipeline.Job{{Sources: sources, Origins: origins}}, nil
	}
	jobs := make([]pipeline.Job, 0, len(sources))
	for _, s := range sources {
		jobs = append(jobs, pipeline.Job{Sources: []string{s}, Origins: origins})
	}
	return jobs, nil
}

// resolveSource expands ~, resolves bare filenames against the Sources
// directory, and confirms the file exists.
func resolveSource(cfg config.Config, arg string) (string, error) {
	expanded := arg
	if arg == "~" {
		expanded = cfg.HomeDir
	} else if strings.HasPrefix(arg, "~/") {
		expanded = filepath.Join(cfg.HomeDir, arg[2:])
	}
	candidates := []string{expanded}
	if !filepath.IsAbs(expanded) {
		candidates = append(candidates, filepath.Join(cfg.SourcesDir, expanded))
	}
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			abs, _ := filepath.Abs(c)
			return abs, nil
		}
	}
	return "", fmt.Errorf("research file not found: %s", arg)
}
