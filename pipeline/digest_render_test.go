// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"strings"
	"testing"
	"time"

	"github.com/sebastienrousseau/draft/claims"
)

func TestAQuotationIsARuleAFindingOrLess(t *testing.T) {
	for _, c := range []struct{ quote, kind, strength, want string }{
		{"Servers MUST refuse the key", "definition", "demonstrated", statusRule},
		{"Servers must refuse the key", "definition", "demonstrated", statusDescription},
		{"We recommend that servers refuse 3 keys", "result", "demonstrated", statusOpinion},
		{"An attacker may read 3 keys", "result", "demonstrated", statusHypothesis},
		{"An attacker reads 3 keys", "result", "hedged", statusHypothesis},
		{"An attacker reads 3 keys", "result", "demonstrated", statusFinding},
		{"An attacker reads 3 keys", "limitation", "demonstrated", statusFinding},
		{"Keys the server fails to refuse can be read", "result", "demonstrated", statusDescription},
		{"We found that attackers read keys", "result", "demonstrated", statusFinding},
		{"An attacker reads 3 keys", "method", "demonstrated", statusDescription},
		{"An attacker reads keys", "result", "demonstrated", statusDescription},
		{"Its state ultimately reaches the 1-step region", "result", "demonstrated", statusDescription},
		{"The 1-step region holds 40 states", "result", "demonstrated", statusFinding},
	} {
		if got := statusOf(claims.Record{SourceQuote: c.quote, Type: c.kind, Strength: c.strength}); got != c.want {
			t.Errorf("%q (%s, %s): %s, want %s", c.quote, c.kind, c.strength, got, c.want)
		}
	}
}

func TestAKeyPointSaysWhatKindItIs(t *testing.T) {
	for _, c := range []struct{ quote, kind, want string }{
		{"It breaks so", "result", "**Finding:** L."}, {"It improves so", "metric", "**Finding:** L."}, {"It is so", "result", "**Scope:** L."},
		{"We report speed and shows", "metric", "**Scope:** L."}, {"The workload we test on uses 2 dimensions", "result", "**Scope:** L."},
		{"We excluded 387 redundant nodes", "metric", "**Scope:** L."},
		{"Pairs up to 150 μm apart were retained", "metric", "**Scope:** L."}, {"The error fell by 2% as pairs were found", "result", "**Finding:** L."},
		{"The workload shows we use 2 dimensions", "result", "**Scope:** L."}, {"In summer, the load we use fell by 2%", "result", "**Finding:** L."},
		{"It is not so", "limitation", "**Limitation:** L."}, {"It is so", "limitation", "**Scope:** L."},
		{"As far as we know, no prior work has studied it", "limitation", "**Scope:** L."}, {"To the best of our knowledge, it is not known", "limitation", "**Scope:** L."},
		{"No previous study has measured it", "limitation", "**Scope:** L."}, {"We know of no limit", "limitation", "**Limitation:** L."}, {"It breaks so", "method", "**Scope:** L."},
		{"It may be about 3", "result", "**Finding:** L. (hypothesis)"}, {"It is about 3", "result", "**Finding:** L. (estimate)"},
	} {
		rec := claims.Record{SourceQuote: c.quote, Type: c.kind, Strength: "demonstrated"}
		if got := keyPoint(restated{rec, "L."}); got != c.want {
			t.Errorf("%q: %q", c.quote, got)
		}
		if got, hedged := checkedAs(rec), strings.Contains(c.quote, "may"); (got == "Hypothesis") != hedged || (got == "Verified") == hedged {
			t.Errorf("%q checked as %s", c.quote, got)
		}
	}
}

func TestAContextSaysWhereItStands(t *testing.T) {
	for _, c := range []struct {
		at, before int
		want       string
	}{{4, 4, "Earlier on the same page"}, {4, 3, "On the page before"}, {4, 2, "Shortly before this"}, {0, 0, "Shortly before this"}} {
		f := finding{restated: restated{rec: claims.Record{Page: c.at}}, context: claims.Record{Page: c.before, SourceQuote: "It is\nso."}}
		if got := contextLine(f); got != c.want+", the source says: \"It is so.\"" {
			t.Errorf("%d after %d: %q", c.at, c.before, got)
		}
	}
}

