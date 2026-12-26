// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"testing"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/internal/claimpool"
	"github.com/sebastienrousseau/draft/internal/extractcache"
	"github.com/sebastienrousseau/draft/internal/pdf"
)

func claimText(quote string) string {
	return "CLAIM: " + quote + "\nSOURCE_QUOTE: \"" + quote + "\"\nTYPE: result\nSTRENGTH: demonstrated\n---\n"
}

const poolBody = "The system reached 12 pages per second in testing. Latency fell by a third after the change. Memory use stayed flat."

func poolRun(t *testing.T, cfg config.Config, eng engine.Engine) []claims.Record {
	t.Helper()
	r := NewRunner(cfg, []engine.Engine{eng}, nil)
	recs, _, err := r.extractClaims(context.Background(), Job{}, []pdf.Section{{Label: "a", Body: poolBody}}, t.TempDir(), r.chainFor(engine.KindExtract))
	if err != nil {
		t.Fatal(err)
	}
	return recs
}

func byQuote(recs []claims.Record) map[string]string {
	out := map[string]string{}
	for _, r := range recs {
		out[r.SourceQuote] = r.Origin
	}
	return out
}

// P1.56: a run drafts from every claim any engine found in a section, each
// re-verified against today's text, without duplicates, naming its origin.
func TestPoolUnionIsReverified(t *testing.T) {
	cfg := config.Config{HomeDir: t.TempDir(), CacheDir: t.TempDir(), OllamaModel: "qwen3.5:4b"}
	offline := &countingEngine{name: "offline", out: claimText("Latency fell by a third after the change") + claimText("reached 12 pages per second")}
	online := &countingEngine{name: "online", out: claimText("The system reached 12 pages per second in testing")}

	poolRun(t, cfg, offline)
	// Tamper with the pool: a pooled answer is not trusted because a run
	// wrote it, so a quote the section does not contain must not survive.
	store := extractcache.Open(cfg.CacheDir)
	if err := claimpool.Add(store, claimpool.Key(poolBody, cfg.Reader), "forged/x", claimText("Throughput doubled overnight")); err != nil {
		t.Fatal(err)
	}

	got := byQuote(poolRun(t, cfg, online))
	if len(got) != 2 {
		t.Fatalf("records %v, want the online claim and the offline-only one", got)
	}
	if got["The system reached 12 pages per second in testing"] != "online/session default" ||
		got["Latency fell by a third after the change"] != "offline/session default" {
		t.Errorf("origins %v", got)
	}
	if _, ok := got["Throughput doubled overnight"]; ok {
		t.Error("a pooled quote the section does not contain reached the ledger")
	}

	cfg.NoPool = true
	if got := byQuote(poolRun(t, cfg, online)); len(got) != 1 {
		t.Errorf("--no-pool: records %v, want only the run's own", got)
	}
}
