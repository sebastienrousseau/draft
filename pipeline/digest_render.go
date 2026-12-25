// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/frontmatter"
	"github.com/sebastienrousseau/draft/rules"
	"github.com/sebastienrousseau/draft/validate"
)

// The evidence statuses: what kind of statement the source makes. They say
// nothing of whether anyone else has found the same.
const (
	statusFinding     = "Empirical finding"
	statusRule        = "Official rule"
	statusHypothesis  = "Value hypothesis"
	statusOpinion     = "Opinion"
	statusDescription = "Description"
)

// The statuses are read off the quotation, because the extractor calls nearly
// every claim demonstrated: 578 of the 588 of four papers, "an attacker may be
// able to" among them.
var (
	tentative = regexp.MustCompile(`(?i)\b(?:may|might|likely|possibly|perhaps|potentially|probably|presumably|seems?|appears?|suggests?|hypothesi[sz]ed?|conjectured?|expect(?:ed)?|future work)\b`)
	// mandates are RFC 2119's words, which are rules only in capitals.
	mandates = regexp.MustCompile(`\b(?:MUST|SHALL|REQUIRED|SHOULD|RECOMMENDED)\b`)
	opinion  = regexp.MustCompile(`(?i)\b(?:we|authors) (?:believe|argue|think|recommend|advocate|consider|view|feel)\b|\bin our (?:view|opinion)\b`)
	// observed is a result told as one: with a figure, or as something seen.
	observed = regexp.MustCompile(`(?i)\p{Nd}|\b(?:we (?:find|found|observed?|measured?|show|were)|observed|measured|found|achieves?|exhibit(?:s|ed)?|breaks?|outperforms?|solve[sd]?|fail(?:s|ed)?)\b`)
	estimate = regexp.MustCompile(`(?i)\b(?:about|around|roughly|approximately|nearly|estimated?|on average)\b`)
)

// statusOf is the evidence status of a claim. A result that is not told as
// something observed is called a description, the lesser of the two.
func statusOf(rec claims.Record) string {
	q := rec.SourceQuote
	switch {
	case mandates.MatchString(q):
		return statusRule
	case opinion.MatchString(q):
		return statusOpinion
	case rec.Strength != "demonstrated" || tentative.MatchString(q):
		return statusHypothesis
	case (rec.Type == "result" || rec.Type == "limitation") && observed.MatchString(q):
		return statusFinding
	}
	return statusDescription
}

// keyPoint is a claim's line among the key points: what it is, the line, and
// its status where a reader would otherwise take it for a finding.
func keyPoint(l restated) string {
	label := "Scope"
	switch l.rec.Type {
	case "result", "metric":
		label = "Finding"
	case "limitation":
		label = "Limitation"
	}
	line := "**" + label + ":** " + l.line
	switch {
	case statusOf(l.rec) == statusHypothesis:
		line += " (hypothesis)"
	case estimate.MatchString(l.rec.SourceQuote):
		line += " (estimate)"
	}
	return line
}

// checkedAs is the status of a line in the data table, where "Verified" says
// that its sentence is in the source, as the note under the table explains.
func checkedAs(rec claims.Record) string {
	if statusOf(rec) == statusHypothesis {
		return "Hypothesis"
	}
	return "Verified"
}

// unmarked is s without the characters Markdown would act on: a source's
// title is the source's text.
func unmarked(s string) string {
	return strings.Map(func(c rune) rune {
		if strings.ContainsRune(markup, c) {
			return -1
		}
		return c
	}, s)
}

// sourceAs is how a digest names one source.
type sourceAs struct{ title, authors, year, url string }

// sourceNamed is what is known of the source called name: its title and
// authors, or the file's name when its first page does not give them.
func (r *Runner) sourceNamed(name string) sourceAs {
	s := r.sources[name]
	out := sourceAs{title: unmarked(name), url: s.link()}
	if s.known() {
		out.title, out.authors, out.year = unmarked(s.Title), unmarked(s.by()), s.Year
	}
	for _, d := range r.sourceDigests {
		if d.URL != "" && strings.HasSuffix(d.Path, name) {
			out.url = d.URL
		}
	}
	out.url = strings.Trim(out.url, markup)
	return out
}

func located(rec claims.Record) string {
	if rec.Page == 0 {
		return ""
	}
	return fmt.Sprintf("p. %d", rec.Page)
}

// credit is the line under a quotation.
func (r *Runner) credit(rec claims.Record) string {
	s := r.sourceNamed(sourceOf(rec.Section))
	line := "**" + s.title + "**"
	if s.authors != "" {
		line = "**" + s.authors + "**, *" + s.title + "*"
	}
	if at := located(rec); at != "" {
		line += " · " + at
	}
	return line
}

// sourceNames are the sources of a digest, in the order it quotes them.
func sourceNames(found []finding) []string {
	var out []string
	seen := map[string]bool{}
	for _, f := range found {
		if name := sourceOf(f.rec.Section); !seen[name] {
			seen[name] = true
			out = append(out, name)
		}
	}
	return out
}

