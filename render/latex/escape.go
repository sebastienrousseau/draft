// SPDX-FileCopyrightText: 2027 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package latex renders a grounded Markdown article to LaTeX with built-in
// venue templates, BibTeX generation and a fuzzed escaper (plan item P2.16).
package latex

import "strings"

var latexEscaper = strings.NewReplacer(
	`\`, `\textbackslash{}`,
	`{`, `\{`,
	`}`, `\}`,
	`$`, `\$`,
	`&`, `\&`,
	`#`, `\#`,
	`_`, `\_`,
	`%`, `\%`,
	`~`, `\textasciitilde{}`,
	`^`, `\textasciicircum{}`,
)

// Escape turns plain text into safe LaTeX source with every special
// character escaped so untrusted text can never inject a macro.
func Escape(s string) string {
	return latexEscaper.Replace(s)
}

// EscapeWithMaths escapes plain prose while passing inline $...$ maths
// through verbatim only when that exact span appears in a verified source
// quote. Any other dollar span is escaped like ordinary text.
func EscapeWithMaths(text string, verifiedQuotes []string) string {
	if !strings.Contains(text, "$") {
		return Escape(text)
	}
	var b strings.Builder
	rest := text
	for rest != "" {
		before, span, after, ok := nextMathSpan(rest)
		if !ok {
			b.WriteString(Escape(rest))
			break
		}
		b.WriteString(Escape(before))
		b.WriteString(renderMathSpan(span, verifiedQuotes))
		rest = after
	}
	return b.String()
}

func nextMathSpan(s string) (before, span, after string, ok bool) {
	open := strings.IndexByte(s, '$')
	if open < 0 {
		return "", "", "", false
	}
	closeRel := strings.IndexByte(s[open+1:], '$')
	if closeRel < 0 {
		return "", "", "", false
	}
	end := open + closeRel + 2
	return s[:open], s[open:end], s[end:], true
}

func renderMathSpan(span string, quotes []string) string {
	if len(span) > 2 && quoteContains(quotes, span) {
		return span
	}
	return Escape(span)
}

func quoteContains(quotes []string, span string) bool {
	for _, q := range quotes {
		if strings.Contains(q, span) {
			return true
		}
	}
	return false
}
