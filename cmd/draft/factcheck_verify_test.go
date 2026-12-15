// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/provenance"
)

func TestVerifyRejectsAMissingOrChangedCorrectionLog(t *testing.T) {
	day, stem := writeSet(t, "corrected", false)
	log := []byte(`{"changes":[{"old":"before","new":"corrected"}]}`)
	sum := sha256.Sum256(log)
	name := stem + "-factcheck.json"
	m := provenance.NewManifest(provenance.ManifestInput{Body: "corrected\n", CorrectionLog: &provenance.Source{Path: name, SHA256: hex.EncodeToString(sum[:])}})
	manifest, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	logPath := filepath.Join(day, "provenance", name)
	if err := os.WriteFile(filepath.Join(day, "provenance", stem+"-c2pa.json"), manifest, 0600); err != nil {
		t.Fatal(err)
	}
	article := filepath.Join(day, "final", stem+"-final.md")
	for _, state := range []string{"matching", "changed", "missing"} {
		if err := os.WriteFile(logPath, log, 0600); err != nil {
			t.Fatal(err)
		}
		if state == "changed" {
			if err := os.WriteFile(logPath, []byte("tampered"), 0600); err != nil {
				t.Fatal(err)
			}
		}
		if state == "missing" {
			if err := os.Remove(logPath); err != nil {
				t.Fatal(err)
			}
		}
		var out, stderr strings.Builder
		code := runVerifyJSON(article, verifyOptions{}, &out, &stderr)
		var record provenance.VerificationRecord
		if err := json.Unmarshal([]byte(out.String()), &record); err != nil {
			t.Fatal(err)
		}
		want := state == "matching"
		if record.Verified != want || (code == 0) != want || record.CorrectionLog == nil {
			t.Fatalf("%s: exit %d, record %+v", state, code, record)
		}
		out.Reset()
		if code := runVerify(article, verifyOptions{}, &out, &stderr); (code == 0) != want {
			t.Fatalf("human verification disagrees for %s: %d", state, code)
		}
	}
}
