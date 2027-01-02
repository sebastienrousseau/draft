// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package validate

import (
	"strings"
	"testing"
)

// What is taken for the model's own note is a part of the article, and blank
// lines at its end say nothing about how it ends.
func FuzzTheEndOfAnArticle(f *testing.F) {
	f.Add("# T\n\nIt ends.\n\n## References\n\n1. paper.pdf")
	f.Add("The article is already complete: it ends with the reference list.")
	f.Add("```\ncode")
	f.Add("“Quoted.” [1]\n\n| a | b |")
	f.Add("ends \xff\n\u2028")
	f.Fuzz(func(t *testing.T, md string) {
		if note := WorkingNote(md); !strings.Contains(md, note) {
			t.Errorf("the note %q is not in %q", note, md)
		}
		if EndsWhole(md) != EndsWhole(md+"\n\n") {
			t.Errorf("a blank line changes how %q ends", md)
		}
	})
}
