// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/internal/pdf"
	"github.com/sebastienrousseau/draft/prompt"
	"github.com/sebastienrousseau/draft/validate"
)

// The quoting digest (D21, the "digest" skeleton). Three rounds of four
// papers on 2026-12-25 found that a 4B model's false statements are in the
// sentences it writes to link the claims, and that no rule tells those from
// true ones. Printing the claims alone was true, but four in five longer
// sentences were the source's own words without quotation marks. So a digest
// quotes: every finding is a verbatim sentence of the source, marked as one,
// with its page. The model writes headings, and says single sentences of the
// source again in other words, each held to that one sentence. It is never
// asked what a quotation means or how it fits the argument: asked for that,
// it got about five of twenty wrong the same day ("a majority" for 40.55%).

const (
	// minFindings and maxFindings are how many findings a digest quotes. The
	// standfirst restates the first and the key points the others.
	minFindings, maxFindings = 4, 6
	// maxDataPoints is how many more it restates in its table.
	maxDataPoints = 5
	// contextReach is how many claims back a quotation's context may be.
	contextReach = 2
	// answerTries is how often the model is asked for one heading.
	answerTries = 2
	// maxShared is how much of its words two claims may share before the
	// second says the first again.
	maxShared = 0.6
	// The length, in words, of a sentence worth quoting.
	minQuoteWords, maxQuoteWords = 8, 45
	// restatedTokens bounds a restatement, which is one sentence.
	restatedTokens = 90
	// The longest sentence restated, in words, and the longest with a list
	// after a colon.
	maxRestatedFrom, maxListWords = 30, 15
)

// restated is a claim said again in one line.
type restated struct {
	rec  claims.Record
	line string
}

// finding is one section of a digest: a quotation, what the source says just
// before it, and the line that sums it up at the top.
type finding struct {
	restated
	heading string
	context claims.Record // its zero value when there is none
	before  bool          // context is the very sentence before
}

// digests says whether this run writes a quoting digest.
func (r *Runner) digests() bool { return r.cfg.Skeleton.Digest }

// closesSentence reports that quote runs to the end of a sentence in body, and
// does not begin in the middle of one: "81 integrate with external" is
// verbatim, and half a statement.
//
// Nor does it describe what another paper proposed as the source's own.
func closesSentence(quote, body string) bool {
	if before, _ := textBefore(quote, body); !opensSentence(before) || saidOfOthers(quote, before) {
		return false
	}
	quote, body = claims.Normalise(quote), claims.Normalise(body)
	at := strings.Index(body, quote)
	if at < 0 {
		return false
	}
	if strings.HasSuffix(strings.TrimSpace(body[:at]), ":") || strings.HasSuffix(strings.TrimSpace(body[:at]), ",") {
		return false // a glossary entry without its term, or a clause without its condition
	}
	if strings.ContainsAny(quote[len(quote)-1:], ".!?") {
		return true
	}
	rest := body[at+len(quote):]
	return rest == "" || (strings.ContainsAny(rest[:1], ".!?") && (len(rest) == 1 || rest[1] == ' '))
}

// saysAgain reports two claims that share most of their words: a paper gives
// its main result in the abstract, the introduction and the conclusion. One
// with a figure the other lacks says something else: "97 of 119 servers" and
// "115 of 119 servers" are two results.
func saysAgain(a, b claims.Record) bool {
	theirs := claims.Numbers(b.Claim)
	for n := range claims.Numbers(a.Claim) {
		if !theirs[n] {
			return false
		}
	}
	in, shared := map[string]bool{}, 0
	for _, w := range strings.Fields(strings.ToLower(b.Claim)) {
		in[strings.Trim(w, ".,;:()")] = true
	}
	words := strings.Fields(strings.ToLower(a.Claim))
	for _, w := range words {
		if in[strings.Trim(w, ".,;:()")] {
			shared++
		}
	}
	return float64(shared) > maxShared*float64(min(len(words), len(in)))
}

