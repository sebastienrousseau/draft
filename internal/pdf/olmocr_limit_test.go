// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pdf

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

// Once the model has answered a page, a page that takes four times as long
// as the answered ones usually do is given up on then, not at the fixed
// limit: on the benchmark the slowest answered page took 172 s, the median
// 56 s, and the pages that never finished held the run 13 minutes each.
func TestOlmOCRGivesUpOnAPageFarSlowerThanTheRest(t *testing.T) {
	needPoppler(t)
	defer func(d, f time.Duration) { olmocrPageTimeout, olmocrPageFloor = d, f }(olmocrPageTimeout, olmocrPageFloor)
	olmocrPageTimeout, olmocrPageFloor = 20*time.Second, 200*time.Millisecond
	f := newFakeOCR(t, func(n int, req ocrRequest) (string, string) {
		if n == 1 { // page 2 never finishes
			<-req.done
		}
		time.Sleep(20 * time.Millisecond)
		return answer("Model page."), "stop"
	})
	start := time.Now()
	text, err := ExtractReader(context.Background(), "testdata/three-pages.pdf", ReaderOlmOCR, f.server())
	if err != nil {
		t.Fatal(err)
	}
	if took := time.Since(start); took > 5*time.Second {
		t.Errorf("the run took %v: the slow page was held to the 20 s limit, not to the floor", took)
	}
	pages := strings.Split(text, "\f")
	if len(pages) != 4 || !strings.Contains(pages[1], "second page") || pages[2] != "Model page." {
		t.Errorf("pages = %q, want page 2 from pdftotext and the rest from the model", pages)
	}
}

func TestThePageLimitFollowsThePagesBefore(t *testing.T) {
	defer func(d, f time.Duration) { olmocrPageTimeout, olmocrPageFloor = d, f }(olmocrPageTimeout, olmocrPageFloor)
	olmocrPageTimeout, olmocrPageFloor = 10*time.Minute, time.Minute
	s := time.Second
	for _, c := range []struct {
		took []time.Duration
		want time.Duration
	}{
		{nil, 10 * time.Minute},                              // nothing answered yet
		{[]time.Duration{56 * s}, 224 * s},                   // four times the median
		{[]time.Duration{90 * s, 10 * s, 50 * s}, 200 * s},   // the median, not the mean or the last
		{[]time.Duration{5 * s}, time.Minute},                // never under the floor
		{[]time.Duration{4 * time.Minute}, 10 * time.Minute}, // never over the limit
	} {
		if got := pageLimit(c.took); got != c.want {
			t.Errorf("pageLimit(%v) = %v, want %v", c.took, got, c.want)
		}
	}
}

// The limit is the page's, not each attempt's: an answer cut off near the
// limit leaves its retry only what remains, or a page could hold the run
// twice as long as the limit says.
func TestOlmOCRPageLimitCoversItsRetry(t *testing.T) {
	needPoppler(t)
	defer func(d time.Duration) { olmocrPageTimeout = d }(olmocrPageTimeout)
	olmocrPageTimeout = time.Second
	// Timed from the first request: starting pdftotext and pdftoppm takes a
	// loaded machine longer than the limit itself.
	asked := make(chan time.Time, 1)
	f := newFakeOCR(t, func(n int, req ocrRequest) (string, string) {
		if n == 0 {
			asked <- time.Now()
			time.Sleep(800 * time.Millisecond)
			return answer("cut"), "length"
		}
		<-req.done
		return "", "stop"
	})
	_, err := ExtractReader(context.Background(), "testdata/three-pages.pdf", ReaderOlmOCR, f.server())
	if !errors.Is(err, ErrPageTimeout) {
		t.Fatalf("err = %v, want the first page timed out", err)
	}
	if took := time.Since(<-asked); took > 1500*time.Millisecond {
		t.Errorf("the first page took %v against a 1 s limit", took)
	}
}
