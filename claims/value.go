// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package claims

import (
	"crypto/sha256"
	"encoding/hex"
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
	if i < 0 {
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
