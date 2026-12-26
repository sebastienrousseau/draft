// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/engine"
)

// metered answers like fakeEngine and reports the tokens each call used.
type metered struct{ *fakeEngine }

func (m *metered) Generate(ctx context.Context, req engine.Request) (engine.Result, error) {
	res, err := m.fakeEngine.Generate(ctx, req)
	res.Usage = engine.Usage{InputTokens: 100, OutputTokens: 40, Reported: true}
	return res, err
}

// After extraction the run says how many model calls it made and the
// tokens they read and wrote, on a line of its own after "verified N
// claim(s)", so make bench-offline can tell prefill from generation and
// the verified line its parsers match is unchanged.
func TestExtractionReportsItsCallsAndTokens(t *testing.T) {
	_, errText, logs := drain(t, testConfig(t), []engine.Engine{&metered{okEngine("fake")}}, Job{Sources: []string{writeSource(t)}})
	if errText != "" {
		t.Fatal(errText)
	}
	i := slices.IndexFunc(logs, func(l string) bool { return strings.HasPrefix(l, "verified ") })
	if i < 0 || i+1 >= len(logs) || logs[i+1] != "extraction: 1 call(s), 100 input token(s), 40 output token(s)" {
		t.Fatalf("logs around the verified line: %q", logs)
	}

	_, _, logs = drain(t, testConfig(t), []engine.Engine{okEngine("fake")}, Job{Sources: []string{writeSource(t)}})
	if !slices.Contains(logs, "extraction: 1 call(s), tokens not reported") {
		t.Errorf("a backend that reports no usage: %q", logs)
	}
}
