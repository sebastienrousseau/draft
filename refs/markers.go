// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package refs

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Marker is one in-text citation: the text that makes it and the entries
// it names, as labels, keys or author-year pairs.
type Marker struct {
	Text   string
	Labels []string
	Keys   []string
	Cites  []AuthorYear
}

// AuthorYear is one author-year citation: "Lu et al., 2024" is {Lu, 2024}.
type AuthorYear struct {
	Author string
	Year   int
	// Letter is "a" in "Lu et al., 2025a"; empty when there is none.
	Letter string
}

var (
	// numberedMarker is "[12]", "[3, 7]", "[3–5]" or "[AJMV98, Ka03]".
	numberedMarker = regexp.MustCompile(`\[((?:\d{1,4}(?:\s*[–-]\s*\d{1,4})?|[A-Z][A-Za-z+]*\s?\d{2,5}[a-z]?)(?:\s*,\s*(?:\d{1,4}(?:\s*[–-]\s*\d{1,4})?|[A-Z][A-Za-z+]*\s?\d{2,5}[a-z]?))*)\]`)
	// parenMarker is a parenthetical author-year citation, read further by
	// authorYears: "(Lu et al., 2024)", "(Smith and Jones, 2023; Lee, 2022)".
	parenMarker = regexp.MustCompile(`\(([^()]{4,240}?(?:1[89]|20)\d{2}[a-z]?(?:,\s*[a-z])*)\)`)
	// bracketMarker is the same in square brackets, where a comma may stand
	// between two citations: "[Koza, 1994, Mnih et al., 2015]".
	bracketMarker = regexp.MustCompile(`\[((?:e\.g\.,?\s+|see\s+|cf\.\s+)?\p{Lu}[^\[\]]{3,400}?(?:1[89]|20)\d{2}[a-z]?)\]`)
	yearComma     = regexp.MustCompile(`((?:1[89]|20)\d{2}[a-z]?),\s+(\p{L}[\p{L}'’-])`)
	// narrativeMarker is "Lu et al. (2024)", "Smith and Jones (2023)" or
	// "Artin [2011]".
	narrativeMarker = regexp.MustCompile(`\b(\p{Lu}[\p{L}'’-]+)(?:\s+et\s+al\.?|\s+(?:and|&)\s+\p{Lu}[\p{L}'’-]+)?\s+[(\[]((?:1[89]|20)\d{2})([a-z]?)[)\]]`)
	citeMarker      = regexp.MustCompile(`\\(?:cite[a-z]*|parencite|textcite)\*?(?:\[[^\]]*\])*\{([^}]*)\}`)
	// citation is one part of a parenthetical: names, a year, and any
	// further years of the same authors: "Smith, Lee & Fox, 2020, 2021a, b".
	citation = regexp.MustCompile(`^(?:(?:e\.g\.|i\.e\.|see|cf\.)[,\s]+)?(\p{Lu}[^,;]*?(?:(?:,\s+\p{Lu}[^,;&]*?)*,?\s+(?:and|&)\s+\p{Lu}[^,;]*?)?)(?:\s+et\s+al\.?)?,?\s+((?:1[89]|20)\d{2})([a-z]?)((?:,\s*(?:(?:1[89]|20)\d{2}[a-z]?|[a-z]))*)$`)
	// notAuthor is what stands before a year without being a name: a month, a
	// table's or a permit's number.
	notAuthor = regexp.MustCompile(`\d|^Accessed\b|\b(?:January|February|March|April|May|June|July|August|September|October|November|December)$`)
)

// Markers finds numbered, LaTeX and author-year citation markers in text.
func Markers(text string) []Marker {
	var out []Marker
	for _, m := range numberedMarker.FindAllStringSubmatch(text, -1) {
		out = append(out, Marker{Text: m[0], Labels: expandLabels(m[1])})
	}
	for _, m := range citeMarker.FindAllStringSubmatch(text, -1) {
		out = append(out, Marker{Text: m[0], Keys: splitList(m[1])})
	}
	out = append(out, enclosed(text)...)
	for _, m := range narrativeMarker.FindAllStringSubmatch(text, -1) {
		out = append(out, Marker{Text: m[0], Cites: []AuthorYear{{Author: leadAuthor(m[1]), Year: atoi(m[2]), Letter: m[3]}}})
	}
	return out
}

// enclosed finds the author-year citations set in brackets of either kind.
func enclosed(text string) []Marker {
	var out []Marker
	for _, m := range parenMarker.FindAllStringSubmatchIndex(text, -1) {
		if namesMeeting(text[:m[0]], text[m[2]:m[3]]) {
			continue
		}
		if cites := authorYears(text[m[2]:m[3]]); len(cites) > 0 {
			out = append(out, Marker{Text: text[m[0]:m[1]], Cites: cites})
		}
	}
	for _, m := range bracketMarker.FindAllStringSubmatch(text, -1) {
		if cites := authorYears(m[1]); len(cites) > 0 {
			out = append(out, Marker{Text: m[0], Cites: cites})
		}
	}
	return out
}

