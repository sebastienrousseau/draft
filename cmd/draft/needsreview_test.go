// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"encoding/json"
	"io"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/pipeline"
)

// A script sees that an article needs a review, and nothing when it does not.
func TestTheJobRecordSaysWhatNeedsReview(t *testing.T) {
	for _, needs := range []bool{true, false} {
		var rec jobRecord
		noteEvent(&rec, pipeline.DoneEvent{NeedsReview: needs}, io.Discard)
		b, err := json.Marshal(rec)
		if err != nil || strings.Contains(string(b), `"needs_review":true`) != needs || strings.Contains(string(b), "needs_review") != needs {
			t.Errorf("%v: %s, %v", needs, b, err)
		}
	}
}
