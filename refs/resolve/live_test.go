// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package resolve

import (
	"context"
	"os"
	"testing"
	"time"
)

// TestLiveResolution asks the real Crossref and arXiv APIs about public
// papers, so the parsers are checked against what the services answer
// today, not only against fixtures. It sends the entries below and nothing
// else, and runs only when DRAFT_LIVE_REFS=1.
func TestLiveResolution(t *testing.T) {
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
