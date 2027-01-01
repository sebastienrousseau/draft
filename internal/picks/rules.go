// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package picks

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	// passive is something done, and what: "was provided", "were then stored".
	passive = regexp.MustCompile(`(?i)\b(?:was|were) (?:(?:\p{L}+ly|not|then|also|first|next) )*(\p{L}+ed|begun|built|chosen|cut|done|drawn|driven|felt|found|given|grown|held|hidden|kept|known|lost|made|put|run|seen|sent|set|shown|spun|taken|written)\b`)
	// cameOf is a passive that says what came of the work and not what was
	// done for it. They are the fewer, so a verb in neither list is a method:
	// a result that is called "Scope" misleads nobody.
	cameOf = regexp.MustCompile(`(?i)^(?:accompanied|achieved|affected|associated|attained|attributed|caused|classified|confirmed|correlated|damaged|decreased|depleted|detected|diagnosed|diminished|dominated|driven|elevated|eliminated|enhanced|enriched|exceeded|explained|flagged|found|identified|impaired|improved|increased|induced|infected|inhibited|killed|limited|linked|lost|lowered|missed|modulated|noted|observed|obtained|predicted|preserved|prevented|raised|reached|recovered|reduced|related|reported|repressed|restored|revealed|seen|shown|solved|suppressed|unaffected|unchanged|upregulated|downregulated)$`)
	// setUp is the authors doing it themselves: "We used 3 tanks".
	setUp = regexp.MustCompile(`(?i)\b(?:we|(?:this|the) (?:study|researchers|authors|team)) (?:then |also |first |next )?(?:appl(?:y|ied)|aim(?:s|ed)?|associated? [^.]{1,20} with|compared?|computed?|defined?|estimated?|evaluated?|form(?:ed)?|h[eo]ld|plan|set|var(?:y|ied)|collect(?:ed)?|conduct(?:ed)?|employ(?:ed)?|extract(?:ed)?|fit(?:ted)?|perform(?:ed)?|r[au]n|sampled?|split|train(?:ed)?|used?)\b`)
	// weVaried is a cause the authors changed, where a loss that varied is a
	// result.
	weVaried = regexp.MustCompile(`(?i)\bwe (?:\p{L}+ly )?var(?:y|ied)\b`)
	// setTo is a setting of the authors' own: "the threshold is set to 0.2".
	setTo = regexp.MustCompile(`(?i)\b(?:is|are|was|were) (?:set|fixed|initiali[sz]ed) (?:to|at) `)
	// aim is what was going to be tested, and how: its verbs are of the
	// question, as in "to identify variants that differed".
	aim = regexp.MustCompile(`(?i)^to \p{Ll}+ [^,]*, |\b(?:was|were) (?:\p{Ll}+ )?(?:used|applied|performed|conducted) (?:to|for)\b|\b(?:was|were) (?:classified|confirmed|detected|found|identified|obtained|predicted) (?:using|by means of|by \p{Lu}[\p{Lu}\d-]+)\b`)
	// weFound is the answer, in a sentence that opens with the question.
	weFound = regexp.MustCompile(`(?i)\b(?:we|and) (?:\p{L}+ly )?(?:found|observed|detected|showed|identified)\b`)
	// compares is a result told by its direction alone: "reported higher
	// scores on the item sets".
	compares = regexp.MustCompile(`(?i)\b(?:better|faster|fewer|greater|higher|larger|longer|lower|shorter|slower|smaller|stronger|weaker|worse)\b`)
	// notice is a paper's statement about itself: consent, data, funding,
	// and who took part.
	notice = regexp.MustCompile(`(?i)^(?:we (?:gratefully )?thank|the inset|the authors (?:thank|declare))\b|^(?:\p{L}+ ){1,6}statement:|\binformed consent\b|^(?:the )?(?:\p{L}+ )?(?:data|code|materials?) (?:\p{L}+ )?(?:is|are) (?:\p{L}+ )?available\b|\b(?:ethics|review) (?:committee|board)\b|\b(?:ranged|ranging) in age\b|\bmean age\b|\bsupplementary (?:material|information) (?:is )?available\b|^(?:shaded|filled|dashed|dotted|solid|open) (?:\p{L}+ )?(?:areas?|bands?|bars?|circles?|lines?|symbols?)\b`)
	// ofOthers is what other people's work showed, which their papers say and
	// this source only repeats.
	ofOthers = regexp.MustCompile(`(?i)\b(?:numerous|many|several|previous|prior|earlier|recent|past|other|existing) (?:\p{L}+ ){0,2}(?:studies|research|work|reports?|literature|authors)\b|^(?:recently|previously|to date|historically), |\bresearch has \p{L}+\b`)
	// announces is a sentence on what the paper does next.
	announces = regexp.MustCompile(`(?i)^(?:here, )?we (?:first|then|next|now|finally|begin|start) |^in the (?:next|following) (?:part|section)\b|\bwe (?:give|provide|present) an? (?:\p{L}+ )?overview\b`)
	// turnsOut is a verb that tells a result without the passive.
	turnsOut = regexp.MustCompile(`(?i)\b(?:we (?:\p{L}+ly )?(?:find|found|observed?|detect(?:ed)?|show(?:ed)?|identif(?:y|ied))|achieve[sd]?|breaks?|broke|declined|decreased|die[ds]?|differ(?:s|ed)?|drop(?:s|ped)?|elicit(?:s|ed)?|evoke[sd]?|exceed(?:s|ed)?|exhibit(?:s|ed)?|fail(?:s|ed)?|falls?|fell|gr[eo]ws?|improve[sd]|increased|outperform(?:s|ed)?|predominated?|ranged|recorded \d+|reache[sd]|reduce[sd]|remain(?:s|ed)|revealed|rises?|rose|show(?:s|ed)|solve[sd]?|survived|varied|yield(?:s|ed))\b`)
	// fieldGap is what is not known yet, which no work of the source's limits.
	fieldGap = regexp.MustCompile(`(?i)\bthere (?:is|are|remains?) (?:still |currently )?(?:an? |only )?(?:dearth|few|lack|limited|little|paucity|scarcity|shortage)\b|\bremains? (?:largely |still |poorly |incompletely )*(?:elusive|scarce|unclear|understood|understudied|unexplored|unknown|unresolved)\b|\bremains? (?:an?|one of) [^.,;]{0,40}\b(?:burdens?|causes?|challenges?|concerns?|issues?|problems?|questions?|threats?)\b`)
)

