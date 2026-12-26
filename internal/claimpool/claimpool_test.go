// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package claimpool

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/internal/extractcache"
)

// memStore is a Store in memory.
type memStore map[string]string

func (m memStore) Get(k string) (string, bool) { v, ok := m[k]; return v, ok }
func (m memStore) Put(k, v string) error       { m[k] = v; return nil }

type failingStore struct{ memStore }

func (failingStore) Put(string, string) error { return errors.New("disk full") }

func TestKeyDependsOnSectionAndReader(t *testing.T) {
	a := Key("body", "pdftotext")
	if a == Key("body", "docling") || a == Key("other", "pdftotext") || a != Key("body", "pdftotext") {
		t.Error("the key must follow exactly the section text and the reader")
	}
	if !strings.HasPrefix(a, "pool-") {
		t.Errorf("key %q is not namespaced away from extraction keys", a)
	}
}

func TestAddKeepsEveryOriginAndLoadReadsThemInOrder(t *testing.T) {
	s := memStore{}
	k := Key("body", "r")
	if err := Add(s, k, "ollama/qwen3.5:4b", "offline answer"); err != nil {
		t.Fatal(err)
	}
	if err := Add(s, k, "claude/sonnet", "online answer"); err != nil {
		t.Fatal(err)
	}
	if err := Add(s, k, "ollama/qwen3.5:4b", "a later offline answer"); err != nil {
		t.Fatal(err)
	}
	got := Load(s, k)
	want := []Entry{{Origin: "claude/sonnet", Text: "online answer"}, {Origin: "ollama/qwen3.5:4b", Text: "a later offline answer"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Load = %+v, want %+v", got, want)
	}
}

func TestLoadTreatsAMissingOrDamagedEntryAsEmpty(t *testing.T) {
	s := memStore{"bad": "{not json"}
	if got := Load(s, "absent"); got != nil {
		t.Errorf("absent = %+v", got)
	}
	if got := Load(s, "bad"); got != nil {
		t.Errorf("damaged = %+v", got)
	}
	// A damaged entry is replaced, not appended to.
	if err := Add(s, "bad", "o", "t"); err != nil {
		t.Fatal(err)
	}
	if got := Load(s, "bad"); len(got) != 1 || got[0].Origin != "o" {
		t.Errorf("after replacing a damaged entry: %+v", got)
	}
}

func TestAddBoundsTheOrigins(t *testing.T) {
	s := memStore{}
	for i := range MaxOrigins + 3 {
		if err := Add(s, "k", string(rune('a'+i)), "t"); err != nil {
			t.Fatal(err)
		}
	}
	if got := len(Load(s, "k")); got != MaxOrigins {
		t.Errorf("%d origins kept, want %d", got, MaxOrigins)
	}
	if err := Add(failingStore{memStore{}}, "k", "o", "t"); err == nil {
		t.Error("a store that cannot write reported success")
	}
}

func rec(quote, origin string) claims.Record {
	return claims.Record{Claim: quote, SourceQuote: quote, Origin: origin}
}

func TestUnionAddsOnlyQuotesNotAlreadyCovered(t *testing.T) {
	own := []claims.Record{rec("The system reached 12 pages per second", "claude/sonnet")}
	pooled := []claims.Record{
		rec("reached 12 pages per second", "ollama/qwen"),                       // inside an own quote
		rec("The system reached 12 pages per second in testing", "ollama/qwen"), // contains one
		rec("Latency fell by a third", "ollama/qwen"),                           // new
		rec("LATENCY  fell by a third", "codex/x"),                              // same as the new one
	}
	got, added := Union(own, pooled)
	if added != 1 || len(got) != 2 || got[1].SourceQuote != "Latency fell by a third" || got[1].Origin != "ollama/qwen" {
		t.Errorf("Union = %+v, %d added", got, added)
	}
	if got[0] != own[0] {
		t.Error("own records must come first and unchanged")
	}
}

// draft --clear-cache deletes the pool with the extractions it lives
// beside: a cleared cache that still fed old claims to the next run would
// not be cleared.
func TestClearingTheCacheClearsThePool(t *testing.T) {
	dir := t.TempDir()
	key := Key("A section.", "pdftotext")
	if err := Add(extractcache.Open(dir), key, "ollama/qwen", "answer"); err != nil {
		t.Fatal(err)
	}
	if err := extractcache.Clear(dir); err != nil {
		t.Fatal(err)
	}
	if got := Load(extractcache.Open(dir), key); got != nil {
		t.Errorf("the pool survived a clear: %v", got)
	}
}
