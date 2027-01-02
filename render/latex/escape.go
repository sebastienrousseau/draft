// SPDX-FileCopyrightText: 2027 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package latex renders a grounded Markdown article to LaTeX with built-in
// venue templates, BibTeX generation and a fuzzed escaper (plan item P2.16).
package latex

import (
	"regexp"
	"strings"
)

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
// quote and holds nothing but plain maths. Any other dollar span is escaped like ordinary text.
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
	if len(span) > 2 && quoteContains(quotes, span) && plainMaths(span) {
		return span
	}
	return Escape(span)
}

var (
	mathsCommand = regexp.MustCompile(`\\(?:[,;:! ]|[A-Za-z]+)`)
	// safeMaths are commands that only set a sign. A quote is the paper's own
	// text, so any other, such as \input, stays text.
	safeMaths   = regexp.MustCompile(`^\\(?:[,;:! ]|alpha|beta|gamma|delta|epsilon|varepsilon|zeta|eta|theta|iota|kappa|lambda|mu|nu|xi|pi|rho|sigma|tau|upsilon|phi|varphi|chi|psi|omega|Gamma|Delta|Theta|Lambda|Xi|Pi|Sigma|Phi|Psi|Omega|frac|sqrt|sum|prod|int|partial|nabla|infty|times|cdot|div|pm|mp|leq?|geq?|neq?|approx|sim|simeq|equiv|propto|ll|gg|in|subset|cup|cap|to|rightarrow|leftarrow|mapsto|forall|exists|log|ln|exp|sin|cos|tan|min|max|arg|lim|hat|bar|tilde|vec|dot|mathbf|mathrm|mathcal|mathbb|ldots|cdots|left|right|quad|circ|dagger|ell)$`)
	unsafeMaths = regexp.MustCompile(`\\|\^\^|[%#&~\n]`)
)

// plainMaths reports whether span, "$...$", sets signs and does nothing else:
// known commands only, no other way to write one ("^^5c"), and closed braces.
func plainMaths(span string) bool {
	for _, c := range mathsCommand.FindAllString(span, -1) {
		if !safeMaths.MatchString(c) {
			return false
		}
	}
	depth := 0
	for _, r := range span {
		switch r {
		case '{':
			depth++
		case '}':
			depth--
		}
		if depth < 0 {
			return false
		}
	}
	return depth == 0 && !unsafeMaths.MatchString(mathsCommand.ReplaceAllString(span, ""))
}

func quoteContains(quotes []string, span string) bool {
	for _, q := range quotes {
		if strings.Contains(q, span) {
			return true
		}
	}
	return false
}
