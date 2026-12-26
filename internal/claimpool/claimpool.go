// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package claimpool keeps every extraction any run made of a section, so a
// run can draft from the claims every engine found rather than only its own.
//
// Two extractions of one paper find different verified claims: on
// 2605.22333v1 an online run found 340 distinct verified quotes and an
// offline run found 75 the online one missed (plan item P1.56). The pool
// holds each origin's raw answer, never a verified claim: the caller parses
// every pooled answer against today's section text with claims.Parse, so a
// pooled claim reaches a ledger only by passing the verbatim gate again,
// like a cached extraction or a resumed ledger.
//
// Data: one store entry per section, keyed by the section's text and the
// reader that produced it, holding a JSON list of {origin, text} sorted by
// origin, at most MaxOrigins long. An origin is "engine/model"; a newer
// answer from the same origin replaces the older one.
package claimpool

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"slices"
	"strings"

	"github.com/sebastienrousseau/draft/claims"
)

// MaxOrigins bounds one section's entry: each engine and model a user runs
// is one origin, and a section never needs more than a handful.
const MaxOrigins = 8

// Store is where the pool lives; extractcache.Cache is one.
type Store interface {
	Get(key string) (string, bool)
	Put(key, value string) error
}

// Entry is one origin's raw extraction of a section.
type Entry struct {
	Origin string `json:"origin"`
	Text   string `json:"text"`
}

// Key addresses a section's pool by its text and reader: the same text read
// another way is another section.
func Key(section, reader string) string {
	sum := sha256.Sum256([]byte("claimpool\x00v1\x00" + reader + "\x00" + section))
	return "pool-" + hex.EncodeToString(sum[:])
}

// Load returns a section's pooled answers, or nil when there are none. A
// damaged entry reads as empty: the pool only ever adds claims, so losing
// it costs recall, never grounding.
func Load(s Store, key string) []Entry {
	raw, ok := s.Get(key)
	if !ok {
		return nil
	}
	var entries []Entry
	if json.Unmarshal([]byte(raw), &entries) != nil {
		return nil
	}
	return entries
}

// Add records origin's answer for a section, replacing that origin's older
// answer. A section already holding MaxOrigins other origins keeps them.
func Add(s Store, key, origin, text string) error {
	entries := Load(s, key)
	replaced := false
	for i := range entries {
		if entries[i].Origin == origin {
			entries[i].Text = text
			replaced = true
		}
	}
	if !replaced && len(entries) < MaxOrigins {
		entries = append(entries, Entry{Origin: origin, Text: text})
	}
	// Origins are unique in an entry, so the order is total.
	slices.SortFunc(entries, func(a, b Entry) int { return strings.Compare(a.Origin, b.Origin) })
	// Marshalling a list of string pairs cannot fail.
	data, _ := json.Marshal(entries)
	return s.Put(key, string(data))
}

// Union returns own followed by each pooled record whose quote neither
// contains nor is contained in a quote already kept, and how many it added.
// Containment, not equality, because engines cut one sentence at different
// points; comparing normalised quotes ignores case and spacing.
func Union(own, pooled []claims.Record) ([]claims.Record, int) {
	out := append([]claims.Record(nil), own...)
	kept := make([]string, 0, len(own)+len(pooled))
	for _, r := range own {
		kept = append(kept, claims.Normalise(r.SourceQuote))
	}
	added := 0
	for _, r := range pooled {
		q := claims.Normalise(r.SourceQuote)
		if covered(q, kept) {
			continue
		}
		kept = append(kept, q)
		out = append(out, r)
		added++
	}
	return out, added
}

func covered(q string, kept []string) bool {
	for _, k := range kept {
		if strings.Contains(k, q) || strings.Contains(q, k) {
			return true
		}
	}
	return false
}
