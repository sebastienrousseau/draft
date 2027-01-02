// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pdf

import (
	"context"
	"errors"
	"fmt"
	"html"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Hidden is text a PDF holds that its page does not show.
type Hidden struct {
	Page int
	Text string
}

const (
	// hiddenPixels is the longer side a page is drawn at to look for its
	// words: enough for a full stop to leave a mark.
	hiddenPixels = 1100
	// hiddenChunk is how many pages are drawn at a time, about 20 MB.
	hiddenChunk = 20
	// minInk is how far the lightest and darkest points of a word's area must
	// differ, of 255, for a reader to see the word.
	minInk = 24
	// minWordPoints is the height below which print cannot be read: about a
	// third of a footnote's.
	minWordPoints = 2.5
)

// HiddenText draws each page and returns the text whose place on it shows
// nothing: white on white, drawn in no colour, off the page or too small to
// read. How it was hidden does not matter, nor how the file is compressed.
// Text covered by a picture is not found, since the picture is ink.
func HiddenText(ctx context.Context, path string) ([]Hidden, error) {
	out, err := runTool(ctx, 120*time.Second, "pdftotext", "-bbox-layout", path, "-")
	if err != nil {
		return nil, fmt.Errorf("pdftotext: %w", err)
	}
	pages, err := boxedPages(out)
	if err != nil {
		return nil, err
	}
	var hidden []Hidden
	for from := 0; from < len(pages); from += hiddenChunk {
		chunk := pages[from:min(from+hiddenChunk, len(pages))]
		drawn, err := runTool(ctx, 120*time.Second, "pdftoppm", "-gray", "-scale-to", strconv.Itoa(hiddenPixels),
			"-f", strconv.Itoa(from+1), "-l", strconv.Itoa(from+len(chunk)), path)
		if err != nil {
			return nil, fmt.Errorf("pdftoppm: %w", err)
		}
		for i, page := range chunk {
			var img grayPage
			if img, drawn, err = nextGray(drawn); err != nil {
				return nil, fmt.Errorf("page %d: %w", from+i+1, err)
			}
			for _, text := range page.unseen(img) {
				hidden = append(hidden, Hidden{Page: from + i + 1, Text: text})
			}
		}
	}
	return hidden, nil
}

// boxedPage is a page's words and where they are, in points from its top left.
type boxedPage struct {
	width, height float64
	words         []boxedWord
}

type boxedWord struct {
	x0, y0, x1, y1 float64
	text           string
}

// boxTag is one element of pdftotext's -bbox-layout output that matters here.
var boxTag = regexp.MustCompile(strings.Join([]string{
	`<page width="([\d.]+)" height="([\d.]+)">`,
	`<word xMin="(-?[\d.]+)" yMin="(-?[\d.]+)" xMax="(-?[\d.]+)" yMax="(-?[\d.]+)">(.*?)</word>`,
}, "|"))

func boxedPages(out string) ([]boxedPage, error) {
	var pages []boxedPage
	for _, m := range boxTag.FindAllStringSubmatch(out, -1) {
		if m[1] != "" {
			pages = append(pages, boxedPage{width: number(m[1]), height: number(m[2])})
			continue
		}
		if len(pages) == 0 {
			break
		}
		p := &pages[len(pages)-1]
		p.words = append(p.words, boxedWord{number(m[3]), number(m[4]), number(m[5]), number(m[6]), html.UnescapeString(m[7])})
	}
	if len(pages) == 0 {
		return nil, errors.New("pdftotext gave no pages")
	}
	return pages, nil
}

// number is a figure boxTag has already matched.
func number(s string) float64 {
	f, _ := strconv.ParseFloat(s, 64)
	return f
}

// unseen is each run of words, in reading order, that img does not show.
func (p boxedPage) unseen(img grayPage) []string {
	var out []string
	running := false
	for _, w := range p.words {
		seen := w.y1-w.y0 >= minWordPoints && img.inked(w, float64(img.width)/p.width, float64(img.height)/p.height)
		switch {
		case seen:
		case running:
			out[len(out)-1] += " " + w.text
		default:
			out = append(out, w.text)
		}
		running = !seen
	}
	return out
}

// grayPage is a drawn page, a byte a pixel.
type grayPage struct {
	width, height int
	pixels        string
}

var grayHeader = regexp.MustCompile(`^P5\s+(\d{1,5})\s+(\d{1,5})\s+255\s`)

// nextGray reads the first of the images pdftoppm wrote one after another.
func nextGray(data string) (grayPage, string, error) {
	m := grayHeader.FindStringSubmatch(data[:min(len(data), 64)])
	if m == nil {
		return grayPage{}, "", errors.New("pdftoppm drew no page")
	}
	g := grayPage{width: int(number(m[1])), height: int(number(m[2]))}
	data = data[len(m[0]):]
	if len(data) < g.width*g.height {
		return grayPage{}, "", errors.New("pdftoppm's page is cut short")
	}
	g.pixels = data[:g.width*g.height]
	return g, data[len(g.pixels):], nil
}

// inked reports whether anything shows where w is. The top and bottom tenths of
// its box are left out: a neighbouring line's letters can reach into them.
func (g grayPage) inked(w boxedWord, sx, sy float64) bool {
	inset := (w.y1 - w.y0) / 10
	x0, x1 := span(w.x0*sx, w.x1*sx, g.width)
	y0, y1 := span((w.y0+inset)*sy, (w.y1-inset)*sy, g.height)
	lo, hi := byte(255), byte(0)
	for y := y0; y < y1; y++ {
		for _, v := range []byte(g.pixels[y*g.width+x0 : y*g.width+x1]) {
			lo, hi = min(lo, v), max(hi, v)
		}
	}
	return int(hi)-int(lo) >= minInk // below zero with no pixels
}

// span is the pixels from a to b that are on an image size wide, or none.
func span(a, b float64, size int) (int, int) {
	from := min(max(int(math.Floor(a)), 0), size)
	return from, max(from, min(int(math.Ceil(b)), size))
}
