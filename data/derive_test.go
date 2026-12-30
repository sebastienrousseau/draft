// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package data

import (
	"strings"
	"testing"
)

func TestDeriveRefusesAWrongResult(t *testing.T) {
	// The plan's case: cells giving 7.9 cannot be stated as 8.0.
	d := Derivation{Op: "sub", A: "da", B: "db", AValue: "82.1", BValue: "74.2", Result: "8.0"}
	err := Check(d)
	if err == nil || !strings.Contains(err.Error(), "= 7.9, not 8.0 (from 82.1 and 74.2)") {
		t.Fatalf("err = %v", err)
	}
	d.Result = "7.9"
	if err := Check(d); err != nil {
		t.Fatal(err)
	}
}

func TestEachOperationIsChecked(t *testing.T) {
	ok := []Derivation{
		{Op: "sub", AValue: "0.82", BValue: "0.74", Result: "0.08"},
		{Op: "sub", AValue: "0.74", BValue: "0.82", Result: "-0.08"},
		{Op: "add", AValue: "1.5", BValue: "-0.25", Result: "1.25"},
		{Op: "ratio", AValue: "3", BValue: "2", Result: "1.5"},
		{Op: "ratio", AValue: "1", BValue: "3", Result: "0.333"},
		{Op: "pct", AValue: "120", BValue: "100", Result: "20"},
		{Op: "pct", AValue: "90", BValue: "120", Result: "-25.0"},
		// Halves round away from zero, exactly: 0.125 is not 0.12499...
		{Op: "add", AValue: "0.1", BValue: "0.025", Result: "0.13"},
		{Op: "sub", AValue: "0", BValue: "0.125", Result: "-0.13"},
		// Rounding to fewer decimals is the writer's choice and checks.
		{Op: "sub", AValue: "82.14", BValue: "74.2", Result: "8"},
	}
	for _, d := range ok {
		if err := Check(d); err != nil {
			t.Errorf("%+v: %v", d, err)
		}
	}
	bad := map[string]Derivation{
		"wrong result":       {Op: "add", AValue: "1", BValue: "2", Result: "4"},
		"too precise":        {Op: "ratio", AValue: "1", BValue: "3", Result: "0.3334"},
		"value not a number": {Op: "add", AValue: "n/a", BValue: "2", Result: "2"},
		"b not a number":     {Op: "add", AValue: "1", BValue: "", Result: "1"},
		"divides by zero":    {Op: "ratio", AValue: "1", BValue: "0", Result: "0"},
		"pct of zero":        {Op: "pct", AValue: "1", BValue: "0.0", Result: "0"},
		"unknown op":         {Op: "mul", AValue: "1", BValue: "2", Result: "2"},
		"result format":      {Op: "add", AValue: "1", BValue: "2", Result: "3."},
		"result word":        {Op: "add", AValue: "1", BValue: "2", Result: "three"},
		"result fraction":    {Op: "add", AValue: "1", BValue: "2", Result: ".3"},
		"result exponent":    {Op: "add", AValue: "1", BValue: "2", Result: "3e0"},
	}
	for name, d := range bad {
		if err := Check(d); err == nil {
			t.Errorf("%s: %+v checked", name, d)
		}
	}
}

func TestCheckErrorsNameTheDerivation(t *testing.T) {
	for _, d := range []Derivation{
		{Op: "add", A: "dA", B: "dB", AValue: "x", BValue: "1", Result: "1"},
		{Op: "ratio", A: "dA", B: "dB", AValue: "1", BValue: "0", Result: "1"},
		{Op: "add", A: "dA", B: "dB", AValue: "1", BValue: "1", Result: "two"},
	} {
		if err := Check(d); err == nil || !strings.HasPrefix(err.Error(), d.Op+" dA dB: ") {
			t.Errorf("%+v: err = %v", d, err)
		}
	}
}

func TestOpsAreTheOnesCheckKnows(t *testing.T) {
	for _, op := range Ops {
		if err := Check(Derivation{Op: op, AValue: "2", BValue: "1", Result: "0"}); err != nil && strings.Contains(err.Error(), "unknown operation") {
			t.Errorf("%s is listed but unknown", op)
		}
	}
}
