// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/internal/atomicfile"
)

const batchSnapshotLimit int64 = 64 << 20

var batchTempDir = os.MkdirTemp

var batchOpenSource = func(path string) (io.ReadCloser, error) { return os.Open(path) }

type batchSnapshot struct{ original, path, digest string }

func batchSource(path string, limit int64) ([]byte, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > limit {
		return nil, fmt.Errorf("source %s must be a regular file within the remaining %d-byte snapshot budget", path, limit)
	}
	f, err := batchOpenSource(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("source grew beyond the snapshot budget")
	}
	return data, nil
}

func stageBatchSources(archive string, paths []string, limit int64) (dir string, snapshots []batchSnapshot, err error) {
	if len(paths) == 0 || len(paths) > config.MaxBatchSources {
		return "", nil, fmt.Errorf("a batch job requires 1 to %d sources", config.MaxBatchSources)
	}
	if err = os.MkdirAll(archive, 0700); err != nil {
		return "", nil, err
	}
	dir, err = batchTempDir(archive, "job-")
	if err != nil {
		return "", nil, err
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, os.RemoveAll(dir))
		}
	}()
	seen := map[string]bool{}
	for i, source := range paths {
		source = filepath.Clean(source)
		if seen[source] {
			return dir, nil, fmt.Errorf("duplicate batch source %s", source)
		}
		seen[source] = true
		data, readErr := batchSource(source, limit)
		if readErr != nil {
			return dir, nil, readErr
		}
		limit -= int64(len(data))
		path := filepath.Join(dir, fmt.Sprintf("%03d-%s", i+1, filepath.Base(source)))
		if err = atomicfile.Write(path, data, 0600); err != nil {
			return dir, nil, err
		}
		sum := sha256.Sum256(data)
		snapshots = append(snapshots, batchSnapshot{source, path, hex.EncodeToString(sum[:])})
	}
	return dir, snapshots, nil
}

// Every original is checked before any removal. An edit during generation is
// preserved, while the successful article retains its exact snapshot inputs.
func finishBatchArchive(snapshots []batchSnapshot) error {
	for _, s := range snapshots {
		data, err := batchSource(s.original, batchSnapshotLimit)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(data)
		if hex.EncodeToString(sum[:]) != s.digest {
			return fmt.Errorf("source changed during drafting; preserved %s; the article uses its archive snapshot", s.original)
		}
	}
	for _, s := range snapshots {
		if err := os.Remove(s.original); err != nil {
			return fmt.Errorf("article saved, but could not archive %s: %w", s.original, err)
		}
	}
	return nil
}
