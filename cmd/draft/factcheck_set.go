// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/sebastienrousseau/draft/frontmatter"
	"github.com/sebastienrousseau/draft/internal/render"
	"github.com/sebastienrousseau/draft/provenance"
)

type correctionSet struct {
	bodyPath, finalPath, yamlPath, manifestPath, root, stem string
	body, frontmatter                                       string
	manifest                                                []byte
	grounding                                               provenance.Grounding
	before                                                  map[string]correctionFile
	formats                                                 []render.Format
	signed                                                  bool
}

func correctionHash(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func loadCorrectionSet(path string) (*correctionSet, error) {
	bodyPath, manifestPath, err := locateSet(path)
	if err != nil {
		return nil, err
	}
	manifest, err := batchSource(manifestPath, 1<<20)
	if err != nil {
		return nil, err
	}
	g, _, err := provenance.ParseManifest(manifest)
	if err != nil {
		return nil, err
	}
	s := &correctionSet{bodyPath: bodyPath, manifestPath: manifestPath, manifest: manifest, grounding: g}
	s.root = filepath.Dir(filepath.Dir(manifestPath))
	s.stem = strings.TrimSuffix(filepath.Base(manifestPath), "-c2pa.json")
	s.finalPath = filepath.Join(s.root, "final", s.stem+"-final.md")
	s.yamlPath = filepath.Join(s.root, "yaml", s.stem+"-frontmatter.yaml")
	paths := []string{bodyPath, manifestPath, s.finalPath, s.yamlPath, sidecarPath(manifestPath), strings.TrimSuffix(manifestPath, "-c2pa.json") + "-attribution.json"}
	for _, f := range render.Formats() {
		paths = append(paths, filepath.Join(s.root, "final", s.stem+"-final."+string(f)))
	}
	s.before, err = captureCorrectionFiles(paths)
	if err != nil {
		return nil, err
	}
	if !bytes.Equal(s.before[manifestPath].data, manifest) {
		return nil, fmt.Errorf("manifest changed while loading the article")
	}
	if err := s.checkOriginal(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *correctionSet) originalText() error {
	final := s.before[s.finalPath]
	if !final.exists || len(final.data) > 1<<20 {
		return fmt.Errorf("fact-check needs the final Markdown within one MiB")
	}
	fm, body := frontmatter.Split(string(final.data))
	if fm == "" || !utf8.Valid(final.data) || strings.TrimSpace(body) == "" {
		return fmt.Errorf("final Markdown has no frontmatter to preserve")
	}
	s.frontmatter, s.body = fm, strings.TrimSpace(body)+"\n"
	if original := s.before[s.bodyPath]; original.exists && strings.TrimSpace(string(original.data))+"\n" != s.body {
		return fmt.Errorf("body and final Markdown disagree; preserved both versions")
	}
	if yaml := s.before[s.yamlPath]; yaml.exists && strings.TrimSpace(string(yaml.data)) != strings.TrimSpace(fm) {
		return fmt.Errorf("YAML and final metadata disagree; preserved both versions")
	}
	return nil
}

func (s *correctionSet) resolveCorrectionLog(name string) (string, bool) {
	if s.grounding.CorrectionLog == nil || name != s.grounding.CorrectionLog.Path {
		return "", false
	}
	path := filepath.Join(filepath.Dir(s.manifestPath), name)
	file, err := captureCorrectionFile(path)
	if err != nil || !file.exists || len(file.data) > 1<<20 {
		return "", false
	}
	s.before[path] = file
	return correctionHash(file.data), true
}

func (s *correctionSet) checkOriginal() error {
	if err := s.originalText(); err != nil {
		return err
	}
	r := provenance.CheckArticle(s.body, s.manifest, nil, s.resolveCorrectionLog)
	if !r.OK() {
		return fmt.Errorf("article's existing provenance does not verify: %v", r.Problems)
	}
	s.signed = s.grounding.Signed || s.before[sidecarPath(s.manifestPath)].exists
	return s.checkOriginalRenditions()
}

func (s *correctionSet) recordedRenditions() (map[render.Format]provenance.Rendition, error) {
	if len(s.grounding.Renditions) > len(render.Formats()) {
		return nil, fmt.Errorf("too many recorded renditions")
	}
	known := map[render.Format]provenance.Rendition{}
	for _, r := range s.grounding.Renditions {
		f := render.Format(r.Format)
		formats, err := render.ParseFormats(r.Format)
		if err != nil || len(formats) != 1 || r.Path != s.stem+"-final."+r.Format {
			return nil, fmt.Errorf("invalid recorded rendition")
		}
		if _, duplicate := known[f]; duplicate {
			return nil, fmt.Errorf("duplicate recorded rendition")
		}
		known[f] = r
	}
	return known, nil
}

func (s *correctionSet) checkOriginalRenditions() error {
	known, err := s.recordedRenditions()
	if err != nil {
		return err
	}
	for _, f := range render.Formats() {
		file := s.before[filepath.Join(s.root, "final", s.stem+"-final."+string(f))]
		r, recorded := known[f]
		if file.exists && (!recorded || correctionHash(file.data) != r.SHA256) {
			return fmt.Errorf("preserved an unrecorded or edited %s rendition", f)
		}
		if recorded {
			s.formats = append(s.formats, f)
		}
	}
	return nil
}
