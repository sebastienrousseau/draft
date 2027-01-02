// SPDX-FileCopyrightText: 2027 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pdf

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"
)

// boxes is a page of pdftotext's word boxes, a word a line: "x0 y0 x1 y1 text".
func boxes(words ...string) string {
	out := `<page width="600" height="800">`
	for _, w := range words {
		f := strings.Fields(w)
		out += fmt.Sprintf(`<word xMin="%s" yMin="%s" xMax="%s" yMax="%s">%s</word>`, f[0], f[1], f[2], f[3], f[4])
	}
	return out
}

// "MBH ≳ 10 to the 6th" was quoted as "MBH ≳ 106" (2611.28220), and the
// "Cantor space 2 to the N" as "2N" (2510.14716, 2027-01-01).
func TestRaisedLettersAreFoundByTheirPlace(t *testing.T) {
	for name, c := range map[string]struct {
		words []string
		want  []RaisedText
	}{
		"a power":             {[]string{"0 100 20 110 for", "22 100 40 110 MBH", "42 100 52 110 10", "52 99 56 105 6", "58 100 70 110 suns"}, []RaisedText{{"for MBH 10", "6", "suns"}}},
		"at the page's start": {[]string{"42 100 52 110 2", "52 99 56 105 N"}, []RaisedText{{"2", "N", ""}}},
		"before its letter":   {[]string{"0 100 20 110 and", "24 99 28 105 1", "28 100 50 110 H-NMR", "52 100 60 110 was", "62 100 70 110 seen", "72 100 80 110 in"}, []RaisedText{{"and", "1", "H-NMR was seen"}}},
		"lowered":             {[]string{"0 100 10 110 IC", "10 105 14 111 50"}, nil},
		"small capitals":      {[]string{"0 100 10 110 P", "10 102 30 110 ARSE"}, nil},
		"as large":            {[]string{"0 100 10 110 of", "10 98 30 106 towns"}, nil},
		"full-box power":      {[]string{"0 100 10 110 χ", "10 96 14 106 2", "18 100 30 110 ="}, []RaisedText{{"χ", "2", "="}}},
		"set apart":           {[]string{"0 100 10 110 of", "12 99 16 105 6", "18 100 30 110 b"}, nil},
		"just too far":        {[]string{"0 100 10 110 of", "11.5 99 16 105 6"}, nil},
		"over the word":       {[]string{"0 100 30 110 town", "5 99 9 105 6"}, nil},
		"at the word's head":  {[]string{"0 100 10 110 of", "10 94 14 100 6"}, nil},
		"just too low":        {[]string{"0 100 10 110 of", "10 102 14 108 6"}, nil},
		"on another line":     {[]string{"0 100 10 110 of", "10 80 14 86 6"}, nil},
		"an ordinal":          {[]string{"0 100 10 110 19", "10 99 16 105 th"}, nil},
		"a prime":             {[]string{"0 100 10 110 C", "10 99 12 105 ′"}, nil},
	} {
		if got := Raised(context.Background(), readAs(t, boxes(c.words...))); !slices.Equal(got, c.want) {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
	}
	if got := Raised(context.Background(), readAs(t, "no boxes")); got != nil {
		t.Errorf("without boxes: %q", got)
	}
	if got := Raised(context.Background(), "notes.txt"); got != nil {
		t.Errorf("a text file: %q", got)
	}
}
