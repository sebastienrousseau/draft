// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package validate

import (
	"slices"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/rules"
	"github.com/sebastienrousseau/draft/skeleton"
)

func TestKeepsToPassage(t *testing.T) {
	const passage = "Remote servers share mandatory authentication, and 40 percent of them log keys."
	for heading, want := range map[string]bool{
		"Remote Servers Authenticate":   true,
		"What Servers Log":              true,
		"40 percent log keys":           true,
		"A Crisis of Remote Servers":    false,
		"Remote Servers at Risk":        false,
		"Keys log":                      false, // another order can say another thing
		"Logs of keys":                  false, // too short to be a form of "log"
		"Serve the keys":                true,
		"The Authority of Servers":      false, // four letters of "authentication"
		"Remote servers never log keys": false,
		"Servers log servers":           false, // each word is used up
	} {
		if got := KeepsToPassage(heading, passage); got != want {
			t.Errorf("%q: %v", heading, got)
		}
	}
	for _, c := range []struct {
		heading, passage string
		want             bool
	}{
		{"Cryptanalysis advances fastest with LLMs", "Cryptanalysis sits where LLMs have advanced fastest", false},
		{"Keys are checked", "Keys are not checked", false}, {"Keys are not checked", "Keys are not checked", true},
		{"Models solve three tasks", "All models solve three tasks", false}, {"All models solve tasks", "All models solve three tasks", true},
		{"Greedy remains ahead", "Greedy remains ahead except at the lowest bandwidth", false},
		{"Greedy remains ahead except at lowest bandwidth", "Greedy remains ahead except at the lowest bandwidth", true},
		{"Keys leak", "Keys may leak", false}, {"Keys may leak", "Keys may leak", true},
	} {
		if got := KeepsToPassage(c.heading, c.passage); got != c.want {
			t.Errorf("%q for %q: %v", c.heading, c.passage, got)
		}
	}
}

func TestAHeadingKeepsToOneSentence(t *testing.T) {
	const passage = "Full-strength breaks. Across the five models, 14 distinct schemes were broken."
	for heading, want := range map[string]bool{"Full-strength breaks five models": false, "Full-strength breaks": true, "14 schemes were broken": true} {
		if KeepsToPassage(heading, passage) != want {
			t.Errorf("%q: want %v", heading, want)
		}
	}
}

// "Proposed agent reaches lowest mean latency" headed a digest of a paper
// where a heuristic was faster (s41598-026-81521-x, 2026-12-26).
func TestAFirstPlaceKeepsItsField(t *testing.T) {
	const (
		latency = "Under nominal conditions, the proposed agent reaches the lowest mean latency at 1.027 s among learning methods."
		policy  = "R1 attains the lowest latency of the learned policies (0.980 s)."
		opening = "Among the five learners, the agent degrades least, and DQN logs at least 2 faults."
	)
	for _, c := range []struct {
		heading, passage string
		want             bool
	}{
		{"Proposed agent reaches lowest mean latency", latency, false},
		{"Lowest mean latency among learning methods", latency, true},
		{"Lowest latency among methods", latency, true},
		{"Proposed agent reaches mean latency", latency, true}, // claims no first place
		{"R1 attains the lowest latency", policy, false},
		{"R1 attains the lowest latency of learned policies", policy, true},
		{"Agent degrades least", opening, false},
		{"Among learners the agent degrades least", opening, true},
		{"DQN logs at least 2 faults", opening, true},
		{"The lowest latency", "The cost of the pump set the lowest latency.", true}, // no field is named
		{"Most faults are in Leeds", "Most faults are in Leeds.", true},
	} {
		if got := KeepsToPassage(c.heading, c.passage); got != c.want {
			t.Errorf("%q for %q: %v", c.heading, c.passage, got)
		}
	}
	for said, want := range map[string]string{
		"The proposed agent has the lowest mean latency, 1.027 s, under nominal conditions.":                        `drops what "lowest" is measured among`,
		"At 1.027 s, the proposed agent has the lowest mean latency of the learning methods in nominal conditions.": "",
	} {
		if got := RestatementFault(said, latency); got != want {
			t.Errorf("%q: %q, want %q", said, got, want)
		}
	}
}

