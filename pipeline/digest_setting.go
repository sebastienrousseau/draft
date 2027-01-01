// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/internal/pdf"
	"github.com/sebastienrousseau/draft/internal/picks"
)

// setting is what a quotation takes from its place in the source. Of nine
// digests that quoted the source and said nothing themselves, six held a
// sentence that is true where it stands and misleads alone (F150,
// 2026-12-31): each of them leaned on the sentence before.
type setting struct {
	// before is that sentence, or the zero value when there is none that
	// can be printed. It is the source's, checked as any claim is.
	before claims.Record
	// alone says the quotation needs no sentence before it.
	alone bool
	// others says the quotation is about another paper's work.
	others bool
	// cited says the quotation credits another study, or follows a sentence
	// that does, where its authors do not speak of themselves.
	cited bool
}

// settings reads what stands before a quotation, over a whole source: draft
// cuts one into sections by length, at times in the middle of a sentence.
type settings struct {
	bodies map[string]string
	pages  map[string]int
	prior  map[string]string // the section before each, in the same source
}

func newSettings(sections []pdf.Section) settings {
	s := settings{bodies: map[string]string{}, pages: map[string]int{}, prior: map[string]string{}}
	last := map[string]string{}
	for _, sec := range sections {
		s.bodies[sec.Label], s.pages[sec.Label] = sec.Body, sec.FirstPage
		s.prior[sec.Label] = last[sourceOf(sec.Label)]
		last[sourceOf(sec.Label)] = sec.Label
	}
	return s
}

// A paragraph's last line is under shortLine of the average of linesAbove.
const (
	linesAbove = 5
	shortLine  = 0.75
	// caseReach is how far back, in bytes, one patient's account may have begun.
	caseReach = 2000
)

var (
	// paragraphOver is text a paragraph ends on.
	paragraphOver  = regexp.MustCompile(`\n[ \t]*\n\s*$`)
	paragraphBreak = regexp.MustCompile(`\n[ \t]*\n`)
	// pageNumber is a line of its own in the middle of a sentence.
	pageNumber = regexp.MustCompile(`^\d{1,4}[ \t]*\n`)
	// numberedHeading is a whole line such as "3.1. Symmetric Cryptography".
	numberedHeading = regexp.MustCompile(`^\d+(?:\.\d+)*\.? \p{Lu}[^.!?]{2,80}$`)
	// sectionNumber ends text on the number of a section, "4.3.", on a line
	// that begins after a sentence. What follows is its heading.
	sectionNumber = regexp.MustCompile(`(?:^|[.!?][ \t]*\n|\n[ \t]*\n)[ \t]*\d{1,2}(?:\.\d{1,2})*\.\s*$`)
	// noteNumber opens a footnote, "1 At millimeter-wave frequencies", or a
	// section whose heading is on its first line, "2.3 New methods".
	noteNumber = regexp.MustCompile(`^\d{1,2}(?:\.\d{1,2})* \p{Lu}`)
	// leansEarly has a word for something said before among its first words:
	// "In our experiments it is the task's standard objective" (2608.08809).
	leansEarly = regexp.MustCompile(`(?i)^(?:[\p{L}\p{N}]+,? ){0,5}(?:it|its|they|their|them|he|she|that)\b|\bthe same (?:overall |general )?(?:trend|pattern|effect|result)s?\b`)
	// shortened is a full stop that ends no sentence.
	shortened = regexp.MustCompile(`(?:\b(?:al|Dr|Mr|Ms|Prof|Fig|Figs|Eq|Eqs|Sec|Sect|App|No|vs|cf|ca|approx|resp|St|e\.g|i\.e)|\b\p{Lu})\.$`)
)

// serves says a digest can quote the sentence: about the source's own work and,
// where nobody says it again, alone or with the sentence before it.
func (s setting) serves(local bool) bool {
	return !s.others && (!local || !s.cited && (s.alone || s.before.SourceQuote != ""))
}

// of is the setting of a claim's quotation.
func (s settings) of(rec claims.Record) setting {
	quote, body := rec.SourceQuote, s.bodies[rec.Section]
	own, found := textBefore(quote, body)
	if !found || underNumber(own, body[len(own):], quote) {
		return setting{}
	}
	before, from := s.widened(own, rec.Section)
	if ofOneCase(quote, before) {
		return setting{}
	}
	out := setting{others: notOwn(quote, before) || toldByOne(quote, before)}
	opens := opensParagraph(before) || labelled.MatchString(before)
	out.cited = tellsOfCited(quote, lastSentence(before))
	out.alone = !out.others && (opens || ownWork.MatchString(quote)) && needsNobody(quote)
	if !opens {
		out.before = s.asClaim(lastSentence(before), from)
	}
	return out
}

