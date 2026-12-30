// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/internal/brand"
	"github.com/sebastienrousseau/draft/internal/memguard"
	"github.com/sebastienrousseau/draft/internal/pdf"
	"github.com/sebastienrousseau/draft/internal/sandbox"
)

// probes are the environment lookups the doctor performs, injectable so the
// report can be tested without a particular machine's tooling installed.
type probes struct {
	lookPath func(string) (string, error)
	ollamaUp func(string) bool
	// ollamaModels lists the models the server has pulled.
	ollamaModels func(string) ([]string, error)
	writable     func(string) error
	goos         string
	providerOK   func(string) bool
	ocrServed    func(pdf.OCRServer) error
	offline      func() error
	// memory is the machine's physical memory in bytes.
	memory     func() (uint64, error)
	freeMemory func() (uint64, error)
}

func defaultProbes() probes {
	mem := memguard.Probe{GOOS: runtime.GOOS, Run: commandOutput, Read: os.ReadFile}
	return probes{
		lookPath:     exec.LookPath,
		ollamaUp:     engine.IsOllamaRunning,
		ollamaModels: engine.OllamaModels,
		writable:     dirWritable,
		goos:         runtime.GOOS,
		providerOK:   engine.IsAvailable,
		ocrServed:    func(s pdf.OCRServer) error { return pdf.OCRModelServed(context.Background(), s) },
		offline:      sandbox.Check,
		memory: func() (uint64, error) {
			n, err := mem.Total()
			return uint64(n), err
		},
		freeMemory: func() (uint64, error) {
			n, err := mem.Free()
			return uint64(n), err
		},
	}
}

// dirWritable reports whether a directory can be created and written to. The
// drafts directory is the one place a run must not discover a problem after
// spending ten minutes on a model.
func dirWritable(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".draft-write-probe-*")
	if err != nil {
		return err
	}
	name := f.Name()
	_ = f.Close()
	return os.Remove(name)
}

// runDoctor reports whether this machine can run draft, and returns a process
// exit code: 0 when a draft could be produced now, 1 when something required
// is missing.
//
// Every requirement was previously discovered at failure time — after the user
// had committed to a run. --dry-run proves a source is readable; this proves
// the machine is ready.
func runDoctor(cfg config.Config, p probes, w io.Writer) int {
	w = brand.Writer(w)
	head := func(s string) string { return brand.Title.Render(s) }
	dim := func(s string) string { return brand.Help.Render(s) }

	row := func(status, label, detail string) {
		fmt.Fprintf(w, "  %-3s %-22s %s\n", status, label, dim(detail))
	}

	fmt.Fprintf(w, "%s\n", head("SOURCE TOOLING"))
	pdfOK := doctorSourceTools(p, row)
	readerFix := doctorReaders(cfg, p, row)

	fmt.Fprintf(w, "\n%s\n", head("BACKENDS"))
	backendOK := doctorBackends(cfg, p, row)
	doctorOffline(p, row)
	doctorMemory(p.memory, row)
	doctorMemoryProfile(cfg, p, row)

	fmt.Fprintf(w, "\n%s\n", head("PATHS"))
	pathsOK := doctorPaths(cfg, p, row)

	reportSettings(w, cfg, head, row)

	fmt.Fprintln(w)
	if why := notReady(pdfOK, readerFix, backendOK, pathsOK); why != "" {
		fmt.Fprintln(w, "  "+brand.Accent.Render("Not ready.")+" "+why)
		return 1
	}
	fmt.Fprintln(w, "  "+dim("Ready. Run `draft --dry-run <source>` to check a specific paper."))
	return 0
}

// doctorSourceTools reports the tools that read sources, and whether PDFs
// can be read.
func doctorSourceTools(p probes, row func(status, label, detail string)) bool {
	pdfOK := false
	if path, err := p.lookPath("pdftotext"); err == nil {
		pdfOK = true
		row("ok", "pdftotext", path)
	} else {
		row("!!", "pdftotext", "not on PATH — PDFs cannot be read (install Poppler)")
	}
	if p.goos != "darwin" {
		row("--", "textutil", "macOS only — DOCX sources unavailable on "+p.goos)
	} else if path, err := p.lookPath("textutil"); err == nil {
		row("ok", "textutil", path)
	} else {
		row("--", "textutil", "not on PATH — DOCX sources unavailable")
	}
	return pdfOK
}

