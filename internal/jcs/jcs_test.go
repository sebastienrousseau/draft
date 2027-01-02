// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package jcs

import (
	"math"
	"strings"
	"testing"
)

// The vectors below are from RFC 8785: section 3.2.2.3 (numbers), section
// 3.2.3 (property sorting by UTF-16 code units) and Appendix B.
func TestNumbersSerialiseAsECMAScriptDoes(t *testing.T) {
	cases := map[float64]string{
		0:                       "0",
		math.Copysign(0, -1):    "0",
		1:                       "1",
		-1:                      "-1",
		100:                     "100",
		1e20:                    "100000000000000000000",
		1e21:                    "1e+21",
		1e-6:                    "0.000001",
		1e-7:                    "1e-7",
		0.1:                     "0.1",
		4.5:                     "4.5",
		333333333.3333333:       "333333333.3333333",
		9007199254740992:        "9007199254740992",
		295147905179352830000:   "295147905179352830000",
		1.7976931348623157e308:  "1.7976931348623157e+308",
		5e-324:                  "5e-324",
		-1.0000000000000002e-10: "-1.0000000000000002e-10",
		123456789012345680000:   "123456789012345680000",
		2e-3:                    "0.002",
		0.000001234:             "0.000001234",
		1.5e300:                 "1.5e+300",
	}
	for in, want := range cases {
		got, err := number(in)
		if err != nil {
			t.Fatalf("number(%v): %v", in, err)
		}
		if got != want {
			t.Errorf("number(%v) = %q, want %q", in, got, want)
		}
	}
}

func TestNonFiniteNumbersAreRejected(t *testing.T) {
	for _, f := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		if _, err := number(f); err == nil {
			t.Errorf("number(%v) accepted a value JSON cannot hold", f)
		}
	}
}

func TestStringsEscapeOnlyWhatJSONRequires(t *testing.T) {
	in := "€$\x0f\nA'B\"\\\\\"/<>&\u2028\b\t\f\r\x01"
	want := `"€$\u000f\nA'B\"\\\\\"/<>&` + " " + `\b\t\f\r\u0001"`
	var b strings.Builder
	writeString(&b, in)
	if b.String() != want {
		t.Errorf("got  %s\nwant %s", b.String(), want)
	}
}

func TestKeysSortByUTF16CodeUnits(t *testing.T) {
	// U+1F600 encodes as the surrogate pair D83D DE00, which sorts before
	// U+FB33 (FB33) by code unit though after it by code point and by UTF-8.
	got, err := Canonicalize(map[string]int{"דּ": 1, "\U0001F600": 2, "a": 3, "é": 4, "B": 5})
	if err != nil {
		t.Fatal(err)
	}
	want := `{"B":5,"a":3,"é":4,"😀":2,"דּ":1}`
	if string(got) != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

func TestCanonicalizeIsStableAndCompact(t *testing.T) {
	type inner struct {
		Z string `json:"z"`
		A []any  `json:"a"`
	}
	v := struct {
		Name  string  `json:"name"`
		Inner inner   `json:"inner"`
		Null  *string `json:"null"`
		Flag  bool    `json:"flag"`
		Off   bool    `json:"off"`
		N     int     `json:"n"`
	}{Name: "x<y>&z", Inner: inner{Z: "last", A: []any{1, "two", 3.5, nil, true}}, Flag: true, N: 42}
	got, err := Canonicalize(v)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"flag":true,"inner":{"a":[1,"two",3.5,null,true],"z":"last"},"n":42,"name":"x<y>&z","null":null,"off":false}`
	if string(got) != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
	again, err := Canonicalize(v)
	if err != nil || string(again) != string(got) {
		t.Errorf("second run differs: %s, %v", again, err)
	}
}

func TestCanonicalizeReportsUnmarshalableValues(t *testing.T) {
	if _, err := Canonicalize(map[string]any{"f": func() {}}); err == nil {
		t.Error("a func value was accepted")
	}
	if _, err := Canonicalize(math.Inf(1)); err == nil {
		t.Error("an infinite value was accepted")
	}
}

func TestEmptyContainersStayEmpty(t *testing.T) {
	got, err := Canonicalize(map[string]any{"a": []any{}, "o": map[string]any{}})
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != `{"a":[],"o":{}}` {
		t.Errorf("got %s", got)
	}
}

func TestLargeIntegersKeepTheirFloat64Value(t *testing.T) {
	// JCS works on IEEE-754 doubles: an integer beyond 2^53 is first
	// rounded to the nearest double, as JSON.parse would round it.
	got, err := Canonicalize(map[string]any{"n": uint64(18446744073709551615)})
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != `{"n":18446744073709552000}` {
		t.Errorf("got %s", got)
	}
}

func FuzzCanonicalizeIsIdempotent(f *testing.F) {
	for _, s := range []string{`{"b":1,"a":[2,3]}`, `" "`, `[1e21,1e-7,-0]`, `{"😀":1,"דּ":2}`} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		first, err := CanonicalizeJSON([]byte(s))
		if err != nil {
			return
		}
		second, err := CanonicalizeJSON(first)
		if err != nil {
			t.Fatalf("canonical output %s does not reparse: %v", first, err)
		}
		if string(first) != string(second) {
			t.Fatalf("not idempotent:\n%s\n%s", first, second)
		}
	})
}

func TestCanonicalizeJSONRejectsWhatIsNotOneJSONValue(t *testing.T) {
	for _, in := range []string{``, `{`, `{"a":1} {"b":2}`, `[1,]`} {
		if got, err := CanonicalizeJSON([]byte(in)); err == nil {
			t.Errorf("CanonicalizeJSON(%q) = %s, want an error", in, got)
		}
	}
}

func TestOutOfRangeNumbersAreRejectedWherePresent(t *testing.T) {
	// 1e400 is valid JSON but no double holds it; the error must surface
	// from inside arrays and objects, not only at the top level.
	for _, in := range []string{`1e400`, `[1,1e400]`, `{"a":{"b":-1e400}}`} {
		if got, err := CanonicalizeJSON([]byte(in)); err == nil {
			t.Errorf("CanonicalizeJSON(%s) = %s, want an error", in, got)
		}
	}
}
