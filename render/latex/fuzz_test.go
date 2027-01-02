// SPDX-FileCopyrightText: 2027 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package latex

import (
	"strings"
	"testing"
)

func FuzzLaTeXEscape(f *testing.F) {
	for _, seed := range []string{
		"",
		"plain text",
		`\input{/etc/passwd}`,
		`100% & $x^2$ #1 _a ~b {c}`,
		`\$\%\&\#\_\{\}`,
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input string) {
		got := Escape(input)
		// After removing valid escape sequences, no raw special character may remain.
		cleaned := strings.NewReplacer(
			`\textbackslash{}`, "",
			`\textasciitilde{}`, "",
			`\textasciicircum{}`, "",
			`\{`, "",
			`\}`, "",
			`\$`, "",
			`\&`, "",
			`\#`, "",
			`\_`, "",
			`\%`, "",
		).Replace(got)
		if strings.ContainsAny(cleaned, `\{}$&#_%~^`) {
			t.Fatalf("Escape(%q) = %q left unescaped specials in %q", input, got, cleaned)
		}
	})
}
