// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/internal/brand"
	"github.com/sebastienrousseau/draft/pipeline"
)

func sourceFile(t *testing.T, name string) (config.Config, string) {
	t.Helper()
	home := t.TempDir()
	sources := filepath.Join(home, "Drop", "Drafts", "Sources")
	if err := os.MkdirAll(sources, 0o755); err != nil {
		t.Fatal(err)
	}
	full := filepath.Join(sources, name)
	if err := os.WriteFile(full, []byte("Some research. It scored 0.5 on the set."), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{HomeDir: home, SourcesDir: sources, DraftsDir: filepath.Join(home, "Drop", "Drafts"), MaxContinue: 1}
	return cfg, full
}

func TestResolveSourceBareName(t *testing.T) {
	cfg, _ := sourceFile(t, "paper.txt")
	got, err := resolveSource(cfg, "paper.txt")
	if err != nil || !strings.HasSuffix(got, "paper.txt") {
		t.Errorf("bare name resolution failed: %q %v", got, err)
	}
}

func TestResolveSourceAbsoluteAndTilde(t *testing.T) {
	cfg, full := sourceFile(t, "abs.pdf")
	if _, err := resolveSource(cfg, full); err != nil {
		t.Errorf("absolute path should resolve: %v", err)
	}
	rel, _ := filepath.Rel(cfg.HomeDir, full)
	if _, err := resolveSource(cfg, "~/"+rel); err != nil {
		t.Errorf("~ path should resolve: %v", err)
	}
}

func TestResolveSourceMissing(t *testing.T) {
	cfg, _ := sourceFile(t, "x.pdf")
	if _, err := resolveSource(cfg, "nope.pdf"); err == nil {
		t.Error("missing file should error")
	}
}

func TestBuildJobsPerFileAndMerge(t *testing.T) {
	cfg, _ := sourceFile(t, "a.pdf")
	// add a second file
	os.WriteFile(filepath.Join(cfg.SourcesDir, "b.pdf"), []byte("x"), 0o644)

	jobs, err := buildJobs(cfg, []string{"a.pdf", "b.pdf"}, "")
	if err != nil || len(jobs) != 2 {
		t.Fatalf("per-file jobs wrong: %d %v", len(jobs), err)
	}
	cfg.Merge = true
	jobs, err = buildJobs(cfg, []string{"a.pdf", "b.pdf"}, "")
	if err != nil || len(jobs) != 1 || len(jobs[0].Sources) != 2 {
		t.Fatalf("merged job wrong: %+v %v", jobs, err)
	}
}

func TestBuildJobsError(t *testing.T) {
	cfg, _ := sourceFile(t, "a.pdf")
	if _, err := buildJobs(cfg, []string{"missing.pdf"}, ""); err == nil {
		t.Error("expected error for missing source")
	}
}

// stubBody is 54 sentences in paragraphs of four, a "### " subheading
// every 24, each sentence with made-up words of its own: the article
// skeleton's Reader View shape, with no paragraph a duplicate.
var stubBody = func() string {
	var b strings.Builder
	for i := range 54 {
		switch {
		case i > 0 && i%24 == 0:
			b.WriteString("\n\n### A closer look\n\n")
		case i > 0 && i%4 == 0:
			b.WriteString("\n\n")
		}
		b.WriteString("A clear grounded sentence")
		for j := range 6 {
			k := i*6 + j
			b.WriteString(" " + string(rune('a'+k%26)) + string(rune('a'+k/26%26)) + "ve")
		}
		b.WriteString(". ")
	}
	return b.String()
}()

// stubEngine returns a fixed valid article so runHeadless completes.
type stubEngine struct{}

func (stubEngine) Name() string { return "stub" }
func (stubEngine) Generate(_ context.Context, req engine.Request) (engine.Result, error) {
	if req.Kind == engine.KindExtract {
		return engine.Result{Text: "CLAIM: It scored 0.5 on the set\nSOURCE_QUOTE: \"scored 0.5 on the set\"\nTYPE: metric\nSTRENGTH: demonstrated\n---"}, nil
	}
	return engine.Result{Text: "# Title\n\n**Thesis.**\n\n<aside class=\"post-lead\"></aside>\n\n> **Executive Summary**\n>\n> - point\n\n## Section\n\n" + stubBody + "."}, nil
}

func TestAHeadlessRunPrintsWhereTheArticleIs(t *testing.T) {
	cfg, full := sourceFile(t, "paper.txt")
	jobs := []pipeline.Job{{Sources: []string{full}}}
	var out strings.Builder
	failures := runHeadless(context.Background(), cfg, pipeline.NewRunner(cfg, []engine.Engine{stubEngine{}}, nil), jobs, &out, io.Discard)
	if failures != 0 {
		t.Errorf("expected success, got %d failures", failures)
	}
	// The dated output folder holds the article as a day-folder set.
	finals, _ := filepath.Glob(filepath.Join(cfg.DraftsDir, "*", "final", "*-final.md"))
	if len(finals) == 0 {
		t.Error("no article written")
	}
	if !strings.Contains(out.String(), ".md") {
		t.Error("stdout should carry the output path")
	}
}

func TestRunHeadlessFailure(t *testing.T) {
	cfg, full := sourceFile(t, "paper.txt")
	jobs := []pipeline.Job{{Sources: []string{full}}}
	// An ollama-only chain with no server -> failure.
	chain := engine.Chain(config.Config{Engine: config.EngineOllama, OllamaHost: "http://127.0.0.1:0"})
	if runHeadless(context.Background(), cfg, pipeline.NewRunner(cfg, chain, nil), jobs, io.Discard, io.Discard) == 0 {
		t.Error("expected a failure with no reachable engine")
	}
}

func TestUsageMentionsProviders(t *testing.T) {
	var buf strings.Builder
	usage(&buf)
	for _, want := range []string{"USAGE", "claude", "codex", "--engine", "--keep-artifacts"} {
		if !strings.Contains(buf.String(), want) {
			t.Errorf("usage missing %q", want)
		}
	}
}

func TestTheVersionFlagPrintsTheVersion(t *testing.T) {
	var out, errb strings.Builder
	if code := run([]string{"--version"}, &out, &errb); code != 0 {
		t.Errorf("version exit = %d", code)
	}
	if !strings.Contains(out.String(), version) {
		t.Errorf("version not printed: %q", out.String())
	}
}

func TestRunNoArgs(t *testing.T) {
	var out, errb strings.Builder
	if code := run(nil, &out, &errb); code != 2 {
		t.Errorf("no-args exit = %d, want 2", code)
	}
	if !strings.Contains(errb.String(), "USAGE") {
		t.Error("usage should print to stderr")
	}
}

func TestRunBadFlag(t *testing.T) {
	var out, errb strings.Builder
	if code := run([]string{"--nope"}, &out, &errb); code != 2 {
		t.Errorf("bad flag exit = %d, want 2", code)
	}
}

func TestRunMissingSource(t *testing.T) {
	var out, errb strings.Builder
	if code := run([]string{"--engine", "ollama", "/no/such/file.pdf"}, &out, &errb); code != 1 {
		t.Errorf("missing source exit = %d, want 1", code)
	}
	if !strings.Contains(errb.String(), "not found") {
		t.Error("should report the missing source")
	}
}

func TestRunHeadlessViaRun(t *testing.T) {
	_, full := sourceFile(t, "paper.txt")
	t.Setenv("OLLAMA_HOST", "http://127.0.0.1:0")
	// run loads the real configuration, whose default drafts folder is the
	// user's own: without this, every test run left a failed-run log there.
	drafts := t.TempDir()
	t.Setenv("DRAFT_DRAFTS_DIR", drafts)
	var out, errb strings.Builder
	// --print with a forced, unreachable ollama exits non-zero after failing.
	if code := run([]string{"--print", "--engine", "ollama", full}, &out, &errb); code != 1 {
		t.Errorf("headless failure exit = %d, want 1", code)
	}
	if logs, _ := filepath.Glob(filepath.Join(drafts, "*", "*-failed-run.jsonl")); len(logs) != 1 {
		t.Errorf("failed-run logs under the test's drafts folder: %v, want one", logs)
	}
}

func TestResolveSourceTildeRoot(t *testing.T) {
	cfg, _ := sourceFile(t, "x.txt")
	if _, err := resolveSource(cfg, "~"); err != nil {
		t.Errorf("~ should resolve to home: %v", err)
	}
}

func TestBuildJobsReview(t *testing.T) {
	cfg, _ := sourceFile(t, "paper.txt")
	draft := filepath.Join(t.TempDir(), "existing.md")
	if err := os.WriteFile(draft, []byte("# X\n\n## S\n\nbody"), 0o644); err != nil {
		t.Fatal(err)
	}
	jobs, err := buildJobs(cfg, []string{"paper.txt"}, draft)
	if err != nil || len(jobs) != 1 || jobs[0].ReviewPath == "" {
		t.Fatalf("review job build failed: %v %+v", err, jobs)
	}
	if _, err := buildJobs(cfg, nil, draft); err == nil {
		t.Error("--review with no sources should error")
	}
	if _, err := buildJobs(cfg, []string{"paper.txt"}, "/no/such.md"); err == nil {
		t.Error("--review with a missing draft should error")
	}
}

func TestUsageIsBranded(t *testing.T) {
	var b strings.Builder
	usage(&b)
	out := b.String()

	// The command's own surface carries the same identity as the dashboard.
	for _, want := range []string{"⣰⣿", brand.Wordmark, "From paper to post. Grounded."} {
		if !strings.Contains(out, want) {
			t.Errorf("usage is missing branding %q", want)
		}
	}
	// And it documents every flag the binary actually accepts.
	for _, want := range []string{"--frontmatter", "--combine", "DRAFT_SITE_"} {
		if !strings.Contains(out, want) {
			t.Errorf("usage does not document %q", want)
		}
	}
}

func TestUsageLogoDisabledByEnv(t *testing.T) {
	t.Setenv("DRAFT_SHOW_LOGO", "0")
	var b strings.Builder
	usage(&b)
	if out := b.String(); strings.Contains(out, "⣰⣿") {
		t.Error("DRAFT_SHOW_LOGO=0 should suppress the logo in usage")
	} else if !strings.Contains(out, "USAGE") {
		t.Error("usage text must still render without the logo")
	}
}

func TestRunFrontmatterFlagConflicts(t *testing.T) {
	dir := t.TempDir()
	draftPath := filepath.Join(dir, "2026-07-27-conflict.md")
	if err := os.WriteFile(draftPath, []byte("# T\n\nBody.\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	var out, errb strings.Builder
	if code := run([]string{"--frontmatter", draftPath, "--review", draftPath}, &out, &errb); code != 2 {
		t.Errorf("--frontmatter with --review should exit 2, got %d", code)
	}
	errb.Reset()
	if code := run([]string{"--frontmatter", draftPath, "source.txt"}, &out, &errb); code != 2 {
		t.Errorf("--frontmatter with positional args should exit 2, got %d", code)
	}
}

func TestRunFrontmatterFlag(t *testing.T) {
	dir := t.TempDir()
	draftPath := filepath.Join(dir, "2026-07-26-test-article.md")
	content := "# Test Article\n\n**Test Subtitle**\n\nProse content for test.\n"
	if err := os.WriteFile(draftPath, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	var out, errb strings.Builder
	code := run([]string{"--frontmatter", draftPath}, &out, &errb)
	if code != 0 {
		t.Fatalf("frontmatter flag failed with code %d: %s", code, errb.String())
	}

	if !strings.Contains(out.String(), "Frontmatter regenerated successfully") {
		t.Errorf("unexpected output: %s", out.String())
	}

	bodyFile := filepath.Join(dir, "2026-07-26-test-article-body.md")
	fmFile := filepath.Join(dir, "2026-07-26-test-article-frontmatter.yaml")
	finalFile := filepath.Join(dir, "2026-07-26-test-article-final.md")

	if _, err := os.Stat(bodyFile); err != nil {
		t.Errorf("body file missing: %v", err)
	}
	if _, err := os.Stat(fmFile); err != nil {
		t.Errorf("frontmatter file missing: %v", err)
	}
	if _, err := os.Stat(finalFile); err != nil {
		t.Errorf("final file missing: %v", err)
	}
}

func TestVersionDerivedFromBuildInfo(t *testing.T) {
	// The version must not be a hand-maintained literal: it is released from a
	// tag, and a second source of truth is what let v0.0.22 ship mislabelled.
	if version == "" {
		t.Fatal("version is empty")
	}
	// A go-install build reports the module version; a plain `go build` or
	// `go test` has none, and must fall back to a readable placeholder rather
	// than a stale hardcoded number.
	if version != "dev" && !strings.HasPrefix(version, "v") && !strings.HasPrefix(version, "0.") {
		t.Errorf("unexpected version form %q", version)
	}
}

// An article can hold a false statement no check catches, so every sentence
// that rests on no claim is listed, and never on stdout, which scripts read.
func TestUnsupportedSentencesAreListed(t *testing.T) {
	for name, run := range map[string]func(context.Context, config.Config, *pipeline.Runner, []pipeline.Job, io.Writer, io.Writer) int{
		"text": runHeadless, "json": runHeadlessJSON,
	} {
		cfg, full := sourceFile(t, "paper.txt")
		var out, errOut strings.Builder
		run(context.Background(), cfg, pipeline.NewRunner(cfg, []engine.Engine{stubEngine{}}, nil), []pipeline.Job{{Sources: []string{full}}}, &out, &errOut)
		if !strings.Contains(errOut.String(), "\n  ? ") {
			t.Errorf("%s: no sentence listed in %q", name, errOut.String())
		}
		if strings.Contains(out.String(), "  ? ") {
			t.Errorf("%s: a sentence was listed on stdout", name)
		}
	}
}

func TestRunHeadlessJSON(t *testing.T) {
	cfg, full := sourceFile(t, "paper.txt")
	jobs := []pipeline.Job{{Sources: []string{full}}}
	var out strings.Builder
	if failures := runHeadlessJSON(context.Background(), cfg, pipeline.NewRunner(cfg, []engine.Engine{stubEngine{}}, nil), jobs, &out, io.Discard); failures != 0 {
		t.Fatalf("expected success, got %d failures", failures)
	}
	// One JSON object per line, machine-readable.
	var rec struct {
		Source, Output, Engine, Mode string
		Words                        int
		OK                           bool
	}
	line := strings.TrimSpace(out.String())
	if err := json.Unmarshal([]byte(line), &rec); err != nil {
		t.Fatalf("output is not valid JSON: %v\n%s", err, line)
	}
	if !rec.OK || rec.Words == 0 || rec.Engine == "" || !strings.HasSuffix(rec.Output, "-final.md") {
		t.Errorf("unexpected record: %+v", rec)
	}
}

func TestPrintPlanReportsResumableLedger(t *testing.T) {
	var out strings.Builder
	printPlan(&out, config.Config{}, pipeline.DryRunReport{
		Sources:     []string{"paper.md"},
		LedgerFound: true,
		EstCalls:    1,
		Engines:     map[engine.Kind]string{},
	})
	if !strings.Contains(out.String(), "extraction resumable") {
		t.Fatalf("resumable ledger was not reported: %s", out.String())
	}
}

func TestRunDryRunLabelsMultipleJobs(t *testing.T) {
	cfg, first := sourceFile(t, "first.txt")
	second := filepath.Join(cfg.SourcesDir, "second.txt")
	if err := os.WriteFile(second, []byte("More research with a score of 0.7."), 0o644); err != nil {
		t.Fatal(err)
	}
	jobs := []pipeline.Job{{Sources: []string{first}}, {Sources: []string{second}}}
	var out strings.Builder
	r := pipeline.NewRunner(cfg, []engine.Engine{stubEngine{}}, nil)
	if failures := runDryRun(context.Background(), cfg, r, jobs, &out, io.Discard); failures != 0 {
		t.Fatalf("runDryRun returned %d failures", failures)
	}
	if !strings.Contains(out.String(), "[1/2]") || !strings.Contains(out.String(), "[2/2]") {
		t.Fatalf("multi-job labels missing: %s", out.String())
	}
}

func TestEveryCompletionScriptNamesTheFlags(t *testing.T) {
	for _, shell := range []string{"bash", "zsh", "fish"} {
		var out strings.Builder
		if code := run([]string{"--completion", shell}, &out, io.Discard); code != 0 {
			t.Errorf("--completion %s exited %d", shell, code)
		}
		// fish spells long options as "-l frontmatter", bash/zsh as "--frontmatter".
		if !strings.Contains(out.String(), "frontmatter") || !strings.Contains(out.String(), "draft") {
			t.Errorf("%s completion does not mention the flags", shell)
		}
	}
	var errb strings.Builder
	if code := run([]string{"--completion", "nonsense"}, io.Discard, &errb); code != 2 {
		t.Error("an unknown shell should exit 2")
	}
}

func TestBuildVersionFallback(t *testing.T) {
	// Under `go test` the module has no released version, so the fallback
	// must be a readable placeholder rather than an empty string.
	if got := buildVersion(); got == "" {
		t.Error("buildVersion must never return an empty string")
	}
}

func TestBuildVersionFromModuleMetadata(t *testing.T) {
	orig := readBuildInfo
	defer func() { readBuildInfo = orig }()
	readBuildInfo = func() (*debug.BuildInfo, bool) {
		return &debug.BuildInfo{Main: debug.Module{Version: "v1.2.3"}}, true
	}
	if got := buildVersion(); got != "1.2.3" {
		t.Fatalf("build version = %q", got)
	}
}

func TestResolveVersionPrefersLinkerValue(t *testing.T) {
	readCalls := 0
	orig := readBuildInfo
	defer func() { readBuildInfo = orig }()
	readBuildInfo = func() (*debug.BuildInfo, bool) {
		readCalls++
		return &debug.BuildInfo{Main: debug.Module{Version: "v9.9.9"}}, true
	}

	if got := resolveVersion("0.0.32"); got != "0.0.32" {
		t.Fatalf("resolved linker version = %q", got)
	}
	if readCalls != 0 {
		t.Fatalf("build info read %d times for linker version", readCalls)
	}
	if got := resolveVersion("dev"); got != "9.9.9" {
		t.Fatalf("resolved development version = %q", got)
	}
}

func TestRunTUIDispatch(t *testing.T) {
	orig := runTeaProgram
	defer func() { runTeaProgram = orig }()
	_, full := sourceFile(t, "paper.txt")

	calls := 0
	runTeaProgram = func(tea.Model, ...tea.ProgramOption) (tea.Model, error) {
		calls++
		return nil, nil
	}
	if code := run([]string{full}, io.Discard, io.Discard); code != 0 || calls != 1 {
		t.Fatalf("successful TUI dispatch = code %d, calls %d", code, calls)
	}

	runTeaProgram = func(tea.Model, ...tea.ProgramOption) (tea.Model, error) {
		return nil, errors.New("terminal failed")
	}
	var stderr strings.Builder
	if code := run([]string{"--engine", "ollama", full}, io.Discard, &stderr); code != 1 || !strings.Contains(stderr.String(), "terminal failed") {
		t.Fatalf("failed TUI dispatch = code %d, stderr %q", code, stderr.String())
	}
}

func TestRunDryRunSuccessAndFailure(t *testing.T) {
	_, source := sourceFile(t, "paper.txt")
	var out, stderr strings.Builder
	if code := run([]string{"--dry-run", "--engine", "ollama", source}, &out, &stderr); code != 0 || !strings.Contains(out.String(), "Plan") {
		t.Fatalf("dry run = code %d, out %q, err %q", code, out.String(), stderr.String())
	}

	bad := filepath.Join(t.TempDir(), "source.bin")
	if err := os.WriteFile(bad, []byte("unsupported"), 0o644); err != nil {
		t.Fatal(err)
	}
	stderr.Reset()
	if code := run([]string{"--dry-run", "--engine", "ollama", bad}, io.Discard, &stderr); code != 1 {
		t.Fatalf("invalid dry run = code %d, err %q", code, stderr.String())
	}
}

func TestRunFrontmatterMissingFile(t *testing.T) {
	var stderr strings.Builder
	if code := run([]string{"--frontmatter", filepath.Join(t.TempDir(), "missing.md")}, io.Discard, &stderr); code != 1 {
		t.Fatalf("missing frontmatter file = code %d, err %q", code, stderr.String())
	}
}

func TestMaxGivesTheLargerNumber(t *testing.T) {
	if max(3, 7) != 7 || max(7, 3) != 7 || max(4, 4) != 4 {
		t.Error("max is wrong")
	}
}

func TestRunHeadlessJSONReportsFailure(t *testing.T) {
	cfg, full := sourceFile(t, "paper.txt")
	jobs := []pipeline.Job{{Sources: []string{full}}}
	// An ollama-only chain with no server: the job must fail, and the JSON
	// record must say so rather than claiming success.
	chain := engine.Chain(config.Config{Engine: config.EngineOllama, OllamaHost: "http://127.0.0.1:0"})
	var out strings.Builder
	if failures := runHeadlessJSON(context.Background(), cfg, pipeline.NewRunner(cfg, chain, nil), jobs, &out, io.Discard); failures == 0 {
		t.Fatal("expected a failure with no reachable engine")
	}
	var rec struct {
		OK    bool   `json:"ok"`
		Error string `json:"error"`
	}
	if err := json.Unmarshal([]byte(strings.TrimSpace(out.String())), &rec); err != nil {
		t.Fatalf("failure output is not valid JSON: %v", err)
	}
	if rec.OK || rec.Error == "" {
		t.Errorf("a failed job must report ok=false with an error: %+v", rec)
	}
}

func TestRunJSONFlagViaRun(t *testing.T) {
	cfg, full := sourceFile(t, "paper.txt")
	t.Setenv("OLLAMA_HOST", "http://127.0.0.1:0")
	// A failed run leaves its log where drafts go, which must not be the
	// drafts of whoever runs the tests.
	t.Setenv("DRAFT_DRAFTS_DIR", cfg.DraftsDir)
	var out, errb strings.Builder
	if code := run([]string{"--json", "--engine", "ollama", full}, &out, &errb); code != 1 {
		t.Errorf("--json failure exit = %d, want 1", code)
	}
	if logs, err := filepath.Glob(filepath.Join(cfg.DraftsDir, "*", "*-failed-run.jsonl")); err != nil || len(logs) != 1 {
		t.Errorf("failed-run logs in the test's folder: %q, %v", logs, err)
	}
	if !strings.Contains(out.String(), `"ok":false`) {
		t.Errorf("--json should emit a record even on failure: %q", out.String())
	}
}

func TestRunClearCache(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("DRAFT_CACHE_DIR", dir)
	// A shard with an entry in it, which Clear must remove.
	shard := filepath.Join(dir, "ab")
	if err := os.MkdirAll(shard, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(shard, "abc.json"), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}

	var out, errb strings.Builder
	if code := run([]string{"--clear-cache"}, &out, &errb); code != 0 {
		t.Fatalf("exit code %d, stderr %q", code, errb.String())
	}
	if !strings.Contains(out.String(), "cleared") {
		t.Errorf("stdout = %q", out.String())
	}
	if _, err := os.Stat(shard); !os.IsNotExist(err) {
		t.Error("--clear-cache left the shard behind")
	}
}

func TestRunClearCacheReportsFailure(t *testing.T) {
	orig := clearExtractCache
	clearExtractCache = func(string) error { return errors.New("permission denied") }
	defer func() { clearExtractCache = orig }()

	t.Setenv("DRAFT_CACHE_DIR", t.TempDir())

	var out, errb strings.Builder
	if code := run([]string{"--clear-cache"}, &out, &errb); code != 1 {
		t.Fatalf("exit code %d, want 1 (stderr %q)", code, errb.String())
	}
	if !strings.Contains(errb.String(), "draft:") {
		t.Errorf("stderr = %q", errb.String())
	}
}

// --clear-cache must clear the configured location even alongside --no-cache,
// which blanks CacheDir for the run.
func TestRunClearCacheIgnoresNoCache(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("DRAFT_CACHE_DIR", dir)
	shard := filepath.Join(dir, "cd")
	if err := os.MkdirAll(shard, 0o700); err != nil {
		t.Fatal(err)
	}
	var out, errb strings.Builder
	if code := run([]string{"--clear-cache", "--no-cache"}, &out, &errb); code != 0 {
		t.Fatalf("exit code %d, stderr %q", code, errb.String())
	}
	if _, err := os.Stat(shard); !os.IsNotExist(err) {
		t.Error("--clear-cache --no-cache did not clear the configured directory")
	}
}

// A tool that sells authenticity should be able to answer "what made this?"
// without the asker having to trust the answer.
func TestJSONCarriesASchemaAndRunManifest(t *testing.T) {
	cfg, full := sourceFile(t, "paper.txt")
	jobs := []pipeline.Job{{Sources: []string{full}}}
	var out strings.Builder
	if failures := runHeadlessJSON(context.Background(), cfg, pipeline.NewRunner(cfg, []engine.Engine{stubEngine{}}, nil), jobs, &out, io.Discard); failures != 0 {
		t.Fatalf("%d failures", failures)
	}

	var rec jobRecord
	if err := json.Unmarshal([]byte(strings.TrimSpace(out.String())), &rec); err != nil {
		t.Fatalf("output is not JSON: %v\n%s", err, out.String())
	}
	if rec.Schema != jobRecordSchema {
		t.Errorf("schema = %d, want %d", rec.Schema, jobRecordSchema)
	}
	if rec.Manifest == nil {
		t.Fatal("no manifest on a successful job")
	}
	if rec.Manifest.DraftVersion == "" {
		t.Error("manifest has no draft version")
	}
	if rec.Manifest.PromptVersion == "" {
		t.Error("manifest has no prompt version")
	}
	if rec.Manifest.LedgerSHA256 == "" {
		t.Error("manifest has no ledger digest")
	}
	if len(rec.Manifest.Sources) != 1 {
		t.Fatalf("manifest lists %d source(s), want 1", len(rec.Manifest.Sources))
	}
	src := rec.Manifest.Sources[0]
	if src.Path != full {
		t.Errorf("manifest source path = %q, want %q", src.Path, full)
	}
	// The digest must be of the bytes that actually went in.
	data, err := os.ReadFile(full)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(data)
	if src.SHA256 != hex.EncodeToString(sum[:]) {
		t.Errorf("manifest digest %q does not match the source file", src.SHA256)
	}
}

// A misspelled reader is a clean exit, not a silent fall-back to plain text.
func TestUnknownReaderIsRejected(t *testing.T) {
	var out, errb strings.Builder
	if code := run([]string{"--reader", "marker", "--engine", "ollama", "x.pdf"}, &out, &errb); code != 2 {
		t.Fatalf("exit %d, stderr: %s", code, errb.String())
	}
	if !strings.Contains(errb.String(), `unknown reader "marker"`) {
		t.Errorf("stderr should name the reader: %s", errb.String())
	}
}

// --verify with --json goes to the JSON report, the one --verify path run
// itself did not exercise.
func TestRunVerifyJSONViaRun(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing-final.md")
	var wantOut, wantErr, out, errb strings.Builder
	want := runVerifyJSON(missing, verifyOptions{}, &wantOut, &wantErr)
	if code := run([]string{"--verify", missing, "--json"}, &out, &errb); code != want {
		t.Errorf("--verify --json exit = %d, want %d", code, want)
	}
	if out.String() != wantOut.String() || errb.String() != wantErr.String() {
		t.Errorf("--verify --json output differs from runVerifyJSON:\n%q\n%q", out.String(), wantOut.String())
	}
	if want != 1 || errb.Len() == 0 {
		t.Errorf("a missing set must exit 1 with a reason on stderr: %d %q", want, errb.String())
	}
}

// --frontmatter stamps the identity from the [site] section of the config
// file, not a built-in one.
func TestRunFrontmatterUsesTheConfiguredSite(t *testing.T) {
	dir := t.TempDir()
	cfgFile := filepath.Join(dir, "draft.toml")
	if err := os.WriteFile(cfgFile, []byte("[site]\nbase-url = \"https://example.org\"\nname = \"Ada Example\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DRAFT_CONFIG", cfgFile)
	t.Setenv("DRAFT_SITE_BASE_URL", "")
	t.Setenv("DRAFT_SITE_NAME", "")
	draftPath := filepath.Join(dir, "2026-07-26-test-article.md")
	if err := os.WriteFile(draftPath, []byte("# Test Article\n\nProse content for test.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errb strings.Builder
	if code := run([]string{"--frontmatter", draftPath}, &out, &errb); code != 0 {
		t.Fatalf("exit %d: %s", code, errb.String())
	}
	fm, err := os.ReadFile(filepath.Join(dir, "2026-07-26-test-article-frontmatter.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`permalink: "https://example.org/2026-07-26-test-article"`, `name: "Ada Example"`} {
		if !strings.Contains(string(fm), want) {
			t.Errorf("frontmatter lacks %q:\n%s", want, fm)
		}
	}
}

// --trust-config is the only way a draft.toml in the working directory takes
// effect: before it the file is ignored, after it the file applies.
func TestRunTrustConfigMakesTheProjectConfigApply(t *testing.T) {
	t.Setenv("DRAFT_CONFIG", "")
	t.Setenv("DRAFT_NO_CONFIG", "")
	t.Setenv("DRAFT_READER", "")
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	proj := t.TempDir()
	t.Chdir(proj)

	var out, errb strings.Builder
	if code := run([]string{"--trust-config"}, &out, &errb); code != 1 || !strings.Contains(errb.String(), "trust config") {
		t.Errorf("with no draft.toml: exit %d, stderr %q; want 1 and an error", code, errb.String())
	}

	if err := os.WriteFile(filepath.Join(proj, "draft.toml"), []byte("reader = \"docling\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if r := config.Load(config.Flags{}).Reader; r == "docling" {
		t.Fatal("an untrusted draft.toml was applied")
	}
	out.Reset()
	if code := run([]string{"--trust-config"}, &out, &errb); code != 0 || !strings.Contains(out.String(), filepath.Join(proj, "draft.toml")) {
		t.Fatalf("exit %d, stdout %q", code, out.String())
	}
	if r := config.Load(config.Flags{}).Reader; r != "docling" {
		t.Errorf("reader = %q after trusting, want docling", r)
	}
}

// A run stopped by its context, as the memory guard stops one, can end
// without a final event: emit drops events once the context is done. With
// --print that was counted as a success and exited 0 (2026-12-22); a job
// that ends without a draft is a failure, reported with why it stopped.
func TestRunHeadlessCountsAStoppedRunAsAFailure(t *testing.T) {
	cfg, full := sourceFile(t, "paper.txt")
	jobs := []pipeline.Job{{Sources: []string{full}}}
	ctx, cancel := context.WithCancelCause(context.Background())
	cancel(errors.New("memory guard: past the budget"))
	var errOut strings.Builder
	if got := runHeadless(ctx, cfg, pipeline.NewRunner(cfg, []engine.Engine{stubEngine{}}, nil), jobs, io.Discard, &errOut); got != 1 {
		t.Errorf("failures = %d, want 1", got)
	}
	if !strings.Contains(errOut.String(), "memory guard: past the budget") {
		t.Errorf("stderr lacks the cause: %q", errOut.String())
	}
	var out strings.Builder
	if runHeadlessJSON(ctx, cfg, pipeline.NewRunner(cfg, []engine.Engine{stubEngine{}}, nil), jobs, &out, io.Discard) != 1 || !strings.Contains(out.String(), "memory guard") {
		t.Errorf("the JSON record lacks the cause: %s", out.String())
	}
}

// The run that sends nothing at all, which emit's choice between sending
// and a done context makes possible, is still reported and still failed.
func TestAJobThatEndsSilentlyIsReportedAsStopped(t *testing.T) {
	ctx, cancel := context.WithCancelCause(context.Background())
	cancel(errors.New("memory guard: past the budget"))
	events := make(chan pipeline.Event)
	close(events)
	var errOut strings.Builder
	if printEvents(ctx, events, io.Discard, &errOut) {
		t.Error("a job without a draft reported success")
	}
	if want := "the run ended without a draft: memory guard: past the budget"; !strings.Contains(errOut.String(), want) {
		t.Errorf("stderr %q lacks %q", errOut.String(), want)
	}
}
