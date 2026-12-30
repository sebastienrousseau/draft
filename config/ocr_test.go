// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package config

import (
	"strings"
	"testing"
)

func TestTheOCRReaderFollowsItsSettings(t *testing.T) {
	for _, tc := range []struct {
		name, url, reader string
		want              OCR
		warning           string
	}{
		{name: "default is the local Ollama", want: OCR{URL: "http://127.0.0.1:11434/v1"}},
		{name: "a vLLM server here", url: "http://localhost:8000/v1/", want: OCR{URL: "http://localhost:8000/v1"}},
		{name: "a server elsewhere is reported when used", url: "https://gpu.example.com/v1", reader: "olmocr",
			want: OCR{URL: "https://gpu.example.com/v1", Remote: true}, warning: "send it an image of each page"},
		{name: "and when auto would use it", url: "https://gpu.example.com/v1", reader: "auto",
			want: OCR{URL: "https://gpu.example.com/v1", Remote: true}, warning: "not on this machine"},
		{name: "but not when no reader uses it", url: "https://gpu.example.com/v1", reader: "pdftotext",
			want: OCR{URL: "https://gpu.example.com/v1", Remote: true}},
		{name: "a bare host is rejected", url: "gpu:8000", want: OCR{URL: "http://127.0.0.1:11434/v1"}, warning: "not an http or https URL"},
		{name: "another scheme is rejected", url: "file:///tmp/x", want: OCR{URL: "http://127.0.0.1:11434/v1"}, warning: "not an http or https URL"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("DRAFT_OCR_URL", tc.url)
			t.Setenv("DRAFT_OCR_MODEL", "")
			var warnings []string
			got := resolveOCR(func(f string, a ...any) { warnings = append(warnings, f) }, OllamaHost, tc.reader)
			if got != tc.want {
				t.Errorf("got %+v, want %+v", got, tc.want)
			}
			joined := strings.Join(warnings, "\n")
			if (tc.warning == "") != (joined == "") || !strings.Contains(joined, tc.warning) {
				t.Errorf("warnings %q, want %q", joined, tc.warning)
			}
		})
	}
	t.Setenv("DRAFT_OCR_MODEL", "olmocr")
	if got := resolveOCR(func(string, ...any) {}, OllamaHost, ""); got.Model != "olmocr" {
		t.Errorf("DRAFT_OCR_MODEL not read: %+v", got)
	}
}

// Load resolves the server after the flags, from the final OLLAMA_HOST.
func TestLoadResolvesTheOCRServer(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("OLLAMA_HOST", "127.0.0.1:9999")
	t.Setenv("DRAFT_OCR_URL", "")
	if got := Load(Flags{Reader: "auto"}).OCR.URL; got != "http://127.0.0.1:9999/v1" {
		t.Errorf("OCR.URL = %q", got)
	}
}
