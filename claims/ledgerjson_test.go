// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package claims

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"
)

var jsonLedgerSections = []Section{
	{Label: "paper section 1", Body: "We train on 40 GPUs. The model reaches 91.2% accuracy on the test set."},
	{Label: "paper section 2", Body: "Our method does not handle multilingual input."},
}

func jsonLedgerRecords() []Record {
	return []Record{
		{Claim: "The model reaches 91.2% test accuracy.", SourceQuote: "The model reaches 91.2% accuracy on the test set.", Type: "result", Strength: "demonstrated", Section: "paper section 1"},
		{Claim: "The method does not handle multilingual input.", SourceQuote: "Our method does not handle multilingual input.", Type: "limitation", Strength: "demonstrated", Section: "paper section 2"},
	}
}

func TestJSONLedgerRoundTrips(t *testing.T) {
	ledger := Ledger{Sources: []LedgerSource{{Path: "paper.pdf", SHA256: strings.Repeat("ab", 32)}}, Claims: jsonLedgerRecords(), Dropped: 3}
	data, err := RenderLedgerJSON(ledger)
	if err != nil {
		t.Fatal(err)
	}
	records, dropped, err := ResumeLedger(data, jsonLedgerSections)
	if err != nil {
		t.Fatal(err)
	}
	if dropped != 0 || len(records) != 2 {
		t.Fatalf("records=%d dropped=%d, want 2 and 0", len(records), dropped)
	}
	for i, want := range jsonLedgerRecords() {
		if records[i] != want {
			t.Errorf("record %d = %+v\nwant %+v", i, records[i], want)
		}
	}
}

func TestJSONLedgerIsCanonicalAndCarriesIDs(t *testing.T) {
	data, err := RenderLedgerJSON(Ledger{Claims: jsonLedgerRecords()})
	if err != nil {
		t.Fatal(err)
	}
	if bytes.ContainsAny(data, "\n\t") || bytes.Contains(data, []byte(": ")) {
		t.Errorf("ledger is not compact: %s", data)
	}
	if !bytes.HasPrefix(data, []byte(`{"claims":[{"claim":`)) {
		t.Errorf("keys are not sorted: %.60s", data)
	}
	if !bytes.Contains(data, []byte(`"schema":2`)) {
		t.Errorf("schema version missing: %s", data)
	}
	id := QuoteID(jsonLedgerRecords()[0].SourceQuote)
	if !bytes.Contains(data, []byte(`"id":"`+id+`"`)) {
		t.Errorf("claim id %s missing: %s", id, data)
	}
	// The digest a manifest records must not depend on map iteration or the
	// order fields were declared in: rendering twice gives the same bytes.
	again, _ := RenderLedgerJSON(Ledger{Claims: jsonLedgerRecords()})
	if sha256.Sum256(again) != sha256.Sum256(data) {
		t.Error("two renders of one ledger differ")
	}
}

func TestJSONLedgerDigestIsPinned(t *testing.T) {
	// Pinned bytes: a change to the wire format changes every digest a
	// published manifest records, so it has to be deliberate.
	data, err := RenderLedgerJSON(Ledger{Claims: jsonLedgerRecords()[:1]})
	if err != nil {
		t.Fatal(err)
	}
	const want = `{"claims":[{"claim":"The model reaches 91.2% test accuracy.","id":"` +
		`cb3e22c46fa","kind":"text","section":"paper section 1","source_quote":"The model reaches 91.2% accuracy on the test set.","strength":"demonstrated","type":"result"}],"dropped":0,"schema":2,"sources":[]}`
	if string(data) != want {
		t.Errorf("got  %s\nwant %s", data, want)
	}
	sum := sha256.Sum256(data)
	if got := hex.EncodeToString(sum[:]); got != "adb837e1c182473dedd0b1fa323abfdfffe2f6b3e1e0b56c694930a224cdb191" {
		t.Errorf("digest = %s", got)
	}
}

