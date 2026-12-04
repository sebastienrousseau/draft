// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pdf

import (
	"errors"
	"html"
	"regexp"
	"strings"
)

// errRotated is a page olmOCR reports it read on its side. The toolkit turns
// the image and asks again; draft keeps pdftotext's text for the page, whose
// reading does not depend on how the page is drawn.
var errRotated = errors.New("olmocr: the page is rotated")

// pageText takes the page text out of an olmOCR answer: YAML front matter
// between "---" lines, then the page as Markdown. An answer without front
// matter is malformed.
func pageText(answer string) (string, error) {
	rest, ok := strings.CutPrefix(strings.TrimLeft(answer, " \n"), "---\n")
	if !ok {
		return "", errors.New("olmocr: the answer has no front matter")
	}
	front, body, ok := strings.Cut(rest, "\n---")
	if !ok {
		return "", errors.New("olmocr: the answer's front matter is not closed")
	}
	if frontValue(front, "is_rotation_valid") == "false" {
		return "", errRotated
	}
	body = strings.TrimPrefix(body, "-") // a "----" closing line
	return cleanOCRMarkdown(body), nil
}

// frontValue is one key's value in the front matter, lower-cased.
func frontValue(front, key string) string {
	for _, line := range strings.Split(front, "\n") {
		if k, v, ok := strings.Cut(line, ":"); ok && strings.TrimSpace(k) == key {
			return strings.ToLower(strings.TrimSpace(v))
		}
	}
	return ""
}

var (
	// ocrFigure is the label the prompt asks for at a figure. Its alt text is
	// the model's description of a picture, not text on the page, so no claim
	// may be grounded in it.
	ocrFigure = regexp.MustCompile(`!\[[^\]]*\]\([^)]*\)`)
	ocrTable  = regexp.MustCompile(`(?is)<table\b.*?</table>`)
	ocrRow    = regexp.MustCompile(`(?is)<tr\b.*?</tr>`)
	ocrCell   = regexp.MustCompile(`(?is)<t[hd]\b[^>]*>(.*?)</t[hd]>`)
	ocrTag    = regexp.MustCompile(`<[^>]*>`)
	// ocrBlankLines collapses the blank lines a table set apart leaves.
	ocrBlankLines = regexp.MustCompile(`\n{3,}`)
)

// cleanOCRMarkdown drops figure labels and turns the HTML tables the prompt
// asks for into Markdown tables, the form Docling's tables reach the ledger
// in, so a claim quotes a cell the same way whichever reader ran.
func cleanOCRMarkdown(md string) string {
	// Tables first: a cell's entities are decoded, and "&#33;[a](b)" is a
	// label only once they are. Removing one label can join the text around
	// it into another, so remove until none is left; each pass shortens it.
	md = ocrTable.ReplaceAllStringFunc(md, tableMarkdown)
	for ocrFigure.MatchString(md) {
		md = ocrFigure.ReplaceAllString(md, "")
	}
	return strings.TrimSpace(ocrBlankLines.ReplaceAllString(md, "\n\n"))
}

// tableMarkdown renders an HTML table as Markdown, its first row the header.
// Spans are not expanded: a cell is quoted, not placed in a grid.
func tableMarkdown(table string) string {
	var lines []string
	for _, row := range ocrRow.FindAllString(table, -1) {
		var cells []string
		for _, m := range ocrCell.FindAllStringSubmatch(row, -1) {
			cell := strings.Join(strings.Fields(html.UnescapeString(ocrTag.ReplaceAllString(m[1], " "))), " ")
			cells = append(cells, strings.ReplaceAll(cell, "|", `\|`))
		}
		if len(cells) == 0 {
			continue
		}
		lines = append(lines, "| "+strings.Join(cells, " | ")+" |")
		if len(lines) == 1 {
			lines = append(lines, "|"+strings.Repeat(" --- |", len(cells)))
		}
	}
	return "\n\n" + strings.Join(lines, "\n") + "\n\n"
}
