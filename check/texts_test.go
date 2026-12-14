// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package check

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/refs"
	"github.com/sebastienrousseau/draft/refs/resolve"
	"github.com/sebastienrousseau/draft/refs/support"
)

var long = strings.Repeat("A full text of the cited work. ", 100)

func readFile(_ context.Context, path string) (string, error) {
	b, err := os.ReadFile(path)
	return string(b), err
}

func TestSourceTextsPreferALocalCopy(t *testing.T) {
	dir := t.TempDir()
	for name, body := range map[string]string{"2306.05685.txt": long, "10.1145_363235.363259.txt": long + "doi", "lu24.txt": long + "key", "short.txt": "cover"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(dir, "12"), 0o700); err != nil {
		t.Fatal(err)
	}
	s := SourceTexts{Dir: dir, Extract: readFile}
	cases := []struct {
		ref  refs.Reference
		work *resolve.Work
		tail string
	}{
		{refs.Reference{ArXiv: "2306.05685v2"}, nil, "work. "},
		{refs.Reference{DOI: "10.1145/363235.363259"}, nil, "doi"},
		{refs.Reference{Key: "LU24"}, nil, "key"},
		{refs.Reference{}, &resolve.Work{ArXiv: "2306.05685v4"}, "work. "},
	}
	for _, c := range cases {
		text, tier := s.Text(context.Background(), c.ref, c.work)
		if tier != support.FullText || !strings.HasSuffix(text, c.tail) {
			t.Errorf("%+v: %s %q", c.ref, tier, text[max(0, len(text)-8):])
		}
	}
	if _, tier := s.Text(context.Background(), refs.Reference{Label: "12"}, nil); tier != support.Metadata {
		t.Error("a folder was read as a copy")
	}
	if _, tier := s.Text(context.Background(), refs.Reference{Key: "short"}, nil); tier != support.Metadata {
		t.Error("a cover page counted as a full text")
	}
	if _, tier := (SourceTexts{Dir: filepath.Join(dir, "missing"), Extract: readFile}).Text(context.Background(), refs.Reference{Key: "lu24"}, nil); tier != support.Metadata {
		t.Error("a missing folder was read")
	}
}

func TestSourceTextsFallBackToTheRecordAndTheAbstract(t *testing.T) {
	local := filepath.Join(t.TempDir(), "w.txt")
	if err := os.WriteFile(local, []byte(long), 0o600); err != nil {
		t.Fatal(err)
	}
	var fetched string
	download := func(_ context.Context, u string) (string, error) {
		fetched = u
		if strings.Contains(u, "fail") {
			return "", errors.New("down")
		}
		return long, nil
	}
	s := SourceTexts{Extract: readFile, Download: download}
	if _, tier := s.Text(context.Background(), refs.Reference{}, &resolve.Work{FullText: local}); tier != support.FullText {
		t.Error("a library's file was not read")
	}
	if _, tier := s.Text(context.Background(), refs.Reference{}, &resolve.Work{FullText: "https://x.org/a.pdf"}); tier != support.FullText || fetched != "https://x.org/a.pdf" {
		t.Errorf("an address was not downloaded: %s", fetched)
	}
	if text, tier := s.Text(context.Background(), refs.Reference{}, &resolve.Work{FullText: "https://x.org/fail.pdf", Abstract: "An abstract."}); tier != support.Abstract || text != "An abstract." {
		t.Error("a failed download did not fall back to the abstract")
	}
	// A record's address is someone else's data: plain HTTP is not read.
	fetched = ""
	if _, tier := s.Text(context.Background(), refs.Reference{}, &resolve.Work{FullText: "http://x.org/a.pdf"}); tier == support.FullText || fetched != "" {
		t.Errorf("an http address was downloaded: %q", fetched)
	}
	offline := SourceTexts{Extract: readFile}
	if _, tier := offline.Text(context.Background(), refs.Reference{Abstract: "From the .bib."}, &resolve.Work{FullText: "https://x.org/a.pdf"}); tier != support.Abstract {
		t.Error("an offline check downloaded, or did not read the entry's abstract")
	}
	if _, tier := (SourceTexts{}).Text(context.Background(), refs.Reference{}, &resolve.Work{FullText: local}); tier != support.Metadata {
		t.Error("a file was read with no reader")
	}
}

func TestReadPDFRefusesWhatIsNotAPDF(t *testing.T) {
	if _, err := ReadPDF(context.Background(), []byte("<html>login</html>"), readFile); !errors.Is(err, errNotPDF) {
		t.Errorf("err = %v", err)
	}
	var read string
	text, err := ReadPDF(context.Background(), []byte("%PDF-1.4 body"), func(ctx context.Context, p string) (string, error) {
		read = p
		return readFile(ctx, p)
	})
	if err != nil || text != "%PDF-1.4 body" {
		t.Fatalf("%q %v", text, err)
	}
	if _, err := os.Stat(read); !os.IsNotExist(err) {
		t.Error("the temporary file was kept")
	}
}
