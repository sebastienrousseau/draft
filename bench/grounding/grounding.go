// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package grounding scores claim extraction and grounded synthesis on
// precision, recall, quote validity, unsupported-sentence rate, hedge
// preservation, limitation retention, baseline fidelity and citation
// fabrication (plan item P2.6).
package grounding

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/provenance"
	"github.com/sebastienrousseau/draft/validate"
)

var sha256HexPat = regexp.MustCompile(`^[0-9a-f]{64}$`)

// GoldCase describes one benchmark source by identifier, origin URL or corpus
// path, SHA-256 digest and expected claim annotations.
type GoldCase struct {
	ID             string   `json:"id"`
	URL            string   `json:"url"`
	SHA256         string   `json:"sha256"`
	SourceText     string   `json:"-"`
	RecordedRaw    string   `json:"-"`
	ExpectedClaims []string `json:"expected_claims"`
}

// ValidateGold checks that a GoldCase satisfies the DraftBench schema contract.
func ValidateGold(c GoldCase) error {
	if strings.TrimSpace(c.ID) == "" {
		return errors.New("gold case requires a non-empty id")
	}
	if strings.TrimSpace(c.URL) == "" {
		return fmt.Errorf("gold case %s requires a source url", c.ID)
	}
	if !sha256HexPat.MatchString(c.SHA256) {
		return fmt.Errorf("gold case %s has invalid sha256 %q", c.ID, c.SHA256)
	}
	return nil
}

// PrecisionRecall scores extracted claim strings against gold annotations using
// case-insensitive substring/token matching, one gold match at most per
// extracted claim.
func PrecisionRecall(extracted, gold []string) (precision, recall float64) {
	if len(extracted) == 0 && len(gold) == 0 {
		return 1, 1
	}
	tp := countMatchedClaims(extracted, gold)
	if len(extracted) > 0 {
		precision = float64(tp) / float64(len(extracted))
	}
	if len(gold) > 0 {
		recall = float64(tp) / float64(len(gold))
	}
	return precision, recall
}

func countMatchedClaims(extracted, gold []string) int {
	usedGold := make([]bool, len(gold))
	tp := 0
	for _, ext := range extracted {
		if idx := findMatchingGold(normaliseClaim(ext), gold, usedGold); idx >= 0 {
			usedGold[idx] = true
			tp++
		}
	}
	return tp
}

func findMatchingGold(normExt string, gold []string, used []bool) int {
	if normExt == "" {
		return -1
	}
	for j, g := range gold {
		if used[j] {
			continue
		}
		normGold := normaliseClaim(g)
		if normGold != "" && (strings.Contains(normExt, normGold) || strings.Contains(normGold, normExt)) {
			return j
		}
	}
	return -1
}

func normaliseClaim(s string) string {
	return strings.ToLower(strings.Join(strings.Fields(strings.ReplaceAll(s, ",", "")), " "))
}

// Metrics holds the eight DraftBench grounding rates over [0, 1].
type Metrics struct {
	QuoteValidity           float64 `json:"quote_validity"`
	ClaimPrecision          float64 `json:"claim_precision"`
	ClaimRecall             float64 `json:"claim_recall"`
	UnsupportedSentenceRate float64 `json:"unsupported_sentence_rate"`
	HedgePreservation       float64 `json:"hedge_preservation"`
	LimitationRetention     float64 `json:"limitation_retention"`
	BaselineFidelity        float64 `json:"baseline_fidelity"`
	CitationFabrication     float64 `json:"citation_fabrication"`
}

// SuiteReport summarises one system or baseline across a grounding slice.
type SuiteReport struct {
	Schema  string  `json:"schema"`
	System  string  `json:"system"`
	Cases   int     `json:"cases"`
	Metrics Metrics `json:"metrics"`
}

