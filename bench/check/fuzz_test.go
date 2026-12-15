// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0
package check

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func FuzzInputSelectors(f *testing.F) {
	f.Add(`{"key/~":["value"]}`, "json=/key~1~0/0")
	f.Add("{\"text\":\"first\"}\n{\"text\":\"second\"}", "jsonl=/1/text")
	f.Add(`{"title":"A record","doi":"10.1234/test"}`, "record=")
	f.Fuzz(func(t *testing.T, data, selector string) {
		doc := &inputDocument{raw: []byte(data)}
		first, err := selectInput(doc, selector)
		if err != nil {
			return
		}
		second, err := selectInput(doc, selector)
		if err != nil || first != second {
			t.Fatalf("cached selection changed: %q %q %v", first, second, err)
		}
	})
}
func FuzzSourceAdapters(f *testing.F) {
	f.Add("citeme", `{"refs":[{"ref_id":"x","text":"reference","class":"FABRICATED"}]}`)
	f.Add("citecheck-2026", `{"collections":[{"citations":[{"corrupted_citation":"r","ground_truth_label":"valid"}]}]}`)
	f.Add("citetracer", `[{"citation_id":"H1-1","title":"r"}]`)
	f.Add("citecheck-support", `{"statement":"claim","quote":"context","label":1}`)
	f.Fuzz(func(t *testing.T, format, data string) {
		source := Source{Name: "fuzz", Revision: strings.Repeat("a", 40), Format: format, Data: Resource{URL: "https://example.org/data", SHA256: strings.Repeat("b", 64)}}
		cases, err := Adapt(source, data)
		if err != nil {
			return
		}
		var encoded bytes.Buffer
		encoder := json.NewEncoder(&encoded)
		for _, c := range cases {
			if err := encoder.Encode(c); err != nil {
				t.Fatal(err)
			}
		}
		loaded, err := Load(&encoded)
		if err != nil || fingerprint(cases) != fingerprint(loaded) {
			t.Fatalf("adapted gold did not round-trip: %v", err)
		}
	})
}
