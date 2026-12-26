// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package journal keeps a run's finished writing steps, so a run stopped by
// Ctrl+C, a closed lid, a failed call or the memory guard can carry on with
// --resume instead of writing every section again (plan item P1.53).
//
// Extraction already survives an interruption: each section's answer is
// cached by content. Writing was held only in memory, and on an 8 GB laptop
// it is 7 to 20 minutes of a run. The journal records each writing call's
// answer under a digest of what it asked; a resumed run that asks the same
// thing gets the recorded answer instead of a model call.
//
// An answer from the journal is never trusted on its own account. It goes
// through the same post-processing, validation and retries as a fresh one,
// and the claims the article may cite come from the re-verified ledger, not
// from here. A tampered entry can only produce an article the rules reject
// or one written from other words; it cannot add a fact the ledger lacks.
//
// Data: one store entry per run, keyed by the writer and the sources'
// digests, holding {"version":1,"steps":{<step key>:{text,truncated}}}.
// Each step key is a SHA-256 of the call's kind, token cap, temperature and
// prompt without its fence nonces. In memory, prior holds what an earlier
// run recorded (each entry answers once) and steps what the journal will
// hold, which is written whole after every step.
package journal

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"sync"
)

// version is the format's; an entry of another version reads as empty.
const version = 1

// Store is where a journal lives; extractcache.Cache is one.
type Store interface {
	Get(key string) (string, bool)
	Put(key, value string) error
	Remove(key string) error
}

// Step is one writing call's answer.
type Step struct {
	Text      string `json:"text"`
	Truncated bool   `json:"truncated,omitempty"`
}

type file struct {
	Version int             `json:"version"`
	Steps   map[string]Step `json:"steps"`
}

// Journal is one run's record. A nil *Journal records nothing and finds
// nothing, so a run without a cache needs no branch at each call.
type Journal struct {
	store Store
	key   string

	mu    sync.Mutex
	prior map[string]Step
	steps map[string]Step
}

// Key addresses a run by the writer ("engine/model") and the SHA-256
// digests of its sources, in any order: the same sources written by the
// same model are the same run.
func Key(writer string, sources []string) string {
	sorted := slices.Sorted(slices.Values(sources))
	sum := sha256.Sum256([]byte("journal\x00v1\x00" + writer + "\x00" + strings.Join(sorted, "\x00")))
	return hex.EncodeToString(sum[:])
}

// StepKey addresses one call by everything that shapes its answer. prompt
// must already be without its fence nonces (prompt.Stable).
func StepKey(kind, numPredict int, temperature float64, prompt string) string {
	sum := sha256.Sum256(fmt.Appendf(nil, "%d\x00%d\x00%g\x00%s", kind, numPredict, temperature, prompt))
	return hex.EncodeToString(sum[:])
}

// Open starts the journal for the run at key. With resume it holds what an
// earlier run of key recorded; without, it starts empty and replaces that
// record at its first step. A nil store gives a nil journal.
func Open(s Store, key string, resume bool) *Journal {
	if s == nil {
		return nil
	}
	j := &Journal{store: s, key: key, steps: map[string]Step{}}
	if resume {
		if raw, ok := s.Get(key); ok {
			j.prior = Parse(raw)
		}
	}
	return j
}

// Parse reads a stored journal's steps. A damaged entry, or one of another
// version, reads as empty: losing the journal costs time, never grounding.
func Parse(raw string) map[string]Step {
	var f file
	if json.Unmarshal([]byte(raw), &f) != nil || f.Version != version {
		return nil
	}
	return f.Steps
}

// Lookup returns the step an earlier run recorded under step, once: a
// prompt asked twice in one run (a retry that got the same draft back) is
// asked of the model the second time, as it was when the step was recorded.
func (j *Journal) Lookup(step string) (Step, bool) {
	if j == nil {
		return Step{}, false
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	st, ok := j.prior[step]
	if ok {
		delete(j.prior, step)
		j.steps[step] = st
	}
	return st, ok
}

// Record adds a finished step and writes the journal.
func (j *Journal) Record(step string, st Step) error {
	if j == nil {
		return nil
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	j.steps[step] = st
	// Marshalling strings and booleans cannot fail.
	data, _ := json.Marshal(file{Version: version, Steps: j.steps})
	return j.store.Put(j.key, string(data))
}

// Discard removes the run's journal: the run saved its article, or the
// rules rejected it, and replaying either would only repeat it.
func (j *Journal) Discard() error {
	if j == nil {
		return nil
	}
	return j.store.Remove(j.key)
}
