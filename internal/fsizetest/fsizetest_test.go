// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package fsizetest

import (
	"flag"
	"os"
	"path/filepath"
	"testing"
)

// setLogFlag points -test.testlogfile at path for the rest of the test.
func setLogFlag(t *testing.T, path string) {
	t.Helper()
	f := flag.Lookup("test.testlogfile")
	if f == nil {
		t.Fatal("the test binary has no -test.testlogfile flag")
	}
	old := f.Value.String()
	if err := flag.Set("test.testlogfile", path); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = flag.Set("test.testlogfile", old) })
}

// The limit clears the log by the headroom, however long the log is.
func TestLimitClearsTheLog(t *testing.T) {
	log := filepath.Join(t.TempDir(), "testlog.txt")
	if err := os.WriteFile(log, make([]byte, 300_000), 0o600); err != nil {
		t.Fatal(err)
	}
	setLogFlag(t, log)
	if got, want := Limit(), int64(300_000+headroom); got != want {
		t.Errorf("Limit() = %d, want %d", got, want)
	}
}

// With no log to read, as under go test -count=1, the headroom alone is
// the limit.
func TestLimitWithoutALog(t *testing.T) {
	setLogFlag(t, filepath.Join(t.TempDir(), "missing"))
	if got := Limit(); got != headroom {
		t.Errorf("Limit() = %d, want %d", got, headroom)
	}
}
