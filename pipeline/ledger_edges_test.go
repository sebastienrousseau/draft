// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/engine"
)

// The JSON ledger is what resume and the manifest read; a text view that
// cannot be written beside it is worth a warning, not the ledger.
func TestALedgerWithoutItsTextViewIsStillSaved(t *testing.T) {
	events := make(chan Event, 16)
	r := NewRunner(testConfig(t), []engine.Engine{okEngine("fake")}, events)
	dir := t.TempDir()
	path := filepath.Join(dir, "run"+LedgerJSONSuffix)
	// A folder where the view goes makes its rename fail.
	if err := os.Mkdir(filepath.Join(dir, "run"+LedgerSuffix), 0o700); err != nil {
		t.Fatal(err)
	}
	r.saveLedger(path, []claims.Record{keptRecord}, 0)
	if r.ledgerPath != path || r.ledgerDigest == "" {
		t.Errorf("ledgerPath %q, digest %q", r.ledgerPath, r.ledgerDigest)
	}
	if _, err := os.Stat(path); err != nil {
		t.Errorf("the JSON ledger was not written: %v", err)
	}
	if w := drainWarnings(events); !slicesContainPrefix(w, "could not save the claim ledger's text view: ") {
		t.Errorf("warnings %q", w)
	}
}

// A ledger whose details cannot be read is not a candidate: resume picks
// by modification time, and a file without one cannot be ranked.
func TestResumableLedgerSkipsAnEntryItCannotStat(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("directory permissions do not block a stat on Windows")
	}
	if os.Getuid() == 0 {
		t.Skip("root ignores directory permissions")
	}
	out := t.TempDir()
	job := Job{Sources: []string{"paper.pdf"}}
	if err := os.WriteFile(filepath.Join(out, ledgerName(job, "deadbeef")), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, ok := resumableLedger(out, job); !ok {
		t.Fatal("the ledger is not a candidate even when readable")
	}
	// Read without search: the names list, but no entry can be stat'ed.
	if err := os.Chmod(out, 0o400); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(out, 0o700) })
	if got, ok := resumableLedger(out, job); ok {
		t.Errorf("resumableLedger picked %s from a folder it cannot stat", got)
	}
}

// A text ledger from before v0.0.53 has no JSON beside it and is resumed
// as it is; so is one whose JSON name is taken by something else.
func TestPreferJSONKeepsALoneTextLedger(t *testing.T) {
	dir := t.TempDir()
	text := filepath.Join(dir, time.Now().Format("2006-01-02")+"-paper"+LedgerSuffix)
	if got := preferJSON(text); got != text {
		t.Errorf("preferJSON = %q with no JSON beside it", got)
	}
	if err := os.Mkdir(ledgerSibling(text), 0o700); err != nil {
		t.Fatal(err)
	}
	if got := preferJSON(text); got != text {
		t.Errorf("preferJSON = %q with a folder beside it", got)
	}
}
