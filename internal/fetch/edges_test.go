// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package fetch

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A client left with no arXiv endpoint asks arXiv itself, not an empty host.
func TestArXivDefaultsToThePublicEndpoint(t *testing.T) {
	got, err := (&Client{}).pdfURLs(context.Background(), Remote{Kind: KindArXiv, ID: "2604.05018"})
	if err != nil || len(got) != 1 || got[0] != ArXivPDF+"2604.05018" {
		t.Errorf("pdfURLs = %q, %v; want %q", got, err, ArXivPDF+"2604.05018")
	}
}

// A fetched PDF that cannot be saved is an error, not a path to nothing.
func TestFetchFailsWhenTheFileCannotBeSaved(t *testing.T) {
	srv, c := testServer(t, func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(fakePDF)) })
	r := Remote{Kind: KindURL, ID: srv.URL + "/a.pdf"}
	dir := t.TempDir()
	sum := sha256.Sum256([]byte(fakePDF))
	// A directory where the file belongs: the rename into place must fail.
	dest := filepath.Join(dir, slug(r)+"-"+hex.EncodeToString(sum[:])[:8]+".pdf")
	if err := os.MkdirAll(filepath.Join(dest, "occupied"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got, err := c.Fetch(context.Background(), r, dir); err == nil {
		t.Fatalf("Fetch = %+v, want an error", got)
	}
}

// A body cut off before its declared length is a failed download, never a
// shorter PDF.
func TestFetchReportsATruncatedBody(t *testing.T) {
	srv, c := testServer(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", "1000")
		_, _ = w.Write([]byte(fakePDF))
	})
	_, err := c.Fetch(context.Background(), Remote{Kind: KindURL, ID: srv.URL + "/a.pdf"}, t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "EOF") {
		t.Fatalf("err = %v, want an unexpected EOF", err)
	}
}

// A request that cannot be built is refused before anything is dialled.
func TestGetRefusesARequestItCannotBuild(t *testing.T) {
	var noContext context.Context
	if _, _, err := (&Client{}).get(noContext, "https://example.org/a.pdf", 1); err == nil || !strings.Contains(err.Error(), "nil Context") {
		t.Fatalf("err = %v, want the nil context refused", err)
	}
}
