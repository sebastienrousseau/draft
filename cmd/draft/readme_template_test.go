// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// readmeHeadings are the sections README-TEMPLATE.md in
// sebastienrousseau/standards fixes, in its order. A README may not add,
// drop or move one.
var readmeHeadings = []string{
	"Contents", "Install", "Requirements", "Quick Start", "The draft ecosystem",
	"Capabilities at a glance", "Ecosystem comparison", "Benchmarks", "Features",
	"Configuration", "Examples", "When not to use draft", "Development",
	"Security", "Documentation", "Stability guarantees", "License",
}

var (
	fencePat = regexp.MustCompile("(?ms)^```.*?^```")
	h2Pat    = regexp.MustCompile(`(?m)^## (.+)$`)
	imagePat = regexp.MustCompile(`<img src="([^"]+)"|!\[[^\]]*\]\(([^)\s]+)`)
	demoPat  = regexp.MustCompile(`<img src="https://cloudcdn\.pro/draft/v1/images/demo-\d+\.\d+\.\d+\.gif" alt="[^"]{20,}" width="100%" />`)
)

// readmeFaults lists how a README departs from the template.
func readmeFaults(readme string) []string {
	var faults []string
	prose := fencePat.ReplaceAllString(readme, "")
	var got []string
	for _, m := range h2Pat.FindAllStringSubmatch(prose, -1) {
		got = append(got, m[1])
	}
	if !slices.Equal(got, readmeHeadings) {
		faults = append(faults, "sections are "+strings.Join(got, ", "))
	}
	if strings.Contains(prose, "{{") {
		faults = append(faults, "a template placeholder is not filled in")
	}
	for _, m := range imagePat.FindAllStringSubmatch(prose, -1) {
		src := m[1] + m[2]
		if !strings.HasPrefix(src, "https://cloudcdn.pro/") && !strings.HasPrefix(src, "https://img.shields.io/") {
			faults = append(faults, "an image is not served from cloudcdn.pro: "+src)
		}
	}
	badges, contents := strings.LastIndex(prose, "img.shields.io"), strings.Index(prose, "## Contents")
	if demo := demoPat.FindStringIndex(prose); demo == nil || demo[0] < badges || demo[0] > contents {
		faults = append(faults, "no demo with alt text between the badges and the contents")
	}
	return faults
}

func TestTheReadmeFollowsTheTemplate(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	readme := string(b)
	for _, fault := range readmeFaults(readme) {
		t.Error(fault)
	}
	// Each rule must be able to fail, or a broken pattern would pass anything.
	for name, broken := range map[string]string{
		"a section renamed":    strings.Replace(readme, "\n## Benchmarks\n", "\n## Performance\n", 1),
		"a placeholder":        strings.Replace(readme, "draft logo", "{{LOGO}}", 1),
		"an image from GitHub": strings.Replace(readme, "https://cloudcdn.pro/draft/v1/logos/draft.svg", "https://raw.githubusercontent.com/x/logo.svg", 1),
		"no demo":              demoPat.ReplaceAllString(readme, ""),
	} {
		if len(readmeFaults(broken)) != 1 {
			t.Errorf("%s: %q, want one fault", name, readmeFaults(broken))
		}
	}
}