// doctorBackends reports the session providers and Ollama, and whether any
// backend can write.
func doctorBackends(cfg config.Config, p probes, row func(status, label, detail string)) bool {
	installed := 0
	for _, prov := range engine.Providers() {
		if !p.providerOK(prov.Name) {
			continue
		}
		installed++
		detail := "session provider"
		if prov.Experimental {
			detail += " (experimental; auto mode skips it without --experimental)"
		}
		row("ok", prov.Name, detail)
	}
	if installed == 0 {
		row("--", "session providers", "none installed — draft will use Ollama")
	}
	// Ollama counts once it is installed: draft starts a server that is not
	// responding.
	switch _, err := p.lookPath("ollama"); {
	case p.ollamaUp(cfg.OllamaHost): // on PATH or not: a run only asks the server
		row("ok", "ollama", "responding at "+cfg.OllamaHost)
		// Every call to a model that is not pulled fails, so Ollama counts
		// as a backend only with all of its models.
		return doctorOllamaModels(cfg, p, row) || installed > 0
	case err != nil:
		row("--", "ollama", "not on PATH — no offline fallback")
		return installed > 0
	default:
		row("--", "ollama", "installed but not responding at "+cfg.OllamaHost+" (draft will start it)")
	}
	return true
}

// doctorOllamaModels reports each model draft would ask Ollama for that it
// has not pulled, and whether all of them are there. A list it cannot read
// is reported but not held against the machine.
func doctorOllamaModels(cfg config.Config, p probes, row func(status, label, detail string)) bool {
	pulled, err := p.ollamaModels(cfg.OllamaHost)
	if err != nil {
		row("--", "ollama models", "could not list its models: "+err.Error())
		return true
	}
	have := map[string]bool{}
	for _, name := range pulled {
		have[name] = true
	}
	ok := true
	for _, m := range ollamaModelsWanted(cfg) {
		if !have[m] && !have[m+":latest"] {
			ok = false
			row("!!", "ollama model", m+" is not pulled; run: ollama pull "+m)
		}
	}
	return ok
}

// ollamaModelsWanted is each distinct model the Ollama stages are set to use.
func ollamaModelsWanted(cfg config.Config) []string {
	var out []string
	seen := map[string]bool{"": true}
	for _, m := range []string{cfg.ExtractModel, cfg.OllamaModel, cfg.EditModel} {
		if !seen[m] {
			seen[m] = true
			out = append(out, m)
		}
	}
	return out
}

// doctorPaths reports the directories a run writes to, and whether the ones
// it needs are writable. The cache is optional.
func doctorPaths(cfg config.Config, p probes, row func(status, label, detail string)) bool {
	pathsOK := true
	for _, d := range []struct{ label, dir string }{
		{"drafts (--out)", cfg.DraftsDir},
		{"sources", cfg.SourcesDir},
	} {
		if err := p.writable(d.dir); err != nil {
			pathsOK = false
			row("!!", d.label, d.dir+" — "+err.Error())
			continue
		}
		row("ok", d.label, d.dir)
	}
	if cfg.CacheDir == "" {
		row("--", "cache", "disabled; every run re-extracts")
	} else if err := p.writable(cfg.CacheDir); err != nil {
		row("--", "cache", cfg.CacheDir+" — "+err.Error()+" (runs will not be cached)")
	} else {
		row("ok", "cache", cfg.CacheDir)
	}
	return pathsOK
}

