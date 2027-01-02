// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/prompt"
	"github.com/sebastienrousseau/draft/refs"
)

// refFieldBatch is how many entries one request reads.
const refFieldBatch = 40

// completeCited asks the extraction chain for the fields the fixed rules
// could not read from cited entries, before they are resolved, and keeps
// only those that are stretches of the entry. It runs only when the run
// resolves references, and a failure leaves the entries as they were.
func (r *Runner) completeCited(ctx context.Context) {
	var todo []*citedRef
	for _, cr := range r.citations.cited {
		if refs.Incomplete(cr.ref) {
			todo = append(todo, cr)
		}
	}
	if len(todo) == 0 {
		return
	}
	filled := 0
	for start := 0; start < len(todo); start += refFieldBatch {
		batch := todo[start:min(start+refFieldBatch, len(todo))]
		answer, err := r.askFields(ctx, batch)
		if err != nil {
			r.warn(fmt.Sprintf("could not read the fields of %d reference entr(ies): %v", len(batch), err))
			continue
		}
		filled += applyFields(batch, answer)
	}
	if filled > 0 {
		r.log(fmt.Sprintf("read %d missing reference field(s) with the model, each found in its entry", filled))
	}
}

func (r *Runner) askFields(ctx context.Context, batch []*citedRef) (string, error) {
	var b strings.Builder
	for _, cr := range batch {
		fmt.Fprintf(&b, "%s %s\n", cr.ref.ID, clipText(cr.ref.Raw, 600))
	}
	sum := sha256.Sum256([]byte("reffields\x00" + prompt.ReferenceFieldsVersion() + "\x00" + r.extractIdentity() + "\x00" + b.String()))
	key := hex.EncodeToString(sum[:])
	if r.cache != nil {
		if a, ok := r.cache.Get(key); ok {
			return a, nil
		}
	}
	res, err := r.generate(ctx, engine.Request{Kind: engine.KindExtract, Prompt: prompt.ReferenceFields(b.String()), Temperature: extractTemperature})
	if err != nil {
		return "", err
	}
	if r.cache != nil {
		_ = r.cache.Put(key, res.Text)
	}
	return res.Text, nil
}

// extractIdentity names the engine and model the extraction chain would
// answer with.
func (r *Runner) extractIdentity() string {
	e := r.chainFor(engine.KindExtract).active()
	if e == nil {
		return ""
	}
	return e.Name() + "\x00" + engine.ModelFor(r.cfg, e, engine.KindExtract)
}

// applyFields completes each entry of batch from the blocks of answer that
// name it, and returns how many fields it filled.
func applyFields(batch []*citedRef, answer string) int {
	byID := map[string]*citedRef{}
	for _, cr := range batch {
		byID[cr.ref.ID] = cr
	}
	filled := 0
	for _, block := range strings.Split(answer, "\n---") {
		f := blockFields(block)
		cr := byID[f["ID"]]
		if cr == nil {
			continue
		}
		before := cr.ref
		cr.ref = refs.Complete(cr.ref, f["AUTHOR"], f["TITLE"], f["YEAR"])
		filled += changed(before.FirstAuthor, cr.ref.FirstAuthor) + changed(before.Title, cr.ref.Title)
		if before.Year != cr.ref.Year {
			filled++
		}
	}
	return filled
}

// blockFields reads "KEY: value" lines.
func blockFields(block string) map[string]string {
	out := map[string]string{}
	for _, line := range strings.Split(block, "\n") {
		if k, v, ok := strings.Cut(strings.TrimSpace(line), ":"); ok {
			out[strings.ToUpper(strings.TrimSpace(k))] = strings.TrimSpace(v)
		}
	}
	return out
}

func changed(a, b string) int {
	if a != b {
		return 1
	}
	return 0
}
