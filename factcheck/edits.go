// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package factcheck validates bounded corrections against fresh verified
// evidence. Quote and number checks establish traceability, not entailment.
package factcheck

import (
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/data"
)

// Edit is a model's proposal. Every field is untrusted until Apply succeeds.
type Edit struct {
	Old           string `json:"old"`
	New           string `json:"new"`
	Category      string `json:"category"`
	SourceSupport string `json:"source_support"`
}

// Change records the original byte offset as well as the validated proposal.
// Offsets refer to the unmodified input, so overlapping edits cannot hide one
// another and the audit log can reconstruct the transformation.
type Change struct {
	Edit
	Offset int `json:"offset"`
}

// Parse requires exactly one JSON array, at most one MiB and 64 proposals.
// Unknown fields, extra values and null are errors, never a no-op verdict.
func Parse(text string) ([]Edit, error) {
	if len(text) > 1<<20 {
		return nil, fmt.Errorf("fact-check response exceeds one MiB")
	}
	if strings.TrimSpace(text) == "null" {
		return nil, fmt.Errorf("expected an edit array, not null")
	}
	d := json.NewDecoder(strings.NewReader(text))
	d.DisallowUnknownFields()
	var edits []Edit
	if err := d.Decode(&edits); err != nil {
		return nil, err
	}
	if err := d.Decode(new(any)); err != io.EOF {
		return nil, fmt.Errorf("expected one edit array")
	}
	if len(edits) > 64 {
		return nil, fmt.Errorf("fact-check response exceeds 64 edits")
	}
	return edits, nil
}

// Apply accepts only fresh, re-verified records supplied by the reader/claim
// gate. It rejects the whole edit set on any invalid, ambiguous or overlapping
// proposal and returns the original body unchanged. Existing numbers may
// remain; an introduced number needs its support quote or a derivation whose
// operands match the current verified data values and whose arithmetic checks.
func Apply(body string, edits []Edit, records []claims.Record, derived []data.Derivation) (string, []Change, error) {
	if len(edits) > 64 {
		return body, nil, fmt.Errorf("at most 64 corrections are allowed")
	}
	allowed, err := derivationNumbers(records, derived)
	if err != nil {
		return body, nil, err
	}
	changes := make([]Change, 0, len(edits))
	for i, edit := range edits {
		change, err := planChange(body, edit, records, allowed)
		if err != nil {
			return body, nil, fmt.Errorf("edit %d: %w", i+1, err)
		}
		changes = append(changes, change)
	}
	slices.SortFunc(changes, func(a, b Change) int { return a.Offset - b.Offset })
	if err := nonoverlapping(changes); err != nil {
		return body, nil, err
	}
	out := body
	for i := len(changes) - 1; i >= 0; i-- {
		c := changes[i]
		out = out[:c.Offset] + c.New + out[c.Offset+len(c.Old):]
	}
	return out, changes, nil
}

func planChange(body string, edit Edit, records []claims.Record, allowed map[string]bool) (Change, error) {
	if err := editShape(edit); err != nil {
		return Change{}, err
	}
	at := strings.Index(body, edit.Old)
	if at < 0 || at != strings.LastIndex(body, edit.Old) {
		return Change{}, fmt.Errorf("old text must occur exactly once")
	}
	if !supported(edit.SourceSupport, records) {
		return Change{}, fmt.Errorf("support does not occur in a fresh verified quote")
	}
	if err := introducedNumbers(edit, allowed); err != nil {
		return Change{}, err
	}
	return Change{Edit: edit, Offset: at}, nil
}

func editShape(e Edit) error {
	if e.Old == "" || e.Old == e.New || strings.TrimSpace(e.Category) == "" || strings.TrimSpace(e.SourceSupport) == "" {
		return fmt.Errorf("old text, a changed replacement, category and support are required")
	}
	for _, s := range []string{e.Old, e.New, e.Category, e.SourceSupport} {
		if len(s) > 16384 || !utf8.ValidString(s) {
			return fmt.Errorf("correction fields must be valid UTF-8 within 16384 bytes")
		}
	}
	return nil
}

func supported(quote string, records []claims.Record) bool {
	for _, rec := range records {
		if rec.Kind == claims.KindData && quote == rec.SourceQuote {
			return true
		}
		probe := claims.Record{Claim: quote, SourceQuote: quote}
		if ok, _ := claims.Verify(probe, rec.SourceQuote); ok {
			return true
		}
	}
	return false
}

func introducedNumbers(e Edit, derived map[string]bool) error {
	old, quote := claims.Numbers(e.Old), claims.Numbers(e.SourceSupport)
	for n := range claims.Numbers(e.New) {
		if !old[n] && !quote[n] && !derived[n] {
			return fmt.Errorf("introduced number %s is absent from the support and checked derivations", n)
		}
	}
	return nil
}

func nonoverlapping(changes []Change) error {
	for i := 1; i < len(changes); i++ {
		if changes[i-1].Offset+len(changes[i-1].Old) > changes[i].Offset {
			return fmt.Errorf("corrections overlap")
		}
	}
	return nil
}

func derivationNumbers(records []claims.Record, derived []data.Derivation) (map[string]bool, error) {
	values := claims.DataValues(records)
	allowed := map[string]bool{}
	for _, d := range derived {
		if err := currentDerivation(d, values); err != nil {
			return nil, err
		}
		for n := range claims.Numbers(d.Result) {
			allowed[n] = true
		}
	}
	return allowed, nil
}

func currentDerivation(d data.Derivation, values map[string]string) error {
	if values[d.A] == "" || values[d.B] == "" || values[d.A] != d.AValue || values[d.B] != d.BValue {
		return fmt.Errorf("derivation operands do not match current verified values")
	}
	return data.Check(d)
}
