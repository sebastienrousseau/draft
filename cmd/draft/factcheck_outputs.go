// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/factcheck"
	"github.com/sebastienrousseau/draft/frontmatter"
	"github.com/sebastienrousseau/draft/internal/render"
	"github.com/sebastienrousseau/draft/pipeline"
	"github.com/sebastienrousseau/draft/prompt"
	"github.com/sebastienrousseau/draft/provenance"
)

type correctionLog struct {
	Schema           int                 `json:"schema"`
	When             string              `json:"when"`
	BeforeBody       string              `json:"before_body"`
	BeforeSHA256     string              `json:"before_sha256"`
	AfterSHA256      string              `json:"after_sha256"`
	Engine           string              `json:"engine"`
	Model            string              `json:"model"`
	Changes          []factcheck.Change  `json:"changes"`
	PreviousManifest json.RawMessage     `json:"previous_manifest"`
	Sources          []provenance.Source `json:"sources"`
}

var renderCorrectionLedger = claims.RenderLedgerJSON
var correctionTime = time.Now

func (s *correctionSet) publish(ctx context.Context, cfg config.Config, work string, proposal pipeline.FactcheckResult, sources []provenance.Source) (correctionOutcome, error) {
	files, logPath, err := s.correctedFiles(work, cfg, proposal, sources)
	if err != nil {
		return correctionOutcome{}, err
	}
	if err := s.signCorrection(ctx, cfg, work, files); err != nil {
		return correctionOutcome{}, err
	}
	if err := ctx.Err(); err != nil {
		return correctionOutcome{}, err
	}
	if err := s.validateCorrectedFiles(files); err != nil {
		return correctionOutcome{}, err
	}
	for path := range files {
		if _, captured := s.before[path]; !captured {
			// New log and ledger names derive from the private run token. Any
			// unexpected existing file makes the publication guard refuse it.
			s.before[path] = correctionFile{}
		}
	}
	if err := publishCorrectionSet(files, s.before, filepath.Dir(s.manifestPath)); err != nil {
		return correctionOutcome{}, err
	}
	return correctionOutcome{Article: s.finalPath, Log: logPath, Changes: len(proposal.Changes)}, nil
}

func (s *correctionSet) correctedFiles(work string, cfg config.Config, p pipeline.FactcheckResult, sources []provenance.Source) (map[string][]byte, string, error) {
	if p.Body != strings.TrimSpace(p.Body)+"\n" {
		return nil, "", fmt.Errorf("correction must retain canonical article whitespace")
	}
	token := strings.TrimPrefix(filepath.Base(work), ".draft-factcheck-")
	base := s.stem + "-factcheck-" + token
	logPath := filepath.Join(filepath.Dir(s.manifestPath), base+".json")
	ledgerName := base + "-ledger.json"
	ledger, err := renderCorrectionLedger(claims.Ledger{Claims: p.Records})
	if err != nil {
		return nil, "", err
	}
	log, _ := json.MarshalIndent(correctionLog{Schema: 1, When: correctionTime().UTC().Format(time.RFC3339Nano), BeforeBody: s.body,
		BeforeSHA256: correctionHash([]byte(s.body)), AfterSHA256: correctionHash([]byte(p.Body)), Engine: p.Engine, Model: p.Model,
		Changes: p.Changes, PreviousManifest: s.manifest, Sources: sources}, "", "  ")
	if len(log) > 1<<20 {
		return nil, "", fmt.Errorf("correction log exceeds one MiB")
	}
	att := provenance.Attribute(p.Body, p.Records)
	provenance.AcceptDerivations(&att, p.Derivations)
	attribution, _ := json.MarshalIndent(att, "", "  ")
	files := map[string][]byte{s.bodyPath: []byte(p.Body), s.finalPath: []byte(frontmatter.Combine(s.frontmatter, p.Body) + "\n"),
		s.yamlPath: []byte(strings.TrimSpace(s.frontmatter) + "\n"), logPath: log,
		filepath.Join(filepath.Dir(s.manifestPath), ledgerName):                ledger,
		strings.TrimSuffix(s.manifestPath, "-c2pa.json") + "-attribution.json": attribution}
	manifest := provenance.NewManifest(provenance.ManifestInput{Body: p.Body, Title: frontmatter.ExtractMetadata(p.Body).Title, Version: cfg.Version,
		Engine: p.Engine, Model: p.Model, Reader: p.Reader, ReaderModel: p.ReaderModel, PromptVersion: prompt.ClaimVersion(),
		Ledger: ledgerName, LedgerSHA256: correctionHash(ledger), Sources: sources, Attribution: &att, Derivations: p.Derivations,
		References: s.grounding.References, Offline: cfg.Offline, CorrectionLog: &provenance.Source{Path: filepath.Base(logPath), SHA256: correctionHash(log)},
		LimitationsGiven: p.LimitationsGiven, LimitationsCarried: p.LimitationsCarried})
	now := correctionTime()
	meta := render.MetaOf(cfg, provenance.Original(sources), p.Body, p.Engine, p.Model, createdAt(s.manifest, now), now)
	if err := s.correctedRenditions(files, &manifest, p.Body, att, meta); err != nil {
		return nil, "", err
	}
	files[s.manifestPath], _ = json.MarshalIndent(manifest, "", "  ")
	return files, logPath, nil
}

