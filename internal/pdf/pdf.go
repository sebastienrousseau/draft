// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package pdf turns a research source file into normalised plain text and
// splits that text into bounded sections suitable for claim extraction.
//
// PDF text is obtained by shelling out to `pdftotext` (Poppler); DOCX via
// macOS `textutil`. Both are documented runtime dependencies rather than cgo
// bindings, which keeps the binary portable and the extraction quality on par
// with the surrounding tooling. Docling is the optional fidelity reader for
// both, chosen per run with ExtractWith.
package pdf

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
	"unicode"

	"github.com/sebastienrousseau/draft/internal/proc"
	"github.com/sebastienrousseau/draft/internal/runes"
	"github.com/sebastienrousseau/draft/internal/sandbox"
)

// MaxSectionChars bounds a single extraction section so a small local model is
// never asked to hold more than it can attend to at once.
const MaxSectionChars = 4500

var (
	multiBlank = regexp.MustCompile(`\n{4,}`)
	// stopSection is a heading that starts the matter after a paper's body.
	// The word must be the heading, alone or with a designator and a title
	// ("Appendix B: Proofs", "7 References"), never the first word of a
	// sentence: "references to detailed inputs..." or "Appendix D presents
	// a case study" opening a line of prose once cut away most of a paper.
	// A form feed may open the line: pdftotext puts one at each page break.
	stopSection     = regexp.MustCompile(`(?m)^[ \t\f]*(?:#{1,6}[ \t]+)?(?:(?:\d+|[IVXLC]+)\.?[ \t]+)?(?i:references|bibliography|acknowledge?ments?|appendix|appendices|(?:neurips[ \t]+)?paper[ \t]+checklist)(?:[ \t]+[A-Z0-9]{1,2})?(?:[ \t]*[:.\-–]?[ \t]*[A-Z][A-Za-z][^\n]*)?[ \t]*$`)
	sectionHead     = regexp.MustCompile(`\n(?:(?:Abstract|Introduction|Related Work|Method|Methods|Experiments|Results|Discussion|Limitations|Conclusion|References)\b)`)
	operatingSystem = runtime.GOOS
)

// MaxSourceBytes caps how much of a single source file is read. Sources are
// research papers; anything past this is a mistake or an attack, and reading it
// would cost several times its size in peak memory once normalisation runs.
const MaxSourceBytes = 256 << 20

// Readers a source can be turned into text with. The default is the fast
// one; the other trades three orders of magnitude of wall clock for tables,
// headings and reading order that plain text extraction loses.
const (
	// ReaderPDFToText is Poppler's pdftotext: ~110 ms for a 62-page paper,
	// text only. Tables flatten, formulas scramble, figures vanish.
	ReaderPDFToText = "pdftotext"
	// ReaderDocling is the Docling CLI: a layout model that emits Markdown
	// with tables and headings intact. Seconds to minutes per document, a
	// Python installation, and on first use a model download. It also reads
	// DOCX on every platform, where the default path needs macOS.
	ReaderDocling = "docling"
	// ReaderOlmOCR sends each PDF page as an image to olmOCR, a vision
	// model trained to read tables, maths and scans, through Ollama or a
	// vLLM server. It needs a machine that holds the model. See ADR 0020.
	ReaderOlmOCR = "olmocr"
	// ReaderAuto is pdftotext, with the pages it reads badly (no text,
	// flattened tables, formulae) read again by olmOCR.
	ReaderAuto = "auto"
)

// Readers lists the reader names ValidateReader accepts, default first.
func Readers() []string {
	return []string{ReaderPDFToText, ReaderDocling, ReaderOlmOCR, ReaderAuto}
}

// ReaderList is Readers for help text: "pdftotext (default), docling, ...".
func ReaderList() string {
	r := Readers()
	return r[0] + " (default), " + strings.Join(r[1:len(r)-1], ", ") + " or " + r[len(r)-1]
}

// ValidateReader reports a reader name that does not exist. An empty name
// means the default. It is checked once at start-up, so a typo is a clean
// exit rather than a fall-back the user never asked for.
func ValidateReader(name string) error {
	switch strings.TrimSpace(name) {
	case "", ReaderPDFToText, ReaderDocling, ReaderOlmOCR, ReaderAuto:
		return nil
	}
	return fmt.Errorf("--reader / DRAFT_READER: unknown reader %q (want one of: %s)", name, strings.Join(Readers(), ", "))
}

// doclingTimeout bounds one Docling conversion. The first run on a machine
// downloads its models, and a long paper on a CPU takes minutes; a hang is
// what the ceiling is for, not a slow but healthy conversion.
const doclingTimeout = 15 * time.Minute

