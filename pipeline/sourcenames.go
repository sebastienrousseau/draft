// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"regexp"
	"slices"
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
	// A record may hold a byte order mark around each name (PMC13869605).
	title, authors = strings.ReplaceAll(title, "\uFEFF", ""), strings.ReplaceAll(authors, "\uFEFF", "")
	page := lettersOf(s.head)
	onPage := func(text string) bool {
		return !slices.ContainsFunc(strings.Fields(text), func(w string) bool { return !strings.Contains(page, lettersOf(w)) })
	}
	if len(strings.Fields(title)) > 1 && onPage(title) && !s.spells(title) {
		s.Title = texSigns.Replace(strings.Join(strings.Fields(title), " "))
	}
	names := authorBreak.Split(strings.TrimSpace(authors), -1)
	first := strings.Fields(names[0])
	if namedLater(s.head, strings.Join(first, " ")) {
		return s.withNumberedAuthor()
	}
	one := s.Alone
	if len(first) > 1 && onPage(surnameOf(first, s.head)) {
		s.Author = surnameOf(first, s.head)
		s.Title = strings.TrimSpace(beforeName(s.Title, strings.Join(first, " ")))
		one = len(names) == 1
	}
	s.Alone = s.alone(one)
	return s
}

// spells reports whether the page has the letters of title and writes them
// better. A record can lack the space where the page began a line: the page has
// more words. It can have a gap for the "&" of "RTT&RSSI" (2612.00110).
func (s sourceInfo) spells(title string) bool {
	if lettersOf(title) != lettersOf(s.Title) || spacedCapitals.MatchString(s.Title) {
		return false
	}
	return strings.Contains(title, "  ") ||
		gluedWords.MatchString(title) && len(strings.Fields(s.Title)) > len(strings.Fields(title))
}

// namedLater reports whether the page names someone before name, whom the
// record alone gives: the author who answers letters can be the fifth
// (2510.06454, 2027-01-01).
func namedLater(head, name string) bool {
	before, _, found := strings.Cut(head, name)
	return found && nameBefore.MatchString(before)
}

// nameBefore is the sign or word that parts two names, not a paragraph away:
// "1234567890():,;" is how a journal tests its font.
var nameBefore = regexp.MustCompile(`(?:[,;&·]|\band)[ \t]*\n?[ \t]*$`)

// withNumberedAuthor is s with the first author its page gave, or none where
// that may end in a raised letter: "Rutherforda" is Rutherford.
func (s sourceInfo) withNumberedAuthor() sourceInfo {
	if !regexp.MustCompile(regexp.QuoteMeta(s.Author) + "[" + nameMarks + "]").MatchString(s.head) {
		s.Author = ""
	}
	return s
}

// texSigns is how TeX writes "χ2" and the two dashes of a page.
var texSigns = strings.NewReplacer("^", "", "---", "—", "--", "–")

// beforeName is title up to name, where the page runs on into its authors.
func beforeName(title, name string) string {
	if at := strings.Index(title, name); at > 0 {
		return title[:at]
	}
	return title
}

// gluedWords is "Rooms:Meeting" or "CompromisedProcessing".
var gluedWords = regexp.MustCompile(`\p{Ll}[:,;]?\p{Lu}`)

