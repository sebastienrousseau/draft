// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package resolve

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/sebastienrousseau/draft/refs"
)

// MinTitleShare is how much of a work's title must occur in an entry, as a
// share of the title's words, for the title to be the entry's.
const MinTitleShare = 0.85

// minSquashed is the least length a squashed title must have to be looked
// for in a squashed entry, so a one-word title does not match inside
// another word.
const minSquashed = 16

// Match decides whether w is the work ref names.
//
//   - By identifier: the DOI or arXiv id is the entry's, and the work's
//     first author is the entry's or its title is in the entry too. The second half is
//     what stops a real DOI attached to the wrong paper.
//   - By description: the entry carries a year within one of the work's,
//     the work's first author is the entry's, and either MinTitleShare of
//     the work's title words are in the entry, or its volume and first
//     page are (see locatedIn).
//
// The work's title is compared with the whole entry, not with a title read
// from it, so an entry whose title the parser could not find still matches.
func Match(ref refs.Reference, w Work) bool {
	if SameID(ref, w) {
		return firstAuthorMatches(ref, w) || titleShare(w.Title, ref.Raw) >= MinTitleShare || atItsLink(ref, w)
	}
	if ref.Year == 0 || abs(ref.Year-w.Year) > 1 || !firstAuthorMatches(ref, w) {
		return false
	}
	return titleShare(w.Title, ref.Raw) >= MinTitleShare || locatedIn(ref, w)
}

// atItsLink reports the work of an entry that has its identifier and little
// else, as a link has. A page's title is often cut short, so a title that is
// all in the record's is enough. An entry with a PubMed link seldom names an
// author either, so there most of the record's title is enough too.
func atItsLink(ref refs.Reference, w Work) bool {
	return titleShare(ref.Title, w.Title) >= MinTitleShare || w.PubMed != "" && titleShare(w.Title, ref.Raw) >= minCloseShare
}

// locatedIn reports whether the entry gives the work's volume and first
// page. Physics and other fields often cite a paper by its preprint title,
// which the journal changed: "...from AdS/CFT" for "...from the anti-de
// Sitter Space/Conformal Field Theory Correspondence". With the year and
// first author, "96 (2006) 181602" names one article as surely as a title.
func locatedIn(ref refs.Reference, w Work) bool {
	if w.Volume == "" || w.Page == "" {
		return false
	}
	in := wordSet(ref.Raw)
	return in[strings.ToLower(w.Volume)] && in[strings.ToLower(firstPage(w.Page))]
}

// firstPage is the first page of a range: "576-580" gives "576".
func firstPage(p string) string {
	if i := strings.IndexAny(p, "-–"); i > 0 {
		return p[:i]
	}
	return p
}

// SameID reports a record at the entry's own DOI, arXiv id or PubMed number.
func SameID(ref refs.Reference, w Work) bool {
	if ref.DOI != "" && strings.EqualFold(ref.DOI, w.DOI) {
		return true
	}
	if w.PubMed != "" && w.PubMed == PubMedID(ref) {
		return true
	}
	if w.URL != "" && w.URL == ref.URL { // read from the page the entry links
		return true
	}
	return ref.ArXiv != "" && w.ArXiv != "" && arxivBase(ref.ArXiv) == arxivBase(w.ArXiv)
}

// arxivVersion is the version suffix of an arXiv id, which names one
// revision of the same paper.
var arxivVersion = regexp.MustCompile(`v\d+$`)

func arxivBase(id string) string {
	return strings.ToLower(arxivVersion.ReplaceAllString(id, ""))
}

// firstAuthorMatches reports whether the work's first author is the entry's: their
// family names end in the same word, so "Zheng" is "Lianmin Zheng" and
// "Lab" is "Technion-Kishony Lab". A second author of the entry is not
// its first.
func firstAuthorMatches(ref refs.Reference, w Work) bool {
	if len(w.Authors) == 0 {
		return false
	}
	a, b := words(ref.FirstAuthor), words(w.Authors[0])
	if len(a) == 0 || len(b) == 0 {
		return false
	}
	ours, theirs := a[len(a)-1], b[len(b)-1]
	return ours == theirs || swapped(ours, theirs)
}

