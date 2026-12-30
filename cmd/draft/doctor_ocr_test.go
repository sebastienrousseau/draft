// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"errors"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/internal/pdf"
)

func TestDoctorReportsTheOCRServer(t *testing.T) {
	served := func(pdf.OCRServer) error { return nil }
	missing := func(pdf.OCRServer) error {
		return errors.New("http://127.0.0.1:11434/v1 does not serve m (ollama pull m)")
	}
	noPdftoppm := func(name string) (string, error) {
		if name == "pdftoppm" {
			return "", errors.New("not found")
		}
		return "/usr/bin/" + name, nil
	}
	cases := []struct {
		name     string
		reader   string
		remote   bool
		served   func(pdf.OCRServer) error
		lookPath func(string) (string, error)
		code     int
		want     []string
	}{
		{"not chosen: noted, never probed", "", false, nil, nil, 0, []string{"--  olmocr", "optional"}},
		{"served here", pdf.ReaderOlmOCR, false, served, nil, 0, []string{"ok  olmocr", "on this machine"}},
		{"served elsewhere", pdf.ReaderAuto, true, served, nil, 0, []string{"off this machine: page images are sent there"}},
		{"model not pulled", pdf.ReaderOlmOCR, false, missing, nil, 1, []string{"!!  olmocr", "ollama pull m", "or drop --reader olmocr"}},
		{"no pdftoppm", pdf.ReaderAuto, false, served, noPdftoppm, 1, []string{"!!  pdftoppm"}},
	}
	for _, c := range cases {
		cfg := doctorConfig(t)
		cfg.Reader = c.reader
		cfg.OCR = config.OCR{URL: "http://127.0.0.1:11434/v1", Remote: c.remote}
		p := healthyProbes()
		p.ocrServed = c.served
		if c.lookPath != nil {
			p.lookPath = c.lookPath
		}
		var out strings.Builder
		if code := runDoctor(cfg, p, &out); code != c.code {
			t.Errorf("%s: exit %d, want %d\n%s", c.name, code, c.code, out.String())
		}
		for _, w := range c.want {
			if !strings.Contains(out.String(), w) {
				t.Errorf("%s: report lacks %q:\n%s", c.name, w, out.String())
			}
		}
	}
}