// Extract returns the normalised plain text of a .pdf, .docx, .md, .txt,
// .tex, .html or .epub file, or a .csv, .tsv or .json results file rendered
// as tables, using the default reader. Unknown suffixes yield an error so the
// caller can skip them cleanly.
func Extract(ctx context.Context, path string) (string, error) {
	return ExtractWith(ctx, path, ReaderPDFToText)
}

// ExtractWith is Extract through a named reader. Markdown, text and LaTeX
// sources are read directly whatever the reader; PDF and DOCX go through it.
// The olmocr and auto readers use the default server; see ExtractReader.
func ExtractWith(ctx context.Context, path, reader string) (string, error) {
	return ExtractReader(ctx, path, reader, OCRServer{})
}

// ExtractReader is ExtractWith with the server the olmocr and auto readers
// send pages to.
func ExtractReader(ctx context.Context, path, reader string, ocr OCRServer) (string, error) {
	if err := ValidateReader(reader); err != nil {
		return "", err
	}
	// Resolve to an absolute path before any of it reaches a subprocess.
	// pdftotext and textutil both parse leading-dash arguments as flags, so a
	// file called "-v.pdf" would otherwise be argument injection rather than
	// an input. filepath.Abs guarantees a leading separator.
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("resolving %s: %w", path, err)
	}
	path = abs

	ext := strings.ToLower(filepath.Ext(path))
	if read := readerFor(strings.TrimSpace(reader), ext, ocr); read != nil {
		return read(ctx, path)
	}
	read, ok := formats[ext]
	if !ok {
		return "", fmt.Errorf("unsupported source type %q", filepath.Ext(path))
	}
	text, err := read(ctx, path, ext)
	if err == nil {
		ocr.report(formatReader(ext), text)
	}
	return text, err
}

// extractDocling converts a document to Markdown with the Docling CLI and
// returns it as normalised text. Docling writes <stem>.md into an output
// directory of its own choosing within the one given; the directory is
// private to this call and removed afterwards.
//
// OCR is off for the first pass: a document with a text layer does not need
// it, and Docling's OCR engine downloads its models on first use, so leaving
// it on made a text PDF fail wherever that download did. Only a document that
// yields no text that way is converted again with OCR.
func extractDocling(ctx context.Context, path string) (string, error) {
	if _, err := exec.LookPath("docling"); err != nil {
		return "", errors.New("docling not found on PATH; install it (for example: uv tool install docling) or use --reader pdftotext")
	}
	text, err := convertDocling(ctx, path, "--no-ocr")
	if errors.Is(err, ErrNoTextLayer) {
		return convertDocling(ctx, path)
	}
	return text, err
}

// convertDocling runs one Docling conversion with the given extra flags.
func convertDocling(ctx context.Context, path string, flags ...string) (string, error) {
	dir, err := os.MkdirTemp("", "draft-docling-")
	if err != nil {
		return "", fmt.Errorf("docling: could not create an output directory: %w", err)
	}
	defer func() { _ = os.RemoveAll(dir) }()

	// Images are what the layout model cannot turn into text; a placeholder
	// keeps them out of the sections rather than inlining megabytes of
	// base64 that no claim could ever quote.
	// The JSON document beside the Markdown says which page each item is on.
	args := append([]string{"--to", "md", "--to", "json", "--output", dir, "--image-export-mode", "placeholder"}, flags...)
	_, err = runTool(ctx, doclingTimeout, "docling", append(args, path)...)
	if err != nil {
		return "", fmt.Errorf("docling: %w", err)
	}
	out := filepath.Join(dir, strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))+".md")
	b, err := readCappedLimit(out, MaxSourceBytes)
	if err != nil {
		// Docling derives the output name from the input; if it chose
		// differently, take whatever Markdown it produced.
		matches, _ := filepath.Glob(filepath.Join(dir, "*.md"))
		if len(matches) == 0 {
			return "", fmt.Errorf("docling produced no Markdown for %s", filepath.Base(path))
		}
		if b, err = readCappedLimit(matches[0], MaxSourceBytes); err != nil {
			return "", fmt.Errorf("docling: %w", err)
		}
	}
	text := NormaliseSpace(withDoclingPages(dir, path, doclingPlaceholder.ReplaceAllString(string(b), "")))
	if strings.TrimSpace(text) == "" {
		return "", ErrNoTextLayer
	}
	return text, nil
}

// doclingPlaceholder matches the marker Docling leaves where an image was.
var doclingPlaceholder = regexp.MustCompile(`(?m)^\s*<!-- image -->\s*$`)

// ErrNoTextLayer reports a PDF that carries no extractable text — typically a
// scan or an export of page images. Nothing downstream can ground a claim in
// it, so the run stops here with an explanation rather than failing later with
// an empty ledger.
var ErrNoTextLayer = errors.New(
	"no text could be extracted; the PDF appears to be a scan or image export. " +
		"Run it through OCR first (for example: ocrmypdf in.pdf out.pdf), or supply a text or Markdown source")