// digestible is the claims a digest can quote, or an error when they are too
// few to make one. Any other run keeps records as they are.
func (r *Runner) digestible(records []claims.Record, sections []pdf.Section) ([]claims.Record, error) {
	if !r.digests() {
		return records, nil
	}
	src := newSettings(sections)
	r.settings = map[claims.Record]setting{}
	var kept []claims.Record
	hyphened := joinedHyphens(sections)
	for _, words := range r.joined {
		maps.Copy(hyphened, words)
	}
	for _, rec := range records {
		at := src.of(rec)
		if lostHyphen(at.before.SourceQuote, hyphened) {
			at.before = claims.Record{}
		}
		if quotable(rec) && at.serves(r.needsReview()) && standsWhole(rec.SourceQuote, src.bodies[rec.Section], hyphened) &&
			!slices.ContainsFunc(kept, func(k claims.Record) bool { return saysAgain(rec, k) }) {
			kept = append(kept, rec)
			r.settings[rec] = at
		}
	}
	r.log(fmt.Sprintf("%d of %d claim(s) rest on a sentence that can be quoted on its own", len(kept), len(records)))
	if len(kept) < minFindings {
		return nil, tooFewFindings(len(kept))
	}
	return kept, nil
}

// standsWhole reports a quote that is a whole sentence of body, as the page has
// it, and says when its change happens.
func standsWhole(quote, body string, hyphened map[string]bool) bool {
	return closesSentence(quote, body) && !sharesUnsetChange(quote, body) && !lostHyphen(quote, hyphened)
}

func tooFewFindings(n int) error {
	return fmt.Errorf("only %d finding(s) can be quoted on their own; a digest needs %d (--skeleton article writes an article instead)", n, minFindings)
}

// writeDigest is the digest of records, which digestible passed.
func (r *Runner) writeDigest(ctx context.Context, records []claims.Record) (string, error) {
	order, err := r.rankClaims(ctx, records)
	if err != nil {
		return "", err
	}
	lead, rest, err := r.leadOf(ctx, r.standAlone(order))
	if err != nil {
		return "", err
	}
	quoted, err := r.toQuote(lead, order)
	if err != nil {
		return "", err
	}
	found, err := r.placeFindings(ctx, quoted, lead, records)
	if err != nil {
		return "", err
	}
	data, _, err := r.restateFirst(ctx, withFigures(unprinted(rest, found)), maxDataPoints)
	if err != nil {
		return "", err
	}
	bySource(records, data)
	title, err := r.titleFor(ctx, slices.Concat(lead, quoted)[0])
	if err != nil {
		return "", err
	}
	return r.renderDigest(title, lead, found, data), nil
}

// leadOf is the standfirst and key points from order, a limitation among them
// where there is one, and the claims after them. A digest whose lines are
// quotations may have few that can be read alone: its list is as short as
// that.
func (r *Runner) leadOf(ctx context.Context, order []claims.Record) ([]restated, []claims.Record, error) {
	order, scope := r.resultsFirst(order)
	lead, rest, err := r.restateFirst(ctx, order, maxFindings)
	if err != nil {
		return nil, nil, err
	}
	rest = append(slices.Clone(rest), scope...)
	if len(lead) < minFindings && !r.needsReview() {
		return nil, nil, tooFewFindings(len(lead))
	}
	if len(lead) == 0 {
		return nil, rest, nil
	}
	return r.withLimitation(ctx, lead, rest)
}

