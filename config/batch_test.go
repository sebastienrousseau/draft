// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package config

import (
	"strings"
	"testing"
)

func TestBatchManifestKeepsExplicitAndTopicJobs(t *testing.T) {
	got, err := ParseBatch(strings.NewReader(`skeleton = brief
schedule = one-per-day
archive = "Sources/Archives"
out = Drafts
topics = Sources # one merged job per folder
job.10.sources = notes.md, paper.pdf
job.10.merge = true
job.2.source = 2604.05018
`))
	if err != nil {
		t.Fatal(err)
	}
	if got.Archive != "Sources/Archives" || got.Topics != "Sources" || got.Out != "Drafts" || got.Skeleton != "brief" {
		t.Fatalf("wrong batch defaults: %+v", got)
	}
	if len(got.Jobs) != 2 || got.Jobs[0].Name != "2" || got.Jobs[0].Sources[0] != "2604.05018" || got.Jobs[1].Name != "10" || !got.Jobs[1].Merge || len(got.Jobs[1].Sources) != 2 {
		t.Fatalf("wrong jobs: %+v", got.Jobs)
	}
}

func TestBatchManifestRejectsAmbiguousOrUnboundedWork(t *testing.T) {
	for _, text := range []string{
		"", "archive=x", "archive=x\njob.1.source=a\narchive=y",
		"archive=x\njob.1.source=a\nunknown=x", "archive=x\njob.1.source=a\nschedule=hourly",
		"archive=x\njob.1.source=a\njob.1.sources=b", "archive=x\njob.0.source=a",
		"archive=x\njob.1001.source=a", "archive=x\njob.no.source=a", "archive=x\njob.1.unknown=a",
		"archive=x\njob.1.sources=a,,b", "archive=x\njob.1.sources=a,b", "archive=x\njob.1.merge=true",
		"archive=x\njob.1.source=a\njob.1.merge=perhaps", "archive=x\njob.1.source=\"unfinished",
		"archive=x\njob.1.source=a\nnot a setting", "[batch]\narchive=x\njob.1.source=a",
	} {
		if _, err := ParseBatch(strings.NewReader(text)); err == nil {
			t.Errorf("accepted invalid manifest %q", text)
		}
	}
}
