// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pdf

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/sebastienrousseau/draft/internal/extractcache"
)

func TestEmptyOCRAnswersAreNotSuccessfulReadings(t *testing.T) {
	for _, body := range []string{"", "![A model's description](figure.png)"} {
		t.Run(body, func(t *testing.T) {
			var requests atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				text := body
				if requests.Add(1) > 2 {
					text = "Nonempty source text."
				}
				content := "---\nprimary_language: en\nis_rotation_valid: true\nrotation_correction: 0\nis_table: false\nis_diagram: false\n---\n" + text
				_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{
					"message": map[string]string{"content": content}, "finish_reason": "stop",
				}}})
			}))
			defer server.Close()
			run := ocrRun{c: ocrClient{srv: OCRServer{URL: server.URL, Model: "test"}, http: server.Client()}}
			text, ok, err := run.page(context.Background(), []byte("page one"))
			if err != nil || ok || text != "" || len(run.took) != 0 {
				t.Fatalf("empty reading must preserve native text and cannot calibrate throughput: text=%q ok=%v err=%v readings=%v", text, ok, err, run.took)
			}
			text, ok, err = run.page(context.Background(), []byte("page two"))
			if err != nil || !ok || text != "Nonempty source text." || len(run.took) != 1 {
				t.Fatalf("a later actual reading must still succeed and calibrate throughput: text=%q ok=%v err=%v readings=%v", text, ok, err, run.took)
			}
		})
	}
}

func TestEmptyOCRCacheEntryCannotSuppressARealReading(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		content := "---\nprimary_language: en\nis_rotation_valid: true\nrotation_correction: 0\nis_table: false\nis_diagram: false\n---\nUsable source text."
		_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{
			"message": map[string]string{"content": content}, "finish_reason": "stop",
		}}})
	}))
	defer server.Close()
	cache := extractcache.Open(t.TempDir())
	client := ocrClient{srv: OCRServer{URL: server.URL, Model: "test", Cache: cache}, http: server.Client()}
	image := []byte("same page")
	if err := cache.Put(client.pageKey(image), ""); err != nil {
		t.Fatal(err)
	}
	text, cached, err := client.readCached(context.Background(), image, time.Second)
	if err != nil || cached || text != "Usable source text." {
		t.Fatalf("empty legacy cache entry must be reread: text=%q cached=%v err=%v", text, cached, err)
	}
	text, cached, err = client.readCached(context.Background(), image, time.Second)
	if err != nil || !cached || text != "Usable source text." || requests.Load() != 1 {
		t.Fatalf("nonempty reading must be cached: text=%q cached=%v err=%v requests=%d", text, cached, err, requests.Load())
	}
}
