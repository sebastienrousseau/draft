// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/frontmatter"
	"github.com/sebastienrousseau/draft/internal/atomicfile"
	"github.com/sebastienrousseau/draft/prompt"
	"github.com/sebastienrousseau/draft/provenance"
	"github.com/sebastienrousseau/draft/validate"
)

// writerModel is the model the writing backend used, for the run manifest.
func (r *Runner) writerModel() string {
	if r.wroteWith != nil {
		return engine.ModelFor(r.cfg, r.wroteWith, engine.KindWrite)
	}
	return engine.ModelFor(r.cfg, r.chainFor(engine.KindWrite).active(), engine.KindWrite)
}

// writerName is the engine that produced the article, which is the one worth
// reporting when extraction and writing may be different backends.
func (r *Runner) writerName() string {
	if r.wroteWith != nil {
		return r.wroteWith.Name()
	}
	if e := r.chainFor(engine.KindWrite).active(); e != nil {
		return e.Name()
	}
	return r.engineName
}

// needsReview reports an article a local model wrote. The figures and quotes
// in it are checked, but in three rounds of four papers on 2026-12-25 every
// article qwen3.5:4b wrote said something false that no check caught (D20).
func (r *Runner) needsReview() bool { return localEngine(r.writerName()) }

// reviewStatus is what the frontmatter says of the article's review.
func (r *Runner) reviewStatus() string {
	if r.needsReview() {
		return frontmatter.NeedsReview
	}
	return ""
}

// save writes the article as a day-folder set — source/<stem>-body.md,
// yaml/<stem>-frontmatter.yaml and final/<stem>-final.md under outputDir —
// and returns the final document's path.
func (r *Runner) save(ctx context.Context, outputDir, markdown string, records []claims.Record) (string, int, error) {
	_, body := frontmatter.Split(markdown)
	// The frontmatter and word count read the article as prose; the saved
	// body carries its citations, numbered, and the list they point at.
	prose := stripCitations(strings.TrimSpace(body))
	r.checkSupport(ctx, body)
	body, cited := r.renderCitations(strings.TrimSpace(body))

	title := extractTitle(prose)
	now := time.Now()
	publication := r.articleDate()
	dateStr := publication.Format("2006-01-02")

	set, err := claimSet(outputDir, dateStr+"-"+slugify(title))
	if err != nil {
		return "", 0, err
	}
	site := r.cfg.Site
	fmYAML := frontmatter.GenerateWithOptions(prose, frontmatter.Options{
		Date:    publication,
		Slug:    strings.TrimPrefix(set.stem, dateStr+"-"),
		Site:    &site,
		Engine:  r.writerName(),
		Model:   r.writerModel(),
		Version: r.cfg.Version,
		Review:  r.reviewStatus(),
		Profile: r.cfg.FrontmatterProfile,
	})
	// The last gate before disk, and the only one that sees the frontmatter.
	// It is generated from the body and the site configuration, and a theme
	// renders its values unescaped, so it is checked as part of the page.
	if unsafe := validate.UnsafeMarkup(frontmatter.Combine(fmYAML, body)); len(unsafe) > 0 {
		_ = os.Remove(set.body)
		return "", 0, fmt.Errorf("refusing to save: the article or its frontmatter contains unsafe markup: %s", strings.Join(unsafe, ", "))
	}
	if err := set.write(body, fmYAML); err != nil {
		return "", 0, err
	}
	r.stem = set.stem

	r.log("saved body: " + shortPath(r.cfg, set.body))
	r.log("saved frontmatter: " + shortPath(r.cfg, set.frontmatter))
	r.saveProvenance(outputDir, set.stem, title, body+"\n", records, now, cited)
	r.signManifest(ctx, outputDir, set.stem, set.body)
	if r.writerName() == config.EngineRules {
		r.warn("needs review: this is the source's own abstract, quoted whole, and draft cannot tell whether the paper bears it out; read it beside the source, then record it with --attest")
	} else if r.needsReview() {
		r.warn("needs review: a model on this machine wrote this article, and draft cannot tell which of its statements are false; read each against the source, then record it with --attest")
	}

	return set.final, validate.WordCount(prose), nil
}

// outputSet is the three files of one saved draft, which share a stem.
type outputSet struct {
	stem, body, frontmatter, final string
}

// writeSet is a variable so a test can fail the publishing renames partway,
// which no real filesystem does on demand.
var writeSet = atomicfile.WriteSet

