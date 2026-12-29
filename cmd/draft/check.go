// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/sebastienrousseau/draft/check"
	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/internal/extractcache"
	"github.com/sebastienrousseau/draft/internal/fetch"
	"github.com/sebastienrousseau/draft/internal/pdf"
	"github.com/sebastienrousseau/draft/prompt"
	"github.com/sebastienrousseau/draft/refs"
	"github.com/sebastienrousseau/draft/refs/bibtex"
	"github.com/sebastienrousseau/draft/refs/resolve"
	"github.com/sebastienrousseau/draft/refs/support"
)

// checkOptions is what `draft check` is asked to do.
type checkOptions struct {
	sources, bib, data, zotero, reader, failOn, recordPath string
	offline, jsonOut, sarifOut, htmlOut, noSupport         bool
	files                                                  []string
}

var invisiblePDFCue = regexp.MustCompile(`\b(?:3\s+Tr|0(?:\.0+)?\s+Tf|1(?:\.0+)?\s+1(?:\.0+)?\s+1(?:\.0+)?\s+rg|1(?:\.0+)?\s+g)\b`)

// checkAlternateExtract extracts layout text from a PDF when invisible-ink
// rendering operators appear in the file and Docling is installed (P1.20).
var checkAlternateExtract = func(ctx context.Context, path, primaryReader string) string {
	if primaryReader != pdf.ReaderPDFToText || !strings.EqualFold(filepath.Ext(path), ".pdf") {
		return ""
	}
	raw, err := os.ReadFile(path)
	if err != nil || !invisiblePDFCue.Match(raw) {
		return ""
	}
	if _, err := exec.LookPath("docling"); err != nil {
		return ""
	}
	alt, err := pdf.ExtractReader(ctx, path, pdf.ReaderDocling, pdf.OCRServer{})
	if err != nil {
		return ""
	}
	return alt
}

// checkHTTP is the HTTP client `draft check` asks lookups with, and
// checkAttempts the tries of each request (0 is the fetcher's default); a
// test replaces both.
var (
	checkHTTP     = &http.Client{}
	checkAttempts = 0
	// checkDownloadHTTP fetches full texts at addresses records give,
	// through the fetch guard.
	checkDownloadHTTP = fetch.Guarded()
)

// runCheck is `draft check`: verify manuscripts draft did not write.
func runCheck(argv []string, stdout, stderr io.Writer) int {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	return checkWith(ctx, argv, stdout, stderr)
}

// checkWith is the check under ctx, so `draft serve` can stop one whose
// client cancelled it.
func checkWith(ctx context.Context, argv []string, stdout, stderr io.Writer) int {
	o, code := parseCheck(argv, stderr)
	if code >= 0 {
		return code
	}
	cfg := config.Load(config.Flags{Reader: o.reader})
	cfg.Version = version
	opts, err := checkSetup(ctx, cfg, o)
	if err != nil {
		fmt.Fprintln(stderr, "draft check:", err)
		return check.ExitUsage
	}
	var reports []check.Report
	ocr := pdf.OCRServer{URL: cfg.OCR.URL, Model: cfg.OCR.Model, Cache: extractcache.Open(cfg.CacheDir)}
	for _, f := range o.files {
		text, err := pdf.ExtractReader(ctx, f, cfg.Reader, ocr)
		if err != nil {
			fmt.Fprintf(stderr, "draft check: %s: %v\n", f, err)
			return check.ExitUsage
		}
		fileOpts := opts
		fileOpts.AlternateText = checkAlternateExtract(ctx, f, cfg.Reader)
		reports = append(reports, check.Check(ctx, f, text, fileOpts))
	}
	if o.recordPath != "" {
		if err := writeCheckRecordFile(reports[0], o.files[0], o.failOn, o.recordPath); err != nil {
			fmt.Fprintln(stderr, "draft check:", err)
			return check.ExitUsage
		}
	}
	if err := writeReports(reports, o, stdout); err != nil {
		fmt.Fprintln(stderr, "draft check:", err)
		return check.ExitUsage
	}
	return worstExit(reports, o.failOn)
}

