// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package resolve

import (
	"fmt"
	"slices"
	"strings"

	"github.com/sebastienrousseau/draft/refs"
)

const (
	// minSwapped is the shortest name read as misspelt: of shorter ones, many
	// are another name with its letters in another order.
	minSwapped = 4
	// maxSlipped is how many words in a row are a change of wording. More is
	// another version of the title.
	maxSlipped = 2
)

// misspelt says which author of the record the entry has with two letters the
// wrong way round, or "". It looks only before the title, where the authors
// are, and passes over a name that is another author's.
func misspelt(ref refs.Reference, w Work) string {
	list, _, _ := strings.Cut(ref.Raw, ref.Title)
	in, known := words(list), words(strings.Join(w.Authors, " "))
	for _, a := range unnamed(in, w) {
		for _, name := range words(a) {
			i := slices.IndexFunc(in, func(o string) bool { return swapped(o, name) && !slices.Contains(known, o) })
			if i >= 0 {
				return fmt.Sprintf("the entry writes %q, the record %q", in[i], a)
			}
		}
	}
	return ""
}

// swapped reports two words that are one but for two letters side by side
// that changed places.
func swapped(a, b string) bool {
	if len(a) != len(b) || len(a) < minSwapped || a == b {
		return false
	}
	i := 0
	for a[i] == b[i] {
		i++
	}
	return i+1 < len(a) && a[i] == b[i+1] && a[i+1] == b[i] && a[i+2:] == b[i+2:]
}

// slipped reports a title that is the record's but for a word or two inside
// it, where the record has another or none. A title the parser read too much
// or too little into differs at an end, so what is inside is the entry's own.
func slipped(ours, theirs string) bool {
	a, b := words(ours), words(theirs)
	head := shared(a, b)
	a, b = a[head:], b[head:]
	slices.Reverse(a)
	slices.Reverse(b)
	tail := shared(a, b)
	entry, record := a[tail:], b[tail:]
	if head == 0 || tail == 0 || len(entry) > maxSlipped || len(record) > maxSlipped {
		return false
	}
	known := words(theirs)
	return slices.ContainsFunc(entry, func(w string) bool { return len(w) > 3 && lacks([]string{w}, known) && !kin(w, record) })
}

// shared is how many words a and b begin with in common.
func shared(a, b []string) int {
	n := 0
	for n < len(a) && n < len(b) && a[n] == b[n] {
		n++
	}
	return n
}

// kin reports a word that begins as one of ws does: "modelling" and
// "modeling", "marsh" and "marshes".
func kin(w string, ws []string) bool {
	return slices.ContainsFunc(ws, func(o string) bool { return strings.HasPrefix(o, w[:4]) })
}