// claimSet picks a stem free in all three folders and claims it.
//
// The trio is uniquified as a set: a leftover in any one folder bumps all
// three names together, so the files can never desync. The claim is an empty
// body file created with O_EXCL rather than a bare existence check, so two
// runs racing on the same title cannot both take the stem between the check
// and the write. The loop is bounded: an unbounded search would spin forever
// against an undeletable path.
func claimSet(outputDir, base string) (outputSet, error) {
	srcDir := filepath.Join(outputDir, "source")
	yamlDir := filepath.Join(outputDir, "yaml")
	finalDir := filepath.Join(outputDir, "final")
	for _, d := range []string{srcDir, yamlDir, finalDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return outputSet{}, err
		}
	}
	for i := 1; i <= maxStemAttempts; i++ {
		stem := base
		if i > 1 {
			stem = fmt.Sprintf("%s-%d", base, i)
		}
		set := outputSet{
			stem:        stem,
			body:        filepath.Join(srcDir, stem+"-body.md"),
			frontmatter: filepath.Join(yamlDir, stem+"-frontmatter.yaml"),
			final:       filepath.Join(finalDir, stem+"-final.md"),
		}
		if fileExists(set.frontmatter) || fileExists(set.final) {
			continue
		}
		f, err := os.OpenFile(set.body, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if errors.Is(err, os.ErrExist) {
			continue
		}
		if err != nil {
			return outputSet{}, err
		}
		return set, f.Close()
	}
	return outputSet{}, fmt.Errorf("could not find a free filename for %q after %d attempts", base, maxStemAttempts)
}

// write publishes the set, or on failure removes all of it, claim included.
//
// Every file is staged and flushed before any is renamed into place, so most
// failures leave nothing to undo. A failure between renames would leave a
// partial set, so the whole set is removed: none of its names can belong to
// anyone else, since a run takes a stem only by claiming its body first.
func (s outputSet) write(body, fmYAML string) error {
	err := writeSet(map[string][]byte{
		s.body:        []byte(body + "\n"),
		s.frontmatter: []byte(fmYAML + "\n"),
		s.final:       []byte(frontmatter.Combine(fmYAML, body) + "\n"),
	}, 0o644)
	if err != nil {
		for _, path := range []string{s.body, s.frontmatter, s.final} {
			_ = os.Remove(path)
		}
	}
	return err
}

// saveProvenance writes the attribution and the C2PA manifest definition for
// a saved body. Neither can fail the job: the article is already on disk and
// grounded, and a missing provenance file is a warning the reader can see,
// not a reason to throw the article away.
func (r *Runner) saveProvenance(outputDir, stem, title, saved string, records []claims.Record, now time.Time, cited []*citedRef) {
	dir := filepath.Join(outputDir, "provenance")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		r.warn("could not create the provenance directory: " + err.Error())
		return
	}
	att := attribute(saved, records, cited)
	acceptDerived(&att, r.derived)
	reader, readerModel := r.readerUsed()
	sources := make([]provenance.Source, 0, len(r.sourceDigests))
	for _, s := range r.sourceDigests {
		at := s.URL
		if at == "" {
			at = r.sources[filepath.Base(s.Path)].link()
		}
		sources = append(sources, provenance.Source{Path: manifestSourcePath(absOr(dir), absOr(s.Path)), SHA256: s.SHA256, URL: at})
	}
	limGiven, limCarried := validate.LimitationCounts(saved, writerLedger(records))
	man := provenance.NewManifest(provenance.ManifestInput{
		Title: title, Body: saved, Version: r.cfg.Version,
		Engine: r.writerName(), Model: r.writerModel(), ExtractedBy: extractedBy(records), NoModel: r.noModel(records) && readerModel == "", Reader: reader, ReaderModel: readerModel,
		PromptVersion: prompt.ClaimVersion(), LedgerSHA256: r.ledgerDigest, Ledger: baseOrEmpty(r.ledgerPath),
		Sources: sources, When: now, Attribution: &att,
		LimitationsGiven: limGiven, LimitationsCarried: limCarried,
		References: manifestReferences(cited), Derivations: r.derived,
		Renditions: r.writeRenditions(outputDir, stem, saved, provenance.Original(sources), att, records, cited, now),
		Offline:    r.cfg.Offline,
		Refinement: r.refineRounds,
	})
	write := func(name string, v any) string {
		path := filepath.Join(dir, stem+name)
		b, err := json.MarshalIndent(v, "", "  ")
		if err == nil {
			err = atomicfile.Write(path, append(b, '\n'), 0o644)
		}
		if err != nil {
			r.warn(fmt.Sprintf("could not save %s: %v", filepath.Base(path), err))
			return ""
		}
		return path
	}
	r.attributionPath = write("-attribution.json", att)
	r.manifestPath = write("-c2pa.json", man)
	r.sentences, r.attributed = len(att.Sentences), att.Attributed
	if r.attributionPath != "" {
		r.log(fmt.Sprintf("saved attribution: %s (%d of %d sentences rest on a claim; %d rest on none, so read those against the source)", shortPath(r.cfg, r.attributionPath), att.Attributed, len(att.Sentences), att.Unattributed))
	}
	r.listUnsupported(att)
	if r.manifestPath != "" {
		r.log("saved manifest: " + shortPath(r.cfg, r.manifestPath))
	}
}

