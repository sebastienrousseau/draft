// SPDX-FileCopyrightText: 2027 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/internal/pdf"
	"github.com/sebastienrousseau/draft/internal/picks"
)

// An abstract is the one passage in which a paper's authors say what matters
// in it. A digest without a model quotes it whole: of 43 digests made of single
// sentences that rules chose, 15 read clean (ADR 0032, 2027-01-01).

// The length of an abstract, in words. Less is a part of one, and more has the
// text after it.
const minAbstract, maxAbstract = 50, 500

var (
	// abstractHead opens one, on a line of its own or before its text.
	abstractHead = regexp.MustCompile(`(?m)^[ \t]*(?:\d\.? )?(?:Abstract|ABSTRACT|A B S T R A C T)\b[ \t]*[—–:.-]*\s*`)
	// abstractOver is a line that follows one.
	abstractOver = regexp.MustCompile(`(?im)^[ \t]*(?:(?:[\dIVX]+[.|]?\s+)?i ?ntroduction[ \t]*$|(?:keywords?|key words|index terms|ccs concepts|plain language summary|author summary|trial registration|(?:\d{4} )?mathematics subject classification|contents)\b|(?:\d{4} )?msc[ \t]*(?:\(?\d|class|codes?\b|:)|(?-i:Subjects \p{Lu}))`)
	// furniture is what a page prints around an abstract.
	furniture = regexp.MustCompile(`(?i)^\d{1,4}$|©|@|\bdoi\b|doi\.org|creative commons|\blicen[cs]ed? under\b|\ball rights reserved\b|\bcorrespond(?:ing author|ence to)\b|\b(?:received|accepted|published|edited|reviewed)(?: by|:)|\bacademic editor`)
	// partLabel opens a part of an abstract, and partAlone is all of a line.
	partLabel = picks.WithLabel(`^LABEL(?:/LABEL)?\b:?\s*`)
	// innerLabel opens one in the middle of a paragraph.
	innerLabel = picks.WithLabel(`([.!?)]) LABEL:? (\p{Lu})`)
	partAlone  = picks.WithLabel(`^LABEL:?$`)
	// statistic is "p < 0.05" or "[10.0–12.5]", whose signs Markdown prints. Of
	// whole numbers it has to say so, "CI [28–46]": "[1–4]" is a citation.
	statistic = regexp.MustCompile(`[<>] ?(?:\d|\.\d)|(?:CI|IQR|[Rr]ange|[Ii]nterval)[^\[\]]{0,12}\[[\d, –-]+\]|\[(?:[^\[\]]*(?:\p{L}|\d\.\d|[^\d]\.\d)[^\[\]]*)\](?:[ ,.;)]|$)`)
	// tellsOutcome is the label of what came out.
	tellsOutcome = regexp.MustCompile(`(?m)(?:^|[.!?]\s+)(?:Results?|Findings|Conclusions?|RESULTS?|FINDINGS|CONCLUSIONS?)\b`)
)

// Why an abstract cannot be quoted.
var (
	errNoAbstract   = errors.New("no abstract was found under that name")
	errAbstractSize = errors.New("its abstract has no clear end")
	errAbstractRead = errors.New("its abstract could not be read whole")
)

// abstractOf is a source's abstract as claims that together quote all of it,
// in order, from that source's sections. draft cuts a source at headings such
// as "Methods", and an abstract can have those: a claim is a quotation from one
// section, so each holds its part.
func abstractOf(sections []pdf.Section) ([]claims.Record, error) {
	first := slices.IndexFunc(sections, func(s pdf.Section) bool { return abstractHead.MatchString(s.Body) })
	if first < 0 {
		return nil, errNoAbstract
	}
	parts, ended := abstractParts(sections[first:])
	whole := strings.Trim(strings.Join(parts, "\n\n"), "\n")
	if n := len(strings.Fields(whole)); !ended || n < minAbstract || n > maxAbstract {
		return nil, errAbstractSize
	}
	if !readsWhole(whole) {
		return nil, errAbstractRead
	}
	var out []claims.Record
	for i, part := range parts {
		if part == "" {
			continue
		}
		sec, line := sections[first+i], strings.Join(strings.Fields(part), " ")
		rec := claims.Record{Claim: line, SourceQuote: line, Type: "result", Strength: "demonstrated", Section: sec.Label, Origin: config.EngineRules + "/none"}
		if ok, _ := claims.Verify(rec, sec.Body); !ok {
			return nil, errAbstractRead
		}
		rec.Page = claims.PageOf(line, sec.Body, sec.FirstPage)
		out = append(out, rec)
	}
	return out, nil
}

