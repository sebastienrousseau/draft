// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/frontmatter"
	"github.com/sebastienrousseau/draft/internal/picks"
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
	statusCited       = "Reported from other work: the source cites it here"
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

// numberedKind is a kind with a number in its name, which is no figure: "the
// 1-step capture region" made a remark a finding (2611.10169, 2026-12-31).
var numberedKind = regexp.MustCompile(`\b\d+[-–]\p{L}+`)

// inGeneral is a remark on what happens in general: "scenarios where the primary
// node fails without warning can be similarly tricky" is no finding (RFC 9958,
// 2026-12-31).
var inGeneral = regexp.MustCompile(`(?i)\bcan (?:also )?be\b`)

// statusOf is the evidence status of a claim. A result that is not told as
// something observed is called a description, the lesser of the two.
func statusOf(rec claims.Record) string {
	q := rec.SourceQuote
	if fromOthers(q) {
		return statusCited
	}
	if mandates.MatchString(q) {
		return statusRule
	}
	if opinion.MatchString(q) {
		return statusOpinion
	}
	if rec.Strength != "demonstrated" || tentative.MatchString(q) {
		return statusHypothesis
	}
	if (rec.Type == "result" || rec.Type == "limitation") && wasObserved(q) {
		return statusFinding
	}
	return statusDescription
}

// wasObserved reports a sentence on something seen, and not on how the work
// was done or on what happens in general.
func wasObserved(q string) bool {
	return !picks.TellsMethod(q) && observed.MatchString(numberedKind.ReplaceAllString(q, "")) && !inGeneral.MatchString(q)
}

// creditsOthers is a sentence that ends on whose finding it is: a paper's
// background was a "Finding" among the key points (PMC13912649, 2026-12-30).
var creditsOthers = regexp.MustCompile(`(?:\(\p{Lu}[^()]*(?:19|20)\d\d\w?\)|\[\d+(?:[,–-] ?\d+)*\])[.!?]?$`)

var (
	// limits is a word a limitation is told with. "Our experience suggests
	// several directions" was labelled one (2608.08809, 2026-12-31).
	limits = regexp.MustCompile(`(?i)\b(?:limit\w*|not?|none|only|cannot|unable|lacks?|lacking|without|beyond|constrain\w*|restrict\w*|assumes?|assumed|assuming|assumptions?|preliminary|future|however|although|may|might)\b`)
	// describesWork says what was done and not what came of it: "We report
	// document encoding and query encoding" is no finding, nor is "The workload
	// we test on uses 2 positional dimensions" (2505.20535, 2026-12-31). "Pairs
	// with a centroid distance ≤150 μm were retained" headed a digest
	// (PMC13534601, 2026-12-31), and "We excluded 387 redundant nodes" was a key
	// point (2605.22333, 2026-12-31).
	shows         = regexp.MustCompile(`(?i)\b(?:demonstrate[sd]?|shows?|showed|proves?|improves?|reduces?|increases?|decreases?|yields?|results? in|remains?)\b`)
	describesWork = regexp.MustCompile(`(?i)^we (?:excluded|report|measure|evaluate|compute|compare|define|set|use|train|describe|consider|test|plot)\b|^the [^,]*\bwe (?:use|test|train)\b|\b(?:was|were) (?:retained|excluded|included|removed|discarded|filtered|selected|chosen|set|used|trained|split)\b`)
)

// tellsResult reports a sentence that says what came of the work: "the agent's
// final deliverable is a script" was called a finding (2607.18538, 2026-12-31).
func tellsResult(q string) bool {
	return !describesWork.MatchString(q) && !picks.TellsMethod(q) && (observed.MatchString(q) || shows.MatchString(q))
}

