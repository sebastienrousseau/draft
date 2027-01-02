// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pdf

import (
	"context"
	"strings"
	"testing"
)

func TestAFlattenedTableNeedsAModel(t *testing.T) {
	table := "Model\nAccuracy\nRouter\n0.82\nBaseline\n0.74\nOracle\n0.91\nRandom\n0.25\n" +
		"Seed 1\n0.80\nSeed 2\n0.83\nSeed 3\n0.81\nMean\n0.81\n"
	prose := strings.Repeat("The router reached an accuracy of 0.82 on the first page.\n", 20)
	cases := []struct {
		name string
		page string
		want bool
	}{
		{"prose", prose, false},
		{"no text layer", " \n\n ", true},
		{"a flattened table", table, true},
		{"a table in a long page of prose", prose + prose + table, false},
		{"seven numbers are not yet a table", "1\n2\n3\n4\n5\n6\n7\n", false},
		{"eight are", "1\n2\n3\n4\n5\n6\n7\n8\n", true},
		{"formulae", prose + strings.Repeat("∑ α ≤ β → ∫ ±\n", 4), true},
		{"a stray symbol", prose + "α\n", false},
		{"mathematical italic letters", prose + strings.Repeat("𝑥𝑦𝑧\n", 10), true},
	}
	for _, c := range cases {
		if got := NeedsVLM(c.page); got != c.want {
			t.Errorf("%s: NeedsVLM = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestIsNumberCell(t *testing.T) {
	for line, want := range map[string]bool{
		"0.82": true, "-1,204": true, "12.5%": true, "0.81 ± 0.02": true, "(3)": true, "−4": true,
		"": false, "%": false, "Seed 1": false, "0.82x": false, "v2": false,
	} {
		if got := isNumberCell(line); got != want {
			t.Errorf("isNumberCell(%q) = %v, want %v", line, got, want)
		}
	}
}

// auto sends the model the table page and only that page; the prose page
// keeps pdftotext's text, and the pages keep their numbers.
func TestAutoReadsOnlyTheTablePageWithOlmOCR(t *testing.T) {
	needPoppler(t)
	f := newFakeOCR(t, func(int, ocrRequest) (string, string) {
		return answer("<table><tr><th>Model</th><th>Accuracy</th></tr><tr><td>Router</td><td>0.82</td></tr></table>"), "stop"
	})
	text, err := ExtractReader(context.Background(), "testdata/table-page.pdf", ReaderAuto, f.server())
	if err != nil {
		t.Fatal(err)
	}
	if n := len(f.requests()); n != 1 {
		t.Fatalf("%d pages sent to the model, want 1", n)
	}
	pages := strings.Split(text, "\f")
	if len(pages) != 2 || !strings.Contains(pages[0], "first page") || !strings.Contains(pages[1], "| Router | 0.82 |") {
		t.Fatalf("pages = %q", pages)
	}
}

// A document pdftotext reads well never reaches the model: no request is
// made, so auto needs no server for it.
func TestAutoLeavesProseToPdftotext(t *testing.T) {
	needPoppler(t)
	text, err := ExtractReader(context.Background(), "testdata/three-pages.pdf", ReaderAuto, OCRServer{URL: "http://127.0.0.1:1/v1"})
	if err != nil {
		t.Fatal(err)
	}
	plain, err := ExtractWith(context.Background(), "testdata/three-pages.pdf", ReaderPDFToText)
	if err != nil || text != plain {
		t.Errorf("auto = %q, pdftotext = %q (%v)", text, plain, err)
	}
}

// A scan has no text for pdftotext: auto sends its page to the model.
func TestAutoReadsAScanWithOlmOCR(t *testing.T) {
	needPoppler(t)
	f := newFakeOCR(t, func(int, ocrRequest) (string, string) { return answer("Scanned text, value 5."), "stop" })
	text, err := ExtractReader(context.Background(), "testdata/no-text-layer.pdf", ReaderAuto, f.server())
	if err != nil || text != "Scanned text, value 5." {
		t.Errorf("got %q, %v", text, err)
	}
	if _, err := ExtractReader(context.Background(), "testdata/no-text-layer.pdf", ReaderAuto,
		OCRServer{URL: newFakeOCR(t, func(int, ocrRequest) (string, string) { return "garbled", "stop" }).srv.URL + "/v1"}); err != ErrNoTextLayer {
		t.Errorf("a scan the model cannot read either: %v, want ErrNoTextLayer", err)
	}
}
