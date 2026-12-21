// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"slices"
	"strings"

	"github.com/sebastienrousseau/draft/internal/pdf"
)

func (r *Runner) recordReaders(readers map[string]string) {
	for name, model := range readers {
		if r.readers == nil {
			r.readers = map[string]string{}
		}
		r.readers[name] = model
	}
}

// readerUsed names the readers that supplied source text. The text claims
// were grounded in can be a vision model's reading, so the manifest names
// its requested model only when that reading actually contributed text.
func (r *Runner) readerUsed() (reader, model string) {
	names := make([]string, 0, len(r.readers))
	for name := range r.readers {
		names = append(names, name)
	}
	slices.Sort(names)
	return strings.Join(names, ","), r.readers[pdf.ReaderOlmOCR]
}
