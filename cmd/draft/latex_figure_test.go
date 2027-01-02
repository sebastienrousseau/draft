// SPDX-FileCopyrightText: 2027 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/figure"
	"github.com/sebastienrousseau/draft/provenance"
)

func TestJobsForPassesLatexVenueAndAnonymous(t *testing.T) {
	cfg, src := sourceFile(t, "paper.txt")
	var errb strings.Builder
	jobs, code := jobsFor(cfg, options{
		format:    "pdf,latex",
		venue:     "neurips2026",
		anonymous: true,
		args:      []string{src},
	}, &errb)
	if code != 0 || len(jobs) != 1 {
		t.Fatalf("code=%d jobs=%v err=%s", code, jobs, errb.String())
	}
	if jobs[0].Venue != "neurips2026" || !jobs[0].Anonymous || strings.Join(jobs[0].Formats, ",") != "pdf,latex" {
		t.Errorf("job = %+v", jobs[0])
	}
	if _, _, err := parseFormatFlag(options{format: ",", reviewPath: "a.md"}); err != nil {
		t.Errorf("empty comma format on review should not error: %v", err)
	}
	if _, _, err := parseFormatFlag(options{format: "latex", reviewPath: "a.md"}); err == nil {
		t.Error("latex format on review should error")
	}
}

func TestLocateSetAcceptsFinalTex(t *testing.T) {
	dir := t.TempDir()
	tex := filepath.Join(dir, "final", "2027-01-02-study-final.tex")
	body, man, err := locateSet(tex)
	if err != nil {
		t.Fatalf("locateSet(%s) failed: %v", tex, err)
	}
	if !strings.HasSuffix(body, "2027-01-02-study-body.md") || !strings.HasSuffix(man, "2027-01-02-study-c2pa.json") {
		t.Errorf("unexpected set paths: body=%s manifest=%s", body, man)
	}
}

