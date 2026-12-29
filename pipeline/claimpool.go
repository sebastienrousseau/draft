// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"fmt"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/internal/claimpool"
	"github.com/sebastienrousseau/draft/internal/pdf"
)

// pool is where the run keeps and finds every extraction of a section, or
// nil with caching off or --no-pool. It lives in the extraction cache.
func (r *Runner) pool() claimpool.Store {
	if r.cache == nil || r.cfg.NoPool {
		return nil
	}
	return r.cache
}

// origin names the engine and model behind an extraction, as
// "engine/model"; a session engine's unset model reads "session default".
func (r *Runner) origin(e engine.Engine) string {
	return e.Name() + "/" + engine.ModelFor(r.cfg, e, engine.KindExtract)
}

// remember records which engine served a section's extraction this run, and
// adds its answer to the section's pool. Parallel workers call it, one
// section each.
func (r *Runner) remember(body string, e engine.Engine, text string) {
	key := claimpool.Key(body, r.cfg.Reader)
	origin := r.origin(e)
	r.poolMu.Lock()
	if r.sectionOrigins == nil {
		r.sectionOrigins = map[string]string{}
	}
	r.sectionOrigins[key] = origin
	r.poolMu.Unlock()
	if s := r.pool(); s != nil {
		if err := claimpool.Add(s, key, origin, text); err != nil {
			r.warn("could not add the extraction to the claim pool: " + err.Error())
		}
	}
}

// pooledRecords is own plus every claim another origin's pooled answer
// verifies in sec, each parsed against today's text: a pooled answer is
// re-verified, never trusted. It returns how many claims the pool added.
func (r *Runner) pooledRecords(sec pdf.Section, own []claims.Record) ([]claims.Record, int) {
	key := claimpool.Key(sec.Body, r.cfg.Reader)
	r.poolMu.Lock()
	mine := r.sectionOrigins[key]
	r.poolMu.Unlock()
	for i := range own {
		own[i].Origin = mine
	}
	s := r.pool()
	if s == nil {
		return own, 0
	}
	var pooled []claims.Record
	for _, entry := range claimpool.Load(s, key) {
		if entry.Origin == mine {
			continue
		}
		recs, _ := claims.Parse(entry.Text, sec.Body)
		recs = withSection(recs, sec)
		for i := range recs {
			recs[i].Origin = entry.Origin
		}
		pooled = append(pooled, recs...)
	}
	return claimpool.Union(own, pooled)
}

// logPooled says what the pool added, once per run.
func (r *Runner) logPooled(added int) {
	if added > 0 {
		r.log(fmt.Sprintf("added %d verified claim(s) earlier runs found (claim pool; --no-pool to skip)", added))
	}
}
