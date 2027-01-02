// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package check

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/refs"
	"github.com/sebastienrousseau/draft/refs/resolve"
	"github.com/sebastienrousseau/draft/refs/support"
)

// citation is a sentence and the references its markers name.
type citation struct {
	sentence
	refs []refs.Reference
}

// marked is a sentence and the citation markers in it.
type marked struct {
	sentence
	marks []refs.Marker
}

// withMarks is each sentence of body with its markers, read once for all that
// look at them.
func withMarks(body []sentence) []marked {
	out := make([]marked, len(body))
	for i, s := range body {
		out[i] = marked{s, refs.Markers(s.text)}
	}
	return out
}

// citations is every sentence that cites an entry of list.
func citations(body []marked, list []refs.Reference) []citation {
	var out []citation
	for _, s := range body {
		var cited []refs.Reference
		seen := map[string]bool{}
		for _, m := range s.marks {
			for _, r := range m.Entries(list) {
				if !seen[r.ID] {
					seen[r.ID] = true
					cited = append(cited, r)
				}
			}
		}
		if len(cited) > 0 {
			out = append(out, citation{s.sentence, cited})
		}
	}
	return out
}

// danglingCitations is each citation marker part that names no entry. With
// no reference list at all there is nothing to name, so nothing is reported.
func danglingCitations(body []marked, list []refs.Reference) []Finding {
	if len(list) == 0 {
		return nil
	}
	times := map[string]int{}
	for _, s := range body {
		times[runningHeaderKey(s.text)]++
	}
	var out []Finding
	for _, s := range body {
		if times[runningHeaderKey(s.text)] < minRunning {
			out = append(out, danglingIn(s, list)...)
		}
	}
	return out
}

// pageNumInHeader strips page numbers on short running-header lines so
// "Liu et al. (2026) 2" and "Liu et al. (2026) 3" count as the same header
// instead of dangling citations (F198).
var pageNumInHeader = regexp.MustCompile(`\b(?:page\s+)?\d{1,3}(?:\s+of\s+\d{1,3})?\s*$`)

func runningHeaderKey(text string) string {
	return strings.TrimSpace(pageNumInHeader.ReplaceAllString(strings.TrimSpace(text), ""))
}

// danglingIn is the dangling citations of one sentence.
func danglingIn(s marked, list []refs.Reference) []Finding {
	var out []Finding
	for _, m := range s.marks {
		if numbersAnItem(s.text, m.Text) {
			continue
		}
		for _, part := range m.Unresolved(list) {
			if part == "0" || strings.ContainsAny(part, "{}") {
				continue // "[0, 1]" is an interval; "\cite{{key}}" a template
			}
			out = append(out, Finding{Code: CiteDangling, Severity: Error, Line: s.line, Sentence: clip(s.text, 400),
				Reason: fmt.Sprintf("the citation %q names no single entry of the reference list", part), Evidence: m.Text})
		}
	}
	return out
}

// minRunning is how often a line stands in the text before it is a running
// header or footer: "Liu et al. (2026), PeerJ" on each page names the paper
// itself.
const minRunning = 4

// itemStart is what follows the number of a numbered item.
var itemStart = regexp.MustCompile(`^\s+\p{Lu}`)

// numbersAnItem reports a marker that numbers an item of the text instead of
// citing: "[3] Avoid detours". A citation that opens a sentence is followed by
// what it says: "[3] shows that".
func numbersAnItem(sentence, marker string) bool {
	rest, opens := strings.CutPrefix(sentence, marker)
	return opens && itemStart.MatchString(rest)
}

// superscripts is the labels of list that the body cites as superscripts, or
// nil when the paper does not cite that way: most of a numbered list has to be
// cited so, or "covid19," in a paper with bracketed citations would count.
func superscripts(body []marked, list []refs.Reference) map[string]bool {
	raised := map[string]bool{}
	for _, s := range body {
		for _, label := range refs.Superscripts(s.text) {
			raised[label] = true
		}
	}
	n := 0
	for _, r := range list {
		if r.Label != "" && raised[r.Label] {
			n++
		}
	}
	if 2*n <= len(list) {
		return nil
	}
	return raised
}

// citedIn is the IDs of the entries that a marker in body can mean, or a raised
// number names.
func citedIn(body []marked, list []refs.Reference, raised map[string]bool) map[string]bool {
	seen := map[string]bool{}
	for _, s := range body {
		for _, m := range s.marks {
			for _, id := range m.Mentioned(list) {
				seen[id] = true
			}
		}
	}
	for _, r := range list {
		if raised[r.Label] {
			seen[r.ID] = true
		}
	}
	return seen
}

// uncited is each entry of the manuscript's own list that is not among those
// seen. A bibliography given with --bib is not the manuscript's, so it is not
// held to this.
func uncited(list []refs.Reference, seen map[string]bool, source string) []Finding {
	var out []Finding
	for _, r := range list {
		if r.Source == source && !seen[r.ID] && looksLikeEntry(r) {
			out = append(out, Finding{Code: RefUncited, Severity: Warn, Reference: clip(r.Raw, 300), Reason: "no citation in the text names this entry"})
		}
	}
	return out
}

// looksLikeEntry reports a reference with a year or an identifier. One with
// neither is most often a running head the reader took for an entry, so it
// is not held to the reference rules.
func looksLikeEntry(r refs.Reference) bool {
	return r.Year > 0 || r.DOI != "" || r.ArXiv != "" || resolve.PubMedID(r) != ""
}

