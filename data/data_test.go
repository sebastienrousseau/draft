// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package data

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestARaggedRecordIsAnError(t *testing.T) {
	got, err := ParseCSV([]byte("\xef\xbb\xbfmodel,accuracy,\"notes, long\"\nbase,0.10,\"two\nlines\"\nours,0.82,\n"), ',')
	want := Table{Columns: []string{"model", "accuracy", "notes, long"}, Rows: [][]string{{"base", "0.10", "two\nlines"}, {"ours", "0.82", ""}}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, %v", got, err)
	}
	tsv, err := ParseCSV([]byte("a\tb\nx\t1\n"), '\t')
	if err != nil || tsv.Rows[0][1] != "1" {
		t.Fatalf("tsv %#v, %v", tsv, err)
	}
	if _, err := ParseCSV([]byte("a,b\n1,2,3\n"), ','); err == nil {
		t.Error("a ragged record must be an error, not a shifted row")
	}
	for _, in := range []string{"", "a,b\n"} {
		if _, err := ParseCSV([]byte(in), ','); !errors.Is(err, ErrEmpty) {
			t.Errorf("%q: err = %v, want ErrEmpty", in, err)
		}
	}
}

func TestParseJSONArrayOfObjects(t *testing.T) {
	got, err := ParseJSON([]byte(`[{"model":"base","acc":0.10,"f1":1e2},{"model":"ours","extra":{"a":[1, 2]},"acc":null,"ok":true}]`))
	want := Table{
		Columns: []string{"model", "acc", "f1", "extra", "ok"},
		Rows:    [][]string{{"base", "0.10", "1e2", "", ""}, {"ours", "", "", `{"a":[1,2]}`, "true"}},
	}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, %v", got, err)
	}
}

func TestParseJSONArrayOfArrays(t *testing.T) {
	got, err := ParseJSON([]byte(`[["model","acc"],["base",0.5],["short"]]`))
	want := Table{Columns: []string{"model", "acc"}, Rows: [][]string{{"base", "0.5"}, {"short", ""}}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, %v", got, err)
	}
	if _, err := ParseJSON([]byte(`[["a"],["x",1]]`)); err == nil || !strings.Contains(err.Error(), "row 1 has 2 cells and the header 1") {
		t.Errorf("a row wider than its header: err = %v", err)
	}
	if _, err := ParseJSON([]byte(`[["a"],{"x":1}]`)); !errors.Is(err, ErrShape) {
		t.Errorf("an object among arrays: err = %v", err)
	}
}

func TestParseJSONObjectOfObjects(t *testing.T) {
	got, err := ParseJSON([]byte("\xef\xbb\xbf" + `{"ours":{"acc":0.82},"base":{"acc":0.10,"f1":0.3}}`))
	want := Table{Columns: []string{"key", "acc", "f1"}, Rows: [][]string{{"ours", "0.82", ""}, {"base", "0.10", "0.3"}}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, %v", got, err)
	}
}

func TestParseJSONRefusals(t *testing.T) {
	cases := map[string]error{
		`[1,2]`:        ErrShape,
		`{"a":1}`:      ErrShape,
		`"text"`:       ErrShape,
		`[]`:           ErrEmpty,
		`{}`:           ErrEmpty,
		`[["header"]]`: ErrEmpty,
	}
	for in, want := range cases {
		if _, err := ParseJSON([]byte(in)); !errors.Is(err, want) {
			t.Errorf("%s: err = %v, want %v", in, err, want)
		}
	}
	for _, in := range []string{`{"a":`, `[{"a":1}] trailing`, ``} {
		if _, err := ParseJSON([]byte(in)); err == nil || !strings.Contains(err.Error(), "not valid JSON") {
			t.Errorf("%q: err = %v", in, err)
		}
	}
}

