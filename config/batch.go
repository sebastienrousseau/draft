// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package config

import (
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
)

// Batch is an explicitly requested flat manifest, separate from discovered
// configuration: a malformed batch must never silently drop a job.
type Batch struct {
	Skeleton, Archive, Out, Topics string
	Jobs                           []BatchJob
}

// BatchJob groups the sources that produce one article. Multiple sources
// require Merge; Name is the numeric manifest identifier or a topic name.
type BatchJob struct {
	Name    string   `json:"name"`
	Sources []string `json:"sources"`
	Merge   bool     `json:"merge"`
}

const maxBatchBytes = 1 << 20

// MaxBatchJobs bounds manifest identifiers and the total planning budget.
const MaxBatchJobs = 1000

// MaxBatchSources bounds one job before fetching, snapshotting or generation.
const MaxBatchSources = 256

// ParseBatch reads at most one MiB and 1,000 numbered jobs. It accepts flat
// key=value settings and comments, rejecting unknown, duplicate or ambiguous
// settings before a caller can fetch sources, draft or archive anything.
func ParseBatch(input io.Reader) (Batch, error) {
	data, err := io.ReadAll(io.LimitReader(input, maxBatchBytes+1))
	if err != nil {
		return Batch{}, err
	}
	if len(data) > maxBatchBytes {
		return Batch{}, fmt.Errorf("batch manifest exceeds one MiB")
	}
	values, err := batchValues(string(data))
	if err != nil {
		return Batch{}, err
	}
	b := Batch{Skeleton: values["skeleton"], Archive: values["archive"], Out: values["out"], Topics: values["topics"]}
	if b.Archive == "" {
		return Batch{}, fmt.Errorf("batch requires an explicit archive directory")
	}
	if schedule := values["schedule"]; schedule != "" && schedule != "one-per-day" {
		return Batch{}, fmt.Errorf("batch schedule must be one-per-day")
	}
	b.Jobs, err = batchJobs(values)
	if err != nil {
		return Batch{}, err
	}
	if len(b.Jobs) == 0 && b.Topics == "" {
		return Batch{}, fmt.Errorf("batch contains no jobs or topics")
	}
	return b, nil
}

func batchValues(text string) (map[string]string, error) {
	values := map[string]string{}
	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			return nil, fmt.Errorf("batch line %d: expected key = value", i+1)
		}
		key = strings.ToLower(strings.TrimSpace(key))
		if _, exists := values[key]; exists {
			return nil, fmt.Errorf("batch line %d: duplicate %s", i+1, key)
		}
		value, err := batchValue(strings.TrimSpace(value))
		if err != nil {
			return nil, fmt.Errorf("batch line %d: %w", i+1, err)
		}
		values[key] = value
	}
	return values, nil
}

func batchValue(value string) (string, error) {
	if value == "" || strings.HasPrefix(value, "#") || strings.HasPrefix(value, ";") {
		return "", fmt.Errorf("empty batch value")
	}
	if value[0] == '"' || value[0] == '\'' {
		var err error
		value, err = batchQuotedValue(value)
		if err != nil {
			return "", err
		}
	} else {
		for _, marker := range []string{" #", " ;", "\t#", "\t;"} {
			value, _, _ = strings.Cut(value, marker)
		}
	}
	value = strings.TrimSpace(value)
	if value == "" {
		return "", fmt.Errorf("empty batch value")
	}
	return value, nil
}

func batchJobs(values map[string]string) ([]BatchJob, error) {
	jobs := map[int]*BatchJob{}
	for key, value := range values {
		switch key {
		case "skeleton", "archive", "out", "topics", "schedule":
			continue
		}
		id, field, err := batchJobKey(key)
		if err != nil {
			return nil, err
		}
		if jobs[id] == nil {
			jobs[id] = &BatchJob{Name: strconv.Itoa(id)}
		}
		if err := setBatchJob(jobs[id], field, value); err != nil {
			return nil, err
		}
	}
	return orderedBatchJobs(jobs)
}

func orderedBatchJobs(jobs map[int]*BatchJob) ([]BatchJob, error) {
	ids := make([]int, 0, len(jobs))
	for id := range jobs {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	result := make([]BatchJob, 0, len(ids))
	for _, id := range ids {
		j := *jobs[id]
		if len(j.Sources) == 0 || (len(j.Sources) > 1 && !j.Merge) {
			return nil, fmt.Errorf("job %s: sources required; multiple sources require merge=true", j.Name)
		}
		result = append(result, j)
	}
	return result, nil
}

func batchJobKey(key string) (int, string, error) {
	parts := strings.Split(key, ".")
	if len(parts) != 3 || parts[0] != "job" {
		return 0, "", fmt.Errorf("unknown batch setting %s", key)
	}
	id, err := strconv.Atoi(parts[1])
	if err != nil || id < 1 || id > MaxBatchJobs || strconv.Itoa(id) != parts[1] {
		return 0, "", fmt.Errorf("job identifier must be between 1 and %d: %s", MaxBatchJobs, key)
	}
	return id, parts[2], nil
}

func setBatchJob(job *BatchJob, field, value string) error {
	switch field {
	case "source", "sources":
		if job.Sources != nil {
			return fmt.Errorf("job %s: source and sources are mutually exclusive", job.Name)
		}
		sources, err := batchSourceValues(field, value)
		if err != nil {
			return fmt.Errorf("job %s: %w", job.Name, err)
		}
		job.Sources = sources
	case "merge":
		if value != "true" && value != "false" {
			return fmt.Errorf("job %s: merge must be true or false", job.Name)
		}
		job.Merge = value == "true"
	default:
		return fmt.Errorf("job %s: unknown setting %s", job.Name, field)
	}
	return nil
}

func batchQuotedValue(value string) (string, error) {
	end := strings.IndexByte(value[1:], value[0]) + 1
	if end == 0 {
		return "", fmt.Errorf("unclosed batch quote")
	}
	tail := strings.TrimSpace(value[end+1:])
	if tail != "" && !strings.HasPrefix(tail, "#") && !strings.HasPrefix(tail, ";") {
		return "", fmt.Errorf("unexpected text after batch quote")
	}
	return unquoteValue(value), nil
}

func batchSourceValues(field, value string) ([]string, error) {
	sources := []string{value}
	if field == "sources" {
		if strings.Count(value, ",") >= MaxBatchSources {
			return nil, fmt.Errorf("exceeds %d sources", MaxBatchSources)
		}
		sources = strings.Split(value, ",")
	}
	for i, source := range sources {
		source = strings.TrimSpace(source)
		if source == "" {
			return nil, fmt.Errorf("empty source")
		}
		sources[i] = source
	}
	return sources, nil
}
