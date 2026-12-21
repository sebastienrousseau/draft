// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package claims

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
)

// ValueID names a data claim's value, so the writer can derive a number
// from it (see package data). It is a digest of the claim, which names the
// row, the column and the value, so two cells of one row, which share a
// quote, still have different IDs.
func ValueID(rec Record) string {
	sum := sha256.Sum256([]byte(Normalise(rec.Claim)))
	return "d" + hex.EncodeToString(sum[:])[:10]
}

// Value is the number a data claim states: the one number in its cell,
// with the cell's sign, thousands separators dropped. ok is false for a
// record that is not a data claim or whose cell does not hold exactly one
// number, which cannot be derived from.
func Value(rec Record) (value string, ok bool) {
	if rec.Kind != KindData {
		return "", false
	}
	i := strings.LastIndex(rec.Claim, " is ")
	if i == -1 {
		return "", false
	}
	cell := strings.TrimSuffix(rec.Claim[i+len(" is "):], ".")
	locs := numberPat.FindAllStringIndex(cell, -1)
	if len(locs) != 1 {
		return "", false
	}
	start, end := locs[0][0], locs[0][1]
	n := cell[start:end]
	if thousandsPat.MatchString(n) {
		n = strings.ReplaceAll(n, ",", "")
	}
	if strings.Contains(n, ",") {
		// A decimal comma, or a list: not a value to compute with.
		return "", false
	}
	if before := strings.TrimSpace(cell[:start]); strings.HasSuffix(before, "-") || strings.HasSuffix(before, "−") {
		n = "-" + n
	}
	return n, true
}

// LedgerValues is the value of every data claim in a JSON ledger, by
// ValueID: what the IDs in a recorded derivation named when the article was
// written. Only the JSON ledger records which claims are data; a text
// ledger is an error rather than an empty map, so a caller cannot mistake
// "not checked" for "nothing to check".
func LedgerValues(ledger []byte) (map[string]string, error) {
	var w wireLedger
	if err := json.Unmarshal(ledger, &w); err != nil {
		return nil, fmt.Errorf("ledger is not valid JSON: %w", err)
	}
	if w.Schema != LedgerSchema {
		return nil, fmt.Errorf("ledger schema %d, want %d", w.Schema, LedgerSchema)
	}
	values := map[string]string{}
	for _, wr := range w.Claims {
		rec := Record{Claim: wr.Claim, Kind: wr.Kind}
		if v, ok := Value(rec); ok {
			values[ValueID(rec)] = v
		}
	}
	return values, nil
}

// DataValues indexes the values of verified data records by their stable IDs.
// Callers must re-verify records before using this index as evidence.
func DataValues(records []Record) map[string]string {
	out := map[string]string{}
	for _, rec := range records {
		if value, ok := Value(rec); ok {
			out[ValueID(rec)] = value
		}
	}
	return out
}
