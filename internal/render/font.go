// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package render

import (
	"embed"
	"sync"
)

// The PDF embeds DejaVu (2.34, from TeX Live 2026), whose licence lets it
// be embedded and redistributed (LICENSES/LicenseRef-DejaVu.txt). It draws
// Latin, Greek, Cyrillic and most mathematical operators; the standard
// fonts a PDF may leave out cover Windows-1252 only, which five of the six
// articles draft wrote on 2026-12-09 went beyond (ADR 0024). Only the glyphs an article uses are
// embedded.

//go:embed fonts/*.ttf
var fontFiles embed.FS

// The faces, in resource order: /F1 to /F5.
const (
	serif = iota
	serifBold
	serifItalic
	serifBoldItalic
	mono
	faceCount
)

var faceNames = [faceCount]string{"DejaVuSerif", "DejaVuSerif-Bold", "DejaVuSerif-Italic", "DejaVuSerif-BoldItalic", "DejaVuSansMono"}

// faces parses the embedded fonts once, on the first PDF.
var faces = sync.OnceValue(func() [faceCount]*ttfont {
	var out [faceCount]*ttfont
	for i, name := range faceNames {
		// The files are compiled in, so they are always there.
		data, _ := fontFiles.ReadFile("fonts/" + name + ".ttf")
		out[i] = parseTTF(data)
	}
	return out
})

// faceFor is the face a span is set in; code is monospace, whatever else
// its style says.
func faceFor(s Style, bold bool) int {
	if s&Code != 0 {
		return mono
	}
	f := serif
	if bold || s&Bold != 0 {
		f++
	}
	if s&Italic != 0 {
		f += 2
	}
	return f
}