// namesOthers is a sentence that says who found it: "Yu et al. (2024) show that
// MPXV terminal regions are hotspots" was called a description of the paper
// that cites them (PMC13718445, 2026-12-31).
var namesOthers = regexp.MustCompile(`\p{Lu}[\p{L}’'-]+(?: et al\.?,?| (?:and|&) \p{Lu}[\p{L}’'-]+)? ?(?:\((?:19|20)\d\d\w?\)|\[\d+\]) (?:\p{Ll}+ly |also |first |have |has )?(?:shows?|showed|finds?|found|proves?|(?:report|suggest|present|develop)(?:s|ed)?|identif(?:y|ies|ied)|(?:observe|demonstrate|propose|argue|introduce|conclude|describe|estimate|measure|achieve|note)[sd]?)\b|^According to [^,]*(?:\((?:19|20)\d\d\w?\)|\[\d+\]),`)

// fromOthers reports a sentence that says whose work it is from: "Analysis of
// 404 genomes identified ... (Agarwal et al., 2024)" stood in a digest of a
// paper that used 157 (PMC13718445, 2026-12-31).
func fromOthers(q string) bool {
	return (creditsOthers.MatchString(q) || namesOthers.MatchString(q)) && !ownWork.MatchString(q)
}

// claimsNew is a paper saying that nobody did its work before, which was
// called its limitation for the "no" (2611.10936, 2026-12-31).
var claimsNew = regexp.MustCompile(`(?i)\bas far as we know\b|\bto (?:the best of )?our knowledge\b|\bno (?:prior|previous|earlier|existing) (?:\p{L}+ )?(?:work|stud(?:y|ies)|research|papers?)\b`)

// labelOf says what a key point is: a finding, a limitation, or neither.
func labelOf(rec claims.Record) string {
	q := quoteOf(rec)
	if tellsLimit(rec) && limits.MatchString(q) && !claimsNew.MatchString(q) {
		return "Limitation"
	}
	if (rec.Type != "result" && rec.Type != "metric") || !tellsResult(q) {
		return "Scope"
	}
	if fromOthers(q) {
		return "Background"
	}
	return "Finding"
}