// lettersOf is the letters and digits of text in lower case. A page and its
// record differ in dashes, spaces, accents and ligatures ("Workﬂow").
func lettersOf(text string) string {
	return strings.Map(func(c rune) rune {
		if unicode.IsLetter(c) || unicode.IsDigit(c) {
			return c
		}
		return -1
	}, withoutAccents.Replace(claims.Normalise(text)))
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
	// "Moein Taherinezhad1 , Sebastian Maier2,3" or "Wei-Wei Liu".
	authorLine = regexp.MustCompile(`^\p{Lu}[\p{Ll}'’]+(?:-\p{Lu}?[\p{Ll}'’]+)*\.?(?:\s\p{Lu}\.)?\s(\p{Lu}[\p{L}'’-]+)\p{N}*\s*(?:[,†*∗\p{N}]|and\b|$)`)
	// arxivStamp is the line arXiv prints down a preprint's margin.
	arxivStamp = regexp.MustCompile(`arXiv:\S+\s+\[[^\]]+\]\s+\d{1,2}\s+\p{L}{3}\s+((?:19|20)\d{2})`)
	// authorBreak parts the names in a PDF's author record.
	authorBreak = regexp.MustCompile(`\s*[;,]\s*|\s+and\s+`)
	// imprintYear is "JMIR Form Res 2026 | vol. 10", "eLife 2025;14:",
	// "(2026) 16:34488", "© 2026 The Authors" or
	// "Published: 4 May 2026".
	imprintYear = regexp.MustCompile(`(?:©|\(c\)|\bCopyright|\b(?:Published|Accepted)(?: online)?:?)[^\n\d]{0,40}(?:\d{1,2} \p{L}+ )?((?:19|20)\d{2})\b|\b((?:19|20)\d{2})(?: \| vol\b|;\d+:)|\(((?:19|20)\d{2})\) \d+:\d`)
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
	lines := strings.Split(strings.TrimSpace(firstStamp.ReplaceAllString(head, "")), "\n")
	info := openingOf(lines)
	info.head = head
	if t, a := inJournal(head, lines); t != "" {
		info.Title, info.Author = t, a
	} else if t, a := soleUnderBanner(lines); t != "" {
		info.Title, info.Author, info.Alone = t, a, true
	}
	if info.Author == "" {
		info = info.underHeader(lines)
	}
	if notATitle(info.Title) {
		info.Title = ""
	}
	info.DOI, info.Year = ownDOI(head), printedYear(head, firstPage(text))
	return info
}

// openingOf is the title in the first lines, at most three, and the author
// whose line ends it.
func openingOf(lines []string) sourceInfo {
	var info sourceInfo
	var title []string
	for i, l := range lines {
		l = strings.TrimSpace(l)
		if m := authorLine.FindStringSubmatch(l); m != nil && i > 0 && !runsOn.MatchString(lines[i-1]) {
			info.Author, info.Alone = m[1], strings.HasSuffix(l, m[1]) && noOther(lines[i+1:])
			break
		}
		if l == "" || len(title) == 3 {
			break
		}
		title = append(title, l)
	}
	info.Title = strings.Join(title, " ")
	return info
}

// runsOn ends a line of a title that the next line goes on with:
// "Occupation Numbers in / Statistical Physics".
var runsOn = regexp.MustCompile(`\b(?:an?|and|as|at|by|for|from|in|of|on|or|the|to|via|with)\s*$`)

// noOther reports that lines, those after an author's, name no second one and
// give one address at most.
func noOther(lines []string) bool {
	return strings.Count(strings.Join(lines, " "), "@") < 2 &&
		!slices.ContainsFunc(lines, func(l string) bool { return authorLine.MatchString(strings.TrimSpace(l)) })
}

// firstStamp is arXiv's stamp, or a page number, where it comes before the
// title.
var firstStamp = regexp.MustCompile(`^\s*(?:arXiv:\S+\s+\[[^\]]+\][^\n]*|\d{1,3}[ \t]*)\n`)

// noTitle is in a line that a template or a journal prints over a title.
var noTitle = regexp.MustCompile(`(?i)^MNRAS\b|\bmanuscript no\b|\bjournals template\b|\bcite this article\b|\btypeset using\b`)

// notATitle reports a template's or a journal's line, or one a font garbled.
func notATitle(line string) bool { return noTitle.MatchString(line) || wrongLetter.MatchString(line) }

// underHeader is s with the title and lead author of a page that opens with
// something else: the block above the first line of numbered names. It ends
// where that names the first author itself (2612.00528, 2027-01-01).
func (s sourceInfo) underHeader(lines []string) sourceInfo {
	end := slices.IndexFunc(lines, func(l string) bool { return abstractHead.MatchString(strings.TrimSpace(l)) })
	if end >= 0 {
		lines = lines[:end]
	}
	at := slices.IndexFunc(lines, func(l string) bool { return numberedNames.MatchString(strings.TrimSpace(l)) })
	if at < 1 {
		return s
	}
	names := strings.TrimSpace(lines[at])
	blocks := paragraphGap.Split(strings.TrimSpace(strings.Join(lines[:at], "\n")), -1)
	title := strings.Join(strings.Fields(blocks[len(blocks)-1]), " ")
	title, _, _ = strings.Cut(title, names[:strings.IndexAny(names, nameMarks)])
	if n := len(strings.Fields(title)); n < minTitleWords || n > maxTitleWords || instituteNumber.MatchString(title) {
		return s
	}
	s.Title, s.Author = strings.TrimRight(title, " :"), numberedNames.FindStringSubmatch(names)[1]
	return s
}

