// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package render

import (
	"html"
	"regexp"
	"strings"
)

// The lead aside is the one place the writer produces HTML. It passed the
// unsafe-markup gate, but a gate is a blocklist; the model keeps only its
// paragraphs, lists, bold and italic, as text, and every renderer builds its
// own markup from that. An attribute, a link or an element the gate let
// through never reaches a rendition.

var tagPat = regexp.MustCompile(`<(/?)([a-zA-Z][a-zA-Z0-9]*)[^>]*>`)

// leadReader builds the lead's blocks as its tags open and close.
type leadReader struct {
	blocks []Block
	cur    *[]Span // the paragraph or list item text goes to, if any
	style  Style
}

func parseLead(lines []line) Block {
	var raw []string
	for _, l := range lines {
		raw = append(raw, l.text)
	}
	src := strings.Join(raw, "\n")
	r := &leadReader{}
	at := 0
	for _, m := range tagPat.FindAllStringSubmatchIndex(src, -1) {
		r.text(src[at:m[0]])
		r.tag(src[m[2]:m[3]] == "/", strings.ToLower(src[m[4]:m[5]]))
		at = m[1]
	}
	r.text(src[at:])
	return Block{Kind: Lead, Children: r.blocks}
}

func (r *leadReader) text(s string) {
	if r.cur == nil {
		return
	}
	s = html.UnescapeString(s)
	t := strings.Join(strings.Fields(s), " ")
	// The space between two runs is all Fields would drop that a reader
	// sees: "<strong>TL;DR.</strong> A grounded look."
	if len(*r.cur) > 0 && s != "" && strings.TrimLeft(s, " \t\n") != s {
		t = " " + t
	}
	if t != "" {
		// The lead is rebuilt text with no place in the body, so it
		// belongs to no sentence (start -1).
		*r.cur = append(*r.cur, Span{Text: t, Style: r.style, start: -1})
	}
}

func (r *leadReader) tag(closing bool, name string) {
	switch name {
	case "p":
		r.paragraph(closing)
	case "ul", "ol":
		if !closing {
			r.blocks = append(r.blocks, Block{Kind: List, Ordered: name == "ol"})
		}
	case "li":
		r.item(closing)
	case "strong", "b":
		r.toggle(Bold, closing)
	case "em", "i":
		r.toggle(Italic, closing)
	case "sub":
		r.toggle(Sub, closing)
	case "sup":
		r.toggle(Sup, closing)
	}
}

func (r *leadReader) paragraph(closing bool) {
	r.cur = nil
	if !closing {
		r.blocks = append(r.blocks, Block{Kind: Paragraph})
		r.cur = &r.blocks[len(r.blocks)-1].Spans
	}
}

func (r *leadReader) item(closing bool) {
	r.cur = nil
	if closing || len(r.blocks) == 0 || r.blocks[len(r.blocks)-1].Kind != List {
		return
	}
	list := &r.blocks[len(r.blocks)-1]
	list.Items = append(list.Items, nil)
	r.cur = &list.Items[len(list.Items)-1]
}

func (r *leadReader) toggle(s Style, closing bool) {
	if closing {
		r.style &^= s
	} else {
		r.style |= s
	}
}