var (
	meetingBefore = regexp.MustCompile(`(?i)\b(?:conference|proceedings|symposium|workshop|congress|meeting)\b[^.;()]*$`)
	meetingName   = regexp.MustCompile(`^\p{Lu}[\p{L}-]*\p{Lu}[\p{L}-]*\s+\d{4}$`)
)

// namesMeeting reports a parenthetical that gives a meeting's short name and
// year and cites nothing: "Conference on Neural Information Processing Systems
// (NeurIPS 2026)".
func namesMeeting(before, inner string) bool {
	return meetingName.MatchString(inner) && meetingBefore.MatchString(before)
}

// expandLabels turns "3, 7–9" into 3, 7, 8, 9. A range is capped so a
// garbled "[1–9999]" cannot make thousands of labels.
func expandLabels(s string) []string {
	var out []string
	for _, part := range splitList(s) {
		lo, hi, ok := numberRange(part)
		if !ok || hi-lo > maxRange {
			out = append(out, part)
			continue
		}
		for offset := range hi - lo + 1 {
			out = append(out, strconv.Itoa(lo+offset))
		}
	}
	return out
}

const maxRange = 50

func numberRange(part string) (lo, hi int, ok bool) {
	a, b, isRange := strings.Cut(strings.ReplaceAll(part, "–", "-"), "-")
	lo, err := strconv.Atoi(strings.TrimSpace(a))
	if err != nil {
		return 0, 0, false
	}
	if !isRange {
		return lo, lo, true
	}
	hi, err = strconv.Atoi(strings.TrimSpace(b))
	return lo, hi, err == nil && hi >= lo
}