// instituteNumber follows a name, so what has one goes on into the authors.
var instituteNumber = regexp.MustCompile(`\p{Ll}\d+ ?,`)

// minTitleWords is the fewest of a title that is told by its place alone.
const minTitleWords = 3

// firstPage is text up to its first page break, and not more than a page
// holds: a journal may print its year at the foot.
func firstPage(text string) string {
	page, _, _ := strings.Cut(text, "\f")
	return page[:min(len(page), 12000)]
}

// inJournal is the title and lead author of a page set in a way this knows a
// journal by, the surest of them first.
func inJournal(head string, lines []string) (title, author string) {
	if m := citedAs.FindStringSubmatch(head); m != nil {
		return strings.Join(strings.Fields(lineEndHyphen.ReplaceAllString(m[2], "-")), " "), m[1]
	}
	if t, a := underKind(lines); t != "" {
		return t, a
	}
	return underBanner(lines)
}

// printedYear is the year of arXiv's stamp, else the one a journal prints with
// its name, a copyright or a date of publication, else the first over the
// abstract: one in the text can be a cited work's.
func printedYear(head, page string) string {
	over := head
	if at := abstractHead.FindStringIndex(head); at != nil {
		over = head[:at[0]]
	}
	for _, in := range []struct {
		pat  *regexp.Regexp
		text string
	}{{arxivStamp, head}, {imprintYear, page}, {firstYear, over}} {
		if m := in.pat.FindStringSubmatch(in.text); m != nil {
			return strings.Join(m[1:], "")
		}
	}
	return ""
}

// dottedNames is a line of authors as Springer Nature sets it, the first one's
// surname kept: "Ojonukpe Sylvester Egwuche · Japie Greeff".
var dottedNames = regexp.MustCompile(`^\p{Lu}[\p{L}.'’-]*(?:\s[\p{L}.'’-]+){0,3}\s(\p{Lu}[\p{L}'’-]+)[\p{N},]*\s+·\s+\p{Lu}[\p{L}.'’-]*\s\p{L}`)

// nameMarks is the numbers and signs that follow an author's name.
const nameMarks = `0123456789†‡§¶*∗`

// numberedNames is a line of authors with the numbers of their institutes, or
// signs for what they did: "Khanyisa Mahonisi1, Joshua Mbanga1,2 , Arshad
// Ismail3,4" and "Grit Bornschein†, Max Schwarze†".
var numberedNames = regexp.MustCompile(`^\p{Lu}[\p{L}.'’-]*(?:\s[\p{L}.'’-]+){0,3}\s(\p{Lu}[\p{L}'’-]+)[\d†‡§¶*∗][\d†‡§¶*∗,]*\s*[,&]\s*\p{Lu}[\p{L}.'’-]*(?:\s[\p{L}.'’-]+)*\s\p{Lu}[\p{L}'’-]+[\d†‡§¶*∗]`)

// citedAs is how a Frontiers or PLOS paper asks to be cited, beside its title.
var citedAs = regexp.MustCompile(`\n(?:CITATION|Citation:)\s+(\p{Lu}[\p{L}'’-]+)[^()]{1,300}\(20\d\d\)\s+([^.]{10,400})\.\s`)

// lineEndHyphen is one that a line ends on, which is the word's own there.
var lineEndHyphen = regexp.MustCompile(`-\n`)

// kindOfPaper is a line that only says what kind of paper follows, as BMC,
// JMIR and MDPI set it over the title.
var kindOfPaper = regexp.MustCompile(`(?i)^(?:article|original (?:paper|article|research)|research(?: article)?|review(?: article)?|viewpoint|case report)$`)

// underKind is the title and lead author under such a line: the next block of
// lines, and the first of the names after it, which have institutes' numbers or
// a correspondence mark.
func underKind(lines []string) (title, author string) {
	at := slices.IndexFunc(lines, func(l string) bool { return kindOfPaper.MatchString(strings.TrimSpace(l)) })
	if at < 0 {
		return "", ""
	}
	var words []string
	rest := lines[at+1:]
	for i, l := range rest {
		l = strings.TrimSpace(l)
		if abstractHead.MatchString(l) {
			break
		}
		if strings.EqualFold(l, "open access") {
			words = nil
			continue
		}
		if m := kindAuthor(rest, i); m != nil && len(words) > 0 {
			return strings.Join(words, " "), m[1]
		}
		if l != "" {
			words = append(words, strings.Fields(l)...)
		}
		if len(words) > maxTitleWords {
			break
		}
	}
	return "", ""
}

