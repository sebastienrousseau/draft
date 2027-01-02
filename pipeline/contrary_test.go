// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"testing"

	"github.com/sebastienrousseau/draft/config"
)

func TestTheEntailmentCheckReadsTheArticleToo(t *testing.T) {
	for mode, want := range map[string]bool{config.EntailmentLocal: true, "": false} {
		cfg := testConfig(t)
		cfg.Entailment = mode
		if got := NewRunner(cfg, nil, nil).validateOptions().Contrary; got != want {
			t.Errorf("%q: %v, want %v", mode, got, want)
		}
	}
}
