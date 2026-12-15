// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package refs

import (
	"regexp"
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
	parenMarker = regexp.MustCompile(`\(([^()]{4,240}?(?:1[89]|20)\d{2}[a-z]?)\)`)
	// narrativeMarker is "Lu et al. (2024)" or "Smith and Jones (2023)".
	narrativeMarker = regexp.MustCompile(`\b(\p{Lu}[\p{L}'’-]+)(?:\s+et\s+al\.?|\s+(?:and|&)\s+\p{Lu}[\p{L}'’-]+)?\s+\(((?:1[89]|20)\d{2})([a-z]?)\)`)
	citeMarker      = regexp.MustCompile(`\\(?:cite[a-z]*|parencite|textcite)\*?(?:\[[^\]]*\])*\{([^}]*)\}`)
	// citation is one part of a parenthetical: names, then a year.
	citation = regexp.MustCompile(`^(?:(?:e\.g\.|i\.e\.|see|cf\.)[,\s]+)?(\p{Lu}[^,;]*?)(?:\s+et\s+al\.?)?,?\s+((?:1[89]|20)\d{2})([a-z]?)$`)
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
	for _, m := range parenMarker.FindAllStringSubmatch(text, -1) {
		if cites := authorYears(m[1]); len(cites) > 0 {
			out = append(out, Marker{Text: m[0], Cites: cites})
		}
	}
	for _, m := range narrativeMarker.FindAllStringSubmatch(text, -1) {
		out = append(out, Marker{Text: m[0], Cites: []AuthorYear{{Author: m[1], Year: atoi(m[2]), Letter: m[3]}}})
	}
	return out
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
	for _, part := range strings.Split(inner, ";") {
		m := citation.FindStringSubmatch(strings.TrimSpace(part))
		if m == nil {
			return nil
		}
		out = append(out, AuthorYear{Author: leadAuthor(m[1]), Year: atoi(m[2]), Letter: m[3]})
	}
	return out
}

// leadAuthor is the first author of "Smith and Jones" or "Smith & Jones",
// or a corporate author whole.
func leadAuthor(names string) string {
	for _, sep := range []string{" and ", " & "} {
		if i := strings.Index(names, sep); i != -1 {
			names = names[:i]
		}
	}
	return strings.TrimSpace(names)
}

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
		out = append(out, only(list, p.matches)...)
	}
	return out
}

// part is one thing a marker names: a label, a key or an author-year
// citation, and how an entry is told to be it.
type part struct {
	text    string
	matches func(Reference) bool
}

func (m Marker) parts() []part {
	var out []part
	for _, label := range m.Labels {
		out = append(out, part{label, labelIs(label)})
	}
	for _, key := range m.Keys {
		out = append(out, part{key, keyIs(key)})
	}
	for _, c := range m.Cites {
		out = append(out, part{c.Author + ", " + strconv.Itoa(c.Year) + c.Letter, citedAs(c)})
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
// last words: an entry gives "Lab" for "Technion-Kishony Lab. (2024)."
// where the marker says "(Technion-Kishony Lab, 2024)".
func sameAuthor(entry, marker string) bool {
	return entry != "" && strings.EqualFold(lastWord(entry), lastWord(marker))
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

// Unresolved is the parts of m that name no single entry of list: a label,
// key or author-year citation that matches none of them, or several. A
// citation naming nothing is the commonest sign of a reference list edited
// after the text, or a citation made up.
func (m Marker) Unresolved(list []Reference) []string {
	var out []string
	for _, p := range m.parts() {
		if len(only(list, p.matches)) == 0 {
			out = append(out, p.text)
		}
	}
	return out
}
