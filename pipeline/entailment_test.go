// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/engine"
)

func TestOverstatedClaimRaisesEntailmentWarning(t *testing.T) {
	labeled := []struct {
		rec      claims.Record
		overstat bool
	}{
		// Overstated / unsupported pairs (10 positives).
		{claims.Record{Claim: "Adaptive batching proves lower tail latency.", SourceQuote: "Adaptive batching may reduce tail latency.", Strength: "demonstrated"}, true},
		{claims.Record{Claim: "The filter eliminates false alarms.", SourceQuote: "Preliminary runs suggest the filter could curb false alarms.", Strength: "demonstrated"}, true},
		{claims.Record{Claim: "Every language benefits from the tokenizer.", SourceQuote: "For English, the tokenizer reduced fertility.", Strength: "demonstrated"}, true},
		{claims.Record{Claim: "Router-S outperforms across all topologies.", SourceQuote: "Under nominal conditions, Router-S improved throughput.", Strength: "suggested"}, true},
		{claims.Record{Claim: "Servers enforce authentication.", SourceQuote: "Servers do not enforce authentication."}, true},
		{claims.Record{Claim: "The kernel never drops packets.", SourceQuote: "The kernel may drop packets under load."}, true},
		{claims.Record{Claim: "Caching guarantees linear scaling.", SourceQuote: "Caching appears to help scaling.", Strength: "demonstrated"}, true},
		{claims.Record{Claim: "All benchmarks showed gains.", SourceQuote: "On this benchmark, gains reached 4%."}, true},
		{claims.Record{Claim: "Compression causes zero loss.", SourceQuote: "Compression might avoid loss.", Strength: "demonstrated"}, true},
		{claims.Record{Claim: "Long-claim-" + strings.Repeat("x", 90) + " proves speed.", SourceQuote: "It could help speed.", Strength: "demonstrated"}, true},
		// Faithful / supported pairs (10 negatives).
		{claims.Record{Claim: "Router-S reduced latency by 42%.", SourceQuote: "Router-S reduced latency by 42%.", Strength: "demonstrated"}, false},
		{claims.Record{Claim: "Adaptive batching may reduce tail latency.", SourceQuote: "Adaptive batching may reduce tail latency under bursty load.", Strength: "suggested"}, false},
		{claims.Record{Claim: "Servers do not enforce authentication.", SourceQuote: "Remote servers do not enforce authentication.", Strength: "demonstrated"}, false},
		{claims.Record{Claim: "For English, fertility fell by 12%.", SourceQuote: "For English, tokenizer fertility fell by 12%.", Strength: "demonstrated"}, false},
		{claims.Record{Claim: "Throughput rose by 18% on four shards.", SourceQuote: "Throughput rose by 18% across four shards.", Strength: "demonstrated"}, false},
		{claims.Record{Claim: "Preliminary runs suggest lower jitter.", SourceQuote: "Preliminary runs suggest lower tail jitter.", Strength: "preliminary"}, false},
		{claims.Record{Claim: "Under nominal conditions, latency was 1.02 s.", SourceQuote: "Under nominal conditions, mean latency was 1.02 s.", Strength: "demonstrated"}, false},
		{claims.Record{Claim: "All five seeds converged in the run.", SourceQuote: "All five seeds converged in the run.", Strength: "demonstrated"}, false},
		{claims.Record{Claim: "Memory stayed below 2.6 GiB.", SourceQuote: "Peak memory stayed below 2.6 GiB.", Strength: "demonstrated"}, false},
		{claims.Record{Claim: "", SourceQuote: ""}, false},
	}

	tp, fp := 0, 0
	for _, tc := range labeled {
		warned := EntailmentWarning(tc.rec) != ""
		if warned && tc.overstat {
			tp++
		} else if warned && !tc.overstat {
			fp++
			t.Errorf("false positive warning on faithful claim %q", tc.rec.Claim)
		} else if !warned && tc.overstat {
			t.Errorf("missed overstated claim %q from %q", tc.rec.Claim, tc.rec.SourceQuote)
		}
	}
	precision := float64(tp) / float64(max(1, tp+fp))
	if precision < 0.95 {
		t.Fatalf("entailment precision = %.2f, want >= 0.95", precision)
	}

	// Runner integration: disabled by default, warns when Entailment == "local" without dropping records.
	cfg := testConfig(t)
	events := make(chan Event, 16)
	r := NewRunner(cfg, nil, events)
	recs := []claims.Record{labeled[0].rec}
	r.checkLocalEntailment(recs)
	if len(events) != 0 {
		t.Error("disabled entailment emitted an event")
	}

	cfg.Entailment = config.EntailmentLocal
	r2 := NewRunner(cfg, nil, events)
	r2.checkLocalEntailment(recs)
	if len(events) != 1 || len(recs) != 1 {
		t.Errorf("local entailment events=%d recs=%d, want 1 warning and 1 untouched claim", len(events), len(recs))
	}
}

// The check runs where claims are gathered, not only when a test calls it
// (F145).
func TestARunWarnsOfAnOverstatedClaim(t *testing.T) {
	const quote = "The method may reduce errors on the test set"
	src := filepath.Join(t.TempDir(), "source.txt")
	if err := os.WriteFile(src, []byte(source+" "+quote+"."), 0o644); err != nil {
		t.Fatal(err)
	}
	eng := okEngine("fake")
	eng.extractResponse = extractionResponse + "\nCLAIM: The method always reduces errors on the test set\nSOURCE_QUOTE: \"" + quote + "\"\nTYPE: result\nSTRENGTH: demonstrated\n---"
	for _, mode := range []string{"", config.EntailmentLocal} {
		cfg := testConfig(t)
		cfg.Entailment = mode
		_, _, logs := drain(t, cfg, []engine.Engine{eng}, Job{Sources: []string{src}})
		if got := strings.Contains(strings.Join(logs, "\n"), "always reduces errors"); got != (mode != "") {
			t.Errorf("entailment %q: warned %v\n%s", mode, got, strings.Join(logs, "\n"))
		}
	}
}
