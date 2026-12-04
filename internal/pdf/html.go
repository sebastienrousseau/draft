// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pdf

import (
	"context"
	"html"
	"regexp"
	"strings"
)

// HTML is read by a tokenizer of our own rather than a parser (ADR 0019).
// draft needs a page's text, not its tree, and a tokenizer tolerates what
// real pages hold and encoding/xml refuses: unquoted attributes, a bare "<"
// in prose, end tags out of order. Every claim is still checked against the
// text this produces, so a page read imperfectly loses claims; it cannot
// gain one.

// rawText elements hold text that is not markup and is not content: their
// end is the first matching end tag, whatever comes before it.
var rawText = map[string]bool{
	"script": true, "style": true, "textarea": true, "title": true,
	"iframe": true, "xmp": true, "noembed": true, "noframes": true,
}

// skipped elements are page furniture: everything inside them is dropped.
var skipped = map[string]bool{
	"head": true, "nav": true, "aside": true, "footer": true, "form": true,
	"button": true, "select": true, "svg": true, "template": true, "noscript": true,
}

// mainContent elements, where a page has them, hold its text; the rest of
// the page is then dropped, as a reader view would.
var mainContent = map[string]bool{"main": true, "article": true}

// blocks end a paragraph; inline elements join their text to the next.
var blocks = map[string]bool{
	"p": true, "div": true, "section": true, "li": true, "ul": true, "ol": true,
	"dl": true, "dt": true, "dd": true, "blockquote": true, "pre": true,
	"table": true, "tr": true, "figure": true, "figcaption": true,
	"header": true, "main": true, "article": true, "hr": true,
	"td": true, "th": true, "caption": true, "address": true, "details": true, "summary": true,
}

var paragraphs = regexp.MustCompile(`\n{3,}`)

// htmlWriter accumulates the text of a page, and separately the text of its
// main content.
type htmlWriter struct {
	all, main strings.Builder
	skip      string // the skipped element being passed over, if any
	skipDepth int    // how many of skip are open
	mainDepth int
	pre       int
}

// htmlToText is the readable text of an HTML or XHTML document: paragraphs
// separated by blank lines, headings marked as in Markdown.
func htmlToText(doc string) string {
	var w htmlWriter
	lower := asciiLower(doc)
	for i := 0; i < len(doc); {
		j := strings.IndexByte(doc[i:], '<')
		if j < 0 {
			w.text(doc[i:])
			break
		}
		w.text(doc[i : i+j])
		i = w.tag(doc, lower, i+j)
	}
	return w.result()
}

// tag reads the markup at doc[i], which is "<", and returns where the text
// after it starts.
func (w *htmlWriter) tag(doc, lower string, i int) int {
	rest := lower[i:]
	switch {
	case strings.HasPrefix(rest, "<!--"):
		return skipPast(lower, i+4, "-->")
	case strings.HasPrefix(rest, "<!"), strings.HasPrefix(rest, "<?"):
		return skipPast(lower, i, ">")
	case strings.HasPrefix(rest, "</") && len(rest) > 2 && isLetter(rest[2]):
		name := tagName(lower, i+2)
		w.end(name)
		return skipPast(lower, i, ">")
	case len(rest) > 1 && isLetter(rest[1]):
		name := tagName(lower, i+1)
		end := tagEnd(doc, i)
		if rawText[name] {
			return skipPast(lower, end, "</"+name)
		}
		w.start(name, end > i+1 && doc[end-1] == '/')
		return end + 1
	}
	w.text("<")
	return i + 1
}

func (w *htmlWriter) start(name string, selfClosing bool) {
	if w.skipping(name, selfClosing) {
		return
	}
	if level := headingLevel(name); level > 0 {
		w.emit("\n\n" + strings.Repeat("#", level) + " ")
		return
	}
	if name == "br" {
		w.emit("\n")
		return
	}
	if name == "pre" {
		w.pre++
	}
	if mainContent[name] && !selfClosing {
		w.mainDepth++
	}
	if blocks[name] {
		w.emit("\n\n")
	}
}

