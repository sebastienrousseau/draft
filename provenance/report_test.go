// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package provenance

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
)

type failingWriter struct{ failAfter int }

func (f *failingWriter) Write(p []byte) (int, error) {
	if f.failAfter <= 0 {
		return 0, errors.New("write failed")
	}
	f.failAfter--
	return len(p), nil
}

func TestArt50ReportFlagsUnmarkedArticle(t *testing.T) {
	body := "A verified sentence.\n"
	markedManifest, err := json.Marshal(NewManifest(ManifestInput{
		Title:   "Marked",
		Body:    body,
		Version: "0.0.64",
		Engine:  "ollama",
		Model:   "qwen3.5:4b",
		When:    time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC),
	}))
	if err != nil {
		t.Fatal(err)
	}
	markedManifest, _, err = AttestAs(markedManifest, body, "Ada", "editor", time.Date(2026, 12, 29, 13, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	markedManifest, _, err = Attest(markedManifest, body, "Bob", time.Date(2026, 12, 29, 13, 10, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	markedRep := CheckArticle(body, markedManifest, nil, nil)
	markedSig := &SignatureState{Present: true, Checked: true, Valid: true, Trusted: true}
	markedRec := NewVerificationRecord(markedRep, markedSig)
	markedRow := BuildArt50Row("2026-12-29/final/marked-final.md", markedRep, markedSig, markedRec)
	if !markedRow.MarkingPresent || !markedRow.Verified || !markedRow.SignaturePresent || markedRow.SignatureState != "valid_trusted" {
		t.Fatalf("expected marked & verified row, got %+v", markedRow)
	}
	if !strings.Contains(markedRow.Reviewer, "Bob") || !strings.Contains(markedRow.Reviewer, "Ada (editor)") {
		t.Errorf("expected both reviewers in %q", markedRow.Reviewer)
	}

	// Build an unmarked manifest (strip c2pa.ai-disclosure).
	unmarkedJSON := `{"claim_generator_info":[{"name":"draft","version":"0.0.40"}],"title":"Old","assertions":[{"label":"com.draftlib.grounding","data":{"schema":1,"article_sha256":"` + markedRep.BodySHA256 + `"}}]}`
	unmarkedRep := CheckArticle(body, []byte(unmarkedJSON), nil, nil)
	unmarkedRec := NewVerificationRecord(unmarkedRep, nil)
	unmarkedRow := BuildArt50Row("2026-12-29/final/unmarked-final.md", unmarkedRep, nil, unmarkedRec)
	if unmarkedRow.MarkingPresent {
		t.Fatalf("expected unmarked article to have MarkingPresent=false, got %+v", unmarkedRow)
	}
	if !strings.Contains(unmarkedRow.EvidenceNote, "unmarked:") {
		t.Errorf("expected unmarked evidence note, got %q", unmarkedRow.EvidenceNote)
	}

	// Additional row states: load error, marked-but-unverified, and signature variants.
	errRow := BuildArt50Row("bad.md", CheckReport{}, nil, VerificationRecord{Error: "no manifest"})
	if errRow.MarkingPresent || !strings.HasPrefix(errRow.EvidenceNote, "error: ") {
		t.Errorf("unexpected errRow: %+v", errRow)
	}
	tamperedRep := CheckArticle("edited text\n", markedManifest, nil, nil)
	tamperedRec := NewVerificationRecord(tamperedRep, &SignatureState{Present: false, Checked: true})
	tamperedRow := BuildArt50Row("tampered.md", tamperedRep, &SignatureState{Present: false, Checked: true}, tamperedRec)
	if !tamperedRow.MarkingPresent || tamperedRow.Verified || tamperedRow.SignatureState != "missing" || !strings.HasPrefix(tamperedRow.EvidenceNote, "unverified:") {
		t.Errorf("unexpected tamperedRow: %+v", tamperedRow)
	}

	// Exercise remaining signature labels.
	if got := art50SignatureLabel(&SignatureState{Present: true, Checked: false}); got != "present_unchecked" {
		t.Errorf("unchecked sig label = %q", got)
	}
	if got := art50SignatureLabel(&SignatureState{Present: true, Checked: true, Valid: false}); got != "invalid" {
		t.Errorf("invalid sig label = %q", got)
	}
	if got := art50SignatureLabel(&SignatureState{Present: true, Checked: true, Valid: true, Trusted: false}); got != "valid_untrusted" {
		t.Errorf("untrusted sig label = %q", got)
	}

	// CSV output is valid RFC 4180 and carries no legal conclusions.
	rows := []Art50Row{markedRow, unmarkedRow, tamperedRow, errRow}
	var csvBuf bytes.Buffer
	if err := WriteArt50CSV(&csvBuf, rows); err != nil {
		t.Fatalf("WriteArt50CSV: %v", err)
	}
	parsed, err := csv.NewReader(&csvBuf).ReadAll()
	if err != nil || len(parsed) != 5 {
		t.Fatalf("csv ReadAll len=%d err=%v", len(parsed), err)
	}
	if parsed[2][1] != "false" {
		t.Errorf("expected unmarked row marking_present=false, got %v", parsed[2])
	}

	// HTML output cites the Official Journal, pins CSP, escapes HTML, and states no legal conclusion.
	var htmlBuf bytes.Buffer
	if err := WriteArt50HTML(&htmlBuf, rows); err != nil {
		t.Fatalf("WriteArt50HTML: %v", err)
	}
	doc := htmlBuf.String()
	for _, want := range []string{"OJ L, 2024/1689, 12.7.2024", "Content-Security-Policy", "style-src 'sha256-", "states no legal conclusion"} {
		if !strings.Contains(doc, want) {
			t.Errorf("HTML missing %q", want)
		}
	}

	// Writer error paths.
	if err := WriteArt50CSV(&failingWriter{failAfter: 0}, rows); err == nil {
		t.Error("expected CSV write error")
	}
	if err := WriteArt50HTML(&failingWriter{failAfter: 0}, rows); err == nil {
		t.Error("expected HTML write error")
	}
}
