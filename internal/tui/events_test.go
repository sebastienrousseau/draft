// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package tui

import (
	"context"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/pipeline"
)

// The dashboard listens for one event at a time. An event it did not know
// ended the listening, so an article with a sentence on no claim, which the
// run reports as an UnsupportedEvent, was saved while the dashboard stayed
// at "validate and save" for good.
func TestTheDashboardListensPastAnEventItDoesNotShow(t *testing.T) {
	type later struct{}
	for _, unseen := range []pipeline.Event{pipeline.UnsupportedEvent("A sentence on no claim."), later{}} {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		var m tea.Model = New(ctx, cancel, config.Config{}, pipeline.NewRunner(config.Config{}, nil, nil), []pipeline.Job{{Sources: []string{"a.pdf"}}})
		events := m.(Model).events
		events <- unseen
		events <- pipeline.DoneEvent{OutputPath: "a-final.md", Words: 600}
		listen := waitForEvent(events)
		for range 2 {
			if listen == nil {
				t.Fatalf("after %T the dashboard stopped listening", unseen)
			}
			m, listen = m.Update(listen())
		}
		if !m.(Model).allDone {
			t.Errorf("after %T the finished job is not shown as finished", unseen)
		}
	}
}
