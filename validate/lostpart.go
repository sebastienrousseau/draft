// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package validate

import (
	"regexp"
	"strings"
)

// bareArticle is an article without its noun: "we see that an en is not
// represented" was headed "An is not represented" (2611.10936, 2026-12-31).
var bareArticle = regexp.MustCompile(`(?i)\b(?:an?|the) (?:is|are|was|were|has|have|of|in)\b`)

// numbered is a word that a number is joined to: "4-head".
var numbered = regexp.MustCompile(`\b(\d+)[-–](\p{L}{3,})`)

// losesAPart reports that h leaves out what one of its words is nothing
// without: an article its noun, or "4-head" its number. "A single 4–head
// attention layer" was titled "single head attention" (2611.10936,
// 2026-12-31).
func losesAPart(h, p string) bool {
	if bareArticle.MatchString(h) {
		return true
	}
	h = strings.ReplaceAll(strings.ToLower(h), "–", "-")
	for _, m := range numbered.FindAllStringSubmatch(strings.ToLower(p), -1) {
		if regexp.MustCompile(`\b`+m[2]+`\b`).MatchString(h) && !strings.Contains(h, m[1]+"-"+m[2]) {
			return true
		}
	}
	return false
}