func TestAShareKeepsItsWhole(t *testing.T) {
	const quote = "102 of 119 servers (85.7%) exhibited at least one C3 flaw."
	for said, want := range map[string]string{
		"85.7% of the 102 servers showed at least one C3 flaw.":           "takes a share of 102, which its quotation does not",
		"At least one C3 flaw was found in 102 of the 119 servers.":       "",
		"At least one C3 flaw was exhibited by 85.7% of the 119 servers.": "",
		"At least one C3 flaw was found in 102 servers.":                  "",
	} {
		if got := RestatementFault(said, quote); got != want {
			t.Errorf("%q: %q, want %q", said, got, want)
		}
	}

	// F98: manner/scaling adverbs must stay attached to their clause and never be added.
	const expQuote = "Attack cost grows exponentially while signature size remains constant across rounds."
	for said, want := range map[string]string{
		"Signature size remains exponentially constant across the attack cost rounds.":        `moves "exponentially" onto another clause`,
		"Signature size remains constant across the attack cost rounds exponentially.":        `moves "exponentially" onto another clause`,
		"Signature size grows linearly across the attack cost rounds.":                        `adds "linearly"`,
		"Across rounds, attack cost grows exponentially while signature size stays constant.": "",
	} {
		if got := RestatementFault(said, expQuote); got != want {
			t.Errorf("adverb %q: got %q, want %q", said, got, want)
		}
	}

	// F110: "expose tools without authentication" must not become "lack authentication tools".
	const authQuote = "Across the registry, 81 remote servers expose tools without authentication."
	for said, want := range map[string]string{
		"Across the registry, 81 remote servers lack authentication tools.":                   "changes what is lacking",
		"81 remote servers in the registry expose tools without authentication.":              "",
		"In the registry, 81 remote servers operate without authentication on exposed tools.": "",
	} {
		if got := RestatementFault(said, authQuote); got != want {
			t.Errorf("without-object %q: got %q, want %q", said, got, want)
		}
	}
}

func TestATurnedComparisonIsNoticed(t *testing.T) {
	const quote = "greedy is at least as good as the proposed agent on all three metrics"
	for said, want := range map[string]bool{
		"the proposed agent is at least as good as greedy on all three metrics": true,
		"on speed the agent is as good as others":                               true,
		"it is as good as greedy":                                               true,
		"greedy is as good as the agent on every metric":                        false,
		"greedy is good": true, // the comparison is gone
	} {
		if turnsComparison(said, quote) != want {
			t.Errorf("%q: want %v", said, want)
		}
	}
	if turnsComparison("greedy is better than all", "greedy is good") {
		t.Error("a quotation that compares nothing has nothing to turn round")
	}
	// A word on both sides of the quotation's comparison can go on either.
	if turnsComparison("the agent is slower than its twin agent", "the first agent is slower than the second agent") {
		t.Error("a shared word counts as turned")
	}
	if got := RestatementFault("The proposed agent is at least as good as greedy on all metrics.", "Greedy is at least as good as the proposed agent on all three metrics (0.848 s)."); !strings.HasPrefix(got, "changes which") {
		t.Errorf("%q", got)
	}
}

