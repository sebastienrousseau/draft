// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/provenance"
)

// The formats asked for are written beside the Markdown, and each is bound
// to the manifest by its digest, so --verify can check the file a reader
// was sent.
func TestRenditionsAreWrittenAndBound(t *testing.T) {
	done, errText, logs := drain(t, testConfig(t), []engine.Engine{okEngine("fake")}, Job{Sources: []string{writeSource(t)}, Formats: []string{"html", "pdf", "docx"}})
	if errText != "" {
		t.Fatal(errText)
	}
	stem := strings.TrimSuffix(filepath.Base(done.OutputPath), "-final.md")
	manifest, err := os.ReadFile(done.ManifestPath)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := os.ReadFile(filepath.Join(filepath.Dir(filepath.Dir(done.OutputPath)), "source", stem+"-body.md"))
	for _, ext := range []string{"html", "pdf", "docx"} {
		path := filepath.Join(filepath.Dir(done.OutputPath), stem+"-final."+ext)
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("%s not written: %v", ext, err)
		}
		r := provenance.CheckArticle(string(body), manifest, nil, nil)
		r.CheckRendition(path, data)
		if !r.OK() || r.Rendition.Format != ext {
			t.Errorf("%s does not verify: %+v %v", ext, r.Rendition, r.Problems)
		}
		if !hasLog(logs, "saved "+ext+": ") {
			t.Errorf("no log line for %s in %v", ext, logs)
		}
	}
	html, _ := os.ReadFile(filepath.Join(filepath.Dir(done.OutputPath), stem+"-final.html"))
	if !strings.Contains(string(html), `<span data-claim="c`) {
		t.Error("the HTML marks no claimed sentence")
	}
}

// The address an arXiv preprint gives of itself is recorded, and is where the
// PDF's code leads, before the publisher's own site.
func TestAPreprintsPDFLeadsToThePreprint(t *testing.T) {
	const preprint, site = "https://arxiv.org/abs/2604.05018", "https://example.org"
	for stamp, want := range map[string]string{"arXiv:2604.05018v1 [cs.AI] 6 Apr 2026": preprint, "No stamp": site} {
		source := writeSource(t)
		text, err := os.ReadFile(source)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(source, append([]byte("A Paper of Some Title\n\n"+stamp+"\n\n"), text...), 0o600); err != nil {
			t.Fatal(err)
		}
		cfg := testConfig(t)
		cfg.Site.BaseURL = site
		done, errText, _ := drain(t, cfg, []engine.Engine{okEngine("fake")}, Job{Sources: []string{source}, Formats: []string{"pdf"}})
		if errText != "" {
			t.Fatal(errText)
		}
		manifest, _ := os.ReadFile(done.ManifestPath)
		pdf, _ := os.ReadFile(strings.TrimSuffix(done.OutputPath, ".md") + ".pdf")
		if got := strings.Contains(string(manifest), preprint); got != (want == preprint) {
			t.Errorf("%s: the manifest names the preprint: %v", stamp, got)
		}
		if !strings.Contains(string(pdf), "/URI ("+want+")") {
			t.Errorf("%s: the PDF does not lead to %s", stamp, want)
		}
	}
}

// A format that cannot hold the article is reported and left out; the
// article and the other formats are still saved, and the manifest lists
// only what was written.
func TestARenditionThatFailsIsReportedNotFatal(t *testing.T) {
	e := okEngine("fake")
	e.writer = func(int) (string, bool) {
		return strings.Replace(validArticle("."), "A grounded look.", "A grounded look at 名.", 1), false
	}
	done, errText, logs := drain(t, testConfig(t), []engine.Engine{e}, Job{Sources: []string{writeSource(t)}, Formats: []string{"pdf", "html"}})
	if errText != "" {
		t.Fatal(errText)
	}
	if !hasLog(logs, "could not write the pdf: ") || !hasLog(logs, "saved html: ") {
		t.Errorf("logs %v", logs)
	}
	manifest, _ := os.ReadFile(done.ManifestPath)
	g, _, _ := provenance.ParseManifest(manifest)
	if len(g.Renditions) != 1 || g.Renditions[0].Format != "html" {
		t.Errorf("renditions %+v", g.Renditions)
	}
}

func TestAnUnknownFormatFailsTheRun(t *testing.T) {
	_, errText, _ := drain(t, testConfig(t), []engine.Engine{okEngine("fake")}, Job{Sources: []string{writeSource(t)}, Formats: []string{"rtf"}})
	if !strings.Contains(errText, `unknown format "rtf"`) {
		t.Errorf("got %q", errText)
	}
}
