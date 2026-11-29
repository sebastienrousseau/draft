// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package resolve

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// zoteroSchema is the part of Zotero's schema the query reads, with one
// paper, its PDF, a note, and a paper in the bin.
const zoteroSchema = `
CREATE TABLE items (itemID INTEGER PRIMARY KEY, itemTypeID INT, key TEXT);
CREATE TABLE fields (fieldID INTEGER PRIMARY KEY, fieldName TEXT);
CREATE TABLE itemDataValues (valueID INTEGER PRIMARY KEY, value);
CREATE TABLE itemData (itemID INT, fieldID INT, valueID INT);
CREATE TABLE creators (creatorID INTEGER PRIMARY KEY, firstName TEXT, lastName TEXT, fieldMode INT);
CREATE TABLE itemCreators (itemID INT, creatorID INT, creatorTypeID INT, orderIndex INT);
CREATE TABLE itemAttachments (itemID INTEGER PRIMARY KEY, parentItemID INT, linkMode INT, contentType TEXT, charsetID INT, path TEXT);
CREATE TABLE itemNotes (itemID INTEGER PRIMARY KEY, parentItemID INT, note TEXT, title TEXT);
CREATE TABLE deletedItems (itemID INTEGER PRIMARY KEY, dateDeleted DEFAULT CURRENT_TIMESTAMP);
INSERT INTO fields VALUES (1,'title'),(2,'DOI'),(3,'date'),(4,'url'),(5,'abstractNote'),(6,'archiveID'),(7,'extra');
INSERT INTO items VALUES (1,2,'AAAA1111'),(2,14,'PDFKEY22'),(3,2,'BINBIN33'),(4,26,'NOTE4444');
INSERT INTO itemDataValues VALUES (1,'Judging LLM-as-a-Judge with MT-Bench and Chatbot Arena'),(2,'2023-06-09 2023-06-09'),(3,'We present a judge.'),(4,'arXiv:2306.05685'),(5,'Deleted paper');
INSERT INTO itemData VALUES (1,1,1),(1,3,2),(1,5,3),(1,6,4),(3,1,5);
INSERT INTO creators VALUES (1,'Lianmin','Zheng',0),(2,'Wei-Lin','Chiang',0);
INSERT INTO itemCreators VALUES (1,2,1,1),(1,1,1,0);
INSERT INTO itemAttachments VALUES (2,1,0,'application/pdf',NULL,'storage:Zheng - 2023.pdf');
INSERT INTO itemNotes VALUES (4,1,'<p>note</p>','note');
INSERT INTO deletedItems (itemID) VALUES (3);
`

func TestZoteroReadsALibrary(t *testing.T) {
	if _, err := exec.LookPath("sqlite3"); err != nil {
		t.Skip("no sqlite3 on this machine")
	}
	dir := t.TempDir()
	build := exec.Command("sqlite3", "-init", os.DevNull, "-batch", filepath.Join(dir, "zotero.sqlite"))
	build.Stdin = strings.NewReader(zoteroSchema)
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	lib, err := Zotero(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	if lib.Name() != "zotero" || len(lib.Records) != 1 || len(lib.Body) == 0 {
		t.Fatalf("library %q has %+v", lib.Name(), lib.Records)
	}
	r := lib.Records[0]
	want := filepath.Join(dir, "storage", "PDFKEY22", "Zheng - 2023.pdf")
	if r.Title != "Judging LLM-as-a-Judge with MT-Bench and Chatbot Arena" || r.FirstAuthor != "Zheng" || r.Year != 2023 ||
		r.ArXiv != "2306.05685" || r.Abstract != "We present a judge." || r.File != want || r.Key != "zotero:1" {
		t.Errorf("record %+v", r)
	}
	got := (&Resolver{Lookups: []Lookup{lib}}).Resolve(context.Background(), ref("L. Zheng et al. Judging LLM-as-a-judge with MT-Bench and Chatbot Arena. NeurIPS 2023."))
	if got.Status != Resolved || got.Resolver != "zotero" || got.Work.FullText != want || got.Work.Abstract != r.Abstract {
		t.Errorf("resolution %+v", got)
	}
}

func TestZoteroReportsWhatStopsIt(t *testing.T) {
	if _, err := Zotero(context.Background(), t.TempDir()); err == nil {
		t.Error("a folder with no library read")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "zotero.sqlite"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	old := runSQLite
	t.Cleanup(func() { runSQLite = old })
	runSQLite = func(context.Context, string, string) ([]byte, error) { return nil, errors.New("no sqlite3") }
	if _, err := Zotero(context.Background(), dir); err == nil || !strings.Contains(err.Error(), "no sqlite3") {
		t.Errorf("err = %v", err)
	}
	runSQLite = func(context.Context, string, string) ([]byte, error) { return []byte("{"), nil }
	if _, err := Zotero(context.Background(), dir); err == nil {
		t.Error("unreadable output read")
	}
	var copied string
	runSQLite = func(_ context.Context, db, _ string) ([]byte, error) { copied = db; return nil, nil }
	lib, err := Zotero(context.Background(), dir)
	if err != nil || len(lib.Records) != 0 {
		t.Errorf("an empty library gave %+v, %v", lib, err)
	}
	if _, err := os.Stat(copied); !os.IsNotExist(err) || copied == filepath.Join(dir, "zotero.sqlite") {
		t.Errorf("the copy %s was not a removed temporary file", copied)
	}
}

func TestZoteroRecordsReadIdsDatesAndFiles(t *testing.T) {
	out := `[{"id":7,"title":"T","date":"circa 1998","url":"https://arxiv.org/pdf/1706.03762v5","pdf":"K/a b.pdf"},{"id":8,"date":"n.d.","ids":"tex.ids: x"}]`
	got, err := zoteroRecords([]byte(out), "lib")
	if err != nil || len(got) != 2 {
		t.Fatalf("%+v %v", got, err)
	}
	if got[0].Year != 1998 || got[0].ArXiv != "1706.03762" || got[0].File != filepath.Join("lib", "storage", "K", "a b.pdf") {
		t.Errorf("first %+v", got[0])
	}
	if got[1].Year != 0 || got[1].ArXiv != "" || got[1].File != "" {
		t.Errorf("second %+v", got[1])
	}
}

func TestBibFileIsNamedByItsLabel(t *testing.T) {
	if (&BibFile{}).Name() != "bibfile" || (&BibFile{Label: "zotero"}).Name() != "zotero" {
		t.Error("names")
	}
}