var (
	// ownLimit is a source saying where its own work ends.
	ownLimit = regexp.MustCompile(`(?i)\blimitations? (?:of|in|to) (?:this|our|the (?:present|current)) |\b(?:this|our|the (?:present|current)) (?:study|work|paper|analysis|approach|method|trial) (?:also )?(?:has|had|is|was) (?:[^.]* )?limit(?:s|ed|ations?)\b|\binterpreted with caution\b|\b(?:we|(?:this|our|the (?:present|current)) (?:study|work|paper|analysis|trial)) (?:did not|do not|does not|cannot|could not|was not able|were not able)\b`)
	// shared is the source naming its own work or its authors.
	shared = regexp.MustCompile(`(?i)\b(?:we|our|(?:this|the (?:present|current)) (?:paper|work|study|article))\b`)
	// demands is a rule of a standard, in RFC 2119's capitals.
	demands = regexp.MustCompile(`\b(?:MUST|SHALL|REQUIRED|SHOULD|RECOMMENDED)\b`)
	measure = regexp.MustCompile(`\p{Nd}\s?%|\b\d+[.,]\d+\b|\b\d+ of \d+\b`)
)

// step is one of an algorithm's, or what a table reports: "For each selected
// mask, form every block exchange and look up its degree" (2610.39941), "Odds
// ratios with 95% confidence intervals were reported." (PMC13185374, both
// 2027-01-01).
var step = regexp.MustCompile(`^(?:For|In|From|At) [^,]+, (?:add|choose|compute|form|let|pick|remove|repeat|set|take|update)\b|(?i)\bthe (?:algorithm|procedure|search) (?:computes|enumerates|iterates|returns|selects|visits)\b|\bintervals?(?: \([^()]*\))? (?:was|were) (?:calculated|computed|estimated|reported)\.?$`)

