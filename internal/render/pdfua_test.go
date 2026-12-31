// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package render

import (
	"bytes"
	"compress/zlib"
	"encoding/hex"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/provenance"
)

// object is the body of object id.
func object(t *testing.T, pdf []byte, id string) string {
	t.Helper()
	m := regexp.MustCompile(`(?s)\n` + id + ` 0 obj\n(.*?)\nendobj\n`).FindSubmatch(pdf)
	if m == nil {
		t.Fatalf("no object %s", id)
	}
	return string(m[1])
}

// refs are the object numbers in the first list called key in s.
func refs(s, key string) []string {
	m := regexp.MustCompile(key + ` \[?([^\]]*)`).FindStringSubmatch(s)
	if m == nil {
		return nil
	}
	var out []string
	for _, r := range regexp.MustCompile(`(\d+) 0 R`).FindAllStringSubmatch(m[1], -1) {
		out = append(out, r[1])
	}
	return out
}

func inflated(t *testing.T, stream string) string {
	t.Helper()
	_, data, _ := strings.Cut(stream, "stream\n")
	r, err := zlib.NewReader(strings.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

// contents are the pages of pdf, as drawn.
func contents(t *testing.T, pdf []byte) []string {
	t.Helper()
	var out []string
	for _, id := range refs(string(pdf), "/Type /Pages /Kids") {
		out = append(out, inflated(t, object(t, pdf, refs(object(t, pdf, id), "/Contents")[0])))
	}
	return out
}

// tree writes the structure under an element as nested tags.
func tree(t *testing.T, pdf []byte, id string) string {
	t.Helper()
	o := object(t, pdf, id)
	tag := regexp.MustCompile(`/S /(\w+)`).FindStringSubmatch(o)[1]
	_, kids, _ := strings.Cut(o, "/K [")
	var in []string
	for _, k := range regexp.MustCompile(`<< /Type /(\w+)|(\d+) 0 R( /MCID| >>|)`).FindAllStringSubmatch(kids, -1) {
		if k[1] == "OBJR" {
			in = append(in, "annot")
		}
		if k[2] != "" && k[3] == "" && !strings.Contains(kids, "/Obj "+k[2]+" 0 R") {
			in = append(in, tree(t, pdf, k[2]))
		}
	}
	if len(in) == 0 {
		return tag
	}
	return tag + "(" + strings.Join(in, " ") + ")"
}

func structure(t *testing.T, body string) string {
	t.Helper()
	pdf := renderPDF(t, body, provenance.Attribution{})
	root := regexp.MustCompile(`/Type /StructTreeRoot /K \[(\d+) 0 R\]`).FindSubmatch(pdf)
	return tree(t, pdf, string(root[1]))
}

// A screen reader is told what each piece of the article is, in the order it
// is read.
func TestEachPieceOfAnArticleIsTaggedAsWhatItIs(t *testing.T) {
	for body, want := range map[string]string{
		"# T\n\nOne *two* **three** `four`.\n":                    "Document(H1 P(Em Strong Code))",
		"# T\n\n[**a** b](https://e.org) c\n":                     "Document(H1 P(Link(Strong annot) Link(annot)))",
		"# T\n\n- a\n- b\n\nx\n\n3. c\n":                          "Document(H1 L(LI(Lbl LBody(P)) LI(Lbl LBody(P))) P L(LI(Lbl LBody(P))))",
		"# T\n\n> said\n>\n> — Lu\n\n---\n\nx\n":                  "Document(H1 BlockQuote(P P) P)",
		"# T\n\n> **Key**\n>\n> - a\n":                            "Document(H1 Aside(P(Strong) L(LI(Lbl LBody(P)))))",
		"# T\n\n#### Deep\n\n#### Deep\n\n## Back\n\n### Under\n": "Document(H1 H2 H3 H2 H3)",
		"**KIND**\n\n# T\n":                                       "Document(P(Strong) H1)",
		"":                                                        "Document",
		"# T\n\n| a | b |\n|---|---|\n| **c** | |\n":              "Document(H1 Table(THead(TR(TH TH)) TBody(TR(TD(Strong) TD))))",
		"# T\n\n```go\na\n\nb\n```\n":                             "Document(H1 P(Code))",
	} {
		if got := structure(t, body); got != want {
			t.Errorf("%q\n got %s\nwant %s", body, got, want)
		}
	}
	body, _ := attributed()
	if got := structure(t, body); !strings.HasPrefix(got, "Document(H1 ") || !strings.Contains(got, "Aside(P") {
		t.Errorf("the article is %s", got)
	}
}

// Every glyph on a page is either in the structure or marked as decoration,
// each piece has its own number, and the parent tree leads from it to its
// element.
func TestNothingOnAPageIsLeftUntagged(t *testing.T) {
	body, att := attributed()
	pdf := renderPDF(t, body, att)
	parents := regexp.MustCompile(`<< /Nums \[(.*)\] >>`).FindSubmatch(pdf)
	for i, page := range contents(t, pdf) {
		var tags []string
		rest := regexp.MustCompile(`(?s)/(\w+) << (/MCID (\d+)|/Type /\w+(?: /Subtype /Footer)?) >> BDC\n.*?EMC\n`).ReplaceAllStringFunc(page, func(s string) string {
			if m := regexp.MustCompile(`^/(\w+) << /MCID (\d+)`).FindStringSubmatch(s); m != nil {
				if m[2] != strconv.Itoa(len(tags)) {
					t.Errorf("page %d: piece %d is numbered %s", i, len(tags), m[2])
				}
				tags = append(tags, m[1])
			}
			return ""
		})
		if rest != "" {
			t.Errorf("page %d draws outside every tag: %q", i, rest)
		}
		ids := refs(string(parents[1]), fmt.Sprintf(" %d", i))
		if len(ids) != len(tags) {
			t.Fatalf("page %d has %d pieces and %d parents", i, len(tags), len(ids))
		}
		for k, id := range ids {
			if o := object(t, pdf, id); !strings.Contains(o, "/S /"+tags[k]+" ") || !strings.Contains(o, fmt.Sprintf("/MCID %d ", k)) {
				t.Errorf("piece %d (%s) belongs to %s", k, tags[k], o)
			}
		}
	}
}

// A link says where it goes, is printed, and leads back to its element. One
// that takes two lines is one link with two places to click.
func TestALinkIsDescribedOnEveryLineItTakes(t *testing.T) {
	words := strings.TrimSpace(strings.Repeat("words ", 18))
	pdf := renderPDF(t, "# T\n\nSee ["+words+"](https://e.org/a_(b)).\n", provenance.Attribution{})
	links := regexp.MustCompile(`/Subtype /Link /F 4 .*/Contents <FEFF([0-9A-F]+)> /StructParent (\d+) .*/URI \(https://e.org/a_\\\(b\\\)\)`).FindAllSubmatch(pdf, -1)
	if len(links) != 2 {
		t.Fatalf("%d links", len(links))
	}
	pages := len(contents(t, pdf))
	for i, l := range links {
		if string(l[2]) != strconv.Itoa(pages+i) || !regexp.MustCompile(fmt.Sprintf(` %d \d+ 0 R`, pages+i)).Match(pdf) {
			t.Errorf("link %d has the key %s", i, l[2])
		}
		if !bytes.HasPrefix(l[1], []byte("0077006F0072006400730020")) {
			t.Errorf("link %d is described as %s", i, l[1])
		}
	}
	if got := structure(t, "# T\n\nSee ["+words+"](https://e.org/).\n"); got != "Document(H1 P(Link(annot annot)))" {
		t.Errorf("the links are %s", got)
	}
}

// ref is the object that key names in s, or "".
func ref(s, key string) string {
	if m := regexp.MustCompile(key + ` (\d+) 0 R`).FindStringSubmatch(s); m != nil {
		return m[1]
	}
	return ""
}

// bookmarks writes the outline under an item as nested titles, each group
// after the number of items under it, and checks that it leads back.
func bookmarks(t *testing.T, pdf []byte, id string) string {
	t.Helper()
	o := object(t, pdf, id)
	if ref(o, "/First") == "" {
		return ""
	}
	var out []string
	prev := ""
	for at := ref(o, "/First"); at != ""; {
		k := object(t, pdf, at)
		if ref(k, "/Parent") != id || ref(k, "/Prev") != prev || !strings.Contains(k, "/S /GoTo /D [") || !strings.Contains(k, "/SD [") {
			t.Errorf("bookmark %s: %s", at, k)
		}
		title := regexp.MustCompile(`/Title <FEFF((?:00[0-9A-F]{2})+)>`).FindStringSubmatch(k)[1]
		name, err := hex.DecodeString(title)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, strings.ReplaceAll(string(name), "\x00", "")+bookmarks(t, pdf, at))
		prev, at = at, ref(k, "/Next")
	}
	if ref(o, "/Last") != prev {
		t.Errorf("the last under %s is %s", id, prev)
	}
	return regexp.MustCompile(`/Count (\d+)`).FindStringSubmatch(o)[1] + "(" + strings.Join(out, " ") + ")"
}

// The bookmarks follow the headings, each under the one it belongs to.
func TestTheHeadingsAreBookmarks(t *testing.T) {
	pdf := renderPDF(t, "# T\n\n## A\n\n### A1\n\n### A2\n\n## B\n", provenance.Attribution{})
	if got := bookmarks(t, pdf, ref(string(pdf), "/Outlines")); got != "5(T4(A2(A1 A2) B))" {
		t.Errorf("bookmarks %s", got)
	}
	if pdf := renderPDF(t, "text\n", provenance.Attribution{}); bytes.Contains(pdf, []byte("/Outlines")) {
		t.Error("an article without headings has bookmarks")
	}
}

// luminance is the relative luminance of an RGB triple, as WCAG 2.2 has it.
func luminance(t *testing.T, color string) float64 {
	t.Helper()
	sum := 0.0
	for i, f := range strings.Fields(color) {
		v, err := strconv.ParseFloat(f, 64)
		if err != nil {
			t.Fatal(err)
		}
		if v <= 0.04045 {
			v /= 12.92
		} else {
			v = math.Pow((v+0.055)/1.055, 2.4)
		}
		sum += v * [3]float64{0.2126, 0.7152, 0.0722}[i]
	}
	return sum
}

func TestAllTextHasTheHighestContrast(t *testing.T) {
	for _, c := range []string{ink, grey, linkBlue} {
		if got := 1.05 / (luminance(t, c) + 0.05); got < 7 {
			t.Errorf("%s has a contrast of %.1f to 1 on white, under 7", c, got)
		}
	}
}

// baselines are the heights at which a page draws text, without its foot.
func baselines(page string) []float64 {
	var out []float64
	for _, m := range regexp.MustCompile(`Tf 1 0 0 1 \S+ (\S+) Tm`).FindAllStringSubmatch(page, -1) {
		if y, _ := strconv.ParseFloat(m[1], 64); y > marginBottom-1 && !slices.Contains(out, y) {
			out = append(out, y)
		}
	}
	return out
}

// Text stays in the margins of an A4 page, which leave room to bind it.
func TestAPageKeepsItsMargins(t *testing.T) {
	body := "# T\n\n" + strings.Repeat("Some words of a long paragraph with W and m. ", 300) + "\n"
	pdf := renderPDF(t, body, provenance.Attribution{})
	if !bytes.Contains(pdf, []byte("/MediaBox [0 0 595.28 841.89]")) {
		t.Error("the page is not A4")
	}
	for i, page := range contents(t, pdf) {
		ys := baselines(page)
		if top := slices.Max(ys); top > pageH-marginTop {
			t.Errorf("page %d starts at %.1f", i, top)
		}
		if n := len(ys); n > 1 && n < 10 {
			t.Errorf("page %d has %d lines", i, n)
		}
		if !strings.Contains(page, "/Subtype /Footer") {
			t.Errorf("page %d has no foot", i)
		}
	}
	a := Parse(body, nil)
	rows, err := setRows(compose(a, &elem{tag: "Document"}))
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rows {
		if w := lineWidth(r.atoms); w > pageW-2*marginX+0.01 {
			t.Errorf("a line is %.1f wide", w)
		}
	}
}

// pagesOf renders body and returns what pdftotext reads on each page.
func pagesOf(t *testing.T, body string) []string {
	t.Helper()
	if _, err := exec.LookPath("pdftotext"); err != nil {
		t.Skip("pdftotext not installed")
	}
	pages := strings.Split(pdftotext(t, renderPDF(t, body, provenance.Attribution{})), "\f")
	return pages[:len(pages)-1]
}

// Wherever the text above it ends, a heading is on the page of its section,
// a quotation on that of its source, and a short section is not divided.
func TestAPageEndsWhereAReaderWouldTurnIt(t *testing.T) {
	section := "## Heading\n\n> \"" + strings.Repeat("quoted ", 30) + "\"\n>\n> — Source\n\n- **Status:** Last\n"
	for lines := 20; lines < 50; lines++ {
		body := "# T\n\n" + strings.Repeat("line  \n", lines) + "end\n\n" + section
		for _, page := range pagesOf(t, body) {
			if n := strings.Count(page, "Heading") + strings.Count(page, "Source") + strings.Count(page, "Last"); n != 0 && n != 3 {
				t.Fatalf("after %d lines the section is divided:\n%s", lines, page)
			}
		}
	}
}

// A paragraph that goes over the page leaves two lines at least on each.
func TestNoLineOfAParagraphIsAlone(t *testing.T) {
	for lines := 20; lines < 50; lines++ {
		p := make([]string, 6)
		for i := range p {
			p[i] = fmt.Sprintf("para%d", i)
		}
		body := "# T\n\n" + strings.Repeat("line  \n", lines) + "end\n\n" + strings.Join(p, "  \n") + "\n"
		for _, page := range pagesOf(t, body) {
			if strings.Count(page, "para") == 1 {
				t.Fatalf("after %d lines one line is alone:\n%s", lines, page)
			}
		}
	}
}

func TestALongTitleIsCutInTheFoot(t *testing.T) {
	title := strings.TrimSpace(strings.Repeat("A long title ", 12))
	for _, page := range pagesOf(t, "# "+title+"\n\ntext\n") {
		if !strings.Contains(page, "title A long…") && !strings.Contains(page, "long title…") && !strings.Contains(page, "title A…") {
			t.Errorf("the foot is not cut:\n%s", page)
		}
	}
	for _, page := range pagesOf(t, "# Short\n\ntext\n") {
		if strings.Contains(page, "…") || !strings.Contains(page, "Page 1 of 1") {
			t.Errorf("the foot is wrong:\n%s", page)
		}
	}
}

// A word cut at the end of a line has no space in it when it is copied.
func TestACutWordIsReadBackWhole(t *testing.T) {
	lines := wrapped(t, "see "+strings.Repeat("x", 200)+" there")
	var gaps []bool
	for _, line := range lines {
		gaps = append(gaps, line[len(line)-1].gap)
	}
	if len(gaps) < 3 || !gaps[0] || slices.Contains(gaps[1:], true) {
		t.Errorf("spaces after lines %v, want one after the first alone", gaps)
	}
}

func wrapped(t *testing.T, text string) [][]atom {
	t.Helper()
	words := atoms([]Span{{Text: text, Sentence: -1}}, &elem{tag: "P"})
	for i := range words {
		if err := shape(&words[i], bodySize, false); err != nil {
			t.Fatal(err)
		}
	}
	return wrap(words, pageW-2*marginX)
}

// veraPDF is the checker the PDF Association's members keep for these
// standards. It tests what a program can: whether a description is a good
// one is for people.
func TestThePDFPassesVeraPDF(t *testing.T) {
	if _, err := exec.LookPath("verapdf"); err != nil {
		t.Skip("verapdf not installed")
	}
	body, att := attributed()
	body2 := "**KIND** · *b*\n\n# Every kind\n\nA  \nB\n\n> \"q\"\n>\n> — S\n\n#### Deep\n\n1. one [l](https://e.org) `c`\n\n> - x\n\n---\n\n| A | B |\n|--|--|\n| [c](https://e.org \"t\") | |\n| `d` | e |\n\n```go\nif x {\n\ty()\n}\n```\n\n```mermaid\nflowchart LR\nA --> B\n```\n\n" + strings.Repeat("∈ word 𝐿 ", 900) + "\n"
	full, err := Render(PDF, body2, provenance.Attribution{}, fullMeta())
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	for name, pdf := range map[string][]byte{"article": renderPDF(t, body, att), "kinds": full} {
		if err := os.WriteFile(filepath.Join(dir, name+".pdf"), pdf, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, flavour := range []string{"ua2", "wt1a", "4f"} {
		t.Run(flavour, func(t *testing.T) {
			t.Parallel()
			out, err := exec.Command("verapdf", "--format", "text", "-v", "--flavour", flavour, filepath.Join(dir, "article.pdf"), filepath.Join(dir, "kinds.pdf")).CombinedOutput()
			if err != nil || strings.Count(string(out), "PASS ") != 2 {
				t.Errorf("%v\n%s", err, out)
			}
		})
	}
}
