// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pdf

import (
	"regexp"
	"strings"
)

// Document is a source split for extraction, with its reference list kept
// apart. Sections are what claims are extracted from and verified against;
// References is the source's reference list, which is never a claim but is
// what a claim's citation marker points at.
type Document struct {
	Sections []Section
	// References is the text of the reference list, or "" when the source
	// has none that can be found.
	References string
	// BibFiles names the BibTeX files a LaTeX source loads with
	// \bibliography{...}, as written, without the .bib suffix.
	BibFiles []string
}

// SplitDocument splits text as SplitSections does, and also returns the
// reference list instead of discarding it.
//
// The list is found by its heading: the last line that is only
// "References" or "Bibliography" (numbered or not, as a Markdown heading or
// not, and with the small capitals some PDFs break into "R EFERENCES"). It
// runs to the next acknowledgements or appendix heading, to where an
// appendix visibly starts without one (see listEnd), or to the end. A
// heading is taken only when at least three of the lines under it carry a
// year, so a contents list that names "References" is not mistaken for the
// list itself.
//
// The list is taken out of the text before the sections are cut, so no
// reference entry is ever extracted as a claim. What follows it is end
// matter as before: cut from the last acknowledgements or appendix heading
// on, and kept when it has no such heading, as an appendix that pdftotext
// renders as "A. Limitations" often has none.
//
// For LaTeX source, a thebibliography environment is the list, and the
// files \bibliography{...} names are reported in BibFiles.
func SplitDocument(name, text string) Document {
	text = NormaliseSpace(text)
	doc := Document{BibFiles: bibFiles(text)}
	parts := []string{text}
	if l, ok := referenceList(text); ok {
		doc.References = strings.TrimSpace(withoutFurniture(text[l.entries:l.end], text))
		parts = []string{text[:l.start], text[l.cutEnd:]}
	}
	doc.Sections = splitBody(name, cutEndMatter(parts))
	numberPages(text, doc.Sections)
	return doc
}

// numberPages sets each section's FirstPage. Every section body is a slice
// of text, trimmed, in order, so a cursor finds each in turn and the form
// feeds before it count the pages. A text without form feeds has no pages.
func numberPages(text string, sections []Section) {
	if !strings.Contains(text, "\f") {
		return
	}
	cursor, page := 0, 1
	for i := range sections {
		at := strings.Index(text[cursor:], sections[i].Body)
		if at < 0 {
			return // not a slice of text after all: leave the rest unknown
		}
		page += strings.Count(text[cursor:cursor+at], "\f")
		sections[i].FirstPage = page
		cursor += at
	}
}

// listSpan is where a reference list sits in a text: [start, cutEnd) is
// what leaves the body, heading or environment included, and
// [entries, end) is the list itself.
type listSpan struct{ start, entries, end, cutEnd int }

// referenceList finds the reference list of a text: a thebibliography
// environment, or the lines under a reference heading.
func referenceList(text string) (listSpan, bool) {
	if loc := texBibliography.FindStringSubmatchIndex(text); loc != nil {
		return listSpan{start: loc[0], entries: loc[2], end: loc[3], cutEnd: loc[1]}, true
	}
	return cutReferenceList(text)
}

var (
	// headingPrefix is what may stand before a heading's words: Markdown
	// hashes, and a section number such as "7", "7." or "VII.".
	headingPrefix = regexp.MustCompile(`^\s*(?:#{1,6}\s+)?(?:(?:\d+|[IVXLC]+)\.?\s+)?`)
	// entryLine marks a line that could be part of a reference entry: a
	// year, an entry number ("[12]", "12."), an arXiv id, a DOI or a URL.
	// Physics references often carry an arXiv id and no plain year.
	entryLine = regexp.MustCompile(`\b(?:1[89]|20)\d{2}[a-z]?\b|^\s*(?:\[\d+\]|\d+\.\s)|(?i:arxiv[:.]|doi\.org|\bdoi:|https?://)`)
	// authorsLine is a line of surnames and initials only, as a report with
	// a hundred authors fills page after page with.
	authorsLine = regexp.MustCompile(`^\s*(?:\p{L}[\p{L}'’-]*(?:\s\p{Lu}[\p{L}'’-]+)?,\s*|\p{Lu}\.(?:\s?-?\p{Lu}\.)*,?\s*|and\s+){4,}(?:\p{L}[\p{L}'’-]*)?\s*$`)
	// texBibliography is the inline reference list of a LaTeX source.
	texBibliography = regexp.MustCompile(`(?s)\\begin\{thebibliography\}(?:\{[^}]*\})?(.*?)\\end\{thebibliography\}`)
	texBibFiles     = regexp.MustCompile(`\\bibliography\{([^}]*)\}`)
	// listEnd is where an appendix starts after a reference list without a
	// heading stopSection knows: a Markdown heading, a supplementary-material
	// heading, or the appendix letter pdftotext puts on a line of its own
	// ("A", then the title on the next line).
	listEnd = regexp.MustCompile(`(?m)^(?:#{1,6}[ \t]|[ \t]*A\.?[ \t]*$|[ \t]*(?i:supplementary(?:[ \t]+materials?)?|supplemental[ \t]+materials?)[ \t]*$)`)
	// appendixTitle is an appendix's letter and title on one line, in plain
	// words: "A. Limitations and Future Work". A title wrapped inside an
	// entry can read the same ("A Novel Framework for Smart Manufacturing"),
	// so it ends the list only when the lines after it read as prose.
	appendixTitle = regexp.MustCompile(`^[ \t]*A(?:\.1)?\.?[ \t]+[A-Z][A-Za-z-]+(?:[ \t]+[A-Za-z-]+){0,8}[ \t]*$`)
)

