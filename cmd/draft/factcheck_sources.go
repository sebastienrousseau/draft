// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/internal/atomicfile"
	"github.com/sebastienrousseau/draft/pipeline"
	"github.com/sebastienrousseau/draft/provenance"
)

var writePinnedCorrectionSource = atomicfile.Write

func (s *correctionSet) pinSources(work string) (pipeline.Job, []provenance.Source, error) {
	var job pipeline.Job
	var sources []provenance.Source
	if len(s.grounding.Sources) == 0 || len(s.grounding.Sources) > config.MaxBatchSources {
		return job, nil, fmt.Errorf("fact-check needs 1 to %d archived sources", config.MaxBatchSources)
	}
	remaining := correctionSnapshotLimit
	for i, ref := range s.grounding.Sources {
		original := sourceOnDisk(s.manifestPath, ref.Path)
		contents, err := batchSource(original, remaining)
		if err != nil {
			return job, nil, err
		}
		if correctionHash(contents) != ref.SHA256 {
			return job, nil, fmt.Errorf("archived source changed: %s", original)
		}
		remaining -= int64(len(contents))
		dir := filepath.Join(work, fmt.Sprintf("%03d", i))
		if err := os.Mkdir(dir, 0700); err != nil {
			return job, nil, err
		}
		// Preserve each basename: structured-value IDs include source labels.
		pinned := filepath.Join(dir, filepath.Base(original))
		if err := writePinnedCorrectionSource(pinned, contents, 0600); err != nil {
			return job, nil, err
		}
		job.Sources = append(job.Sources, pinned)
		rel, err := filepath.Rel(filepath.Dir(s.manifestPath), pinned)
		if err != nil {
			return job, nil, err
		}
		ref.Path = filepath.ToSlash(rel)
		sources = append(sources, ref)
	}
	return job, sources, nil
}

func (s *correctionSet) unchangedSources() error {
	remaining := correctionSnapshotLimit
	for _, ref := range s.grounding.Sources {
		path := sourceOnDisk(s.manifestPath, ref.Path)
		contents, err := batchSource(path, remaining)
		if err != nil {
			return err
		}
		remaining -= int64(len(contents))
		if correctionHash(contents) != ref.SHA256 {
			return fmt.Errorf("archived source changed during fact-check; preserved %s", path)
		}
	}
	return nil
}
