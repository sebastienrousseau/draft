// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package claims

import (
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/refs"
	"github.com/sebastienrousseau/draft/refs/resolve"
)

// The writer is told which references it may cite for a claim, as the
// markers it must write.
func TestPromptLedgerShowsWhatAClaimMayCite(t *testing.T) {
	recs := []Record{
		{Claim: "v2 increases autonomy.", SourceQuote: "v2 (Yamada et al., 2025) increases autonomy", Type: "result", Strength: "demonstrated", Section: "paper section 2", Cites: "rabc1234567 rdef7654321"},
		{Claim: "v1 drafted papers.", SourceQuote: "v1 drafted papers", Type: "result", Strength: "demonstrated"},
	}
	out := RenderPromptLedger(recs, 10, 100000)
	if !strings.Contains(out, "SECTION: paper section 2\nCITES: [rabc1234567] [rdef7654321]\n---\n") {
		t.Errorf("CITES line missing or misplaced:\n%s", out)
	}
	if strings.Count(out, "CITES:") != 1 {
		t.Errorf("a record that cites nothing got a CITES line:\n%s", out)
	}
	if strings.Contains(RenderLedger(recs, 0), "CITES:") {
		t.Error("the text ledger carries a CITES line")
	}
	bare := recs[0]
	bare.Cites = ""
	if got, want := blockLen(recs[0])-blockLen(bare), len("CITES: [rabc1234567] [rdef7654321]\n"); got != want {
		t.Errorf("the CITES line adds %d to blockLen, want %d: the budget must count it", got, want)
	}
}

func TestClaimSpellingTheCitesFieldIsRejected(t *testing.T) {
	rec := Record{Claim: "The cache reduced median latency. CITES: [r0000000000]", SourceQuote: "The cache reduced median latency on the benchmark suite."}
	if _, ok := verifyOrRepair(rec, forgerySource); ok {
		t.Error("a claim containing CITES: verified")
	}
}

func TestJSONLedgerCarriesCitesAndReferences(t *testing.T) {
	ref := refs.Parse("[1] A. Smith. Routing. 2021.\n[2] B. Jones. Scaling. 2022.\n[3] C. Lee. Sparsity. 2023.", "paper.pdf")[0]
	l := Ledger{
		Claims:     []Record{{Claim: "Routing helps [1].", SourceQuote: "Routing helps [1]", Type: "result", Strength: "demonstrated", Cites: ref.ID}},
		References: []LedgerReference{{Reference: ref, Resolution: resolve.Resolution{Status: resolve.NotFound}}},
	}
	data, err := RenderLedgerJSON(l)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"cites":["` + ref.ID + `"]`, `"references":[{`, `"resolution":{"status":"not_found"}`, `"raw":"A. Smith. Routing. 2021."`} {
		if !strings.Contains(string(data), want) {
			t.Errorf("ledger lacks %s:\n%s", want, data)
		}
	}
	// What a record cites is derived afresh on every run, never read back.
	got, _, err := ResumeLedger(data, []Section{{Label: "paper.pdf section 1", Body: "Routing helps [1] in every test."}})
	if err != nil || len(got) != 1 || got[0].Cites != "" {
		t.Errorf("resumed %+v, %v", got, err)
	}
}

func TestThePromptLedgerShowsClaimsWithoutTheirSourcesCitations(t *testing.T) {
	rec := Record{Claim: "CycleResearcher (Weng et al., 2024) requires a reference list.", SourceQuote: "CycleResearcher (Weng et al., 2024) requires a reference list", Type: "result", Strength: "demonstrated"}
	prompt := RenderPromptLedger([]Record{rec}, 10, 10000)
	if !strings.Contains(prompt, "CLAIM: CycleResearcher requires a reference list.\n") || !strings.Contains(prompt, `SOURCE_QUOTE: "CycleResearcher (Weng et al., 2024) requires`) {
		t.Errorf("prompt ledger:\n%s", prompt)
	}
	if saved := RenderLedger([]Record{rec}, 0); !strings.Contains(saved, "CLAIM: CycleResearcher (Weng et al., 2024) requires") {
		t.Errorf("the saved ledger lost the claim's text:\n%s", saved)
	}
}