// referenceHeadings are the headings of a reference list, lower-cased with
// spaces removed.
var referenceHeadings = map[string]bool{
	"references": true, "bibliography": true, "workscited": true,
	"literaturecited": true, "referencesandnotes": true,
}

// A reference list is recognised by its entries, which nearly all carry a
// year or an identifier (see entryLine): minYearLines of the first
// leadLines non-blank lines under a heading must, or it is a heading of
// something else (a contents line, a column fragment). The list ends where
// yearlessRun non-blank lines in a row look like no entry, which is prose
// again, or at an appendix title the proseAhead lines after it confirm.
const (
	// maxHeadingLen is the longest line taken for a reference heading:
	// "## 12. Literature Cited" with room to spare.
	maxHeadingLen = 40
	minYearLines  = 3
	leadLines     = 15
	yearlessRun   = 12
	proseAhead    = 2
)

// cutReferenceList finds the reference list of plain or Markdown text, from
// its heading to its end. The last heading whose lines read as entries wins.
func cutReferenceList(text string) (listSpan, bool) {
	var heads [][2]int
	offset := 0
	for _, line := range strings.SplitAfter(text, "\n") {
		if isReferenceHeading(line) {
			heads = append(heads, [2]int{offset, offset + len(line)})
		}
		offset += len(line)
	}
	for k := len(heads) - 1; k >= 0; k-- {
		head, entries := heads[k][0], heads[k][1]
		if leadYearLines(text[entries:]) < minYearLines {
			continue
		}
		end := entries + listLength(text[entries:])
		return listSpan{start: head, entries: entries, end: end, cutEnd: end}, true
	}
	return listSpan{}, false
}

// listLength is how far a list runs from the start of rest: to a stop
// heading, a visible appendix start, or the prose of an appendix.
func listLength(rest string) int {
	end := len(rest)
	for _, pat := range []*regexp.Regexp{stopSection, listEnd} {
		if loc := pat.FindStringIndex(rest[:end]); loc != nil {
			end = loc[0]
		}
	}
	lines := nonBlankLines(rest[:end])
	run := 0
	for i, l := range lines {
		if appendixTitle.MatchString(l.text) && !anyEntry(lines[i+1:min(i+1+proseAhead, len(lines))]) {
			return l.at
		}
		if entryLine.MatchString(l.text) || authorsLine.MatchString(l.text) {
			run = 0
			continue
		}
		if run++; run == yearlessRun {
			return lines[i-yearlessRun+1].at
		}
	}
	return end
}

// line is a non-blank line of a text and where it starts.
type line struct {
	text string
	at   int
}

func nonBlankLines(s string) []line {
	var out []line
	offset := 0
	for _, l := range strings.SplitAfter(s, "\n") {
		if strings.TrimSpace(l) != "" {
			out = append(out, line{text: strings.TrimRight(l, "\n"), at: offset})
		}
		offset += len(l)
	}
	return out
}

func anyEntry(lines []line) bool {
	for _, l := range lines {
		if entryLine.MatchString(l.text) || authorsLine.MatchString(l.text) {
			return true
		}
	}
	return false
}

// leadYearLines counts the entry marks (years, numbers, identifiers) on
// the first leadLines non-blank lines of s.
func leadYearLines(s string) int {
	n, seen := 0, 0
	for _, line := range strings.Split(s, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		if seen++; seen > leadLines {
			break
		}
		// Count every entry mark on the line, not the line: some readers
		// (xpdf's pdftotext, the one on Windows runners) run a list's
		// entries together on one line.
		n += len(entryLine.FindAllStringIndex(line, -1))
	}
	return n
}

func isReferenceHeading(line string) bool {
	// A heading is short. Every line of a document passes here, so a line
	// of prose is turned away before it costs a regexp and a copy.
	if n := len(strings.TrimSpace(line)); n < len("references") || n > maxHeadingLen {
		return false
	}
	words := headingPrefix.ReplaceAllString(line, "")
	words = strings.ToLower(strings.Join(strings.Fields(words), ""))
	return referenceHeadings[strings.TrimRight(words, ":")]
}

func bibFiles(text string) []string {
	var out []string
	for _, m := range texBibFiles.FindAllStringSubmatch(text, -1) {
		for _, f := range strings.Split(m[1], ",") {
			if f = strings.TrimSpace(f); f != "" {
				out = append(out, strings.TrimSuffix(f, ".bib"))
			}
		}
	}
	return out
}
