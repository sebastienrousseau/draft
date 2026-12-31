// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package render

import (
	"regexp"
	"strings"
)

// inliner reads one line's inline Markdown into spans. Plain text is held
// back from pend until something styled interrupts it, so a run of words
// stays one span with its offset in the body.
type inliner struct {
	s     string
	base  int
	style Style
	href  string
	out   []Span
	pend  int
}

// inline reads s, whose first byte is at base in the body.
func inline(s string, base int) []Span {
	return (&inliner{s: s, base: base}).run()
}

func (p *inliner) run() []Span {
	for i := 0; i < len(p.s); {
		i = p.step(i)
	}
	p.flush(len(p.s))
	return p.out
}

// step reads the construct at i and returns where the next one starts.
func (p *inliner) step(i int) int {
	switch p.s[i] {
	case '\\':
		return p.escape(i)
	case '`':
		return p.code(i)
	case '*', '_':
		return p.emphasis(i)
	case '[':
		return p.link(i)
	case '<':
		if next, ok := p.index(i); ok {
			return next
		}
		return p.autolink(i)
	}
	return i + 1
}

// flush emits the plain text held back since pend.
func (p *inliner) flush(i int) {
	if i > p.pend {
		p.emit(p.s[p.pend:i], p.pend, true, p.style, p.href)
	}
}

func (p *inliner) emit(text string, at int, verbatim bool, style Style, href string) {
	p.out = append(p.out, Span{Text: text, Style: style, Href: href, start: p.base + at, verbatim: verbatim})
}

// literal emits s[i:j] as text of its own, a delimiter that opened nothing.
func (p *inliner) literal(i, j int) int {
	p.flush(i)
	p.emit(p.s[i:j], i, true, p.style, p.href)
	p.pend = j
	return j
}

// nest emits s[i:j] read with style and href added, drops the delimiters
// from open, and resumes at next.
func (p *inliner) nest(open, i, j, next int, style Style, href string) int {
	p.flush(open)
	inner := &inliner{s: p.s[i:j], base: p.base + i, style: p.style | style, href: href}
	p.out = append(p.out, inner.run()...)
	p.pend = next
	return next
}

func (p *inliner) escape(i int) int {
	if i+1 == len(p.s) || !strings.ContainsRune("!\"#$%&'()*+,-./:;<=>?@[\\]^_`{|}~", rune(p.s[i+1])) {
		return i + 1
	}
	p.flush(i)
	p.emit(p.s[i+1:i+2], i, false, p.style, p.href)
	p.pend = i + 2
	return i + 2
}

// code reads a code span: a run of backticks up to a run of the same
// length. A run with no partner is text, all of it.
func (p *inliner) code(i int) int {
	n := runLen(p.s, i, '`')
	for k := i + n; k < len(p.s); {
		m := runLen(p.s, k, '`')
		if m == n {
			p.flush(i)
			p.emit(p.s[i+n:k], i+n, true, p.style|Code, p.href)
			p.pend = k + n
			return p.pend
		}
		k += max(m, 1)
	}
	return p.literal(i, i+n)
}

// runLen is the length of the run of c at s[i:], 0 when there is none.
func runLen(s string, i int, c byte) int {
	n := 0
	for i+n < len(s) && s[i+n] == c {
		n++
	}
	return n
}

// emphasis reads * or _ (italic) and ** or __ (bold). A delimiter opens only
// when text follows it, and an underscore only at a word's start, so
// "2 * 3" and "snake_case" stay text.
func (p *inliner) emphasis(i int) int {
	c := p.s[i]
	n := min(runLen(p.s, i, c), 3)
	if n == 3 {
		if next, ok := p.boldItalic(i, c); ok {
			return next
		}
		n = 2
	}
	if !p.opens(i, n) {
		return i + n
	}
	k := p.closer(i+n, c, n)
	if k < 0 {
		return p.literal(i, i+n)
	}
	style := Italic
	if n == 2 {
		style = Bold
	}
	return p.nest(i, i+n, k, k+n, style, p.href)
}

