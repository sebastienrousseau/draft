// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pdf

import (
	"archive/zip"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// ErrEncryptedEPUB is returned for a book whose files are encrypted, which
// is how DRM is applied to EPUB: its chapters cannot be read as text.
var ErrEncryptedEPUB = errors.New("the EPUB is encrypted (DRM); use a DRM-free copy")

// epubContainer is META-INF/container.xml, which names the package file.
type epubContainer struct {
	Rootfiles []struct {
		FullPath string `xml:"full-path,attr"`
	} `xml:"rootfiles>rootfile"`
}

// epubPackage is the package (OPF) file: the manifest lists the book's
// files, the spine the order they are read in.
type epubPackage struct {
	Items []struct {
		ID        string `xml:"id,attr"`
		Href      string `xml:"href,attr"`
		MediaType string `xml:"media-type,attr"`
	} `xml:"manifest>item"`
	Spine []struct {
		IDRef string `xml:"idref,attr"`
	} `xml:"spine>itemref"`
}

// readEPUB reads a book's chapters in reading order, each as HTML, with a
// blank line between them.
func readEPUB(_ context.Context, path, _ string) (string, error) {
	return readEPUBLimit(path, MaxSourceBytes)
}

// readEPUBLimit is readEPUB with an injectable limit on what it unpacks, so
// the refusal of a zip bomb can be tested without building one.
func readEPUBLimit(path string, limit int64) (string, error) {
	if info, err := os.Stat(path); err == nil && info.Size() > limit {
		return "", fmt.Errorf("%s is %d bytes; the limit is %d", filepath.Base(path), info.Size(), limit)
	}
	zr, err := zip.OpenReader(path)
	if err != nil {
		return "", fmt.Errorf("reading %s: %w", filepath.Base(path), err)
	}
	defer func() { _ = zr.Close() }()
	b := &epubBook{files: map[string]*zip.File{}, budget: limit}
	for _, f := range zr.File {
		b.files[f.Name] = f
	}
	text, err := b.text()
	if err != nil {
		return "", fmt.Errorf("reading %s: %w", filepath.Base(path), err)
	}
	return text, nil
}

// epubBook is an open EPUB and what may still be unpacked from it.
type epubBook struct {
	files  map[string]*zip.File
	budget int64
}

func (b *epubBook) text() (string, error) {
	if b.files["META-INF/encryption.xml"] != nil {
		return "", ErrEncryptedEPUB
	}
	chapters, err := b.spine()
	if err != nil {
		return "", err
	}
	parts := make([]string, 0, len(chapters))
	for _, name := range chapters {
		raw, err := b.read(name)
		if err != nil {
			return "", err
		}
		parts = append(parts, htmlToText(string(raw)))
	}
	text := NormaliseSpace(strings.Join(parts, "\n\n"))
	if text == "" {
		return "", ErrNoTextLayer
	}
	return text, nil
}

// spine is the archive names of the book's chapters, in reading order.
func (b *epubBook) spine() ([]string, error) {
	var c epubContainer
	if err := b.unmarshal("META-INF/container.xml", &c); err != nil {
		return nil, err
	}
	if len(c.Rootfiles) == 0 {
		return nil, errors.New("META-INF/container.xml names no package file")
	}
	opf := c.Rootfiles[0].FullPath
	var p epubPackage
	if err := b.unmarshal(opf, &p); err != nil {
		return nil, err
	}
	names := p.chapters(path.Dir(opf))
	if len(names) == 0 {
		return nil, errors.New("the package file lists no chapters")
	}
	return names, nil
}

// chapters is the archive names of the documents in the spine, in order;
// hrefs are relative to the package file's directory, dir.
func (p epubPackage) chapters(dir string) []string {
	hrefs := map[string]string{}
	for _, it := range p.Items {
		if it.MediaType == "application/xhtml+xml" || it.MediaType == "text/html" {
			hrefs[it.ID] = it.Href
		}
	}
	var names []string
	for _, ref := range p.Spine {
		href, ok := hrefs[ref.IDRef]
		if !ok {
			continue // not a document: an image or a font in the spine
		}
		if unescaped, err := url.PathUnescape(href); err == nil {
			href = unescaped
		}
		names = append(names, path.Join(dir, href))
	}
	return names
}

func (b *epubBook) unmarshal(name string, v any) error {
	raw, err := b.read(name)
	if err != nil {
		return err
	}
	if err := xml.Unmarshal(raw, v); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

// read unpacks one file, counting it against the budget: a small archive can
// expand to far more than any source draft reads.
func (b *epubBook) read(name string) ([]byte, error) {
	f := b.files[name]
	if f == nil {
		return nil, fmt.Errorf("%s is missing", name)
	}
	rc, err := f.Open()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	defer func() { _ = rc.Close() }()
	raw, err := io.ReadAll(io.LimitReader(rc, b.budget+1))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	if b.budget -= int64(len(raw)); b.budget < 0 {
		return nil, errors.New("the book unpacks to more than the source size limit")
	}
	return raw, nil
}