func TestRowsBecomeAMarkdownTable(t *testing.T) {
	tab := Table{Columns: []string{"model", "a|b"}, Rows: [][]string{{"base  one", "1\n2"}}}
	want := "| model | a¦b |\n| --- | --- |\n| base one | 1 2 |"
	if got := tab.Markdown(); got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
	if got := (Table{Columns: []string{"a"}}).Markdown(); got != "" {
		t.Fatalf("no rows renders nothing, got %q", got)
	}
}

func TestMarkdownBlocksStayUnderTheBudgetEachWithAHeader(t *testing.T) {
	tab := Table{Columns: []string{"model", "score"}}
	for i := range 500 {
		tab.Rows = append(tab.Rows, []string{fmt.Sprintf("model-%03d", i), fmt.Sprintf("0.%03d", i)})
	}
	long := strings.Repeat("x", blockChars+10)
	tab.Rows = append(tab.Rows, []string{long, "9.9"}, []string{"after", "1.5"})
	blocks := strings.Split(tab.Markdown(), "\n\n")
	if len(blocks) < 6 {
		t.Fatalf("%d blocks", len(blocks))
	}
	rows := 0
	for i, b := range blocks {
		lines := strings.Split(b, "\n")
		if lines[0] != "| model | score |" || lines[1] != "| --- | --- |" {
			t.Fatalf("block %d opens %q", i, lines[0])
		}
		if len(b)+1 > blockChars && !strings.Contains(b, long) {
			t.Fatalf("block %d is %d chars", i, len(b))
		}
		rows += len(lines) - 2
	}
	if rows != len(tab.Rows) {
		t.Fatalf("rendered %d rows of %d", rows, len(tab.Rows))
	}
	// The over-long row sits alone, and the next row starts a new block.
	for _, b := range blocks {
		if strings.Contains(b, long) && strings.Count(b, "\n") != 2 {
			t.Fatalf("the long row shares its block:\n%.200s", b)
		}
	}
}

func TestAnUnknownDataFormatIsAnError(t *testing.T) {
	for _, c := range []struct{ ext, in, want string }{
		{".csv", "a,b\nx,1\n", "| a | b |\n| --- | --- |\n| x | 1 |"},
		{".tsv", "a\tb\nx\t1\n", "| a | b |\n| --- | --- |\n| x | 1 |"},
		{".json", `[{"a":"x","b":1}]`, "| a | b |\n| --- | --- |\n| x | 1 |"},
	} {
		got, err := Render(c.ext, []byte(c.in))
		if err != nil || got != c.want {
			t.Errorf("%s: %q, %v", c.ext, got, err)
		}
	}
	if _, err := Render(".xlsx", nil); err == nil {
		t.Error("an unknown format must be an error")
	}
	if _, err := Render(".csv", []byte("a\n")); !errors.Is(err, ErrEmpty) {
		t.Errorf("err = %v", err)
	}
}

func TestIsDataExt(t *testing.T) {
	for ext, want := range map[string]bool{".csv": true, ".tsv": true, ".json": true, ".pdf": false, ".CSV": false, "": false} {
		if IsDataExt(ext) != want {
			t.Errorf("IsDataExt(%q) != %v", ext, want)
		}
	}
}

func FuzzCSV(f *testing.F) {
	f.Add([]byte("model,acc\nbase,0.1\nours,0.82\n"))
	f.Add([]byte("a|b,c\n\"x\ny\",1\n"))
	f.Add([]byte("\xef\xbb\xbf,\n,\n"))
	f.Fuzz(func(t *testing.T, b []byte) {
		tab, err := ParseCSV(b, ',')
		if err != nil {
			return
		}
		md := tab.Markdown()
		for i, block := range strings.Split(md, "\n\n") {
			lines := strings.Split(block, "\n")
			if len(lines) < 3 || !strings.HasPrefix(lines[1], "| ---") {
				t.Fatalf("block %d has no header and separator:\n%q", i, block)
			}
			for _, l := range lines {
				if strings.Count(l, "|") != len(tab.Columns)+1 {
					t.Fatalf("line %q does not have %d cells", l, len(tab.Columns))
				}
			}
		}
	})
}
