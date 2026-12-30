// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/sebastienrousseau/draft/internal/pdf"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// fakeBench lays out a benchmark of two categories, a with three PDFs and b
// with two, and a test file naming a PDF of each and one not in it.
func fakeBench(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	src := map[string]string{
		"a/one.pdf": "three-pages.pdf", "a/two.pdf": "table-page.pdf", "a/three.pdf": "two-column.pdf",
		"b/four.pdf": "table-page.pdf", "b/five.pdf": "three-pages.pdf",
	}
	for dst, from := range src {
		b, err := os.ReadFile(filepath.Join("..", "..", "internal", "pdf", "testdata", from))
		if err != nil {
			t.Fatal(err)
		}
		if err := writeFile(filepath.Join(dir, "pdfs", dst), string(b)); err != nil {
			t.Fatal(err)
		}
	}
	tests := ""
	for _, p := range []string{"a/one.pdf", "a/two.pdf", "a/three.pdf", "b/four.pdf", "b/five.pdf"} {
		tests += `{"pdf": "` + p + `", "id": "` + p + `_t", "type": "present", "text": "x"}` + "\n"
	}
	if err := writeFile(filepath.Join(dir, "mixed.jsonl"), tests+"not json\n"); err != nil {
		t.Fatal(err)
	}
	if err := writeFile(filepath.Join(dir, "other.jsonl"), `{"pdf": "c/none.pdf"}`+"\n"); err != nil {
		t.Fatal(err)
	}
	return dir
}

