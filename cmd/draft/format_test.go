// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/pipeline"
	"github.com/sebastienrousseau/draft/provenance"
)

func TestFormatFlagIsCheckedBeforeAnythingRuns(t *testing.T) {
	for _, args := range [][]string{
		{"--format", "rtf", "/no/such/file.pdf"},
		{"--format", "pdf", "--review", "/no/such/draft.md", "/no/such/file.pdf"},
		{"--format", "latex", "--review", "/no/such/draft.md", "/no/such/file.pdf"},
	} {
		var out, errb strings.Builder
		if code := run(args, &out, &errb); code != 2 || !strings.Contains(errb.String(), "draft: --format:") {
			t.Errorf("%v: exit %d, stderr %q", args, code, errb.String())
		}
	}
	var out, errb strings.Builder
	if code := run([]string{"--format", "latex", "--venue", "nonexistent", "/no/such/file.pdf"}, &out, &errb); code != 2 || !strings.Contains(errb.String(), "draft: --venue:") {
		t.Errorf("bad venue: exit %d, stderr %q", code, errb.String())
	}
}

func TestFormatsReachEveryJob(t *testing.T) {
	jobs := []pipeline.Job{{Sources: []string{"a"}}, {Sources: []string{"b"}}}
	formats, latexOut, err := parseFormatFlag(options{format: "pdf,html,latex,"})
	if err != nil || !latexOut {
		t.Fatalf("parseFormatFlag: %v, latex=%v, err=%v", formats, latexOut, err)
	}
	applyFormats(jobs, formats)
	if got := fmt.Sprint(jobs[0].Formats, jobs[1].Formats); got != "[pdf html] [pdf html]" {
		t.Errorf("got %s", got)
	}
}

// A new draft gets a PDF without being asked; --format chooses otherwise,
// and "none" leaves the Markdown alone. A review writes no new article.
func TestADraftGetsAPDFUnlessAskedOtherwise(t *testing.T) {
	for _, c := range []struct {
		o         options
		want      string
		wantLatex bool
	}{
		{options{}, "[pdf]", false},
		{options{format: " "}, "[pdf]", false},
		{options{format: "none"}, "[]", false},
		{options{format: "html"}, "[html]", false},
		{options{format: "latex"}, "[]", true},
		{options{format: "pdf,tex"}, "[pdf]", true},
		{options{reviewPath: "draft.md"}, "[]", false},
	} {
		got, latexOut, err := parseFormatFlag(c.o)
		if err != nil || fmt.Sprint(got) != c.want || latexOut != c.wantLatex {
			t.Errorf("%+v: got %v (latex=%v), %v; want %s (latex=%v)", c.o, got, latexOut, err, c.want, c.wantLatex)
		}
	}
}

// pdfSet writes an article with its PDF and returns both paths.
func pdfSet(t *testing.T) (final, pdf string) {
	t.Helper()
	cfg, src := sourceFile(t, "paper.txt")
	runner := pipeline.NewRunner(cfg, []engine.Engine{stubEngine{}}, nil)
	jobs := []pipeline.Job{{Sources: []string{src}}}
	applyFormats(jobs, defaultFormats())
	var out strings.Builder
	if failures := runHeadless(context.Background(), cfg, runner, jobs, &out, io.Discard); failures != 0 {
		t.Fatal("no article")
	}
	final = strings.TrimSpace(out.String())
	return final, strings.TrimSuffix(final, ".md") + ".pdf"
}

// The manifest names the PDF by its first date, and a moved article's PDF
// is still the one draft wrote.
func TestAMovedArticlesPDFStillVerifies(t *testing.T) {
	final, _ := pdfSet(t)
	var out, errb strings.Builder
	if code := run([]string{"reschedule", final, "--to", "2026-08-10"}, &out, &errb); code != 0 {
		t.Fatalf("reschedule: %d %s", code, errb.String())
	}
	pdf := strings.TrimSuffix(strings.TrimSpace(out.String()), ".md") + ".pdf"
	out.Reset()
	if code := run([]string{"--verify", pdf}, &out, &errb); code != 0 || !strings.Contains(out.String(), "matches the one draft wrote") {
		t.Errorf("verify: %d %s%s", code, out.String(), errb.String())
	}
}

// Regenerating the final article does not rewrite the PDF, which the
// manifest is bound to, so an edit leaves an old PDF beside a new article.
func TestAnEditedArticleNamesTheFilesLeftBehind(t *testing.T) {
	final, pdf := pdfSet(t)
	stem := strings.TrimSuffix(filepath.Base(final), "-final.md")
	body := filepath.Join(filepath.Dir(filepath.Dir(final)), "source", stem+"-body.md")
	frontmatterRun := func() string {
		var out, errb strings.Builder
		if code := run([]string{"--frontmatter", body}, &out, &errb); code != 0 {
			t.Fatalf("frontmatter: %d %s", code, errb.String())
		}
		return out.String()
	}
	if got := frontmatterRun(); strings.Contains(got, "Not updated") {
		t.Errorf("nothing was edited:\n%s", got)
	}
	text, err := os.ReadFile(body)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(body, append(text, "\nOne more line.\n"...), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := frontmatterRun(); strings.Count(got, "Not updated") != 1 || !strings.Contains(got, pdf) {
		t.Errorf("the old PDF is not named:\n%s", got)
	}
}

// A correction rewrites the renditions the manifest records, and still
// knows them once the article has moved to another day.
func TestACorrectionKnowsAMovedArticlesPDF(t *testing.T) {
	set := &correctionSet{stem: "2026-08-10-title"}
	set.grounding.Renditions = []provenance.Rendition{{Format: "pdf", Path: "2026-07-29-title-final.pdf"}}
	if known, err := set.recordedRenditions(); err != nil || len(known) != 1 {
		t.Errorf("moved: %v, %v", known, err)
	}
	set.grounding.Renditions[0].Path = "2026-07-29-other-final.pdf"
	if _, err := set.recordedRenditions(); err == nil {
		t.Error("another article's PDF was accepted")
	}
}
