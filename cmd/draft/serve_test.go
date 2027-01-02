// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/pipeline"
	"github.com/sebastienrousseau/draft/provenance"
)

const serveMeta = `"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientCapabilities":{}}`

// callLine is a 2026-07-28 tools/call request.
func callLine(id int, tool, args string) string {
	return `{"jsonrpc":"2.0","id":` + itoaServe(id) + `,"method":"tools/call","params":{"name":"` + tool + `","arguments":` + args + `,` + serveMeta + `}}`
}

func itoaServe(i int) string { b, _ := json.Marshal(i); return string(b) }

// serveSession runs `draft serve --root root` over stdio with lines as
// input, and returns each reply's result keyed by id.
func serveSession(t *testing.T, root string, lines ...string) map[float64]map[string]any {
	t.Helper()
	t.Setenv("DRAFT_NO_CONFIG", "1")
	t.Setenv("DRAFT_CACHE_DIR", t.TempDir())
	old := serveStdin
	serveStdin = strings.NewReader(strings.Join(lines, "\n") + "\n")
	t.Cleanup(func() { serveStdin = old })
	var out, errOut bytes.Buffer
	if code := run([]string{"serve", "--root", root}, &out, &errOut); code != 0 {
		t.Fatalf("exit %d: %s", code, errOut.String())
	}
	replies := map[float64]map[string]any{}
	for _, l := range strings.Split(strings.TrimSpace(out.String()), "\n") {
		var m map[string]any
		if err := json.Unmarshal([]byte(l), &m); err != nil {
			t.Fatalf("stdout holds a line that is not a message: %q", l)
		}
		r, _ := m["result"].(map[string]any)
		replies[m["id"].(float64)] = r
	}
	return replies
}

func text(r map[string]any) string {
	c, _ := r["content"].([]any)
	if len(c) == 0 {
		return ""
	}
	return c[0].(map[string]any)["text"].(string)
}

func TestServeToolsOverStdio(t *testing.T) {
	day, stem := writeSet(t, "# Title\n\nA grounded sentence about a result.", false)
	if err := os.WriteFile(filepath.Join(day, "paper.md"), []byte(checkManuscript), 0o644); err != nil {
		t.Fatal(err)
	}
	r := serveSession(t, day,
		`{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{`+serveMeta+`}}`,
		callLine(2, "verify", `{"path":"final/`+stem+`-final.md"}`),
		callLine(3, "check", `{"path":"paper.md","offline":true}`),
		callLine(4, "ledger", `{"path":"final/`+stem+`-final.md"}`),
	)
	var names []string
	for _, tool := range r[1]["tools"].([]any) {
		names = append(names, tool.(map[string]any)["name"].(string))
	}
	if strings.Join(names, ",") != "check,verify,ledger" {
		t.Errorf("tools %v", names)
	}
	if v := r[2]; v["isError"] != false || v["structuredContent"].(map[string]any)["verified"] != true {
		t.Errorf("verify: %v", v)
	}
	if c := r[3]; c["isError"] != false || !strings.Contains(text(c), "draft.check-report") {
		t.Errorf("check: %v", c)
	}
	if l := r[4]; l["isError"] != true || !strings.Contains(text(l), "no ledger digest") {
		t.Errorf("ledger without a recorded digest: %v", l)
	}
}

