// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0
package check

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func reviewedSource(t *testing.T) Source {
	t.Helper()
	sources, err := LoadSources(strings.NewReader(DefaultSources()))
	if err != nil {
		t.Fatal(err)
	}
	return sources[0]
}
func TestCatalogueRequiresPinnedPermissionAndUniqueIdentity(t *testing.T) {
	s := reviewedSource(t)
	for _, text := range []string{"{", "[]", "[] []", `[{"unknown":true}]`} {
		if _, err := LoadSources(strings.NewReader(text)); err == nil {
			t.Fatal(text)
		}
	}
	dup, _ := json.Marshal([]Source{s, s})
	if _, err := LoadSources(strings.NewReader(string(dup))); err == nil {
		t.Fatal("duplicate source")
	}
	for _, change := range []func(*Source){func(s *Source) { s.Revision = "bad" }, func(s *Source) { s.Scope = "" }, func(s *Source) { s.Permission.SHA256 = "bad" }, func(s *Source) { s.Data.URL = "https://example.org/unpinned" }} {
		copy := s
		change(&copy)
		data, _ := json.Marshal([]Source{copy})
		if _, err := LoadSources(strings.NewReader(string(data))); err == nil {
			t.Fatal("invalid source accepted")
		}
	}
	if _, err := Prepare(context.Background(), Source{}, nil); err == nil {
		t.Fatal("invalid preparation")
	}
	blocked := s
	blocked.Blocked = "permission absent"
	if _, err := Prepare(context.Background(), blocked, nil); err == nil {
		t.Fatal("blocked source downloaded")
	}
	if _, err := Prepare(context.Background(), s, nil); err == nil {
		t.Fatal("missing materialiser")
	}
	for _, fail := range []string{s.Permission.URL, s.Data.URL} {
		read := func(_ context.Context, url, _ string) (string, error) {
			if url == fail {
				return "", errors.New("unavailable")
			}
			return "permission", nil
		}
		if _, err := Prepare(context.Background(), s, read); err == nil {
			t.Fatal("input failure ignored")
		}
	}
	read := func(_ context.Context, url, _ string) (string, error) {
		if url == s.Data.URL {
			return `{"refs":[{"ref_id":"x","text":"reference","class":"EXISTS_CORRECT"}]}`, nil
		}
		return "licence", nil
	}
	if cases, err := Prepare(context.Background(), s, read); err != nil || len(cases) != 2 {
		t.Fatal(cases, err)
	}
	if _, err := Select(nil, -1); err == nil {
		t.Fatal("negative selection")
	}
	if cases, err := Select([]Case{{ID: "s", Task: ContextSupport, Support: "attributable"}}, 0); err != nil || len(cases) != 1 {
		t.Fatal(cases, err)
	}
}
func TestAdaptersRejectUnknownGoldAndMissingInputs(t *testing.T) {
	s := reviewedSource(t)
	for _, row := range []struct{ format, data string }{
		{"unknown", "[]"}, {"citeme", "{"}, {"citeme", `{"refs":"wrong"}`}, {"citeme", `{"refs":[]}`}, {"citeme", `{"refs":[{}]}`}, {"citeme", `{"refs":[{"ref_id":"x","text":"r","class":"unknown"}]}`},
		{"citecheck-2026", "{"}, {"citecheck-2026", `{"collections":[{"citations":[{}]}]}`}, {"citecheck-2026", `{"collections":[{"citations":[{"corrupted_citation":"r","ground_truth_label":"unknown"}]}]}`},
		{"citetracer", "{"}, {"citetracer", `[{}]`}, {"citetracer", `[{"citation_id":"X1-1"}]`}, {"citetracer", `[{"citation_id":"H1-1"}]`},
		{"citecheck-support", "{"}, {"citecheck-support", `{"label":"wrong"}`}, {"citecheck-support", `{"label":2,"statement":"c","quote":"e"}`}, {"citeme", ""},
	} {
		s.Format = row.format
		if _, err := Adapt(s, row.data); err == nil {
			t.Fatalf("accepted %s %s", row.format, row.data)
		}
	}
	s.Format = "citeme"
	dup := `{"refs":[{"ref_id":"x","text":"r","class":"EXISTS_CORRECT"},{"ref_id":"x","text":"r","class":"EXISTS_CORRECT"}]}`
	if _, err := Adapt(s, dup); err == nil {
		t.Fatal("duplicate ID")
	}
	s.Name = ""
	if _, err := Adapt(s, `{"refs":[{"ref_id":"x","text":"r","class":"EXISTS_CORRECT"}]}`); err == nil {
		t.Fatal("invalid adapted case")
	}
}
func TestAllLicensedAdaptersSelectOnlyPredictorFields(t *testing.T) {
	s := reviewedSource(t)
	for _, row := range []struct {
		format, data string
		want         int
	}{
		{"citecheck-2026", `{"collections":[{"citations":[{"corrupted_citation":"r","ground_truth_label":"valid"},{"corrupted_citation":"r2","ground_truth_label":"hallucinated_major"}]}]}`, 2},
		{"citetracer", `[{"citation_id":"R1-1","title":"r"},{"citation_id":"H1-1","title":"r"},{"citation_id":"P1-1"}]`, 2},
		{"citecheck-support", "{\"statement\":\"claim\",\"quote\":\"context\",\"label\":1}\n{\"statement\":\"other\",\"quote\":\"context\",\"label\":0}", 2},
	} {
		s.Format = row.format
		cases, err := Adapt(s, row.data)
		if err != nil || len(cases) != row.want {
			t.Fatalf("%s: %v %+v", row.format, err, cases)
		}
		for _, c := range cases {
			if strings.Contains(c.Reference, "original") || strings.Contains(c.Reference, "seed_doi") {
				t.Fatal("gold leak")
			}
		}
	}
}