func kindAuthor(lines []string, i int) []string {
	line := strings.TrimSpace(lines[i])
	if strings.HasSuffix(line, ",") && i+1 < len(lines) {
		line += " " + strings.TrimSpace(lines[i+1])
	}
	if m := firstName.FindStringSubmatch(line); m != nil {
		return m
	}
	return markedNames.FindStringSubmatch(line)
}

// firstName opens a line of names, the surname kept: "Xijia Tang1,2, PhD".
var firstName = regexp.MustCompile(`^\p{Lu}[\p{L}.'’-]*(?:\s[\p{L}.'’-]+){0,3}\s(\p{Lu}[\p{L}'’-]+)(?:\s?\d[\d,*†]*(?:\s?[,;]|\s+and\b|\s*$)|[\s\p{Cf}]*,\d[\d,]*\s+\p{Lu})`)

// markedNames is a single-affiliation author list with no institute numbers,
// where the last, corresponding author carries a sign, and others may:
// "Chelsey C Damphousse, Olivia L Calvin, A David Redish*" (eLife 111762, 2027-01-02).
var markedNames = regexp.MustCompile(`^\p{Lu}[\p{L}.'’-]*(?:\s[\p{L}.'’-]+){0,3}\s(\p{Lu}[\p{L}'’-]+)[*†‡∗]*(?:,\s+\p{Lu}[\p{L}.'’-]*(?:\s[\p{L}.'’-]+){0,3}\s\p{Lu}[\p{L}'’-]+[*†‡∗]*)+[*†‡∗]$`)

// dateStrip opens the received or copyright line below a sole author under a
// journal banner (Scientific Reports s41598-026-76405-z, 2027-01-02).
var dateStrip = regexp.MustCompile(`^(?:Received|Accepted|Published):|^©\s`)

// maxTitleWords is how far a title goes on before what follows is no title.
const maxTitleWords = 45

// webAddress is the journal's, over its page.
var webAddress = regexp.MustCompile(`^(?:https?://|www\.)\S+$`)

// bannerWords are in a journal's own lines, which have dots too.
var bannerWords = regexp.MustCompile(`(?i)\b(?:access|article|journal|reports?|research|review|volume|published)\b`)

// underBanner is the title and lead author of a page that opens with its
// journal's banner: the title is the lines right above the dotted names, and
// is not the page's first block, which is where the banner is.
//
// Under a web address the names may have commas, as Scientific Reports sets
// them, and the title more lines.
func underBanner(lines []string) (title, author string) {
	names, most := dottedNames, 3
	if webAddress.MatchString(lines[0]) {
		names, most = numberedNames, 6
	}
	for i, l := range lines {
		line := strings.TrimSpace(l)
		if abstractHead.MatchString(line) {
			break
		}
		m := names.FindStringSubmatch(line)
		if m == nil || bannerWords.MatchString(l) {
			continue
		}
		if t := blockAbove(lines, i, most); t != "" {
			return t, m[1]
		}
		return "", ""
	}
	return "", ""
}

// soleUnderBanner finds a single author between a title block and a received
// or copyright strip under a journal banner (s41598-026-76405-z).
func soleUnderBanner(lines []string) (title, author string) {
	for i := 1; i+1 < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if abstractHead.MatchString(line) {
			break
		}
		m := authorLine.FindStringSubmatch(line)
		if m == nil || !strings.HasSuffix(line, m[1]) || !dateStrip.MatchString(strings.TrimSpace(lines[i+1])) {
			continue
		}
		if t := blockAbove(lines, i, 3); t != "" {
			return t, m[1]
		}
	}
	return "", ""
}

// blockAbove is up to most non-blank lines immediately above line i, or ""
// when none stand there or the block opens the page.
func blockAbove(lines []string, i, most int) string {
	from := i
	for from > 0 && i-from < most && strings.TrimSpace(lines[from-1]) != "" {
		from--
	}
	if from == 0 || from == i {
		return ""
	}
	return strings.Join(strings.Fields(strings.Join(lines[from:i], " ")), " ")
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