// parseCheck reads the subcommand's flags; code is -1 when the check should
// run, else the exit code to return.
func parseCheck(argv []string, stderr io.Writer) (checkOptions, int) {
	var o checkOptions
	fs := newCheckFlagSet(&o, stderr)
	if code, stop := parseFlags(fs, argv); stop {
		return o, code
	}
	o.files = fs.Args()
	switch {
	case len(o.files) == 0:
		fmt.Fprintln(stderr, "usage: draft check [flags] paper.pdf|paper.tex|paper.md|paper.docx ...")
		return o, check.ExitUsage
	case !check.ValidFailOn(o.failOn):
		fmt.Fprintf(stderr, "draft check: --fail-on %q: want fabricated, unsupported or any\n", o.failOn)
		return o, check.ExitUsage
	case countFormats(o.jsonOut, o.sarifOut, o.htmlOut) > 1:
		fmt.Fprintln(stderr, "draft check: choose at most one of --json, --sarif and --html")
		return o, check.ExitUsage
	case o.recordPath != "" && len(o.files) != 1:
		fmt.Fprintln(stderr, "draft check: --record accepts exactly one manuscript")
		return o, check.ExitUsage
	}
	return o, -1
}

func countFormats(flags ...bool) int {
	n := 0
	for _, f := range flags {
		if f {
			n++
		}
	}
	return n
}

func writeCheckRecordFile(rep check.Report, sourcePath, failOn, recordPath string) error {
	raw, err := os.ReadFile(sourcePath)
	if err != nil {
		return err
	}
	sum := sha256.Sum256(bytes.Clone(raw))
	return rep.WriteRecord(recordPath, hex.EncodeToString(sum[:]), failOn)
}

// newCheckFlagSet declares the subcommand's flags, storing each into o.
func newCheckFlagSet(o *checkOptions, stderr io.Writer) *flag.FlagSet {
	fs := flag.NewFlagSet("draft check", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.StringVar(&o.sources, "sources", "", "folder of local copies of cited works, named by arXiv id, DOI (/ as _), key or label")
	fs.StringVar(&o.bib, "bib", "", "BibTeX file of the manuscript's references, which you vouch for")
	fs.StringVar(&o.data, "data", "", "data file every number the manuscript states must appear in")
	fs.StringVar(&o.zotero, "zotero", "", "Zotero data folder to resolve references against, offline")
	fs.StringVar(&o.reader, "reader", "", "document reader: "+pdf.ReaderList())
	fs.StringVar(&o.failOn, "fail-on", check.FailFabricated, "exit 1 at this level: fabricated, unsupported (any error) or any")
	fs.BoolVar(&o.offline, "offline", false, "use local sources only (--bib, --zotero, --sources); send nothing over the network")
	fs.BoolVar(&o.jsonOut, "json", false, "write the report as JSON (draft.check-report/v1)")
	fs.BoolVar(&o.sarifOut, "sarif", false, "write the report as SARIF 2.1.0, for code scanning")
	fs.BoolVar(&o.htmlOut, "html", false, "write a self-contained HTML report")
	fs.StringVar(&o.recordPath, "record", "", "write a draft.verification-record/v1 check receipt to this file")
	fs.BoolVar(&o.noSupport, "no-support", false, "do not ask a model whether cited works support their sentences")
	return fs
}

// checkSetup builds the lookups, texts, supporter and data the check uses.
func checkSetup(ctx context.Context, cfg config.Config, o checkOptions) (check.Options, error) {
	opts := check.Options{Offline: o.offline, Generator: "draft " + version}
	if err := localLookups(ctx, o, &opts); err != nil {
		return opts, err
	}
	cache := extractcache.Open(cfg.CacheDir)
	texts := check.SourceTexts{Dir: o.sources, Extract: pdf.Extract}
	if !o.offline {
		f := func(interval time.Duration, header map[string]string) *resolve.Fetcher {
			return &resolve.Fetcher{Client: checkHTTP, UserAgent: "draft/" + version, Interval: interval, Cache: cache, Header: header, Attempts: checkAttempts}
		}
		crossref := &resolve.Crossref{Fetcher: f(time.Second, nil), Mailto: cfg.References.CrossrefMailto}
		opts.Lookups = append(opts.Lookups, &resolve.ArXiv{Fetcher: f(3*time.Second, nil)}, crossref,
			&resolve.OpenAlex{Fetcher: f(200*time.Millisecond, resolve.OpenAlexHeader(cfg.References.OpenAlexKey))})
		if key := cfg.References.SemanticScholarKey; key != "" {
			opts.Lookups = append(opts.Lookups, &resolve.SemanticScholar{Fetcher: f(1100*time.Millisecond, map[string]string{"x-api-key": key})})
		}
		doi := f(time.Second, nil)
		opts.DOIExists = func(ctx context.Context, d string) (bool, error) { return doi.DOIExists(ctx, "", d) }
		opts.MissingFrom = crossref.MissingFrom
		texts.Download = downloader(&resolve.Fetcher{Client: checkDownloadHTTP, UserAgent: "draft/" + version, Interval: time.Second, MaxBody: 64 << 20, Attempts: checkAttempts})
	}
	opts.Texts = texts
	if !o.noSupport {
		// ChainFor always ends in Ollama, so there is always a chain to ask;
		// an engine that is not running fails the question, which the check
		// reports per claim.
		opts.Supporter = chainSupporter(engine.ChainFor(cfg, engine.KindEdit))
	}
	if o.data != "" {
		b, err := os.ReadFile(o.data)
		if err != nil {
			return opts, err
		}
		if opts.Data, err = dataText(o.data, b); err != nil {
			return opts, err
		}
	}
	return opts, nil
}

// localLookups adds the user's .bib and Zotero library, which send nothing.
func localLookups(ctx context.Context, o checkOptions, opts *check.Options) error {
	if o.bib != "" {
		records, body, err := readBibFile(o.bib)
		if err != nil {
			return err
		}
		opts.Bib = records
		opts.Lookups = append(opts.Lookups, &resolve.BibFile{Records: records, Body: body})
	}
	if o.zotero != "" {
		lib, err := resolve.Zotero(ctx, o.zotero)
		if err != nil {
			return err
		}
		opts.Lookups = append(opts.Lookups, lib)
	}
	return nil
}

func readBibFile(path string) ([]refs.Reference, []byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}
	entries, err := bibtex.Parse(string(data))
	if err != nil && len(entries) == 0 {
		return nil, nil, fmt.Errorf("%s: %w", path, err)
	}
	return refs.FromBibTeX(entries, filepath.Base(path)), data, nil
}

