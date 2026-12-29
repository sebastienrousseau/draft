// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package refs

import (
	"regexp"
	"strconv"
	"strings"
)

// entry is one reference as split from its list, before its fields are read.
type entry struct {
	text, label, key string
}

var (
	// bibitem opens an entry of a LaTeX thebibliography list.
	bibitem = regexp.MustCompile(`\\bibitem(?:\[[^\]]*\])?\{([^}]*)\}`)
	// bracketLabel opens an entry of a numbered or labelled list: "[12]",
	// "[AJMV98]", "[EO14306]".
	bracketLabel = regexp.MustCompile(`^\s*\[(\d{1,4}|[A-Z][A-Za-z+]*\s?\d{2,5}[a-z]?)\]\s*`)
	// dotLabel opens an entry of a list numbered "12. Author...". Three digits
	// at most: "2023. URL ..." then "2024. URL ..." are years, not entries.
	dotLabel = regexp.MustCompile(`^\s*(\d{1,3})\.\s+`)
	// superFootnote opens a policy-document footnote entry marked with Unicode
	// superscript digits ("¹ European Banking Authority...").
	superFootnote = regexp.MustCompile(`^\s*([¹²³⁴⁵⁶⁷⁸⁹⁰]{1,3})\s+`)
	// bullet opens an entry of a Markdown list, as Docling writes one.
	bullet = regexp.MustCompile(`^\s*[-*•]\s+`)
	// inlineLabel is a numbered label inside a line, after an entry's full
	// stop: some readers run a list's entries together ("...2024. [2] B.
	// Author..."). Each is put on a line of its own; the count-up rule then
	// keeps a stray "[2]" from opening an entry.
	inlineLabel = regexp.MustCompile(`\.\s+(\[\d{1,4}\]\s)`)
	// pageNumber is a line that is only a page number, which pdftotext
	// leaves between the entries on two pages.
	pageNumber = regexp.MustCompile(`^\s*\d{1,4}\s*$`)
	// hasYear marks an entry text that carries a year.
	hasYear = regexp.MustCompile(`\b(?:1[89]|20)\d{2}[a-z]?\b`)
)

// minListEntries is how many lines a marker style must open before a list
// is taken to use it, so one stray "[3]" in an author-year list does not.
const minListEntries = 3

// splitEntries cuts a reference list into its entries.
func splitEntries(list string) []entry {
	if bibitem.MatchString(list) {
		return splitBibitems(list)
	}
	lines := listLines(list)
	for _, split := range []func([]string) ([]entry, bool){splitBracketed, splitDotted, splitSuperscripts, splitBullets} {
		if entries, ok := split(lines); ok {
			return entries
		}
	}
	return splitAuthorYear(lines)
}

// listLines are a list's lines without the blank and page-number lines
// between them.
func listLines(list string) []string {
	var out []string
	for _, line := range strings.Split(inlineLabel.ReplaceAllString(list, ".\n$1"), "\n") {
		if strings.TrimSpace(line) == "" || pageNumber.MatchString(line) {
			continue
		}
		out = append(out, line)
	}
	return out
}

func splitBibitems(list string) []entry {
	locs := bibitem.FindAllStringSubmatchIndex(list, -1)
	out := make([]entry, 0, len(locs))
	for i, loc := range locs {
		end := len(list)
		if i+1 < len(locs) {
			end = locs[i+1][0]
		}
		text := fold(strings.Split(texMarkup.Replace(list[loc[1]:end]), "\n"))
		out = append(out, entry{text: text, key: list[loc[2]:loc[3]]})
	}
	return out
}

// texMarkup removes the markup a \bibitem entry carries, so its fields
// read as text: "\newblock", emphasis commands and grouping braces.
var texMarkup = strings.NewReplacer(`\newblock`, " ", `{\em `, "", `{\it `, "", `{\bf `, "", `\emph{`, "", `\textit{`, "", `\textbf{`, "", "{", "", "}", "", "~", " ", "``", "\"", "''", "\"")

// splitBracketed splits a list whose entries open with "[label]". Numeric
// labels must count up from the first, so a continuation line that happens
// to open with "[2]" does not start an entry.
func splitBracketed(lines []string) ([]entry, bool) {
	return splitLabelled(lines, bracketLabel)
}

// splitDotted splits a list numbered "1. ", "2. ", which must count up.
func splitDotted(lines []string) ([]entry, bool) {
	return splitLabelled(lines, dotLabel)
}

var superToASCII = strings.NewReplacer(
	"⁰", "0", "¹", "1", "²", "2", "³", "3", "⁴", "4",
	"⁵", "5", "⁶", "6", "⁷", "7", "⁸", "8", "⁹", "9",
)

func splitSuperscripts(lines []string) ([]entry, bool) {
	norm := make([]string, len(lines))
	matched := false
	for i, line := range lines {
		if m := superFootnote.FindStringSubmatchIndex(line); m != nil {
			matched = true
			norm[i] = superToASCII.Replace(line[m[2]:m[3]]) + ". " + line[m[1]:]
		} else {
			norm[i] = line
		}
	}
	if !matched {
		return nil, false
	}
	return splitDotted(norm)
}

