// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package check

import "testing"

// A field a citation is labelled wrong for has to be in the reference draft
// is shown, or the label says nothing of draft.
func TestRenderRecordShowsEveryFieldThatCanBeWrong(t *testing.T) {
	got, err := renderRecord(map[string]any{
		"authors": []any{"Ida Kane", "Leo Moss"}, "title": "Tides", "venue": "ICML", "year": 2022, "volume": "3", "pages": "1-9",
		"location": "Lyon, France", "publisher": "PMLR", "doi": "10.1/x", "arxiv_id": "2201.00001", "url": "https://a.example/",
	})
	want := "Ida Kane, Leo Moss. Tides. ICML. 2022. 3. 1-9. Lyon, France. PMLR. doi:10.1/x. arXiv:2201.00001. https://a.example/"
	if err != nil || got != want {
		t.Errorf("got  %q (%v)\nwant %q", got, err, want)
	}
}
