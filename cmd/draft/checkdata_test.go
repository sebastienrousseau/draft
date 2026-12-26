// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/sebastienrousseau/draft/check"
)

// unsourced runs `draft check --data` on a manuscript of one sentence and
// returns the numbers it says are not in the data.
func unsourced(t *testing.T, name, data, sentence string) (missing []string, code int) {
	t.Helper()
	dir := t.TempDir()
	paper, file := filepath.Join(dir, "paper.md"), filepath.Join(dir, name)
	for path, body := range map[string]string{paper: "# Results\n\n" + sentence + "\n", file: data} {
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	var out, errOut bytes.Buffer
	code = run([]string{"check", "--offline", "--no-support", "--json", "--data", file, paper}, &out, &errOut)
	if code == check.ExitUsage {
		return nil, code
	}
	var rep check.Report
	if err := json.Unmarshal(out.Bytes(), &rep); err != nil {
		t.Fatal(err)
	}
	for _, f := range rep.Findings {
		if f.Code == check.NumUnsourced {
			missing = append(missing, f.Evidence)
		}
	}
	slices.Sort(missing)
	return missing, code
}

// A comma between two cells is not part of a number. Read as text, the row
// "router-s,3.41,8.3" held the one number "3.41,8.3", so every true figure
// beside another numeric column was an error, and "12,345" held 12345.
func TestCheckReadsADataFileByItsCells(t *testing.T) {
	const sentence = "Router-S reached a loss of 3.41 with 8.3 GFLOPs."
	for _, c := range []struct {
		name, file, data, sentence string
		want                       []string
	}{
		{"csv", "r.csv", "model,loss,gflops\nrouter-s,3.41,8.3\n", sentence, nil},
		{"tsv", "r.tsv", "model\tloss\tgflops\nrouter-s\t3.41\t8.3\n", sentence, nil},
		{"json on one line", "r.json", `{"router-s":[3.41,8.3]}`, sentence, nil},
		{"an extension in capitals", "R.CSV", "model,loss,gflops\nrouter-s,3.41,8.3\n", sentence, nil},
		{"rows of different widths", "r.csv", "model,loss,gflops\nrouter-s,3.41,8.3,note\n", sentence, nil},
		{"semicolons, decimal commas", "r.csv", "model;loss;gflops\nrouter-s;3,41;8,3\n", "A loss of 3,41 with 8,3 GFLOPs.", nil},
		{"any other file is text", "r.txt", "loss 3.41 at 8.3 GFLOPs\n", sentence, nil},
		{"a wrong figure", "r.csv", "model,loss,gflops\nrouter-s,3.41,8.3\n", "It used 6.3 GFLOPs.", []string{"6.3"}},
		{"two cells are not one number", "r.csv", "model,a,b\nrouter-s,12,345\n", "It read 12345 pages.", []string{"12345"}},
		{"a quoted cell keeps its thousands", "r.csv", "model,pages\nrouter-s,\"12,345\"\n", "It read 12345 pages.", nil},
	} {
		if got, _ := unsourced(t, c.file, c.data, c.sentence); !slices.Equal(got, c.want) {
			t.Errorf("%s: not in the data %v, want %v", c.name, got, c.want)
		}
	}
}

// A data file that does not parse is an input error: guessing at its cells
// would report on numbers nobody wrote.
func TestCheckRefusesADataFileItCannotRead(t *testing.T) {
	for file, data := range map[string]string{"r.csv": "model,loss\nrouter-s,3\"41\n", "r.json": `{"loss": 3.41`} {
		if _, code := unsourced(t, file, data, "A loss of 3.41."); code != check.ExitUsage {
			t.Errorf("%s: exit %d, want %d", file, code, check.ExitUsage)
		}
	}
}
