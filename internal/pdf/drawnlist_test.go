// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pdf

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// readAs puts a pdftotext on PATH that prints raw for "-raw" and
// "-bbox", in place of the real one, and returns the path of a PDF to read.
func readAs(t *testing.T, raw string) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the stand-in for pdftotext is a shell script")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "raw.txt"), []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
	script := "#!/bin/sh\n[ \"$1\" = -raw ] || [ \"$1\" = -bbox ] || exit 3\n[ -f \"$2\" ] || exit 4\ncat '" + filepath.Join(dir, "raw.txt") + "'\n"
	if err := os.WriteFile(filepath.Join(dir, "pdftotext"), []byte(script), 0o700); err != nil { //nolint:gosec // a test's own tool
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	path := filepath.Join(dir, "paper.PDF")
	if err := os.WriteFile(path, []byte("%PDF"), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

const drawnReferences = `Body text of the paper.
References
1. Chu, H. et al. Linear phase in ultrathin MnPS3
probedbyopticalsecondharmonicgeneration.Phys.Rev.Lett.124, 27 (2020).
2. Hyman, A. A. Liquid-liquid phase separation in biology. Cell 30, 39 (2014).
3. Alberti,S.&Mittag,T.Considerationsandchallenges. Cell 176, 419 (2019).
`

// In reading order the entry numbers stand apart from their entries; in the
// order drawn some lines have lost their spaces.
const readReferences = `Body text of the paper.
References
1.

2.

3.

Chu, H. et al. Linear phase in ultrathin MnPS3
probed by optical second harmonic generation. Phys. Rev. Lett. 124, 27 (2020).
Hyman, A. A. Liquid-liquid phase separation in biology. Cell 30, 39 (2014).
Alberti, S. & Mittag, T. Considerations and challenges. Cell 176, 419 (2019).
`

func TestDrawnListKeepsNumbersAndSpaces(t *testing.T) {
	path := readAs(t, drawnReferences)
	want := `1. Chu, H. et al. Linear phase in ultrathin MnPS3
probed by optical second harmonic generation. Phys. Rev. Lett. 124, 27 (2020).
2. Hyman, A. A. Liquid-liquid phase separation in biology. Cell 30, 39 (2014).
3. Alberti, S. & Mittag, T. Considerations and challenges. Cell 176, 419 (2019).`
	if got := DrawnList(t.Context(), path, readReferences); got != want {
		t.Errorf("DrawnList = %q\nwant %q", got, want)
	}
}

func TestDrawnListIsEmptyWhenThereIsNoneToRead(t *testing.T) {
	path := readAs(t, "A page without a list.\n")
	if got := DrawnList(t.Context(), path, readReferences); got != "" {
		t.Errorf("a PDF without a list gave %q", got)
	}
	if got := DrawnList(t.Context(), strings.TrimSuffix(path, ".PDF")+".md", readReferences); got != "" {
		t.Errorf("a file that is no PDF gave %q", got)
	}
	if got := DrawnList(t.Context(), filepath.Join(t.TempDir(), "absent.pdf"), readReferences); got != "" {
		t.Errorf("a PDF that cannot be read gave %q", got)
	}
}

const entryLines = `[1] A. Smith. Routing for small models. 2024.
[2] B. Jones. Caching at scale. 2021.
[3] C. Brown. The Book of Routing. 1999.
`

func TestAPagesHeaderAndFooterAreNotPartOfAnEntry(t *testing.T) {
	page := func(n, body string) string {
		return "Scientific Reports | (2026) 16:34488\n" + body + "www.nature.com/scientificreports " + n + "\n\f"
	}
	text := page("1", "One.\n") + page("2", "Two.\n") + page("3", "References\n"+entryLines+"[4] D. White. Queues\n") + page("4", "for draft. 2020.\n[5] E. Green. Lists. 2022.\n")
	want := entryLines + "[4] D. White. Queues\nfor draft. 2020.\n[5] E. Green. Lists. 2022."
	if got := SplitDocument("p", text).References; strings.ReplaceAll(got, "\f", "") != want {
		t.Errorf("References = %q\nwant %q", got, want)
	}
}

// A line that many entries share is theirs, wherever the page breaks; so is
// one near a break that no other page repeats.
func TestALineEntriesShareIsKept(t *testing.T) {
	link := "2026. URL https://arxiv.org/abs/\n"
	var list strings.Builder
	for _, n := range []string{"1", "2", "3", "4", "5", "6"} {
		list.WriteString("[" + n + "] A. Smith. Work.\n" + link + "2603.0000" + n + ".\n")
	}
	text := "Body.\nReferences\n" + list.String() + "[7] B. Jones. Last on the page. 2020.\n[8] C. White. More. 2021.\n[9] D. Black. End. 2022.\n\fE. Next page. 2023.\n"
	if got := SplitDocument("p", text).References; strings.Count(got, strings.TrimSpace(link)) != 6 || !strings.Contains(got, "Last on the page") {
		t.Errorf("References = %q", got)
	}
}

// A report with a hundred authors fills more lines than prose is let to.
func TestALongAuthorListDoesNotEndTheList(t *testing.T) {
	names := strings.Repeat("Zhang, H., Xu, H., Li, H., Liang, H., Luo, H., Wei,\n", yearlessRun+3)
	text := "Body.\nReferences\n" + entryLines + names + "and Hu, J. A technical report. 2026.\n[5] E. Green. Lists. 2022.\n"
	if got := SplitDocument("p", text).References; !strings.HasSuffix(got, "Lists. 2022.") {
		t.Errorf("the list ends at %q", got[max(0, len(got)-60):])
	}
}

// The checklist NeurIPS prints after the references numbers its questions
// "1.", "2.", and was read as the list.
func TestThePaperChecklistEndsTheList(t *testing.T) {
	for _, heading := range []string{"NeurIPS Paper Checklist", "Paper Checklist"} {
		got := SplitDocument("p", "Body.\nReferences\n"+entryLines+"\n"+heading+"\n1. Claims\nQuestion: Do the claims of 2024 hold?\n").References
		if got != strings.TrimSpace(entryLines) {
			t.Errorf("%s: References = %q", heading, got)
		}
	}
}

// "Treatmentinduced" was printed as a paper's own word (PMC13869760,
// 2026-12-31); its page has "Treatment-" at the end of a line.
func TestAWordJoinedAtALinesEndIsListed(t *testing.T) {
	const text = "Treatmentinduced depletion is a treatment effect. The initialization is short, and the management of\npumps is good management. An ultrathin film; a timefrequency plot over time."
	path := readAs(t, "Treatment-\ninduceddepletionisatreatmenteffect. The initial-\nization is short, and the manage-\nment of pumps\nis good management. A time-\nfrequency plot over time. A variance-\nbased test. The variance-\nbased way.")
	got := JoinedWords(context.Background(), path, text+" A manage word. A variancebased test. The variancebased way. The variances are low.")
	if len(got) != 3 || !got["variancebased"] || !got["treatmentinduced"] || !got["timefrequency"] {
		t.Errorf("listed %v", got)
	}
	if got := JoinedWords(context.Background(), "notes.txt", text); len(got) != 0 {
		t.Errorf("a text file has %v", got)
	}
}

// "mitochondrion-" ended a line and is no word of its own in the source, but
// "-targeting" follows other words there (PMC13907665, 2027-01-01).
func TestAWordIsToldByWhatFollowsOtherHyphens(t *testing.T) {
	const text = "The real-time mitochondriontargeting clamp and a chloroplast-targeting one were a contribution."
	path := readAs(t, "The real-time mitochondrion-\ntargeting clamp and a chloroplast-targeting one were a contri-\nbution.")
	got := JoinedWords(context.Background(), path, text)
	if !got["mitochondriontargeting"] || got["contribution"] {
		t.Errorf("joined: %v", got)
	}
	// This page is drawn without spaces. A few letters alike are no word.
	path = readAs(t, "Areal-timeandmitochondrion-\ntargeting clamp and a trans-\nport. Theclaim-\ntargeting one.")
	got = JoinedWords(context.Background(), path, "A real-time and mitochondriontargeting clamp, chloroplast-targeting, a sport and air-port. The claimtargeting one.")
	if !got["mitochondriontargeting"] || !got["claimtargeting"] || got["sport"] || got["targeting"] {
		t.Errorf("joined without spaces: %v", got)
	}
}

// A line can end on a hyphen or a dash that pdftotext leaves as it is
// (PMC13248342 and PMC13670440, 2027-01-01).
func TestAWordBrokenAtALinesEndIsWhole(t *testing.T) {
	for text, want := range map[string]string{
		"is a dis‑\ntinct tool":                 "is a distinct tool",
		"is a dis‐\ntinct, high‑speed tool":     "is a distinct, high‑speed tool",
		"the parent–\nchild bond, 2020–\n2026":  "the parent–child bond, 2020–2026",
		"rates of 58.9%–\n69.8%":                "rates of 58.9%–69.8%",
		"differentiation—\npre":                 "differentiation—pre",
		"N‒\ndoped dots":                        "N‒doped dots",
		"with efficient \u00adcognition":        "with efficient cognition",
		"a cogni\u00ad\ntive, non-\u00adlinear": "a cogni\u00ad\ntive, non-linear",
		"a term –\nits meaning":                 "a term –\nits meaning",
		"Theorem‑\nProof":                       "Theorem‑\nProof",
	} {
		if got := NormaliseSpace(text); got != want {
			t.Errorf("%q: read %q, want %q", text, got, want)
		}
	}
	path := readAs(t, "A real‑\nworld loss of a real town.")
	if got := JoinedWords(context.Background(), path, "A realworld loss of a real town."); !got["realworld"] {
		t.Errorf("joined: %v", got)
	}
}

// Plain text has none of the special line-end hyphens or dashes that wholeWords
// repairs, so it must pass through without allocating regex copies.
func TestWholeWordsAllocatesNothingOnPlainText(t *testing.T) {
	plain := "Abstract\n" + strings.Repeat("word ", 200) + "\nResults\n"
	if got := testing.AllocsPerRun(50, func() { _ = wholeWords(plain) }); got != 0 {
		t.Errorf("wholeWords allocated %.0f times on plain text, want 0", got)
	}
}

// "multi-" stood at the end of a line before "(n=6)", and was read as
// "multi(n=6)" (PMC13810102, 2027-01-01); "394,336-\nparameter" was read as
// "394,336parameter" (2612.49418, 2027-01-02).
func TestAHyphenLostBeforeANumberOrABracketIsFound(t *testing.T) {
	path := readAs(t, "Mixed or multi-\n(n=6) methods for COVID-\n19, a 394,336-\nparameter model, a pro-\n(n=7), and a rise-\n[2].")
	got := JoinedWords(context.Background(), path, "Mixed or multi(n=6) methods for COVID19, a 394,336parameter model, a pro (n=7), and a rise [2].")
	if !got["multi"] || !got["covid19"] || !got["336parameter"] || got["pro"] || got["rise"] || len(got) != 3 {
		t.Errorf("joined: %v", got)
	}
}

// A hyphen goes back where the source writes the word with it elsewhere and
// never without it: "realworld" is on no page (2611.10664, 2027-01-01).
func TestAHyphenLostAtALinesEndIsPutBack(t *testing.T) {
	const text = "Well-known Realworld data of a real town; real-world data. A longterm loss, long in a long-term plan, is longterm. Its time is a timeframe."
	path := readAs(t, "Well-known Real-\nworld data of a real town; real-world data. A long-\nterm loss, long in a long-term plan, is longterm. Its time is a time-\nframe.")
	want := strings.Replace(text, "Realworld", "Real-world", 1)
	if got := WithHyphens(context.Background(), path, text); got != want {
		t.Errorf("read %q", got)
	}
	if got := WithHyphens(context.Background(), "notes.txt", text); got != text {
		t.Errorf("a text file: %q", got)
	}
	const turkish = "İstanbulwide, i̇stanbul-wide"
	if got := rehyphened(turkish, map[string]int{"i̇stanbulwide": 10}); got != turkish {
		t.Errorf("a letter that grows in lower case: %q", got)
	}
	// "de-\ncide" with "de" and "claude-code" elsewhere once rewrote
	// "31 Dec 2026" to "31 De-c 2026" (2612.50412, 2027-01-02).
	const stamp = "arXiv:2612.50412v1 [cs.CR] 31 Dec 2026\nThe de facto tool tests claude-code and must decide."
	stampPath := readAs(t, "The de facto tool tests claude-code and must de-\ncide.")
	if got := WithHyphens(context.Background(), stampPath, stamp); got != stamp {
		t.Errorf("substring hyphen rewrote word: %q", got)
	}
	if got := rehyphened(stamp, map[string]int{"dec": 2}); got != stamp {
		t.Errorf("rehyphened matched substring hyphen: %q", got)
	}
	if at := joinOf("longterm", "long", "term"); at != 4 {
		t.Errorf("joinOf short exact next = %d, want 4", at)
	}
	if at := joinOf("longterm", "xlongterm", "term"); at != 0 {
		t.Errorf("joinOf full-word first = %d, want 0", at)
	}
	if at := joinOf("claimworld", "Theclaim", "worldwide"); at != 5 {
		t.Errorf("joinOf glued next boundary = %d, want 5", at)
	}
	if at := joinOf("claimword", "Theclaim", "wordplay"); at != 0 {
		t.Errorf("joinOf short glued next = %d, want 0", at)
	}
}

// MDPI prints the paper's own DOI at the foot of every page. In drawn text
// the next page begins on that same line, so it stayed, and draft check said
// that the entry above it named another work (PMC13909961, 2026-12-31).
func TestDrawnListDropsAFooterTheNextPageRunsOnFrom(t *testing.T) {
	page := func(n, body string) string {
		return "Sensors 2026, 26, 7969 " + n + " of 4\n" + body + "\nhttps://doi.org/10.3390/s26247969"
	}
	raw := strings.Join([]string{
		page("1", "Body text of the paper."),
		page("2", "References\n1. Gao, R. Tracking as Prediction. 2025; pp. 1-9."),
		page("3", "2. Bernardin, K. The CLEAR Metrics. 2008, 246309."),
		page("4", "3. Ristani, E. Performance Measures. 2016; pp. 17-35."),
	}, "\f")
	got := DrawnList(context.Background(), readAs(t, raw), "")
	if strings.Contains(got, "s26247969") || strings.Contains(got, "7969 ") {
		t.Errorf("a header or footer is in the list:\n%s", got)
	}
	for _, want := range []string{"pp. 1-9.", "2. Bernardin", "246309.", "3. Ristani", "17-35."} {
		if !strings.Contains(got, want) {
			t.Errorf("%q is missing from\n%s", want, got)
		}
	}
}

// Reading order can put a space after each hyphen of a DOI, which cut 22 of
// one paper's 117 short.
func TestRespaceKeepsADOIWhole(t *testing.T) {
	for name, c := range map[string][3]string{
		"after hyphens":   {"population.Sci.Rep.11(doi:10.1038/s41598-021-88062-5)", "population. Sci. Rep. 11 (doi:10.1038/s41598- 021- 88062- 5)", "population. Sci. Rep. 11 (doi:10.1038/s41598-021-88062-5)"},
		"an entry number": {"7. Mar.Biol.(doi:10.1007/s00227-002-0945-z)", "Mar. Biol. (doi:10.1007/s00227- 002- 0945- z)", "7. Mar. Biol. (doi:10.1007/s00227-002-0945-z)"},
		"over a line":     {"(doi:10.1038/\ns41586-024-07080-1)", "(doi:10.1038/\ns41586- 024- 07080- 1)", "(doi:10.1038/\ns41586-024-07080-1)"},
		"no DOI":          {"off-shorewindfarms", "off- shore wind farms", "off- shore wind farms"},
	} {
		if got := respace(c[0], c[1]); got != c[2] {
			t.Errorf("%s: %q, want %q", name, got, c[2])
		}
	}
}
