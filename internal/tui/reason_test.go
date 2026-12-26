// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package tui

import (
	"strings"
	"testing"
)

// A rule failure is a line that ends in a colon and then the rules. Its
// first line alone said that a draft failed, and not why.
func TestAFailedJobSaysWhichRuleItBroke(t *testing.T) {
	for in, want := range map[string]string{
		"no such file": "no such file",
		"article failed the rules after 0 retr(y/ies):\n- article is 31 words":               "article failed the rules after 0 retr(y/ies): article is 31 words",
		"article failed the rules after 2 retr(y/ies):\n- too short\n- no headings\n- emoji": "article failed the rules after 2 retr(y/ies): too short (and 2 more)",
		"exit status 1\nstack trace": "exit status 1",
		"it stopped:":                "it stopped:",
	} {
		if got := failureReason(in); got != want {
			t.Errorf("failureReason(%q) = %q, want %q", in, got, want)
		}
	}
	line := resultLines(jobResult{state: stateFailed, label: "a.pdf", errText: "failed the rules:\n- too short"}, 100)
	if !strings.Contains(line, "too short") {
		t.Errorf("the result does not say why: %q", line)
	}
}
