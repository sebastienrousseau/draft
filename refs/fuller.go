// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package refs

// Fuller is whichever of two readings of one reference list holds more whole
// entries, and the first when they hold as many.
func Fuller(a, b string) string {
	if wholeEntries(b) > wholeEntries(a) {
		return b
	}
	return a
}

// maxEntryLen is longer than any but an entry that has run into the next one
// or into the text around the list.
const maxEntryLen = 700

// wholeEntries counts the entries that carry an author, a title and a year and
// are no longer than one entry is.
func wholeEntries(list string) int {
	n := 0
	for _, r := range Parse(list, "") {
		if r.FirstAuthor != "" && r.Title != "" && r.Year != 0 && len(r.Raw) <= maxEntryLen {
			n++
		}
	}
	return n
}
