// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package validate

import (
	"slices"
	"strings"
)

// stemLen is how much of a word must agree for two forms of it to count as
// one: "authenticating" is in a passage that has "authentication".
const stemLen = 5

// KeepsToPassage reports that every word of a heading that says something is
// also in the passage it heads, in some form. A heading the model reached
// for its own words in is where it overstates: "The Vulnerable Foundation of
// Modern Cryptography" headed a passage on one scheme's proof (2607.18538,
// 2026-12-25). It checks words, not what the heading makes of them.
func KeepsToPassage(heading, passage string) bool {
	in := paraWordPat.FindAllString(strings.ToLower(passage), -1)
	return !slices.ContainsFunc(paraWordPat.FindAllString(strings.ToLower(heading), -1), func(w string) bool {
		return !linkWords[w] && !slices.ContainsFunc(in, func(o string) bool { return sameStem(w, o) })
	})
}

// linkWords carry no fact of their own.
var linkWords = map[string]bool{
	"a": true, "an": true, "and": true, "as": true, "at": true, "by": true, "for": true, "from": true, "how": true, "in": true,
	"is": true, "of": true, "on": true, "or": true, "s": true, "the": true, "to": true, "what": true, "where": true, "with": true, "are": true,
}

func sameStem(a, b string) bool {
	return a == b || (len(a) >= stemLen && len(b) >= stemLen && a[:stemLen] == b[:stemLen])
}