// underNumber reports a quote that is a heading, or begins with one: before it
// stands a section's number, or text has the heading on a line of its own.
func underNumber(before, text, quote string) bool {
	return sectionNumber.MatchString(before) || opensOnHeading(text, quote)
}

// opensOnHeading reports a quote that is set out in text with the heading or
// the number before it.
func opensOnHeading(text, quote string) bool {
	return gluedHeading(text, quote) || noteNumber.MatchString(quote)
}

// tellsOfCited reports a quotation that credits another study, or stands right
// after a sentence that cites one: a review's "STING expression was elevated in
// microglia (Ma et al., 2026)" is not what the review found (PMC13865984,
// 2027-01-01).
func tellsOfCited(quote, last string) bool {
	if ownWork.MatchString(quote) {
		return false
	}
	return citesOthers.MatchString(quote) || citesOthers.MatchString(last) && !ownWork.MatchString(last)
}

// needsNobody reports a quotation that credits nobody else and does not lean
// on a word for something said before.
func needsNobody(quote string) bool { return !fromOthers(quote) && !leansEarly.MatchString(quote) }

// afterLabel is a sentence behind the label of an abstract's part.
var afterLabel = picks.WithLabel(`^\s*LABEL:?\s+(\p{Lu})`)

// one is a person speaking of themselves, which the one author of a paper
// does with other verbs: "I show", "I argue".
var one = regexp.MustCompile(`\bI(?:['’](?:m|ve|d)| (?:am|was|have|had|do|did|don['’]t|didn['’]t|can|can['’]t|could|would|feel|felt|think|thought|know|knew|want|wanted|need|tend|once|just|really))\b|\b(?:[Mm]y|to me)\b`)

// toldByOne reports a quotation from what somebody asked has said: they speak
// of themselves in it or before it in its paragraph.
func toldByOne(quote, before string) bool {
	paragraphs := paragraphBreak.Split(before, -1)
	return one.MatchString(quote) || one.MatchString(paragraphs[len(paragraphs)-1])
}

// widened is own, what section label holds before a quotation, with the
// section before it where draft cut the source in this sentence or right after
// the last; and the section the sentence before is then in.
func (s settings) widened(own, label string) (before, from string) {
	prior := s.prior[label]
	if prior == "" || lastSentence(own) != "" {
		return own, label
	}
	if strings.TrimSpace(own) == "" {
		label = prior
	}
	return s.bodies[prior] + "\n" + own, label
}

// asClaim is a sentence of section label as a claim that says what it quotes,
// or the zero value when it cannot be printed or is not there word for word.
func (s settings) asClaim(sentence, label string) claims.Record {
	sentence = afterLabel.ReplaceAllString(sentence, "$1")
	line := strings.Join(strings.Fields(sentence), " ")
	rec := claims.Record{Claim: line, SourceQuote: line, Type: "definition", Strength: "demonstrated", Section: label}
	if n := len(strings.Fields(line)); n < 4 || n > maxQuoteWords || !unicode.IsUpper([]rune(line)[0]) || garbled(line) {
		return claims.Record{}
	}
	// "pump-\ndriven" may or may not keep its hyphen, and a sentence with a
	// blank line or a heading in it runs over a page's header or a table.
	if strings.Contains(sentence, "-\n") || paragraphBreak.MatchString(sentence) || gluedHeading(sentence, sentence+" ") {
		return claims.Record{}
	}
	if ok, _ := claims.Verify(rec, s.bodies[label]); !ok {
		return claims.Record{}
	}
	rec.Page = claims.PageOf(line, s.bodies[label], s.pages[label])
	return rec
}

// lastSentence is the sentence before ends on, or "" when before holds only a
// part of it.
func lastSentence(before string) string {
	text := strings.TrimSpace(before)
	gaps := sentenceGap.FindAllStringIndex(text, -1)
	for i := len(gaps) - 1; i >= 0; i-- {
		end := gaps[i][0] + 1
		if shortened.MatchString(text[:end]) {
			continue
		}
		if sectionNumber.MatchString(text[:end]) {
			return ""
		}
		return strings.TrimLeft(text[end:], "\"”’')] \n\t")
	}
	if text != "" && unicode.IsUpper([]rune(text)[0]) {
		return text
	}
	return ""
}

