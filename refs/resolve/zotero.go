// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package resolve

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"

	"github.com/sebastienrousseau/draft/internal/sandbox"
	"github.com/sebastienrousseau/draft/refs"
)

// Zotero reads a Zotero library as records the user vouches for, as a .bib
// file is: nothing goes over the network, and a stored PDF is the full
// text the support check reads. The database is copied before it is read,
// because Zotero holds it locked while it runs, and it is read with the
// sqlite3 command-line tool, read-only.
//
// It returns a BibFile labelled "zotero", so a library's records meet the
// same Match rule as any other.
func Zotero(ctx context.Context, dir string) (*BibFile, error) {
	db, err := copyDB(filepath.Join(dir, "zotero.sqlite"))
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.Remove(db) }()
	out, err := runSQLite(ctx, db, zoteroQuery)
	if err != nil {
		return nil, fmt.Errorf("reading the Zotero library: %w", err)
	}
	records, err := zoteroRecords(out, dir)
	if err != nil {
		return nil, err
	}
	return &BibFile{Records: records, Body: out, Label: "zotero"}, nil
}

// runSQLite runs a query on a database, as JSON; a variable so tests need
// no sqlite3 on the machine.
var runSQLite = func(ctx context.Context, db, query string) ([]byte, error) {
	// -init with no file skips the user's ~/.sqliterc, whose settings
	// (a timer, echoed pragmas) would be mixed into the JSON.
	return sandbox.Command(ctx, "sqlite3", "-init", os.DevNull, "-batch", "-readonly", "-json", db, query).Output()
}

// copyDB copies the library to a private temporary file.
func copyDB(path string) (string, error) {
	in, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer func() { _ = in.Close() }()
	out, err := os.CreateTemp("", "draft-zotero-*.sqlite")
	if err != nil {
		return "", err
	}
	_, err = io.Copy(out, in)
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		_ = os.Remove(out.Name())
		return "", err
	}
	return out.Name(), nil
}

// zoteroQuery lists every regular item, not in the bin, with the fields
// Match and the support check read and its first stored PDF.
const zoteroQuery = `WITH v AS (
  SELECT d.itemID, f.fieldName AS name, dv.value
  FROM itemData d JOIN fields f USING (fieldID) JOIN itemDataValues dv USING (valueID))
SELECT i.itemID AS id,
  (SELECT value FROM v WHERE v.itemID = i.itemID AND name = 'title') AS title,
  (SELECT value FROM v WHERE v.itemID = i.itemID AND name = 'DOI') AS doi,
  (SELECT value FROM v WHERE v.itemID = i.itemID AND name = 'date') AS date,
  (SELECT value FROM v WHERE v.itemID = i.itemID AND name = 'url') AS url,
  (SELECT value FROM v WHERE v.itemID = i.itemID AND name = 'abstractNote') AS abstract,
  (SELECT group_concat(value, ' ') FROM v WHERE v.itemID = i.itemID AND name IN ('archiveID', 'extra')) AS ids,
  (SELECT c.lastName FROM itemCreators ic JOIN creators c USING (creatorID)
     WHERE ic.itemID = i.itemID ORDER BY ic.orderIndex LIMIT 1) AS author,
  (SELECT ai.key || '/' || substr(a.path, 9) FROM itemAttachments a JOIN items ai ON ai.itemID = a.itemID
     WHERE a.parentItemID = i.itemID AND a.contentType = 'application/pdf' AND a.path LIKE 'storage:%' LIMIT 1) AS pdf
FROM items i
WHERE i.itemID NOT IN (SELECT itemID FROM deletedItems)
  AND i.itemID NOT IN (SELECT itemID FROM itemAttachments)
  AND i.itemID NOT IN (SELECT itemID FROM itemNotes)`

type zoteroRow struct {
	ID       int    `json:"id"`
	Title    string `json:"title"`
	DOI      string `json:"doi"`
	Date     string `json:"date"`
	URL      string `json:"url"`
	Abstract string `json:"abstract"`
	IDs      string `json:"ids"`
	Author   string `json:"author"`
	PDF      string `json:"pdf"`
}

// zoteroArXiv is an arXiv id as Zotero records one: "arXiv:2306.05685" in
// Archive ID or Extra, or an arxiv.org address.
var zoteroArXiv = regexp.MustCompile(`(?i)(?:arxiv:\s*|arxiv\.org/(?:abs|pdf)/)(\d{4}\.\d{4,5})`)

var leadingYear = regexp.MustCompile(`\b(1[89]|20)\d{2}\b`)

func zoteroRecords(out []byte, dir string) ([]refs.Reference, error) {
	var rows []zoteroRow
	if len(out) > 0 {
		if err := json.Unmarshal(out, &rows); err != nil {
			return nil, fmt.Errorf("reading the Zotero library: %w", err)
		}
	}
	records := make([]refs.Reference, 0, len(rows))
	for _, r := range rows {
		ref := refs.Reference{Key: "zotero:" + strconv.Itoa(r.ID), Source: "zotero", Title: r.Title,
			FirstAuthor: r.Author, DOI: r.DOI, URL: r.URL, Abstract: r.Abstract}
		if y := leadingYear.FindString(r.Date); y != "" {
			ref.Year, _ = strconv.Atoi(y)
		}
		if m := zoteroArXiv.FindStringSubmatch(r.IDs + " " + r.URL); m != nil {
			ref.ArXiv = m[1]
		}
		if r.PDF != "" {
			ref.File = filepath.Join(dir, "storage", filepath.FromSlash(r.PDF))
		}
		records = append(records, ref)
	}
	return records, nil
}