// resultsFirst is order for a digest whose lines are quotations: its findings,
// then where they end. All three key points of one said what the paper set out
// to do and none what it found (PMC13718445, 2026-12-31). The rest comes back
// apart, for the table: a short list says more than one filled up with aims.
// Where no finding can be read alone, nothing is first, and the digest says
// so: one opened on "values were computed" (PMC13912649, 2026-12-31).
func (r *Runner) resultsFirst(order []claims.Record) (first, scope []claims.Record) {
	if !r.needsReview() {
		return order, nil
	}
	kinds := map[string][]claims.Record{}
	for _, rec := range order {
		kinds[labelOf(rec)] = append(kinds[labelOf(rec)], rec)
	}
	if len(kinds["Finding"]) == 0 {
		return nil, order
	}
	first = slices.Concat(kinds["Finding"], kinds["Limitation"])
	return first, slices.DeleteFunc(slices.Clone(order), func(rec claims.Record) bool { return slices.Contains(first, rec) })
}

// unprinted is the claims of rest whose sentence found does not print.
func unprinted(rest []claims.Record, found []finding) []claims.Record {
	return slices.DeleteFunc(slices.Clone(rest), func(rec claims.Record) bool {
		return slices.ContainsFunc(found, func(f finding) bool {
			return rec == f.rec || sentenceOf(rec) == sentenceOf(f.context)
		})
	})
}

// titleFor is the title of a digest: its source's, or a headline from its
// first finding when the source's is not known or too long. One finding names
// a whole paper badly: a study of server authentication was headed "Detection
// framework runs as Burp plugin" (2605.22333, 2026-12-26).
func (r *Runner) titleFor(ctx context.Context, first restated) (string, error) {
	if t := r.sourceTitle(first.rec); t != "" {
		return t, nil
	}
	return r.nameOf(ctx, prompt.CrossHead(first.line), first.line, "", func(h string) bool {
		return r.fitsTitle(h) && !strings.EqualFold(h, strings.TrimRight(first.line, ".")) // the standfirst is right below
	})
}

// restateFirst is the first n of order that can be restated and give no exact
// figure an earlier one gave, and the claims after them.
func (r *Runner) restateFirst(ctx context.Context, order []claims.Record, n int) (out []restated, rest []claims.Record, err error) {
	for i, rec := range order {
		if len(out) == n {
			return out, order[i:], nil
		}
		if slices.ContainsFunc(out, func(o restated) bool { return sameFigure(o.rec, rec) }) {
			continue
		}
		line, err := r.restate(ctx, quoteOf(rec))
		if err != nil {
			return nil, nil, err
		}
		if line != "" {
			out = append(out, restated{rec, line})
		}
	}
	return out, nil, nil
}

// withLimitation is lead with a limitation for its last finding, when it has
// none and one of rest can be restated: results without the limits their
// source states mislead. The finding it displaces goes back to rest.
func (r *Runner) withLimitation(ctx context.Context, lead []restated, rest []claims.Record) ([]restated, []claims.Record, error) {
	limits := func(rec claims.Record) bool { return rec.Type == "limitation" }
	if slices.ContainsFunc(lead, func(l restated) bool { return limits(l.rec) }) {
		return lead, rest, nil
	}
	others := slices.DeleteFunc(slices.Clone(rest), func(rec claims.Record) bool { return !limits(rec) })
	found, _, err := r.restateFirst(ctx, others, 1)
	if err != nil || len(found) == 0 {
		return lead, rest, err
	}
	rest = without(rest, found[0].rec)
	if r.needsReview() && len(lead) < maxFindings {
		return append(slices.Clone(lead), found[0]), rest, nil
	}
	last := len(lead) - 1
	return append(slices.Clone(lead[:last]), found[0]), append([]claims.Record{lead[last].rec}, rest...), nil
}

func without(order []claims.Record, gone claims.Record) []claims.Record {
	return slices.DeleteFunc(slices.Clone(order), func(rec claims.Record) bool { return rec == gone })
}