// abstractParts is what each of sections holds of the abstract that the first
// one opens, and whether a line that follows an abstract ends it.
func abstractParts(sections []pdf.Section) (parts []string, ended bool) {
	for i, sec := range sections {
		text := sec.Body
		if i == 0 {
			text = text[abstractHead.FindStringIndex(text)[1]:]
		}
		over := abstractOver.FindStringIndex(text)
		if over != nil {
			text = text[:over[0]]
		}
		parts = append(parts, withoutFurniture(text))
		if over != nil {
			return parts, true
		}
	}
	return parts, false
}

// withoutFurniture is text from its first paragraph to its last that is not a
// page's number or a notice. One between two paragraphs stays, and the text
// then does not read whole.
func withoutFurniture(text string) string {
	paragraphs := slices.DeleteFunc(paragraphGap.Split(text, -1), func(p string) bool { return strings.TrimSpace(p) == "" })
	isText := func(p string) bool { return !furniture.MatchString(strings.TrimSpace(p)) }
	from := slices.IndexFunc(paragraphs, isText)
	if from < 0 {
		return ""
	}
	to := len(paragraphs)
	for !isText(paragraphs[to-1]) {
		to--
	}
	return strings.Join(paragraphs[from:to], "\n\n")
}

// maxUnlabelledParagraphs caps an abstract without section labels: three or
// more unlabelled paragraphs between Abstract and Introduction indicate a
// neighbouring column interleaved by pdftotext (2612.49560, 2027-01-02).
const maxUnlabelledParagraphs = 2

// readsWhole reports an abstract whose paragraphs each begin and end as
// sentences do, with nothing of the page between them: a column beside an
// abstract can stand in the middle of it. One in labelled parts has to reach
// what came out.
func readsWhole(text string) bool {
	labelled := partLabel.MatchString(text)
	if labelled && !tellsOutcome.MatchString(text) {
		return false
	}
	count := 0
	for _, p := range paragraphGap.Split(text, -1) {
		p = strings.Join(strings.Fields(p), " ")
		if p == "" || partAlone.MatchString(p) {
			continue
		}
		count++
		if (!labelled && count > maxUnlabelledParagraphs) || !isParagraph(p) {
			return false
		}
	}
	return true
}

// spaceLeft is a stray space that pdftotext inserts: after a lowered figure
// ("(CH3 O2 )", "meq O2 /kg", PMC13905068, 2027-01-01) or inside a small-caps
// compound ("BATCH B ENCH", 2612.50070, 2027-01-02). bodyRef is a
// cross-reference or multi-work literature citation from a neighbouring column
// (2612.50856, 2612.49560, 2027-01-02).
var (
	spaceLeft = regexp.MustCompile(` \)| /\p{L}|\b[A-Z]{2,} [B-HJ-Z] [A-Z]{2,}\b`)
	bodyRef   = regexp.MustCompile(`\((?:see )?(?:Figure|Fig\.?|Table|Section|Sec\.) \d|\([^()]*\b(?:19|20)\d{2}[a-z]?(?:,\s*[a-z])?;[^()]*\b(?:19|20)\d{2}`)
)

// balancedParens reports whether every opening parenthesis in p is closed in
// order and no closing one appears without an opening one. A paragraph from a
// neighbouring column often opens mid-citation ("Mun et al., 2019).",
// 2612.50856, 2027-01-02) or ends before closing its own.
func balancedParens(p string) bool {
	depth := 0
	for _, r := range p {
		switch r {
		case '(':
			depth++
		case ')':
			if depth == 0 {
				return false
			}
			depth--
		}
	}
	return depth == 0
}

// isParagraph reports whole sentences that can be printed as the page has them.
func isParagraph(p string) bool {
	p = partLabel.ReplaceAllString(p, "")
	if p == "" || furniture.MatchString(p) || spaceLeft.MatchString(p) || bodyRef.MatchString(p) || !balancedParens(p) || strings.Contains(p, "\u00AD") || garbled(statistic.ReplaceAllString(innerLabel.ReplaceAllString(p, "$1 $2"), " ")) {
		return false
	}
	return unicode.IsUpper([]rune(p)[0]) && strings.ContainsAny(p[len(p)-1:], ".!?")
}

