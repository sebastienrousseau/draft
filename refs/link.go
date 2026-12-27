// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package refs

import (
	"regexp"
	"strings"
)

var (
	// linked is an entry that is one Markdown link: "[Title](https://...)".
	linked = regexp.MustCompile(`^\s*\[(.+)\]\(https?://\S+\)\s*$`)
	// shortLead is what a list of links gives before the title: "Said et
	// al., 2013, " or "Virey, J. 2008, ".
	shortLead = regexp.MustCompile(`^\W*\p{Lu}[^,\d]{1,60},\s(?:\p{Lu}\.\s)*(?:1[89]|20)\d{2}[a-z]?,\s`)
	// siteName ends a page's title with the site it is on: " - PMC - NIH".
	siteName = regexp.MustCompile(`(?:\s[-–|]\s[^-–|]{2,40})+$`)
	// placed is text with a number after a comma, as a volume is: "A&A,
	// 594, A13" follows a short lead too, and is no title.
	placed = regexp.MustCompile(`,\s\d`)
	// mirrored is a new-style arXiv id, with its month, in the link of a
	// site that serves arXiv's papers under arXiv's own paths.
	mirrored = regexp.MustCompile(`https?://[^\s/"<>]+/(?:abs|pdf|html|papers)/(\d{2}(?:0[1-9]|1[0-2])\.\d{4,5}(?:v\d+)?)(?:\.pdf)?(?:[^\w.]|$)`)
)

// minLinkedWords is the least words a link's text must have to be read as a
// title: fewer are as often the name of a site.
const minLinkedWords = 3

// linkedTitle is the title of an entry that is a link with the title as its
// text, or a short author, year and title, or "" for any other entry.
func linkedTitle(text string) string {
	inner, isLink := text, false
	if m := linked.FindStringSubmatch(text); m != nil {
		inner, isLink = m[1], true
	}
	title := strings.TrimPrefix(inner, shortLead.FindString(inner))
	// Without a lead, a link's text with a year in it is a whole reference.
	if title == inner && (!isLink || anyYear.MatchString(inner)) {
		return ""
	}
	title = strings.TrimSpace(siteName.ReplaceAllString(title, ""))
	if len(strings.Fields(title)) < minLinkedWords || placed.MatchString(title) {
		return ""
	}
	return title
}
