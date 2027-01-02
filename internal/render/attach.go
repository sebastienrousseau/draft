// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package render

import (
	"sort"

	"github.com/sebastienrousseau/draft/provenance"
)

// attachAll cuts every span of blocks at the sentence boundaries inside it
// and records which sentence each piece belongs to.
func attachAll(blocks []Block, sentences []provenance.Sentence) []Block {
	for i := range blocks {
		b := &blocks[i]
		b.Spans = attach(b.Spans, sentences)
		for j := range b.Items {
			b.Items[j] = attach(b.Items[j], sentences)
		}
		for _, row := range b.Rows {
			for j := range row {
				row[j] = attach(row[j], sentences)
			}
		}
		b.Children = attachAll(b.Children, sentences)
	}
	return blocks
}

func attach(spans []Span, sentences []provenance.Sentence) []Span {
	var out []Span
	for _, s := range spans {
		out = append(out, cut(s, sentences)...)
	}
	return out
}

// cut splits s where a sentence starts or ends inside it. A span whose text
// is not a slice of the body (an escaped character) is not cut; it goes
// with the sentence it starts in.
func cut(s Span, sentences []provenance.Sentence) []Span {
	s.Sentence = -1
	i := sort.Search(len(sentences), func(i int) bool { return sentences[i].End > s.start })
	if s.start < 0 {
		return []Span{s}
	}
	if !s.verbatim {
		if i < len(sentences) && sentences[i].Start <= s.start {
			s.Sentence = sentences[i].Index
		}
		return []Span{s}
	}
	return cutVerbatim(s, sentences[i:])
}

// cutVerbatim cuts s, whose text is the body from s.start, at the bounds of
// sentences, the first of which ends after s starts.
func cutVerbatim(s Span, sentences []provenance.Sentence) []Span {
	var out []Span
	pos, end := s.start, s.start+len(s.Text)
	for _, sen := range sentences {
		if sen.Start >= end {
			break
		}
		if sen.Start > pos {
			out = append(out, piece(s, pos, sen.Start, -1))
			pos = sen.Start
		}
		stop := min(sen.End, end)
		out = append(out, piece(s, pos, stop, sen.Index))
		pos = stop
	}
	if pos < end {
		out = append(out, piece(s, pos, end, -1))
	}
	return out
}

func piece(s Span, from, to, sentence int) Span {
	p := s
	p.Text = s.Text[from-s.start : to-s.start]
	p.start = from
	p.Sentence = sentence
	return p
}