// quotesAbstract says whether this run quotes abstracts, for want of a model.
func (r *Runner) quotesAbstract() bool { return r.writerName() == config.EngineRules }

// abstracts is the abstract of each source that has one draft can read, or an
// error where none has.
func (r *Runner) abstracts(sections []pdf.Section) ([]claims.Record, error) {
	hyphened := joinedHyphens(sections)
	for _, words := range r.joined {
		maps.Copy(hyphened, words)
	}
	bySource, names := map[string][]pdf.Section{}, []string{}
	for _, sec := range sections {
		name := sourceOf(sec.Label)
		if !slices.Contains(names, name) {
			names = append(names, name)
		}
		bySource[name] = append(bySource[name], sec)
	}
	var out []claims.Record
	var faults []error
	for _, name := range names {
		found, err := abstractOf(bySource[name])
		if err == nil {
			err = cmp.Or(hyphenFault(found, hyphened), raisedFault(found, r.raised))
		}
		if err != nil {
			err = fmt.Errorf("%s: %w", name, err)
			r.log("not quoted: " + err.Error())
			faults = append(faults, err)
			continue
		}
		out = append(out, found...)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("a digest without a model quotes a source's abstract: %w (--engine ollama makes one with a model)", errors.Join(faults...))
	}
	return out, nil
}

// hyphenFault names a word of records that may have lost its hyphen at the end
// of a line, or is nil.
func hyphenFault(records []claims.Record, hyphened map[string]bool) error {
	for _, rec := range records {
		for _, w := range plainWord.FindAllString(rec.SourceQuote, -1) {
			if hyphened[strings.ToLower(w)] {
				return fmt.Errorf("its abstract has %q, which may have a hyphen on the page", w)
			}
		}
	}
	return nil
}

// raisedFault names a raised letter or figure that records have on the line, or
// is nil: "MBH ≳ 106" was 10 to the 6th (2611.28220, 2027-01-01).
func raisedFault(records []claims.Record, raised []pdf.RaisedText) error {
	for _, rec := range records {
		quote := lettersOf(rec.SourceQuote)
		for _, r := range raised {
			if holdsRaised(quote, lettersOf(r.Before), lettersOf(r.Text), lettersOf(r.After)) {
				return fmt.Errorf("its abstract has raised print the text lost: %q after %q", r.Text, r.Before)
			}
		}
	}
	return nil
}

// minRaisedNear is the fewest letters around raised print that tell its place:
// "s H" of a formula is in "shared" too.
const minRaisedNear = 8

// holdsRaised reports whether text stands in quote between before and after,
// as far as the quote goes on each side. All are letters alone.
func holdsRaised(quote, before, text, after string) bool {
	if len(before)+len(after) < minRaisedNear {
		return false
	}
	for at := range quote {
		left, rest := quote[:at], quote[at:]
		if !strings.HasPrefix(rest, text) {
			continue
		}
		right := rest[len(text):]
		if (strings.HasSuffix(left, before) || strings.HasSuffix(before, left)) &&
			(strings.HasPrefix(right, after) || strings.HasPrefix(after, right)) {
			return true
		}
	}
	return false
}

// wholeAbstract stands under the title of a digest made without a model.
const wholeAbstract = "**What the source says of itself: its abstract, quoted whole.**"

// renderAbstracts is the digest made of abstracts, each in the paragraphs its
// claims hold.
func (r *Runner) renderAbstracts(records []claims.Record) string {
	title := r.sourceTitle(records[0])
	if title == "" {
		title = "What the Source Reports"
	}
	var names, parts []string
	for i, rec := range records {
		name := sourceOf(rec.Section)
		if !slices.Contains(names, name) {
			names = append(names, name)
			parts = append(parts, "## Abstract\n\n> \"")
		}
		part := &parts[len(parts)-1]
		*part += quoteOf(rec)
		if i+1 < len(records) && sourceOf(records[i+1].Section) == name {
			*part += "\n>\n> "
			continue
		}
		*part += "\"\n>\n> — " + r.credit(rec)
	}
	body := strings.Join(append(parts, r.provenanceNote(names)), "\n\n---\n\n")
	return r.masthead(title, wholeAbstract, body, names) + "\n\n---\n\n" + body
}