// Section is a labelled slice of source text.
type Section struct {
	Label string
	Body  string
	// Data marks a section of a results file (see package data), whose
	// table cells are data claims rather than a reader's table.
	Data bool
	// FirstPage is the page the section starts on, from 1, counting the
	// form feeds pdftotext writes between pages; 0 when the source has none.
	FirstPage int
}

// SplitSections drops trailing reference/appendix matter, splits on well-known
// paper headings, and hard-caps each chunk at MaxSectionChars, breaking on the
// nearest paragraph or sentence boundary. It is SplitDocument's sections; see
// there for how the reference list is found.
func SplitSections(name, text string) []Section {
	return SplitDocument(name, text).Sections
}

// splitBody splits normalised text into labelled sections, numbered on
// across parts. A part is a stretch of the source that is contiguous in it,
// so no section, and so no quote verified against one, ever joins two.
func splitBody(name string, parts []string) []Section {
	var sections []Section
	idx := 0
	for _, text := range parts {
		sections = splitPart(name, strings.TrimSpace(text), sections, &idx)
	}
	return sections
}

func splitPart(name, text string, sections []Section, idx *int) []Section {
	if text == "" {
		return sections
	}
	for _, part := range splitKeepHeadings(text) {
		part = strings.TrimSpace(part)
		for len(part) > MaxSectionChars {
			cut := sectionCut(part)
			*idx++
			sections = append(sections, Section{Label: fmt.Sprintf("%s section %d", name, *idx), Body: strings.TrimSpace(part[:cut])})
			part = strings.TrimSpace(part[cut:])
		}
		if part != "" {
			*idx++
			sections = append(sections, Section{Label: fmt.Sprintf("%s section %d", name, *idx), Body: part})
		}
	}
	return sections
}

// sectionCut is where a part over MaxSectionChars is cut: the last
// paragraph break, else the last sentence end, within the cap.
func sectionCut(part string) int {
	cut := lastIndexBefore(part, "\n\n", MaxSectionChars)
	if cut < MaxSectionChars/2 {
		cut = lastIndexBefore(part, ". ", MaxSectionChars)
	}
	if cut < MaxSectionChars/2 {
		// No paragraph or sentence boundary to cut on, so fall back to
		// the byte limit — backed up to a rune boundary. Slicing a
		// multi-byte rune in half produces invalid UTF-8 in both the
		// prompt and the text a claim's quote is later matched against.
		cut = runes.BoundaryAtOrBefore(part, MaxSectionChars)
	}
	return cut
}

// cutEndMatter drops the trailing acknowledgements or appendix matter from
// the parts of a text, which together are its body: everything from the
// last stop heading on. It takes the LAST such heading rather than the
// first, because a contents list names "Appendix" in the front matter and
// cutting there discards the entire paper; for the same reason a heading in
// the first tenth of the text is front matter, not end matter, as in a
// report that thanks its authors on page one. (A document that is only a
// reference list is found by SplitDocument from its entries.)
func cutEndMatter(parts []string) []string {
	total := len(strings.Join(parts, ""))
	start := total
	for i := len(parts) - 1; i >= 0; i-- {
		start -= len(parts[i])
		cut, ok := lastStop(parts[i])
		if !ok {
			continue
		}
		if start+cut < total/frontMatterShare {
			return parts
		}
		return append(parts[:i:i], parts[i][:cut])
	}
	return parts
}

// lastStop is where the last stop heading in text starts.
func lastStop(text string) (int, bool) {
	locs := stopSection.FindAllStringIndex(text, -1)
	if len(locs) == 0 {
		return 0, false
	}
	return locs[len(locs)-1][0], true
}

// frontMatterShare sets the front matter as the first 1/frontMatterShare of
// a text, where a stop heading is not taken as the start of the end matter.
const frontMatterShare = 10

// lineEndings folds CRLF and lone CR to LF in a single pass, and takes the soft
// hyphen from behind a real one: a page that marks "Moye-Rowley" as a place to
// break has both, and the name then matches nothing.
var lineEndings = strings.NewReplacer("\r\n", "\n", "\r", "\n", "-\u00ad", "-")

// NormaliseSpace canonicalises line endings, collapses runs of blank lines,
// and strips invisible characters (see runes.StripInvisible).
//
// Every reader's text passes through here before it is split into sections,
// and the sections are both what the extraction prompt carries and what a
// claim's quote is verified against. Stripping here, once, is what keeps the
// two identical: text a reader of the document cannot see never reaches the
// model, and a quote of the visible text still verifies.
func NormaliseSpace(text string) string {
	// One Replacer pass rather than two ReplaceAll passes: each pass copies the
	// whole document, and these run on every source file.
	text = wholeWords(runes.StripInvisible(lineEndings.Replace(text)))
	if multiBlank.MatchString(text) {
		text = multiBlank.ReplaceAllString(text, "\n\n\n")
	}
	// A leading form feed is a first page with no text: trimming it would
	// number every later page one too low.
	text = strings.TrimLeftFunc(text, func(r rune) bool { return r != '\f' && unicode.IsSpace(r) })
	return strings.TrimRightFunc(text, unicode.IsSpace)
}

