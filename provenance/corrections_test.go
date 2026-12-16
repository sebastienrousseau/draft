// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package provenance

import (
	"encoding/json"
	"strings"
	"testing"
)

func correctionManifest(t *testing.T, ref *Source) []byte {
	t.Helper()
	m := NewManifest(ManifestInput{Body: "corrected\n", CorrectionLog: ref})
	b, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestCorrectionLogMustBePresentAndUnchanged(t *testing.T) {
	ref := &Source{Path: "article-factcheck.json", SHA256: sha256Hex([]byte("correction log"))}
	manifest := correctionManifest(t, ref)
	for _, state := range []string{"matching", "changed", "missing", "no resolver"} {
		t.Run(state, func(t *testing.T) {
			var resolve func(string) (string, bool)
			if state != "no resolver" {
				resolve = func(path string) (string, bool) {
					if path != ref.Path {
						t.Fatalf("wrong log path: %s", path)
					}
					if state == "missing" {
						return "", false
					}
					if state == "changed" {
						return sha256Hex([]byte("modified")), true
					}
					return ref.SHA256, true
				}
			}
			r := CheckArticle("corrected\n", manifest, nil, resolve)
			want := state == "matching"
			if r.OK() != want || r.CorrectionLog == nil || r.CorrectionLog.Matches != want {
				t.Fatalf("incorrect correction evidence: %+v", r)
			}
			rec := NewVerificationRecord(r, nil)
			if rec.Verified != want || rec.CorrectionLog == nil || rec.CorrectionLog.Path != ref.Path {
				t.Fatalf("portable record lost required correction evidence: %+v", rec)
			}
		})
	}
}

func TestMalformedCorrectionReferenceCannotResolveAPath(t *testing.T) {
	for _, name := range []string{"", ".", "..", "../outside.json", "/outside", `C:\outside`, "line\nbreak", "\x01name.json", "nul\x00byte", " name.json"} {
		ref := &Source{Path: name, SHA256: strings.Repeat("a", 64)}
		r := CheckArticle("corrected\n", correctionManifest(t, ref), nil, func(string) (string, bool) {
			t.Fatal("invalid correction path reached the file resolver")
			return ref.SHA256, true
		})
		if r.OK() || len(r.Problems) == 0 {
			t.Errorf("invalid path accepted: %q", name)
		}
	}
	for _, digest := range []string{"", "a", strings.Repeat("z", 64), strings.Repeat("a", 66)} {
		ref := &Source{Path: "log.json", SHA256: digest}
		if r := CheckArticle("corrected\n", correctionManifest(t, ref), nil, nil); r.OK() || len(r.Problems) == 0 {
			t.Errorf("invalid digest accepted: %q", digest)
		}
	}
}

func TestLegacyManifestDoesNotRequireACorrectionLog(t *testing.T) {
	r := CheckArticle("corrected\n", correctionManifest(t, nil), nil, nil)
	if !r.OK() || r.CorrectionLog != nil || NewVerificationRecord(r, nil).CorrectionLog != nil {
		t.Fatal("an unchanged legacy manifest acquired a correction requirement")
	}
}

func TestCorrectionFileNameAcceptsTheInclusiveComponentLimit(t *testing.T) {
	ref := &Source{Path: strings.Repeat("a", 255), SHA256: sha256Hex([]byte("log"))}
	r := CheckArticle("corrected\n", correctionManifest(t, ref), nil, func(name string) (string, bool) {
		if name != ref.Path {
			t.Fatal("log path changed")
		}
		return ref.SHA256, true
	})
	if !r.OK() {
		t.Fatalf("maximum file name rejected: %+v", r)
	}
	ref.Path += "a"
	if r := CheckArticle("corrected\n", correctionManifest(t, ref), nil, nil); r.OK() {
		t.Fatal("overlong correction name accepted")
	}
}