func TestARestatementsFaultIsNamed(t *testing.T) {
	const quote = "At least 97 of the 119 servers, essentially remote ones, accept keys that are not checked in the first exchange"
	for said, want := range map[string]string{
		"In the first exchange, at least 97 of 119 servers essentially accept unchecked keys not checked.": "",
		"At least 97 servers.": "is not one short sentence",
		"At least 97 of the 119 servers, essentially remote ones, accept keys that are not checked.":                      "only repeats its quotation",
		"At least 97 servers essentially accept keys. They are not checked.":                                              "is not one short sentence",
		"At least 97 servers essentially accept keys\nnot checked at first":                                               "is not one short sentence",
		"The authors say at least 97 servers essentially accept keys not checked.":                                        "brings in the authors",
		"We saw at least 97 servers essentially accept keys not checked.":                                                 "speaks as the source's authors",
		"The text says at least 97 servers essentially accept keys not checked.":                                          "speaks of the quotation, not of what it says",
		"Remote servers, 97 of 119, essentially accept keys not checked.":                                                 `drops "at least"`,
		"Remote servers, at least 97 of 119, accept keys not checked.":                                                    `drops "essentially"`,
		"At least 97 of 119 servers essentially accept more keys not checked.":                                            `adds "more"`,
		"At least ninety-seven of 119 servers essentially accept keys not checked.":                                       `adds "ninety-seven"`,
		"At least 98 of 119 servers essentially accept keys not checked.":                                                 "adds the figure 98",
		"At least 97 servers essentially accept passwords lacking an administrator signature during nightly maintenance.": "is mostly words its quotation lacks",
	} {
		if got := RestatementFault(said, quote); got != want {
			t.Errorf("%q: %q, want %q", said, got, want)
		}
	}
	for _, c := range []struct{ said, quote, want string }{
		// From a digest of 2605.22333v1, and two that are right.
		{"The authors reported the issue and obtained CVE ID 61510.", "We reported the issue to the affected party and obtained a CVE ID (CVE-2025-61510)", "cuts short CVE-2025-61510"},
		{"After a report the authors obtained CVE-2025-61510 from the party.", "We reported the issue to the affected party and obtained a CVE ID (CVE-2025-61510)", ""},
		{"The keys of 256 users were kept under AES-256 there.", "Under AES-256 the server kept keys of 256 users there", ""},
		{"The authors found keys on remote servers.", "We found that remote servers hold keys", ""},
		{"Keys do not protect the remote servers.", "Remote servers are protected by keys", "fails the claim check (claim denies something its source sentence does not)"},
		{"In winter, servers only hold keys.", "Servers hold only keys in winter", ""},
	} {
		if got := RestatementFault(c.said, c.quote); got != c.want {
			t.Errorf("%q: %q, want %q", c.said, got, c.want)
		}
	}
	word := func(n int) string { return "Keys" + strings.Repeat(" keys", n-1) + "." }
	for n, want := range map[int]string{4: "is not one short sentence", 5: "", 30: "", 31: "is not one short sentence"} {
		if got := RestatementFault(word(n), "Many servers hold a key, or keys"); got != want {
			t.Errorf("%d words: %q", n, got)
		}
	}
}

func TestARestatementKeepsItsBounds(t *testing.T) {
	for _, c := range []struct{ said, quote, want string }{
		{"Five models solve twenty-four tasks together.", "Twenty-four tasks are solved by all five models.", `drops "all"`},
		{"Each of five models solves twenty-four tasks.", "Twenty-four tasks are solved by all five models.", ""},
		{"Failure rates rise to between 12% and 52%.", "Failure rates rise to between 12% and 37%, excluding the last at 52%", `drops "excluding"`},
	} {
		if got := RestatementFault(c.said, c.quote); got != c.want {
			t.Errorf("%q: %q, want %q", c.said, got, c.want)
		}
	}
}

func TestAContraryWordTurnsAQuotationRound(t *testing.T) {
	for _, c := range []struct {
		said, quote string
		want        bool
	}{
		{"it is still not far from being saturated", "it remains far from saturated", true},
		{"it is far from saturated", "it remains far from saturated", false},
		{"no model solves three", "three are solved by no model", false},
		{"three are not solved", "three are solved by no model", false},
		{"it isn’t safe", "it is safe", true}, {"it isn't safe", "it is unable to be safe", false},
		{"it fails", "it works", true}, {"it lacks a key", "it holds a key", true}, {"it is far", "it is near", false},
		{"it can neither read nor write", "it can read and write", true},
	} {
		if turnedRound(c.said, c.quote) != c.want {
			t.Errorf("%q for %q: want %v", c.said, c.quote, c.want)
		}
	}
	const quote = "Tier 2 and the challenge set remain far from saturated"
	if got := RestatementFault("Tier 2 and the challenge set are still not far from being saturated.", quote); !strings.HasPrefix(got, "says no") {
		t.Errorf("%q", got)
	}
	if got := RestatementFault("Keys can neither open nor close the servers.", "Servers can open and close the keys"); got == "" {
		t.Error("a denial of two parts passed")
	}
}