// skipping reports whether a start tag falls in skipped furniture, opening
// it when the tag is the first of a skipped element. A self-closing one,
// such as an empty svg, has no content to skip.
func (w *htmlWriter) skipping(name string, selfClosing bool) bool {
	if w.skip != "" {
		if name == w.skip && !selfClosing {
			w.skipDepth++
		}
		return true
	}
	if skipped[name] {
		if !selfClosing {
			w.skip, w.skipDepth = name, 1
		}
		return true
	}
	return false
}

func (w *htmlWriter) end(name string) {
	if w.skip != "" {
		if name == w.skip {
			if w.skipDepth--; w.skipDepth == 0 {
				w.skip = ""
			}
		}
		return
	}
	if blocks[name] || headingLevel(name) > 0 {
		w.emit("\n\n")
	}
	if name == "pre" && w.pre > 0 {
		w.pre--
	}
	if mainContent[name] && w.mainDepth > 0 {
		w.mainDepth--
	}
}

func (w *htmlWriter) text(s string) {
	if w.skip != "" || s == "" {
		return
	}
	s = html.UnescapeString(s)
	if w.pre == 0 {
		s = collapseSpace(s)
	}
	w.emit(s)
}

func (w *htmlWriter) emit(s string) {
	w.all.WriteString(s)
	if w.mainDepth > 0 {
		w.main.WriteString(s)
	}
}

// result prefers the main content, when the page marks one that holds text,
// and trims the spaces and blank lines that adjacent tags leave behind.
func (w *htmlWriter) result() string {
	text := w.all.String()
	if strings.TrimSpace(w.main.String()) != "" {
		text = w.main.String()
	}
	lines := strings.Split(text, "\n")
	for i, l := range lines {
		lines[i] = strings.Trim(l, " ")
	}
	return strings.TrimSpace(paragraphs.ReplaceAllString(strings.Join(lines, "\n"), "\n\n"))
}

// tagEnd is the index of the ">" that closes the tag starting at doc[i],
// skipping any inside quoted attribute values, or len(doc)-1 at worst.
func tagEnd(doc string, i int) int {
	var quote byte
	for j := i + 1; j < len(doc); j++ {
		switch c := doc[j]; {
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '"' || c == '\'':
			quote = c
		case c == '>':
			return j
		}
	}
	return len(doc) - 1
}

// skipPast is the index just after the first marker at or after i, or the
// end of the document when there is none.
func skipPast(lower string, i int, marker string) int {
	if i >= len(lower) {
		return len(lower)
	}
	j := strings.Index(lower[i:], marker)
	if j < 0 {
		return len(lower)
	}
	end := i + j + len(marker)
	if marker[0] == '<' {
		// An end tag: pass its ">" too.
		return skipPast(lower, end, ">")
	}
	return end
}

func tagName(lower string, i int) string {
	j := i
	for j < len(lower) && (isLetter(lower[j]) || lower[j] >= '0' && lower[j] <= '9' || lower[j] == '-' || lower[j] == ':') {
		j++
	}
	return lower[i:j]
}

// collapseSpace turns each run of HTML whitespace into one space, as a
// browser shows it. It runs on every piece of text between two tags, so it
// is a loop, not a regular expression.
func collapseSpace(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	space := false
	for i := 0; i < len(s); i++ {
		switch c := s[i]; c {
		case ' ', '\t', '\n', '\r', '\f':
			if !space {
				b.WriteByte(' ')
			}
			space = true
		default:
			b.WriteByte(c)
			space = false
		}
	}
	return b.String()
}

func headingLevel(name string) int {
	if len(name) == 2 && name[0] == 'h' && name[1] >= '1' && name[1] <= '6' {
		return int(name[1] - '0')
	}
	return 0
}

func isLetter(c byte) bool { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }

// asciiLower lowers ASCII letters only, so every index into it is an index
// into the original: strings.ToLower can change a string's length.
func asciiLower(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'A' && c <= 'Z' {
			b[i] = c + 'a' - 'A'
		}
	}
	return string(b)
}

// readHTML reads a saved web page as its main text.
func readHTML(_ context.Context, path, _ string) (string, error) {
	b, err := readCapped(path)
	if err != nil {
		return "", err
	}
	text := NormaliseSpace(htmlToText(string(b)))
	if text == "" {
		return "", ErrNoTextLayer
	}
	return text, nil
}