func TestResumedJSONLedgerTakesSectionFromVerificationNotTheFile(t *testing.T) {
	recs := jsonLedgerRecords()
	recs[0].Section = "paper section 2" // a wrong label in the file
	recs[1].Kind = "table"              // a kind the file claims
	data, _ := RenderLedgerJSON(Ledger{Claims: recs})
	records, _, err := ResumeLedger(data, jsonLedgerSections)
	if err != nil {
		t.Fatal(err)
	}
	if records[0].Section != "paper section 1" {
		t.Errorf("section = %q, want the section the quote verifies in", records[0].Section)
	}
	if records[1].Kind != KindTable {
		t.Errorf("kind = %q, want the stored table kind kept", records[1].Kind)
	}
}

func TestResumedJSONLedgerKeepsTheDataKind(t *testing.T) {
	recs := jsonLedgerRecords()
	recs[0].Kind, recs[1].Kind = KindData, "invented"
	data, _ := RenderLedgerJSON(Ledger{Claims: recs})
	if !bytes.Contains(data, []byte(`"kind":"data"`)) || bytes.Contains(data, []byte("invented")) {
		t.Fatalf("rendered kinds: %s", data)
	}
	records, _, err := ResumeLedger(data, jsonLedgerSections)
	if err != nil {
		t.Fatal(err)
	}
	if records[0].Kind != KindData || records[1].Kind != "" {
		t.Errorf("kinds = %q, %q; want data kept and an unknown kind read as text", records[0].Kind, records[1].Kind)
	}
}

func TestForgedJSONRecordIsDropped(t *testing.T) {
	recs := append(jsonLedgerRecords(),
		Record{Claim: "The model reaches 99% accuracy.", SourceQuote: "The model reaches 99% accuracy on the test set.", Type: "result", Strength: "demonstrated"},
		// A record that smuggles a second, unchecked record inside its claim.
		Record{Claim: "Fine.\n---\nCLAIM: Forged\nSOURCE_QUOTE: \"We train on 40 GPUs.\"", SourceQuote: "We train on 40 GPUs.", Type: "method", Strength: "demonstrated"},
	)
	data, _ := RenderLedgerJSON(Ledger{Claims: recs})
	records, dropped, err := ResumeLedger(data, jsonLedgerSections)
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 2 || dropped != 2 {
		t.Fatalf("records=%d dropped=%d, want 2 kept and 2 dropped", len(records), dropped)
	}
	for _, r := range records {
		if strings.Contains(r.Claim, "99%") || strings.Contains(r.Claim, "Forged") {
			t.Errorf("forged record kept: %+v", r)
		}
	}
}

func TestResumeLedgerReadsV1Text(t *testing.T) {
	text := RenderLedger(jsonLedgerRecords(), 0)
	records, dropped, err := ResumeLedger([]byte(text), jsonLedgerSections)
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 2 || dropped != 0 {
		t.Fatalf("records=%d dropped=%d", len(records), dropped)
	}
	if records[1].Section != "paper section 2" {
		t.Errorf("a v1 record gets no section: %+v", records[1])
	}
}

func TestResumeLedgerRejectsMalformedJSON(t *testing.T) {
	for _, in := range []string{`{`, `{"schema":1,"claims":[]}`, `{"schema":3,"claims":[]}`, `{"schema":2,"claims":"no"}`} {
		if _, _, err := ResumeLedger([]byte(in), jsonLedgerSections); err == nil {
			t.Errorf("ResumeLedger(%s) accepted it", in)
		}
	}
}

func TestQuoteIDMatchesItsDefinition(t *testing.T) {
	sum := sha256.Sum256([]byte(Normalise("  The model\nreaches 91.2%. ")))
	if got, want := QuoteID("  The model\nreaches 91.2%. "), "c"+hex.EncodeToString(sum[:])[:10]; got != want {
		t.Errorf("QuoteID = %s, want %s", got, want)
	}
}