// noModel reports a digest whose sentences draft's rules chose, each one:
// claims pooled from an earlier run may be a model's.
func (r *Runner) noModel(records []claims.Record) bool {
	return r.writerName() == config.EngineRules && !slices.ContainsFunc(extractedBy(records), func(by string) bool {
		return !strings.HasPrefix(by, config.EngineRules+"/")
	})
}

// extractedBy is each engine and model that found one of records, in order.
func extractedBy(records []claims.Record) []string {
	var out []string
	for _, rec := range records {
		if rec.Origin != "" && !slices.Contains(out, rec.Origin) {
			out = append(out, rec.Origin)
		}
	}
	slices.Sort(out)
	return out
}

// minStatedWords is the fewest words that can state something.
const minStatedWords = 3

// listUnsupported names the sentences that rest on no claim. Most are framing,
// but a false statement without a figure looks the same and no check catches
// it, so the reader is shown what to read against the source. A scrap of a
// word or two states nothing: the file name of the reference list, or the
// "C.F." that initials leave of a sentence.
func (r *Runner) listUnsupported(att provenance.Attribution) {
	for _, s := range att.Sentences {
		if len(s.Claims) == 0 && len(strings.Fields(s.Text)) >= minStatedWords {
			r.emit(UnsupportedEvent(s.Text))
		}
	}
}

// saveFailure preserves the raw output and, if it still looks like an article,
// a needs-review copy, then returns an error describing where they went.
// It reports only the files it actually managed to write: telling the user
// where to find a rescued draft that was never saved sends them looking for a
// path that does not exist.
func (r *Runner) saveFailure(outputDir, markdown string, verr error) error {
	var note strings.Builder
	// Both files are scratch, holding text drawn from the user's documents,
	// so they are private; see createPrivate for why the names are not fixed.
	rawPath, err := createPrivate(filepath.Join(outputDir, time.Now().Format("2006-01-02")+"-failed-output.txt"), []byte(markdown+"\n"))
	if err != nil {
		note.WriteString("\nRaw output could not be saved: " + err.Error())
	} else {
		note.WriteString("\nRaw output saved: " + rawPath)
	}
	if validate.LooksLikeArticle(markdown) {
		note.WriteString(saveNeedsReview(outputDir, markdown))
	}
	return fmt.Errorf("%w%s", verr, note.String())
}

// manifestSourcePath is how a source is named in the manifest: relative to
// the manifest's folder, slash-separated. The manifest is signed and meant
// to travel, and an absolute path put the user's home directory, and so
// usually their account name, into it; --verify resolves the relative form
// from the manifest while the set and its sources keep their places. Where
// there is no relative path, as between Windows volumes, the base name still
// identifies the source without saying where it lived.
func manifestSourcePath(manifestDir, src string) string {
	rel, err := filepath.Rel(manifestDir, src)
	if err != nil {
		return filepath.Base(src)
	}
	return filepath.ToSlash(rel)
}

// absOr is p made absolute, or p itself when the working directory is gone.
func absOr(p string) string {
	if abs, err := filepath.Abs(p); err == nil {
		return abs
	}
	return p
}

// saveNeedsReview writes the rescued draft as Markdown and says what became
// of it. A draft with unsafe markup is not written: it would sit beside the
// drafts as renderable as they are, and the raw output already keeps it as
// plain text for whoever needs to see what the model produced.
func saveNeedsReview(outputDir, markdown string) string {
	if unsafe := validate.UnsafeMarkup(markdown); len(unsafe) > 0 {
		return "\nNeeds-review Markdown not saved: it contains unsafe markup (" + strings.Join(unsafe, ", ") + ")"
	}
	reviewPath, err := createPrivate(filepath.Join(outputDir, time.Now().Format("2006-01-02")+"-"+slugify(extractTitle(markdown))+"-needs-review.md"), []byte(markdown+"\n"))
	if err != nil {
		return "\nNeeds-review Markdown could not be saved: " + err.Error()
	}
	return "\nNeeds-review Markdown saved: " + reviewPath
}

func (r *Runner) datedDir() string {
	return filepath.Join(r.cfg.DraftsDir, r.articleDate().Format("2006-01-02"))
}

// baseOrEmpty is path's file name, or "" for no path.
func baseOrEmpty(path string) string {
	if path == "" {
		return ""
	}
	return filepath.Base(path)
}

// articleDate separates publishing identity from when generation happened.
func (r *Runner) articleDate() time.Time {
	if !r.publishDate.IsZero() {
		return r.publishDate
	}
	if !r.started.IsZero() {
		return r.started
	}
	return time.Now()
}
