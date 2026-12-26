// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package prompt

import "strings"

// Retry is the write prompt again, followed by the rules the previous draft
// failed and that draft itself, fenced as text the prompt does not vouch
// for: it is model output, and it quotes the sources. It asks for the
// smallest revision that clears the rules, so a retry revises the draft
// rather than writing a new article that may break a rule the last passed.
func Retry(basePrompt, draft string, errs []string) string {
	return retry(basePrompt, draft, "article", errs)
}

// RetryPart is Retry for one part of an article, its opening or a section,
// with basePrompt the prompt that part was written with.
func RetryPart(basePrompt, draft string, errs []string, opening bool) string {
	if opening {
		return retry(basePrompt, draft, "opening", errs)
	}
	return retry(basePrompt, draft, "section", errs)
}

// Afresh is basePrompt again, for an answer that copied the prompt or held
// the model's notes. Unlike Retry it does not show that answer: a small
// model given its own copy of the claims copies them again.
func Afresh(basePrompt string) string {
	return basePrompt + "\n\n## ANSWER WITH THE TEXT ALONE\nAn earlier answer repeated these instructions or the CLAIMS list, or held notes about the draft. Write only the finished text: none of the headings above, no CLAIM or SOURCE_QUOTE lines, no source labels, no notes."
}

func retry(basePrompt, draft, what string, errs []string) string {
	var b strings.Builder
	b.WriteString(basePrompt)
	b.WriteString("\n\n## YOUR PREVIOUS DRAFT FAILED THESE RULES\n- ")
	b.WriteString(strings.Join(errs, "\n- "))
	b.WriteString("\n\nRevise the draft below with the smallest edits that clear every rule above, and keep everything else as it is. Return the whole revised " + what + ", and nothing else.\n\n")
	b.WriteString(Untrusted("PREVIOUS DRAFT", draft))
	return b.String()
}
