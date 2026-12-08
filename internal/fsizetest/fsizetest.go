// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package fsizetest gives tests that lower RLIMIT_FSIZE a limit the test
// runner's own log stays under.
//
// The limit is per process, and go test's log of every file and variable a
// test touches (-test.testlogfile, kept for the test cache) shares it. The
// log is flushed 4 KiB at a time, so a flush that lands while the limit is
// low fails with EFBIG, and go test fails the package after every test has
// passed. How much was logged before the window decides whether a flush
// lands in it, which is why the failure came and went between runners.
package fsizetest

import (
	"flag"
	"os"
)

// headroom covers what the log can gain while the limit is in force: its
// unflushed buffer and the few entries the test's own calls add.
const headroom = 64 << 10

// Limit is a file-size limit above anything the test log can reach while it
// is in force. A test that writes a file past it still gets EFBIG.
func Limit() int64 {
	var size int64
	if f := flag.Lookup("test.testlogfile"); f != nil {
		if fi, err := os.Stat(f.Value.String()); err == nil {
			size = fi.Size()
		}
	}
	return size + headroom
}
