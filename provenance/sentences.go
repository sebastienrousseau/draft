// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package provenance

import (
	"regexp"
	"strings"

	"github.com/sebastienrousseau/draft/rules"
)

// span is a sentence with its position in the body.
type span struct {
	text       string
	start, end int
}

// sentences splits the prose of a Markdown body into sentences with byte
// offsets. Headings, HTML, tables, horizontal rules and fenced code are
// structure, not statements, and are skipped; list and quote markers are
// stripped from the front of a line. A full stop ends a sentence only when
// followed by space or the end of the line, so "0.82" stays whole.
func sentences(body string) []span {
	var out []span
	offset := 0
	inFence := false
	for _, line := range strings.SplitAfter(body, "\n") {
		lineStart := offset
		offset += len(line)
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		if rest, ok := lineProse(line); ok {
			out = splitSentences(out, rest, lineStart+len(line)-len(rest))
		}
	}
	return out
}

// Sentences are the sentences Attribute would read in body, without the cost
// of attributing them.
func Sentences(body string) []string {
	spans := sentences(body)
	out := make([]string, len(spans))
	for i, s := range spans {
		out[i] = s.text
	}
	return out
}

// lineProse is a line's text behind any list or quote marker, and whether that
// is prose. A list item or a quote is prose behind a marker; a heading, tag,
// table row or rule is structure. The markers are stripped first, then what
// is left is judged.
func lineProse(line string) (string, bool) {
	rest := leadMarker.ReplaceAllString(line, "")
	t := strings.TrimSpace(rest)
	if t == "" || strings.Trim(t, "-*_ ") == "" {
		return "", false
	}
	switch t[0] {
	case '#', '<', '|':
		return "", false
	}
	return rest, !strings.HasPrefix(t, "**"+rules.ExecSummaryMarker+"**") && !digestFurniture.MatchString(t)
}

// digestFurniture is a line of a digest that says what the page is and where
// a quotation is from, not what the source found: its dates and page numbers
// are no claim's (pipeline/digest_render.go).
var digestFurniture = regexp.MustCompile(`^(?:\*\*[^*]+\*\* · \*Content Type: |(?:By .+ · )?Published .+ min read$|\*(?:Source|Disclosure):\* |— \*\*|\*\*(?:Key Points|Evidence status:|Primary source:|Verification note:|Corrections:)\*\*)`)

// splitSentences appends the sentences of line, whose first byte is at base
// in the body.
func splitSentences(out []span, line string, base int) []span {
	start := 0
	for i := 0; i < len(line); i++ {
		if sentenceEnd(line, i) {
			out = appendSegment(out, line[start:i+1], base+start)
			start = i + 1
		}
	}
	return appendSegment(out, line[start:], base+start)
}

// sentenceEnd reports whether line[i] ends a sentence: a full stop, question
// or exclamation mark followed by whitespace or the end of the line. A stop
// inside "3.5" or "e.g.x" does not.
func sentenceEnd(line string, i int) bool {
	switch line[i] {
	case '.', '!', '?':
	default:
		return false
	}
	if i+1 == len(line) {
		return true
	}
	switch line[i+1] {
	case ' ', '\n', '\t', '\r':
		return true
	}
	return false
}

// appendSegment appends part, trimmed, at its offset from base, unless
// nothing is left of it.
func appendSegment(out []span, part string, base int) []span {
	seg := strings.TrimSpace(part)
	if seg == "" {
		return out
	}
	lead := strings.Index(part, seg)
	return append(out, span{text: seg, start: base + lead, end: base + lead + len(seg)})
}