// What is known of the source is given, and nothing is made up for the rest.
func TestADigestNamesItsSource(t *testing.T) {
	r := digestRunner(t, &quoter{})
	r.started = time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC)
	r.publishDate = time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC)
	records := siteRecords(2)
	found := []finding{{restated: restated{records[0], "One."}, heading: "A"}, {restated: restated{records[1], "Two."}, heading: "B"}}
	lead := []restated{found[0].restated, found[1].restated}

	bare := r.renderDigest("", lead, found, nil)
	for _, want := range []string{
		"\n# What the Source Reports\n", "\nPublished 05 Dec 2026 · Updated 05 Dec 2026 · 1 min read  \n", "\n*Source:* trial.pdf  \n",
		"\n*Disclosure:* Not stated by the publisher\n", "\n> — **trial.pdf** · p. 1\n", "* **Primary source:** *trial.pdf*\n",
		"accessed 25 Dec 2026.", "* **Corrections:** None recorded.",
	} {
		if !strings.Contains(bare, want) {
			t.Errorf("no %q in:\n%s", want, bare)
		}
	}
	if strings.Contains(bare, "Data Points") || strings.Contains(bare, "By ") {
		t.Errorf("an empty part is shown:\n%s", bare)
	}

	r.sources = map[string]sourceInfo{"trial.pdf": {Title: "Pumps *in* Winter: A Trial", Author: "Lee", Year: "2026", DOI: arxivDOI + "2601.00001"}}
	r.cfg.Site.Name, r.cfg.Site.Disclosure = "The Desk", "Independent"
	full := r.renderDigest(r.sourceTitle(siteRecords(1)[0]), lead, found, lead[:1])
	for _, want := range []string{
		"\n# A digest of Pumps in Winter: A Trial\n", "\nBy The Desk · Published", "\n*Source:* Pumps in Winter: A Trial, Lee et al. (<https://arxiv.org/abs/2601.00001>)  \n",
		"\n*Disclosure:* Independent\n", "\n> — **Lee et al.**, *Pumps in Winter: A Trial* · p. 1\n", "\n| One. | Lee et al. | p. 1 | Verified |",
		"* **Primary source:** Lee et al. (2026), *Pumps in Winter: A Trial*, <https://arxiv.org/abs/2601.00001>\n",
	} {
		if !strings.Contains(full, want) {
			t.Errorf("no %q in:\n%s", want, full)
		}
	}
	r.sourceDigests = []SourceDigest{{Path: "/x/trial.pdf", URL: "https://example.org/trial"}, {Path: "/x/other.pdf", URL: "https://example.org/other"}, {Path: "/y/trial.pdf"}}
	if got := r.sourceNamed("trial.pdf").url; got != "https://example.org/trial" {
		t.Errorf("the address it was fetched from: %q", got)
	}
}

func TestTheTableSaysWhenThereIsNoPage(t *testing.T) {
	r := digestRunner(t, &quoter{})
	if got := r.dataTable([]restated{{claims.Record{Section: "a.md section 1"}, "One."}}); !strings.Contains(got, "\n| One. | a.md | no page given | Hypothesis |") {
		t.Errorf("%s", got)
	}
}

func TestSeveralSourcesAreEachNamed(t *testing.T) {
	r := digestRunner(t, &quoter{})
	at := func(section string) finding { return finding{restated: restated{rec: claims.Record{Section: section}}} }
	names := sourceNames(nil, []finding{at("b.pdf section 1"), at("a.pdf section 1"), at("b.pdf section 2")})
	if got := r.sourceLine(names); got != "b.pdf; a.pdf" {
		t.Errorf("%q", got)
	}
}

func TestReadingTimeRoundsUp(t *testing.T) {
	r := digestRunner(t, &quoter{})
	for words, want := range map[int]string{200: " 1 min read", 201: " 2 min read"} {
		if got := r.masthead("T", "S", strings.Repeat("pump ", words), nil); !strings.Contains(got, want) {
			t.Errorf("%d words: %s", words, got)
		}
	}
}

func TestTheTitleIsTheOneSources(t *testing.T) {
	r := digestRunner(t, &quoter{})
	rec := siteRecords(1)[0]
	for _, c := range []struct {
		title string
		limit int
		want  string
	}{
		{"Pumps: A Trial", 26, "A digest of Pumps: A Trial"}, {"Pumps: A Trial", 25, "A digest of Pumps"},
		{"Pumps: A Trial", 24, "A digest of Pumps"}, {"Pumps: A Trial", 16, ""}, {"Pumps: A Trial", 0, "A digest of Pumps: A Trial"},
		{"The cooling of pumps for homes in winter", 60, "A digest of the cooling of pumps for homes in winter"},
		{"The cooling of pumps for homes in winter", 43, "A digest of the cooling of pumps for homes"},
		{"The cooling of pumps for homes in winter", 33, "A digest of the cooling of pumps"},
		{"The cooling of pumps for homes in winter", 31, "A digest of Lee et al. (2026)"},
		{"Can small pumps learn the weather?", 30, "A digest of Lee et al. (2026)"},
		{"Can small pumps learn the weather?", 26, "A digest of Lee et al."}, // of no known year
		{"Pump cooling in winter", 24, "A digest of Pump cooling"},
		{"Pumps in winter storms", 20, ""}, // one word is no title, nor do the authors fit
	} {
		r.sources = map[string]sourceInfo{"trial.pdf": {Title: c.title, Author: "Lee", Year: map[bool]string{true: "2026"}[c.limit > 26]}}
		r.cfg.Skeleton.MaxTitleChars = c.limit
		if got := r.sourceTitle(rec); got != c.want {
			t.Errorf("%q within %d: %q", c.title, c.limit, got)
		}
	}
	r.sources["other.pdf"] = sourceInfo{Title: "Fans", Author: "Ek"}
	if got := r.sourceTitle(rec); got != "" {
		t.Errorf("one of two sources names the digest: %q", got)
	}
}
