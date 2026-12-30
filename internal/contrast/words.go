// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package contrast

import (
	"regexp"
	"strings"
)

// sense is what an opposite says: the pair it belongs to and the side it is on.
type sense struct {
	pair int
	up   bool
}

// opposites are pairs of words that say contrary things of the same subject.
// A word with a star stands for its verb forms too. Words with a second meaning
// in papers ("cut", "simple", "similar") are left out.
var opposites = [][2]string{
	{
		"increase* rise* rose risen grow* grew grown raise* lengthen* expand* broaden* enlarge* widen* higher greater larger more longer above exceed* elevated heavier wider deeper bigger boost* amplify*",
		"decrease* reduce* decline* fall* fell fallen drop* dropped dropping shrink* shrank shrunk shorten* narrow* lower* smaller less fewer shorter below diminish* lessen* curb* lighter narrower minimize* minimise* restrict* mitigate* suppress*",
	},
	{
		"improve* better best enhance* benefit* beneficial help* helpful superior stronger strengthen* outperform* surpass* beat* stable robust accurate effective efficient useful strong good",
		"worsen* worse worst degrade* impair* harm* harmful hurt* inferior weaker weaken* underperform* trail* lag* lagged lagging unstable fragile inaccurate ineffective inefficient useless weak poor deteriorate* undermine* hinder*",
	},
	{"faster quicker accelerate* speed* sped quickly rapid rapidly", "slower slow* delay* slowly"},
	{
		"same similarly identical equal equally match* consistent agree* unchanged comparable likewise align* constant",
		"different differ* differently distinct inconsistent unlike disagree* contradict* conflict* diverge* dissimilar unrelated opposite",
	},
	{"allow* enable* permit* facilitate*", "prevent* block* prohibit* preclude* forbid*"},
	{"accept*", "reject* refuse*"},
	{"include* incorporate*", "exclude* omit* omitted omitting"},
	{"keep* kept retain* preserve* maintain*", "remove* discard* lose* lost eliminate* destroy* abandon*"},
	{"confirm* corroborate* validate*", "refute* disprove*"},
	{"succeed* success successful successfully", "fail* failure unsuccessful"},
	{"adopt* favor* favour* recommend* prefer* preferred endorse* encourage*", "avoid* discourage* oppose*"},
	{"common commonly often frequent frequently usually widely widespread typical typically abundant many", "rare rarely seldom uncommon infrequent infrequently scarce"},
	{"positive positively", "negative negatively inversely"},
	{"significant significantly", "insignificant nonsignificant negligible"},
	{"easy easily simpler straightforward easier", "difficult harder"},
	{"cheap cheaper inexpensive", "expensive costly costlier"},
	{"high", "low"},
	{"large", "small"},
	{"long", "short"},
	{"early earlier earliest", "late later latest"},
	{"sufficient adequate enough sufficiently", "insufficient inadequate insufficiently"},
	{"complete", "incomplete partial"},
	{"possible feasible", "impossible infeasible"},
	{"known clear", "unknown unclear"},
	{"safe secure", "unsafe insecure vulnerable"},
	{"before precede* prior", "after follow* subsequent"},
	{"substantial considerable major central crucial", "negligible minor marginal irrelevant"},
	{"active actively", "inactive"},
	{"reliable reliably", "unreliable"},
	{"valid", "invalid"},
	{"relative", "absolute"},
	{"intact", "deleted deletion"},
	{"overreport* overestimate*", "underreport* underestimate*"},
	{"extensively", "underexplored sparsely"},
	{"closest nearest", "farthest"},
	{"automatic automatically", "manual manually"},
	{"explicit explicitly", "implicit implicitly"},
	{"presence", "absence"},
	{"most majority maximum highest largest strongest", "least minority minimum lowest smallest weakest"},
}

var senses = readOpposites()

func readOpposites() map[string]sense {
	out := map[string]sense{}
	for i, sides := range opposites {
		for j, side := range sides {
			for _, word := range strings.Fields(side) {
				for _, form := range forms(word) {
					if _, taken := out[form]; !taken {
						out[form] = sense{pair: i, up: j == 0}
					}
				}
			}
		}
	}
	return out
}

// forms are the forms of a starred verb, or the word alone.
func forms(word string) []string {
	verb, starred := strings.CutSuffix(word, "*")
	if !starred {
		return []string{word}
	}
	out := []string{verb, verb + "s", verb + "es", verb + "d", verb + "ed", verb + "ing"}
	if root, ok := strings.CutSuffix(verb, "e"); ok {
		out = append(out, root+"ing")
	}
	if root, ok := strings.CutSuffix(verb, "y"); ok {
		out = append(out, root+"ies", root+"ied")
	}
	return out
}

func wordSet(words string) map[string]bool {
	out := map[string]bool{}
	for _, w := range strings.Fields(words) {
		out[w] = true
	}
	return out
}

var (
	wordPat = regexp.MustCompile(`[a-z]+(?:['’-][a-z]+)*|\d+(?:[.,]\d+)*`)
	notPat  = regexp.MustCompile(`\b(\w+)n't\b`)

	denials = wordSet("not no never none without neither nor cannot hardly barely rarely unable nothing")
	// reach ends how far back a denial counts for a word: "keys the gateway
	// did not have were refused" says that they were refused.
	reach = wordSet("was were is are that which and but")
	// plain words say nothing of what a sentence is about.
	plain = wordSet(`a an the of to in for with by on at as is are was were be been being and or but that which
		this these those it its their our we they he his her from than into such both can could may might will
		would shall should must has have had do does did also each all any some other over under between among
		across while whereas when where if then there here so thus hence however only very much more most less
		least not no one two three i e g et al using used use uses via per`)
	// amounts are said of the word after them: "less computation" and "more
	// efficient" do not contradict each other.
	amounts = wordSet("more less fewer greater larger smaller higher lower")
	endings = []string{"ization", "isation", "ations", "ation", "ments", "ment", "ings", "ing", "edly", "ed", "ies", "es", "s", "ly", "al", "ity"} // codespell:ignore ment
)

func lower(text string) string {
	text = strings.ReplaceAll(strings.ToLower(text), "’", "'")
	return strings.ReplaceAll(notPat.ReplaceAllString(text, "$1 not"), "cannot", "can not")
}

// stem cuts a word's ending, so that "communication" and "communicating"
// are one word here.
func stem(word string) string {
	for _, end := range endings {
		if root, ok := strings.CutSuffix(word, end); ok && len(root) >= 4 {
			return strings.TrimRight(root, "e")
		}
	}
	if len(word) > 4 {
		return strings.TrimRight(word, "e")
	}
	return word
}

// subjects are the stems of the words that say what a text is about.
func subjects(words []string) []string {
	var out []string
	for _, w := range words {
		if _, opposite := senses[w]; !opposite && !plain[w] && !denials[w] && len(w) > 1 {
			out = append(out, stem(w))
		}
	}
	return out
}

func setOf(words []string) map[string]bool {
	out := make(map[string]bool, len(words))
	for _, w := range words {
		out[w] = true
	}
	return out
}

func shared(a, b map[string]bool) int {
	n := 0
	for w := range a {
		if b[w] {
			n++
		}
	}
	return n
}