func TestTwelveCopiedWordsAreTooMany(t *testing.T) {
	for said, want := range map[string]int{
		"one two three": 3, "zero one two four": 2, "three two one": 1, "none": 0, "one two two three": 2, "two three one two three four": 4,
	} {
		if got := longestRun(said, "one two three four five"); got != want {
			t.Errorf("%q: %d", said, got)
		}
	}
	const twelve = "one two three four five six seven eight nine ten eleven twelve"
	if got := RestatementFault("Now "+twelve+".", twelve+" pumps now"); got != "only repeats its quotation" {
		t.Errorf("twelve words in a row: %q", got)
	}
	if got := RestatementFault("Now two three four five six seven eight nine ten eleven twelve.", twelve+" pumps now"); got != "" {
		t.Errorf("eleven words in a row: %q", got)
	}
}

// A third of the words, link words aside, may be new.
func TestAThirdOfTheWordsMayBeNew(t *testing.T) {
	for said, want := range map[string]float64{"the pump cools rooms": 1.0 / 3, "the pump cools": 0, "the of and": 0, "a fan": 1} {
		if got := newWords(said, "a pump cooled the hall cools"); got != want {
			t.Errorf("%q: %v", said, got)
		}
	}
	if got := RestatementFault("In winter one pump dries halls.", "One pump warms the halls in winter"); got != "" {
		t.Errorf("one new word in five: %q", got)
	}
}

// The topic line of a digest, and nothing else, may stand above the H1.
func TestOnlyATopicLineStandsAboveTheTitle(t *testing.T) {
	const kicker = "**AI** · " + rules.ContentType + "Briefing*"
	for md, want := range map[string]string{
		kicker + "\n\n# T\n\nBody": "# T\n\nBody", "Intro\n\n# T": "Intro\n\n# T", "Intro\n" + kicker + "\n# T": "Intro\n" + kicker + "\n# T", kicker: kicker,
	} {
		if got := belowKicker(md); got != want {
			t.Errorf("%q: %q", md, got)
		}
	}
	const noH1 = "body-only mode must start with a Markdown H1"
	style := rules.DefaultStyle()
	if errs := ErrorsWithSkeleton(kicker+"\n\n# T\n\nBody.", style, skeleton.Skeleton{Digest: true}); slices.Contains(errs, noH1) {
		t.Errorf("a digest's topic line is refused: %q", errs)
	}
	if errs := ErrorsWithSkeleton(kicker+"\n\n# T\n\nBody.", style, skeleton.Skeleton{}); !slices.Contains(errs, noH1) {
		t.Errorf("an article may have one: %q", errs)
	}
}

// "Models discover attacks that point towards genuine capabilities" was
// restated as a fact in a digest on 2026-12-30.
func TestARestatementKeepsASign(t *testing.T) {
	const quote = "Models discover different sources of attack that point towards genuine cryptanalysis capabilities beyond memorization."
	for said, want := range map[string]string{
		"Beyond memorization, models discover genuine cryptanalysis capabilities.":                        `drops "point towards"`,
		"Beyond memorization, attack sources models discover suggest genuine cryptanalysis capabilities.": "",
		"Beyond memorization, attack sources models discover may be genuine cryptanalysis capabilities.":  "",
	} {
		if got := RestatementFault(said, quote); got != want {
			t.Errorf("RestatementFault(%q) = %q, want %q", said, got, want)
		}
	}
}

