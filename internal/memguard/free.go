// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package memguard

import (
	"errors"
	"regexp"
	"strconv"
)

var (
	vmPageSizePat = regexp.MustCompile(`page size of (\d+) bytes`)
	vmPagesPat    = regexp.MustCompile(`(?m)^Pages (?:free|inactive|speculative):\s+(\d+)\.`)
)

// Free returns the memory currently free or immediately reclaimable in bytes:
// MemAvailable on Linux, and free + inactive + speculative pages on macOS.
func (p Probe) Free() (int64, error) {
	switch p.GOOS {
	case "linux":
		if avail, err := p.meminfo("MemAvailable:"); err == nil {
			return avail, nil
		}
		return p.meminfo("MemFree:")
	case "darwin":
		out, err := p.Run("vm_stat")
		if err != nil {
			return 0, err
		}
		return parseVMStatFree(string(out))
	}
	return 0, errors.New("not known on " + p.GOOS)
}

func parseVMStatFree(s string) (int64, error) {
	pageSize := int64(4096)
	if m := vmPageSizePat.FindStringSubmatch(s); m != nil {
		pageSize, _ = strconv.ParseInt(m[1], 10, 64)
	}
	matches := vmPagesPat.FindAllStringSubmatch(s, -1)
	if len(matches) == 0 {
		return 0, errors.New("no page counts in vm_stat's output")
	}
	var pages int64
	for _, m := range matches {
		n, _ := strconv.ParseInt(m[1], 10, 64)
		pages += n
	}
	return pages * pageSize, nil
}