// supportFindings asks, for each citation, whether the cited work says what
// the citing sentence does, and returns what it found and how many it
// supported. Each pair of sentence and reference is asked once.
func supportFindings(ctx context.Context, cites []citation, checked []checkedRef, opts Options) ([]Finding, int) {
	byID := map[string]checkedRef{}
	for _, c := range checked {
		byID[c.ref.ID] = c
	}
	texts := map[string]cited{}
	var out []Finding
	supported := 0
	for _, c := range cites {
		claim := refs.StripMarkers(c.text)
		for _, r := range c.refs {
			t, ok := texts[r.ID]
			if !ok {
				t = readCited(ctx, byID[r.ID], opts.Texts)
				texts[r.ID] = t
			}
			fs, ok := supportOne(ctx, c, claim, r, t, opts.Supporter)
			out = append(out, fs...)
			if ok {
				supported++
			}
		}
	}
	return out, supported
}

// cited is what could be read of a cited work.
type cited struct{ text, tier string }

func readCited(ctx context.Context, c checkedRef, texts Texts) cited {
	text, tier := texts.Text(ctx, c.ref, c.res.Work)
	return cited{text, tier}
}

// supportOne checks one citation of one reference.
func supportOne(ctx context.Context, c citation, claim string, r refs.Reference, t cited, s Supporter) ([]Finding, bool) {
	if t.tier == support.Metadata || t.text == "" {
		return nil, false
	}
	passages := support.Passages(t.text, claim, passageChars)
	answer, err := s.Support(ctx, claim, passages)
	if err != nil {
		return nil, false
	}
	res := support.Decide(t.tier, answer, claim, passages)
	base := Finding{Line: c.line, Sentence: clip(c.text, 400), Reference: clip(r.Raw, 300)}
	var out []Finding
	switch res.Verdict {
	case support.Unsupported:
		// A warning, not an error: the verdict is a model's reading of a
		// sentence that often mixes what the work says with the author's
		// view of it, and on a published paper it disowned most citations
		// that were right. It is a list to check by hand.
		out = append(out, with(base, CiteUnsupported, Warn, "no passage of the cited work's full text was found to state this; check it by hand", proposal(res)))
	case support.Unconfirmed:
		out = append(out, with(base, CiteWeak, Warn, "the cited work's abstract does not state this; its full text was not read", ""))
	case support.Supported:
		out = append(out, hedgeUpgrade(base, claim, res.Quote)...)
	}
	if t.tier == support.FullText {
		out = append(out, unsourced(base, claim, t.text)...)
	}
	return out, res.Verdict == support.Supported
}

// passageChars is how much of a cited work the model is shown.
const passageChars = 12000

// proposal says what the model answered, for a citation it did not support.
func proposal(res support.Result) string {
	if res.Said == support.Supported && res.Proposed != "" {
		return "the model quoted words the work does not contain: " + clip(res.Proposed, 300)
	}
	return "the model found no passage that states it"
}

func with(f Finding, code, severity, reason, evidence string) Finding {
	f.Code, f.Severity, f.Reason, f.Evidence = code, severity, reason, evidence
	return f
}

// hedges are the words that make a statement tentative.
var hedges = regexp.MustCompile(`(?i)\b(?:may|might|could|suggests?|suggested|appears?|likely|possibly|potentially|preliminary|indicates?)\b`)

// hedgeUpgrade reports a sentence that states as settled what the cited
// work's own words only hedge.
func hedgeUpgrade(base Finding, claim, quote string) []Finding {
	if !hedges.MatchString(quote) || hedges.MatchString(claim) {
		return nil
	}
	return []Finding{with(base, HedgeUpgrade, Warn, "the cited work hedges this, and the sentence does not", quote)}
}

// quoted is a quotation of three words or more.
var quoted = regexp.MustCompile(`[“"]([^”"]+\s[^”"]+\s[^”"]+?)[”"]`)

// unsourced reports what a sentence quotes, and the numbers it states, that
// the cited work's full text does not contain.
func unsourced(base Finding, claim, text string) []Finding {
	norm := claims.Normalise(text)
	var out []Finding
	for _, m := range quoted.FindAllStringSubmatch(claim, -1) {
		if !strings.Contains(norm, claims.Normalise(m[1])) {
			out = append(out, with(base, QuoteUnsourced, Error, "the quotation is not in the cited work", m[1]))
		}
	}
	textNums := claims.Numbers(text)
	for n := range claims.Numbers(claim) {
		if !textNums[n] && !yearLike(n) {
			out = append(out, with(base, NumUnsourced, Warn, fmt.Sprintf("the number %s is not in the cited work", n), n))
		}
	}
	return out
}

// yearLike is a number that reads as a year, which a sentence states about
// the work rather than from it.
func yearLike(n string) bool {
	return len(n) == 4 && (strings.HasPrefix(n, "19") || strings.HasPrefix(n, "20"))
}

// numberFindings reports, with a data file, every number a sentence states
// that the data does not contain.
func numberFindings(body []sentence, data string) []Finding {
	if data == "" {
		return nil
	}
	have := claims.Numbers(data)
	var out []Finding
	for _, s := range body {
		for n := range claims.Numbers(refs.StripMarkers(s.text)) {
			if !have[n] && !yearLike(n) {
				out = append(out, Finding{Code: NumUnsourced, Severity: Error, Line: s.line, Sentence: clip(s.text, 400),
					Reason: fmt.Sprintf("the number %s is not in the data file", n), Evidence: n})
			}
		}
	}
	return out
}