func splitLabelled(lines []string, pat *regexp.Regexp) ([]entry, bool) {
	var out []entry
	var body []string
	label, last := "", 0
	flush := func() {
		if label != "" {
			out = append(out, entry{text: fold(body), label: label})
		}
	}
	for _, line := range lines {
		next, ok := opens(pat, line, last)
		if !ok {
			body = append(body, line)
			continue
		}
		flush()
		label, body = next, []string{pat.ReplaceAllString(line, "")}
		if n, err := strconv.Atoi(next); err == nil {
			last = n
		}
	}
	flush()
	return out, len(out) >= minListEntries || opensAtOne(pat, lines)
}

// opensAtOne reports a list that begins with its entry 1: a numbered list
// however short, where a stray label would come later or number otherwise.
func opensAtOne(pat *regexp.Regexp, lines []string) bool {
	if len(lines) == 0 {
		return false
	}
	m := pat.FindStringSubmatch(lines[0])
	return m != nil && m[1] == "1"
}

// opens reports whether line opens the next entry of a labelled list, and
// its label. A numeric label must be one more than the last, or the first.
func opens(pat *regexp.Regexp, line string, last int) (string, bool) {
	m := pat.FindStringSubmatch(line)
	if m == nil {
		return "", false
	}
	n, err := strconv.Atoi(m[1])
	if err != nil {
		return m[1], true
	}
	return m[1], n == last+1 || last == 0
}

func splitBullets(lines []string) ([]entry, bool) {
	var out []entry
	var body []string
	flush := func() {
		if len(body) > 0 {
			out = append(out, entry{text: fold(body)})
		}
	}
	for _, line := range lines {
		if bullet.MatchString(line) {
			flush()
			body = []string{bullet.ReplaceAllString(line, "")}
			continue
		}
		body = append(body, line)
	}
	flush()
	return out, len(out) >= minListEntries
}

// continuation opens a line that carries on an entry rather than starting
// one: a venue, a publisher's note, a page range or a link.
var continuation = regexp.MustCompile(`^\s*(?:In\s|Proc\b|Proceedings|Advances|arXiv|URL|Journal|Transactions|IEEE|ACM|Technical|Available|Accessed|Retrieved|pp\.|vol\.|doi|https?:|//|[a-z(\[])`)

// splitAuthorYear splits a list with no entry markers. An entry ends at a
// line that closes a sentence once the entry has a year, and the next
// entry starts on a line that does not read as a continuation.
func splitAuthorYear(lines []string) []entry {
	var out []entry
	var body []string
	for i, line := range lines {
		body = append(body, line)
		if i+1 < len(lines) && endsEntry(fold(body), lines[i+1]) {
			out = append(out, entry{text: fold(body)})
			body = nil
		}
	}
	if len(body) > 0 {
		out = append(out, entry{text: fold(body)})
	}
	return out
}

func endsEntry(text, next string) bool {
	if !hasYear.MatchString(text) {
		return false
	}
	closed := strings.HasSuffix(text, ".") || strings.HasSuffix(text, ")")
	return (closed && !continuation.MatchString(next)) || (opensAuthorList.MatchString(next) && !awaitsEditors.MatchString(text))
}

// awaitsEditors is an entry that ends "In" or "In:", so the names on the
// next line are the book's editors, not a new entry's authors.
var awaitsEditors = regexp.MustCompile(`(?i)\bin:?$`)

// opensAuthorList is a line that starts an author list: "B. Wang, C. Xu,"
// or "Kaplan, J., McCandlish,". It starts a new entry even when the last
// one ended in a link ("URL https://github.com/") rather than a full stop.
var opensAuthorList = regexp.MustCompile(`^\s*(?:\p{Lu}\.(?:\s?-?\p{Lu}\.)*\s\p{Lu}[\p{L}'’-]+,|\p{Lu}[\p{L}'’-]+,\s\p{Lu}\.(?:\s?-?\p{Lu}\.)*,)`)

// fold joins an entry's lines into one, with runs of space folded to one,
// so a field read from the entry is a stretch of it. A line that ends inside a link
// ("https:", ".../") joins the next without a space, so the link survives
// the PDF's line break.
func fold(lines []string) string {
	var b strings.Builder
	for _, line := range lines {
		line = strings.Join(strings.Fields(line), " ")
		if line == "" {
			continue
		}
		if b.Len() > 0 && !joinsTight(b.String(), line) {
			b.WriteByte(' ')
		}
		b.WriteString(line)
	}
	return b.String()
}

func joinsTight(prev, line string) bool {
	return strings.HasSuffix(prev, "/") || strings.HasSuffix(prev, "https:") || strings.HasSuffix(prev, "http:") || strings.HasPrefix(line, "//") || hyphenBrokenURL(prev)
}

func hyphenBrokenURL(prev string) bool {
	if !strings.HasSuffix(prev, "-") {
		return false
	}
	lastWord := prev
	if sp := strings.LastIndexByte(prev, ' '); sp >= 0 {
		lastWord = prev[sp+1:]
	}
	lastWord = strings.TrimPrefix(lastWord, "<")
	return strings.HasPrefix(lastWord, "https://") || strings.HasPrefix(lastWord, "http://")
}
