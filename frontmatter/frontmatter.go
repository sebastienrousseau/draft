// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package frontmatter extracts metadata from article Markdown and generates YAML
// frontmatter, as well as splitting and combining frontmatter and article bodies.
package frontmatter

import (
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// MaxArticleBytes bounds how large a Markdown file ProcessFile will read. An
// article is prose; anything past this is a mistake, and reading it would cost
// several times its size once metadata extraction runs over it.
const MaxArticleBytes = 32 << 20

var (
	titlePat    = regexp.MustCompile(`(?m)^#\s+(.+)$`)
	boldLinePat = regexp.MustCompile(`(?m)^\*\*(.+?)\*\*\s*$`)
	// quotedLeadPat is a digest's standfirst: a quotation with its source.
	quotedLeadPat       = regexp.MustCompile(`(?m)^\*\*"(.+?)"\*\* — `)
	deckPat             = regexp.MustCompile(`(?is)<p\s+class="deck">(.*?)</p>`)
	tldrPat             = regexp.MustCompile(`(?i)<p\s+class="post-lead-tldr"><strong>TL;DR\.?</strong>\s*(.*?)</p>`)
	execSummaryPat      = regexp.MustCompile(`(?s)>\s*\*\*Executive Summary\*\*\s*\n(.*?)(?:\n\n|\n#|$)`)
	htmlTagPat          = regexp.MustCompile(`<[^>]*>`)
	mdLinkPat           = regexp.MustCompile(`\[(.*?)\]\([^\)]*\)`)
	mdFormatPat         = regexp.MustCompile(`[*_` + "`" + `~]`)
	slugRepeatPat       = regexp.MustCompile(`-{2,}`)
	frontmatterBlockPat = regexp.MustCompile(`(?s)^---\r?\n(.*?)\r?\n---\r?\n?`)
	datePrefixPat       = regexp.MustCompile(`^(\d{4}-\d{2}-\d{2})-`)
	// topFieldLinePat is a top-level "key: value" line. A key can be quoted, or
	// hold dots, spaces and colons ("og:title"); its colon ends the line or has
	// a space after it.
	topFieldLinePat = regexp.MustCompile(`^("(?:[^"\\]|\\.)+"|'(?:[^']|\'\')+'|[^\s#"'&*!|>%@` + "`" + `\[\]{},?:-][^#]*?)[ \t]*:(?:[ \t]+(.*))?$`)
	plainKeyPat     = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]*$`)

	financePat  = regexp.MustCompile(`(?i)\b(bank\w*|finan\w*|fiduciary|ledger\w*)\b`)
	securityPat = regexp.MustCompile(`(?i)\b(security|dora|crypto\w*|audit\w*)\b`)
	aiPat       = regexp.MustCompile(`(?i)\b(ai|agent\w*|model\w*|gemma\w*)\b`)
)

// PartOfSet reports whether path belongs to a generated body/frontmatter/final
// trio, either by filename suffix or by sitting in a day-folder source/ or
// final/ directory.
func PartOfSet(path string) bool {
	base := filepath.Base(path)
	stem := strings.TrimSuffix(base, filepath.Ext(base))
	if strings.HasSuffix(stem, "-body") || strings.HasSuffix(stem, "-final") || strings.HasSuffix(stem, "-frontmatter") {
		return true
	}
	dirName := filepath.Base(filepath.Dir(path))
	return dirName == "source" || dirName == "final"
}

// Metadata holds extracted article metadata fields used to build YAML frontmatter.
type Metadata struct {
	Title       string
	Subtitle    string
	Description string
	Excerpt     string
	Keywords    string
	Tags        string
	Category    string
	Slug        string
}

// Split divides a raw document into frontmatter (if present) and body content.
func Split(content string) (string, string) {
	content = strings.TrimSpace(content)
	if loc := frontmatterBlockPat.FindStringIndex(content); loc != nil && loc[0] == 0 {
		fm := content[loc[0]:loc[1]]
		body := strings.TrimSpace(content[loc[1]:])
		return fm, body
	}
	return "", content
}

// Combine joins a YAML frontmatter block (with --- delimiting lines) and a Markdown body.
func Combine(frontmatterYAML, body string) string {
	fm := strings.TrimSpace(frontmatterYAML)
	bd := strings.TrimSpace(body)
	if fm == "" {
		return bd
	}
	if !strings.HasPrefix(fm, "---") {
		fm = "---\n\n" + fm
	}
	// Closed means the last LINE is a delimiter, not merely that the last
	// characters happen to be dashes.
	if fm != "---" && !strings.HasSuffix(fm, "\n---") {
		fm += "\n---"
	}
	return fm + "\n\n" + bd + "\n"
}

// ExtractMetadata parses the Markdown body and extracts metadata for frontmatter generation.
func ExtractMetadata(markdown string) Metadata {
	_, body := Split(markdown)
	title := articleTitle(body)
	subtitle := standfirst(body)
	desc := describe(description(body, title, subtitle), 200)
	excerpt := desc
	if len(subtitle) > len(desc) {
		excerpt = subtitle
	}
	keywords := strings.Join(keyTerms(title, body), ", ")
	return Metadata{
		Title:       title,
		Subtitle:    subtitle,
		Description: desc,
		Excerpt:     shorten(excerpt, 220),
		Keywords:    keywords,
		Tags:        keywords,
		Category:    inferCategory(title, body),
		Slug:        Slugify(title),
	}
}

func articleTitle(body string) string {
	if m := titlePat.FindStringSubmatch(body); len(m) >= 2 {
		return cleanText(m[1])
	}
	return "Untitled Article"
}

// standfirst is the subtitle: the deck paragraph when present, otherwise the
// first standalone bold line, unless that is a byline or a section label.
func standfirst(body string) string {
	if m := deckPat.FindStringSubmatch(body); len(m) >= 2 {
		if s := cleanText(m[1]); s != "" {
			return s
		}
	}
	m := boldLinePat.FindStringSubmatch(body)
	if len(m) < 2 {
		return ""
	}
	candidate := cleanText(m[1])
	lower := strings.ToLower(candidate)
	if strings.HasPrefix(lower, "author") || strings.HasPrefix(lower, "executive summary") {
		return ""
	}
	return candidate
}

// description is the first of the TL;DR, the executive summary, the
// subtitle, the quotation a digest opens on and the title that has any text.
func description(body, title, subtitle string) string {
	if m := tldrPat.FindStringSubmatch(body); len(m) >= 2 {
		if d := cleanText(m[1]); d != "" {
			return d
		}
	}
	quoted := ""
	if m := quotedLeadPat.FindStringSubmatch(body); m != nil {
		quoted = cleanText(m[1])
	}
	for _, d := range []string{executiveSummary(body), subtitle, quoted} {
		if d != "" {
			return d
		}
	}
	return title
}

// executiveSummary is the executive summary's lines, stripped of quote and
// list markers, run together.
func executiveSummary(body string) string {
	m := execSummaryPat.FindStringSubmatch(body)
	if len(m) < 2 {
		return ""
	}
	var items []string
	for _, l := range strings.Split(m[1], "\n") {
		l = strings.TrimSpace(l)
		l = strings.TrimSpace(strings.TrimPrefix(l, ">"))
		l = strings.TrimPrefix(l, "-")
		l = strings.TrimPrefix(l, "*")
		if l = cleanText(l); l != "" {
			items = append(items, l)
		}
	}
	return strings.Join(items, " ")
}

// keyTerms are the keywords and tags: title terms lead (they are topical by
// construction), then the most frequent content words from the body, twelve
// at most. H2 headings are deliberately not harvested: in practice they are
// sentence fragments, not keywords.
func keyTerms(title, body string) []string {
	kw := dedupeStrings(append(extractKeyTerms(title), extractKeyTerms(body)...))
	if len(kw) > 12 {
		kw = kw[:12]
	}
	return kw
}

// parseFields is the values parseBlock reads.
func parseFields(fm string) map[string]string {
	fields, _ := parseBlock(fm)
	return fields
}

// parseBlock reads every top-level field of a frontmatter block, its value
// raw so a curated one is written back as it was: an empty one, a block
// scalar and a list, indented or not. comments is the comment lines above
// each field, by its key, and under "" those after the last one; draft's own
// headings are not among them, as it writes them again.
func parseBlock(fm string) (fields, comments map[string]string) {
	fields, comments = make(map[string]string), make(map[string]string)
	above := ""
	lines := strings.Split(strings.ReplaceAll(fm, "\r\n", "\n"), "\n")
	for i := 0; i < len(lines); i++ {
		above += ownComment(lines[i])
		m := topFieldLinePat.FindStringSubmatch(lines[i])
		if m == nil {
			continue
		}
		key := plainKey(m[1])
		block, last := readBlockContinuation(lines, i+1)
		fields[key] = strings.Join(append([]string{strings.TrimSpace(m[2])}, block...), "\n")
		comments[key], above, i = above, "", last
	}
	comments[""] = above
	return fields, comments
}

// ownComment is line and its line end when it is a comment of the user's.
func ownComment(line string) string {
	if !strings.HasPrefix(line, "#") || slices.Contains(ownHeadings, line) {
		return ""
	}
	return strings.TrimRight(line, " \t") + "\n"
}

// plainKey is a key without quotes it does not need, so "title" and title are
// one field; any other stays as it was written.
func plainKey(key string) string {
	if bare := strings.Trim(key, `"'`); plainKeyPat.MatchString(bare) {
		return bare
	}
	return key
}

func readBlockContinuation(lines []string, start int) ([]string, int) {
	var block []string
	j := start
	for j < len(lines) && isBlockContinuation(lines, j) {
		block = append(block, strings.TrimRight(lines[j], " \t"))
		j++
	}
	return block, j - 1
}

// isBlockContinuation reports a line of the value above it. A blank line or a
// comment is one only when the value goes on after it.
func isBlockContinuation(lines []string, at int) bool {
	for _, line := range lines[at:] {
		if strings.TrimSpace(line) != "" && !strings.HasPrefix(line, "#") {
			return continuesValue(line)
		}
	}
	return false
}

// continuesValue reports an indented line, an item of a list written at its
// key's own indent, or the bracket that closes a list.
func continuesValue(line string) bool {
	return strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t") ||
		line == "-" || strings.HasPrefix(line, "- ") || line[0] == ']' || line[0] == '}'
}
