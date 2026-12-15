// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package config

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

type batchBrokenReader struct{}

func (batchBrokenReader) Read([]byte) (int, error) { return 0, errors.New("reader failed") }

func TestBatchInputBoundsAndScalarErrors(t *testing.T) {
	if _, err := ParseBatch(batchBrokenReader{}); err == nil {
		t.Fatal("read failure lost")
	}
	if _, err := ParseBatch(strings.NewReader(strings.Repeat("x", maxBatchBytes+1))); err == nil {
		t.Fatal("oversize accepted")
	}
	for _, text := range []string{
		"archive=x\njob.1.source=", "archive=x\njob.1.source=\"\"", "archive=x\njob.1.source= #empty",
		"job.1.source=x", "archive=x\njob.01.source=a", "archive=x\njob.1.source=a\njob.1.merge=false\njob.1.merge=true",
	} {
		if _, err := ParseBatch(strings.NewReader(text)); err == nil {
			t.Errorf("accepted %q", text)
		}
	}
	got, err := ParseBatch(strings.NewReader("; heading\narchive='Archive path' ; comment\ntopics=Sources\njob.3.source=\"a file.txt\" # comment\njob.3.merge=false\n"))
	if err != nil || got.Archive != "Archive path" || len(got.Jobs) != 1 || got.Jobs[0].Merge {
		t.Fatalf("literal values: %+v %v", got, err)
	}
	if _, err := ParseBatch(strings.NewReader("archive=x\ntopics=Sources\n")); err != nil {
		t.Fatal(err)
	}
}

func TestBatchQuotedValuesRejectTrailingGarbage(t *testing.T) {
	for _, value := range []string{`"Archive"garbage`, `'Archive' extra`} {
		if _, err := ParseBatch(strings.NewReader("archive=" + value + "\njob.1.source=a\n")); err == nil {
			t.Errorf("ambiguous quoted value accepted: %s", value)
		}
	}
}

func TestBatchSingleSourcePreservesCommas(t *testing.T) {
	b, err := ParseBatch(strings.NewReader("archive=Archives\njob.1.source='paper, revised.pdf'\n"))
	if err != nil || len(b.Jobs) != 1 || len(b.Jobs[0].Sources) != 1 || b.Jobs[0].Sources[0] != "paper, revised.pdf" {
		t.Fatalf("single source changed: %+v %v", b, err)
	}
}

func TestBatchParserRejectsExcessInputsBeforeExecution(t *testing.T) {
	var sources []string
	for i := 0; i < 257; i++ {
		sources = append(sources, fmt.Sprintf("paper-%d.pdf", i))
	}
	text := "archive=Archives\njob.1.merge=true\njob.1.sources=" + strings.Join(sources, ",") + "\n"
	if _, err := ParseBatch(strings.NewReader(text)); err == nil {
		t.Fatal("parser accepted more than 256 inputs")
	}
}
