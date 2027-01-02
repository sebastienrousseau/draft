// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package resolve

import (
	"context"
	"sync/atomic"

	"github.com/sebastienrousseau/draft/refs"
)

// Extra is a lookup that is asked after the others and is not needed for an
// answer: a second search of a source, to find a work an entry gets wrong. When
// it fails the entry stays as the others left it, not found and never clean, and
// it is not asked again in the run: a source that refuses one search refuses the
// next, and each refusal costs its wait.
type Extra struct {
	Lookup
	down atomic.Bool
}

// Find asks the lookup, unless it has failed before.
func (e *Extra) Find(ctx context.Context, ref refs.Reference) ([]Work, []byte, error) {
	if e.down.Load() {
		return nil, nil, nil
	}
	works, body, err := e.Lookup.Find(ctx, ref)
	if err != nil {
		e.down.Store(true)
		return nil, nil, nil
	}
	return works, body, nil
}