func splitList(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// authorYears reads the citations of a parenthetical, or none when it is
// not one: "(see Table 2, 2024)" has no author.
func authorYears(inner string) []AuthorYear {
	var out []AuthorYear
	for _, part := range strings.Split(yearComma.ReplaceAllString(inner, "$1; $2"), ";") {
		m := citation.FindStringSubmatch(strings.TrimSpace(part))
		if m == nil || notAuthor.MatchString(m[1]) {
			continue // "see Table 2" among citations leaves the others
		}
		c := AuthorYear{Author: leadAuthor(m[1]), Year: atoi(m[2]), Letter: m[3]}
		out = append(append(out, c), furtherYears(c, m[4])...)
	}
	return out
}

// furtherYears is c at each year or letter after its first: "2021a, b".
func furtherYears(c AuthorYear, rest string) []AuthorYear {
	var out []AuthorYear
	for _, y := range splitList(rest) {
		if len(y) >= 4 {
			c.Year, c.Letter = atoi(y[:4]), y[4:]
		} else {
			c.Letter = y
		}
		out = append(out, c)
	}
	return out
}

// leadAuthor is the first author of "Smith and Jones" or "Smith & Jones",
// or a corporate author whole.
func leadAuthor(names string) string {
	for _, sep := range []string{", ", " and ", " & "} {
		if i := strings.Index(names, sep); i != -1 {
			names = names[:i]
		}
	}
	return possessive.ReplaceAllString(strings.TrimSpace(names), "")
}

// possessive ends the name in "Kövecses’s (2010) domains".
var possessive = regexp.MustCompile(`['’]s$`)

// Cited is the IDs of the references the markers in text name, in order
// and without repeats. A marker that names no reference, or more than one
// for one author-year pair, links nothing: a citation is either certain or
// it is left out.
func Cited(text string, list []Reference) []string {
	var out []string
	seen := map[string]bool{}
	add := func(r Reference) {
		if !seen[r.ID] {
			seen[r.ID] = true
			out = append(out, r.ID)
		}
	}
	for _, m := range Markers(text) {
		for _, r := range resolveMarker(m, list) {
			add(r)
		}
	}
	return out
}

func resolveMarker(m Marker, list []Reference) []Reference {
	var out []Reference
	for _, p := range m.parts() {
		out = append(out, p.entry(list)...)
	}
	return out
}

// part is one thing a marker names: a label, a key or an author-year
// citation, and how an entry is told to be it.
type part struct {
	text    string
	label   bool
	matches func(Reference) bool
	// exactly is a stricter match that settles between several, or nil.
	exactly func(Reference) bool
}

// entry is the one reference the part names, or nothing.
func (p part) entry(list []Reference) []Reference {
	if hit := only(list, p.matches); hit != nil || p.exactly == nil {
		return hit
	}
	return only(list, p.exactly)
}

func (m Marker) parts() []part {
	var out []part
	for _, label := range m.Labels {
		out = append(out, part{text: label, label: true, matches: labelIs(label)})
	}
	for _, key := range m.Keys {
		out = append(out, part{text: key, matches: keyIs(key)})
	}
	for _, c := range m.Cites {
		out = append(out, part{text: c.Author + ", " + strconv.Itoa(c.Year) + c.Letter, matches: citedAs(c), exactly: lettered(c)})
	}
	return out
}

func labelIs(label string) func(Reference) bool {
	return func(r Reference) bool {
		return r.Label == label
	}
}

func keyIs(key string) func(Reference) bool {
	return func(r Reference) bool {
		return r.Key == key
	}
}

func citedAs(c AuthorYear) func(Reference) bool {
	return func(r Reference) bool {
		return citesEntry(c, r)
	}
}

// lettered matches the entry whose year carries the citation's letter, or no
// letter when it gives none: a list may hold "2026" beside "2026a".
func lettered(c AuthorYear) func(Reference) bool {
	return func(r Reference) bool {
		return citesEntry(c, r) && r.YearLetter == c.Letter
	}
}

// only is the one reference that matches, or nothing when none or several do.
func only(list []Reference, match func(Reference) bool) []Reference {
	var hit []Reference
	for _, r := range list {
		if match(r) {
			hit = append(hit, r)
		}
	}
	if len(hit) != 1 {
		return nil
	}
	return hit
}

// sameAuthor compares an entry's first author with a marker's by their
// last words, folding Unicode hyphens and curly apostrophes so PDF line
// typography never breaks a citation match (F198).
func sameAuthor(entry, marker string) bool {
	return entry != "" && strings.EqualFold(foldAuthorPunct(surname(entry)), foldAuthorPunct(surname(marker)))
}

var authorPunct = strings.NewReplacer("\u2010", "-", "\u2011", "-", "\u2012", "-", "\u2013", "-", "\u2019", "'")

func foldAuthorPunct(s string) string { return authorPunct.Replace(s) }

// surname is a name's last word that is no initial, or its last word when it
// has nothing else: "Meta" of "Meta AI", which a list's entry is read as too.
func surname(name string) string {
	if words := nameWords(name); len(words) > 0 {
		return words[len(words)-1]
	}
	return lastWord(name)
}

func lastWord(s string) string {
	words := strings.Fields(s)
	if len(words) == 0 {
		return ""
	}
	return words[len(words)-1]
}

// StripMarkers is text without its citation markers, and without the space
// each leaves before punctuation: "Routing helps (Lu et al., 2024)." is
// "Routing helps.".
func StripMarkers(text string) string {
	for _, m := range Markers(text) {
		text = strings.Replace(text, m.Text, "", 1)
	}
	return markerGap.Replace(strings.Join(strings.Fields(text), " "))
}

// markerGap closes the space a removed marker leaves before punctuation.
var markerGap = strings.NewReplacer(" ,", ",", " .", ".", " ;", ";", " :", ":")

// citesEntry reports whether an author-year citation names r: the same
// year and first author, and the same letter when both give one, so
// "2025a" and "2025b" are two works.
func citesEntry(c AuthorYear, r Reference) bool {
	if r.Year != c.Year || !sameAuthor(r.FirstAuthor, c.Author) {
		return false
	}
	return c.Letter == "" || r.YearLetter == "" || c.Letter == r.YearLetter
}

// Entries is the references m names in list, each part of it resolved to
// the one entry that matches.
func (m Marker) Entries(list []Reference) []Reference { return resolveMarker(m, list) }

// Unresolved is the parts of m that name no entry of list, or a label or key
// that several share. A citation naming nothing is the commonest sign of a
// reference list edited after the text, or a citation made up.
//
// An author and year that several entries share is left out: APA tells them
// apart by initials, "X. Huang et al., 2023", and each of them exists. So is a
// label when no entry has one of its kind: "[G22]" in a paper whose list is
// numbered, or has no labels, is a label of the paper's own.
func (m Marker) Unresolved(list []Reference) []string {
	var out []string
	for _, p := range m.parts() {
		if p.label && !hasLabelLike(list, p.text) {
			continue
		}
		if p.exactly != nil && slices.ContainsFunc(list, p.matches) {
			continue
		}
		if len(p.entry(list)) == 0 {
			out = append(out, p.text)
		}
	}
	return out
}

// Mentioned is the IDs of every entry of list the marker can mean, those it
// shares an author and year with included.
func (m Marker) Mentioned(list []Reference) []string {
	var out []string
	for _, p := range m.parts() {
		for _, r := range list {
			if p.matches(r) {
				out = append(out, r.ID)
			}
		}
	}
	return out
}

// hasLabelLike reports an entry whose label is a number when label is one,
// and is not when it is not.
func hasLabelLike(list []Reference, label string) bool {
	return slices.ContainsFunc(list, func(r Reference) bool {
		return r.Label != "" && startsWithDigit(r.Label) == startsWithDigit(label)
	})
}

func startsWithDigit(s string) bool { return s[0] >= '0' && s[0] <= '9' }

// superscript is a citation set as a superscript, which a PDF's text runs onto
// the word before it: "genotypes5,8–10." or "axis1.".
var superscript = regexp.MustCompile(`\p{Ll}{3}[)”’"]?[.,]?(\d{1,3}(?:[,–-]\d{1,3})*)(?:[\s.,;:)]|$)`)

// Superscripts is the labels that text cites as superscripts. Which sentence
// each belongs to is not certain: the number may stand before the full stop or
// after it, so they tell that an entry is cited and not where.
func Superscripts(text string) []string {
	var out []string
	for _, m := range superscript.FindAllStringSubmatch(text, -1) {
		out = append(out, expandLabels(m[1])...)
	}
	return out
}
