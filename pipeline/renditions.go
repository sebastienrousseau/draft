// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"time"

	"github.com/sebastienrousseau/draft/internal/atomicfile"
	"github.com/sebastienrousseau/draft/internal/render"
	"github.com/sebastienrousseau/draft/provenance"
)

// writeRenditions writes the job's formats beside the final Markdown, from
// saved, the body the attribution was computed over, and returns what the
// manifest records of each. original is the address of what it was made from. A format that cannot hold the article is
// reported and left out: the Markdown is the article, and losing it to a
// rendition would be the wrong way round.
func (r *Runner) writeRenditions(outputDir, stem, saved, original string, att provenance.Attribution, now time.Time) []provenance.Rendition {
	var out []provenance.Rendition
	meta := render.MetaOf(r.cfg, original, saved, r.writerName(), r.writerModel(), now, now)
	for _, f := range r.formats {
		name := stem + "-final." + string(f)
		path := filepath.Join(outputDir, "final", name)
		data, err := render.Render(f, saved, att, meta)
		if err == nil {
			err = atomicfile.Write(path, data, 0o644)
		}
		if err != nil {
			r.warn("could not write the " + string(f) + ": " + err.Error())
			continue
		}
		sum := sha256.Sum256(data)
		out = append(out, provenance.Rendition{Format: string(f), Path: name, SHA256: hex.EncodeToString(sum[:])})
		r.log("saved " + string(f) + ": " + shortPath(r.cfg, path))
	}
	return out
}
