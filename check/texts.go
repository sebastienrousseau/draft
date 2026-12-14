// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package check

import (
	"bytes"
	"context"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/sebastienrousseau/draft/refs"
	"github.com/sebastienrousseau/draft/refs/resolve"
	"github.com/sebastienrousseau/draft/refs/support"
)

// minFullText is the least a full text must give to count as one: less is
// a cover page or an error page.
const minFullText = 2000

// SourceTexts reads cited works: a local copy in Dir first, then the full
// text the work's record points at, then its abstract.
type SourceTexts struct {
	// Dir holds local copies of cited works, named by arXiv id
	// ("2306.05685.pdf"), DOI with "/" as "_" ("10.1145_363235.363259.pdf"),
	// BibTeX key or list label ("12.pdf").
	Dir string
	// Extract reads a local file's text (internal/pdf.Extract).
	Extract func(ctx context.Context, path string) (string, error)
	// Download reads a full text at an address, or is nil when the check
	// may not use the network.
	Download func(ctx context.Context, url string) (string, error)
}

// Text is the most of the cited work there is to read, and its tier.
func (s SourceTexts) Text(ctx context.Context, ref refs.Reference, work *resolve.Work) (string, string) {
	if t := s.local(ctx, ref, work); t != "" {
		return t, support.FullText
	}
	if t := s.recorded(ctx, work); t != "" {
		return t, support.FullText
	}
	if work != nil && strings.TrimSpace(work.Abstract) != "" {
		return work.Abstract, support.Abstract
	}
	if strings.TrimSpace(ref.Abstract) != "" {
		return ref.Abstract, support.Abstract
	}
	return "", support.Metadata
}

// local is the text of the cited work's copy in Dir, if there is one.
func (s SourceTexts) local(ctx context.Context, ref refs.Reference, work *resolve.Work) string {
	if s.Dir == "" || s.Extract == nil {
		return ""
	}
	entries, err := os.ReadDir(s.Dir)
	if err != nil {
		return ""
	}
	names := localNames(ref, work)
	for _, e := range entries {
		stem := strings.TrimSuffix(e.Name(), filepath.Ext(e.Name()))
		if !e.IsDir() && names[strings.ToLower(stem)] {
			return s.extract(ctx, filepath.Join(s.Dir, e.Name()))
		}
	}
	return ""
}

// localNames are the file stems a local copy of the work may have.
func localNames(ref refs.Reference, work *resolve.Work) map[string]bool {
	names := map[string]bool{}
	add := func(s string) {
		if s = strings.ToLower(strings.TrimSpace(s)); s != "" {
			names[s] = true
		}
	}
	for _, id := range []string{ref.ArXiv, ref.DOI, ref.Key, ref.Label} {
		add(id)
		add(arxivBase(id))
		add(strings.ReplaceAll(id, "/", "_"))
	}
	if work != nil {
		add(arxivBase(work.ArXiv))
		add(strings.ReplaceAll(work.DOI, "/", "_"))
	}
	return names
}

// recorded is the text at the work's full-text location: a local file a
// library names, or an address when the check may download.
func (s SourceTexts) recorded(ctx context.Context, work *resolve.Work) string {
	if work == nil || work.FullText == "" {
		return ""
	}
	u, err := url.Parse(work.FullText)
	if err == nil && (u.Scheme == "https" || u.Scheme == "http") {
		// The address is a third party's data: plain HTTP is not read.
		if s.Download == nil || u.Scheme != "https" {
			return ""
		}
		text, err := s.Download(ctx, work.FullText)
		return enough(text, err)
	}
	return s.extract(ctx, work.FullText)
}

func (s SourceTexts) extract(ctx context.Context, path string) string {
	if s.Extract == nil {
		return ""
	}
	text, err := s.Extract(ctx, path)
	return enough(text, err)
}

func enough(text string, err error) string {
	if err != nil || len(text) < minFullText {
		return ""
	}
	return text
}

// ReadPDF writes body to a temporary file and reads its text with extract;
// body must be a PDF, so a login page or an error page is refused rather
// than read as the work.
func ReadPDF(ctx context.Context, body []byte, extract func(context.Context, string) (string, error)) (string, error) {
	if !bytes.HasPrefix(body, []byte("%PDF-")) {
		return "", errNotPDF
	}
	tmp, err := os.CreateTemp("", "draft-check-*.pdf")
	if err != nil {
		return "", err
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	_, err = tmp.Write(body)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return "", err
	}
	return extract(ctx, tmp.Name())
}

var errNotPDF = errors.New("the answer is not a PDF")