// placeFindings is quoted in the source's order, each under a heading and with
// what the source says just before it, unless lead says that already.
func (r *Runner) placeFindings(ctx context.Context, quoted, lead []restated, records []claims.Record) ([]finding, error) {
	placed := slices.Clone(quoted)
	bySource(records, placed)
	var taken []claims.Record
	for _, p := range slices.Concat(placed, lead) {
		taken = append(taken, p.rec)
	}
	found := make([]finding, len(placed))
	var used []string
	for i, p := range placed {
		before := r.settings[p.rec].before
		if !r.needsReview() {
			before = contextOf(p.rec, records, taken)
			taken = append(taken, before)
		} else if before.SourceQuote != "" {
			r.settingsUsed = append(r.settingsUsed, before)
		}
		quote := quoteOf(p.rec)
		h, err := r.headingOver(ctx, quote, p.line, func(h string) bool {
			return !punctuated.MatchString(h) && !namesWork.MatchString(h) && !validate.JoinsList(h, quote) && !slices.ContainsFunc(used, func(u string) bool { return strings.EqualFold(u, h) })
		})
		if err != nil {
			return nil, err
		}
		if h == "" {
			h = fmt.Sprintf("Finding %d", i+1)
		}
		used = append(used, h)
		found[i] = finding{restated: p, heading: h, context: before, before: r.needsReview()}
	}
	return found, nil
}

// namesWork is a heading that names a paper and no topic: "Du et al"
// (PMC13912649, 2026-12-30).
var namesWork = regexp.MustCompile(`(?i)\bet al\b`)

func capitalised(s string) string {
	first, n := utf8.DecodeRuneInString(s)
	return string(unicode.ToUpper(first)) + s[n:]
}

// headingOver is a cross-head for quote, or its topic when no cross-head
// keeps to it or to line, which says the same, or "".
func (r *Runner) headingOver(ctx context.Context, quote, line string, fits func(string) bool) (string, error) {
	h, err := r.nameOf(ctx, prompt.CrossHead(quote), quote, line, fits)
	if err != nil || h != "" {
		return h, err
	}
	res, err := r.generate(ctx, engine.Request{
		Kind: engine.KindWrite, Prompt: prompt.Topic(quote),
		Temperature: writeTemperature, NumPredict: subheadingTokens,
	})
	if err != nil {
		return "", fmt.Errorf("generation failed: %w", err)
	}
	for _, topic := range validate.TopicsIn(r.finalize(res.Text), quote) {
		if fits(topic) {
			return capitalised(topic), nil
		}
	}
	r.log(fmt.Sprintf("a topic is not a phrase of its quotation: %q", clipText(strings.TrimSpace(res.Text), 100)))
	return "", nil
}

// contextOf is the closest claim of the same source before rec that is not
// taken, or none. It is printed as the source wrote it: said again, three of
// four wrong lines in four digests were contexts, one of them built wholly
// from its sentence's own words in their order, so no check on words could
// tell (rfc9958, 2026-12-26).
func contextOf(rec claims.Record, records, taken []claims.Record) claims.Record {
	at := slices.Index(records, rec)
	for i := at - 1; i >= max(0, at-contextReach); i-- {
		if !slices.Contains(taken, records[i]) && sourceOf(records[i].Section) == sourceOf(rec.Section) {
			return records[i]
		}
	}
	return claims.Record{}
}

// bySource sorts lines into the order of records, which is the source's.
func bySource(records []claims.Record, lines []restated) {
	slices.SortStableFunc(lines, func(a, b restated) int { return slices.Index(records, a.rec) - slices.Index(records, b.rec) })
}

// figure is a number that counts or measures something, rather than one in a
// name: "191 tasks" and "40.55%", not "Mythos 5".
var figure = regexp.MustCompile(`\p{Nd}\s?%|(?:^|\(|(?:^|[\s(])\p{Ll}+,? )\p{Nd}[\p{Nd}.,]*\s+\p{Ll}`)

// withFigures is the claims of order whose quotation holds a figure.
func withFigures(order []claims.Record) []claims.Record {
	var out []claims.Record
	for _, rec := range order {
		if figure.MatchString(rec.SourceQuote) {
			out = append(out, rec)
		}
	}
	return out
}

var wholeNumber = regexp.MustCompile(`\d+`)

