// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"regexp"
	"strings"
	"unicode"
)

// sourceInfo is what a source's first page says it is: the title, the
// lead author's surname and the year, each read by a fixed rule and each
// empty when the page does not show it.
type sourceInfo struct {
	Title, Author, Year string
	// DOI is the identifier its first page gives, if any (see ownDOI).
	DOI string
}

var (
	// authorLine opens a line of names: "Yiwen Song1 , Yale Song1" or
	// "Moein Taherinezhad1 , Sebastian Maier2,3".
	authorLine = regexp.MustCompile(`^\p{Lu}[\p{Ll}'’-]+(?:\s\p{Lu}\.)?\s(\p{Lu}[\p{L}'’-]+)\p{N}*\s*(?:[,†*∗\p{N}]|and\b|$)`)
	// arxivStamp is the line arXiv prints down a preprint's margin.
	arxivStamp = regexp.MustCompile(`arXiv:\S+\s+\[[^\]]+\]\s+\d{1,2}\s+\p{L}{3}\s+((?:19|20)\d{2})`)
	firstYear  = regexp.MustCompile(`\b((?:19|20)\d{2})\b`)
)

// readSourceInfo reads a source's first page: the title is its first
// lines up to a blank line or the author line, at most three; the lead
// author is the surname that opens the author line; the year is arXiv's
// stamp, else the first year on the page.
func readSourceInfo(text string) sourceInfo {
	head := text
	if len(head) > 3000 {
		head = head[:3000]
	}
	lines := strings.Split(strings.TrimSpace(head), "\n")
	var info sourceInfo
	var title []string
	for i, l := range lines {
		l = strings.TrimSpace(l)
		if m := authorLine.FindStringSubmatch(l); m != nil && i > 0 {
			info.Author = m[1]
			break
		}
		if l == "" || len(title) == 3 {
			break
		}
		title = append(title, l)
	}
	info.Title = strings.Join(title, " ")
	info.DOI = ownDOI(head)
	if m := arxivStamp.FindStringSubmatch(head); m != nil {
		info.Year = m[1]
	} else if m := firstYear.FindStringSubmatch(head); m != nil {
		info.Year = m[1]
	}
	return info
}

// names are the words that name the source in prose: the lead author's
// surname, and the title's first word when it reads as a name
// ("PaperOrchestra", "CycleResearcher"): capitalised, five letters or
// more, and not a common opening word.
func (s sourceInfo) names() []string {
	var out []string
	if s.Author != "" {
		out = append(out, s.Author)
	}
	if f := strings.Fields(s.Title); len(f) > 0 {
		w := strings.TrimRight(f[0], ":,.")
		if len(w) >= 5 && unicode.IsUpper(rune(w[0])) && !commonOpening[strings.ToLower(w)] {
			out = append(out, w)
		}
	}
	return out
}

// describe is the source as the writer's ledger names it.
func (s sourceInfo) describe() string {
	var parts []string
	if s.Title != "" {
		parts = append(parts, "“"+s.Title+"”")
	}
	if s.Author != "" {
		parts = append(parts, s.Author+" et al.")
	}
	if s.Year != "" {
		parts = append(parts, s.Year)
	}
	return strings.Join(parts, ", ")
}

// commonOpening are title words that name nothing.
var commonOpening = map[string]bool{
	"towards": true, "toward": true, "about": true, "beyond": true, "learning": true, "large": true,
	"understanding": true, "improving": true, "efficient": true, "scaling": true, "joint": true,
	"european": true, "national": true, "global": true, "digital": true, "annual": true,
}
