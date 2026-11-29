// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"os"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/provenance"
	"github.com/sebastienrousseau/draft/refs"
	"github.com/sebastienrousseau/draft/refs/resolve"
	"github.com/sebastienrousseau/draft/rules"
)

func TestRunRendersAuthorYearCitations(t *testing.T) {
	cfg := testConfig(t)
	cfg.Style = rules.DefaultStyle()
	cfg.Style.CitationStyle = rules.CitationAuthorYear
	cfg.StrictNumbers = true // a citation's year read as a figure would fail the run
	done, errText, _, _ := runCiting(t, cfg, []resolve.Lookup{stubLookup{works: []resolve.Work{luWork}}}, citingArticle("["+luID+"]"))
	if errText != "" {
		t.Fatalf("run failed: %s", errText)
	}
	body, _ := os.ReadFile(bodyPath(done.OutputPath))
	text := string(body)
	if !strings.Contains(text, "scales well (Lu and Lange, 2024).") ||
		!strings.Contains(text, "\n## References\n\n- Lu, Lange (2024). The AI Scientist. *arXiv*. <https://arxiv.org/abs/2408.06292>") {
		t.Errorf("author-year rendering:\n%s", text[len(text)-400:])
	}
	var att provenance.Attribution
	readJSON(t, done.AttributionPath, &att)
	if len(att.Citations) != 1 || att.Citations[0].Marker != "(Lu and Lange, 2024)" || att.Citations[0].Ref != luID {
		t.Errorf("citations %+v", att.Citations)
	}
	for _, s := range att.Sentences {
		if len(s.UngroundedNumbers) > 0 {
			t.Errorf("sentence %q has ungrounded %v", s.Text, s.UngroundedNumbers)
		}
	}
}

func authorYearRunner(works map[string]*citedRef) *Runner {
	r := &Runner{}
	r.cfg.Style.CitationStyle = rules.CitationAuthorYear
	r.citations.byID = works
	r.citations.given = map[string]bool{}
	for id := range works {
		r.citations.given[id] = true
	}
	return r
}

func TestAuthorYearMergesRunsAndTellsTwinsApart(t *testing.T) {
	a := &citedRef{ref: refs.Reference{ID: "r000000000a"}, res: resolve.Resolution{Work: &resolve.Work{Authors: []string{"Zheng", "Chiang", "Stoica"}, Year: 2023, Title: "Judging"}}}
	b := &citedRef{ref: refs.Reference{ID: "r000000000b"}, res: resolve.Resolution{Work: &resolve.Work{Authors: []string{"Zheng", "Li", "Xu"}, Year: 2023, Title: "Chatbot"}}}
	c := &citedRef{ref: refs.Reference{ID: "r000000000c", FirstAuthor: "Smith", Raw: "Smith. Routing."}}
	r := authorYearRunner(map[string]*citedRef{"r000000000a": a, "r000000000b": b, "r000000000c": c})
	md := "One [r000000000b] [r000000000a]. Two [r000000000c]. Three [r000000000a]. Four [r000000000f]."
	body, used := r.renderCitations(md)
	if !strings.Contains(body, "One (Zheng et al., 2023a; Zheng et al., 2023b). Two (Smith, n.d.). Three (Zheng et al., 2023b). Four [r000000000f].") {
		t.Errorf("body:\n%s", body)
	}
	if len(used) != 3 || used[0] != c || used[1] != b || used[2] != a {
		t.Errorf("list order %v %v %v", used[0].label, used[1].label, used[2].label)
	}
	if !strings.Contains(body, "\n- Smith. Routing. (not checked)\n- Zheng, Li, Xu (2023). Chatbot.\n- Zheng, Chiang, Stoica (2023). Judging.") {
		t.Errorf("list:\n%s", body)
	}
	att := attribute(body, []claims.Record{{Claim: "x", SourceQuote: "x"}}, used)
	var got []string
	for _, c := range att.Citations {
		got = append(got, c.Marker+"="+c.Ref)
	}
	if strings.Join(got, " ") != "(Zheng et al., 2023a)=r000000000b (Zheng et al., 2023b)=r000000000a (Smith, n.d.)=r000000000c (Zheng et al., 2023b)=r000000000a" {
		t.Errorf("citations %q", got)
	}
}

func TestAuthorYearLeavesARefusedRunAndAnUncitedArticle(t *testing.T) {
	a := &citedRef{ref: refs.Reference{ID: "r000000000a", FirstAuthor: "Lu", Year: 2024, Raw: "Lu 2024."}}
	r := authorYearRunner(map[string]*citedRef{"r000000000a": a})
	if body, used := r.renderCitations("No citations here."); body != "No citations here." || used != nil {
		t.Errorf("%q %v", body, used)
	}
	body, _ := r.renderCitations("Mixed [r000000000a] [r000000000f].")
	if !strings.HasPrefix(body, "Mixed [r000000000a] [r000000000f].") {
		t.Errorf("a run with a refused marker was rendered: %q", body)
	}
}

func TestAuthorYearNames(t *testing.T) {
	cases := []struct {
		authors []string
		year    int
		want    string
	}{
		{nil, 2024, "Anonymous, 2024"},
		{[]string{" "}, 0, "Anonymous, n.d."},
		{[]string{"Lu"}, 2024, "Lu, 2024"},
		{[]string{"Lu", "Lange"}, 2024, "Lu and Lange, 2024"},
		{[]string{"Lu", "Lange", "Foerster"}, 2024, "Lu et al., 2024"},
	}
	for _, c := range cases {
		cr := &citedRef{res: resolve.Resolution{Work: &resolve.Work{Authors: c.authors, Year: c.year}}}
		if got := cr.authorYear(); got != c.want {
			t.Errorf("%v %d: %q, want %q", c.authors, c.year, got, c.want)
		}
	}
	twins := []*citedRef{}
	for range 3 {
		twins = append(twins, &citedRef{ref: refs.Reference{FirstAuthor: "Lu", Year: 2024}})
	}
	labelAuthorYear(twins)
	if twins[0].label != "Lu, 2024a" || twins[2].label != "Lu, 2024c" {
		t.Errorf("labels %q %q", twins[0].label, twins[2].label)
	}
}
