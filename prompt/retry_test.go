// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package prompt

import (
	"strings"
	"testing"
)

// A retry used to resend the original prompt with the errors listed, so a
// stateless engine wrote a new article each time and could break a rule the
// last one passed. It now carries the draft that failed.
func TestRetryPromptCarriesFailedDraft(t *testing.T) {
	draft := "# Title\n\nThe failed article text.\n"
	errs := []string{"article is 3337 words; maximum is 3000: cut at least 337 words", "missing Executive Summary"}
	got := Retry("BASE PROMPT", draft, errs)
	if !strings.HasPrefix(got, "BASE PROMPT\n") {
		t.Errorf("the retry does not start with the original prompt:\n%s", got)
	}
	for _, want := range append([]string{"## YOUR PREVIOUS DRAFT FAILED THESE RULES", "The failed article text.", "smallest"}, errs...) {
		if !strings.Contains(got, want) {
			t.Errorf("retry prompt lacks %q:\n%s", want, got)
		}
	}
	// The draft is model output that may quote the sources: it is fenced
	// like any other text the prompt does not vouch for.
	if !strings.Contains(got, "PREVIOUS DRAFT") || strings.Count(got, "The failed article text.") != 1 {
		t.Errorf("the draft is not fenced once:\n%s", got)
	}
	fenced := Untrusted("PREVIOUS DRAFT", draft)
	open := fenced[:strings.Index(fenced, "\n")]
	if !strings.Contains(got, open[:strings.LastIndex(open, " ")]) {
		t.Errorf("the draft is not inside an untrusted fence:\n%s", got)
	}
}

// A part's retry asks for that part back, not for an article.
func TestRetryPartAsksForThePartBack(t *testing.T) {
	for opening, want := range map[bool]string{true: "Return the whole revised opening,", false: "Return the whole revised section,"} {
		got := RetryPart("BASE PROMPT", "the part", []string{"a rule"}, opening)
		if !strings.HasPrefix(got, "BASE PROMPT") || !strings.Contains(got, want) || !strings.Contains(got, "- a rule") || !strings.Contains(got, "the part") {
			t.Errorf("opening %v:\n%s", opening, got)
		}
	}
}

func TestAfreshKeepsThePromptAndSaysWhatWentWrong(t *testing.T) {
	got := Afresh("BASE")
	if !strings.HasPrefix(got, "BASE\n\n## ") || !strings.Contains(got, "no CLAIM or SOURCE_QUOTE lines") {
		t.Errorf("Afresh = %q", got)
	}
}
