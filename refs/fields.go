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
	// pageOfDOI is a DOI with the page of it a publisher's link names:
	// "10.3389/fphy.2019.00245/full".
	pageOfDOI = regexp.MustCompile(`^(10\.\d+/.+)/(?:abstract|e?pdf|full|fulltext|html)$`)
	// arxivPat is a new-style id after "arXiv:" or in an arxiv.org link,
	// or an old-style one ("hep-th/9711200").
	arxivPat = regexp.MustCompile(`(?i)(?:arxiv[:\s]*|arxiv\.org/(?:abs|pdf)/(?:[a-z-]+/)?)(\d{4}\.\d{4,5}(?:v\d+)?|[a-z-]+(?:\.[A-Z]{2})?/\d{7})`)
	urlPat   = regexp.MustCompile(`https?://[^\s"<>]+`)
	// accessed is a retrieval date, whose year is not the entry's.
	accessed = regexp.MustCompile(`(?i)(?:accessed|retrieved|visited)(?: on)?:?\s*[^.;]*`)
	// yearIn are the places a year of publication sits, strongest first:
	// "(2020)" in APA and Nature, ". 2026. " in ACM and ACL, whose full
	// stop some lists double.
	yearIn = []*regexp.Regexp{
		regexp.MustCompile(`\(((?:1[89]|20)\d{2})([a-z]?)\)`),
		regexp.MustCompile(`\.\s((?:1[89]|20)\d{2})([a-z]?)\.{1,2}(?:\s|$)`),
	}
	// yearVolume is a year with its volume after it: "1998;53(6)", which is
	// never part of a title.
	yearVolume = regexp.MustCompile(`\b((?:1[89]|20)\d{2})([a-z]?);\s?\d`)
	anyYear    = regexp.MustCompile(`\b((?:1[89]|20)\d{2})([a-z]?)\b`)
	// yearSet is where a style sets the year, surest first.
	yearSet = append([]*regexp.Regexp{yearVolume}, yearIn...)
	// quotedTitle is a title in quotation marks, as IEEE sets it.
	quotedTitle = regexp.MustCompile(`[“"]([^”"]{8,300}?)[,.]?[”"]`)
	// singleQuoted is a title in single quotation marks after a year, as
	// Harvard sets it: "(2018) 'Title', Journal". The closing mark comes
	// before punctuation, so an apostrophe does not end the title.
	singleQuoted = regexp.MustCompile(`\(\d{4}[a-z]?\)[.,]?\s['‘](.{8,300}?)[,.]?['’][,.]\s`)
	// doubleStop is the full stop of "et al." with the one that ends the
	// author list after it. Read as two, the title after them is missed.
	doubleStop = regexp.MustCompile(`(\bet al\.)\.\s`)
	// notATitle opens text that is a link, an identifier or punctuation.
	// Pages after a year (". 2024. 2712-2727") are not one either.
	notATitle = regexp.MustCompile(`(?i)^(?:url\b|https?:|doi\b|doi:|arxiv\b|[,;:.(\[]|[\d\s:.–-]+$)`)
	// trailing is punctuation a regexp takes with an identifier or link
	// that belongs to the sentence around it.
	trailing = ".,;:)]}"
)

