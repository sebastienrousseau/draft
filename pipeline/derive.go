// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/data"
	"github.com/sebastienrousseau/draft/provenance"
)

// deriveMarker is how the writer states a number it computes from two
// data values: [= sub d3f1a2b4c5 d9a2c1e0f7 = 7.9]. The marker, not a bare
// figure, is what lets the computation be checked.
var deriveMarker = regexp.MustCompile(`\[=\s*([a-z]+)\s+(d[0-9a-f]{10})\s+(d[0-9a-f]{10})\s*=\s*(-?[0-9]+(?:\.[0-9]+)?)\s*\]`)

// values maps each data value the writer was shown to the number it holds.
func values(records []claims.Record) map[string]string {
	out := map[string]string{}
	for _, rec := range records {
		if v, ok := claims.Value(rec); ok {
			out[claims.ValueID(rec)] = v
		}
	}
	return out
}

// resolveDerivations replaces each derive marker whose computation checks
// with its result, and returns the derivations, and an error for each that
// does not, whose marker is left for the rewrite to fix.
func resolveDerivations(md string, shown map[string]string) (string, []data.Derivation, []string) {
	var derived []data.Derivation
	var errs []string
	// The manifest attests computations, not where they appear, so a
	// figure the article repeats is recorded once.
	seen := map[data.Derivation]bool{}
	out := deriveMarker.ReplaceAllStringFunc(md, func(m string) string {
		g := deriveMarker.FindStringSubmatch(m)
		d := data.Derivation{Op: g[1], A: g[2], B: g[3], AValue: shown[g[2]], BValue: shown[g[3]], Result: g[4]}
		if err := checkDerivation(d); err != nil {
			errs = append(errs, err.Error())
			return m
		}
		if !seen[d] {
			seen[d] = true
			derived = append(derived, d)
		}
		return d.Result
	})
	return out, derived, errs
}

func checkDerivation(d data.Derivation) error {
	if d.AValue == "" {
		return unknownValue(d.A)
	}
	if d.BValue == "" {
		return unknownValue(d.B)
	}
	if err := data.Check(d); err != nil {
		return fmt.Errorf("a derived number is wrong: %v; correct the result or leave the number out", err)
	}
	return nil
}

func unknownValue(id string) error {
	return fmt.Errorf("the article derives a number from %s, which no CLAIM's VALUE gives", id)
}

// stripDerivations is the article without the markers resolveDerivations
// refused, as the prose checks read it: their hex digits are not numbers.
func stripDerivations(md string) string {
	return deriveMarker.ReplaceAllString(md, "")
}

// derivedNumbers are the results the article may state though no claim
// does, because each was recomputed from the values it names.
func derivedNumbers(derived []data.Derivation) []string {
	out := make([]string, len(derived))
	for i, d := range derived {
		out[i] = strings.TrimPrefix(d.Result, "-")
	}
	return out
}

// acceptDerived takes the article's recomputed numbers out of each
// sentence's ungrounded figures, and recounts the sentences left with one:
// a derived number is grounded in the values it was computed from.
func acceptDerived(att *provenance.Attribution, derived []data.Derivation) {
	if len(derived) == 0 {
		return
	}
	ok := map[string]bool{}
	for _, d := range derivedNumbers(derived) {
		for n := range claims.Numbers(d) {
			ok[n] = true
		}
	}
	att.SentencesWithUngroundedNumbers = 0
	for i := range att.Sentences {
		s := &att.Sentences[i]
		var kept []string
		for _, n := range s.UngroundedNumbers {
			if !ok[n] {
				kept = append(kept, n)
			}
		}
		s.UngroundedNumbers = kept
		if len(kept) > 0 {
			att.SentencesWithUngroundedNumbers++
		}
	}
}