func TestDraftLatexSubcommandRendersAndCompiles(t *testing.T) {
	root := t.TempDir()
	finalDir := filepath.Join(root, "final")
	provDir := filepath.Join(root, "provenance")
	for _, d := range []string{finalDir, provDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	mdPath := filepath.Join(finalDir, "study-final.md")
	md := "---\ntitle: \"Study\"\n---\n\n# Study\n\nLoss $x^2$ beats baseline.\n"
	if err := os.WriteFile(mdPath, []byte(md), 0o600); err != nil {
		t.Fatal(err)
	}
	att := provenance.Attribution{Claims: []provenance.Claim{{ID: "c1", Quote: "Loss $x^2$ beats baseline."}}}
	attBytes, _ := json.Marshal(att)
	if err := os.WriteFile(filepath.Join(provDir, "study-attribution.json"), attBytes, 0o600); err != nil {
		t.Fatal(err)
	}

	orig := compileLatexPDF
	t.Cleanup(func() { compileLatexPDF = orig })
	var calledCompiler string
	compileLatexPDF = func(_ context.Context, tool, _, _ string) error {
		calledCompiler = tool
		return nil
	}

	var out, errb strings.Builder
	code := run([]string{"latex", "--venue", "arxiv", "--anonymous", "--pdf", "--compiler", "latexmk", mdPath}, &out, &errb)
	if code != 0 {
		t.Fatalf("draft latex exit %d: %s", code, errb.String())
	}
	if calledCompiler != "latexmk" {
		t.Errorf("compiler = %q, want latexmk", calledCompiler)
	}
	// The set's own study-final.tex is bound to its manifest and stays as it is.
	texPath := filepath.Join(finalDir, "study-final-arxiv.tex")
	tex, err := os.ReadFile(texPath)
	if err != nil {
		t.Fatalf("read tex: %v", err)
	}
	for _, want := range []string{"Anonymous Author(s)", "Loss $x^2$ beats baseline."} {
		if !strings.Contains(string(tex), want) {
			t.Errorf("missing %q in:\n%s", want, tex)
		}
	}

	// Verify explicit --out, plain Markdown without frontmatter, and bad sibling JSON.
	outDir := t.TempDir()
	plainMD := filepath.Join(root, "plain.md")
	if err := os.WriteFile(plainMD, []byte("# Plain\n\nBody text."), 0o600); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errb.Reset()
	if code := run([]string{"latex", "--venue", "acl2026", "--out", t.TempDir(), plainMD}, &out, &errb); code != 0 || !strings.Contains(errb.String(), "acl.sty") {
		t.Errorf("nothing says that the style is not included: %d %q", code, errb.String())
	}
	out.Reset()
	errb.Reset()
	if code := run([]string{"latex", "--out", outDir, plainMD}, &out, &errb); code != 0 {
		t.Fatalf("plain draft latex exit %d: %s", code, errb.String())
	}
	if _, err := os.Stat(filepath.Join(outDir, "plain.tex")); err != nil {
		t.Fatalf("plain.tex missing: %v", err)
	}
	if stripLeadingFrontmatter("---\nunclosed") != "---\nunclosed" {
		t.Error("unclosed frontmatter altered")
	}
	if err := os.WriteFile(filepath.Join(provDir, "study-attribution.json"), []byte("{bad"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, qs := loadSiblingAttribution(mdPath); qs != nil {
		t.Errorf("bad attribution JSON returned quotes %v", qs)
	}

	// Error paths.
	compileLatexPDF = func(context.Context, string, string, string) error { return errors.New("tex failed") }
	badUTF8 := filepath.Join(root, "bad.md")
	_ = os.WriteFile(badUTF8, []byte{0xff}, 0o600)
	blocker := filepath.Join(root, "not-a-dir")
	_ = os.WriteFile(blocker, []byte("x"), 0o600)
	for _, tc := range []struct {
		args []string
		want int
	}{
		{[]string{"latex", "--help"}, 0},
		{[]string{"latex"}, 2},
		{[]string{"latex", "--venue", "nope", mdPath}, 2},
		{[]string{"latex", filepath.Join(root, "missing.md")}, 1},
		{[]string{"latex", badUTF8}, 1},
		{[]string{"latex", "--out", blocker, plainMD}, 1},
		{[]string{"latex", "--pdf", plainMD}, 1},
	} {
		out.Reset()
		errb.Reset()
		if got := run(tc.args, &out, &errb); got != tc.want {
			t.Errorf("%v: exit %d, want %d (%s)", tc.args, got, tc.want, errb.String())
		}
	}
}

func TestDraftFigureChartAndKeepSubcommands(t *testing.T) {
	dir := t.TempDir()
	srcPath := filepath.Join(dir, "paper.txt")
	srcText := "This work is licensed under CC BY 4.0.\n\nResults\nMethod A reached 92% accuracy while Baseline reached 80% accuracy.\nFigure 1: Accuracy across methods.\n"
	if err := os.WriteFile(srcPath, []byte(srcText), 0o600); err != nil {
		t.Fatal(err)
	}
	recs := []claims.Record{
		{Claim: "Method A reached 92% accuracy.", SourceQuote: "Method A reached 92% accuracy while Baseline reached 80% accuracy.", Section: "paper.txt section 1"},
		{Claim: "Baseline reached 80% accuracy.", SourceQuote: "Method A reached 92% accuracy while Baseline reached 80% accuracy.", Section: "paper.txt section 1"},
	}
	ledgerBytes, err := claims.RenderLedgerJSON(claims.Ledger{Claims: recs})
	if err != nil {
		t.Fatal(err)
	}
	ledgerPath := filepath.Join(dir, "ledger.json")
	if err := os.WriteFile(ledgerPath, ledgerBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	idA := claims.QuoteID(recs[0].SourceQuote)
	idB := claims.QuoteID(recs[1].SourceQuote)
	spec := figure.Spec{
		Type:     figure.ChartBar,
		Title:    "Accuracy comparison",
		Unit:     "%",
		Baseline: "Baseline",
		Series: []figure.Point{
			{Label: "Baseline", Value: 80, ClaimID: idB},
			{Label: "Method A", Value: 92, ClaimID: idA},
		},
	}
	specBytes, _ := json.Marshal(spec)
	specPath := filepath.Join(dir, "chart.json")
	if err := os.WriteFile(specPath, specBytes, 0o600); err != nil {
		t.Fatal(err)
	}

	// Render to stdout and to --out file.
	var out, errb strings.Builder
	if code := run([]string{"figure", "chart", "--ledger", ledgerPath, "--source", srcPath, "--spec", specPath}, &out, &errb); code != 0 || !strings.Contains(out.String(), "<svg ") {
		t.Fatalf("figure chart stdout exit %d: %s / %s", code, out.String(), errb.String())
	}
	svgOut := filepath.Join(dir, "out.svg")
	out.Reset()
	errb.Reset()
	if code := run([]string{"figure", "chart", "--ledger", ledgerPath, "--source", srcPath, "--spec", specPath, "--out", svgOut}, &out, &errb); code != 0 {
		t.Fatalf("figure chart file exit %d: %s", code, errb.String())
	}
	if b, err := os.ReadFile(svgOut); err != nil || !strings.Contains(string(b), idA) {
		t.Errorf("svg file missing claim ID %s: %v", idA, err)
	}

	// Reject unverified value.
	badSpec := spec
	badSpec.Series = []figure.Point{{Label: "Method A", Value: 99, ClaimID: idA}}
	badSpecBytes, _ := json.Marshal(badSpec)
	badSpecPath := filepath.Join(dir, "bad-chart.json")
	_ = os.WriteFile(badSpecPath, badSpecBytes, 0o600)
	out.Reset()
	errb.Reset()
	if code := run([]string{"figure", "chart", "--ledger", ledgerPath, "--source", srcPath, "--spec", badSpecPath}, &out, &errb); code != 1 {
		t.Errorf("unverified chart value exit %d, want 1", code)
	}

	// `draft figure keep` copies under CC BY and links under all rights reserved.
	imgPath := filepath.Join(dir, "fig1.png")
	_ = os.WriteFile(imgPath, []byte("png-data"), 0o600)
	outSet := filepath.Join(dir, "set")
	out.Reset()
	errb.Reset()
	if code := run([]string{"figure", "keep", "--source", srcPath, "--image", imgPath, "--caption", "Figure 1: Accuracy across methods.", "--out", outSet, "--index", "1"}, &out, &errb); code != 0 || !strings.Contains(out.String(), `"LinkOnly": false`) {
		t.Fatalf("figure keep open exit %d: %s / %s", code, out.String(), errb.String())
	}

	// Error and usage paths for figure, chart and keep.
	badJSONPath := filepath.Join(dir, "bad.json")
	_ = os.WriteFile(badJSONPath, []byte("{bad"), 0o600)
	blocker := filepath.Join(dir, "blocker")
	_ = os.WriteFile(blocker, []byte("x"), 0o600)
	for _, tc := range []struct {
		args []string
		want int
	}{
		{[]string{"figure"}, 2},
		{[]string{"figure", "--help"}, 0},
		{[]string{"figure", "unknown"}, 2},
		{[]string{"figure", "chart", "--help"}, 0},
		{[]string{"figure", "chart"}, 2},
		{[]string{"figure", "chart", "--ledger", filepath.Join(dir, "missing.json"), "--source", srcPath, "--spec", specPath}, 1},
		{[]string{"figure", "chart", "--ledger", ledgerPath, "--source", filepath.Join(dir, "missing.txt"), "--spec", specPath}, 1},
		{[]string{"figure", "chart", "--ledger", ledgerPath, "--source", srcPath, "--spec", filepath.Join(dir, "missing.json")}, 1},
		{[]string{"figure", "chart", "--ledger", ledgerPath, "--source", srcPath, "--spec", badJSONPath}, 1},
		{[]string{"figure", "chart", "--ledger", ledgerPath, "--source", srcPath, "--spec", specPath, "--out", filepath.Join(blocker, "x.svg")}, 1},
		{[]string{"figure", "keep", "--help"}, 0},
		{[]string{"figure", "keep"}, 2},
		{[]string{"figure", "keep", "--source", filepath.Join(dir, "missing.txt"), "--image", imgPath, "--caption", "x", "--out", outSet}, 1},
		{[]string{"figure", "keep", "--source", srcPath, "--image", imgPath, "--caption", "Not in source", "--out", outSet}, 1},
	} {
		out.Reset()
		errb.Reset()
		if got := run(tc.args, &out, &errb); got != tc.want {
			t.Errorf("%v: exit %d, want %d (%s)", tc.args, got, tc.want, errb.String())
		}
	}
}
