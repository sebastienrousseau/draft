// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package engine

import (
	"errors"
	"io"
)

// ErrOutputTooLarge reports a provider that wrote more than any answer needs.
// The prompt carries text from a downloaded document, so a provider talked
// into writing without end must not be able to exhaust memory or hold a run
// until its timeout.
var ErrOutputTooLarge = errors.New("provider output over the limit")

// providerOutputLimit caps what is read from one call. A streamed article of
// about 30 KB arrives as roughly 1 MB of stream-json events, so 64 MiB leaves
// wide headroom while still bounding the call. A variable so tests can lower it.
var providerOutputLimit int64 = 64 << 20

// cappedReader fails with ErrOutputTooLarge once more than left bytes have
// been asked of it, where io.LimitReader would report a clean EOF and let a
// cut-off answer pass as complete.
type cappedReader struct {
	r    io.Reader
	left int64
}

func (c *cappedReader) Read(p []byte) (int, error) {
	if c.left <= 0 {
		return 0, ErrOutputTooLarge
	}
	if int64(len(p)) > c.left {
		p = p[:c.left]
	}
	n, err := c.r.Read(p)
	c.left -= int64(n)
	return n, err
}
