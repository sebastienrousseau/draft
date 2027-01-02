// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package config

import (
	"errors"
	"github.com/sebastienrousseau/draft/rules"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// withHome pins the home directory for one test, restoring the real resolver
// afterwards so the tests stay independent of the machine they run on.
func withHome(t *testing.T, home string) {
	t.Helper()
	orig := userHomeDir
	userHomeDir = func() (string, error) { return home, nil }
	t.Cleanup(func() { userHomeDir = orig })
	t.Setenv("DRAFT_DRAFTS_DIR", "")
	t.Setenv("DRAFT_SOURCES_DIR", "")
}

func TestLoadUsesTheDefaultsWithoutSettings(t *testing.T) {
	t.Setenv("DRAFT_ENGINE", "")
	t.Setenv("DRAFT_MODEL", "")
	c := Load(Flags{})
	if c.Engine != EngineAuto {
		t.Errorf("engine = %q, want auto", c.Engine)
	}
	if c.OllamaModel != DefaultOllamaModel {
		t.Errorf("ollama model = %q", c.OllamaModel)
	}
	if c.ContextLength != DefaultContextLen || c.PredictLength != DefaultPredictLen {
		t.Errorf("ctx/predict = %d/%d", c.ContextLength, c.PredictLength)
	}
	if c.SourcesDir == "" || c.DraftsDir == "" {
		t.Error("paths should be populated")
	}
}

func TestFlagsBeatEnv(t *testing.T) {
	t.Setenv("DRAFT_ENGINE", "ollama")
	t.Setenv("DRAFT_NUM_CTX", "4096")
	c := Load(Flags{Engine: "codex", ContextLength: 2048, Model: "opus", Merge: true, KeepArtifacts: true})
	if c.Engine != "codex" {
		t.Errorf("flag engine should win, got %q", c.Engine)
	}
	if c.ContextLength != 2048 {
		t.Errorf("flag ctx should win, got %d", c.ContextLength)
	}
	if c.Model != "opus" || !c.Merge || !c.KeepArtifacts {
		t.Errorf("flags not applied: %+v", c)
	}
}

func TestRemainingFlagsBeatEnvironment(t *testing.T) {
	t.Setenv("DRAFT_EXTRACT_ENGINE", "env-extract")
	t.Setenv("DRAFT_WRITE_ENGINE", "env-write")
	t.Setenv("DRAFT_NUM_PREDICT", "2048")
	c := Load(Flags{ExtractEngine: "flag-extract", WriteEngine: "flag-write", PredictLength: 4096})
	if c.ExtractEngine != "flag-extract" || c.WriteEngine != "flag-write" || c.PredictLength != 4096 {
		t.Fatalf("remaining flag precedence failed: %+v", c)
	}
}

// --num-ctx and --num-predict used to be applied unchecked while the matching
// variables were clamped, so a flag could ask Ollama for any allocation at all.
func TestNumericFlagsAreClamped(t *testing.T) {
	t.Setenv("DRAFT_NUM_CTX", "4096")
	t.Setenv("DRAFT_NUM_PREDICT", "")
	cases := []struct {
		name              string
		flags             Flags
		wantCtx, wantPred int
		wantWarn          string
	}{
		{"ctx too large", Flags{ContextLength: maxContextLen + 1}, 4096, DefaultPredictLen, "--num-ctx=1048577 is outside [512, 1048576]; using 4096"},
		{"ctx too small", Flags{ContextLength: 511}, 4096, DefaultPredictLen, "--num-ctx=511"},
		{"ctx negative", Flags{ContextLength: -1}, 4096, DefaultPredictLen, "--num-ctx=-1"},
		{"predict too large", Flags{PredictLength: maxPredictLen + 1}, 4096, DefaultPredictLen, "--num-predict=1048577 is outside [1024, 1048576]; using 6000"},
		{"predict too small", Flags{PredictLength: 1023}, 4096, DefaultPredictLen, "--num-predict=1023"},
		{"bounds accepted", Flags{ContextLength: 512, PredictLength: maxPredictLen}, 512, maxPredictLen, ""},
	}
	for _, tc := range cases {
		c := Load(tc.flags)
		if c.ContextLength != tc.wantCtx || c.PredictLength != tc.wantPred {
			t.Errorf("%s: ctx/predict = %d/%d, want %d/%d", tc.name, c.ContextLength, c.PredictLength, tc.wantCtx, tc.wantPred)
		}
		if tc.wantWarn != "" && !hasWarning(c, tc.wantWarn) {
			t.Errorf("%s: warnings %v lack %q", tc.name, c.Warnings, tc.wantWarn)
		}
		if tc.wantWarn == "" && hasWarning(c, "--num-") {
			t.Errorf("%s: unexpected warning %v", tc.name, c.Warnings)
		}
	}
}

func TestEnvBeatsDefault(t *testing.T) {
	t.Setenv("DRAFT_ENGINE", "grok")
	t.Setenv("DRAFT_MODEL", "custom-ollama")
	t.Setenv("DRAFT_CLAUDE_MODEL", "opus")
	c := Load(Flags{})
	if c.Engine != "grok" {
		t.Errorf("env engine = %q", c.Engine)
	}
	if c.OllamaModel != "custom-ollama" {
		t.Errorf("DRAFT_MODEL should set ollama model, got %q", c.OllamaModel)
	}
	if c.Model != "opus" {
		t.Errorf("DRAFT_CLAUDE_MODEL alias should set session model, got %q", c.Model)
	}
}

func TestEnvIntGuards(t *testing.T) {
	t.Setenv("DRAFT_NUM_CTX", "not-a-number")
	if c := Load(Flags{}); c.ContextLength != DefaultContextLen {
		t.Errorf("bad int should fall back to default, got %d", c.ContextLength)
	}
	t.Setenv("DRAFT_NUM_CTX", "10") // below the minimum
	if c := Load(Flags{}); c.ContextLength != DefaultContextLen {
		t.Errorf("sub-minimum int should fall back, got %d", c.ContextLength)
	}
}

func TestSessionModelPrecedence(t *testing.T) {
	t.Setenv("DRAFT_MODEL_SESSION", "sonnet")
	t.Setenv("DRAFT_CLAUDE_MODEL", "opus")
	if c := Load(Flags{}); c.Model != "sonnet" {
		t.Errorf("DRAFT_MODEL_SESSION should win over the alias, got %q", c.Model)
	}
}

// draft hardcoded both trees under the home directory with no flag and no
// variable, which made it unusable from CI, from a container, or as a library
// whose caller chooses where output goes.
func TestDirectoriesAreConfigurable(t *testing.T) {
	t.Run("defaults under home", func(t *testing.T) {
		home := t.TempDir()
		withHome(t, home)
		c := Load(Flags{})
		if want := filepath.Join(home, "Drop", "Drafts"); c.DraftsDir != want {
			t.Errorf("DraftsDir = %q, want %q", c.DraftsDir, want)
		}
		if want := filepath.Join(home, "Drop", "Drafts", "Sources"); c.SourcesDir != want {
			t.Errorf("SourcesDir = %q, want %q", c.SourcesDir, want)
		}
	})

	// Absolute paths are built from t.TempDir rather than written as POSIX
	// literals: filepath.Abs("/tmp/out") is "D:\\tmp\\out" on Windows, so a
	// hardcoded "/tmp/out" asserts something only true on Unix.
	t.Run("environment overrides", func(t *testing.T) {
		home := t.TempDir()
		withHome(t, home)
		out, src := filepath.Join(t.TempDir(), "out"), filepath.Join(t.TempDir(), "src")
		t.Setenv("DRAFT_DRAFTS_DIR", out)
		t.Setenv("DRAFT_SOURCES_DIR", src)
		c := Load(Flags{})
		if c.DraftsDir != out {
			t.Errorf("DraftsDir = %q, want %q", c.DraftsDir, out)
		}
		if c.SourcesDir != src {
			t.Errorf("SourcesDir = %q, want %q", c.SourcesDir, src)
		}
	})

	t.Run("flags beat the environment", func(t *testing.T) {
		home := t.TempDir()
		withHome(t, home)
		out, src := filepath.Join(t.TempDir(), "out"), filepath.Join(t.TempDir(), "src")
		t.Setenv("DRAFT_DRAFTS_DIR", filepath.Join(t.TempDir(), "env"))
		c := Load(Flags{DraftsDir: out, SourcesDir: src})
		if c.DraftsDir != out {
			t.Errorf("DraftsDir = %q, want %q", c.DraftsDir, out)
		}
		if c.SourcesDir != src {
			t.Errorf("SourcesDir = %q, want %q", c.SourcesDir, src)
		}
	})

	t.Run("tilde expands", func(t *testing.T) {
		home := t.TempDir()
		withHome(t, home)
		c := Load(Flags{DraftsDir: "~/elsewhere", SourcesDir: "~"})
		if want := filepath.Join(home, "elsewhere"); c.DraftsDir != want {
			t.Errorf("DraftsDir = %q, want %q", c.DraftsDir, want)
		}
		if c.SourcesDir != home {
			t.Errorf("SourcesDir = %q, want %q", c.SourcesDir, home)
		}
	})

	// A relative Drafts directory writes into whatever directory the process
	// happened to start in — the silent-misplacement bug resolveHome exists to
	// prevent.
	t.Run("relative becomes absolute", func(t *testing.T) {
		home := t.TempDir()
		withHome(t, home)
		c := Load(Flags{DraftsDir: "drafts"})
		if !filepath.IsAbs(c.DraftsDir) {
			t.Errorf("DraftsDir = %q, want an absolute path", c.DraftsDir)
		}
	})
}

// filepath.Abs fails only when the working directory cannot be read. Keep the
// value rather than dropping it, and say so.
func TestAbsDirReportsAnUnresolvablePath(t *testing.T) {
	orig := absPath
	absPath = func(string) (string, error) { return "", errors.New("no cwd") }
	defer func() { absPath = orig }()

	home := t.TempDir()
	withHome(t, home)
	c := Load(Flags{DraftsDir: "relative"})
	if c.DraftsDir != "relative" {
		t.Errorf("DraftsDir = %q, want the unresolved value kept", c.DraftsDir)
	}
	var warned bool
	for _, w := range c.Warnings {
		if strings.Contains(w, "--out") {
			warned = true
		}
	}
	if !warned {
		t.Errorf("expected a warning naming the setting, got %v", c.Warnings)
	}
}

func TestStrictNumbersOptIn(t *testing.T) {
	home := t.TempDir()
	withHome(t, home)
	if Load(Flags{}).StrictNumbers {
		t.Error("StrictNumbers should be off by default")
	}
	if !Load(Flags{StrictNumbers: true}).StrictNumbers {
		t.Error("the flag should enable it")
	}
	for _, v := range []string{"1", "true", "TRUE", "yes", "on"} {
		t.Setenv("DRAFT_STRICT_NUMBERS", v)
		if !Load(Flags{}).StrictNumbers {
			t.Errorf("DRAFT_STRICT_NUMBERS=%q should enable it", v)
		}
	}
	// A mistyped opt-in must not stop a run.
	for _, v := range []string{"", "0", "off", "nope"} {
		t.Setenv("DRAFT_STRICT_NUMBERS", v)
		if Load(Flags{}).StrictNumbers {
			t.Errorf("DRAFT_STRICT_NUMBERS=%q should not enable it", v)
		}
	}
}

func TestReaderFromEnvironmentAndFlag(t *testing.T) {
	t.Setenv("DRAFT_READER", "")
	if c := Load(Flags{}); c.Reader != DefaultReader {
		t.Errorf("default reader = %q, want %q", c.Reader, DefaultReader)
	}
	t.Setenv("DRAFT_READER", "docling")
	if c := Load(Flags{}); c.Reader != "docling" {
		t.Errorf("env reader = %q", c.Reader)
	}
	if c := Load(Flags{Reader: "pdftotext"}); c.Reader != "pdftotext" {
		t.Errorf("flag reader should win, got %q", c.Reader)
	}
}

func TestStyleFromFileAndEnv(t *testing.T) {
	withHome(t, t.TempDir())
	// Default: the house style.
	t.Setenv("DRAFT_STYLE", "")
	if c := Load(Flags{}); c.Style.MaxWords != rules.MaxWords || c.StylePath != "" {
		t.Errorf("default style = %+v path %q", c.Style, c.StylePath)
	}
	// A file via the flag wins and is recorded.
	dir := t.TempDir()
	good := filepath.Join(dir, "s.json")
	if err := os.WriteFile(good, []byte(`{"max_words": 1500}`), 0o644); err != nil {
		t.Fatal(err)
	}
	c := Load(Flags{Style: good})
	if c.Style.MaxWords != 1500 || c.StylePath != good {
		t.Errorf("flag style = %+v path %q", c.Style, c.StylePath)
	}
	// DRAFT_STYLE is used when the flag is empty.
	t.Setenv("DRAFT_STYLE", good)
	if c := Load(Flags{}); c.Style.MaxWords != 1500 {
		t.Errorf("env style = %+v", c.Style)
	}
	// An invalid file warns and falls back to the default, never fatal.
	bad := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(bad, []byte(`{"max_words": 1}`), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DRAFT_STYLE", "")
	c = Load(Flags{Style: bad})
	if c.Style.MaxWords != rules.MaxWords || c.StylePath != "" {
		t.Errorf("an invalid style must fall back to the default, got %+v", c.Style)
	}
	if len(c.Warnings) == 0 {
		t.Error("an invalid style should warn")
	}
}
