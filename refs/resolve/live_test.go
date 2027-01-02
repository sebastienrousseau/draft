// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package resolve

import (
	"context"
	"os"
	"testing"
	"time"
)

// TestTheLiveRegistriesAnswerAsParsed asks the real Crossref and arXiv APIs about public
// papers, so the parsers are checked against what the services answer
// today, not only against fixtures. It sends the entries below and nothing
// else, and runs only when DRAFT_LIVE_REFS=1.
func TestTheLiveRegistriesAnswerAsParsed(t *testing.T) {
	if os.Getenv("DRAFT_LIVE_REFS") != "1" {
		t.Skip("set DRAFT_LIVE_REFS=1 to ask Crossref and arXiv")
	}
	f := func(interval time.Duration) *Fetcher {
		return &Fetcher{UserAgent: "draft/live-test", Interval: interval}
	}
	r := &Resolver{Lookups: []Lookup{
		&ArXiv{Fetcher: f(3 * time.Second)},
		&Crossref{Fetcher: f(time.Second)},
	}}
	cases := []struct{ entry, want string }{
		{"C.A.R. Hoare. 1969. An axiomatic basis for computer programming. Commun. ACM 12, 10 (Oct. 1969), 576–580. doi:10.1145/363235.363259", Resolved},
		{"Lianmin Zheng, Wei-Lin Chiang, Ying Sheng, and Ion Stoica. Judging LLM-as-a-judge with MT-Bench and Chatbot Arena. In NeurIPS, 2023. arXiv:2306.05685.", Resolved},
		{"S. Ryu and T. Takayanagi, “Holographic derivation of entanglement entropy from AdS/CFT,” Phys. Rev. Lett. 96 (2006) 181602.", Resolved},
		// A real DOI on the wrong paper: Hoare's DOI under another title and author.
		{"A. Turing. 1969. Programs that verify themselves. Commun. ACM 12. doi:10.1145/363235.363259", NotFound},
		{"Q. Nobody. 2025. A thorough study of entirely invented findings in imaginary systems. J. Fiction 1.", NotFound},
	}
	for _, tc := range cases {
		got := r.Resolve(context.Background(), ref(tc.entry))
		t.Logf("%s -> %s %+v", tc.entry[:40], got.Status, got.Work)
		if got.Status != tc.want {
			t.Errorf("%q: %s, want %s", tc.entry, got.Status, tc.want)
		}
	}
}

// TestLiveTextSources asks OpenAlex, and Semantic Scholar when
// SEMANTIC_SCHOLAR_API_KEY is set, about a public paper, and checks that
// each gives the abstract or full-text link the support check reads.
func TestLiveTextSources(t *testing.T) {
	if os.Getenv("DRAFT_LIVE_REFS") != "1" {
		t.Skip("set DRAFT_LIVE_REFS=1 to ask OpenAlex and Semantic Scholar")
	}
	entry := ref("C.A.R. Hoare. 1969. An axiomatic basis for computer programming. Commun. ACM 12, 10 (Oct. 1969), 576–580. doi:10.1145/363235.363259")
	lookups := []Lookup{&OpenAlex{Fetcher: &Fetcher{UserAgent: "draft/live-test", Interval: 200 * time.Millisecond}}}
	if key := os.Getenv("SEMANTIC_SCHOLAR_API_KEY"); key != "" {
		lookups = append(lookups, &SemanticScholar{Fetcher: &Fetcher{UserAgent: "draft/live-test", Interval: 1100 * time.Millisecond, Header: map[string]string{"x-api-key": key}}})
	}
	for _, l := range lookups {
		got := (&Resolver{Lookups: []Lookup{l}}).Resolve(context.Background(), entry)
		t.Logf("%s -> %s, abstract %d chars, full text %q", l.Name(), got.Status, len(workAbstract(got)), workText(got))
		if got.Status != Resolved {
			t.Errorf("%s: %s", l.Name(), got.Status)
		}
	}
	judging := ref("Lianmin Zheng, Wei-Lin Chiang. Judging LLM-as-a-judge with MT-Bench and Chatbot Arena. NeurIPS 2023. arXiv:2306.05685.")
	got := (&Resolver{Lookups: []Lookup{&ArXiv{Fetcher: &Fetcher{UserAgent: "draft/live-test", Interval: 3 * time.Second}}}}).Resolve(context.Background(), judging)
	if got.Status != Resolved || len(workAbstract(got)) < 200 || workText(got) == "" {
		t.Errorf("arXiv gave no abstract or full text: %s %+v", got.Status, got.Work)
	}
}

func workAbstract(r Resolution) string {
	if r.Work == nil {
		return ""
	}
	return r.Work.Abstract
}

func workText(r Resolution) string {
	if r.Work == nil {
		return ""
	}
	return r.Work.FullText
}
