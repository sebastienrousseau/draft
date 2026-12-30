// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package check

import (
	"context"
	"net/http"
	"os"
	"time"

	nativecheck "github.com/sebastienrousseau/draft/check"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/internal/extractcache"
	"github.com/sebastienrousseau/draft/internal/fetch"
	"github.com/sebastienrousseau/draft/prompt"
	"github.com/sebastienrousseau/draft/refs/resolve"
	"github.com/sebastienrousseau/draft/refs/support"
)

// LiveOptions uses the product's guarded, bounded and rate-limited lookups.
// Registry responses are cached for repeatability; source inputs have their
// own stronger content pins. Use a fresh response directory for a fresh audit.
// OPENALEX_API_KEY raises OpenAlex's daily allowance, as it does for draft.
func LiveOptions(dir string, client *http.Client) nativecheck.Options {
	if client == nil {
		client = fetch.Guarded()
	}
	cache := extractcache.Open(dir)
	f := func(interval time.Duration, header map[string]string) *resolve.Fetcher {
		return &resolve.Fetcher{Client: client, UserAgent: "draftbench/1", Header: header, Interval: interval, Cache: cache, Attempts: 2, Timeout: 20 * time.Second}
	}
	opts := nativecheck.Options{Supporter: VerbatimProposer{}}
	nativecheck.Online{Fetcher: f, Pages: f(time.Second, nil), OpenAlexKey: os.Getenv("OPENALEX_API_KEY")}.Ask(&opts)
	return opts
}

// EngineProposer uses one explicitly selected engine, with the same fenced
// support prompt as draft check. Failure never falls back to another backend.
type EngineProposer struct{ Engine engine.Engine }

// Support returns the proposal; the runner applies the product quote gate.
func (p EngineProposer) Support(ctx context.Context, claim string, passages []string) (string, error) {
	response, err := p.Engine.Generate(ctx, engine.Request{Kind: engine.KindEdit, Prompt: prompt.Support(claim, support.Join(passages)), Temperature: .1, NumPredict: 400})
	return response.Text, err
}