// whatWeKnow is everybody's knowledge and not the authors' work.
var whatWeKnow = regexp.MustCompile(`(?i)\bour (?:\p{Ll}+ )?(?:knowledge|understanding)\b`)

// TellsMethod reports a sentence on how the work was done and nothing that
// came of it. Every figure made a finding of one: "Light was provided using
// 165 W LEDs" was a key point, and a plastic bag had a section (PMC13852273,
// 2027-01-01).
func TellsMethod(q string) bool {
	q = joined.Replace(q)
	if aim.MatchString(q) {
		return !weFound.MatchString(q)
	}
	if (weVaried.MatchString(q) || step.MatchString(q)) && !weFound.MatchString(q) {
		return true
	}
	if turnsOut.MatchString(q) || weFound.MatchString(q) {
		return false
	}
	if setTo.MatchString(q) {
		return true
	}
	done := setUp.MatchString(q)
	for _, m := range passive.FindAllStringSubmatch(q, -1) {
		if cameOf.MatchString(m[1]) {
			return false
		}
		done = true
	}
	return done
}

// FieldGap reports what a field does not know yet, where the source does not
// speak of its own work.
func FieldGap(q string) bool {
	return fieldGap.MatchString(q) && !shared.MatchString(whatWeKnow.ReplaceAllString(q, ""))
}

// Choose answers as a model would which of sentences state something, in the
// form Claims reads, for a run that has no model (engine.Rules). What was done
// and what a field does not know are left out; every other sentence is offered
// with its kind, for the digest to weigh.
func Choose(sentences []string) string {
	var out []string
	for i, s := range sentences {
		if kind := kindOf(s); kind != "" {
			out = append(out, fmt.Sprintf("%q", fmt.Sprintf("%d %s", i+1, kind)))
		}
	}
	return `{"facts":[` + strings.Join(out, ",") + `]}`
}

// joined parts the letters some PDFs print as one: "ﬁrst", "chieﬂy".
var joined = strings.NewReplacer("ﬀ", "ff", "ﬁ", "fi", "ﬂ", "fl", "ﬃ", "ffi", "ﬄ", "ffl")

// Finds reports a sentence that says what came out, what is offered or what is
// asked, and not only something about the work.
func Finds(s string) bool {
	return cameOut(s) || ownLimit.MatchString(s) || demands.MatchString(s) || offers.MatchString(s)
}

// offers is a source saying what it adds.
var offers = regexp.MustCompile(`(?i)\b(?:we|(?:this|our) (?:paper|work|study|article)) (?:\p{L}+ly )?(?:propose|introduce|present|develop|design|show|demonstrate|prove|establish|conclude|argue|find|found|release|contribute)(?:s|d|ed)?\b`)

// kindOf is what a sentence states, or "" when it states nothing to quote.
func kindOf(s string) string {
	switch {
	case FieldGap(s), Aside(s):
		return ""
	case ownLimit.MatchString(s):
		return "limitation"
	case TellsMethod(s):
		return ""
	case cameOut(s) || measure.MatchString(s):
		return "result"
	case demands.MatchString(s) || shared.MatchString(s):
		return "definition"
	}
	return ""
}

// Aside reports a sentence that is no part of what a source has to say: a
// notice, what comes next in it, what others found, or a question.
func Aside(s string) bool {
	return strings.HasSuffix(s, "?") || notice.MatchString(s) || announces.MatchString(s) || ofOthers.MatchString(s) && !shared.MatchString(s)
}

// cameOut reports a sentence that tells a result, by its verb or by how two
// things compare.
func cameOut(s string) bool {
	return turnsOut.MatchString(s) || weFound.MatchString(s) || compares.MatchString(s) || saysWhatCame(s)
}

func saysWhatCame(s string) bool {
	for _, m := range passive.FindAllStringSubmatch(s, -1) {
		if cameOf.MatchString(m[1]) {
			return true
		}
	}
	return false
}
