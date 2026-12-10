// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/provenance"
)

// pageDigest is the text digest the review page carries, which its script
// copies into the decisions file.
func pageDigest(t *testing.T, page string) string {
	t.Helper()
	m := regexp.MustCompile(`data-sha256="([0-9a-f]{64})"`).FindStringSubmatch(page)
	if m == nil {
		t.Fatalf("no digest on the page:\n%s", page)
	}
	return m[1]
}

func writeDecisions(t *testing.T, dir, sha string, ds ...provenance.Decision) string {
	t.Helper()
	b, _ := json.Marshal(provenance.Decisions{Schema: provenance.Schema, ArticleSHA256: sha, Sentences: ds})
	p := filepath.Join(dir, "decisions.json")
	writeFile(t, p, string(b))
	return p
}

// A reviewer works through the page and saves decisions; --attest applies
// them. A flagged sentence stops the review from being recorded, with the
// reviewer's note shown back; once every decision is an accept, the review
// is recorded with the sentences accepted, and --verify reports them.
func TestDecisionsFileAppliesAcceptsAndFlags(t *testing.T) {
	hermeticAttest(t)
	day, stem := writeSet(t, "# Title\n\nThe first sentence. The second sentence.", false)
	final := filepath.Join(day, "final", stem+"-final.md")
	manifest := filepath.Join(day, "provenance", stem+"-c2pa.json")

	code, page, errs := runCLI(t, "review", "--html", final)
	if code != 0 || !strings.Contains(page, "The second sentence.") {
		t.Fatalf("review --html: exit %d: %s\n%s", code, errs, page)
	}
	sha := pageDigest(t, page)
	first := provenance.Decision{Index: 0, Text: "The first sentence.", Verdict: "accept"}
	second := provenance.Decision{Index: 1, Text: "The second sentence.", Verdict: "flag", Note: "needs a source\x1b[2J"}

	before, _ := os.ReadFile(manifest)
	decisions := writeDecisions(t, t.TempDir(), sha, first, second)
	code, _, errs = runCLI(t, "--attest", final, "--reviewed-by", "Ada", "--decisions", decisions)
	if code != 1 || !strings.Contains(errs, "1 sentence is flagged") || !strings.Contains(errs, "sentence 1: needs a source[2J") {
		t.Errorf("flagged: exit %d: %q", code, errs)
	}
	both := first
	both.Verdict = "flag"
	decisions = writeDecisions(t, t.TempDir(), sha, both, second)
	if code, _, errs = runCLI(t, "--attest", final, "--reviewed-by", "Ada", "--decisions", decisions); code != 1 || !strings.Contains(errs, "2 sentences are flagged") {
		t.Errorf("two flagged: exit %d: %q", code, errs)
	}
	if after, _ := os.ReadFile(manifest); string(after) != string(before) {
		t.Error("a flagged review changed the manifest")
	}

	second.Verdict, second.Note = "accept", ""
	decisions = writeDecisions(t, t.TempDir(), sha, first, second)
	code, out, errs := runCLI(t, "--attest", final, "--reviewed-by", "Ada", "--role", "editor", "--decisions", decisions)
	if code != 0 || !strings.Contains(out, "accepted 2 sentences one by one") {
		t.Fatalf("accepted: exit %d: %s%s", code, out, errs)
	}
	if code, out, _ := runCLI(t, "--verify", final); code != 0 || !strings.Contains(out, "accepted 2 sentences one by one") {
		t.Errorf("verify: exit %d\n%s", code, out)
	}
	if rec := verifyJSON(t, final); rec.Review == nil || rec.Review.Accepted != 2 {
		t.Errorf("record: %+v", rec.Review)
	}
}

func TestAttestRefusesUnusableDecisions(t *testing.T) {
	hermeticAttest(t)
	day, stem := writeSet(t, "# Title\n\nA sentence.", false)
	final := filepath.Join(day, "final", stem+"-final.md")
	stale := writeDecisions(t, t.TempDir(), strings.Repeat("0", 64), provenance.Decision{Index: 0, Text: "A sentence.", Verdict: "accept"})
	for name, c := range map[string]struct {
		path, want string
	}{
		"missing":      {filepath.Join(t.TempDir(), "none.json"), "decisions"},
		"another text": {stale, "another version of the text"},
	} {
		if code, _, errs := runCLI(t, "--attest", final, "--reviewed-by", "Ada", "--decisions", c.path); code != 1 || !strings.Contains(errs, c.want) {
			t.Errorf("%s: exit %d: %s", name, code, errs)
		}
	}
}

func TestReviewUsage(t *testing.T) {
	day, stem := writeSet(t, "# Title\n\nA sentence.", false)
	final := filepath.Join(day, "final", stem+"-final.md")
	for _, args := range [][]string{{"review", final}, {"review", "--html"}, {"review", "--html", final, final}, {"review", "--bogus"}} {
		if code, _, errs := runCLI(t, args...); code != 2 || !strings.Contains(errs, "usage: draft review --html") {
			t.Errorf("%v: exit %d: %s", args, code, errs)
		}
	}
	if code, _, errs := runCLI(t, "review", "--html", filepath.Join(day, "notes.txt")); code != 1 || !strings.Contains(errs, "draft review:") {
		t.Errorf("not a set: exit %d: %s", code, errs)
	}
	if code, _, errs := runCLI(t, "review", "--html", filepath.Join(day, "final", "gone-final.md")); code != 1 || !strings.Contains(errs, "gone-final.md") {
		t.Errorf("no body: exit %d: %s", code, errs)
	}
}

// The page uses the attribution draft wrote when it is for this text. When
// the text was edited after, its sentences are matched again against the
// same verified claims, and the page says so; with no attribution file the
// sentences are shown without claims, and the page says that too.
func TestReviewPageAttribution(t *testing.T) {
	day, stem := writeSet(t, "# Title\n\nThe model reached 0.82 on the benchmark.", false)
	final := filepath.Join(day, "final", stem+"-final.md")
	body := filepath.Join(day, "source", stem+"-body.md")
	attPath := filepath.Join(day, "provenance", stem+"-attribution.json")
	records := []claims.Record{{Claim: "The model scores 0.82 on the benchmark.", SourceQuote: "The model reached 0.82 on the benchmark."}}
	text, _ := os.ReadFile(body)
	att, _ := json.Marshal(provenance.Attribute(string(text), records))
	writeFile(t, attPath, string(att))

	page := reviewPageOf(t, final)
	if !strings.Contains(page, "<summary>1 claim</summary>") || strings.Contains(page, `class="note"`) {
		t.Errorf("as drafted:\n%s", page)
	}
	writeFile(t, body, "# Title\n\nThe model reached 0.82 on the benchmark, an edit.\n")
	page = reviewPageOf(t, final)
	if !strings.Contains(page, "<summary>1 claim</summary>") || !strings.Contains(page, "edited after draft attributed it") {
		t.Errorf("edited:\n%s", page)
	}
	writeFile(t, attPath, "{")
	if page = reviewPageOf(t, final); !strings.Contains(page, "could not be read") || strings.Contains(page, "<summary>") {
		t.Errorf("unreadable attribution:\n%s", page)
	}
	if err := os.Remove(attPath); err != nil {
		t.Fatal(err)
	}
	if page = reviewPageOf(t, final); !strings.Contains(page, "No attribution file") {
		t.Errorf("no attribution:\n%s", page)
	}
}

func reviewPageOf(t *testing.T, path string) string {
	t.Helper()
	code, page, errs := runCLI(t, "review", "--html", path)
	if code != 0 {
		t.Fatalf("review --html: exit %d: %s", code, errs)
	}
	return page
}
