// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package frontmatter

import (
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// FuzzArticleSetContract exercises the whole on-disk set, including stale
// adjacent metadata when a person edits the combined article instead.
func FuzzArticleSetContract(f *testing.F) {
	f.Add([]byte("Retitled article with curated metadata."), uint8(0))
	f.Add([]byte("A revised finding.\n\nSecond paragraph."), uint8(1))
	f.Add([]byte("---\nauthor: body text, not metadata\n---"), uint8(2))
	f.Add([]byte("réduction\x00\xff\n"), uint8(3))
	f.Fuzz(func(t *testing.T, edits []byte, mode uint8) {
		if len(edits) > 2048 {
			return
		}
		dir := t.TempDir()
		if mode&2 != 0 {
			dir = filepath.Join(dir, "source")
		}
		input := filepath.Join(dir, "2026-07-29-stable-identity-body.md")
		writeContractFile(t, input, "# Original title\n\nOriginal body.\n")
		paths := regenerateContract(t, input)
		initialFields := parseFields(readContractFile(t, paths[1]))
		for round := range 2 {
			body := "# Changed headline\n\nEdited body: " + string(edits) + strings.Repeat("!", round+1)
			curated := `"curated-` + hex.EncodeToString(edits) + strings.Repeat("x", round+1) + `"`
			metadata := "---\ntitle: " + curated + "\nauthor: " + curated + "\ndraft_model: " + curated + "\n---"
			input = paths[0]
			if mode&1 == 0 {
				writeContractFile(t, paths[1], metadata)
				writeContractFile(t, input, body)
			} else {
				input = paths[2]
				writeContractFile(t, input, Combine(metadata, body))
			}
			if got := regenerateContract(t, input); got != paths {
				t.Fatalf("retitling changed the set's paths: %v != %v", got, paths)
			}
			assertContractSet(t, paths, body, curated, initialFields)
			before := contractSnapshot(t, paths)
			regenerateContract(t, input)
			if after := contractSnapshot(t, paths); after != before {
				t.Fatal("unchanged input changed the canonical set's bytes")
			}
		}
	})
}

func regenerateContract(t *testing.T, input string) [3]string {
	t.Helper()
	// The filename's date must win even when regeneration happens years later.
	date := time.Date(2030, 1, 2, 0, 0, 0, 0, time.UTC)
	site := Site{BaseURL: "https://publisher.example", Name: "Publisher"}
	body, yaml, final, err := ProcessFileWithSite(input, date, site)
	if err != nil {
		t.Fatal(err)
	}
	return [3]string{body, yaml, final}
}

func assertContractSet(t *testing.T, paths [3]string, body, curated string, original map[string]string) {
	t.Helper()
	gotYAML := readContractFile(t, paths[1])
	finalYAML, finalBody := Split(readContractFile(t, paths[2]))
	if gotBody := readContractFile(t, paths[0]); gotBody != body+"\n" || finalBody != body {
		t.Fatal("body edits did not survive in both article files")
	}
	if strings.TrimSpace(finalYAML) != strings.TrimSpace(gotYAML) {
		t.Fatal("combined and adjacent frontmatter disagree")
	}
	fields := parseFields(gotYAML)
	for _, key := range []string{"title", "author", "draft_model"} {
		if fields[key] != curated {
			t.Fatalf("curated %s was lost: %s", key, fields[key])
		}
	}
	for _, key := range []string{"permalink", "url", "date", "item_pub_date"} {
		if fields[key] != original[key] || fields[key] == "" {
			t.Fatalf("retitling or regeneration changed identity field %s", key)
		}
	}
}

func writeContractFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readContractFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func contractSnapshot(t *testing.T, paths [3]string) [3]string {
	t.Helper()
	return [3]string{readContractFile(t, paths[0]), readContractFile(t, paths[1]), readContractFile(t, paths[2])}
}
