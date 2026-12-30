// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0
package check

import (
	"context"
	"errors"
	nativecheck "github.com/sebastienrousseau/draft/check"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/refs"
	"github.com/sebastienrousseau/draft/refs/resolve"
	"io"
	"net/http"
	"strings"
	"testing"
)

type unavailableLibrary struct{}

func (unavailableLibrary) Name() string { return "unavailable" }
func (unavailableLibrary) Find(context.Context, refs.Reference) ([]resolve.Work, []byte, error) {
	return nil, nil, errors.New("unavailable")
}

type brokenProposer struct{}

func (brokenProposer) Support(context.Context, string, []string) (string, error) {
	return "", errors.New("backend unavailable")
}

type proposalEngine struct{ request engine.Request }

func (*proposalEngine) Name() string { return "test-engine" }
func (e *proposalEngine) Generate(_ context.Context, r engine.Request) (engine.Result, error) {
	e.request = r
	return engine.Result{Text: "proposal"}, nil
}

type benchmarkTransport func(*http.Request) (*http.Response, error)

func (f benchmarkTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestNativeRunnerRejectsUnavailableChecksAndInvalidInputs(t *testing.T) {
	options := SyntheticOptions()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := CheckInput(ctx, Input{}, options); err == nil {
		t.Fatal("cancelled request")
	}
	for _, in := range []Input{{Task: "unknown"}, {Task: Fabrication}, {Task: ContextSupport, Manuscript: "claim", Evidence: "evidence"}} {
		if _, err := CheckInput(context.Background(), in, nativecheck.Options{}); err == nil {
			t.Fatal(in)
		}
	}
	if _, err := CheckInput(context.Background(), Input{Task: Fabrication}, options); err == nil {
		t.Fatal("empty reference")
	}
	if _, err := CheckInput(context.Background(), Input{Task: ContextSupport}, options); err == nil {
		t.Fatal("empty support")
	}
	options.Supporter = brokenProposer{}
	if _, err := CheckInput(context.Background(), Input{Task: ContextSupport, Manuscript: "claim", Evidence: "evidence"}, options); err == nil {
		t.Fatal("backend failure")
	}
	options.Lookups = []resolve.Lookup{unavailableLibrary{}}
	_, err := CheckInput(context.Background(), Input{ID: "x", Task: Fabrication, Reference: "Smith. A result. 2025. doi:10.1234/absent"}, options)
	if err == nil {
		t.Fatal("outage scored as a finding")
	}
	// The nightly log must name the service and its answer.
	if !strings.Contains(err.Error(), "unavailable: unavailable") {
		t.Errorf("outage error %q does not name the lookup", err)
	}
	p := referencePrediction("x", nativecheck.Report{Findings: []nativecheck.Finding{{Code: nativecheck.RefAmbiguous}, {Code: nativecheck.RefUnverifiable}}})
	if !p.Abstained || p.Incorrect {
		t.Fatal(p)
	}
}
func TestRunMaterialisesInputsWithoutExposingGold(t *testing.T) {
	digest := strings.Repeat("a", 64)
	c := Case{ID: "x", Task: ContextSupport, Source: "external@1", Manuscript: "https://example.org/claim", ManuscriptSHA256: digest, Evidence: "https://example.org/context", EvidenceSHA256: digest, Support: "attributable"}
	calls := 0
	read := func(_ context.Context, url, hash string) (string, error) {
		calls++
		if hash != digest {
			t.Fatal(hash)
		}
		return "The router used 7 tokens.", nil
	}
	r, err := Run(context.Background(), []Case{c}, SyntheticOptions(), read, "verbatim/v1")
	if err != nil || r.Tasks[ContextSupport].Overall.TrueNegative != 1 || calls != 2 {
		t.Fatal(r, err, calls)
	}
	c.Support = "unsupported"
	r, err = Run(context.Background(), []Case{c}, SyntheticOptions(), read, "verbatim/v1")
	if err != nil || r.Tasks[ContextSupport].Overall.FalseNegative != 1 {
		t.Fatal("gold changed predictor", r, err)
	}
	if _, err := Run(context.Background(), []Case{c}, SyntheticOptions(), nil, "test"); err == nil {
		t.Fatal("missing materialiser")
	}
	fail := func(context.Context, string, string) (string, error) { return "", errors.New("input missing") }
	if _, err := Run(context.Background(), []Case{c}, SyntheticOptions(), fail, "test"); err == nil {
		t.Fatal("materialisation failure")
	}
	if _, err := Run(context.Background(), []Case{{}}, SyntheticOptions(), nil, "test"); err == nil {
		t.Fatal("invalid case")
	}
	options := SyntheticOptions()
	options.Supporter = brokenProposer{}
	if _, err := Run(context.Background(), []Case{c}, options, read, "test"); err == nil {
		t.Fatal("prediction failure")
	}
}
func TestBackendsKeepBoundsAndUseTheProductSupportPrompt(t *testing.T) {
	if o := LiveOptions("", nil); len(o.Lookups) != 7 || o.LinkGone == nil || o.MissingFrom == nil || o.DOIExists == nil || o.Supporter == nil {
		t.Fatal("missing native services")
	}
	client := &http.Client{Transport: benchmarkTransport(func(r *http.Request) (*http.Response, error) {
		if r.URL.Scheme != "https" {
			t.Fatal(r.URL)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"responseCode":1}`)), Header: http.Header{}}, nil
	})}
	options := LiveOptions("", client)
	if ok, err := options.DOIExists(context.Background(), "10.1234/real"); err != nil || !ok {
		t.Fatal(ok, err)
	}
	e := &proposalEngine{}
	text, err := (EngineProposer{Engine: e}).Support(context.Background(), "The claim.", []string{"The context."})
	if err != nil || text != "proposal" || !strings.Contains(e.request.Prompt, "The context.") || !strings.Contains(e.request.Prompt, "The claim.") || e.request.NumPredict != 400 {
		t.Fatal(e.request, err)
	}
	for _, doi := range []string{authoredPrefix + "bad", authoredPrefix + "-1", authoredPrefix + "500"} {
		if _, ok := authoredWork(doi); ok {
			t.Fatal(doi)
		}
	}
}

func TestDOISystemOutageCannotBecomeBenchmarkAbstention(t *testing.T) {
	options := SyntheticOptions()
	options.DOIExists = func(context.Context, string) (bool, error) { return false, errors.New("DOI service offline") }
	input := Input{ID: "doi-outage", Task: Fabrication, Reference: "Smith. An invented result. 2025. doi:10.1234/absent"}
	if _, err := CheckInput(context.Background(), input, options); err == nil {
		t.Fatal("DOI outage was published as a completed adjudication")
	}
}