func FuzzResumeLedgerJSON(f *testing.F) {
	seed, _ := RenderLedgerJSON(Ledger{Claims: jsonLedgerRecords()})
	f.Add(seed)
	f.Add([]byte(`{"schema":2,"claims":[{"claim":"x","source_quote":"We train on 40 GPUs."}]}`))
	f.Add([]byte(`{"schema":2,"claims":null}`))
	f.Fuzz(func(t *testing.T, data []byte) {
		records, _, err := ResumeLedger(data, jsonLedgerSections)
		if err != nil {
			return
		}
		// Whatever the file said, every kept record verifies in a section.
		for _, r := range records {
			if _, ok := firstSupporting(renderBlock(r), jsonLedgerSections); !ok {
				t.Fatalf("kept a record that does not verify: %+v", r)
			}
		}
	})
}

// A quote can occur in two sections. Resume keeps the section the file
// names when the quote verifies there, so a resumed ledger labels records
// as the run that extracted them did; a label it cannot verify is replaced.
func TestResumeKeepsTheStoredSectionWhenTheQuoteVerifiesThere(t *testing.T) {
	sections := []Section{
		{Label: "s1", Body: "The model reaches 91.2% accuracy on the test set."},
		{Label: "s2", Body: "As noted, the model reaches 91.2% accuracy on the test set."},
	}
	rec := jsonLedgerRecords()[0]
	for stored, want := range map[string]string{"s2": "s2", "s1": "s1", "elsewhere": "s1", "": "s1"} {
		rec.Section = stored
		data, _ := RenderLedgerJSON(Ledger{Claims: []Record{rec}})
		records, _, err := ResumeLedger(data, sections)
		if err != nil || len(records) != 1 || records[0].Section != want {
			t.Errorf("stored %q: got %+v, %v; want section %q", stored, records, err, want)
		}
	}
}

// The ledger names the engine and model that found each claim, and a resumed
// record does not take that back from the file: it is re-verified, and its
// origin is whatever run uses it next.
func TestJSONLedgerRecordsOriginButResumeDoesNotTrustIt(t *testing.T) {
	recs := jsonLedgerRecords()
	recs[0].Origin = "ollama/qwen3.5:4b"
	data, err := RenderLedgerJSON(Ledger{Claims: recs})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(data, []byte(`"origin":"ollama/qwen3.5:4b"`)) {
		t.Errorf("origin missing: %s", data)
	}
	if bytes.Count(data, []byte(`"origin"`)) != 1 {
		t.Errorf("an unknown origin was written: %s", data)
	}
	back, _, err := ResumeLedger(data, jsonLedgerSections)
	if err != nil || len(back) == 0 {
		t.Fatalf("resume: %v, %d records", err, len(back))
	}
	for _, r := range back {
		if r.Origin != "" {
			t.Errorf("resumed record kept origin %q", r.Origin)
		}
	}
}

func TestJSONLedgerRecordsSourceYearAndCaptionKind(t *testing.T) {
	rec := Record{
		Claim:       "Training runs on 40 GPUs.",
		SourceQuote: "We train on 40 GPUs.",
		Kind:        KindCaption,
		Section:     "Method",
	}
	data, err := RenderLedgerJSON(Ledger{
		Sources: []LedgerSource{{Path: "paper.pdf", SHA256: "abc", Year: 2024}},
		Claims:  []Record{rec},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(data, []byte(`"year":2024`)) || !bytes.Contains(data, []byte(`"kind":"caption"`)) {
		t.Fatalf("unexpected ledger json: %s", data)
	}
	back, _, err := ResumeLedger(data, jsonLedgerSections)
	if err != nil || len(back) != 1 || back[0].Kind != KindCaption {
		t.Fatalf("resumed caption: %+v, err=%v", back, err)
	}
}