// doctorReaders reports the optional readers and returns what the chosen one
// still needs, or "" when it can run.
func doctorReaders(cfg config.Config, p probes, row func(status, label, detail string)) string {
	fix := ""
	if path, err := p.lookPath("docling"); err == nil {
		row("ok", "docling", path+" (--reader docling: tables and structure, slower)")
	} else if cfg.Reader == "docling" {
		row("!!", "docling", "--reader docling was requested but docling is not on PATH")
		fix = "Install Docling (uv tool install docling) or drop --reader docling."
	} else {
		row("--", "docling", "not on PATH — --reader docling unavailable (optional)")
	}
	if !doctorOCR(cfg, p, row) {
		fix = "Pull the model and start its server (marked !! above), or drop --reader " + cfg.Reader + "."
	}
	return fix
}

// doctorOCR reports the olmOCR server the olmocr and auto readers send
// pages to, and whether the chosen reader can run. It is asked only when one
// of them is chosen: probing a server nobody uses would slow every --doctor.
func doctorOCR(cfg config.Config, p probes, row func(status, label, detail string)) bool {
	if cfg.Reader != pdf.ReaderOlmOCR && cfg.Reader != pdf.ReaderAuto {
		row("--", "olmocr", "--reader olmocr or auto: tables and maths from page images (optional)")
		return true
	}
	ready := true
	if _, err := p.lookPath("pdftoppm"); err != nil {
		row("!!", "pdftoppm", "not on PATH — pages cannot be rendered (install Poppler)")
		ready = false
	}
	srv := pdf.OCRServer{URL: cfg.OCR.URL, Model: cfg.OCR.Model}
	if err := p.ocrServed(srv); err != nil {
		row("!!", "olmocr", err.Error())
		return false
	}
	where := "on this machine"
	if cfg.OCR.Remote {
		where = "off this machine: page images are sent there"
	}
	row("ok", "olmocr", "served at "+cfg.OCR.URL+", "+where)
	doctorOCRMemory(cfg, p.memory, row)
	return ready
}

func doctorOCRMemory(cfg config.Config, memory func() (uint64, error), row func(status, label, detail string)) {
	if cfg.OCR.Remote || memory == nil {
		return
	}
	if total, err := memory(); err == nil && total > 0 && total < config.OlmOCRRecommendedRAM {
		row("--", "olmocr memory", "under 16 GiB RAM: local olmOCR swaps heavily on unified memory (docs/memory.md)")
	}
}

// notReady is what stops this machine producing a draft now, or "" when
// nothing does. The first missing requirement is the one worth fixing first.
func notReady(pdfOK bool, readerFix string, backendOK, pathsOK bool) string {
	switch {
	case !pdfOK && !backendOK:
		return "No source tooling and no backend."
	case !pdfOK:
		return "Install Poppler for pdftotext, or supply Markdown or text sources."
	case readerFix != "":
		return readerFix
	case !backendOK:
		return "Install an agent CLI (" + strings.Join(engine.ProviderNames(), ", ") + ") or Ollama, with its models pulled."
	case !pathsOK:
		return "A required directory is not writable."
	}
	return ""
}

// reportSettings lists the choices a run will make that are not about this
// machine: which backend does what, and who the articles are published as.
// None of them blocks a run.
func reportSettings(w io.Writer, cfg config.Config, head func(string) string, row func(status, label, detail string)) {
	const ok, note = "ok", "--"
	fmt.Fprintf(w, "\n%s\n", head("ROUTING"))
	for _, k := range []struct {
		label string
		kind  engine.Kind
	}{
		{"extract", engine.KindExtract},
		{"write", engine.KindWrite},
		{"edit", engine.KindEdit},
	} {
		row(note, k.label, engine.NameFor(cfg, k.kind))
	}
	if cfg.StrictNumbers {
		row(note, "strict numbers", "on — an ungrounded number fails the draft")
	}

	fmt.Fprintf(w, "\n%s\n", head("PUBLISHER"))
	if !cfg.Site.Identified() {
		row(note, "identity", "not set — frontmatter will carry no author, URLs or analytics; add a [site] section to draft.toml")
		return
	}
	row(ok, "identity", strings.TrimSpace(cfg.Site.Name+" "+cfg.Site.BaseURL))
}
