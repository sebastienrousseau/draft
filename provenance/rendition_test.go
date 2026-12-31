// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package provenance

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func renditionManifest(t *testing.T, rends []Rendition) []byte {
	t.Helper()
	b, err := json.Marshal(NewManifest(ManifestInput{Title: "T", Body: "# T\n", When: time.Unix(0, 0), Renditions: rends}))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func sum(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

// A rendition is bound to the manifest by its digest, so --verify can say a
// PDF or DOCX still holds what draft wrote, not only the Markdown.
func TestAnEditedRenditionFailsVerification(t *testing.T) {
	pdf := []byte("%PDF-1.4 the article")
	man := renditionManifest(t, []Rendition{{Format: "pdf", Path: "a-final.pdf", SHA256: sum(pdf)}})
	r := CheckArticle("# T\n", man, nil, nil)
	r.CheckRendition("/x/final/a-final.pdf", pdf)
	if !r.OK() || r.Rendition == nil || !r.Rendition.Matches || r.Rendition.Format != "pdf" {
		t.Fatalf("an untouched rendition should verify: %+v", r.Rendition)
	}
	r = CheckArticle("# T\n", man, nil, nil)
	r.CheckRendition("/x/final/a-final.pdf", []byte("%PDF-1.4 edited"))
	if r.OK() || r.Rendition.Matches {
		t.Error("an edited rendition must fail")
	}
	r = CheckArticle("# T\n", man, nil, nil)
	r.CheckRendition("/x/final/a-final.docx", []byte("PK"))
	if r.OK() || r.Rendition.Recorded || r.Rendition.Path != "a-final.docx" {
		t.Errorf("a rendition the manifest does not record must fail: %+v", r.Rendition)
	}
	rec := NewVerificationRecord(r, nil)
	if rec.Verified || rec.Rendition == nil || rec.Rendition.Recorded || rec.Rendition.Path != "a-final.docx" {
		t.Errorf("the record should carry the failed rendition: %+v", rec.Rendition)
	}
}

// Without renditions the manifest is byte-for-byte what it was before them.
func TestNoRenditionsLeavesTheManifestAlone(t *testing.T) {
	if b := renditionManifest(t, nil); strings.Contains(string(b), "renditions") {
		t.Errorf("an empty list should be omitted: %s", b)
	}
}

// Moving an article to another day renames its files and leaves the
// manifest alone; any other difference in the name is another file.
func TestARenditionIsNamedWithoutItsDate(t *testing.T) {
	for _, c := range []struct {
		path, name string
		want       bool
	}{
		{"2026-12-31-a-final.pdf", "2026-12-31-a-final.pdf", true},
		{"2026-12-31-a-final.pdf", "2027-01-02-a-final.pdf", true},
		{"a-final.pdf", "a-final.pdf", true},
		{"2026-12-31-a-final.pdf", "2026-12-31-b-final.pdf", false},
		{"2026-12-31-a-final.pdf", "2026-12-31-a-final.html", false},
		{"2026-12-31-a-final.pdf", "../2026-12-31-a-final.pdf", false},
	} {
		if got := (Rendition{Path: c.path}).Names(c.name); got != c.want {
			t.Errorf("%s and %s: %v", c.path, c.name, got)
		}
	}
}
