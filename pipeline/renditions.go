// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"strings"
	"time"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/internal/atomicfile"
	"github.com/sebastienrousseau/draft/internal/render"
	"github.com/sebastienrousseau/draft/provenance"
	"github.com/sebastienrousseau/draft/refs"
	"github.com/sebastienrousseau/draft/render/latex"
)

// parseJobFormats splits job.Formats into internal render formats and whether
// LaTeX output was requested, validating venue when set or used.
func parseJobFormats(raw []string, venue string) ([]render.Format, bool, error) {
	var rest []string
	var latexOut bool
	for _, entry := range raw {
		for _, part := range strings.Split(entry, ",") {
			name := strings.TrimSpace(part)
			switch name {
			case "":
			case "latex", "tex":
				latexOut = true
			default:
				rest = append(rest, name)
			}
		}
	}
	formats, err := render.ParseFormats(strings.Join(rest, ","))
	if err != nil {
		return nil, false, err
	}
	if latexOut || venue != "" {
		if _, err := latex.VenueByName(venue); err != nil {
			return nil, false, err
		}
	}
	return formats, latexOut, nil
}

// writeRenditions writes the job's formats beside the final Markdown, from
// saved, the body the attribution was computed over, and returns what the
// manifest records of each. original is the address of what it was made from. A format that cannot hold the article is
// reported and left out: the Markdown is the article, and losing it to a
// rendition would be the wrong way round.
func (r *Runner) writeRenditions(outputDir, stem, saved, original string, att provenance.Attribution, records []claims.Record, cited []*citedRef, now time.Time) []provenance.Rendition {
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
	if r.latexOut {
		if rd, ok := r.writeLatexRendition(outputDir, stem, saved, att, records, cited); ok {
			out = append(out, rd)
		}
	}
	return out
}

func (r *Runner) writeLatexRendition(outputDir, stem, saved string, att provenance.Attribution, records []claims.Record, cited []*citedRef) (provenance.Rendition, bool) {
	quotes := make([]string, 0, len(records))
	for _, rec := range records {
		quotes = append(quotes, rec.SourceQuote)
	}
	refList := make([]refs.Reference, 0, len(cited))
	for _, cr := range cited {
		refList = append(refList, cr.ref)
	}
	data, err := latex.Render(saved, att, latex.Options{
		Venue:          r.latexVenue,
		Author:         r.cfg.Site.Name,
		Anonymous:      r.latexAnon,
		VerifiedQuotes: quotes,
		References:     refList,
		Bibliography:   stem + "-references",
	})
	name := stem + "-final.tex"
	path := filepath.Join(outputDir, "final", name)
	if err == nil {
		err = atomicfile.Write(path, data, 0o644)
	}
	if err != nil {
		r.warn("could not write the tex: " + err.Error())
		return provenance.Rendition{}, false
	}
	if len(refList) > 0 {
		bibPath := filepath.Join(outputDir, "final", stem+"-references.bib")
		if err := atomicfile.Write(bibPath, []byte(latex.WriteBibTeX(refList)), 0o644); err != nil {
			r.warn("could not write the references: " + err.Error())
		}
	}
	venue, _ := latex.VenueByName(r.latexVenue) // Render has refused an unknown one
	if note := venue.StyleNote(); note != "" {
		r.warn(note)
	}
	sum := sha256.Sum256(data)
	r.log("saved tex: " + shortPath(r.cfg, path))
	return provenance.Rendition{Format: "tex", Path: name, SHA256: hex.EncodeToString(sum[:])}, true
}
