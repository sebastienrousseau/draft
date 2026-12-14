// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package claims

import (
	"strings"
	"testing"
)

// The extraction prompt datamarks its source (see internal/datamark), and a
// model may copy the marks into its answer. They are taken out before the
// gate, so an honest quote still verifies and no mark reaches the ledger.
func TestParseRemovesDatamarksBeforeVerifying(t *testing.T) {
	text := "CLAIM: Trainingˆusedˆ5xˆfewerˆtokens than the baseline\n" +
		"SOURCE_QUOTE: \"Trainingˆusedˆ5xˆfewerˆtokensˆthanˆtheˆbaseline\"\n" +
		"TYPE: metric\nSTRENGTH: demonstrated\n---"
	jsonText := `{"claims":[{"claim":"Trainingˆusedˆ5xˆfewerˆtokens than the baseline",` +
		`"source_quote":"Trainingˆusedˆ5xˆfewerˆtokensˆthanˆtheˆbaseline","type":"metric","strength":"demonstrated"}]}`
	for name, answer := range map[string]string{"text": text, "json": jsonText} {
		records, dropped := Parse(answer, source)
		if len(records) != 1 || dropped != 0 {
			t.Fatalf("%s: got %d record(s), %d dropped; want 1, 0", name, len(records), dropped)
		}
		r := records[0]
		if r.SourceQuote != "Training used 5x fewer tokens than the baseline" ||
			r.Claim != "Training used 5x fewer tokens than the baseline" {
			t.Errorf("%s: marks reached the record: %+v", name, r)
		}
	}
}

// Removing a mark gives a space, and only a space: a quote whose words are
// not the source's still fails.
func TestDatamarksDoNotLoosenTheGate(t *testing.T) {
	for _, quote := range []string{
		"Trainingˆusedˆ6xˆfewerˆtokensˆthanˆtheˆbaseline",
		"Trainingusedˆ5xˆfewerˆtokensˆthanˆtheˆbaseline",
	} {
		text := "CLAIM: Training used fewer tokens\nSOURCE_QUOTE: \"" + quote + "\"\nTYPE: metric\nSTRENGTH: demonstrated\n---"
		if records, dropped := Parse(text, source); len(records) != 0 || dropped != 1 {
			t.Errorf("quote %q: got %d record(s), %d dropped; want it refused", quote, len(records), dropped)
		}
	}
}

// When the source itself uses the character, the prompt left it unmarked,
// so the character in a quote is the source's own and stays.
func TestTheMarkIsKeptWhenTheSourceUsesIt(t *testing.T) {
	const src = "We define the operator xˆy over the field of real numbers."
	text := "CLAIM: The operator xˆy is defined over the reals\n" +
		"SOURCE_QUOTE: \"the operator xˆy over the field of real numbers\"\n" +
		"TYPE: definition\nSTRENGTH: demonstrated\n---"
	records, _ := Parse(text, src)
	if len(records) != 1 || !strings.Contains(records[0].SourceQuote, "xˆy") || !strings.Contains(records[0].Claim, "xˆy") {
		t.Fatalf("got %+v; want the source's own character kept", records)
	}
}
