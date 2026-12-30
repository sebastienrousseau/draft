// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/refs"
)

func TestASectionsLeadEndsAtASentence(t *testing.T) {
	long := strings.Repeat("A sentence of the lead. ", 60)
	for _, c := range []struct{ name, in, want string }{
		{"heading and first paragraph", "## Heading\n\nThe lead.\n\nThe rest.", "## Heading\n\nThe lead."},
		{"no blank line", "## Heading\nThe lead.\nThe rest.", "## Heading\n\nThe lead."},
		{"a subheading first", "## Heading\n\n### Sub\n\nThe lead.", "## Heading\n\nThe lead."},
		{"no heading", "The lead.\n\nThe rest.", "The lead."},
		{"heading alone", "## Heading", "## Heading"},
		{"empty", "", ""},
	} {
		if got := sectionLead(c.in); got != c.want {
			t.Errorf("%s: sectionLead = %q, want %q", c.name, got, c.want)
		}
	}
	got := sectionLead("## H\n\n" + long)
	if len(got) > maxLeadChars+len("## H\n\n…") || !strings.HasSuffix(got, "the lead.") {
		t.Errorf("a long lead is %d bytes ending %q; want it cut at a sentence within %d", len(got), got[len(got)-12:], maxLeadChars)
	}
	if got := sectionLead(strings.Repeat("x", maxLeadChars+1)); got != strings.Repeat("x", maxLeadChars)+"…" {
		t.Errorf("a lead with no sentence end is cut at the limit, got %d bytes", len(got))
	}
}

func group(texts ...string) []claims.Record {
	out := make([]claims.Record, len(texts))
	for i, s := range texts {
		out[i] = claims.Record{Claim: s, SourceQuote: s, Type: "result", Strength: "demonstrated", Section: "paper section 1"}
	}
	return out
}

func claimTexts(recs []claims.Record) string {
	out := make([]string, len(recs))
	for i, r := range recs {
		out[i] = r.Claim
	}
	return strings.Join(out, "|")
}

// The opening may state only what CLAIMS holds, so it must hold what the
// leads rest on, wherever in the section's claims that is.
func TestOpeningClaimsKeepWhatTheLeadsRestOn(t *testing.T) {
	g := group("Alpha servers were counted in Norway.", "Bravo tokens expire after midnight.", "Charlie proxies drop cookies.",
		"Delta clients ignore redirects.", "Echo gateways rejected 4711 requests.")
	got := openingClaims([]string{"## H\n\nEcho gateways rejected 4711 requests [r0123456789]."}, [][]claims.Record{g})
	if want := claimTexts([]claims.Record{g[0], g[1], g[4]}); claimTexts(got) != want {
		t.Errorf("claims %q, want the lead's own and the first others, in order: %q", claimTexts(got), want)
	}
	all := "## H\n\n" + claimTexts(g)
	if got := openingClaims([]string{strings.ReplaceAll(all, "|", " ")}, [][]claims.Record{g}); claimTexts(got) != claimTexts(g[:3]) {
		t.Errorf("a lead resting on all five claims kept %q, want the first three", claimTexts(got))
	}
	two := group("Foxtrot caches fill quickly.")
	if got := openingClaims([]string{"## H", "## H"}, [][]claims.Record{g, two}); claimTexts(got) != claimTexts([]claims.Record{g[0], g[1], g[2], two[0]}) {
		t.Errorf("claims %q; want three of the first section and the second's only one", claimTexts(got))
	}
}

// echoWriter writes each section as a lead and a second paragraph.
type echoWriter struct{ exactWriter }

func (w *echoWriter) Generate(ctx context.Context, req engine.Request) (engine.Result, error) {
	res, err := w.exactWriter.Generate(ctx, req)
	if err == nil && strings.Contains(req.Prompt, "You are writing ONE section") {
		res.Text = "## Section\n\nThe lead paragraph.\n\nSECOND PARAGRAPH " + res.Text
	}
	return res, err
}

// On 2026-12-24 the opening's prompt held every section and every claim,
// 7,827 tokens against 2,400 for a section, and Ollama lost its model
// process on it. The opening must not be the call that needs most memory.
func TestTheOpeningPromptIsNoLongerTheLargest(t *testing.T) {
	cfg := testConfig(t)
	w := &echoWriter{exactWriter{shortened: "## Section\n\nThe lead paragraph.\n\nSECOND PARAGRAPH, cut."}}
	r := NewRunner(cfg, []engine.Engine{w}, nil)
	recs := bandRecords(45)
	for i := range recs {
		recs[i].Claim += strings.Repeat(" detail", 30)
	}
	if _, err := r.writeSections(context.Background(), recs, "", cfg.Style, 2700); err != nil {
		t.Fatal(err)
	}
	opening := w.prompts[len(w.prompts)-1]
	if !strings.Contains(opening, "You are writing the OPENING") {
		t.Fatal("the last call is not the opening")
	}
	if n := strings.Count(opening, "\nCLAIM: "); n != maxSections*openingClaimsPerSection {
		t.Errorf("the opening is shown %d claims, want %d", n, maxSections*openingClaimsPerSection)
	}
	if strings.Count(opening, "The lead paragraph.") != maxSections || strings.Contains(opening, "SECOND PARAGRAPH") {
		t.Error("the opening should be shown each section's lead and no more of it")
	}
	largest := 0
	for _, p := range w.prompts[:len(w.prompts)-1] {
		largest = max(largest, len(p))
	}
	if len(opening) > largest*3/2 {
		t.Errorf("the opening's prompt is %d bytes, the largest section's %d", len(opening), largest)
	}
}

// The opening is shown fewer claims than the sections were, and the
// sections' citations must still count as given.
func TestTheOpeningKeepsTheSectionsCitations(t *testing.T) {
	cfg := testConfig(t)
	r := NewRunner(cfg, []engine.Engine{&exactWriter{}}, nil)
	recs := bandRecords(24)
	r.citations.byID = map[string]*citedRef{}
	for i := range recs {
		id := fmt.Sprintf("r%010d", i)
		recs[i].Cites = id
		r.citations.byID[id] = &citedRef{ref: refs.Reference{ID: id, Raw: "Reference " + id}}
	}
	if _, err := r.writeSections(context.Background(), recs, "", cfg.Style, 1200); err != nil {
		t.Fatal(err)
	}
	if len(r.citations.given) != 24 || len(r.citations.citing) != 24 {
		t.Errorf("%d references given, %d cited; want all 24 the sections were shown", len(r.citations.given), len(r.citations.citing))
	}
}