// titleShare is the share of the title's words that are words of the
// entry, or all of them when the title, with its spaces and punctuation
// taken out, occurs in the entry so squashed: PDFs and records split and
// join words differently ("Quantumreadiness ... roadmap" is "Quantum-
// readiness ... road map").
func titleShare(title, entry string) float64 {
	ws := words(title)
	if len(ws) == 0 {
		return 0
	}
	in := words(entry)
	if t := strings.Join(ws, ""); len(t) >= minSquashed && strings.Contains(strings.Join(in, ""), t) {
		return 1
	}
	found := 0
	for _, w := range ws {
		if slices.Contains(in, w) {
			found++
		}
	}
	return float64(found) / float64(len(ws))
}

// ligatures are the typographic ligatures PDFs keep and records do not:
// pdftotext gives "veriﬁcation" where Crossref has "verification".
var ligatures = strings.NewReplacer("ﬁ", "fi", "ﬂ", "fl", "ﬀ", "ff", "ﬃ", "ffi", "ﬄ", "ffl")

// greek are the letters titles have as a sign or by name: "Low-Γ" is
// "Low-{Gamma}" where a database cannot print it.
var greek = strings.NewReplacer(
	"α", "alpha", "β", "beta", "γ", "gamma", "δ", "delta", "ε", "epsilon", "ζ", "zeta",
	"η", "eta", "θ", "theta", "κ", "kappa", "λ", "lambda", "μ", "mu", "ν", "nu",
	"ξ", "xi", "π", "pi", "ρ", "rho", "σ", "sigma", "τ", "tau", "φ", "phi",
	"χ", "chi", "ψ", "psi", "ω", "omega")

// accents are the accented letters of European names, which records and
// entries keep or drop: "Álvarez" and "Alvarez" are one author.
var accents = strings.NewReplacer(
	"á", "a", "à", "a", "â", "a", "ä", "a", "ã", "a", "å", "a", "ā", "a", "ă", "a", "ą", "a",
	"ç", "c", "ć", "c", "č", "c", "ď", "d", "đ", "d",
	"é", "e", "è", "e", "ê", "e", "ë", "e", "ē", "e", "ė", "e", "ę", "e", "ě", "e", "ğ", "g",
	"í", "i", "ì", "i", "î", "i", "ï", "i", "ī", "i", "ı", "i", "ł", "l", "ñ", "n", "ń", "n", "ň", "n",
	"ó", "o", "ò", "o", "ô", "o", "ö", "o", "õ", "o", "ø", "o", "ō", "o", "ő", "o", "ř", "r",
	"ś", "s", "š", "s", "ş", "s", "ș", "s", "ß", "ss", "ť", "t", "ţ", "t", "ț", "t",
	"ú", "u", "ù", "u", "û", "u", "ü", "u", "ū", "u", "ů", "u", "ű", "u", "ý", "y", "ÿ", "y",
	"ź", "z", "ż", "z", "ž", "z", "æ", "ae", "œ", "oe")

// texAccent is a letter with its accent as TeX sets it: "Costa-juss\`a".
var texAccent = regexp.MustCompile("\\\\[`'^\"~=.]\\{?(\\p{L})\\}?")

// words are the matching words of s, lower-cased, ligatures spelled out and
// accents dropped. A word is letters and digits, so "LLM-as-a-judge" and
// "LLM-as-a-Judge" agree, and punctuation PDFs move does not count.
func words(s string) []string {
	s = strings.ToLower(s)
	if strings.Contains(s, `\`) {
		s = texAccent.ReplaceAllString(s, "$1")
	}
	if utf8.RuneCountInString(s) != len(s) { // not all ASCII
		s = greek.Replace(accents.Replace(ligatures.Replace(strings.Map(withoutMarks, s))))
	}
	return strings.FieldsFunc(s, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.Is(unicode.N, r) })
}

// withoutMarks drops an accent written as a character of its own after its
// letter, which would break the word there.
func withoutMarks(r rune) rune {
	if unicode.Is(unicode.Mn, r) {
		return -1
	}
	return r
}

func wordSet(s string) map[string]bool {
	out := map[string]bool{}
	for _, w := range words(s) {
		out[w] = true
	}
	return out
}

func abs(n int) int {
	return max(n, -n)
}

// squash is a title's matching words run together, so two records of one
// work compare equal however they set case and punctuation.
func squash(title string) string { return strings.Join(words(title), "") }
