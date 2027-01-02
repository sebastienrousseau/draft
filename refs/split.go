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

// softHyphen marks where a word may break. A publisher's page can have one
// after the real hyphen of a name, "Moye-\u00adRowley", which then reads as
// neither a name nor the start of an entry.
const softHyphen = "\u00ad"

// splitEntries cuts a reference list into its entries.
func splitEntries(list string) []entry {
	list = strings.ReplaceAll(list, softHyphen, "")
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
	l := labelled{}
	for _, line := range lines {
		if next, ok := opens(pat, line, l.last); ok {
			l.open(next, pat.ReplaceAllString(line, ""))
			continue
		}
		l.body = append(l.body, line)
	}
	l.flush()
	return l.out, len(l.out) >= minListEntries || opensAtOne(pat, lines)
}

// labelled gathers a labelled list's entries: those closed, and the label and
// lines of the one being read. last is the last numeric label.
type labelled struct {
	out   []entry
	label string
	body  []string
	last  int
}

func (l *labelled) flush() {
	if l.label != "" {
		l.out = append(l.out, entry{text: fold(l.body), label: l.label})
	}
}

// open closes the entry being read, and with it those whose labels it hides,
// and starts the next.
func (l *labelled) open(label, line string) {
	n, err := strconv.Atoi(label)
	var hidden []entry
	if err == nil && l.label != "" {
		l.body, hidden = hiddenEntries(l.body, l.last+1, n)
	}
	l.flush()
	l.out = append(l.out, hidden...)
	l.label, l.body = label, []string{line}
	if err == nil {
		l.last = n
	}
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
// its label. A numeric label must be one more than the last, or the first, or
// skip at most maxHidden labels a page footer hides and be followed by the
// start of an entry: without that, one hidden label lost the rest of the list.
func opens(pat *regexp.Regexp, line string, last int) (string, bool) {
	m := pat.FindStringSubmatch(line)
	if m == nil {
		return "", false
	}
	n, err := strconv.Atoi(m[1])
	if err != nil {
		return m[1], true
	}
	if n == last+1 || last == 0 {
		return m[1], true
	}
	return m[1], n > last && n <= last+1+maxHidden && entryStart.MatchString(line[len(m[0]):])
}

// maxHidden is how many labels in a row may be missing from the starts of a
// numbered list's lines.
const maxHidden = 3

// entryStart is how an entry begins after its label: a capital, or a quoted
// title. The "1103/PhysRevB" a line break cuts from its DOI does not.
var entryStart = regexp.MustCompile(`^\s*["“‘']?\p{Lu}`)

// hiddenEntries finds the labels from first up to end inside the lines of the
// entry before them, where a footer's text or page number runs into the label
// ("Nature Communications|(2026)17:11818 826. Sivadas, N."). It returns the
// entry's own lines, and the entries it held.
func hiddenEntries(body []string, first, end int) ([]string, []entry) {
	var found []entry
	own := body
	rest := body
	for n := range end {
		if n < first {
			continue
		}
		pat := regexp.MustCompile(`(?:^|\s)\[?\d{0,2}?` + strconv.Itoa(n) + `[\].]\s*(["“‘']?\p{Lu}.*)$`)
		at, text := lineWith(pat, rest)
		if at < 0 {
			continue
		}
		if len(found) == 0 {
			own = rest[:at]
		} else {
			found[len(found)-1].text = fold(rest[:at])
		}
		rest = append([]string{text}, rest[at+1:]...)
		found = append(found, entry{text: fold(rest), label: strconv.Itoa(n)})
	}
	return own, found
}

// lineWith is the first line pat matches and what its group holds, or -1.
func lineWith(pat *regexp.Regexp, lines []string) (int, string) {
	for i, line := range lines {
		if m := pat.FindStringSubmatch(line); m != nil {
			return i, m[1]
		}
	}
	return -1, ""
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
	if out, ok := splitDated(lines); ok {
		return out
	}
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

// splitDated splits a list whose entries give the year right after the
// authors. There a full stop ends an entry only where the next line opens one,
// so "Libben, G. (2017). The quantum metaphor." keeps the journal below it.
func splitDated(lines []string) ([]entry, bool) {
	var out []entry
	var body []string
	for _, line := range lines {
		if opensDated(line) && hasYear.MatchString(fold(body)) && !awaitsEditors.MatchString(fold(body)) {
			out = append(out, entry{text: fold(body)})
			body = nil
		}
		body = append(body, line)
	}
	out = append(out, entry{text: fold(body)})
	dated := 0
	for _, e := range out {
		if datedHead.MatchString(e.text) {
			dated++
		}
	}
	return out, dated >= minListEntries && dated*10 >= len(out)*8
}

func opensDated(line string) bool {
	return opensDatedEntry.MatchString(line) || opensAuthorList.MatchString(line) || opensPlainNames.MatchString(line) || opensCorporate.MatchString(line)
}

var (
	// opensPlainNames is a first line that gives initials without stops:
	// "Zhou Z, Cui Y, Zhang X," or "Bright M. 2013.".
	// The initials can be joined and followed by "Jr": "Lum F-M, Ribeiro PJ Jr,".
	opensPlainNames = regexp.MustCompile(`^\s*(?:\p{Ll}{2,4}\s){0,2}\p{Lu}[\p{L}'’-]+(?:\s\p{Lu}[\p{L}'’-]+)?\s\p{Lu}{1,3}(?:-\p{Lu})?(?:\sJr)?(?:,\s(?:\p{Ll}{2,4}\s){0,2}\p{Lu}[\p{L}'’-]+(?:\s\p{Lu}[\p{L}'’-]+)?\s\p{Lu}{1,3}|\.\s(?:1[89]|20)\d{2})\b`)
	// opensCorporate is a first line that names a body and the year.
	opensCorporate = regexp.MustCompile(`^\s*\p{Lu}[^().\d]{2,90}\.?\s\((?:1[89]|20)\d{2}[a-z]?(?:,[^)]*)?\)\.`)
	// datedHead is an entry whose first year follows its authors.
	datedHead = regexp.MustCompile(`^[^(\d]{2,600}?(?:\((?:1[89]|20)\d{2}[a-z]?(?:,[^)]*)?\)|\.\s(?:1[89]|20)\d{2}[a-z]?\.\s)`)
)

func endsEntry(text, next string) bool {
	if !hasYear.MatchString(text) {
		return false
	}
	closed := strings.HasSuffix(text, ".") || strings.HasSuffix(text, ")")
	if opensDatedEntry.MatchString(next) && !awaitsEditors.MatchString(text) {
		return true
	}
	return (closed && !continuation.MatchString(next)) || (opensAuthorList.MatchString(next) && !awaitsEditors.MatchString(text))
}

// awaitsEditors is an entry that ends "In" or "In:", so the names on the
// next line are the book's editors, not a new entry's authors.
var awaitsEditors = regexp.MustCompile(`(?i)\bin:?$`)

// opensAuthorList is a line that starts an author list: "B. Wang, C. Xu,"
// or "Kaplan, J., McCandlish,". It starts a new entry even when the last
// one ended in a link ("URL https://github.com/") rather than a full stop.
var opensAuthorList = regexp.MustCompile(`^\s*(?:\p{Lu}\.(?:\s?-?\p{Lu}\.)*\s\p{Lu}[\p{L}'’-]+,|\p{Lu}[\p{L}'’-]+,\s\p{Lu}\.(?:\s?-?\p{Lu}\.)*,)`)

// opensDatedEntry is the first line of an APA entry, whose year or second
// author follows the first author's initials: "Boyd, R. (1993).", "van
// Bruggen, F., Reijnierse,", "Biamonte, J., and Wittek, P.". An entry that
// ends in "doi: 10.1038/nature23474" has no full stop before it.
var opensDatedEntry = regexp.MustCompile(`^\s*(?:\p{Ll}{2,4}\s){0,2}\p{Lu}[\p{L}'’-]+(?:\s\p{Lu}[\p{L}'’-]+)?,\s\p{Lu}\.(?:\s?-?\p{Lu}\.)*,?\s(?:\(|and\s|&\s|\p{Lu}[\p{L}'’-]+,\s\p{Lu}\.)`)

// fold joins an entry's lines into one, with runs of space folded to one,
// so a field read from the entry is a stretch of it. A line that ends inside a link
// ("https:", ".../") joins the next without a space, so the link survives
// the PDF's line break.
func fold(lines []string) string {
	var b strings.Builder
	for i, line := range lines {
		line = strings.Join(strings.Fields(line), " ")
		if line == "" {
			continue
		}
		ends := i == len(lines)-1 || strings.HasSuffix(line, ".")
		if ends && endsIdentifier(b.String(), line) {
			line = strings.ReplaceAll(line, " ", "")
		} else if b.Len() > 0 && !joinsTight(b.String(), line) {
			b.WriteByte(' ')
		}
		b.WriteString(line)
	}
	return b.String()
}

func joinsTight(prev, line string) bool {
	return strings.HasSuffix(prev, "/") || strings.HasSuffix(prev, "https:") || strings.HasSuffix(prev, "http:") || strings.HasPrefix(line, "//") || hyphenBrokenURL(prev) || cutIdentifier(prev, line)
}

func hyphenBrokenURL(prev string) bool {
	if !strings.HasSuffix(prev, "-") {
		return false
	}
	lastWord := strings.TrimPrefix(prev[strings.LastIndexByte(prev, ' ')+1:], "<")
	return strings.HasPrefix(lastWord, "https://") || strings.HasPrefix(lastWord, "http://")
}

var (
	// idTail is a link, a DOI or an arXiv number at the end of a line.
	idTail = regexp.MustCompile(`(?i)(?:https?://|\bdoi:?\s?10|\b10\.\d{4,}/|\barxiv:)\S*$|(?i:\bdoi:?\s)10\.\d{0,8}$`)
	// idRest is what is left of it on the next line: a word that has a digit
	// and a mark inside, or digits after an identifier's full stop.
	idRest = regexp.MustCompile(`^[\p{Ll}\d][\p{L}\d]*[-./_()][\p{L}\d][^\s,;]*`)
	// arXivCut is an arXiv number with some of its last five digits missing.
	arXivCut  = regexp.MustCompile(`(?i)(?:arxiv\.org/(?:abs|pdf)/|arxiv:\s?)\d{4}\.\d{0,4}$`)
	arXivRest = regexp.MustCompile(`^\d{1,5}(?:v\d+)?(?:[.,;)\s]|$)`)
	wordStart = regexp.MustCompile(`^[\p{L}\d]`)
	// yearAlone is a line that starts with a year in brackets or a year and
	// a full stop, which no identifier runs into.
	yearAlone = regexp.MustCompile(`^\(?(?:1[89]|20)\d{2}[a-z]?\)?[.,;]?(?:\s|$)`)
)

// cutIdentifier reports that a line break falls inside a DOI, a link or an
// arXiv number: "https://doi.org/10." then "1023/A:1010933404324".
func cutIdentifier(prev, line string) bool {
	if arXivCut.MatchString(prev) {
		return arXivRest.MatchString(line)
	}
	if !idTail.MatchString(prev) || yearAlone.MatchString(line) || pageOfPages.MatchString(line) {
		return false
	}
	if last := prev[len(prev)-1]; last == '.' || last == '_' {
		return wordStart.MatchString(line) && !opensSentence.MatchString(line)
	}
	return idRest.MatchString(line)
}

// lastPiece is a line of one word, with the entry's full stop perhaps set apart
// from it, that has a digit: the "675." a line break cuts from a DOI.
var lastPiece = regexp.MustCompile(`^[\p{Ll}\d.][^\s\d]*\d\S*(?: \.)?$|^\d(?: \.)?$`)

// pageOfPages is a page's number as a footer sets it, "10–18" or "16/20".
var pageOfPages = regexp.MustCompile(`^\d+(?:–|/)\d+$`)

// endsIdentifier reports that line, the last of an entry or one that ends in a
// full stop, is the end of the DOI or link that the line before it stops in.
func endsIdentifier(prev, line string) bool {
	return idTail.MatchString(prev) && !strings.HasSuffix(prev, ".") && lastPiece.MatchString(line) && !yearAlone.MatchString(line) && !pageOfPages.MatchString(line)
}

// opensSentence is a capitalised word that is followed by more prose, or the
// names an entry opens with: the full stop before it ended the identifier.
var opensSentence = regexp.MustCompile(`^\p{Lu}[\p{L}'’-]*(?:[,.]?\s|$)`)
