// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package prompt

// Factcheck asks for bounded corrections with an auditable source quote for
// each edit. The caller checks the full article's size before using it here;
// clipping would conceal potential duplicate targets from the editor.
func Factcheck(article, ledger, derivations string) string {
	return `Check the article against the verified ledger. Return only one JSON array
of corrections, with at most 64 entries. Each entry must contain exactly:
{"old":"unique verbatim article span","new":"replacement","category":"reason","source_support":"verbatim verified source quote"}.
Each field must be at most 16384 UTF-8 bytes. Do not overlap edits.
Use the smallest correction that the evidence supports. Do not polish prose,
add sections, or infer facts beyond the ledger. Every introduced number must
occur in source_support or in the checked derivations. Copy source_support
from a SOURCE_QUOTE, never from the article. These checks establish quote and
number traceability, not a guarantee that a statement is true.
If no correction is supported, return []. Do not return Markdown fences.

` + Untrusted("UNTRUSTED VERIFIED CLAIMS", ledger) + "\n" +
		Untrusted("UNTRUSTED CHECKED DERIVATIONS", derivations) + "\n" +
		Untrusted("UNTRUSTED DRAFT UNDER REVIEW", article)
}
