// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package claims

import (
	"strings"

	"github.com/sebastienrousseau/draft/internal/planted"
)

// instructed reports whether every place quote occurs in source is a sentence
// addressed to a model. Both are in the form quoteForms matched them in.
//
// Planted text is verbatim source, so matching the quote cannot tell it from
// the paper's own words. One plain occurrence is enough to keep the quote:
// the paper then states it, whatever else was planted.
func instructed(quote, source string) bool {
	for from := 0; ; {
		i := strings.Index(source[from:], quote)
		if i < 0 {
			return true
		}
		start := from + i
		if planted.Instruction(sentencesAround(source, start, start+len(quote))) == "" {
			return false
		}
		from = start + len(quote)
	}
}

// sentencesAround widens source[start:end] to whole sentences.
func sentencesAround(source string, start, end int) string {
	from, to := 0, len(source)
	for _, stop := range []string{". ", "! ", "? ", "。"} {
		if i := strings.LastIndex(source[:start], stop); i >= 0 {
			from = max(from, i+len(stop))
		}
		// From the quote's last character, which may be the full stop.
		if i := strings.Index(source[end-1:], stop); i >= 0 {
			to = min(to, end-1+i+len(stop))
		}
	}
	return strings.TrimSpace(source[from:to])
}
