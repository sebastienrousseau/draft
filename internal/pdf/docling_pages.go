// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pdf

import (
	"encoding/json"
	"path/filepath"
	"strconv"
	"strings"
)

// Docling's Markdown has no page breaks, but the JSON document it writes in
// the same run records the page of every item. draft marks pages with the
// form feed pdftotext writes, so the rest of the pipeline numbers them the
// same way whichever reader ran: the breaks are put back into the Markdown
// before the line of each item that starts a new page.

// doclingDoc is the part of Docling's JSON document draft reads: the reading
// order, from body down through groups, and where each text item sits.
type doclingDoc struct {
	Body   doclingItem   `json:"body"`
	Groups []doclingItem `json:"groups"`
	Texts  []doclingItem `json:"texts"`
	Tables []doclingItem `json:"tables"`
	// Pictures carry their captions as children, like tables.
	Pictures []doclingItem `json:"pictures"`
}

type doclingItem struct {
	Label    string `json:"label"`
	Text     string `json:"text"`
	Children []struct {
		Ref string `json:"$ref"`
	} `json:"children"`
	Prov []struct {
		PageNo int `json:"page_no"`
	} `json:"prov"`
}

// withDoclingPages puts page breaks into the Markdown Docling wrote to dir,
// from the JSON document it wrote beside it. Pages are worth having, not
// worth failing a conversion for: without a readable JSON document the
// Markdown is returned as it is.
func withDoclingPages(dir, path, md string) string {
	stem := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	raw, err := readCappedLimit(filepath.Join(dir, stem+".json"), MaxSourceBytes)
	if err != nil {
		return md
	}
	starts, err := doclingPageStarts(raw)
	if err != nil {
		return md
	}
	return paginateMarkdown(md, starts)
}

// pageStart is a text item in reading order and the page it starts on.
type pageStart struct {
	page int
	text string
}

// doclingPageStarts lists the document's text items in reading order with
// the page each starts on.
func doclingPageStarts(raw []byte) ([]pageStart, error) {
	var d doclingDoc
	if err := json.Unmarshal(raw, &d); err != nil {
		return nil, err
	}
	w := doclingWalk{doc: &d, seen: map[string]bool{}}
	w.walk(&d.Body, false)
	return w.starts, nil
}

type doclingWalk struct {
	doc    *doclingDoc
	seen   map[string]bool // references already followed
	starts []pageStart
}

// walk visits an item's children. Inside a picture only its caption is in
// the Markdown: the rest is the figure's own text, a diagram's labels, which
// the Markdown shows as nothing.
func (w *doclingWalk) walk(it *doclingItem, inPicture bool) {
	for _, c := range it.Children {
		w.visit(c.Ref, inPicture)
	}
}

// visit follows one "#/<list>/<n>" reference. Each item is visited once,
// so a reference cycle cannot loop; one that names nothing is skipped.
func (w *doclingWalk) visit(ref string, inPicture bool) {
	list, n, ok := splitRef(ref)
	if !ok {
		return
	}
	items := map[string][]doclingItem{"texts": w.doc.Texts, "groups": w.doc.Groups, "tables": w.doc.Tables, "pictures": w.doc.Pictures}[list]
	if n >= len(items) {
		return
	}
	if w.seen[ref] {
		return
	}
	w.seen[ref] = true
	it := &items[n]
	if list == "texts" && inMarkdown(it, inPicture) {
		w.starts = append(w.starts, pageStart{it.Prov[0].PageNo, it.Text})
	}
	w.walk(it, inPicture || list == "pictures")
}

// doclingFurniture are the labels of text Docling's Markdown leaves out:
// running headers and footers, which repeat on every page, often as the
// title, so seeking one would put a break wherever the title is.
var doclingFurniture = map[string]bool{"page_header": true, "page_footer": true}

// inMarkdown reports a text item the Markdown shows and that has a page:
// not furniture, and within a picture only its caption.
func inMarkdown(it *doclingItem, inPicture bool) bool {
	if it.Text == "" || len(it.Prov) == 0 || doclingFurniture[it.Label] {
		return false
	}
	return !inPicture || it.Label == "caption"
}

func splitRef(ref string) (string, int, bool) {
	rest, ok := strings.CutPrefix(ref, "#/")
	if !ok {
		return "", 0, false
	}
	list, num, ok := strings.Cut(rest, "/")
	n, err := strconv.Atoi(num)
	return list, n, ok && err == nil && n >= 0
}

// paginateMarkdown puts n form feeds before the line of each item that
// starts page n pages after the one before it, so page numbers stay
// absolute when a page holds no text item of its own. Items are found in
// order, each after the previous break; one that cannot be found adds no
// break, and its page begins at the next item that can, never earlier.
func paginateMarkdown(md string, starts []pageStart) string {
	var b strings.Builder
	page, cursor := 1, 0
	for _, s := range starts {
		if s.page <= page {
			continue
		}
		at := lineStartOf(md, cursor, s.text)
		if at < 0 {
			continue
		}
		b.WriteString(md[cursor:at])
		b.WriteString(strings.Repeat("\f", s.page-page))
		page, cursor = s.page, at
	}
	b.WriteString(md[cursor:])
	return b.String()
}

// lineStartOf finds an item's text in md at or after from and returns the
// start of its line, or -1. Markdown escapes some characters and wraps
// others in markup, so only the text before the first of them is sought.
// Fewer than twelve bytes of it is too little to place a break on: a label
// as short as "Gateway" matches wherever the word next occurs.
func lineStartOf(md string, from int, text string) int {
	probe := text
	if i := strings.IndexAny(probe, "\\_*[]<>&`#|\n"); i >= 0 {
		probe = probe[:i]
	}
	if len(probe) > 48 {
		probe = probe[:48]
	}
	probe = strings.TrimSpace(probe)
	if len(probe) < 12 {
		return -1
	}
	i := strings.Index(md[from:], probe)
	if i < 0 {
		return -1
	}
	return from + strings.LastIndexByte(md[from:from+i], '\n') + 1
}