// Two lines of a digest of 2605.22333 on 2026-12-30: one share taken of the
// wrong whole, which opened the digest, and one with the tool as who did it.
func TestARestatementKeepsTheWholeAndWhoDidIt(t *testing.T) {
	for _, tc := range []struct{ said, quote, want string }{
		{
			"Of the 115 servers, 96.6% showed at least one such flaw.", "115 of 119 servers (96.6%) exhibited at least one such flaw.",
			"takes a share of 115, which its quotation does not",
		},
		{
			"Mainstream search engines identify 7,973 live remote servers.", "Using mainstream search engines, we identify 7,973 live remote servers.",
			`drops "using"`,
		},
		{
			"Nine vendors acknowledged reports, with 9 vulnerabilities receiving CVE IDs.",
			"Several vendors have acknowledged or confirmed our reports, and 9 confirmed vulnerabilities have been assigned CVE IDs.", `drops "several"`,
		},
		{
			"The nine flaws were found by scanning 9 servers in turn.", "By scanning 9 servers in turn, the flaws were found.", `adds "nine"`,
		},
		{
			"The frontier may soon match or exceed the published state.", "The frontier may soon match, and in places exceed, the published state.", `drops "in places"`,
		},
		{
			"The benchmark has 191 tasks from four NIST competitions.", "The benchmark has 191 tasks, drawn primarily from four NIST competitions.", `drops "primarily"`,
		},
		{
			"The proposed agent reaches 1.027 s as its minimum latency among learning methods.",
			"The proposed agent achieves the lowest latency among the learning methods, 1.027 s.", `adds "minimum"`,
		},
		{"The 7,973 live remote servers were identified with mainstream search engines.", "Using mainstream search engines, we identify 7,973 live remote servers.", ""},
	} {
		if got := RestatementFault(tc.said, tc.quote); got != tc.want {
			t.Errorf("RestatementFault(%q) = %q, want %q", tc.said, got, tc.want)
		}
	}
}

// Each quotation is from a paper, and each false restatement is what the local
// model made of it (2608.08809, 2611.13214 and 2605.22333, 2026-12-30).
func TestARestatementKeepsUnitsBoundsAndDuties(t *testing.T) {
	const (
		timing = "We report document encoding (offline, batch 128, length 512, documents/second) and query encoding (request path, batch 1, latency/query)."
		chirp  = "In particular, a chirp is affected only if an interfering signal falls within the ADC observation bandwidth during its reception interval."
		duty   = "The MCP specification should elevate PKCE enforcement and DCR redirectURI restrictions from SHOULD to MUST-level requirements."
		months = "Follow-up took 18, 13, and 9 months in the three patients."
		year   = "In 2019, models of this kind needed four days of training."
	)
	for _, c := range []struct {
		said, quote, fault string
	}{
		{"The authors report document encoding at 512 documents per second and query latency.", timing, "gives 512 a unit"},
		{"The authors report document encoding, offline at length 512, and query encoding by latency.", timing, ""},
		{"Only a chirp is affected if an interfering signal falls within the ADC bandwidth.", chirp, `moves "only if"`},
		{"Interference reaches a chirp only if its signal falls within the ADC bandwidth.", chirp, ""},
		{"The MCP specification must elevate the PKCE and DCR redirectURI rules from SHOULD.", duty, "turns should into must"},
		{"PKCE and DCR redirectURI rules should rise from SHOULD to MUST in the MCP specification.", duty, ""},
		{"The three patients had follow-up for 18 months, 13 months and 9 months.", months, ""},
		{"Four days of training were needed by 2019 models of this kind.", year, ""},
		{"The MCP specification should elevate PKCE enforcement and every DCR redirectURI restriction.", duty, `adds "every"`},
		{"In the three patients, seven had follow-up of 18, 13, and 9 months.", months, `adds "seven"`},
		// The fault is in the second figure, and the second place a figure stands.
		{"In 2019 models of this kind encoded 512 documents each second.", "In 2019, models of this kind encoded text (length 512, documents/second).", "gives 512 a unit"},
		{"The authors report document encoding at 512 documents per second.", "We report document encoding (offline, length 512, at 512 documents per second).", ""},
	} {
		got := RestatementFault(c.said, c.quote)
		if c.fault == "" && got != "" || !strings.Contains(got, c.fault) {
			t.Errorf("%q: %q, want %q", c.said, got, c.fault)
		}
	}
}

