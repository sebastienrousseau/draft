// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/internal/fetch"
)

var batchMakeDir = os.Mkdir
var batchClaimDay = func(path string) (io.Closer, error) {
	return os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
}

type plannedBatchJob struct {
	config.BatchJob
	Problem string `json:"error,omitempty"`
}

func batchPath(base, path string) string {
	if path == "" || filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(base, path)
}

func batchJobs(b config.Batch, base string) ([]plannedBatchJob, error) {
	jobs := make([]plannedBatchJob, 0, len(b.Jobs))
	for _, j := range b.Jobs {
		jobs = append(jobs, plannedBatchJob{BatchJob: j})
	}
	if b.Topics == "" {
		return checkedBatchJobs(jobs, base)
	}
	root := batchPath(base, b.Topics)
	archive := batchPath(base, b.Archive)
	if filepath.Clean(root) == filepath.Clean(archive) {
		return nil, fmt.Errorf("topics and archive must be different directories")
	}
	entries, err := batchDirectory(root, config.MaxBatchJobs-len(jobs))
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		path := filepath.Join(root, entry.Name())
		if !eligibleBatchTopic(entry, path, archive) {
			continue
		}
		j := plannedBatchJob{BatchJob: config.BatchJob{Name: entry.Name(), Merge: true}}
		var problem error
		j.Sources, problem = topicSources(path)
		if problem != nil {
			j.Problem = problem.Error()
		}
		jobs = append(jobs, j)
	}
	return checkedBatchJobs(jobs, base)
}

func topicSources(dir string) ([]string, error) {
	entries, err := batchDirectory(dir, config.MaxBatchSources)
	if err != nil {
		return nil, err
	}
	var sources []string
	for _, e := range entries {
		if e.Type().IsRegular() && !strings.HasPrefix(e.Name(), ".") && !strings.HasPrefix(e.Name(), "_") {
			sources = append(sources, filepath.Join(dir, e.Name()))
		}
	}
	if len(sources) < 2 {
		return nil, fmt.Errorf("topic needs at least two regular source files")
	}
	return sources, nil
}

// The exclusive marker coordinates batch processes even in an empty day
// folder that already exists. All other contents make a day occupied.
func reserveBatchDay(root string, start time.Time, limit int) (time.Time, string, error) {
	if err := os.MkdirAll(root, 0755); err != nil {
		return time.Time{}, "", err
	}
	for i := 0; i < limit; i++ {
		date := start.AddDate(0, 0, i)
		dir := filepath.Join(root, date.Format("2006-01-02"))
		if err := batchMakeDir(dir, 0755); err != nil && !os.IsExist(err) {
			return time.Time{}, "", err
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			return time.Time{}, "", err
		}
		if len(entries) != 0 {
			continue
		}
		lock := filepath.Join(dir, ".draft-batch.lock")
		f, err := batchClaimDay(lock)
		if os.IsExist(err) {
			continue
		}
		if err != nil {
			return time.Time{}, "", err
		}
		_ = f.Close()
		return date, lock, nil
	}
	return time.Time{}, "", fmt.Errorf("no empty publishing day within %d days", limit)
}

func eligibleBatchTopic(entry os.DirEntry, path, archive string) bool {
	return entry.IsDir() && path != archive && !strings.HasPrefix(entry.Name(), "_") && !strings.HasPrefix(entry.Name(), ".")
}

// ReadDir's count bounds directory allocation before sorting or planning.
func batchDirectory(path string, limit int) ([]os.DirEntry, error) {
	if limit < 0 {
		return nil, fmt.Errorf("batch entry budget exhausted")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	entries, err := f.ReadDir(limit + 1)
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, err
	}
	if len(entries) > limit {
		return nil, fmt.Errorf("batch directory %s exceeds %d entries", path, limit)
	}
	sort.Slice(entries, func(i, j int) bool { return batchEntryLess(entries[i], entries[j]) })
	return entries, nil
}

// The sort contract is strict even when the comparator sees the same entry.
func batchEntryLess(a, b os.DirEntry) bool { return a.Name() < b.Name() }

func checkedBatchJobs(jobs []plannedBatchJob, base string) ([]plannedBatchJob, error) {
	seen := map[string]string{}
	for _, job := range jobs {
		if job.Problem != "" {
			continue
		}
		if len(job.Sources) == 0 || len(job.Sources) > config.MaxBatchSources {
			return nil, fmt.Errorf("job %s requires 1 to %d sources", job.Name, config.MaxBatchSources)
		}
		for _, source := range job.Sources {
			path := batchInputPath(base, source)
			if owner, exists := seen[path]; exists {
				return nil, fmt.Errorf("jobs %s and %s share source %s; archive each input only once", owner, job.Name, source)
			}
			seen[path] = job.Name
		}
	}
	return jobs, nil
}

func batchInputPath(base, source string) string {
	if _, remote := fetch.Parse(source); remote {
		return source
	}
	return filepath.Clean(batchPath(base, source))
}
