// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// pick writes n PDFs of the benchmark, an equal share from each category
// (folders under pdfs/), the earlier categories taking the remainder. Within
// a category files are ordered by the hash of their name, so the choice is
// spread over the category and fixed.
func pick(bench string, n int, w io.Writer) error {
	cats, err := categories(bench)
	if err != nil {
		return err
	}
	for i, cat := range cats {
		quota := n / len(cats)
		if i < n%len(cats) {
			quota++
		}
		if err := pickCategory(bench, cat, quota, w); err != nil {
			return err
		}
	}
	return nil
}

func categories(bench string) ([]string, error) {
	entries, err := os.ReadDir(filepath.Join(bench, "pdfs"))
	if err != nil {
		return nil, err
	}
	var cats []string
	for _, e := range entries {
		if e.IsDir() {
			cats = append(cats, e.Name())
		}
	}
	if len(cats) == 0 {
		return nil, fmt.Errorf("no categories under %s", filepath.Join(bench, "pdfs"))
	}
	return cats, nil // ReadDir sorts by name
}

func pickCategory(bench, cat string, quota int, w io.Writer) error {
	files, err := filepath.Glob(filepath.Join(bench, "pdfs", cat, "*.pdf"))
	if err != nil {
		return err
	}
	if len(files) < quota {
		return fmt.Errorf("%s has %d PDFs, fewer than its share of %d", cat, len(files), quota)
	}
	key := func(f string) string {
		h := sha256.Sum256([]byte(cat + "/" + filepath.Base(f)))
		return hex.EncodeToString(h[:])
	}
	sort.Slice(files, func(i, j int) bool { return key(files[i]) < key(files[j]) })
	for _, f := range files[:quota] {
		sum, err := fileSHA256(f)
		if err != nil {
			return err
		}
		fmt.Fprintf(w, "%s  %s/%s\n", sum, cat, filepath.Base(f))
	}
	return nil
}

func fileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// entry is one line of a subset list: a PDF, as <category>/<file>, and the
// SHA-256 it must have.
type entry struct{ sum, pdf string }

// readSubset reads a list pick wrote, the format shasum -c reads.
func readSubset(path string) ([]entry, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	var list []entry
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		sum, pdf, ok := strings.Cut(sc.Text(), "  ")
		if !ok || len(sum) != 64 || strings.Count(pdf, "/") != 1 || strings.Contains(pdf, "..") {
			return nil, fmt.Errorf("%s: malformed line %q", path, sc.Text())
		}
		list = append(list, entry{sum, pdf})
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if len(list) == 0 {
		return nil, errors.New(path + " lists no PDFs")
	}
	return list, nil
}