// fields reads what an entry says about itself. Each field is a stretch of
// the entry's text, or empty.
func fields(text string) Reference {
	ref := Reference{
		DOI:   pageOfDOI.ReplaceAllString(strings.TrimRight(firstMatch(doiPat, text, 0), trailing), "$1"),
		ArXiv: strings.TrimRight(firstNonEmpty(firstMatch(arxivPat, text, 1), firstMatch(mirrored, text, 1)), trailing),
		ISBN:  firstISBN(text),
	}
	ref.URL = firstLink(text)
	ref.Title = firstNonEmpty(linkedTitle(text), title(doubleStop.ReplaceAllString(text, "$1 ")))
	ref.Year, ref.YearLetter = yearOutside(ref.Title, text)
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

// yearOutside is the entry's year read past its title, which can carry one of
// its own ("Uses and abuses of Bull's (1995) data"). The title's counts only
// when the entry has no other.
func yearOutside(title, text string) (int, string) {
	if y, letter := year(strings.Replace(text, title, strings.Repeat(" ", len(title)), 1)); y != 0 {
		return y, letter
	}
	return year(text)
}

// year is the entry's year of publication: where a style puts it, or else
// the last year in the entry that is not part of an identifier, a link or
// a retrieval date.
//
// letter is the letter a list adds to tell one author's works of a year
// apart: "a" for "2025a".
func year(text string) (int, string) {
	isbn := firstISBN(text) // its digits, and no year run on after them
	plain := blank(strings.Replace(text, isbn, strings.Repeat(" ", len(isbn)), 1), doiPat, arxivPat, urlPat, accessed)
	for _, pat := range yearSet {
		if m := pat.FindStringSubmatch(plain); m != nil {
			return atoi(m[1]), m[2]
		}
	}
	all := anyYear.FindAllStringSubmatch(plain, -1)
	if len(all) == 0 {
		return 0, ""
	}
	last := all[len(all)-1]
	return atoi(last[1]), last[2]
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
// colon that ends an LNCS author list ("Liu, J., Schoar, A.: Title.") or a
// corporate author; after an initials-first list, up to the next comma
// ("D. He, J. Doe, Title, Venue"); or else the sentence after the authors. A candidate that opens with a link
// or punctuation is the venue's tail, not a title.
func title(text string) string {
	if quoted := firstNonEmpty(firstMatch(quotedTitle, text, 1), firstMatch(singleQuoted, text, 1)); quoted != "" {
		return strings.TrimSpace(quoted)
	}
	for _, at := range []func(string) int{afterPattern(vancouverAuthors), oneVancouver, afterPattern(yearIn[1]), afterPattern(yearIn[0]), afterPattern(lncsAuthors), afterPattern(corporateAuthor)} {
		if end := at(text); end != 0 {
			if t := sentence(strings.TrimLeft(text[end:], ". ")); t != "" {
				return t
			}
		}
	}
	if end := initialsFirstAuthors(text); end != 0 {
		if t := clause(text[end:]); t != "" {
			return t
		}
	}
	if end := listEnd(surnameFirst, nextSurnameFirst, text); end != 0 {
		if t := sentence(text[end:]); t != "" {
			return t
		}
	}
	if end := authorsEnd(text); end != 0 {
		return sentence(strings.TrimLeft(text[end:], ". "))
	}
	return ""
}

var (
	// lncsAuthors is an author list that ends in an initial and a colon.
	lncsAuthors = regexp.MustCompile(`^[^:]{0,300}?\p{Lu}\.:\s`)
	// vancouverAuthors is a list of two authors or more that gives initials
	// last and without full stops, as medicine sets it: "Lane PCR, Gobet F.
	// Title." One author alone reads like a title that ends in "AI"; see
	// oneVancouver.
	vancouverAuthors = regexp.MustCompile(strings.Join([]string{`^(?:`, vancouverName, `,\s)+(?:`, vancouverName, `|et al)\.\s`}, ""))
	// loneAuthor is one such author, "Lane P. ", and yearAndVolume the end of
	// a journal reference in that style: "2013;35(1)", "2013;35:9", "2013(3):50".
	loneAuthor    = regexp.MustCompile(`^[\p{L}'’‐-]+\s\p{Lu}{1,3}\.\s`)
	yearAndVolume = regexp.MustCompile(`\b(?:1[89]|20)\d{2}(?:;\s?\d{1,4}[(:]|\(\d{1,4}\):)`)
	// corporateAuthor is an organisation named before a colon, as in
	// "Basel Committee on Banking Supervision: Basel III: ...".
	corporateAuthor = regexp.MustCompile(`^\p{Lu}[^:.,()\d]{2,60}:\s`)
	// initialsFirst is an author list that gives initials first and ends
	// in a comma before the title, as Elsevier and the mathematics journals
	// set it: "D. Bartoli, T. Héger, and M. Takáts, On the metric ...".
	initialsFirst = regexp.MustCompile(strings.Join([]string{`^(?:`, initialsName, `(?:,\s(?:and\s)?|\sand\s))*`, initialsName, `,\s`}, ""))
	// anotherAuthor opens text that is still the author list.
	anotherAuthor = regexp.MustCompile(`^(?:and\s|\p{Lu}\.)`)
	// surnameFirst is an author list that gives the surname first and ends
	// in initials before the title, as Nature and ICML set it: "Holzner,
	// N., Maier, S. & Feuerriegel, S. Generative AI ...".
	surnameFirst = regexp.MustCompile(strings.Join([]string{`^(?:`, surnameName, `(?:,\s(?:and\s|&\s)?|,?\s(?:and|&)\s))*`, surnameName, `\s`}, ""))
	// nextSurnameFirst opens text that is still such a list.
	nextSurnameFirst = regexp.MustCompile(strings.Join([]string{`^(?:and\s|&\s|`, surnameName, `)`}, ""))
	// titleTail is what a title candidate carries past its end: a volume,
	// pages, an edition, or a parenthesis with a year in it.
	titleTail = regexp.MustCompile(`(?:,\s(?:volume|vol\.|pages|pp\.)\s.*|\s\((?:\d+(?:st|nd|rd|th)\s+ed\.|[^()]*\b(?:1[89]|20)\d{2}[a-z]?\b)[^)]*\)?.*|,\s(?:1[89]|20)\d{2}[a-z]?)$`)
)

// initialsName is one author written "J. C. Polkinghorne", "S.-C. Dai" or
// "R. de Joannis de Verclos".
const initialsName = `\p{Lu}\.(?:\s?-?\p{Lu}\.)*\s(?:[\p{L}'’-]+\s){0,3}\p{Lu}[\p{L}'’-]+`

// vancouverName is one author written "Lane PCR" or "de la Cruz M".
const vancouverName = `(?:[\p{L}'’‐-]+\s){1,4}\p{Lu}{1,3}`

// surnameName is one author written "Brown, T. B." or "Alam, M.S.".
// A surname is one word, so a full name ("Waleed Hilal, S. Andrew
// Gadsden") does not read as a surname and its initials.
const surnameName = `\p{Lu}[\p{L}'’-]+,\s\p{Lu}\.(?:\s?-?\p{Lu}\.)*`

// initialsFirstAuthors is where an initials-first author list ends, or 0
// when text does not open with one or the match stops inside it.
func initialsFirstAuthors(text string) int {
	return listEnd(initialsFirst, anotherAuthor, text)
}

// listEnd is where the author list list matches at the start of text
// ends, or 0 when there is none or more of the list follows, which means
// the match stopped inside it.
func listEnd(list, more *regexp.Regexp, text string) int {
	loc := list.FindStringIndex(text)
	if loc == nil || more.MatchString(text[loc[1]:]) {
		return 0
	}
	return loc[1]
}

// oneVancouver is where the only author of a journal reference set as
// medicine does ends, or 0.
func oneVancouver(text string) int {
	if !yearAndVolume.MatchString(text) {
		return 0
	}
	return afterPattern(loneAuthor)(text)
}

// clause is s up to its first comma or full stop, if it reads as a
// title: the title of an initials-first entry ends at either, and a
// question mark inside it ("Are You a Real Software Engineer? Best
// Practices ...") does not end it.
func clause(s string) string {
	s = strings.TrimSpace(strings.TrimLeftFunc(s, unicode.IsControl))
	for _, sep := range []string{", ", ". "} {
		if i := strings.Index(s, sep); i != -1 {
			s = s[:i]
		}
	}
	s = strings.TrimSpace(titleTail.ReplaceAllString(s, ""))
	if len(s) < 8 || notATitle.MatchString(s) {
		return ""
	}
	return s
}

func afterPattern(pat *regexp.Regexp) func(string) int {
	return func(text string) int {
		if loc := pat.FindStringIndex(text); loc != nil {
			return loc[1]
		}
		return 0
	}
}

// sentence is s up to its first sentence end, without a tail that is not
// title, if it reads as a title.
func sentence(s string) string {
	s = strings.TrimSpace(strings.TrimLeftFunc(s, unicode.IsControl))
	if end := sentenceEnd(s); end != -1 {
		s = s[:end]
	}
	s = strings.TrimSpace(titleTail.ReplaceAllString(s, ""))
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
	if end := oneVancouver(text); end != 0 {
		seg = seg[:end]
	}
	if i := strings.IndexAny(seg, ",;("); i != -1 {
		seg = seg[:i]
	}
	for _, sep := range []string{" and ", " et al", " & "} {
		if i := strings.Index(seg, sep); i != -1 {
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
