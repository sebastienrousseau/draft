// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sebastienrousseau/draft/engine"
)

func TestScheduledJobKeepsDateAndResetsForTheNextJob(t *testing.T) {
	cfg := testConfig(t)
	src := filepath.Join(t.TempDir(), "paper.txt")
	if err := os.WriteFile(src, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	events := make(chan Event, 256)
	eng := &fakeEngine{name: "fixture", writer: func(int) (string, bool) { return validArticle("."), false }}
	r := NewRunner(cfg, []engine.Engine{eng}, events)
	future := time.Date(2032, 2, 3, 0, 0, 0, 0, time.UTC)
	r.Run(context.Background(), Job{Sources: []string{src}, PublishDate: future})
	var done DoneEvent
	for len(events) > 0 {
		e := <-events
		if err, ok := e.(ErrEvent); ok {
			t.Fatal(err)
		}
		if d, ok := e.(DoneEvent); ok {
			done = d
		}
	}
	if !strings.Contains(done.OutputPath, filepath.Join("2032-02-03", "final", "2032-02-03-")) {
		t.Fatalf("scheduled output: %s", done.OutputPath)
	}
	final, err := os.ReadFile(done.OutputPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(final), `date: "February 3, 2032"`) {
		t.Fatal("frontmatter did not use scheduled date")
	}
	manifest, err := os.ReadFile(done.ManifestPath)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(manifest), `2032-02-03T`) {
		t.Fatal("publishing date fabricated the generation timestamp")
	}
	r.Run(context.Background(), Job{Sources: []string{src}})
	if r.datedDir() != filepath.Join(cfg.DraftsDir, time.Now().Format("2006-01-02")) {
		t.Fatal("a scheduled date leaked into the next job")
	}
}

func TestUnscheduledJobKeepsItsStartingDay(t *testing.T) {
	cfg := testConfig(t)
	r := NewRunner(cfg, nil, nil)
	r.started = time.Date(2020, 12, 31, 23, 59, 59, 0, time.UTC)
	if got, want := r.datedDir(), filepath.Join(cfg.DraftsDir, "2020-12-31"); got != want {
		t.Fatalf("the running job changed its publishing day: %s != %s", got, want)
	}
}
