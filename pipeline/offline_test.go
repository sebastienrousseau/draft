// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"errors"
	"testing"

	"github.com/sebastienrousseau/draft/internal/sandbox"
)

// A reader of the set can tell from the manifest that it was made with the
// network cut off, not only that the user meant it to be.
func TestOfflineRunIsRecordedInTheManifest(t *testing.T) {
	for _, offline := range []bool{false, true} {
		cfg := testConfig(t)
		cfg.Offline = offline
		if g := groundingOfARun(t, cfg); g.Offline != offline {
			t.Errorf("offline %v: manifest says %v", offline, g.Offline)
		}
	}
}

// Reference lookups and full-text downloads go through refClient; offline,
// it refuses every request, so a path that slips past the configuration
// checks still sends nothing.
func TestOfflineRunnerFetchesNothing(t *testing.T) {
	cfg := testConfig(t)
	r := NewRoutedRunner(cfg, nil)
	t.Cleanup(func() { _ = r.Close() })
	if r.refClient != nil {
		t.Fatal("an online runner has a reference client of its own")
	}
	cfg.Offline = true
	off := NewRoutedRunner(cfg, nil)
	t.Cleanup(func() { _ = off.Close() })
	if off.refClient == nil {
		t.Fatal("an offline runner would use the default HTTP client")
	}
	if _, err := off.refClient.Get("https://example.com/"); !errors.Is(err, sandbox.ErrOffline) {
		t.Fatalf("offline request: %v, want ErrOffline", err)
	}
}
