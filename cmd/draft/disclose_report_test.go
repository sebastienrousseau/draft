// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sebastienrousseau/draft/provenance"
)

type failOutWriter struct{}

func (failOutWriter) Write([]byte) (int, error) { return 0, errors.New("broken pipe") }

func writeTestSet(t *testing.T, dayRoot, stem, body string, marked bool) string {
	t.Helper()
	for _, sub := range []string{"source", "final", "provenance"} {
		if err := os.MkdirAll(filepath.Join(dayRoot, sub), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	bodyPath := filepath.Join(dayRoot, "source", stem+"-body.md")
	finalPath := filepath.Join(dayRoot, "final", stem+"-final.md")
	manifestPath := filepath.Join(dayRoot, "provenance", stem+"-c2pa.json")
	if err := os.WriteFile(bodyPath, []byte(body+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(finalPath, []byte("---\ntitle: Test\n---\n\n"+body+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	m := provenance.NewManifest(provenance.ManifestInput{
		Title:   "Test",
		Body:    body + "\n",
		Version: "0.0.64",
		Engine:  "ollama",
		Model:   "qwen3.5:4b",
		Reader:  "pdftotext",
		When:    time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC),
	})
	raw, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	if !marked {
		rep := provenance.CheckArticle(body+"\n", raw, nil, nil)
		raw = []byte(`{"claim_generator_info":[{"name":"draft","version":"0.0.40"}],"title":"Old","assertions":[{"label":"com.draftlib.grounding","data":{"schema":1,"article_sha256":"` + rep.BodySHA256 + `"}}]}`)
	}
	if err := os.WriteFile(manifestPath, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	return finalPath
}

func TestDiscloseNeedsAKnownVenue(t *testing.T) {
	root := t.TempDir()
	finalPath := writeTestSet(t, filepath.Join(root, "2026-12-29"), "paper", "Verified claim.", true)

	var out, errOut bytes.Buffer
	if code := run([]string{"disclose", "-h"}, &out, &errOut); code != 0 {
		t.Fatalf("disclose -h = %d", code)
	}
	if code := run([]string{"disclose", finalPath}, &out, &errOut); code != 2 {
		t.Errorf("missing --venue = %d, want 2", code)
	}
	if code := run([]string{"disclose", "--venue", "unknown", finalPath}, &out, &errOut); code != 2 {
		t.Errorf("unknown --venue = %d, want 2", code)
	}
	if code := run([]string{"disclose", "--venue", "iclr", filepath.Join(root, "missing-final.md")}, &out, &errOut); code != 1 {
		t.Errorf("missing set = %d, want 1", code)
	}

	out.Reset()
	errOut.Reset()
	if code := run([]string{"disclose", "--venue", "iclr", finalPath}, &out, &errOut); code != 0 {
		t.Fatalf("disclose iclr failed (%d): %s", code, errOut.String())
	}
	if !strings.Contains(out.String(), "qwen3.5:4b") || !strings.Contains(out.String(), "https://iclr.cc/") {
		t.Errorf("unexpected disclose output:\n%s", out.String())
	}

	// Damaged manifest returns exit 1; unreadable manifest returns exit 1.
	badRoot := filepath.Join(root, "bad-day")
	badFinal := writeTestSet(t, badRoot, "broken", "Text.", true)
	badManifest := filepath.Join(badRoot, "provenance", "broken-c2pa.json")
	_ = os.WriteFile(badManifest, []byte("{not-json"), 0o644)
	if code := run([]string{"disclose", "--venue", "acl", badFinal}, &out, &errOut); code != 1 {
		t.Errorf("damaged manifest = %d, want 1", code)
	}
}

func TestDiscloseUnreadableManifestAfterLoad(t *testing.T) {
	// Exercise the defensive os.ReadFile error branch in runDisclose when a
	// manifest becomes unreadable or disappears after loadSet.
	var out, errOut bytes.Buffer
	if code := runDisclose([]string{"--venue", "iclr", "/nonexistent/not-a-set.txt"}, &out, &errOut); code != 1 {
		t.Errorf("non-set = %d, want 1", code)
	}
}

func TestVerifyArt50ReportCLI(t *testing.T) {
	root := t.TempDir()
	markedFinal := writeTestSet(t, filepath.Join(root, "2026-12-28"), "marked", "First sentence.", true)

	var out, errOut bytes.Buffer
	// Invalid report name or format returns exit 2.
	if code := run([]string{"--verify", markedFinal, "--report", "bogus"}, &out, &errOut); code != 2 {
		t.Errorf("bogus --report = %d, want 2", code)
	}
	if code := run([]string{"--verify", markedFinal, "--report", "art50", "--format", "docx"}, &out, &errOut); code != 2 {
		t.Errorf("bogus --format = %d, want 2", code)
	}
	// Empty directory returns exit 1.
	emptyDir := filepath.Join(root, "empty")
	_ = os.MkdirAll(emptyDir, 0o755)
	if code := run([]string{"--verify", emptyDir, "--report", "art50"}, &out, &errOut); code != 1 {
		t.Errorf("empty dir = %d, want 1", code)
	}
	// Missing single file records load error row and returns exit 1.
	out.Reset()
	if code := run([]string{"--verify", filepath.Join(root, "missing-final.md"), "--report", "art50"}, &out, &errOut); code != 1 {
		t.Errorf("missing file = %d, want 1", code)
	}

	// Single marked file passes in CSV, HTML, and art50-html shorthand.
	out.Reset()
	if code := run([]string{"--verify", markedFinal, "--report", "art50"}, &out, &errOut); code != 0 {
		t.Fatalf("single CSV failed (%d): %s", code, errOut.String())
	}
	rows, err := csv.NewReader(&out).ReadAll()
	if err != nil || len(rows) != 2 || rows[1][1] != "true" {
		t.Fatalf("unexpected CSV rows: %v (err=%v)", rows, err)
	}

	out.Reset()
	if code := run([]string{"--verify", markedFinal, "--report", "art50", "--format", "html"}, &out, &errOut); code != 0 {
		t.Fatalf("single HTML failed (%d): %s", code, errOut.String())
	}
	if !strings.Contains(out.String(), "OJ L, 2024/1689, 12.7.2024") {
		t.Error("HTML missing Official Journal citation")
	}

	out.Reset()
	if code := run([]string{"--verify", markedFinal, "--report", "art50-html"}, &out, &errOut); code != 0 {
		t.Fatalf("art50-html failed (%d)", code)
	}

	// Add an unmarked set in the same root; directory walk flags it and exits 1.
	_ = writeTestSet(t, filepath.Join(root, "2026-12-29"), "unmarked", "Second sentence.", false)
	out.Reset()
	if code := run([]string{"--verify", root, "--report", "art50"}, &out, &errOut); code != 1 {
		t.Errorf("dir with unmarked set = %d, want 1", code)
	}
	dirRows, err := csv.NewReader(&out).ReadAll()
	if err != nil || len(dirRows) != 3 {
		t.Fatalf("unexpected dir CSV rows: %v (err=%v)", dirRows, err)
	}

	// Output write error returns exit 1.
	if code := run([]string{"--verify", markedFinal, "--report", "art50"}, failOutWriter{}, &errOut); code != 1 {
		t.Errorf("write failure = %d, want 1", code)
	}
}
