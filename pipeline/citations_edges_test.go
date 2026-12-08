// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/refs"
	"github.com/sebastienrousseau/draft/refs/resolve"
)

// drainWarnings drains what a Runner built on events has warned so far.
func drainWarnings(events chan Event) []string {
	var out []string
	for {
		select {
		case e := <-events:
			if w, ok := e.(WarnEvent); ok {
				out = append(out, string(w))
			}
		default:
			return out
		}
	}
}

// A --bib that names a folder is reported, not fatal: the run goes on with
// an empty file's worth of records rather than stopping on a typo.
func TestABibThatIsAFolderIsReported(t *testing.T) {
	events := make(chan Event, 16)
	r := &Runner{events: events}
	r.cfg.References.BibPath = t.TempDir()
	lookups := r.localLookups(context.Background())
	if len(lookups) != 1 || lookups[0].Name() != "bibfile" {
		t.Fatalf("lookups %v", lookups)
	}
	if got := lookups[0].(*resolve.BibFile).Records; len(got) != 0 {
		t.Errorf("a folder gave records %+v", got)
	}
	if w := drainWarnings(events); len(w) != 1 || !strings.HasPrefix(w[0], "--bib: ") {
		t.Errorf("warnings %q", w)
	}
}

// A Zotero library that reads is consulted, labelled as itself.
func TestAReadableZoteroLibraryIsALookup(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake sqlite3 is a shell script")
	}
	bin := t.TempDir()
	script := "#!/bin/sh\necho '[{\"id\":7,\"title\":\"A Library Work\",\"author\":\"Lu\",\"date\":\"2024-03-01\"}]'\n"
	if err := os.WriteFile(filepath.Join(bin, "sqlite3"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	lib := t.TempDir()
	if err := os.WriteFile(filepath.Join(lib, "zotero.sqlite"), []byte("db"), 0o600); err != nil {
		t.Fatal(err)
	}
	events := make(chan Event, 16)
	r := &Runner{events: events}
	r.cfg.References.ZoteroDir = lib
	lookups := r.localLookups(context.Background())
	if len(lookups) != 1 || lookups[0].Name() != "zotero" {
		t.Fatalf("lookups %v", lookups)
	}
	recs := lookups[0].(*resolve.BibFile).Records
	if len(recs) != 1 || recs[0].Title != "A Library Work" || recs[0].Year != 2024 {
		t.Errorf("records %+v", recs)
	}
	if w := drainWarnings(events); len(w) != 0 {
		t.Errorf("a readable library warned %q", w)
	}
}

// The writer is told about each reference once, however many claims cite
// it, and never about a marker no cited reference answers to.
func TestReferencesBlockListsEachKnownReferenceOnce(t *testing.T) {
	const known, unknown = "r0000000001", "r00000000ff"
	r := &Runner{}
	r.citations.byID = map[string]*citedRef{known: {ref: refs.Reference{ID: known, Raw: "Lu, C. The AI Scientist. 2024."}}}
	shown := []claims.Record{
		{Claim: "first", Cites: known + " " + unknown},
		{Claim: "second", Cites: known},
	}
	block := r.referencesBlock(shown)
	if strings.Count(block, "["+known+"]") != 1 || strings.Contains(block, unknown) {
		t.Errorf("block %q", block)
	}
	if !r.citations.given[known] || r.citations.given[unknown] {
		t.Errorf("given %v", r.citations.given)
	}
	if got := strings.Join(r.citations.citing[known], ","); got != "first,second" {
		t.Errorf("citing %q", got)
	}
}

// A marker for a reference the writer was not given stays as written and
// earns no number or entry; checkCitations has already refused it.
func TestRenderNumberedLeavesAnUngivenMarkerAlone(t *testing.T) {
	const given, withheld = "r0000000001", "r0000000002"
	r := &Runner{}
	r.citations.byID = map[string]*citedRef{
		given:    {ref: refs.Reference{ID: given, Raw: "Given entry."}},
		withheld: {ref: refs.Reference{ID: withheld, Raw: "Withheld entry."}},
	}
	r.citations.given = map[string]bool{given: true}
	body, used := r.renderNumbered("A [" + given + "] b [" + withheld + "] c [" + given + "].")
	if len(used) != 1 || used[0].ref.ID != given {
		t.Fatalf("used %+v", used)
	}
	if !strings.HasPrefix(body, "A [1] b ["+withheld+"] c [1].") || strings.Contains(body, "Withheld entry") {
		t.Errorf("body %q", body)
	}
}
