// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package resolve

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/sebastienrousseau/draft/internal/fetch"
)

type refusing struct {
	err   error
	asked int
}

func (r *refusing) RoundTrip(*http.Request) (*http.Response, error) {
	r.asked++
	return nil, fmt.Errorf("dial: %w", r.err)
}

// The fetch guard's refusal is final: the same address is refused again,
// so it is not retried, and not waited on.
func TestAGuardRefusalIsNotRetried(t *testing.T) {
	for _, refusal := range []error{fetch.ErrPrivateAddress, fetch.ErrNotHTTPS} {
		rt := &refusing{err: refusal}
		waited := false
		f := &Fetcher{Client: &http.Client{Transport: rt}, sleep: func(context.Context, time.Duration) error {
			waited = true
			return nil
		}}
		if _, err := f.Get(context.Background(), "https://10.0.0.1/a.pdf"); !errors.Is(err, refusal) {
			t.Errorf("err = %v, want %v", err, refusal)
		}
		if rt.asked != 1 || waited {
			t.Errorf("%v: asked %d times, waited %v; want once, no wait", refusal, rt.asked, waited)
		}
	}
}
