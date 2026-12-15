// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package bibtex reads BibTeX files: the entries, their keys and their
// fields, as written. It interprets nothing beyond the syntax (no macro
// expansion past @string, no name parsing, no LaTeX), because the fields
// are compared with what a resolver returns, and an interpretation is one
// more thing that could be wrong.
package bibtex

import (
	"fmt"
	"strings"
)

// Entry is one BibTeX entry: @article{key, title = {...}, ...}.
type Entry struct {
	// Type is lower-cased: "article", "inproceedings", "misc".
	Type string
	Key  string
	// Fields maps each lower-cased field name to its value, with the
	// outer braces or quotes removed and whitespace folded.
	Fields map[string]string
}

// Parse reads every entry of a BibTeX file. @comment and @preamble blocks
// are skipped and @string abbreviations are substituted. An entry that
// does not parse ends the read with an error naming where it was, since a
// bibliography read in part would make the references after it vanish
// without a word.
func Parse(src string) ([]Entry, error) {
	p := &parser{src: src, strings: map[string]string{}}
	var out []Entry
	for {
		_, tail, found := strings.Cut(p.src[p.pos:], "@")
		if !found {
			return out, nil
		}
		p.pos = len(p.src) - len(tail)
		e, ok, err := p.entry()
		if err != nil {
			return out, err
		}
		if ok {
			out = append(out, e)
		}
	}
}

type parser struct {
	src     string
	pos     int
	strings map[string]string
}

func (p *parser) errorf(format string, args ...any) error {
	line := strings.Count(p.src[:min(p.pos, len(p.src))], "\n") + 1
	return fmt.Errorf("bibtex: line %d: %s", line, fmt.Sprintf(format, args...))
}

func (p *parser) entry() (Entry, bool, error) {
	typ := strings.ToLower(p.ident())
	p.space()
	if p.pos >= len(p.src) || (p.src[p.pos] != '{' && p.src[p.pos] != '(') {
		return Entry{}, false, nil // an "@" in free text
	}
	closer := byte('}')
	if p.src[p.pos] == '(' {
		closer = ')'
	}
	p.pos++
	switch typ {
	case "comment", "preamble":
		return Entry{}, false, p.skipBlock(closer)
	case "string":
		return Entry{}, false, p.abbreviation(closer)
	}
	e := Entry{Type: typ, Fields: map[string]string{}}
	p.space()
	e.Key = strings.TrimSpace(p.until(",", string(closer)))
	if err := p.fields(&e, closer); err != nil {
		return Entry{}, false, err
	}
	return e, true, nil
}

func (p *parser) fields(e *Entry, closer byte) error {
	for {
		p.space()
		if p.pos >= len(p.src) {
			return p.errorf("entry %q is not closed", e.Key)
		}
		switch p.src[p.pos] {
		case closer:
			p.pos++
			return nil
		case ',':
			p.pos++
			continue
		}
		name := strings.ToLower(p.ident())
		p.space()
		if name == "" || p.pos >= len(p.src) || p.src[p.pos] != '=' {
			return p.errorf("entry %q: expected a field name and \"=\"", e.Key)
		}
		p.pos++
		v, err := p.value(closer)
		if err != nil {
			return err
		}
		e.Fields[name] = v
	}
}

func (p *parser) abbreviation(closer byte) error {
	p.space()
	name := strings.ToLower(p.ident())
	p.space()
	if p.pos >= len(p.src) || p.src[p.pos] != '=' {
		return p.errorf("@string %q: expected \"=\"", name)
	}
	p.pos++
	v, err := p.value(closer)
	if err != nil {
		return err
	}
	p.strings[name] = v
	p.space()
	if p.pos >= len(p.src) || p.src[p.pos] != closer {
		return p.errorf("@string %q is not closed", name)
	}
	p.pos++
	return nil
}

// value reads a field value: braced, quoted, a number or an abbreviation,
// joined with "#".
func (p *parser) value(closer byte) (string, error) {
	var b strings.Builder
	for {
		p.space()
		part, err := p.piece(closer)
		if err != nil {
			return "", err
		}
		b.WriteString(part)
		p.space()
		tail, joined := strings.CutPrefix(p.src[p.pos:], "#")
		if !joined {
			return strings.Join(strings.Fields(b.String()), " "), nil
		}
		p.pos = len(p.src) - len(tail)
	}
}

func (p *parser) piece(closer byte) (string, error) {
	if p.pos >= len(p.src) {
		return "", p.errorf("a value is missing")
	}
	switch p.src[p.pos] {
	case '{':
		p.pos++
		return p.braced()
	case '"':
		p.pos++
		return p.quoted()
	}
	word := p.until(",#", string(closer))
	if s, ok := p.strings[strings.ToLower(strings.TrimSpace(word))]; ok {
		return s, nil
	}
	return strings.TrimSpace(word), nil
}

// braced reads up to the brace that closes the one just consumed, keeping
// the inner braces, which BibTeX uses to protect capitals.
func (p *parser) braced() (string, error) {
	start, depth := p.pos, 1
	for ; p.pos < len(p.src); p.pos++ {
		switch p.src[p.pos] {
		case '{':
			depth++
		case '}':
			if depth--; depth == 0 {
				p.pos++
				return p.src[start : p.pos-1], nil
			}
		}
	}
	return "", p.errorf("a brace is not closed")
}

// quoted reads up to the unbraced quote that ends a "..." value.
func (p *parser) quoted() (string, error) {
	start, depth := p.pos, 0
	for ; p.pos < len(p.src); p.pos++ {
		c := p.src[p.pos]
		if c == '"' && depth == 0 {
			p.pos++
			return p.src[start : p.pos-1], nil
		}
		depth += braceStep(c, depth)
	}
	return "", p.errorf("a quote is not closed")
}

// braceStep is how a byte changes the brace depth inside a quoted value: a
// stray closing brace at depth zero is text.
func braceStep(c byte, depth int) int {
	if c == '{' {
		return 1
	}
	if c == '}' && depth > 0 {
		return -1
	}
	return 0
}

func (p *parser) skipBlock(closer byte) error {
	open := byte('{')
	if closer == ')' {
		open = '('
	}
	for depth := 1; p.pos < len(p.src); p.pos++ {
		switch p.src[p.pos] {
		case open:
			depth++
		case closer:
			if depth--; depth == 0 {
				p.pos++
				return nil
			}
		}
	}
	return p.errorf("a block is not closed")
}

func (p *parser) ident() string {
	start := p.pos
	for p.pos < len(p.src) && isIdent(p.src[p.pos]) {
		p.pos++
	}
	return p.src[start:p.pos]
}

func isIdent(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.IndexByte("_-:.+/'", c) >= 0
}

// until reads up to the first byte in any of the stop sets, which it leaves.
func (p *parser) until(stops ...string) string {
	start := p.pos
	all := strings.Join(stops, "")
	for p.pos < len(p.src) && strings.IndexByte(all, p.src[p.pos]) < 0 {
		p.pos++
	}
	return p.src[start:p.pos]
}

func (p *parser) space() {
	for p.pos < len(p.src) && strings.IndexByte(" \t\r\n", p.src[p.pos]) >= 0 {
		p.pos++
	}
}
