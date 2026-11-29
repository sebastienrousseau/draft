// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package support

import (
	"math"
	"sort"
	"strings"
	"unicode"
)

// windowChars is the size a long paragraph is cut to, so one passage is a
// few sentences and a model can be shown several.
const windowChars = 900

// BM25's usual constants: term-frequency saturation and length weight.
const (
	bm25K1 = 1.2
	bm25B  = 0.75
)

// Passages is the part of text most likely to bear on claim: its passages
// ranked by BM25 against the claim's words, the best kept up to maxChars
// and returned in the order the text gives them. A text no longer than
// maxChars is one passage. Each passage is a stretch of text, so a quote
// that verifies within one verifies against the text; a quote is never
// checked across two, which the text need not join.
func Passages(text, claim string, maxChars int) []string {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	if len(text) <= maxChars {
		return []string{text}
	}
	ps := split(text)
	scores := rank(ps, terms(claim))
	order := make([]int, len(ps))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool { return scores[order[a]] > scores[order[b]] })
	return pick(ps, order, maxChars)
}

// pick keeps the passages order ranks first while they fit, in text order.
func pick(ps []string, order []int, maxChars int) []string {
	keep := make([]bool, len(ps))
	used := 0
	for _, i := range order {
		if used+len(ps[i]) > maxChars {
			continue
		}
		keep[i] = true
		used += len(ps[i])
	}
	var out []string
	for i, k := range keep {
		if k {
			out = append(out, ps[i])
		}
	}
	return out
}

// split cuts text into paragraphs, and a long paragraph into windows that
// end at a sentence where one is near.
func split(text string) []string {
	var out []string
	for _, para := range strings.Split(text, "\n\n") {
		para = strings.TrimSpace(para)
		for len(para) > windowChars {
			cut := windowCut(para)
			out = append(out, strings.TrimSpace(para[:cut]))
			para = strings.TrimSpace(para[cut:])
		}
		if para != "" {
			out = append(out, para)
		}
	}
	return out
}

// windowCut is where a long paragraph's first window ends: after the last
// sentence end in its second half, else at the last space, else at
// windowChars on a character boundary.
func windowCut(para string) int {
	head := para[:windowChars]
	if i := strings.LastIndex(head, ". "); i > windowChars/2 {
		return i + 1
	}
	if i := strings.LastIndexByte(head, ' '); i > 0 {
		return i
	}
	cut := windowChars
	for cut > 1 && para[cut]&0xC0 == 0x80 {
		cut--
	}
	return cut
}

// rank scores each passage against the query terms by BM25.
func rank(ps []string, query map[string]bool) []float64 {
	docs := make([]map[string]int, len(ps))
	df := map[string]int{}
	total := 0
	for i, p := range ps {
		docs[i] = counts(p)
		total += lengthOf(docs[i])
		for t := range docs[i] {
			df[t]++
		}
	}
	avg := float64(total) / float64(len(ps))
	scores := make([]float64, len(ps))
	for i, d := range docs {
		scores[i] = score(d, query, df, len(ps), avg)
	}
	return scores
}

func score(doc map[string]int, query map[string]bool, df map[string]int, n int, avg float64) float64 {
	length := float64(lengthOf(doc))
	s := 0.0
	for t := range query {
		f := float64(doc[t])
		if f == 0 {
			continue
		}
		idf := math.Log(1 + (float64(n)-float64(df[t])+0.5)/(float64(df[t])+0.5))
		s += idf * f * (bm25K1 + 1) / (f + bm25K1*(1-bm25B+bm25B*length/avg))
	}
	return s
}

func lengthOf(doc map[string]int) int {
	n := 0
	for _, c := range doc {
		n += c
	}
	return n
}

// terms is the set of words in s worth matching.
func terms(s string) map[string]bool {
	out := map[string]bool{}
	for t := range counts(s) {
		out[t] = true
	}
	return out
}

// counts is how often each word of two or more letters or digits occurs in
// s, folded to lower case, leaving out the commonest English words.
func counts(s string) map[string]int {
	out := map[string]int{}
	for _, w := range strings.FieldsFunc(strings.ToLower(s), notWordRune) {
		if len(w) > 1 && !stopWords[w] {
			out[w]++
		}
	}
	return out
}

func notWordRune(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }

var stopWords = map[string]bool{
	"the": true, "of": true, "and": true, "to": true, "in": true, "is": true, "for": true,
	"on": true, "that": true, "by": true, "with": true, "as": true, "are": true, "an": true,
	"be": true, "this": true, "from": true, "or": true, "at": true, "it": true, "we": true,
	"its": true, "was": true, "were": true, "which": true, "their": true, "than": true,
}
