// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package claims

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/sebastienrousseau/draft/internal/jcs"
	"github.com/sebastienrousseau/draft/refs"
	"github.com/sebastienrousseau/draft/refs/resolve"
)

// LedgerSchema is the version of the JSON ledger RenderLedgerJSON writes.
// Version 1 is the text ledger RenderLedger writes, which ResumeLedger still
// reads.
const LedgerSchema = 2

// The kinds of record: a sentence the extractor quoted, a cell
// TableClaims mined from a Markdown table, or such a cell of a results
// file (CSV, TSV, JSON), whose table is the file itself rather than a
// reader's reading of a page.
const (
	KindText    = "text"
	KindTable   = "table"
	KindData    = "data"
	KindCaption = "caption"
)

// Section is one source section a ledger is verified against: the label
// the pipeline gave it and the text a quote must occur in.
type Section struct {
	Label string
	Body  string
	// FirstPage is the page the section starts on, or 0; see PageOf.
	FirstPage int
}

// LedgerSource names a source file a ledger was extracted from.
type LedgerSource struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
	// Year is the source's publication year when known, so later discovered
	// works are never mistaken for what an earlier source built on (P2.23).
	Year int `json:"year,omitempty"`
}

// Ledger is a run's verified claims as one document: the ledger's
// canonical form, whose SHA-256 a provenance manifest records.
type Ledger struct {
	Sources []LedgerSource
	Claims  []Record
	// Dropped counts the extracted records whose quotes did not verify.
	Dropped int
	// References are the entries the claims' quotes cite, with what
	// resolving each found. Each record's Cites names the ones it may cite.
	References []LedgerReference
}

// LedgerReference is a cited reference as the ledger records it: the entry,
// the fields read from it, and its resolution.
type LedgerReference struct {
	refs.Reference
	Resolution resolve.Resolution `json:"resolution"`
}

// wireLedger and wireRecord are the JSON shapes. They are kept apart from
// Ledger and Record so the format is fixed here, field by field, and so a
// claim's id is always computed from its quote, never read back from a file.
type wireLedger struct {
	Schema     int               `json:"schema"`
	Sources    []LedgerSource    `json:"sources"`
	Claims     []wireRecord      `json:"claims"`
	Dropped    int               `json:"dropped"`
	References []LedgerReference `json:"references,omitempty"`
}

type wireRecord struct {
	ID          string   `json:"id"`
	Claim       string   `json:"claim"`
	SourceQuote string   `json:"source_quote"`
	Type        string   `json:"type"`
	Strength    string   `json:"strength"`
	Kind        string   `json:"kind"`
	Section     string   `json:"section"`
	Cites       []string `json:"cites,omitempty"`
	// Page is written for a reader of the file; a resumed record derives
	// its page afresh from the section it verifies in.
	Page int `json:"page,omitempty"`
	// Origin is written for a reader of the file, like Page; a resumed
	// record is re-verified and does not take it back.
	Origin string `json:"origin,omitempty"`
}

// QuoteID names a claim by its quote: "c" and the first ten hex digits of
// the SHA-256 of the normalised quote. Two ledgers that verified the same
// quote name it the same way, and anyone holding the quote can recompute it.
func QuoteID(quote string) string {
	sum := sha256.Sum256([]byte(Normalise(quote)))
	return "c" + hex.EncodeToString(sum[:])[:10]
}

// RenderLedgerJSON writes l as RFC 8785 canonical JSON: sorted keys, no
// insignificant whitespace. The bytes are the canonical form, so a digest
// of the file is a digest of the data and is the same on every platform.
func RenderLedgerJSON(l Ledger) ([]byte, error) {
	w := wireLedger{Schema: LedgerSchema, Sources: l.Sources, Dropped: l.Dropped, References: l.References, Claims: make([]wireRecord, 0, len(l.Claims))}
	if w.Sources == nil {
		w.Sources = []LedgerSource{}
	}
	for _, rec := range l.Claims {
		w.Claims = append(w.Claims, wireRecord{
			ID: QuoteID(rec.SourceQuote), Claim: rec.Claim, SourceQuote: rec.SourceQuote,
			Type: rec.Type, Strength: rec.Strength, Kind: kindOf(rec), Section: rec.Section, Cites: strings.Fields(rec.Cites), Page: rec.Page, Origin: rec.Origin,
		})
	}
	return jcs.Canonicalize(w)
}

func kindOf(rec Record) string {
	if rec.Kind == KindTable || rec.Kind == KindData || rec.Kind == KindCaption {
		return rec.Kind
	}
	return KindText
}

// ResumeLedger reads a ledger a previous run saved, the JSON of
// RenderLedgerJSON or the text of RenderLedger, and re-verifies every record
// against the sections exactly as ParseLedgerSections does: a record is kept
// when its quote verifies in one section, and takes that section's label.
// The file is not trusted because a run wrote it; a record survives only by
// passing the gate again. A JSON ledger that does not decode, or names
// another schema, is an error rather than an empty ledger, so the caller
// can say why it is extracting afresh.
func ResumeLedger(data []byte, sections []Section) (records []Record, dropped int, err error) {
	if !bytes.HasPrefix(bytes.TrimSpace(data), []byte("{")) {
		records, dropped = parseTextSections(string(data), sections)
		return records, dropped, nil
	}
	var w wireLedger
	if err := json.Unmarshal(data, &w); err != nil {
		return nil, 0, fmt.Errorf("ledger is not valid JSON: %w", err)
	}
	if w.Schema != LedgerSchema {
		return nil, 0, fmt.Errorf("ledger schema %d, want %d", w.Schema, LedgerSchema)
	}
	for _, wr := range w.Claims {
		rec := Record{Claim: wr.Claim, SourceQuote: wr.SourceQuote, Type: wr.Type, Strength: wr.Strength}
		got, ok := firstSupporting(renderBlock(rec), storedFirst(sections, wr.Section))
		if !ok {
			dropped++
			continue
		}
		if wr.Kind == KindTable || wr.Kind == KindData || wr.Kind == KindCaption {
			got.Kind = wr.Kind
		}
		records = append(records, got)
	}
	return records, dropped, nil
}

// storedFirst puts the section a record's file names ahead of the others. A
// quote can occur in two sections, and the stored one is where the run
// that extracted it found it; trying it first keeps that label. It is only
// an order: the quote must still verify there.
func storedFirst(sections []Section, label string) []Section {
	i := slices.IndexFunc(sections, func(s Section) bool { return s.Label == label })
	if i == -1 || i == 0 {
		return sections
	}
	out := make([]Section, 0, len(sections))
	out = append(out, sections[i])
	out = append(out, sections[:i]...)
	return append(out, sections[i+1:]...)
}

// renderBlock is one record as the text ledger writes it, so a JSON record
// is verified by the same parser and gate as a text one.
func renderBlock(rec Record) string {
	var b strings.Builder
	writeRecord(&b, rec)
	return b.String()
}
