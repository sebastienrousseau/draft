// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package skeleton

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEveryBuiltInLoads(t *testing.T) {
	names := Names()
	if strings.Join(names, " ") != "abstract article brief digest explainer landscape related-work" {
		t.Fatalf("built-ins %q", names)
	}
	for _, n := range names {
		s, err := Load(n, "")
		if err != nil || s.Name != n {
			t.Errorf("%s: %+v %v", n, s.Name, err)
		}
	}
	a := Article()
	if !a.PostLead || !a.ExecutiveSummary || a.MinSections != 1 || a.MinWords != 0 || !strings.Contains(a.Template, `<aside class="post-lead"`) {
		t.Errorf("article %+v", a)
	}
	if rw, _ := Load("related-work", ""); rw.MinCitations != 3 || rw.PostLead || rw.ExecutiveSummary {
		t.Errorf("related-work %+v", rw)
	}
	if s, err := Load("", ""); err != nil || s.Name != Default {
		t.Errorf("the empty name is not the default: %v", err)
	}
}

func TestLoadPrefersTheUsersOwn(t *testing.T) {
	dir := t.TempDir()
	own := `{"name":"brief","description":"mine","format":"One section.","template":"# Title\n\n## ...","task":"Write {min} to {max} words.","post_lead":false,"executive_summary":false,"min_sections":1,"min_words":100,"max_words":200}`
	if err := os.WriteFile(filepath.Join(dir, "brief.json"), []byte(own), 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := Load("brief", dir)
	if err != nil || s.Description != "mine" {
		t.Fatalf("%+v %v", s, err)
	}
	if s, err := Load(filepath.Join(dir, "brief.json"), ""); err != nil || s.Description != "mine" {
		t.Errorf("a path: %v", err)
	}
	if s, err := Load("landscape", dir); err != nil || s.Name != "landscape" {
		t.Errorf("a built-in not overridden: %v", err)
	}
	if s.TaskFor(100, 200) != "Write 100 to 200 words." {
		t.Errorf("task %q", s.TaskFor(100, 200))
	}
	if lo, hi := s.Band(2250, 3000); lo != 100 || hi != 200 {
		t.Errorf("band %d-%d", lo, hi)
	}
	if lo, hi := Article().Band(2250, 3000); lo != 2250 || hi != 3000 {
		t.Errorf("the article band %d-%d is not the style's", lo, hi)
	}
}

func TestLoadRefusesWhatIsNotASkeleton(t *testing.T) {
	dir := t.TempDir()
	bad := map[string]string{
		"unknown.json":   `{"name":"x","format":"f","template":"# T","task":"t","colour":"red"}`,
		"empty.json":     `{"name":"x"}`,
		"noh1.json":      `{"name":"x","format":"f","template":"Title","task":"t"}`,
		"band.json":      `{"name":"x","format":"f","template":"# T","task":"t","min_words":500,"max_words":100}`,
		"negative.json":  `{"name":"x","format":"f","template":"# T","task":"t","min_words":-1}`,
		"malformed.json": `{`,
	}
	for name, body := range bad {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(p, ""); err == nil {
			t.Errorf("%s loaded", name)
		}
	}
	if _, err := Load("no-such-shape", dir); err == nil || !strings.Contains(err.Error(), "the built-ins are abstract, article") {
		t.Errorf("err = %v", err)
	}
	if _, err := Load(filepath.Join(dir, "missing.json"), ""); err == nil {
		t.Error("a missing file loaded")
	}
	if err := os.WriteFile(filepath.Join(dir, "broken.json"), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load("broken", dir); err == nil {
		t.Error("a broken user skeleton fell back to a built-in")
	}
}

func TestTaskForFillsTheBandAndLeavesOtherBraces(t *testing.T) {
	s := Skeleton{Task: "Write {min}-{max} words {not a field} {max}."}
	if got := s.TaskFor(600, 1500); got != "Write 600-1500 words {not a field} 1500." {
		t.Errorf("TaskFor = %q", got)
	}
	if got := (Skeleton{Task: "No band"}).TaskFor(1, 2); got != "No band" {
		t.Errorf("TaskFor = %q", got)
	}
}
