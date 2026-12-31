// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"regexp"
	"strings"
	"unicode"

	"github.com/sebastienrousseau/draft/claims"
)

// sourceInfo is what a source's first page says it is: the title, the
// lead author's surname and the year, each read by a fixed rule and each
// empty when the page does not show it.
type sourceInfo struct {
	Title, Author, Year string
	// DOI is the identifier its first page gives, if any (see ownDOI).
	DOI string
	// Alone says the source names one author, so "et al." would be wrong.
	Alone bool
	// head is the start of the text the rest was read from.
	head string
}

// recorded is s with the title and authors a PDF's own record gives, each
// taken only when the first page says it too: a record is as often a file
// name or a template's title, left by whatever made the file.
func (s sourceInfo) recorded(title, authors string) sourceInfo {
	page := strings.ToLower(claims.Normalise(s.head)) // "Workﬂow" for "Workflow"
	onPage := func(text string) bool {
		for _, w := range strings.Fields(strings.ToLower(claims.Normalise(text))) {
			if !strings.Contains(page, strings.Trim(w, ".,:;")) {
				return false
			}
		}
		return true
	}
	if len(strings.Fields(title)) > 1 && onPage(title) {
		s.Title = strings.Join(strings.Fields(title), " ")
	}
	names := authorBreak.Split(strings.TrimSpace(authors), -1)
	first := strings.Fields(names[0])
	if len(first) > 1 && onPage(first[len(first)-1]) {
		s.Author = first[len(first)-1]
		// A record may name the first of six authors only (PMC13534601).
		more := regexp.MustCompile(regexp.QuoteMeta(s.Author) + `[\s\p{N},*†∗]*(?:[,·&]|and\b)\s*\p{Lu}`)
		s.Alone = len(names) == 1 && !more.MatchString(s.head)
	}
	return s
}

// known reports a title that is the source's: the text's first lines alone
// can be a journal's banner, so they count only above a line of authors.
func (s sourceInfo) known() bool { return s.Title != "" && s.Author != "" }

// by is the source's authors as a digest names them.
func (s sourceInfo) by() string {
	if s.Alone {
		return s.Author
	}
	return s.Author + " et al."
}

// link is a permanent address for the source, or "". A DOI that is not
// arXiv's own may be a cited work's, so only a stamped preprint has one.
func (s sourceInfo) link() string {
	if id, ok := strings.CutPrefix(s.DOI, arxivDOI); ok {
		return "https://arxiv.org/abs/" + id
	}
	return ""
}

var (
	// authorLine opens a line of names: "Yiwen Song1 , Yale Song1" or
	// "Moein Taherinezhad1 , Sebastian Maier2,3".
	authorLine = regexp.MustCompile(`^\p{Lu}[\p{Ll}'’-]+(?:\s\p{Lu}\.)?\s(\p{Lu}[\p{L}'’-]+)\p{N}*\s*(?:[,†*∗\p{N}]|and\b|$)`)
	// arxivStamp is the line arXiv prints down a preprint's margin.
	arxivStamp = regexp.MustCompile(`arXiv:\S+\s+\[[^\]]+\]\s+\d{1,2}\s+\p{L}{3}\s+((?:19|20)\d{2})`)
	// authorBreak parts the names in a PDF's author record.
	authorBreak = regexp.MustCompile(`\s*[;,]\s*|\s+and\s+`)
	firstYear   = regexp.MustCompile(`\b((?:19|20)\d{2})\b`)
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
	info := sourceInfo{head: head}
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
	if t, a := underBanner(lines); t != "" {
		info.Title, info.Author = t, a
	}
	info.DOI = ownDOI(head)
	if m := arxivStamp.FindStringSubmatch(head); m != nil {
		info.Year = m[1]
	} else if m := firstYear.FindStringSubmatch(head); m != nil {
		info.Year = m[1]
	}
	return info
}

// dottedNames is a line of authors as Springer Nature sets it, the first one's
// surname kept: "Ojonukpe Sylvester Egwuche · Japie Greeff".
var dottedNames = regexp.MustCompile(`^\p{Lu}[\p{L}.'’-]*(?:\s[\p{L}.'’-]+){0,3}\s(\p{Lu}[\p{L}'’-]+)[\p{N},]*\s+·\s+\p{Lu}[\p{L}.'’-]*\s\p{L}`)

// bannerWords are in a journal's own lines, which have dots too.
var bannerWords = regexp.MustCompile(`(?i)\b(?:access|article|journal|reports?|research|review|volume|published)\b`)

// underBanner is the title and lead author of a page that opens with its
// journal's banner: the title is the lines right above the dotted names, and
// is not the page's first block, which is where the banner is.
func underBanner(lines []string) (title, author string) {
	for i, l := range lines {
		m := dottedNames.FindStringSubmatch(strings.TrimSpace(l))
		if m == nil || bannerWords.MatchString(l) {
			continue
		}
		from := i
		for from > 0 && i-from < 3 && strings.TrimSpace(lines[from-1]) != "" {
			from--
		}
		if from == 0 || from == i {
			return "", ""
		}
		return strings.Join(strings.Fields(strings.Join(lines[from:i], " ")), " "), m[1]
	}
	return "", ""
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
