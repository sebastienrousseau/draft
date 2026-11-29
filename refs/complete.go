// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package refs

import (
	"strconv"
	"strings"
)

// Complete fills the fields ref lacks from fields another reader proposed,
// as a model reading the entry does. A field is kept only when it is a
// stretch of the entry's own text: a title or first author found in Raw,
// a year written in it. A field ref already has is never replaced, so the
// fixed rules decide wherever they can.
func Complete(ref Reference, firstAuthor, title, year string) Reference {
	raw := normalise(ref.Raw)
	if ref.Title == "" && len(title) >= 8 && strings.Contains(raw, normalise(title)) {
		ref.Title = strings.TrimSpace(title)
	}
	if ref.FirstAuthor == "" && firstAuthor != "" && strings.Contains(raw, normalise(firstAuthor)) {
		ref.FirstAuthor = strings.TrimSpace(firstAuthor)
	}
	if ref.Year == 0 && anyYear.MatchString(year) && strings.Contains(ref.Raw, strings.TrimSpace(year)) {
		ref.Year, _ = strconv.Atoi(strings.TrimSpace(year)[:4])
	}
	return ref
}

// Incomplete reports whether ref lacks a field resolution reads.
func Incomplete(ref Reference) bool {
	return ref.Title == "" || ref.FirstAuthor == "" || ref.Year == 0
}