// numbered is the places in a list of n that answer names, counted from 0,
// in its order.
func numbered(answer string, n int) []int {
	var out []int
	for _, m := range wholeNumber.FindAllString(answer, -1) {
		if at, err := strconv.Atoi(m); err == nil && at >= 1 && at <= n {
			out = append(out, at-1)
		}
	}
	return out
}

// restate is quote in the model's words, or "" when no answer keeps to it.
// The claim is then left out: a source has more sentences than a digest has
// room for, and a line that drifts from its sentence is what this shape
// exists to avoid.
//
// It asks once: asked again, qwen3.5:4b gave the same answer nearly always.
//
// A model on this machine is not asked. In 18 digests read against their
// papers nearly every misleading line was one it had worded, and each rule
// against a kind of them met another kind in the next paper (F150,
// 2026-12-30). The line is then the sentence itself, in quotation marks.
func (r *Runner) restate(ctx context.Context, quote string) (string, error) {
	if !restatable(quote) {
		return "", nil
	}
	if r.needsReview() {
		return "\"" + quote + "\"", nil
	}
	res, err := r.generate(ctx, engine.Request{
		Kind: engine.KindWrite, Prompt: prompt.Restate(quote),
		Temperature: writeTemperature, NumPredict: restatedTokens,
	})
	if err != nil {
		return "", fmt.Errorf("generation failed: %w", err)
	}
	line := strings.TrimSpace(r.finalize(res.Text))
	if fault := validate.RestatementFault(line, quote); fault != "" {
		r.log(fmt.Sprintf("a restatement %s: %q", fault, clipText(line, 120)))
		return "", nil
	}
	if unsetChange(line) {
		r.log(fmt.Sprintf("a restatement does not say when its change happens: %q", clipText(line, 120)))
		return "", nil
	}
	if strings.ContainsAny(line, markup) || !r.onlyArticle(line) {
		return "", nil
	}
	return line, nil
}

// restatable reports a sentence short and plain enough to be said again
// whole. Of one that lists its parts, a small model keeps some and joins them
// up wrongly, all in the sentence's own words: 15 block ciphers, 10 of them
// eliminated, became "the winning scheme is Rijndael after including 15
// block ciphers".
func restatable(quote string) bool {
	n := len(strings.Fields(quote))
	return n <= maxRestatedFrom && !strings.Contains(quote, ";") && (n <= maxListWords || !strings.Contains(quote, ":"))
}

// asAuthor is a heading in the source's own voice: "We did not complete".
var asAuthor = regexp.MustCompile(`(?i)\b(?:we|our|us)\b`)

// punctuated is a mark a cross-head does without.
var punctuated = regexp.MustCompile(`[^\p{L}\p{N} %'’/.-]|\. `)

// fitsTitle reports a headline within the skeleton's limit.
func (r *Runner) fitsTitle(h string) bool {
	limit := r.cfg.Skeleton.MaxTitleChars
	return limit == 0 || len([]rune(h)) <= limit
}

// nameOf is the title or heading for passage that ask gets from the model, or
// "" when no answer fits and keeps to it, or to orIn, which says the same.
func (r *Runner) nameOf(ctx context.Context, ask, passage, orIn string, fits func(string) bool) (string, error) {
	for range answerTries {
		res, err := r.generate(ctx, engine.Request{
			Kind: engine.KindWrite, Prompt: ask,
			Temperature: writeTemperature, NumPredict: subheadingTokens,
		})
		if err != nil {
			return "", fmt.Errorf("generation failed: %w", err)
		}
		h, ok := r.subheading(r.finalize(res.Text), passage+" "+orIn)
		if ok && (validate.KeepsToPassage(h, passage) || validate.KeepsToPassage(h, orIn)) && !asAuthor.MatchString(h) && !unsetChange(h) && fits(h) {
			return capitalised(h), nil
		}
		r.log(fmt.Sprintf("a heading does not keep to its quotation: %q", clipText(strings.TrimSpace(res.Text), 100)))
	}
	return "", nil
}