func downloader(f *resolve.Fetcher) func(context.Context, string) (string, error) {
	return func(ctx context.Context, u string) (string, error) {
		body, err := f.Get(ctx, u)
		if err != nil {
			return "", err
		}
		return check.ReadPDF(ctx, body, pdf.Extract)
	}
}

// chainSupporter asks the edit chain's engines in turn.
type chainSupporter []engine.Engine

func (c chainSupporter) Support(ctx context.Context, claim string, passages []string) (string, error) {
	req := engine.Request{Kind: engine.KindEdit, Prompt: prompt.Support(claim, support.Join(passages)), Temperature: 0.1, NumPredict: 400}
	var errs []error
	for _, e := range c {
		res, err := e.Generate(ctx, req)
		if err == nil {
			return res.Text, nil
		}
		errs = append(errs, fmt.Errorf("%s: %w", e.Name(), err))
	}
	return "", errors.Join(errs...)
}

// writeReports writes one report per manuscript: JSON lines, one SARIF log
// with a run each, or text.
func writeReports(reports []check.Report, o checkOptions, w io.Writer) error {
	if o.sarifOut {
		return check.WriteSARIF(w, version, reports...)
	}
	if o.htmlOut {
		return check.WriteHTML(w, o.failOn, reports...)
	}
	for _, r := range reports {
		var err error
		if o.jsonOut {
			err = r.WriteJSON(w)
		} else {
			err = r.WriteText(w, o.failOn)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// worstExit is the exit code over every report: findings first, then an
// incomplete check, then clean.
func worstExit(reports []check.Report, failOn string) int {
	worst := check.ExitClean
	for _, r := range reports {
		code := r.Exit(failOn)
		if code == check.ExitFindings || (code == check.ExitUnavailable && worst == check.ExitClean) {
			worst = code
		}
	}
	return worst
}

// isCheck reports whether argv asks for the check subcommand. A source file
// literally named "check" is passed as ./check.
func isCheck(argv []string) bool {
	return len(argv) > 0 && strings.TrimSpace(argv[0]) == "check"
}