func pickTo(t *testing.T, bench string, n int) string {
	t.Helper()
	var out, errb strings.Builder
	if code := run(context.Background(), []string{"pick", "-bench", bench, "-n", strconv.Itoa(n)}, &out, &errb); code != 0 {
		t.Fatalf("pick: %s", errb.String())
	}
	path := filepath.Join(t.TempDir(), "subset.txt")
	if err := os.WriteFile(path, []byte(out.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestPickSharesTheSubsetAcrossCategories(t *testing.T) {
	bench := fakeBench(t)
	list, err := readSubset(pickTo(t, bench, 3))
	if err != nil {
		t.Fatal(err)
	}
	cats := map[string]int{}
	for _, e := range list {
		cats[strings.Split(e.pdf, "/")[0]]++
		if sum, _ := fileSHA256(filepath.Join(bench, "pdfs", e.pdf)); sum != e.sum {
			t.Errorf("%s pinned with the wrong digest", e.pdf)
		}
	}
	if cats["a"] != 2 || cats["b"] != 1 {
		t.Errorf("shares = %v, want a:2 b:1 (the remainder to the first)", cats)
	}
	if again, _ := readSubset(pickTo(t, bench, 3)); len(again) != 3 || again[0] != list[0] || again[2] != list[2] {
		t.Error("the same benchmark picked a different subset")
	}
	var errb strings.Builder
	if code := run(context.Background(), []string{"pick", "-bench", bench, "-n", "9"}, &strings.Builder{}, &errb); code != 1 || !strings.Contains(errb.String(), "fewer than its share") {
		t.Errorf("an oversized subset: %d %s", code, errb.String())
	}
}

func TestReadSubsetRefusesMalformedLists(t *testing.T) {
	sum := strings.Repeat("0", 64)
	for name, body := range map[string]string{
		"empty":       "",
		"no digest":   "a/one.pdf\n",
		"short":       "abc  a/one.pdf\n",
		"no category": sum + "  one.pdf\n",
		"escapes":     sum + "  ../one.pdf\n",
	} {
		path := filepath.Join(t.TempDir(), "s.txt")
		_ = os.WriteFile(path, []byte(body), 0o600)
		if _, err := readSubset(path); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	if _, err := readSubset(filepath.Join(t.TempDir(), "absent")); err == nil {
		t.Error("a missing list was accepted")
	}
}

// run lays the subset out for the scorer: its tests, its PDFs, a folder per
// reader, auto assembled, and a reader that fails leaves an empty reading
// and its reason rather than stopping the run.
func TestRunLaysOutEachReaderForTheScorer(t *testing.T) {
	for _, tool := range []string{"pdftotext", "pdftoppm"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip(tool + " not installed")
		}
	}
	t.Setenv("PATH", filepath.Dir(must(exec.LookPath("pdftotext"))))
	model := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{
			"message": map[string]string{"content": "---\nis_rotation_valid: true\n---\nread by the model"}, "finish_reason": "stop"}}})
	}))
	defer model.Close()
	bench := fakeBench(t)
	subset := pickTo(t, bench, 5)
	out := t.TempDir()
	args := []string{"run", "-bench", bench, "-subset", subset, "-out", out, "-ocr-url", model.URL, "-ocr-model", "m"}
	var errb strings.Builder
	if code := run(context.Background(), args, &strings.Builder{}, &errb); code != 0 {
		t.Fatalf("run: %s", errb.String())
	}
	tests := readText(t, filepath.Join(out, "mixed.jsonl"))
	if strings.Count(tests, "\n") != 5 || strings.Contains(tests, "not json") {
		t.Errorf("tests kept = %q", tests)
	}
	if _, err := os.Stat(filepath.Join(out, "other.jsonl")); err == nil {
		t.Error("a test file with no subset PDF was written")
	}
	if got := readText(t, outPath(out, "pdftotext", "a/one.pdf")); !strings.Contains(got, "first page") || strings.Contains(got, "\f") {
		t.Errorf("pdftotext reading = %q", got)
	}
	if got := readText(t, outPath(out, "olmocr", "a/one.pdf")); !strings.Contains(got, "read by the model") {
		t.Errorf("olmocr reading = %q", got)
	}
	if got := readText(t, outPath(out, "docling", "a/one.pdf")); got != "" {
		t.Errorf("docling is not on PATH, yet read %q", got)
	}
	timings := readText(t, filepath.Join(out, "timings.tsv"))
	if strings.Count(timings, "\n") != 15 || !strings.Contains(timings, "docling not found") {
		t.Errorf("timings = %q", timings)
	}
	auto := readText(t, filepath.Join(out, "auto.tsv"))
	if !strings.Contains(auto, "a/two.pdf\tolmocr") || !strings.Contains(auto, "a/one.pdf\tpdftotext") {
		t.Errorf("auto picks = %q", auto)
	}
	if got := readText(t, outPath(out, "auto", "a/two.pdf")); !strings.Contains(got, "read by the model") {
		t.Errorf("auto reading of the table page = %q", got)
	}
	// A second run reads nothing again.
	if code := run(context.Background(), args, &strings.Builder{}, &errb); code != 0 || strings.Count(readText(t, filepath.Join(out, "timings.tsv")), "\n") != 15 {
		t.Errorf("a resumed run read pages again: %s", errb.String())
	}
}

func TestRunRefusesAChangedPDF(t *testing.T) {
	bench := fakeBench(t)
	subset := pickTo(t, bench, 2)
	list, _ := readSubset(subset)
	if err := os.WriteFile(filepath.Join(bench, "pdfs", list[0].pdf), []byte("changed"), 0o600); err != nil {
		t.Fatal(err)
	}
	var errb strings.Builder
	code := run(context.Background(), []string{"run", "-bench", bench, "-subset", subset, "-out", t.TempDir()}, &strings.Builder{}, &errb)
	if code != 1 || !strings.Contains(errb.String(), "not the pinned file") {
		t.Errorf("a changed PDF: %d %s", code, errb.String())
	}
}

func TestABadCommandLineFails(t *testing.T) {
	for _, args := range [][]string{nil, {"pick", "-nope"}, {"bogus"}, {"run"}, {"run", "-bench", "b", "-subset", "absent", "-out", "o"}} {
		if code := run(context.Background(), args, &strings.Builder{}, &strings.Builder{}); code == 0 {
			t.Errorf("%q succeeded", args)
		}
	}
	if code := run(context.Background(), []string{"pick", "-bench", t.TempDir()}, &strings.Builder{}, &strings.Builder{}); code != 1 {
		t.Error("a benchmark with no pdfs folder was picked from")
	}
}

