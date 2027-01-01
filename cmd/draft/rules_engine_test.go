// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A digest can be made, checked and reviewed with no model anywhere, and its
// record never says that one was used.
func TestADigestIsMadeWithoutAModel(t *testing.T) {
	hermeticAttest(t)
	dir := t.TempDir()
	var b strings.Builder
	b.WriteString("# Winter trials of pumps in ten towns\n\n")
	for i, town := range []string{"Aberdeen", "Bristol", "Cardiff", "Dundee", "Exeter", "Falmouth", "Glasgow", "Hull", "Inverness", "Jarrow", "Kendal", "Leeds"} {
		fmt.Fprintf(&b, "In %s the %d pumps of the winter trial showed a loss of %d.5%% of their water.\n\n", town, 40+i, 10+i)
	}
	source := filepath.Join(dir, "trial.md")
	if err := os.WriteFile(source, []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "out")
	code, _, errs := runCLI(t, "--engine", "rules", "--print", "--no-pool", "--format", "none", "--out", out, source)
	finals, _ := filepath.Glob(filepath.Join(out, "*", "final", "*-final.md"))
	if code != 0 || len(finals) != 1 || !strings.Contains(errs, "rules chose these sentences by their words") {
		t.Fatalf("exit %d, %v\n%s", code, finals, errs)
	}
	verify := func() string {
		code, report, errs := runCLI(t, "--verify", finals[0])
		if code != 0 || !strings.Contains(report, "no model") || strings.Contains(report, "AI-generated") {
			t.Errorf("verify: exit %d\n%s%s", code, report, errs)
		}
		return report
	}
	verify()
	if code, _, errs := runCLI(t, "--attest", finals[0], "--reviewed-by", "Ada Example"); code != 0 {
		t.Fatalf("attest: exit %d\n%s", code, errs)
	}
	if report := verify(); !strings.Contains(report, "Ada Example") {
		t.Errorf("no review in\n%s", report)
	}
}

func TestTheRulesEngineWritesNoArticle(t *testing.T) {
	hermeticAttest(t)
	code, _, errs := runCLI(t, "--engine", "rules", "--skeleton", "article", "--print", "paper.pdf")
	if code != 2 || !strings.Contains(errs, "digests only") {
		t.Errorf("exit %d\n%s", code, errs)
	}
}
