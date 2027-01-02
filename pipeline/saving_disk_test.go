// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// On a full disk os.WriteFile leaves an empty file behind, which looks like a
// saved one. Every file of an article's set is written whole or not at all.
func TestAnArticlesFilesAreNeverWrittenInPlace(t *testing.T) {
	inPlace := regexp.MustCompile(`\bos\.(?:WriteFile|Create)\(`)
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range files {
		if matched, _ := filepath.Match("*_test.go", name); matched {
			continue
		}
		src, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		if at := inPlace.FindString(string(src)); at != "" {
			t.Errorf("%s calls %s), which can leave half a file; use atomicfile", name, at)
		}
	}
}
