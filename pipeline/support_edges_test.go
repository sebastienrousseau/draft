// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
)

// An article that cites nothing has nothing to check: no model call and no
// line in the log claiming a check ran.
func TestCheckSupportWithNoCitationsDoesNothing(t *testing.T) {
	r, eng, events := supportRunner(t, checkingConfig(t), supportedAnswer, false)
	r.checkSupport(context.Background(), "An article with no markers at all.")
	if eng.lastEditPrompt != "" || len(events) != 0 {
		t.Errorf("the check ran: prompt %q, %d event(s)", eng.lastEditPrompt, len(events))
	}
}

// pdfClient answers every request with body as a PDF would come back.
func pdfClient(body string) *http.Client {
	return &http.Client{Transport: roundTrip(func(req *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {"application/pdf"}},
			Body: io.NopCloser(strings.NewReader(body)), Request: req}, nil
	})}
}

// A PDF that cannot be staged on disk is not read: the reader is never
// handed a path that does not exist.
func TestDownloadReportsAPDFItCannotStage(t *testing.T) {
	read := stubFullText(t, citedFullText)
	missing := filepath.Join(t.TempDir(), "missing")
	t.Setenv("TMPDIR", missing)
	t.Setenv("TMP", missing)
	t.Setenv("TEMP", missing)
	r, _, _ := supportRunner(t, checkingConfig(t), "", false)
	r.refClient = pdfClient("%PDF-1.4 fake")
	u, _ := url.Parse("https://example.org/a.pdf")
	if text, err := r.download(context.Background(), u); err == nil || !strings.Contains(err.Error(), missing) || text != "" {
		t.Errorf("download = %q, %v", text, err)
	}
	if len(*read) != 0 {
		t.Errorf("the reader was handed %q", *read)
	}
}