// Three headings of digests written on 2026-12-31 said another thing than
// their sentence, or less.
func TestAHeadingKeepsItsLimitAndItsClause(t *testing.T) {
	const best = "Collision detection (purple curve) represents the best technique for low system bandwidth, as it is quiet."
	const fails = "Even when models fail, they typically identify the correct vulnerability class or exhaust their budget."
	const third = "Patient #3 reported overall stable symptoms during the 9-month follow-up."
	for _, c := range []struct {
		heading, passage string
		want             bool
	}{
		{"Collision detection represents the best technique", best, false},
		{"Collision detection represents the best technique for low bandwidth", best, true},
		{"Best technique for low system bandwidth", best, true},
		{"Models fail identify vulnerability class", fails, false},
		{"Models fail", fails, true},
		{"Acquisition parameters were", "Acquisition parameters were: exposure time 4 ms, binning 1 × 1.", false},
		{"Analysis of 404 genomes identified", "Analysis of 404 genomes identified microsatellite patterns.", false},
		{"Payload was mounted", "Payload was mounted compactly on the frame.", true},
		{"Leeds has the best pump", "The largest site, Leeds, has the best pump for low loads.", false},
		{"Genuine breaks correspond", "Genuine breaks correspond to roughly 78% of the breaks.", false},
		{"Units exhibit attribution", "The map shows whether units also exhibit concentrated attribution.", false},
		{"Whether units exhibit attribution", "The map shows whether units also exhibit concentrated attribution.", true},
		{"Patient reported stable symptoms", third, false},
		{"Patient #3 reported stable symptoms", third, true},
		{"Stable symptoms", third, true},
	} {
		if got := KeepsToPassage(c.heading, c.passage); got != c.want {
			t.Errorf("%q: %v", c.heading, got)
		}
	}
}

func TestATopicIsNotWhatItsPassageDenies(t *testing.T) {
	for passage, want := range map[string]int{
		"The analysis provides validation without requiring the EPM minimum.": 0,
		"The analysis provides validation by requiring the EPM minimum.":      1,
	} {
		if got := TopicsIn("requiring the EPM minimum", passage); len(got) != want {
			t.Errorf("%q: %q", passage, got)
		}
	}
}

func TestATopicDoesNotOpenOnAlso(t *testing.T) {
	passage := "Existing analytical models have also characterized the relationship among energy and mass."
	for _, topic := range TopicsIn("also characterized the relationship", passage) {
		if strings.HasPrefix(strings.ToLower(topic), "also") {
			t.Errorf("topic %q", topic)
		}
	}
}

// "Operates, at least partly, by awakening motivation" was headed "Social
// support operates by awakening motivation" (PMC13912649, 2026-12-31).
func TestAHeadingSaysWhenSomethingHoldsOnlyInPart(t *testing.T) {
	const passage = "Online social support operates, at least partly, by awakening and strengthening motivation."
	for heading, want := range map[string]bool{
		"Social support operates by awakening motivation":        false,
		"Social support operates partly by awakening motivation": true,
	} {
		if got := KeepsToPassage(heading, passage); got != want {
			t.Errorf("KeepsToPassage(%q) = %v, want %v", heading, got, want)
		}
	}
}

// "A single 4–head attention layer" was titled "Transformer with single head
// attention" (2611.10936, 2026-12-31).
func TestAHeadingKeepsTheNumberOfWhatItNames(t *testing.T) {
	const layer = "We trained a 256D transformer, with a single 4–head attention layer."
	const schemes = "The models broke 14 schemes in 2 runs."
	for _, c := range []struct {
		heading, passage string
		want             bool
	}{
		{"Transformer with single head attention layer", layer, false},
		{"Transformer with single 4-head attention layer", layer, true},
		{"Single 4–head attention layer", layer, true},
		{"Models broke schemes", schemes, true},
		{"Models broke 14 schemes", schemes, true},
	} {
		if got := KeepsToPassage(c.heading, c.passage); got != c.want {
			t.Errorf("KeepsToPassage(%q) = %v, want %v", c.heading, got, c.want)
		}
	}
}

// "We see that an en is not represented" was headed "An is not represented".
func TestAHeadingNamesWhatItsArticleStandsBefore(t *testing.T) {
	const passage = "We see that an en is not represented by a unique word."
	if KeepsToPassage("An is not represented by a unique word", passage) {
		t.Error("a heading may leave out its subject")
	}
}
