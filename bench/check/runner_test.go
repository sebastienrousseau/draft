// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package check

import (
	"context"
	nativecheck "github.com/sebastienrousseau/draft/check"
	"github.com/sebastienrousseau/draft/refs"
	"github.com/sebastienrousseau/draft/refs/resolve"
	"testing"
)

type fixedLibrary struct{}

func (fixedLibrary) Name() string { return "test-registry" }
func (fixedLibrary) Find(_ context.Context, r refs.Reference) ([]resolve.Work, []byte, error) {
	if r.DOI == "10.1234/real" {
		return []resolve.Work{{DOI: r.DOI, Title: "An authored result", Authors: []string{"Smith"}, Year: 2025}}, []byte("independent record"), nil
	}
	return nil, nil, nil
}

func TestPredictionUsesTheProductAndDoesNotReceiveGold(t *testing.T) {
	options := nativecheck.Options{Lookups: []resolve.Lookup{fixedLibrary{}}, DOIExists: func(_ context.Context, doi string) (bool, error) { return doi == "10.1234/real", nil }}
	for _, row := range []struct {
		doi  string
		want bool
	}{{"10.1234/real", false}, {"10.1234/made-up", true}} {
		input := Input{ID: row.doi, Task: Fabrication, Reference: "Smith. An authored result. 2025. doi:" + row.doi}
		prediction, err := CheckInput(context.Background(), input, options)
		if err != nil {
			t.Fatal(err)
		}
		if prediction.Fabricated != row.want || prediction.Incorrect != row.want {
			t.Fatalf("%s: %+v", row.doi, prediction)
		}
	}
}

func TestSupportProposalMustPassTheActualVerbatimGate(t *testing.T) {
	options := nativecheck.Options{Supporter: VerbatimProposer{}}
	for _, row := range []struct {
		claim string
		want  bool
	}{{"The router used 7 tokens.", false}, {"The router used 9 tokens.", true}} {
		prediction, err := CheckInput(context.Background(), Input{ID: "support", Task: ContextSupport, Manuscript: row.claim, Evidence: "The router used 7 tokens."}, options)
		if err != nil {
			t.Fatal(err)
		}
		if prediction.Unsupported != row.want {
			t.Fatalf("%s: %+v", row.claim, prediction)
		}
	}
}
