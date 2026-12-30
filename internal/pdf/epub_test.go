// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pdf

import (
	"archive/zip"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	container = `<?xml version="1.0"?>
<container xmlns="urn:oasis:names:tc:opendocument:xmlns:container" version="1.0">
  <rootfiles><rootfile full-path="OEBPS/content.opf" media-type="application/oebps-package+xml"/></rootfiles>
</container>`
	// The manifest lists chapter two first; the spine, which decides the
	// reading order, puts it second. The cover image sits in the spine too.
	opf = `<?xml version="1.0"?>
<package xmlns="http://www.idpf.org/2007/opf" version="3.0">
  <manifest>
    <item id="c2" href="text/chapter%202.xhtml" media-type="application/xhtml+xml"/>
    <item id="c1" href="text/one.xhtml" media-type="application/xhtml+xml"/>
    <item id="nav" href="nav.xhtml" media-type="application/xhtml+xml" properties="nav"/>
    <item id="cover" href="cover.jpg" media-type="image/jpeg"/>
  </manifest>
  <spine><itemref idref="cover"/><itemref idref="c1"/><itemref idref="c2"/></spine>
</package>`
	chapter1 = `<?xml version="1.0" encoding="utf-8"?><html xmlns="http://www.w3.org/1999/xhtml"><head><title>One</title></head>
<body><h1>Chapter one</h1><p>The first result was 0.74.</p></body></html>`
	chapter2 = `<html xmlns="http://www.w3.org/1999/xhtml"><body><h1>Chapter two</h1><p>The second result was 0.82.</p></body></html>`
)

func writeEPUB(t *testing.T, files map[string]string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "book.epub")
	f, err := os.Create(p)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	for name, body := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	return p
}

func book() map[string]string {
	return map[string]string{
		"mimetype":                   "application/epub+zip",
		"META-INF/container.xml":     container,
		"OEBPS/content.opf":          opf,
		"OEBPS/text/one.xhtml":       chapter1,
		"OEBPS/text/chapter 2.xhtml": chapter2,
		"OEBPS/nav.xhtml":            "<html><body><nav>Table of contents</nav></body></html>",
	}
}

func TestEPUBReadsChaptersInSpineOrder(t *testing.T) {
	got, err := Extract(context.Background(), writeEPUB(t, book()))
	if err != nil {
		t.Fatal(err)
	}
	one, two := strings.Index(got, "The first result was 0.74."), strings.Index(got, "The second result was 0.82.")
	if one < 0 || two < 0 || one > two {
		t.Fatalf("chapters missing or out of order:\n%s", got)
	}
	if !strings.Contains(got, "# Chapter one") || strings.Contains(got, "Table of contents") || strings.Contains(got, "One\n") {
		t.Errorf("headings, nav or titles wrong:\n%s", got)
	}
}

func TestAnUnreadableEPUBSaysWhy(t *testing.T) {
	cases := map[string]struct {
		edit func(map[string]string)
		want string
	}{
		"encrypted":       {func(b map[string]string) { b["META-INF/encryption.xml"] = "<encryption/>" }, "DRM"},
		"no container":    {func(b map[string]string) { delete(b, "META-INF/container.xml") }, "META-INF/container.xml is missing"},
		"bad container":   {func(b map[string]string) { b["META-INF/container.xml"] = "<container><rootfiles>" }, "META-INF/container.xml:"},
		"no rootfile":     {func(b map[string]string) { b["META-INF/container.xml"] = "<container/>" }, "names no package file"},
		"no package":      {func(b map[string]string) { delete(b, "OEBPS/content.opf") }, "OEBPS/content.opf is missing"},
		"empty spine":     {func(b map[string]string) { b["OEBPS/content.opf"] = "<package><spine/></package>" }, "lists no chapters"},
		"missing chapter": {func(b map[string]string) { delete(b, "OEBPS/text/one.xhtml") }, "OEBPS/text/one.xhtml is missing"},
		"chapters say nil": {func(b map[string]string) {
			b["OEBPS/text/one.xhtml"], b["OEBPS/text/chapter 2.xhtml"] = "<nav>x</nav>", ""
		}, ErrNoTextLayer.Error()},
	}
	for name, tc := range cases {
		b := book()
		tc.edit(b)
		_, err := Extract(context.Background(), writeEPUB(t, b))
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: err = %v; want %q", name, err, tc.want)
		}
	}
	if _, err := Extract(context.Background(), writeEPUB(t, map[string]string{"META-INF/encryption.xml": ""})); !errors.Is(err, ErrEncryptedEPUB) {
		t.Errorf("encrypted is not ErrEncryptedEPUB: %v", err)
	}
}

func TestEPUBThatIsNotAZipIsRefused(t *testing.T) {
	p := filepath.Join(t.TempDir(), "book.epub")
	if err := os.WriteFile(p, []byte("not a zip"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Extract(context.Background(), p); err == nil || !strings.Contains(err.Error(), "reading book.epub") {
		t.Errorf("err = %v", err)
	}
}

func TestEPUBUnpackingIsCapped(t *testing.T) {
	b := book()
	b["OEBPS/text/one.xhtml"] = strings.Replace(chapter1, "<p>", strings.Repeat(" ", 100_000)+"<p>", 1)
	p := writeEPUB(t, b)
	info, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	// Larger than the archive, smaller than what it unpacks to: the case a
	// zip bomb is built for.
	if _, err := readEPUBLimit(p, info.Size()+200); err == nil || !strings.Contains(err.Error(), "unpacks to more than") {
		t.Errorf("err = %v", err)
	}
	if _, err := readEPUBLimit(p, info.Size()-1); err == nil || !strings.Contains(err.Error(), "the limit is") {
		t.Errorf("an archive over the limit: %v", err)
	}
	if _, err := readEPUBLimit(p, 200_000); err != nil {
		t.Errorf("within the limit: %v", err)
	}
}

func TestEPUBWithACorruptChapterIsRefused(t *testing.T) {
	for name, header := range map[string]*zip.FileHeader{
		// An unknown compression method fails when the entry is opened.
		"unknown method": {Name: "OEBPS/text/one.xhtml", Method: 99, CRC32: 0, CompressedSize64: uint64(len(chapter1)), UncompressedSize64: uint64(len(chapter1))},
		// A wrong checksum fails when the entry has been read.
		"bad checksum": {Name: "OEBPS/text/one.xhtml", Method: zip.Store, CRC32: 1, CompressedSize64: uint64(len(chapter1)), UncompressedSize64: uint64(len(chapter1))},
	} {
		p := filepath.Join(t.TempDir(), "book.epub")
		f, err := os.Create(p)
		if err != nil {
			t.Fatal(err)
		}
		zw := zip.NewWriter(f)
		b := book()
		delete(b, "OEBPS/text/one.xhtml")
		for n, body := range b {
			w, _ := zw.Create(n)
			_, _ = w.Write([]byte(body))
		}
		w, err := zw.CreateRaw(header)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write([]byte(chapter1))
		if err := zw.Close(); err != nil {
			t.Fatal(err)
		}
		_ = f.Close()
		if _, err := Extract(context.Background(), p); err == nil || !strings.Contains(err.Error(), "OEBPS/text/one.xhtml: ") {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}