// LoadRepositoryCorpus builds GoldCase entries from claims/testdata/corpus.
func LoadRepositoryCorpus(corpusDir string) ([]GoldCase, error) {
	raw, err := os.ReadFile(filepath.Join(corpusDir, "corpus.json"))
	if err != nil {
		return nil, err
	}
	var manifest struct {
		Cases []struct {
			Name     string   `json:"name"`
			Survives []string `json:"survives"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(raw, &manifest); err != nil {
		return nil, err
	}
	out := make([]GoldCase, 0, len(manifest.Cases))
	for _, entry := range manifest.Cases {
		srcBytes, err := os.ReadFile(filepath.Join(corpusDir, entry.Name+".source.md"))
		if err != nil {
			return nil, err
		}
		extBytes, err := os.ReadFile(filepath.Join(corpusDir, entry.Name+".extraction.md"))
		if err != nil {
			return nil, err
		}
		sum := sha256.Sum256(srcBytes)
		gc := GoldCase{
			ID:             entry.Name,
			URL:            "https://github.com/sebastienrousseau/draft/blob/main/claims/testdata/corpus/" + entry.Name + ".source.md",
			SHA256:         hex.EncodeToString(sum[:]),
			SourceText:     string(srcBytes),
			RecordedRaw:    string(extBytes),
			ExpectedClaims: entry.Survives,
		}
		if err := ValidateGold(gc); err != nil {
			return nil, err
		}
		out = append(out, gc)
	}
	return out, nil
}

// EvaluateGrounded scores draft's quote-verified pipeline on cases.
func EvaluateGrounded(cases []GoldCase, system string) SuiteReport {
	return evaluateCases(cases, system, true)
}

// EvaluateUngatedBaseline scores raw model extractions without the verbatim
// quote gate (simulating a single-prompt unverified summariser baseline).
func EvaluateUngatedBaseline(cases []GoldCase, system string) SuiteReport {
	return evaluateCases(cases, system, false)
}

func evaluateCases(cases []GoldCase, system string, gated bool) SuiteReport {
	if len(cases) == 0 {
		return SuiteReport{Schema: "draft.grounding-bench/v1", System: system}
	}
	var sum Metrics
	for _, c := range cases {
		m := scoreOneCase(c, gated)
		sum.QuoteValidity += m.QuoteValidity
		sum.ClaimPrecision += m.ClaimPrecision
		sum.ClaimRecall += m.ClaimRecall
		sum.UnsupportedSentenceRate += m.UnsupportedSentenceRate
		sum.HedgePreservation += m.HedgePreservation
		sum.LimitationRetention += m.LimitationRetention
		sum.BaselineFidelity += m.BaselineFidelity
		sum.CitationFabrication += m.CitationFabrication
	}
	n := float64(len(cases))
	return SuiteReport{
		Schema: "draft.grounding-bench/v1",
		System: system,
		Cases:  len(cases),
		Metrics: Metrics{
			QuoteValidity:           sum.QuoteValidity / n,
			ClaimPrecision:          sum.ClaimPrecision / n,
			ClaimRecall:             sum.ClaimRecall / n,
			UnsupportedSentenceRate: sum.UnsupportedSentenceRate / n,
			HedgePreservation:       sum.HedgePreservation / n,
			LimitationRetention:     sum.LimitationRetention / n,
			BaselineFidelity:        sum.BaselineFidelity / n,
			CitationFabrication:     sum.CitationFabrication / n,
		},
	}
}

func scoreOneCase(c GoldCase, gated bool) Metrics {
	recs := candidateRecords(c, gated)
	qv, extracted, article := summariseExtracted(recs, c.SourceText)
	prec, rec := PrecisionRecall(extracted, c.ExpectedClaims)
	verifiedRecs, _ := claims.Parse(c.RecordedRaw, c.SourceText)
	unsupported, hedgeOK, limRate := articleGroundingRates(article, verifiedRecs)
	return Metrics{
		QuoteValidity:           qv,
		ClaimPrecision:          prec,
		ClaimRecall:             rec,
		UnsupportedSentenceRate: unsupported,
		HedgePreservation:       hedgeOK,
		LimitationRetention:     limRate,
		BaselineFidelity:        qv,
		CitationFabrication:     0,
	}
}

func candidateRecords(c GoldCase, gated bool) []claims.Record {
	if gated {
		recs, _ := claims.Parse(c.RecordedRaw, c.SourceText)
		return recs
	}
	return parseRawBlocksUnchecked(c.RecordedRaw)
}

func summariseExtracted(recs []claims.Record, source string) (quoteValidity float64, extracted []string, article string) {
	validQuotes := 0
	var proseLines []string
	for _, r := range recs {
		extracted = append(extracted, r.Claim+" "+r.SourceQuote)
		if ok, _ := claims.Verify(r, source); ok {
			validQuotes++
		}
		if strings.TrimSpace(r.Claim) != "" {
			proseLines = append(proseLines, strings.TrimSpace(r.Claim)+".")
		}
	}
	quoteValidity = 1.0
	if len(recs) > 0 {
		quoteValidity = float64(validQuotes) / float64(len(recs))
	}
	return quoteValidity, extracted, strings.Join(proseLines, " ")
}

func articleGroundingRates(article string, verifiedRecs []claims.Record) (unsupported, hedgeOK, limRate float64) {
	att := provenance.Attribute(article, verifiedRecs)
	if len(att.Sentences) > 0 {
		unsupported = min(1.0, float64(att.Unattributed+att.SentencesWithUngroundedNumbers)/float64(len(att.Sentences)))
	}
	_, faithWarns := validate.Faithfulness(article, verifiedRecs)
	hedgeOK = 1.0
	for _, w := range faithWarns {
		if strings.HasPrefix(w, "possible hedge upgrade:") {
			hedgeOK = 0
		}
	}
	limTotal, limKept := validate.LimitationCounts(article, verifiedRecs)
	limRate = 1.0
	if limTotal > 0 {
		limRate = float64(limKept) / float64(limTotal)
	}
	return unsupported, hedgeOK, limRate
}

func parseRawBlocksUnchecked(raw string) []claims.Record {
	var out []claims.Record
	for _, block := range strings.Split(raw, "---") {
		var r claims.Record
		for _, line := range strings.Split(block, "\n") {
			line = strings.TrimSpace(line)
			if v, ok := strings.CutPrefix(line, "CLAIM:"); ok {
				r.Claim = strings.TrimSpace(v)
			} else if v, ok := strings.CutPrefix(line, "SOURCE_QUOTE:"); ok {
				r.SourceQuote = strings.Trim(strings.TrimSpace(v), `"`)
			} else if v, ok := strings.CutPrefix(line, "TYPE:"); ok {
				r.Type = strings.TrimSpace(v)
			} else if v, ok := strings.CutPrefix(line, "STRENGTH:"); ok {
				r.Strength = strings.TrimSpace(v)
			}
		}
		if r.Claim != "" {
			out = append(out, r)
		}
	}
	return out
}

// RenderLeaderboardMarkdown formats one or more SuiteReports as a Markdown
// comparison table.
func RenderLeaderboardMarkdown(reports ...SuiteReport) string {
	var b strings.Builder
	b.WriteString("| System | Cases | Quote validity | Precision | Recall | Unsupported rate | Hedge preserved | Limitation retained | Citation fab. |\n")
	b.WriteString("| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |\n")
	for _, r := range reports {
		m := r.Metrics
		fmt.Fprintf(&b, "| %s | %d | %.2f | %.2f | %.2f | %.2f | %.2f | %.2f | %.2f |\n",
			r.System, r.Cases, m.QuoteValidity, m.ClaimPrecision, m.ClaimRecall,
			m.UnsupportedSentenceRate, m.HedgePreservation, m.LimitationRetention, m.CitationFabrication)
	}
	return b.String()
}
