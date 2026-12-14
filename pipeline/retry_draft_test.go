// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/engine"
)

// The retry call carries the draft that failed, not only the errors.
func TestRetryCallCarriesTheFailedDraft(t *testing.T) {
	cfg := testConfig(t)
	cfg.WriteRetries = 1
	eng := &fakeEngine{name: "fake", writer: func(call int) (string, bool) {
		if call == 1 {
			return "# Bad\n\n## S\n\nA distinctive failed sentence.", false
		}
		return validArticle("."), false
	}}
	_, errText, _ := drain(t, cfg, []engine.Engine{eng}, Job{Sources: []string{writeSource(t)}})
	if errText != "" {
		t.Fatalf("retry should recover: %s", errText)
	}
	p := eng.lastWritePrompt
	if !strings.Contains(p, "YOUR PREVIOUS DRAFT FAILED THESE RULES") || !strings.Contains(p, "A distinctive failed sentence.") {
		t.Errorf("the retry prompt does not carry the failed draft:\n%s", p)
	}
}
