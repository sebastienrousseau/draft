// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package config

import (
	"net/url"
	"strings"
)

// OCR is where the olmocr and auto readers send page images: an OpenAI-style
// chat completions endpoint and a model. Empty fields take internal/pdf's
// defaults.
type OCR struct {
	URL    string // DRAFT_OCR_URL; default OLLAMA_HOST's /v1
	Model  string // DRAFT_OCR_MODEL; default pdf.DefaultOCRModel
	Remote bool   // the endpoint is not on this machine
}

// resolveOCR reads DRAFT_OCR_URL and DRAFT_OCR_MODEL. An endpoint that is
// not a valid http or https URL is replaced by the local Ollama's, as
// OLLAMA_HOST is. One off this machine is reported when the reader would
// use it, because every page it reads is sent there as an image.
func resolveOCR(warn func(string, ...any), ollamaHost, reader string) OCR {
	o := OCR{URL: ollamaHost + "/v1", Model: env("DRAFT_OCR_MODEL", "")}
	if raw := env("DRAFT_OCR_URL", ""); raw != "" {
		if u, ok := httpURL(raw); ok {
			o.URL = strings.TrimRight(u.String(), "/")
		} else {
			warn("DRAFT_OCR_URL %q is not an http or https URL; using %s", raw, o.URL)
		}
	}
	if u, err := url.Parse(o.URL); err == nil && !isLoopback(u.Hostname()) {
		o.Remote = true
	}
	if o.Remote && (reader == "olmocr" || reader == "auto") {
		warn("the OCR server %s is not on this machine: --reader olmocr and auto send it an image of each page they read", o.URL)
	}
	return o
}

// httpURL parses an absolute http or https URL with a host.
func httpURL(raw string) (*url.URL, bool) {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return nil, false
	}
	return u, true
}
