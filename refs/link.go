// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package refs

import (
	"cmp"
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

// listedID is an arXiv id in brackets before a title, as arXiv heads its pages:
// "[2507.10676] Manarat: ...".
var listedID = regexp.MustCompile(`^\W*(\d{2}(?:0[1-9]|1[0-2])\.\d{4,5})(?:v\d+)?\]\s+\p{L}`)

// minBareWords is the least words an entry that is a title alone must have:
// fewer are as often a heading of the page.
const minBareWords = 6

// bareTitle is an entry that is a title and nothing else, less the site it is
// on, or "". One with a full stop or a year in it has other parts.
func bareTitle(text string) string {
	text = strings.TrimSpace(listedID.ReplaceAllStringFunc(text, func(m string) string { return m[len(m)-1:] }))
	title := strings.TrimSpace(siteName.ReplaceAllString(text, ""))
	if len(strings.Fields(title)) < minBareWords || strings.ContainsAny(title, ".;()[]") || anyYear.MatchString(title) || placed.MatchString(title) {
		return ""
	}
	return title
}

// arxivHosts are sites that do serve arXiv's papers under arXiv's own paths.
var arxivHosts = regexp.MustCompile(`(?i)^https?://(?:[\w-]+\.)*(?:arxiv\.org|alphaxiv\.org|arxiv\.gg|lanl\.gov|ar5iv\.org|huggingface\.co|paperswithcode\.com|scirate\.com|semanticscholar\.org|catalyzex\.com)/`)

// arxivPath is an arXiv id, new or old, in arXiv's own path at any site.
var arxivPath = regexp.MustCompile(`https?://[^\s/"<>]+/(?:abs|pdf)/(?:\d{4}\.\d{4,5}|[a-z-]+/\d{7})(?:v\d+)?(?:\.pdf)?\.?(?:[^\w.]|$)`)

// natureHosts are the sites that serve Springer Nature's articles, and
// naturePath is one of its article numbers in its own path at any site.
var (
	natureHosts = regexp.MustCompile(`(?i)^https?://(?:[\w-]+\.)*(?:nature|springer|springernature|springeropen|biomedcentral)\.com/`)
	naturePath  = regexp.MustCompile(`https?://[^\s/"<>]+/articles/(?:srep\d+|s4\d{4}-\d{3}-\d{5}-[\dxyz])(?:\.pdf)?\.?(?:[^\w.]|$)`)
)

// Misplaced is a link in an entry that has arXiv's path and an arXiv id, or
// Nature's, at a site that is not theirs and does not serve their papers, or "".
func Misplaced(text string) string {
	return cmp.Or(elsewhere(text, arxivPath, arxivHosts), elsewhere(text, naturePath, natureHosts))
}

// elsewhere is the link in text with a site's path that is at none of hosts.
func elsewhere(text string, path, hosts *regexp.Regexp) string {
	link := strings.TrimRight(path.FindString(text), trailing+" \"")
	if hosts.MatchString(link) {
		return ""
	}
	return link
}
