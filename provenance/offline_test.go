// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package provenance

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestManifestRecordsAnOfflineRun(t *testing.T) {
	for _, offline := range []bool{false, true} {
		man := NewManifest(ManifestInput{Title: "t", Body: "b", Offline: offline})
		b, err := json.Marshal(man)
		if err != nil {
			t.Fatal(err)
		}
		// Omitted when false, so a manifest from an ordinary run reads as
		// it did before the field existed.
		if got := strings.Contains(string(b), `"offline":true`); got != offline {
			t.Errorf("offline %v: manifest %s", offline, b)
		}
	}
}
