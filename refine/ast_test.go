// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package refine

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var forbiddenScorePat = regexp.MustCompile(`(?i)(?:^|[^a-z])(?:score|scores|scoring|rating|ratings|grade|grades|grading)(?:[^a-z]|$)`)

// TestNoCodePathReadsAScore walks every non-test Go file in package refine and
// verifies that no identifier, field, tag or string literal introduces numeric
// reviewer quality scoring, grading or rating (plan item P2.7).
func TestNoCodePathReadsAScore(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	checked := 0
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		checked++
		file, err := parser.ParseFile(fset, filepath.Clean(name), nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", name, err)
		}
		ast.Inspect(file, func(n ast.Node) bool {
			switch node := n.(type) {
			case *ast.Ident:
				if m := forbiddenScorePat.FindString(splitCamel(node.Name)); m != "" {
					t.Errorf("%s: identifier %q contains forbidden term %q", name, node.Name, strings.TrimSpace(m))
				}
			case *ast.BasicLit:
				if m := forbiddenScorePat.FindString(node.Value); m != "" {
					t.Errorf("%s: literal %s contains forbidden term %q", name, node.Value, strings.TrimSpace(m))
				}
			}
			return true
		})
	}
	if checked == 0 {
		t.Fatal("no production Go files inspected in refine/")
	}
}

func splitCamel(ident string) string {
	var b strings.Builder
	for i, r := range ident {
		if i > 0 && r >= 'A' && r <= 'Z' {
			b.WriteByte(' ')
		}
		b.WriteRune(r)
	}
	return b.String()
}
