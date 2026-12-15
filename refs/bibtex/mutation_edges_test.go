// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package bibtex

import (
	"strings"
	"testing"
)

func TestEntryConsumesItsClosingDelimiter(t *testing.T) {
	for _, prefix := range []string{
		"misc{k}", "misc(k)", "misc{k,title={A title}}", `misc{k,title="A {protected "quote"} title"}`,
		"string{short={Expanded}}", "comment{ignored {nested} text}", "preamble(ignored (nested) text)",
	} {
		p := &parser{src: prefix + "TAIL", strings: map[string]string{}}
		if _, _, err := p.entry(); err != nil {
			t.Fatalf("%q: %v", prefix, err)
		}
		if p.src[p.pos:] != "TAIL" {
			t.Fatalf("%q left %q", prefix, p.src[p.pos:])
		}
	}
}

func TestBibtexEntryAndFieldTruncationsAreBounded(t *testing.T) {
	for _, src := range []string{"misc", "misc ", "", "misc{k,", "misc{k,title", "string{k=", "string{k"} {
		p := &parser{src: src, strings: map[string]string{}}
		_, _, _ = p.entry()
	}
	for _, src := range []string{"@misc{k,", "@misc{k,title", "@string{k", "@string{k={text}", "@string{k={text}oops}"} {
		if _, err := Parse(src); err == nil {
			t.Errorf("accepted unclosed input %q", src)
		}
	}
}

func TestBibtexErrorReportsTheActualLine(t *testing.T) {
	_, err := Parse("\n@misc{k, title {missing equals}}")
	if err == nil || !strings.HasPrefix(err.Error(), "bibtex: line 2:") {
		t.Fatal(err)
	}
}

func TestBibtexIdentifierEndpoints(t *testing.T) {
	for _, c := range []byte("azAZ09_-:.+/'") {
		if !isIdent(c) {
			t.Errorf("identifier byte %q rejected", c)
		}
	}
	for _, c := range []byte("`{@[; ,=}") {
		if isIdent(c) {
			t.Errorf("delimiter byte %q accepted", c)
		}
	}
	for _, src := range []string{"azAZ09", "", "_"} {
		p := &parser{src: src}
		if got := p.ident(); got != src || p.pos != len(src) {
			t.Fatalf("%q => %q at%d", src, got, p.pos)
		}
	}
}

func TestBibtexWhitespaceAndStopSetsAtEOF(t *testing.T) {
	p := &parser{src: " \t\r\n"}
	p.space()
	if p.pos != len(p.src) {
		t.Fatal(p.pos)
	}
	empty := &parser{}
	empty.space()
	if empty.ident() != "" || empty.until(",}") != "" {
		t.Fatal("EOF token")
	}
	stop := &parser{src: "value,tail"}
	if stop.until(",}") != "value" || stop.src[stop.pos:] != ",tail" {
		t.Fatal(stop.pos)
	}
}

func TestQuotedStrayClosingBraceStaysText(t *testing.T) {
	entries, err := Parse(`@misc{k,title="A stray } brace"}`)
	if err != nil || len(entries) != 1 || entries[0].Fields["title"] != "A stray } brace" {
		t.Fatalf("%+v %v", entries, err)
	}
}

func TestConcatenatedBareAbbreviationsAdvance(t *testing.T) {
	entries, err := Parse(`@string{short={A}} @misc{k,title=short # short # {B}}`)
	if err != nil || len(entries) != 1 || entries[0].Fields["title"] != "AAB" {
		t.Fatalf("%+v %v", entries, err)
	}
}