func (s *correctionSet) validateCorrectedFiles(files map[string][]byte) error {
	manifest := files[s.manifestPath]
	g, _, err := provenance.ParseManifest(manifest)
	if err != nil {
		return err
	}
	resolve, refused := sourceResolver(s.manifestPath)
	overlay := func(name string) (string, bool) {
		if contents, staged := files[sourceOnDisk(s.manifestPath, name)]; staged {
			return correctionHash(contents), true
		}
		return resolve(name)
	}
	ledger := files[filepath.Join(filepath.Dir(s.manifestPath), g.Ledger)]
	report := provenance.CheckArticle(string(files[s.bodyPath]), manifest, ledger, overlay)
	if err := refused(); err != nil {
		return err
	}
	if !report.OK() {
		return fmt.Errorf("staged correction failed verification: %v", report.Problems)
	}
	for _, source := range report.Sources {
		if !source.Found || !source.Matches {
			return fmt.Errorf("staged correction lost its pinned source: %s", source.Path)
		}
	}
	return nil
}

// createdAt is when the article of manifest was written, or now when it does
// not say.
func createdAt(manifest []byte, now time.Time) time.Time {
	var m struct {
		Assertions []struct {
			Label string `json:"label"`
			Data  struct {
				Actions []struct {
					When time.Time `json:"when"`
				} `json:"actions"`
			} `json:"data"`
		} `json:"assertions"`
	}
	_ = json.Unmarshal(manifest, &m) // it was parsed when the set was loaded
	for _, a := range m.Assertions {
		if a.Label == "c2pa.actions" && len(a.Data.Actions) > 0 {
			return a.Data.Actions[0].When
		}
	}
	return now
}

func (s *correctionSet) correctedRenditions(files map[string][]byte, manifest *provenance.Manifest, body string, att provenance.Attribution, meta render.Meta) error {
	var renditions []provenance.Rendition
	for _, f := range s.formats {
		data, err := render.Render(f, body, att, meta)
		if err != nil {
			return err
		}
		name := s.stem + "-final." + string(f)
		files[filepath.Join(s.root, "final", name)] = data
		renditions = append(renditions, provenance.Rendition{Format: string(f), Path: name, SHA256: correctionHash(data)})
	}
	for i := range manifest.Assertions {
		if g, ok := manifest.Assertions[i].Data.(provenance.Grounding); ok {
			g.Renditions = renditions
			manifest.Assertions[i].Data = g
		}
	}
	return nil
}