func readText(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func must(s string, err error) string {
	if err != nil {
		panic(err)
	}
	return s
}

// Outputs that cannot be written stop the run with the reason.
func TestRunReportsUnwritableOutput(t *testing.T) {
	bench := fakeBench(t)
	subset := pickTo(t, bench, 2)
	out := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(out, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	var errb strings.Builder
	if code := run(context.Background(), []string{"run", "-bench", bench, "-subset", subset, "-out", out}, &strings.Builder{}, &errb); code != 1 {
		t.Errorf("an output that is a file: %d %s", code, errb.String())
	}
	if err := assembleAuto(t.TempDir(), []entry{{pdf: "a/one.pdf"}}); err == nil {
		t.Error("auto was assembled with no pdftotext reading")
	}
	if err := appendLine(filepath.Join(out, "x.tsv"), "line"); err == nil {
		t.Error("a line was appended under a file")
	}
	if _, err := fileSHA256(filepath.Join(t.TempDir(), "absent")); err == nil {
		t.Error("a missing file has a digest")
	}
}

// A server that fails stops the run and records nothing for the page, so a
// resumed run reads it again instead of keeping an empty reading.
func TestRunStopsWhenTheOCRServerFails(t *testing.T) {
	for _, tool := range []string{"pdftotext", "pdftoppm"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip(tool + " not installed")
		}
	}
	down := httptest.NewServer(http.NotFoundHandler())
	down.Close()
	bench := fakeBench(t)
	subset := pickTo(t, bench, 2)
	out := t.TempDir()
	var errb strings.Builder
	args := []string{"run", "-bench", bench, "-subset", subset, "-out", out, "-ocr-url", down.URL, "-readers", "olmocr"}
	if code := run(context.Background(), args, &strings.Builder{}, &errb); code != 1 || !strings.Contains(errb.String(), "olmocr server") {
		t.Fatalf("code %d: %s", code, errb.String())
	}
	list, _ := readSubset(subset)
	if _, err := os.Stat(outPath(out, "olmocr", list[0].pdf)); err == nil {
		t.Error("a reading was recorded for a page the server never read")
	}
}

// -readers runs only the readers it names; without olmocr, auto is not
// assembled, and an unknown name is refused before anything runs.
func TestRunReadersFlag(t *testing.T) {
	if _, err := exec.LookPath("pdftotext"); err != nil {
		t.Skip("pdftotext not installed")
	}
	bench := fakeBench(t)
	subset := pickTo(t, bench, 2)
	out := t.TempDir()
	args := []string{"run", "-bench", bench, "-subset", subset, "-out", out, "-readers", "pdftotext"}
	if code := run(context.Background(), args, &strings.Builder{}, &strings.Builder{}); code != 0 {
		t.Fatal("pdftotext alone failed")
	}
	for _, absent := range []string{"olmocr", "docling", "auto"} {
		if _, err := os.Stat(filepath.Join(out, absent)); err == nil {
			t.Errorf("%s ran", absent)
		}
	}
	var errb strings.Builder
	args[len(args)-1] = "marker"
	if code := run(context.Background(), args, &strings.Builder{}, &errb); code != 1 || !strings.Contains(errb.String(), `"marker" is not one of`) {
		t.Errorf("an unknown reader: %d %s", code, errb.String())
	}
}

// A page that outlasts the reader's limit is that page's failure: the
// benchmark records it and goes on, where a dead server stops the run.
func TestOnlyADeadServerStopsTheRun(t *testing.T) {
	timeout := fmt.Errorf("%w: no answer on the first page: %w", pdf.ErrOCRServer, pdf.ErrPageTimeout)
	for err, want := range map[error]bool{
		nil: false, timeout: false, errors.New("no text"): false,
		fmt.Errorf("%w: connection refused", pdf.ErrOCRServer): true,
	} {
		if got := stopsRun(err); got != want {
			t.Errorf("stopsRun(%v) = %v, want %v", err, got, want)
		}
	}
}
