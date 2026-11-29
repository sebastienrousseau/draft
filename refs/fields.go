// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package refs

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

var (
	doiPat = regexp.MustCompile(`\b10\.\d{4,9}/[^\s"<>]+`)
	// arxivPat is a new-style id after "arXiv:" or in an arxiv.org link,
	// or an old-style one ("hep-th/9711200").
	arxivPat = regexp.MustCompile(`(?i)(?:arxiv[:\s]*|arxiv\.org/(?:abs|pdf)/)(\d{4}\.\d{4,5}(?:v\d+)?|[a-z-]+(?:\.[A-Z]{2})?/\d{7})`)
	urlPat   = regexp.MustCompile(`https?://[^\s"<>]+`)
	// accessed is a retrieval date, whose year is not the entry's.
	accessed = regexp.MustCompile(`(?i)(?:accessed|retrieved|visited)(?: on)?:?\s*[^.;]*`)
	// yearIn are the places a year of publication sits, strongest first:
	// "(2020)" in APA and Nature, ". 2026. " in ACM and ACL.
	yearIn = []*regexp.Regexp{
		regexp.MustCompile(`\(((?:1[89]|20)\d{2})[a-z]?\)`),
		regexp.MustCompile(`\.\s((?:1[89]|20)\d{2})[a-z]?\.(?:\s|$)`),
	}
	anyYear = regexp.MustCompile(`\b((?:1[89]|20)\d{2})[a-z]?\b`)
	// quotedTitle is a title in quotation marks, as IEEE sets it.
	quotedTitle = regexp.MustCompile(`[“"]([^”"]{8,300}?)[,.]?[”"]`)
	// notATitle opens text that is a link, an identifier or punctuation.
	notATitle = regexp.MustCompile(`(?i)^(?:url\b|https?:|doi\b|doi:|arxiv\b|[,;:.(\[])`)
	// trailing is punctuation a regexp takes with an identifier or link
	// that belongs to the sentence around it.
	trailing = ".,;:)]}"
)

// fields reads what an entry says about itself. Each field is a stretch of
// the entry's text, or empty.
func fields(text string) Reference {
	ref := Reference{
		DOI:   strings.TrimRight(firstMatch(doiPat, text, 0), trailing),
		ArXiv: strings.TrimRight(firstMatch(arxivPat, text, 1), trailing),
	}
	ref.URL = firstLink(text)
	ref.Year = year(text)
	ref.Title = title(text)
	ref.FirstAuthor = firstAuthor(text)
	return ref
}

func firstMatch(pat *regexp.Regexp, s string, group int) string {
	if m := pat.FindStringSubmatch(s); m != nil {
		return m[group]
	}
	return ""
}

// firstLink is the first link that is not a DOI or arXiv link, which the
// DOI and ArXiv fields already carry.
func firstLink(text string) string {
	for _, u := range urlPat.FindAllString(text, -1) {
		if !strings.Contains(u, "doi.org/") && !strings.Contains(u, "arxiv.org/") {
			return strings.TrimRight(u, trailing)
		}
	}
	return ""
}

// year is the entry's year of publication: where a style puts it, or else
// the last year in the entry that is not part of an identifier, a link or
// a retrieval date.
func year(text string) int {
	plain := blank(text, doiPat, arxivPat, urlPat, accessed)
	for _, pat := range yearIn {
		if m := pat.FindStringSubmatch(plain); m != nil {
			return atoi(m[1])
		}
	}
	all := anyYear.FindAllStringSubmatch(plain, -1)
	if len(all) == 0 {
		return 0
	}
	return atoi(all[len(all)-1][1])
}

// blank replaces what each pattern matches with spaces of the same length,
// so positions in the result are positions in text.
func blank(text string, pats ...*regexp.Regexp) string {
	for _, pat := range pats {
		text = pat.ReplaceAllStringFunc(text, func(m string) string { return strings.Repeat(" ", len(m)) })
	}
	return text
}

func atoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

// title is the entry's title: in quotation marks (IEEE); after the year
// in ACM and ACL (". 2026. Title.") or APA ("(2020). Title."); after the
// colon that ends an LNCS author list ("Liu, J., Schoar, A.: Title."); or
// else the sentence after the authors. A candidate that opens with a link
// or punctuation is the venue's tail, not a title.
func title(text string) string {
	if m := quotedTitle.FindStringSubmatch(text); m != nil {
		return strings.TrimSpace(m[1])
	}
	for _, at := range []func(string) int{afterPattern(yearIn[1]), afterPattern(yearIn[0]), afterPattern(lncsAuthors), authorsEnd} {
		if end := at(text); end > 0 {
			if t := sentence(strings.TrimLeft(text[end:], ". ")); t != "" {
				return t
			}
		}
	}
	return ""
}

// lncsAuthors is an author list that ends in an initial and a colon.
var lncsAuthors = regexp.MustCompile(`^[^:]{0,300}?\p{Lu}\.:\s`)

func afterPattern(pat *regexp.Regexp) func(string) int {
	return func(text string) int {
		if loc := pat.FindStringIndex(text); loc != nil {
			return loc[1]
		}
		return 0
	}
}

// sentence is s up to its first sentence end, if it reads as a title.
func sentence(s string) string {
	s = strings.TrimSpace(s)
	if end := sentenceEnd(s); end > 0 {
		s = s[:end]
	}
	if len(s) < 8 || notATitle.MatchString(s) {
		return ""
	}
	return s
}

// sentenceEnd is where the first sentence of s ends: a full stop, question
// mark or exclamation mark followed by a space, or the end.
func sentenceEnd(s string) int {
	for i := 0; i+1 < len(s); i++ {
		if strings.ContainsRune(".?!", rune(s[i])) && s[i+1] == ' ' {
			if s[i] == '.' {
				return i
			}
			return i + 1
		}
	}
	return -1
}

// authorsEnd is where the author list of "A. Smith and J. Doe. Title. ..."
// ends: after the first full stop that follows a word, not an initial.
func authorsEnd(text string) int {
	for i := 1; i+1 < len(text); i++ {
		if text[i] != '.' || text[i+1] != ' ' {
			continue
		}
		start := strings.LastIndexAny(text[:i], " .-") + 1
		if i-start > 1 {
			return i + 2
		}
	}
	return 0
}

// firstAuthor is the first author's surname: the word before the first
// comma in "D. He, ..." or "Zheng, L. ...", the last word of a first
// author written "Lianmin Zheng", or a corporate author whole.
func firstAuthor(text string) string {
	seg := text
	if i := strings.IndexAny(seg, ",;("); i >= 0 {
		seg = seg[:i]
	}
	for _, sep := range []string{" and ", " et al", " & "} {
		if i := strings.Index(seg, sep); i >= 0 {
			seg = seg[:i]
		}
	}
	if i := authorsEnd(seg + " "); i > 0 {
		seg = seg[:i-2]
	}
	words := nameWords(seg)
	if len(words) == 0 {
		return ""
	}
	if len(words) <= 2 {
		return words[len(words)-1]
	}
	// A corporate author is given whole, as the entry writes it, so it
	// stays a stretch of the entry.
	return strings.Trim(strings.TrimSpace(seg), ".&")
}

// nameWords are the words of an author segment without its initials.
func nameWords(seg string) []string {
	var out []string
	for _, w := range strings.Fields(seg) {
		w = strings.Trim(w, ".&")
		if w == "" || isInitials(w) {
			continue
		}
		out = append(out, w)
	}
	return out
}

// isInitials reports a word made of initials: "J", "J.-P", "JM".
func isInitials(w string) bool {
	letters := 0
	for _, r := range w {
		if unicode.IsUpper(r) {
			letters++
			continue
		}
		if r != '.' && r != '-' {
			return false
		}
	}
	return letters > 0 && letters <= 3
}