// opensParagraph reports that a paragraph can begin after before. A PDF's text
// often has no blank line there, so a line that ends its sentence well short
// of the lines above it is taken for a paragraph's last.
func opensParagraph(before string) bool {
	if strings.TrimSpace(before) == "" || paragraphOver.MatchString(before) {
		return true
	}
	text, cut := strings.CutSuffix(strings.TrimRight(before, " \t"), "\n")
	lines := strings.Split(text, "\n")
	last := strings.TrimSpace(lines[len(lines)-1])
	if !cut || numberedHeading.MatchString(last) {
		return cut
	}
	above := lines[max(0, len(lines)-1-linesAbove) : len(lines)-1]
	if len(above) == 0 || !strings.ContainsAny(last[len(last)-1:], ".!?") {
		return false
	}
	width := 0
	for _, l := range above {
		width += utf8.RuneCountInString(strings.TrimSpace(l))
	}
	return float64(utf8.RuneCountInString(last)) < shortLine*float64(width)/float64(len(above))
}

// gluedHeading reports a quote that opens with the heading over it, as in
// "Organoids extraction and culture Colonic tissues from mice were collected"
// (PMC13534601, 2026-12-31): text begins with quote, and its first line is
// short, ends no clause and is followed by a capital.
func gluedHeading(text, quote string) bool {
	first, rest, _ := strings.Cut(text, "\n")
	next, _, _ := strings.Cut(strings.TrimSpace(rest), "\n")
	first = strings.TrimSpace(first)
	if first == "" || next == "" || len(first) >= len(quote) || strings.ContainsAny(first[len(first)-1:], ".,;:") {
		return false
	}
	return unicode.IsUpper([]rune(next)[0]) && float64(utf8.RuneCountInString(first)) < shortLine*float64(utf8.RuneCountInString(next))
}

var (
	oneCase = regexp.MustCompile(`(?i)\b(?:patient|case|participant|subject) ?#? ?\d+\b`)
	allOf   = regexp.MustCompile(`(?i)\b(?:(?:all|no|both|every|each|our)(?: \p{L}+)? (?:patients?|cases?|participants?|subjects?))\b`)
)

// ofOneCase reports a quote from the account of one patient that does not say
// so: "Ocrelizumab had been discontinued 5 months before therapy" is true of
// the second of three (PMC13869760, 2026-12-31).
func ofOneCase(quote, before string) bool {
	near := before[max(0, len(before)-caseReach):]
	return oneCase.MatchString(near) && !oneCase.MatchString(quote) && !allOf.MatchString(quote)
}

// standAlone is the claims of order whose line can be read with nothing before
// it. A hosted model says each of them again, and is asked for all.
func (r *Runner) standAlone(order []claims.Record) []claims.Record {
	if !r.needsReview() {
		return order
	}
	return slices.DeleteFunc(slices.Clone(order), func(rec claims.Record) bool { return !r.settings[rec].alone })
}

// toQuote is the findings a digest has a section for: those lead says again,
// or the next of order where the lines of lead are quotations already. Each
// sentence is then printed once, those before a quotation too.
func (r *Runner) toQuote(lead []restated, order []claims.Record) ([]restated, error) {
	if !r.needsReview() {
		return lead, nil
	}
	printed := map[string]bool{}
	for _, l := range lead {
		printed[sentenceOf(l.rec)] = true
	}
	var out []restated
	for _, rec := range resultsThenMethods(order) {
		quote, before := sentenceOf(rec), sentenceOf(r.settings[rec].before)
		if len(out) == maxFindings || printed[quote] || printed[before] || !restatable(quoteOf(rec)) ||
			slices.ContainsFunc(out, func(o restated) bool { return sameFigure(o.rec, rec) }) {
			continue
		}
		printed[quote], printed[before] = true, before != ""
		out = append(out, restated{rec, quoteOf(rec)})
	}
	if len(out) < minFindings {
		return nil, tooFewFindings(len(out))
	}
	return out, nil
}

// sentenceOf is a claim's quotation without the stop it may or may not have.
func sentenceOf(rec claims.Record) string { return strings.TrimRight(quoteOf(rec), ".!?") }
