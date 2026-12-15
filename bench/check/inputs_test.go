// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package check

import (
	"context"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPinnedInputsAreFetchedOnceAndReverifiedOnDisk(t *testing.T) {
	data := `{"items":["first","second"]}`
	sum := fmt.Sprintf("%x", sha256.Sum256([]byte(data)))
	hits := 0
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { hits++; fmt.Fprint(w, data) }))
	defer server.Close()
	dir := t.TempDir()
	cache := NewInputCache(dir, server.Client())
	for i, want := range []string{"first", "second"} {
		got, err := cache.Read(context.Background(), fmt.Sprintf("%s#json=/items/%d", server.URL, i), sum)
		if err != nil || got != want {
			t.Fatalf("%q %v", got, err)
		}
	}
	if hits != 1 {
		t.Fatalf("downloaded identical input %d times", hits)
	}
	if err := os.WriteFile(filepath.Join(dir, sum+".bin"), []byte("corrupt"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := NewInputCache(dir, server.Client()).Read(context.Background(), server.URL+"#json=/items/0", sum); err == nil {
		t.Fatal("corrupt disk input accepted")
	}
}

func TestInputPointersAndByteLimitsFailClosed(t *testing.T) {
	data := `{"key/~":["ok"]}`
	sum := fmt.Sprintf("%x", sha256.Sum256([]byte(data)))
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, data) }))
	defer server.Close()
	cache := NewInputCache("", server.Client())
	if got, err := cache.Read(context.Background(), server.URL+"#json=/key~1~0/0", sum); err != nil || got != "ok" {
		t.Fatalf("%q %v", got, err)
	}
	for _, fragment := range []string{"json=/missing", "json=/key~1~0/-1", "json=/key~1~0/2", "json=/key~1~0/no", "json=/key~1~0/+0", "json=/key~1~0/-0", "json=/key~1~0/00", "json=/key~2", "bad=/key"} {
		if _, err := cache.Read(context.Background(), server.URL+"#"+fragment, sum); err == nil {
			t.Fatal(fragment)
		}
	}
	if _, err := cache.Read(context.Background(), server.URL, strings.Repeat("a", 64)); err == nil {
		t.Fatal("wrong digest accepted")
	}
	small := NewInputCache("", server.Client())
	small.maxResourceBytes = 4
	if _, err := small.Read(context.Background(), server.URL, sum); err == nil {
		t.Fatal("oversized resource accepted")
	}
}