// splitKeepHeadings splits before each recognised section heading while keeping
// the heading attached to the block that follows it.
func splitKeepHeadings(text string) []string {
	locs := sectionHead.FindAllStringIndex(text, -1)
	if len(locs) == 0 {
		return []string{text}
	}
	var parts []string
	prev := 0
	for _, loc := range locs {
		// loc[0] points at the leading "\n"; keep the heading with the next part.
		if loc[0] > prev {
			parts = append(parts, text[prev:loc[0]])
		}
		prev = loc[0] + 1 // skip the newline
	}
	parts = append(parts, text[prev:])
	return parts
}

func lastIndexBefore(s, sep string, limit int) int {
	if limit > len(s) {
		limit = len(s)
	}
	return strings.LastIndex(s[:limit], sep)
}

// readCapped reads a file, refusing anything larger than MaxSourceBytes rather
// than pulling it all into memory first.
func readCapped(path string) ([]byte, error) {
	return readCappedLimit(path, MaxSourceBytes)
}

// readCappedLimit is readCapped with an injectable limit, so the refusal path
// can be tested without writing a quarter of a gigabyte to disk.
func readCappedLimit(path string, limit int64) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()

	if info, statErr := f.Stat(); statErr == nil && info.Size() > limit {
		return nil, fmt.Errorf("%s is %d bytes; the limit is %d", filepath.Base(path), info.Size(), limit)
	}
	// LimitReader guards the case where Stat lied or the file grew after it.
	b, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > limit {
		return nil, fmt.Errorf("%s exceeds the %d byte limit", filepath.Base(path), limit)
	}
	return b, nil
}

// runTool executes an extraction helper with its output bounded and its stderr
// preserved. Using exec.Output and returning the bare error yields
// "exit status 1" and discards the tool's own diagnostic, which is the message
// the user actually needs.
func runTool(ctx context.Context, timeout time.Duration, name string, args ...string) (string, error) {
	if _, err := exec.LookPath(name); err != nil {
		return "", fmt.Errorf("%s not found on PATH", name)
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	cmd := sandbox.Command(ctx, name, args...)
	proc.Bound(cmd)
	var stdout bytes.Buffer
	cmd.Stdout = &limitedWriter{w: &stdout, remaining: MaxSourceBytes}
	// A Python tool prints its warnings first and its exception last, after
	// a traceback that can run past the cap; keep the end, not the start.
	stderr := &tailWriter{max: 8 << 10}
	cmd.Stderr = stderr

	if err := cmd.Run(); err != nil {
		if ctxErr := ctx.Err(); errors.Is(ctxErr, context.DeadlineExceeded) {
			return "", fmt.Errorf("%s timed out after %s", name, timeout)
		} else if ctxErr != nil {
			return "", ctxErr
		}
		if msg := strings.TrimSpace(string(stderr.buf)); msg != "" {
			return "", fmt.Errorf("%w: %s", err, causeLine(msg))
		}
		return "", err
	}
	return stdout.String(), nil
}

// limitedWriter caps how much a subprocess can hand back, so a runaway tool
// cannot exhaust memory. Writes past the cap are discarded, not an error: a
// truncated extraction is still worth the sections it produced.
type limitedWriter struct {
	w         io.Writer
	remaining int
}

func (l *limitedWriter) Write(p []byte) (int, error) {
	if l.remaining <= 0 {
		return len(p), nil
	}
	if len(p) > l.remaining {
		if _, err := l.w.Write(p[:l.remaining]); err != nil {
			return 0, err
		}
		l.remaining = 0
		return len(p), nil
	}
	l.remaining -= len(p)
	return l.w.Write(p)
}

// tailWriter keeps the last max bytes written to it, for output whose useful
// part comes at the end.
type tailWriter struct {
	buf []byte
	max int
}

func (t *tailWriter) Write(p []byte) (int, error) {
	t.buf = append(t.buf, p...)
	if over := len(t.buf) - t.max; over > 0 {
		t.buf = append(t.buf[:0], t.buf[over:]...)
	}
	return len(p), nil
}

// causeLine picks the line of a tool's stderr that explains its failure: the
// last one that names an error or exception, else the last line. The first
// line is often a warning that has nothing to do with it.
func causeLine(s string) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		l := strings.ToLower(lines[i])
		if strings.Contains(l, "error:") || strings.Contains(l, "exception:") {
			return strings.TrimSpace(lines[i])
		}
	}
	return strings.TrimSpace(lines[len(lines)-1])
}