// Only the ledger the manifest's digest names is returned; another file
// named like a ledger (a failed attempt's, or a modified one) is not.
func TestLedgerToolReturnsOnlyTheBoundLedger(t *testing.T) {
	day, stem := writeSet(t, "# Title\n\nA grounded sentence about a result.", false)
	ledger := []byte(`{"claims":[{"id":"c1","quote":"A grounded sentence"}]}`)
	sum := sha256.Sum256(ledger)
	body, _ := os.ReadFile(filepath.Join(day, "source", stem+"-body.md"))
	man := provenance.NewManifest(provenance.ManifestInput{Title: "x", Body: string(body), Version: "0.0.34", LedgerSHA256: hex.EncodeToString(sum[:])})
	mb, _ := json.Marshal(man)
	must := func(p string, b []byte) {
		if err := os.WriteFile(p, b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	must(filepath.Join(day, "provenance", stem+"-c2pa.json"), mb)
	must(filepath.Join(day, "a-leftover"+pipeline.LedgerJSONSuffix), []byte(`{"claims":[{"quote":"not this one"}]}`))
	if err := os.Mkdir(filepath.Join(day, "unreadable"+pipeline.LedgerJSONSuffix), 0o755); err != nil {
		t.Fatal(err)
	}
	final := `{"path":"final/` + stem + `-final.md"}`
	if l := serveSession(t, day, callLine(1, "ledger", final))[1]; l["isError"] != true {
		t.Errorf("a ledger was returned that the manifest does not name: %v", l)
	}
	must(filepath.Join(day, stem+pipeline.LedgerJSONSuffix), ledger)
	l := serveSession(t, day, callLine(1, "ledger", final))[1]
	if l["isError"] != false || !strings.Contains(text(l), "A grounded sentence") {
		t.Errorf("ledger: %v", l)
	}
}

func TestToolsRefusePathsOutsideTheRoot(t *testing.T) {
	day, stem := writeSet(t, "# Title\n\nA grounded sentence about a result.", false)
	outside := filepath.Join(t.TempDir(), "secret.md")
	if err := os.WriteFile(outside, []byte("secret"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(day, "final", "link.md")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(day, "x.md"), []byte("beside the served folder"), 0o644); err != nil {
		t.Fatal(err)
	}
	abs, _ := json.Marshal(map[string]string{"path": outside}) // escapes a Windows path's backslashes
	args := []string{`{"path":"../x.md"}`, string(abs), `{"path":"link.md"}`}
	var lines []string
	for i, a := range args {
		lines = append(lines, callLine(i, "check", a))
	}
	// Served from the set's final folder, the set's own day folder is
	// outside, and verify and the ledger read there.
	finalDir := filepath.Join(day, "final")
	for i, tool := range []string{"verify", "ledger"} {
		lines = append(lines, callLine(10+i, tool, `{"path":"`+stem+`-final.md"}`))
	}
	r := serveSession(t, finalDir, lines...)
	for id, res := range r {
		if res["isError"] != true || !strings.Contains(text(res), "outside the folder") {
			t.Errorf("call %v: %v", id, res)
		}
	}
	if len(r) != 5 {
		t.Errorf("%d replies", len(r))
	}
}

// The tools read; none writes under the folder they serve.
func TestNoToolWritesUnderTheRoot(t *testing.T) {
	day, stem := writeSet(t, "# Title\n\nA grounded sentence about a result.", false)
	if err := os.WriteFile(filepath.Join(day, "paper.md"), []byte(checkManuscript), 0o644); err != nil {
		t.Fatal(err)
	}
	before := snapshot(t, day)
	serveSession(t, day,
		callLine(1, "verify", `{"path":"final/`+stem+`-final.md","require_signature":true}`),
		callLine(2, "check", `{"path":"paper.md","offline":true}`),
		callLine(3, "ledger", `{"path":"final/`+stem+`-final.md"}`))
	if after := snapshot(t, day); after != before {
		t.Errorf("the served folder changed:\nbefore %s\nafter  %s", before, after)
	}
}

// snapshot is every path under dir, each file with the SHA-256 of its
// contents. A folder is listed by name only: NTFS updates a folder's
// modification time lazily, after the writes that made the set, and a
// file added or removed already shows in the list.
func snapshot(t *testing.T, dir string) string {
	t.Helper()
	var b strings.Builder
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			b.WriteString(p + "\n")
			return err
		}
		content, err := os.ReadFile(p)
		sum := sha256.Sum256(content)
		b.WriteString(p + " " + hex.EncodeToString(sum[:]) + "\n")
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func TestToolArgumentErrors(t *testing.T) {
	day, stem := writeSet(t, "# Title\n\nBody.", false)
	if err := os.WriteFile(filepath.Join(day, "paper.xyz"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(day, "final", "notes.md"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(day, "provenance", "bad-c2pa.json"), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := serveSession(t, day,
		callLine(1, "check", `{"path":"paper.md","colour":"red"}`),
		callLine(2, "check", `{}`),
		callLine(3, "check", `{"path":"paper.xyz","offline":true}`),
		callLine(4, "verify", `{"path":7}`),
		callLine(5, "verify", `{"path":"final/notes.md"}`),
		callLine(6, "ledger", `{"path":"final/notes.md"}`),
		callLine(7, "ledger", `{"path":[]}`),
		callLine(8, "ledger", `{"path":"missing.md"}`),
		callLine(9, "ledger", `{"path":"provenance/bad-c2pa.json"}`),
		callLine(10, "verify", `{"path":"missing.md"}`),
	)
	for id, res := range r {
		if res["isError"] != true {
			t.Errorf("call %v was not an error: %v", id, res)
		}
	}
	if !strings.Contains(text(r[5]), "not a draft set file") {
		t.Errorf("a file outside any set: %q", text(r[5]))
	}
	if len(r) != 10 {
		t.Errorf("%d replies", len(r))
	}
	if err := os.Remove(filepath.Join(day, "provenance", stem+"-c2pa.json")); err != nil {
		t.Fatal(err)
	}
	if l := serveSession(t, day, callLine(1, "ledger", `{"path":"final/`+stem+`-final.md"}`))[1]; l["isError"] != true {
		t.Errorf("a set without a manifest: %v", l)
	}
}

func TestJSONResultShapes(t *testing.T) {
	if r := jsonResult([]byte("not json"), true); r.Structured != nil || !r.IsError || r.Text != "not json" {
		t.Errorf("%+v", r)
	}
	if r := jsonResult([]byte(`[1,2]`), false); r.Structured.(map[string]any)["items"] == nil {
		t.Errorf("an array was not wrapped: %+v", r)
	}
}

func TestServeRefusesANonLoopbackAddress(t *testing.T) {
	var out, errOut bytes.Buffer
	for _, argv := range [][]string{{"serve", "--nope"}, {"serve", "extra"}, {"serve", "--root", filepath.Join(t.TempDir(), "missing")}} {
		if code := run(argv, &out, &errOut); code != 2 {
			t.Errorf("%v: exit %d", argv, code)
		}
	}
	errOut.Reset()
	if code := run([]string{"serve", "--http", "0.0.0.0:7777"}, &out, &errOut); code != 1 || !strings.Contains(errOut.String(), "loopback only") {
		t.Errorf("non-loopback --http: exit %d, %s", code, errOut.String())
	}
}
