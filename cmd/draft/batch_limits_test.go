// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"bytes"
	"context"
	"fmt"
	"testing"

	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/internal/fetch"
	"github.com/sebastienrousseau/draft/pipeline"
)

func TestBatchRejectsExcessInputsBeforeAnyDownload(t *testing.T) {
	cfg, b, base := batchFixture(t)
	b.Jobs = b.Jobs[:1]
	b.Jobs[0].Sources = nil
	for i := 0; i < 257; i++ {
		b.Jobs[0].Sources = append(b.Jobs[0].Sources, fmt.Sprintf("https://example.org/paper-%d.pdf", i))
	}
	saved := newFetchClient
	t.Cleanup(func() { newFetchClient = saved })
	newFetchClient = func(config.Config) *fetch.Client {
		t.Fatal("download started before input-count validation")
		return nil
	}
	process := func(context.Context, pipeline.Job) (pipeline.DoneEvent, []string, error) {
		t.Fatal("excess inputs reached model")
		return pipeline.DoneEvent{}, nil, nil
	}
	var sink bytes.Buffer
	if executeBatch(context.Background(), cfg, b, base, process, &sink, &sink) != 1 {
		t.Fatal("excess inputs accepted")
	}
}