// keyPoint is a claim's line among the key points: what it is, the line, and
// its status where a reader would otherwise take it for a finding.
func keyPoint(l restated) string {
	line := "**" + labelOf(l.rec) + ":** " + l.line
	if statusOf(l.rec) == statusHypothesis {
		return line + " (hypothesis)"
	}
	if estimate.MatchString(l.rec.SourceQuote) {
		return line + " (estimate)"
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

// placeOf is where a line that is a quotation stands, or "" for one said
// again: its sentence is quoted below with its page.
func (r *Runner) placeOf(l restated) string {
	if !r.needsReview() {
		return ""
	}
	return " — " + r.credit(l.rec)
}

// sourceNames are the sources of a digest, in the order its sections quote
// them, then those only its lead does.
func sourceNames(lead []restated, found []finding) []string {
	var out []string
	add := func(rec claims.Record) {
		if name := sourceOf(rec.Section); !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	for _, f := range found {
		add(f.rec)
	}
	for _, l := range lead {
		add(l.rec)
	}
	return out
}

// noStandfirst stands where a digest has no sentence that can be read alone.
const noStandfirst = "**Sentences quoted from the source, each with the one before it where it needs that.**"

// renderDigest is the digest's Markdown. title may be "", for one the model
// could not name.
func (r *Runner) renderDigest(title string, lead []restated, found []finding, data []restated) string {
	if title == "" {
		title = "What the Source Reports"
	}
	standfirst := noStandfirst
	if len(lead) > 0 {
		standfirst = "**" + lead[0].line + "**" + r.placeOf(lead[0])
	}
	var parts []string
	if len(lead) > 1 {
		points := "> **Key Points**\n>"
		for _, l := range lead[1:] {
			points += "\n> * " + keyPoint(l) + r.placeOf(l)
		}
		parts = append(parts, points)
	}
	for _, f := range found {
		parts = append(parts, "## "+f.heading+"\n\n> \""+quoteOf(f.rec)+"\"\n>\n> — "+r.credit(f.rec)+"\n\n"+
			"* **Context:** "+contextLine(f)+"\n* **Evidence status:** "+statusOf(f.rec))
	}
	if len(data) > 0 {
		parts = append(parts, r.dataTable(data))
	}
	names := sourceNames(lead, found)
	parts = append(parts, r.provenanceNote(names))
	body := strings.Join(parts, "\n\n---\n\n")
	return r.masthead(title, standfirst, body, names) + "\n\n---\n\n" + body
}

// contextLine quotes what the source says just before a finding, or says that
// it quotes nothing. It does not name the kind of statement: that is the
// extractor's guess, and advice to organizations was "one of its methods"
// (RFC 9958, 2026-12-31). It says
// how far back in words: a page number here would read as a figure no claim
// states.
func contextLine(f finding) string {
	if f.context.SourceQuote == "" {
		return "No earlier sentence is quoted with this one."
	}
	if f.before {
		return "Just before this, the source says: \"" + quoteOf(f.context) + "\""
	}
	where := "Shortly before this"
	if p := f.rec.Page; p > 0 {
		back := p - f.context.Page
		if back == 0 {
			where = "Earlier on the same page"
		}
		if back == 1 {
			where = "On the page before"
		}
	}
	return where + ", the source says: \"" + quoteOf(f.context) + "\""
}

// dataTable is the figures a digest has no section for: said again, or quoted
// where a model on this machine would have to say them.
func (r *Runner) dataTable(data []restated) string {
	said := "Paraphrases"
	if r.needsReview() {
		said = "Quotations"
	}
	var b strings.Builder
	b.WriteString("### Selected " + said + " & Data Points\n\n| Claim / Figure | Attributed Source | Location | Status |\n| :--- | :--- | :--- | :--- |")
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
func (r *Runner) masthead(title, standfirst, body string, names []string) string {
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
	return "**" + strings.ToUpper(topic) + "** · " + rules.ContentType + "Secondary Digest*\n\n# " + title + "\n\n" + standfirst + "\n\n" +
		by + "  \n*Source:* " + r.sourceLine(names) + "  \n*Disclosure:* " + disclosure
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

// titlePart opens a part a title can do without: "for edge computing".
var titlePart = regexp.MustCompile(` (?:for|in|on|with|from|via|using|by|to) `)

// statesIt is the verb of a title that is a statement: "Potential Is Associated
// with Carbon" cannot lose its end.
var statesIt = regexp.MustCompile(`(?i)\b(?:is|are|was|were|has|have|can|may|do|does|did|(?:reveal|show|enable|allow|reduce|increase|improve|delay|drive|promote|regulate|modulate|mediate|predict|affect|influence|inhibit|suppress|induce|cause|alter|shape|reproduce|identif(?:y|ie)|uncover|link|highlight|suggest|indicate|demonstrate|support|require|depend|inform|protect|prevent|impair|enhance|adjust|expand|mark)s?)\b`)

// shorterTitles is title, then what is left of it as its subtitle and its last
// parts are taken off, while it still has two words after an article.
func shorterTitles(title string) []string {
	if first, rest, _ := strings.Cut(title, " "); slices.Contains([]string{"A", "An", "The"}, first) {
		title = strings.ToLower(first) + " " + rest
	}
	out := []string{title}
	head, _, _ := strings.Cut(title, ": ")
	out = append(out, head)
	for {
		at := titlePart.FindAllStringIndex(head, -1)
		if len(at) == 0 {
			return out
		}
		head = head[:at[len(at)-1][0]]
		if len(strings.Fields(head)) < 2 || statesIt.MatchString(head) {
			return out
		}
		out = append(out, head)
	}
}

// sourceTitle is the title of a digest of the one source it was made from, or
// "" when that is not known, does not fit or is one of several.
func (r *Runner) sourceTitle(rec claims.Record) string {
	s := r.sources[sourceOf(rec.Section)]
	if !s.known() || len(r.sources) > 1 {
		return ""
	}
	for _, t := range shorterTitles(unmarked(s.Title)) {
		if t = "A digest of " + t; r.fitsTitle(t) {
			return t
		}
	}
	// A question or a long title has no shorter form. The model's own was "Transformer
	// with single head attention" for one of four heads (2611.10936, 2026-12-31).
	by := "A digest of " + s.by()
	for _, t := range []string{by + " (" + s.Year + ")", by} {
		if (s.Year != "" || t == by) && r.fitsTitle(t) {
			return t
		}
	}
	return ""
}
