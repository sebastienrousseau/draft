// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pdf

import (
	"context"
	"path/filepath"
	"strings"
	"time"
)

// DrawnList is the reference list of the PDF at path in the order the page was
// drawn, or "" when path is no PDF or the list is not found. text is the PDF
// in reading order, which every quote is checked against and which this leaves
// alone. Reading order serves prose, but on a two-column page it can put
// another column under the "References" heading, and it can set the entry
// numbers in a column of their own, away from their entries.
func DrawnList(ctx context.Context, path, text string) string {
	abs, err := filepath.Abs(path)
	if err != nil || !strings.EqualFold(filepath.Ext(path), ".pdf") {
		return ""
	}
	drawn, err := runTool(ctx, 120*time.Second, "pdftotext", "-raw", abs, "-")
	if err != nil {
		return "" // the list in reading order is still there
	}
	return SplitDocument("", respace(NormaliseSpace(drawn), text)).References
}

// respace gives each line of drawn, a PDF's text in the order it was drawn,
// the spaces the same line has in read, its text in reading order. pdftotext
// keeps a reference with its number in the first and with its spaces in the
// second: "probedbyopticalsecondharmonicgeneration" is one word in drawn.
func respace(drawn, read string) string {
	spaced := map[string]string{}
	for _, line := range strings.Split(read, "\n") {
		key := strings.Join(strings.Fields(line), "")
		if strings.Count(line, " ") > strings.Count(spaced[key], " ") {
			spaced[key] = line
		}
	}
	lines := strings.Split(drawn, "\n")
	for i, line := range lines {
		lines[i] = respaced(line, spaced)
	}
	return strings.Join(lines, "\n")
}

// respaced is line with the spacing found for it: for all of it, or for what
// follows its first word, the entry number that reading order sets apart.
func respaced(line string, spaced map[string]string) string {
	if s, ok := spaced[strings.Join(strings.Fields(line), "")]; ok && strings.Count(s, " ") > strings.Count(line, " ") {
		return s
	}
	first, rest, ok := strings.Cut(line, " ")
	if !ok {
		return line
	}
	if s, ok := spaced[strings.Join(strings.Fields(rest), "")]; ok && strings.Count(s, " ") > strings.Count(rest, " ") {
		return first + " " + s
	}
	return line
}