// renderDigest is the digest's Markdown. title may be "", for one the model
// could not name.
func (r *Runner) renderDigest(title string, lead []restated, found []finding, data []restated) string {
	if title == "" {
		title = r.plainTitle(found[0].rec)
	}
	points := make([]string, len(lead)-1)
	for i, l := range lead[1:] {
		points[i] = "\n> * " + keyPoint(l)
	}
	parts := []string{"> **Key Points**\n>" + strings.Join(points, "")}
	for _, f := range found {
		parts = append(parts, "## "+f.heading+"\n\n> \""+quoteOf(f.rec)+"\"\n>\n> — "+r.credit(f.rec)+"\n\n"+
			"* **Context:** "+contextLine(f)+"\n* **Evidence status:** "+statusOf(f.rec))
	}
	if len(data) > 0 {
		parts = append(parts, r.dataTable(data))
	}
	parts = append(parts, r.provenanceNote(sourceNames(found)))
	body := strings.Join(parts, "\n\n---\n\n")
	return r.masthead(title, lead[0].line, body, found) + "\n\n---\n\n" + body
}

// contextLine is what the source says just before a finding, or what kind of
// statement the finding is when no sentence before it could be used. It says
// how far back in words: a page number here would read as a figure no claim
// states.
func contextLine(f finding) string {
	if f.context.line == "" {
		return "The source gives this as one of its " + f.rec.Type + "s."
	}
	where := "Shortly before this"
	if p := f.rec.Page; p > 0 {
		switch f.context.rec.Page {
		case p:
			where = "Earlier on the same page"
		case p - 1:
			where = "On the page before"
		}
	}
	return where + ", the source says: " + f.context.line
}

// dataTable is the restated figures a digest has no section for.
func (r *Runner) dataTable(data []restated) string {
	var b strings.Builder
	b.WriteString("### Selected Paraphrases & Data Points\n\n| Claim / Figure | Attributed Source | Location | Status |\n| :--- | :--- | :--- | :--- |")
	for _, d := range data {
		s := r.sourceNamed(sourceOf(d.rec.Section))
		by, at := s.authors, located(d.rec)
		if by == "" {
			by = s.title
		}
		if at == "" {
			at = "no page given"
		}
		fmt.Fprintf(&b, "\n| %s | %s | %s | %s |", d.line, by, at, checkedAs(d.rec))
	}
	return b.String()
}

// digestDate is how a digest writes a date.
const digestDate = "02 Jan 2006"

// provenanceNote closes a digest. It says what was checked and what was not:
// "verified" without that would promise more than draft can.
func (r *Runner) provenanceNote(names []string) string {
	var b strings.Builder
	b.WriteString("### Provenance & Corrections\n")
	for _, name := range names {
		s := r.sourceNamed(name)
		b.WriteString("\n* **Primary source:** ")
		if s.authors != "" {
			b.WriteString(s.authors)
			if s.year != "" {
				b.WriteString(" (" + s.year + ")")
			}
			b.WriteString(", ")
		}
		b.WriteString("*" + s.title + "*")
		if s.url != "" {
			b.WriteString(", <" + s.url + ">")
		}
	}
	fmt.Fprintf(&b, "\n* **Verification note:** Quotes checked verbatim against source text accessed %s. \"Verified\" means the sentence behind a line is in the source, not that its result has been reproduced.", r.started.Format(digestDate))
	b.WriteString("\n* **Corrections:** None recorded.")
	return b.String()
}

// readingSpeed is the words a minute behind "min read".
const readingSpeed = 200

// masthead is everything above the key points: topic, headline, standfirst,
// byline, source and disclosure.
func (r *Runner) masthead(title, standfirst, body string, found []finding) string {
	topic := frontmatter.ExtractMetadata("# " + title + "\n\n" + body).Category
	day := r.articleDate().Format(digestDate)
	by := fmt.Sprintf("Published %s · Updated %s · %d min read", day, day, (validate.WordCount(body)+readingSpeed-1)/readingSpeed)
	// The author is the publisher the site configuration names; with none,
	// draft publishes as nobody.
	if name := unmarked(r.cfg.Site.Name); name != "" {
		by = "By " + name + " · " + by
	}
	disclosure := unmarked(r.cfg.Site.Disclosure)
	if disclosure == "" {
		// Whether a publisher is independent is not draft's to state.
		disclosure = "Not stated by the publisher"
	}
	return "**" + strings.ToUpper(topic) + "** · " + rules.ContentType + "Secondary Digest*\n\n# " + title + "\n\n**" + standfirst + "**\n\n" +
		by + "  \n*Source:* " + r.sourceLine(sourceNames(found)) + "  \n*Disclosure:* " + disclosure
}

func (r *Runner) sourceLine(names []string) string {
	out := make([]string, len(names))
	for i, name := range names {
		s := r.sourceNamed(name)
		out[i] = s.title
		if s.authors != "" {
			out[i] += ", " + s.authors
		}
		if s.url != "" {
			out[i] += " (<" + s.url + ">)"
		}
	}
	return strings.Join(out, "; ")
}

// plainTitle is the title of a digest the model gave none: its source's.
func (r *Runner) plainTitle(rec claims.Record) string {
	limit := r.cfg.Skeleton.MaxTitleChars
	if s := r.sources[sourceOf(rec.Section)]; s.known() {
		whole := "A digest of " + unmarked(s.Title)
		head, _, _ := strings.Cut(whole, ": ")
		for _, t := range []string{whole, head} {
			if limit == 0 || len([]rune(t)) <= limit {
				return t
			}
		}
	}
	return "What the Source Reports"
}