// boldItalic reads three delimiters as bold and italic at once when three
// close them; otherwise the caller reads them as two and one.
func (p *inliner) boldItalic(i int, c byte) (int, bool) {
	if !p.opens(i, 3) {
		return 0, false
	}
	k := p.closer(i+3, c, 3)
	if k < 0 {
		return 0, false
	}
	return p.nest(i, i+3, k, k+3, Bold|Italic, p.href), true
}

func (p *inliner) opens(i, n int) bool {
	if i+n >= len(p.s) || isSpace(p.s[i+n]) {
		return false
	}
	return p.s[i] != '_' || i == 0 || !isWord(p.s[i-1])
}

// closer finds the run of n delimiters c that closes one opened before
// from: text before it, and for an underscore no word after it. A single
// delimiter does not close on half of a double one.
func (p *inliner) closer(from int, c byte, n int) int {
	for k := from; k < len(p.s); {
		if p.s[k] != c {
			k++
			continue
		}
		run := k
		for run < len(p.s) && p.s[run] == c {
			run++
		}
		if p.closes(k, run, n) {
			return k
		}
		k = run
	}
	return -1
}

// closes reports whether the run of delimiters s[k:run] closes a span
// opened with n of them.
func (p *inliner) closes(k, run, n int) bool {
	if run-k != n && (n == 1 || run-k < n) {
		return false
	}
	if isSpace(p.s[k-1]) {
		return false
	}
	return p.s[k] != '_' || k+n == len(p.s) || !isWord(p.s[k+n])
}

func (p *inliner) link(i int) int {
	j := strings.IndexByte(p.s[i:], ']')
	if j < 0 || i+j+1 >= len(p.s) || p.s[i+j+1] != '(' {
		return i + 1
	}
	j += i
	k := addressEnd(p.s, j+2)
	if k < 0 {
		return i + 1
	}
	return p.nest(i, i+1, j, k+1, 0, safeURL(address(p.s[j+2:k])))
}

// addressEnd is where the bracket closes that a link's address began in at
// from, or -1. An address may hold pairs of its own, as the DOI
// 10.1016/S0140-6736(24)00001-1 does.
func addressEnd(s string, from int) int {
	depth := 1
	for i := from; i < len(s); i++ {
		switch s[i] {
		case '(':
			depth++
		case ')':
			depth--
		}
		if depth == 0 {
			return i
		}
	}
	return -1
}

// address is a link's address without the title that may follow it.
func address(s string) string {
	url, _, _ := strings.Cut(strings.TrimSpace(s), " ")
	return strings.Trim(url, "<>")
}

// indexTags are the two HTML tags Markdown has no mark of its own for and a
// writer uses for a symbol's index or a power.
var indexTags = []struct {
	name  string
	style Style
}{{"sub", Sub}, {"sup", Sup}}

// index reads lowered or raised text at i. A tag nothing closes is text.
func (p *inliner) index(i int) (int, bool) {
	for _, t := range indexTags {
		open, end := "<"+t.name+">", "</"+t.name+">"
		if !strings.HasPrefix(p.s[i:], open) {
			continue
		}
		from := i + len(open)
		if n := strings.Index(p.s[from:], end); n >= 0 {
			return p.nest(i, from, from+n, from+n+len(end), t.style, p.href), true
		}
	}
	return i, false
}

var autolinkPat = regexp.MustCompile(`^<([a-zA-Z][a-zA-Z0-9+.\-]*:[^\s<>]*)>`)

func (p *inliner) autolink(i int) int {
	m := autolinkPat.FindStringSubmatch(p.s[i:])
	if m == nil {
		return i + 1
	}
	p.flush(i)
	p.emit(m[1], i+1, true, p.style, safeURL(m[1]))
	p.pend = i + len(m[0])
	return p.pend
}

// safeURL is url when a reader can follow it without running anything, and
// empty otherwise, so the link's text survives without the link.
func safeURL(url string) string {
	l := strings.ToLower(url)
	for _, scheme := range []string{"https://", "http://", "mailto:"} {
		if strings.HasPrefix(l, scheme) {
			return url
		}
	}
	return ""
}

func isSpace(c byte) bool { return c == ' ' || c == '\t' }

func isWord(c byte) bool {
	return c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= 0x80
}
