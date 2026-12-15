// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package resolve

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"
)

func TestFetcherPolicyBeforeNetworkIO(t *testing.T) {
	f := &Fetcher{}
	if f.attempts() != 3 || f.timeout() != 20*time.Second || f.maxBody() != 4<<20 || f.client() != http.DefaultClient {
		t.Fatal("request defaults changed")
	}
	custom := &http.Client{}
	f.Client = custom
	if f.client() != custom {
		t.Fatal("configured client ignored")
	}
	f.Attempts = 1
	if f.attempts() != 1 {
		t.Fatal("single attempt ignored")
	}
	stop := errors.New("sleeper called")
	f.sleep = func(context.Context, time.Duration) error { return stop }
	if err := f.wait(context.Background(), 0); !errors.Is(err, stop) {
		t.Fatalf("injected sleeper not called: %v", err)
	}
}

func TestSingleAttemptNeverBacksOff(t *testing.T) {
	waited := false
	f := &Fetcher{Attempts: 1, Client: &http.Client{Transport: &recording{}},
		sleep: func(context.Context, time.Duration) error { waited = true; return errors.New("unexpected backoff") },
	}
	_, err := f.Get(context.Background(), "https://example.org/record")
	if err == nil || waited {
		t.Fatalf("single attempt: error=%v, waited=%v", err, waited)
	}
}

func TestDOIHandlesBaseUsesTheConfiguredTransport(t *testing.T) {
	for _, base := range []string{"", "https://example.org/handles/"} {
		rt := &recording{}
		f := &Fetcher{Attempts: 1, Client: &http.Client{Transport: rt}}
		if _, err := f.DOIExists(context.Background(), base, "10.1/x"); err == nil {
			t.Fatal("transport error lost")
		}
		want := base
		if want == "" {
			want = DOIHandles
		}
		if rt.url != want+"10.1%2Fx" {
			t.Fatalf("DOI address = %q, want %q", rt.url, want+"10.1%2Fx")
		}
	}
}
