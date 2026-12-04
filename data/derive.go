// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package data

import (
	"fmt"
	"math/big"
	"strings"
)

// Derivation is a number the article computes from two data values rather
// than reads from one: the writer declares it, and Check recomputes it, so
// a derived figure is never taken on the model's word.
type Derivation struct {
	Op     string `json:"op"` // sub, add, ratio or pct
	A      string `json:"a"`  // value IDs (claims.ValueID)
	B      string `json:"b"`
	AValue string `json:"a_value"`
	BValue string `json:"b_value"`
	// Result is the number as the article states it; its decimals are the
	// precision it is checked to.
	Result string `json:"result"`
}

// Ops a derivation may use. pct is the percentage change from B to A.
var Ops = []string{"sub", "add", "ratio", "pct"}

// Check recomputes d exactly, in rational arithmetic, rounds it to the
// decimals Result is written with (halves away from zero), and reports
// any difference. Binary floating point would decide a halfway case such
// as 0.125 by representation error; a rational does not.
func Check(d Derivation) error {
	a, okA := new(big.Rat).SetString(d.AValue)
	b, okB := new(big.Rat).SetString(d.BValue)
	if !okA || !okB {
		return fmt.Errorf("%s %s %s: a value is not a number", d.Op, d.A, d.B)
	}
	got, err := compute(d.Op, a, b)
	if err != nil {
		return fmt.Errorf("%s %s %s: %w", d.Op, d.A, d.B, err)
	}
	decimals, ok := decimalsOf(d.Result)
	if !ok {
		return fmt.Errorf("%s %s %s: result %q is not a decimal number", d.Op, d.A, d.B, d.Result)
	}
	if want := got.FloatString(decimals); want != d.Result {
		return fmt.Errorf("%s %s %s = %s, not %s (from %s and %s)", d.Op, d.A, d.B, want, d.Result, d.AValue, d.BValue)
	}
	return nil
}

func compute(op string, a, b *big.Rat) (*big.Rat, error) {
	r := new(big.Rat)
	switch op {
	case "sub":
		return r.Sub(a, b), nil
	case "add":
		return r.Add(a, b), nil
	}
	if op != "ratio" && op != "pct" {
		return nil, fmt.Errorf("unknown operation %q", op)
	}
	if b.Sign() == 0 {
		return nil, fmt.Errorf("divides by zero")
	}
	if op == "ratio" {
		return r.Quo(a, b), nil
	}
	r.Quo(r.Sub(a, b), b)
	return r.Mul(r, big.NewRat(100, 1)), nil
}

// decimalsOf is the number of digits after the point in s, when s is a
// plain decimal number: an optional minus, digits, and an optional point
// followed by digits.
func decimalsOf(s string) (int, bool) {
	body := strings.TrimPrefix(s, "-")
	whole, frac, hasPoint := strings.Cut(body, ".")
	if !digits(whole) || (hasPoint && !digits(frac)) {
		return 0, false
	}
	return len(frac), true
}

func digits(s string) bool {
	if s == "" {
		return false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}
