// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pdf

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestOCRBodyDeadlineIsAPageTimeout(t *testing.T) {
	headers := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.(http.Flusher).Flush()
		close(headers)
		<-r.Context().Done()
	}))
	defer server.Close()
	client := ocrClient{srv: OCRServer{URL: server.URL, Model: "model"}, http: server.Client()}
	_, err := client.post(context.Background(), []byte(`{}`), time.Now().Add(500*time.Millisecond))
	select {
	case <-headers:
	default:
		t.Fatal("server did not send response headers before the deadline")
	}
	if !errors.Is(err, ErrPageTimeout) || errors.Is(err, ErrOCRServer) {
		t.Fatalf("body deadline must retain the page-timeout class, got %v", err)
	}
	if got := client.stopFor(err, 1); got != nil {
		t.Fatalf("a late slow page must preserve the earlier successful readings: %v", got)
	}
}

func TestOCRParentDeadlineIsNotARecoverablePageTimeout(t *testing.T) {
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()
	client := ocrClient{srv: OCRServer{URL: "http://127.0.0.1:1", Model: "model"}, http: &http.Client{}}
	_, err := client.post(ctx, []byte(`{}`), time.Now().Add(time.Minute))
	if !errors.Is(err, context.DeadlineExceeded) || !errors.Is(err, ErrOCRServer) || errors.Is(err, ErrPageTimeout) {
		t.Fatalf("parent deadline must stop the run rather than fall back: %v", err)
	}
}
