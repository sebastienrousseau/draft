// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package check

import (
	"context"
	"net/http"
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
func LiveOptions(dir string, client *http.Client) nativecheck.Options {
	if client == nil {
		client = fetch.Guarded()
	}
	cache := extractcache.Open(dir)
	f := func(interval time.Duration) *resolve.Fetcher {
		return &resolve.Fetcher{Client: client, UserAgent: "draftbench/1", Interval: interval, Cache: cache, Attempts: 2, Timeout: 20 * time.Second}
	}
	doi := f(time.Second)
	crossref := &resolve.Crossref{Fetcher: f(time.Second)}
	return nativecheck.Options{Lookups: []resolve.Lookup{&resolve.ArXiv{Fetcher: f(3 * time.Second)}, crossref, &resolve.OpenAlex{Fetcher: f(200 * time.Millisecond)}}, DOIExists: func(ctx context.Context, d string) (bool, error) { return doi.DOIExists(ctx, "", d) }, MissingFrom: crossref.MissingFrom, Supporter: VerbatimProposer{}}
}

// EngineProposer uses one explicitly selected engine, with the same fenced
// support prompt as draft check. Failure never falls back to another backend.
type EngineProposer struct{ Engine engine.Engine }

// Support returns the proposal; the runner applies the product quote gate.
func (p EngineProposer) Support(ctx context.Context, claim string, passages []string) (string, error) {
	response, err := p.Engine.Generate(ctx, engine.Request{Kind: engine.KindEdit, Prompt: prompt.Support(claim, support.Join(passages)), Temperature: .1, NumPredict: 400})
	return response.Text, err
}
