// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package render

import (
	"embed"
	"sync"
)

// The PDF embeds Beonux Sans, Beonux Sans Mono and Beonux Sans Math, under
// the SIL Open Font License (LICENSES/OFL-1.1.txt), and DejaVu Serif for the
// characters they lack (LICENSES/LicenseRef-DejaVu.txt). Each file is an
// unchanged copy; a PDF holds only the glyphs its article uses (ADR 0024).

//go:embed fonts/*.ttf
var fontFiles embed.FS

// The faces, in resource order: /F1 to /F7.
const (
	sans = iota
	sansBold
	sansItalic
	sansBoldItalic
	mono
	maths
	spare
	faceCount
)

var faceNames = [faceCount]string{
	"BeonuxSans-Regular", "BeonuxSans-SemiBold", "BeonuxSans-Italic", "BeonuxSans-BoldItalic",
	"BeonuxSansMono-Regular", "BeonuxSansMath", "DejaVuSerif",
}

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
	f := sans
	if bold || s&Bold != 0 {
		f++
	}
	if s&Italic != 0 {
		f += 2
	}
	return f
}

// faceWith is the face that draws r: the one asked for, or the first of the
// two others that has it. ok is false when none does.
func faceWith(want int, r rune) (face int, ok bool) {
	for _, f := range [...]int{want, maths, spare} {
		if faces()[f].cmap[r] != 0 {
			return f, true
		}
	}
	return want, false
}
