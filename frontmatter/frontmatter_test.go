// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package frontmatter

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

const sampleArticle = `# From Evidence to Truth: Why Certified Blockchains Will Define Banking Trust

**ISO/IEC TC 307 guidance is not assurance, and scoring ledger governance against a 5-level maturity model turns engineering metrics into board-auditable truth.**

<!-- lead-start -->
<aside class="post-lead" aria-label="Article summary">
<p class="post-lead-tldr"><strong>TL;DR.</strong> Banks certify the cloud and AI, but not the ledger that decides what is true. A 5-level Certified Blockchain Index closes the fiduciary gap.</p>
<p class="post-lead-heading"><strong>Key takeaways</strong></p>
<ul class="post-lead-takeaways">
  <li><strong>Fiduciary gap.</strong> Current assurance models miss distributed ledgers.</li>
  <li><strong>DORA compliance.</strong> Boards face non-delegable liability under DORA Article 5.</li>
</ul>
</aside>
<!-- lead-end -->

> **Executive Summary**
>
> - Banks certify the cloud, entity, and AI, but not the ledger.
> - DORA Article 5 enforces board personal liability.

## The Fiduciary Frictional Gap in Digital Banking

In classical banking, trust is relational, institutional, and retrospective. It depends on independent auditors reviewing financial state.
`

func TestTheMetadataIsReadFromTheArticle(t *testing.T) {
	meta := ExtractMetadata(sampleArticle)
	if meta.Title != "From Evidence to Truth: Why Certified Blockchains Will Define Banking Trust" {
		t.Errorf("unexpected title: %q", meta.Title)
	}
	if !strings.Contains(meta.Subtitle, "ISO/IEC TC 307 guidance") {
		t.Errorf("unexpected subtitle: %q", meta.Subtitle)
	}
	if !strings.Contains(meta.Description, "Banks certify the cloud") {
		t.Errorf("unexpected description: %q", meta.Description)
	}
	if meta.Category != "Finance" {
		t.Errorf("expected Finance category, got %q", meta.Category)
	}
}

func TestTheFrontmatterIsAFencedBlock(t *testing.T) {
	now := time.Date(2026, 7, 26, 12, 0, 0, 0, time.UTC)
	yaml := Generate(sampleArticle, now)

	if !strings.HasPrefix(yaml, "---\n\n# Front Matter (YAML)") {
		t.Errorf("unexpected frontmatter prefix: %s", yaml[:40])
	}
	if !strings.HasSuffix(yaml, "---") {
		t.Errorf("unexpected frontmatter suffix")
	}
	if !strings.Contains(yaml, `title: "From Evidence to Truth: Why Certified Blockchains Will Define Banking Trust"`) {
		t.Errorf("missing title in YAML: %s", yaml)
	}
	if !strings.Contains(yaml, `date: "July 26, 2026"`) {
		t.Errorf("missing date display in YAML: %s", yaml)
	}
}

func TestCombineAndSplit(t *testing.T) {
	now := time.Date(2026, 7, 26, 12, 0, 0, 0, time.UTC)
	yaml := Generate(sampleArticle, now)
	combined := Combine(yaml, sampleArticle)

	splitFM, splitBody := Split(combined)
	if !strings.Contains(splitFM, "seo_title:") {
		t.Errorf("split frontmatter missing seo_title")
	}
	if !strings.HasPrefix(splitBody, "# From Evidence to Truth") {
		t.Errorf("split body missing H1 title: %s", splitBody[:50])
	}
}

func TestExtractMetadataDeckSubtitle(t *testing.T) {
	art := "# A Title\n\n<p class=\"deck\">A standfirst drawn from the deck paragraph.</p>\n\nProse follows here.\n"
	meta := ExtractMetadata(art)
	if meta.Subtitle != "A standfirst drawn from the deck paragraph." {
		t.Errorf("subtitle should come from the deck paragraph, got %q", meta.Subtitle)
	}
	// A bold line still works when there is no deck.
	if got := ExtractMetadata(sampleArticle).Subtitle; !strings.Contains(got, "ISO/IEC TC 307") {
		t.Errorf("bold-line subtitle regressed: %q", got)
	}
}

func TestExtractKeywordsQuality(t *testing.T) {
	art := "# Quantum Error Correction\n\n" +
		"## Why the overhead matters, and what it costs\n\n" +
		strings.Repeat("Their approach would improve which decoder should process syndrome measurements around lattice surgery. ", 10)
	meta := ExtractMetadata(art)
	for _, kw := range strings.Split(meta.Keywords, ", ") {
		switch kw {
		case "their", "would", "which", "should", "around", "improve", "process":
			t.Errorf("filler word leaked into keywords: %q (keywords: %s)", kw, meta.Keywords)
		}
	}
	if strings.Contains(meta.Keywords, "Why the overhead matters") {
		t.Errorf("H2 sentence fragment leaked into keywords: %s", meta.Keywords)
	}
	if !strings.Contains(meta.Keywords, "quantum") || !strings.Contains(meta.Keywords, "decoder") {
		t.Errorf("topical terms missing from keywords: %s", meta.Keywords)
	}
}

func TestInferCategoryScoring(t *testing.T) {
	// A single passing finance mention must not outweigh a dominant AI theme.
	art := "# Agent Autonomy in Production\n\n" +
		"One bank ran a pilot, but the story is agents: agents adapt, models reason, " +
		"AI plans ahead, agents recover from errors, and models improve with evaluation. " +
		"Agent frameworks and model routing decide everything."
	if got := ExtractMetadata(art).Category; got != "AI" {
		t.Errorf("category = %q, want AI (dominant theme should beat a passing mention)", got)
	}
}

func TestGenerateCopyrightYear(t *testing.T) {
	site := Site{Name: "Ada Example", CopyrightFrom: 2025}
	yaml := GenerateWithOptions("# T\n\nSome body.", Options{Date: time.Date(2027, 3, 1, 0, 0, 0, 0, time.UTC), Site: &site})
	if !strings.Contains(yaml, `copyright: "© Copyright 2025 - 2027 - Ada Example. All rights reserved."`) {
		t.Error("copyright end year should follow the article date")
	}
}

func TestGenerateWithCustomSite(t *testing.T) {
	site := Site{
		BaseURL:       "https://example.org",
		CDN:           "https://cdn.example.org",
		Name:          "Ada Example",
		ShortName:     "adaexample",
		Email:         "ada@example.org",
		TwitterHandle: "@ada",
		Location:      "Paris, FR",
		MeasurementID: "G-TEST123",
		CopyrightFrom: 2020,
	}
	yaml := GenerateWithOptions("# T\n\nSome body.", Options{
		Date: time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC),
		Site: &site,
	})
	for _, want := range []string{
		`url: "https://example.org/2026-01-15-t"`,
		`name: "Ada Example"`,
		`twitter_site: "@ada"`,
		`measurementID: "G-TEST123"`,
		`author_location: "Paris, FR"`,
	} {
		if !strings.Contains(yaml, want) {
			t.Errorf("custom site value missing: %s", want)
		}
	}
	if strings.Contains(yaml, "sebastienrousseau") {
		t.Error("default site identity leaked into custom-site output")
	}
}

func TestCombineClosesUnterminatedFrontmatter(t *testing.T) {
	// A frontmatter block whose last line merely ENDS in "---" is not closed;
	// Combine must still append the closing delimiter line.
	fm := "---\nnote: value ending in ---"
	combined := Combine(fm, "# T\n\nBody prose.")
	_, body := Split(combined)
	if !strings.HasPrefix(body, "# T") {
		t.Errorf("unterminated frontmatter was not closed; split body = %q", body)
	}
}

func TestDescriptionTruncationKeepsValidUTF8(t *testing.T) {
	// A long unbroken multi-byte run must not be cut mid-rune.
	art := "# Titre\n\n**" + strings.Repeat("é", 150) + "**\n\nProse.\n"
	meta := ExtractMetadata(art)
	if !utf8.ValidString(meta.Description) {
		t.Errorf("description is not valid UTF-8: %q", meta.Description)
	}
	if !utf8.ValidString(meta.Excerpt) {
		t.Errorf("excerpt is not valid UTF-8: %q", meta.Excerpt)
	}
}

func TestCleanTextKeepsHashAndGreaterThan(t *testing.T) {
	meta := ExtractMetadata("# C# Compilers: Why 100% > 50% Matters\n\nProse.\n")
	if meta.Title != "C# Compilers: Why 100% > 50% Matters" {
		t.Errorf("title mangled: %q", meta.Title)
	}
}

func TestExtractMetadataFallbacks(t *testing.T) {
	// Executive summary drives the description when there is no TL;DR.
	exec := "# Title A\n\n> **Executive Summary**\n>\n> - First point here.\n> - Second point here.\n\nProse.\n"
	if got := ExtractMetadata(exec).Description; !strings.Contains(got, "First point here") {
		t.Errorf("description should come from the executive summary, got %q", got)
	}

	// Subtitle stands in when there is no TL;DR or executive summary.
	bold := "# Title B\n\n**A bold thesis line.**\n\nProse.\n"
	if got := ExtractMetadata(bold).Description; got != "A bold thesis line." {
		t.Errorf("description should fall back to the subtitle, got %q", got)
	}

	// The title is the last resort.
	if got := ExtractMetadata("# Only Title\n\nplain prose here.").Description; got != "Only Title" {
		t.Errorf("description should fall back to the title, got %q", got)
	}

	// Author lines are not subtitles.
	author := "# Title C\n\n**Author: Someone Else**\n\nProse.\n"
	if got := ExtractMetadata(author).Subtitle; got != "" {
		t.Errorf("author line should not become the subtitle, got %q", got)
	}

	// A missing H1 yields the placeholder title.
	if got := ExtractMetadata("just prose, no heading at all").Title; got != "Untitled Article" {
		t.Errorf("unexpected placeholder title: %q", got)
	}

	// Long descriptions truncate at a word with an ellipsis; long subtitles
	// cap the excerpt too.
	long := strings.TrimSpace(strings.Repeat("wordy ", 60))
	tldr := "# Title D\n\n**" + long + " and then even more subtitle text here**\n\n" +
		`<p class="post-lead-tldr"><strong>TL;DR.</strong> ` + long + `</p>` + "\n\nProse.\n"
	m := ExtractMetadata(tldr)
	if len(m.Description) > 200 || !strings.HasSuffix(m.Description, "...") {
		t.Errorf("description not truncated cleanly: %d bytes, %q", len(m.Description), m.Description)
	}
	if len(m.Excerpt) > 220 {
		t.Errorf("excerpt not truncated: %d bytes", len(m.Excerpt))
	}
}

func TestCombineKeepsTheBodyWhole(t *testing.T) {
	// Empty frontmatter returns the body alone.
	if got := Combine("", "# B\n\nBody."); got != "# B\n\nBody." {
		t.Errorf("empty frontmatter should return the body, got %q", got)
	}
	// A bare field block gets wrapped in delimiters.
	fmPart, body := Split(Combine(`key: "v"`, "# B\n\nBody."))
	if !strings.Contains(fmPart, "key:") {
		t.Errorf("bare block not wrapped as frontmatter: %q", fmPart)
	}
	if !strings.HasPrefix(body, "# B") {
		t.Errorf("body lost in wrapping: %q", body)
	}
}

func TestASlugIsNeverEmptyOrTooLong(t *testing.T) {
	if got := Slugify("!!! ***"); got != "draft-article" {
		t.Errorf("no-letter input should use the placeholder slug, got %q", got)
	}
	long := strings.Repeat("word-", 30)
	got := Slugify(long)
	if len(got) > 90 || strings.HasSuffix(got, "-") {
		t.Errorf("long slug not truncated cleanly: %d chars, %q", len(got), got)
	}
}

func TestProcessFileErrors(t *testing.T) {
	if _, _, _, err := ProcessFile("/no/such/dir/article.md", time.Time{}); err == nil {
		t.Error("missing input should error")
	}

	// No date prefix: the whole stem is the slug and a zero date means now.
	t.Setenv("DRAFT_SITE_BASE_URL", "https://example.org")
	dir := t.TempDir()
	f := filepath.Join(dir, "meeting-notes.md")
	if err := os.WriteFile(f, []byte("# Some Note Title\n\nBody prose.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, fmPath, _, err := ProcessFile(f, time.Time{})
	if err != nil {
		t.Fatalf("ProcessFile failed: %v", err)
	}
	fmContent, err := os.ReadFile(fmPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(fmContent), `-meeting-notes"`) {
		t.Error("slug should come from the dateless filename stem")
	}
}

func TestGenerateZeroDateUsesNow(t *testing.T) {
	yaml := Generate("# T\n\nBody.", time.Time{})
	if !strings.Contains(yaml, `last_reviewed: "`+time.Now().Format("2006")+"") {
		t.Error("zero date should fall back to the current time")
	}
}

func TestSiteFromEnv(t *testing.T) {
	t.Setenv("DRAFT_SITE_BASE_URL", "https://blog.example.org")
	t.Setenv("DRAFT_SITE_NAME", "Ada Example")
	t.Setenv("DRAFT_SITE_TWITTER", "@ada")
	t.Setenv("DRAFT_SITE_COPYRIGHT_FROM", "2024")

	s := SiteFromEnv()
	if s.BaseURL != "https://blog.example.org" || s.Name != "Ada Example" ||
		s.TwitterHandle != "@ada" || s.CopyrightFrom != 2024 {
		t.Errorf("env overrides not applied: %+v", s)
	}
	// Unset variables keep the defaults.
	if s.CDN != DefaultSite.CDN || s.Email != DefaultSite.Email {
		t.Errorf("defaults lost for unset variables: %+v", s)
	}
	// A malformed year keeps the default.
	t.Setenv("DRAFT_SITE_COPYRIGHT_FROM", "not-a-year")
	if got := SiteFromEnv().CopyrightFrom; got != DefaultSite.CopyrightFrom {
		t.Errorf("malformed year should keep default, got %d", got)
	}
}

func TestProcessFileHonoursSiteEnv(t *testing.T) {
	t.Setenv("DRAFT_SITE_BASE_URL", "https://blog.example.org")

	dir := t.TempDir()
	src := filepath.Join(dir, "2026-01-15-env-site.md")
	if err := os.WriteFile(src, []byte("# Env Site\n\nBody prose.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, fmPath, _, err := ProcessFile(src, time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("ProcessFile failed: %v", err)
	}
	fmContent, err := os.ReadFile(fmPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(fmContent), `permalink: "https://blog.example.org/2026-01-15-env-site"`) {
		t.Error("ProcessFile should honour DRAFT_SITE_* environment overrides")
	}
}

func TestPartOfSet(t *testing.T) {
	cases := map[string]bool{
		"/x/2026-01-15-a-body.md":        true,
		"/x/2026-01-15-a-final.md":       true,
		"/x/day/source/2026-01-15-a.md":  true,
		"/x/day/final/2026-01-15-a.md":   true,
		"/x/2026-01-15-plain-article.md": false,
		"/x/day/notes/2026-01-15-a.md":   false,
	}
	for path, want := range cases {
		if got := PartOfSet(path); got != want {
			t.Errorf("PartOfSet(%q) = %v, want %v", path, got, want)
		}
	}
}

func TestInferCategoryWordBoundaries(t *testing.T) {
	cases := []struct {
		name, article, want string
	}{
		// Words like "said", "against", "remain" contain "ai" but are not AI content.
		{"cooking", "# My Favourite Pasta Recipes\n\nI said to my friend that we should remain calm and maintain the sauce temperature.", "Technology"},
		{"gardening", "# A Certain Way to Grow Tomatoes\n\nAgainst all odds, the garden flourished again this year.", "Technology"},
		{"golang", "# Understanding Goroutines\n\nChannels provide synchronisation. Details available in the docs.", "Technology"},
		{"ai-word", "# Why AI Agents Need Guardrails\n\nEvery model deployment should gate agent autonomy.", "AI"},
		{"finance", sampleArticle, "Finance"},
		{"security", "# Hardening the Perimeter\n\nSecurity audits under DORA demand evidence.", "Security"},
	}
	for _, c := range cases {
		if got := ExtractMetadata(c.article).Category; got != c.want {
			t.Errorf("%s: category = %q, want %q", c.name, got, c.want)
		}
	}
}

func TestProcessFileRejectsFrontmatterFile(t *testing.T) {
	dir := t.TempDir()
	srcFile := filepath.Join(dir, "2026-07-26-sample.md")
	if err := os.WriteFile(srcFile, []byte(sampleArticle), 0o644); err != nil {
		t.Fatal(err)
	}

	now := time.Date(2026, 7, 26, 12, 0, 0, 0, time.UTC)
	bodyPath, fmPath, _, err := ProcessFile(srcFile, now)
	if err != nil {
		t.Fatalf("ProcessFile failed: %v", err)
	}
	bodyBefore, err := os.ReadFile(bodyPath)
	if err != nil {
		t.Fatal(err)
	}

	// Feeding the generated frontmatter file back in must error, not
	// silently overwrite the body files with an empty article.
	if _, _, _, err := ProcessFile(fmPath, now); err == nil {
		t.Error("ProcessFile should reject a -frontmatter.yaml input")
	}
	bodyAfter, err := os.ReadFile(bodyPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(bodyAfter) != string(bodyBefore) {
		t.Errorf("body file was clobbered:\nbefore: %q\nafter:  %q", bodyBefore, bodyAfter)
	}

	// Same protection for any input whose extracted body is empty.
	emptyFile := filepath.Join(dir, "2026-07-26-empty.md")
	if err := os.WriteFile(emptyFile, []byte("---\nkey: value\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := ProcessFile(emptyFile, now); err == nil {
		t.Error("ProcessFile should reject an input with no article body")
	}
}

func TestProcessFilePreservesFilenameDate(t *testing.T) {
	dir := t.TempDir()
	srcFile := filepath.Join(dir, "2026-01-15-dated-article.md")
	if err := os.WriteFile(srcFile, []byte(sampleArticle), 0o644); err != nil {
		t.Fatal(err)
	}

	// Regenerating later must keep the article's original date, not re-date
	// the permalink to the regeneration day.
	later := time.Date(2026, 7, 26, 12, 0, 0, 0, time.UTC)
	_, fmPath, _, err := ProcessFile(srcFile, later)
	if err != nil {
		t.Fatalf("ProcessFile failed: %v", err)
	}
	fmContent, err := os.ReadFile(fmPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(fmContent), `date: "January 15, 2026"`) {
		t.Error("frontmatter should keep the filename date, not the regeneration date")
	}
	if strings.Contains(string(fmContent), "2026-07-26-") {
		t.Error("permalink/id should not be re-dated to the regeneration day")
	}
}

func TestProcessFileUsesFilenameSlug(t *testing.T) {
	dir := t.TempDir()
	srcFile := filepath.Join(dir, "2026-01-15-my-canonical-slug.md")
	content := "# A Completely Different Headline Than the Filename\n\nSome body prose.\n"
	if err := os.WriteFile(srcFile, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	now := time.Date(2026, 7, 26, 12, 0, 0, 0, time.UTC)
	_, fmPath, _, err := ProcessFileWithSite(srcFile, now, Site{BaseURL: "https://example.org"})
	if err != nil {
		t.Fatalf("ProcessFile failed: %v", err)
	}
	fmContent, err := os.ReadFile(fmPath)
	if err != nil {
		t.Fatal(err)
	}

	// The filename is the article's publishing identity: the permalink must
	// use its slug, not one re-derived from the title.
	want := `permalink: "https://example.org/2026-01-15-my-canonical-slug"`
	if !strings.Contains(string(fmContent), want) {
		t.Errorf("permalink should use the filename slug; frontmatter:\n%s", fmContent)
	}
	if strings.Contains(string(fmContent), "a-completely-different-headline") {
		t.Error("title-derived slug leaked into the frontmatter")
	}
}

func TestProcessFilePreservesExistingFields(t *testing.T) {
	dir := t.TempDir()
	curatedFM := `---

# Front Matter (YAML)

banner_alt: "A hand-drawn ledger on parchment"
category: "Technology"
keywords: "curated, keywords, list"
pub_date: "Mon, 09 Nov 2026 07:07:07 +0000"
seo_title: "Certified Blockchains: The Board's New Audit"
subtitle: "A curated subtitle that must survive"
---`
	curatedLines := []string{
		`banner_alt: "A hand-drawn ledger on parchment"`,
		`category: "Technology"`,
		`keywords: "curated, keywords, list"`,
		`pub_date: "Mon, 09 Nov 2026 07:07:07 +0000"`,
		`seo_title: "Certified Blockchains: The Board's New Audit"`,
		`subtitle: "A curated subtitle that must survive"`,
	}

	finalFile := filepath.Join(dir, "2026-01-15-curated-final.md")
	if err := os.WriteFile(finalFile, []byte(Combine(curatedFM, sampleArticle)), 0o644); err != nil {
		t.Fatal(err)
	}

	now := time.Date(2026, 7, 26, 12, 0, 0, 0, time.UTC)
	bodyPath, fmPath, _, err := ProcessFile(finalFile, now)
	if err != nil {
		t.Fatalf("ProcessFile failed: %v", err)
	}
	fmContent, err := os.ReadFile(fmPath)
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range curatedLines {
		if !strings.Contains(string(fmContent), line) {
			t.Errorf("curated field lost on regeneration: %s", line)
		}
	}
	// Fields absent from the curated block are still generated from the body.
	if !strings.Contains(string(fmContent), `title: "From Evidence to Truth`) {
		t.Error("missing fields should be generated from the body")
	}

	// The regeneration workflow: edit the body file, rerun on it, and the
	// curated fields must survive via the adjacent frontmatter file.
	body, err := os.ReadFile(bodyPath)
	if err != nil {
		t.Fatal(err)
	}
	edited := string(body) + "\nA brand-new closing paragraph.\n"
	if err := os.WriteFile(bodyPath, []byte(edited), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := ProcessFile(bodyPath, now); err != nil {
		t.Fatalf("ProcessFile on edited body failed: %v", err)
	}
	fmContent, err = os.ReadFile(fmPath)
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range curatedLines {
		if !strings.Contains(string(fmContent), line) {
			t.Errorf("curated field lost after body edit: %s", line)
		}
	}
}

func TestProcessFileDayFolderLayout(t *testing.T) {
	day := t.TempDir()
	srcDir := filepath.Join(day, "source")
	yamlDir := filepath.Join(day, "yaml")
	finalDir := filepath.Join(day, "final")
	for _, d := range []string{srcDir, yamlDir, finalDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}

	curated := "---\n\ncategory: \"Technology\"\nseo_title: \"A Curated SEO Title\"\n---\n"
	if err := os.WriteFile(filepath.Join(yamlDir, "2026-01-15-day-folder-frontmatter.yaml"), []byte(curated), 0o644); err != nil {
		t.Fatal(err)
	}
	bodyFile := filepath.Join(srcDir, "2026-01-15-day-folder-body.md")
	if err := os.WriteFile(bodyFile, []byte("# Day Folder Article\n\nBody prose.\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	now := time.Date(2026, 7, 27, 12, 0, 0, 0, time.UTC)
	bodyPath, fmPath, finalPath, err := ProcessFile(bodyFile, now)
	if err != nil {
		t.Fatalf("ProcessFile failed: %v", err)
	}

	// Outputs must route to the sibling source/, yaml/ and final/ folders,
	// not pile up next to the input.
	if got, want := bodyPath, bodyFile; got != want {
		t.Errorf("body path = %s, want %s", got, want)
	}
	if got, want := fmPath, filepath.Join(yamlDir, "2026-01-15-day-folder-frontmatter.yaml"); got != want {
		t.Errorf("frontmatter path = %s, want %s", got, want)
	}
	if got, want := finalPath, filepath.Join(finalDir, "2026-01-15-day-folder-final.md"); got != want {
		t.Errorf("final path = %s, want %s", got, want)
	}

	// The curated fields in the sibling yaml folder must survive.
	fmContent, err := os.ReadFile(fmPath)
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{`category: "Technology"`, `seo_title: "A Curated SEO Title"`} {
		if !strings.Contains(string(fmContent), line) {
			t.Errorf("curated field lost in day-folder layout: %s", line)
		}
	}

	entries, err := os.ReadDir(srcDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Errorf("source/ should hold only the body file, got %d entries", len(entries))
	}
}

func TestProcessFileIdempotent(t *testing.T) {
	dir := t.TempDir()
	srcFile := filepath.Join(dir, "2026-01-15-idempotent-check.md")
	if err := os.WriteFile(srcFile, []byte(sampleArticle), 0o644); err != nil {
		t.Fatal(err)
	}

	now := time.Date(2026, 7, 26, 12, 0, 0, 0, time.UTC)
	bodyPath, fmPath, finalPath, err := ProcessFile(srcFile, now)
	if err != nil {
		t.Fatalf("first ProcessFile failed: %v", err)
	}
	read := func(p string) string {
		t.Helper()
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	body1, fm1, final1 := read(bodyPath), read(fmPath), read(finalPath)

	// Reprocessing the final output must be a no-op.
	if _, _, _, err := ProcessFile(finalPath, now.AddDate(0, 1, 0)); err != nil {
		t.Fatalf("second ProcessFile failed: %v", err)
	}
	if got := read(bodyPath); got != body1 {
		t.Error("body file changed on reprocessing")
	}
	if got := read(fmPath); got != fm1 {
		t.Errorf("frontmatter changed on reprocessing:\nfirst:\n%s\nsecond:\n%s", fm1, got)
	}
	if got := read(finalPath); got != final1 {
		t.Error("final file changed on reprocessing")
	}
}

func TestProcessFileWritesBodyAndFrontmatter(t *testing.T) {
	dir := t.TempDir()
	srcFile := filepath.Join(dir, "2026-07-26-sample.md")
	if err := os.WriteFile(srcFile, []byte(sampleArticle), 0o644); err != nil {
		t.Fatal(err)
	}

	now := time.Date(2026, 7, 26, 12, 0, 0, 0, time.UTC)
	bodyPath, fmPath, finalPath, err := ProcessFile(srcFile, now)
	if err != nil {
		t.Fatalf("ProcessFile failed: %v", err)
	}

	if !strings.HasSuffix(bodyPath, "-body.md") {
		t.Errorf("unexpected body path: %s", bodyPath)
	}
	if !strings.HasSuffix(fmPath, "-frontmatter.yaml") {
		t.Errorf("unexpected fm path: %s", fmPath)
	}
	if !strings.HasSuffix(finalPath, "-final.md") {
		t.Errorf("unexpected final path: %s", finalPath)
	}

	bodyContent, _ := os.ReadFile(bodyPath)
	if strings.Contains(string(bodyContent), "---") {
		t.Errorf("body file should not contain frontmatter")
	}

	fmContent, _ := os.ReadFile(fmPath)
	if !strings.Contains(string(fmContent), "# Front Matter (YAML)") {
		t.Errorf("frontmatter file should contain YAML block")
	}

	finalContent, _ := os.ReadFile(finalPath)
	if !strings.Contains(string(finalContent), "---") || !strings.Contains(string(finalContent), "# From Evidence to Truth") {
		t.Errorf("final file should contain both frontmatter and body")
	}
}

// Provenance fields name what wrote the article. They appear only when the
// writer is known, so a set regenerated from its files neither invents a
// backend nor loses the one it recorded.
func TestProvenanceFieldsAreOptionalAndSticky(t *testing.T) {
	body := "# A Title\n\nSome body text about a result.\n"
	plain := GenerateWithOptions(body, Options{Date: time.Date(2026, 9, 6, 0, 0, 0, 0, time.UTC)})
	for _, key := range []string{"draft_engine", "draft_model", "draft_version"} {
		if strings.Contains(plain, key+":") {
			t.Errorf("%s emitted with no value:\n%s", key, plain)
		}
	}
	withEngine := GenerateWithOptions(body, Options{Engine: "claude", Model: "sonnet", Version: "0.0.34"})
	for _, want := range []string{`draft_engine: "claude"`, `draft_model: "sonnet"`, `draft_version: "0.0.34"`} {
		if !strings.Contains(withEngine, want) {
			t.Errorf("missing %s in:\n%s", want, withEngine)
		}
	}
	// An existing value wins even when the regeneration knows nothing.
	kept := GenerateWithOptions(body, Options{Existing: map[string]string{"draft_engine": `"copilot"`}})
	if !strings.Contains(kept, `draft_engine: "copilot"`) {
		t.Errorf("existing provenance was not kept:\n%s", kept)
	}
	if strings.Contains(kept, "draft_model:") {
		t.Errorf("a field with no existing and no generated value must be absent:\n%s", kept)
	}
}

func TestAReviewIsMarkedInTheFrontmatter(t *testing.T) {
	doc := Combine(GenerateWithOptions("# T\n\nText.", Options{Review: NeedsReview}), "# T\n\nText.")
	if got := MarkReviewed(doc); got != strings.Replace(doc, NeedsReview, Reviewed, 1) || got == doc {
		t.Errorf("%s", got)
	}
	for _, same := range []string{
		"---\ntitle: \"T\"\n---\n\nSet\ndraft_review: \"needs review\"\nby hand.\n",
		"---\ndraft_review: \"held for legal\"\ndraft_model: \"m\"\n---\n\nText.\n",
	} {
		if got := MarkReviewed(same); got != same {
			t.Errorf("changed to:\n%s", got)
		}
	}
	if plain := GenerateWithOptions("# T\n\nText.", Options{}); strings.Contains(plain, "draft_review") {
		t.Error("a review asked for without a reason")
	}
}

// A fully set identity must produce exactly the frontmatter it did before
// unset fields became optional. The golden was written by the code on main
// before this change, so any byte that moves is a breaking change to
// generated output.
func TestFullSiteFrontmatterIsUnchanged(t *testing.T) {
	want, err := os.ReadFile(filepath.Join("testdata", "full-site.golden"))
	if err != nil {
		t.Fatal(err)
	}
	site := Site{BaseURL: "https://example.org", CDN: "https://cdn.example.org", Name: "Ada Example", ShortName: "adaexample", Email: "ada@example.org", TwitterHandle: "@ada", Location: "Lyon, FR", MeasurementID: "G-EXAMPLE", CopyrightFrom: 2024}
	got := GenerateWithOptions(sampleArticle, Options{Date: time.Date(2026, 7, 26, 12, 0, 0, 0, time.UTC), Site: &site, Engine: "claude", Model: "m", Version: "v0.0.43"})
	if got != string(want) {
		t.Errorf("frontmatter for a full identity changed:\n%s", got)
	}
}

// fmKeys is the set of keys a generated frontmatter block carries.
func fmKeys(yaml string) map[string]bool {
	keys := map[string]bool{}
	for _, line := range strings.Split(yaml, "\n") {
		if k, _, ok := strings.Cut(line, ": "); ok && !strings.HasPrefix(k, "#") {
			keys[k] = true
		}
	}
	return keys
}

// identityKeys are every field derived from the publisher identity.
var identityKeys = []string{
	"author", "banner_alt", "banner_height", "banner_width", "banner", "cdn", "cname", "copyright",
	"icon", "id", "image_alt", "image_height", "image_width", "image", "logo_alt", "logo_height",
	"logo_width", "logo", "measurementID", "name", "permalink", "short_name", "url", "atom_link",
	"item_guid", "item_link", "managing_editor", "webmaster", "twitter_creator", "twitter_image",
	"twitter_image_alt", "twitter_site", "twitter_url", "author_website", "author_twitter", "author_location",
}

// With no identity configured, draft publishes as nobody: no field that
// needs one is written, and no one else's name, site or analytics tag is.
func TestNoIdentityWritesNoIdentityFields(t *testing.T) {
	yaml := Generate(sampleArticle, time.Date(2026, 7, 26, 12, 0, 0, 0, time.UTC))
	keys := fmKeys(yaml)
	for _, k := range identityKeys {
		if keys[k] {
			t.Errorf("%s written without an identity", k)
		}
	}
	for _, k := range []string{"title", "description", "date", "seo_title", "item_title"} {
		if !keys[k] {
			t.Errorf("%s missing: it needs no identity", k)
		}
	}
	for _, leak := range []string{"sebastienrousseau", "G-169G4ET5HQ", "wwdseb", "cloudcdn"} {
		if strings.Contains(yaml, leak) {
			t.Errorf("the default identity leaked %q", leak)
		}
	}
}

// A partial identity writes what it can derive and nothing that would need
// a missing part: a name gives an author and a copyright, but no URL.
func TestPartialIdentityWritesOnlyWhatItCanDerive(t *testing.T) {
	site := Site{Name: "Ada Example"}
	yaml := GenerateWithOptions(sampleArticle, Options{Date: time.Date(2026, 7, 26, 12, 0, 0, 0, time.UTC), Site: &site})
	keys := fmKeys(yaml)
	for _, k := range []string{"author", "copyright", "name", "managing_editor"} {
		if !keys[k] {
			t.Errorf("%s missing though the name is set", k)
		}
	}
	for _, k := range []string{"permalink", "url", "id", "atom_link", "banner", "logo", "logo_alt", "image", "image_alt", "twitter_image_alt", "webmaster", "cname"} {
		if keys[k] {
			t.Errorf("%s written though what it needs is unset", k)
		}
	}
	if !strings.Contains(yaml, `author: "Ada Example"`) {
		t.Error("an author with no email should be the name alone")
	}

	site = Site{Email: "ada@example.org"}
	yaml = GenerateWithOptions(sampleArticle, Options{Date: time.Date(2026, 7, 26, 12, 0, 0, 0, time.UTC), Site: &site})
	if !strings.Contains(yaml, `author: "ada@example.org"`) || strings.Contains(yaml, "copyright:") {
		t.Errorf("an email alone should be the author, with no copyright holder:\n%s", yaml)
	}

	// A CDN without a short name has a banner but no logo or portrait.
	site = Site{CDN: "https://cdn.example.org"}
	keys = fmKeys(GenerateWithOptions(sampleArticle, Options{Date: time.Date(2026, 7, 26, 12, 0, 0, 0, time.UTC), Site: &site}))
	if !keys["banner"] || !keys["banner_alt"] || keys["logo"] || keys["image"] {
		t.Errorf("a CDN alone should give a banner and nothing needing a short name: %v", keys)
	}
}

// A curated field survives even where the identity would generate nothing.
func TestCuratedIdentityFieldSurvivesAnEmptySite(t *testing.T) {
	yaml := GenerateWithOptions(sampleArticle, Options{
		Date:     time.Date(2026, 7, 26, 12, 0, 0, 0, time.UTC),
		Existing: map[string]string{"author": `"curated@example.org (Curated)"`},
	})
	if !strings.Contains(yaml, `author: "curated@example.org (Curated)"`) {
		t.Error("a curated author was dropped")
	}
}

func TestASiteOverridesOnlyWhatItNames(t *testing.T) {
	file := map[string]string{"base-url": "https://example.org", "name": " Ada ", "copyright-from": "2020", "measurement-id": ""}
	s := Site{MeasurementID: "G-KEEP"}.Override(func(k string) string { return file[k] })
	if s.BaseURL != "https://example.org" || s.Name != "Ada" || s.CopyrightFrom != 2020 || s.MeasurementID != "G-KEEP" {
		t.Errorf("Override = %+v", s)
	}
	if !s.Identified() || (Site{Email: "a@b"}).Identified() {
		t.Error("Identified should mean a name or a site")
	}
}

// A description that must be shortened ends on a full sentence, because a
// clipped one is not the "summary of the whole page" Google asks for.
func TestDescriptionEndsOnASentence(t *testing.T) {
	first := "Celestial holography proposes a duality between the gravitational S-matrix and a conformal field theory, as in J.P. Morgan's work et al. today."
	second := " The motivation comes from asymptotic symmetries, soft theorems and memory effects, which all turn out to be the same physics."
	body := "# Celestial\n\n" + `<p class="post-lead-tldr"><strong>TL;DR.</strong> ` + first + second + `</p>` + "\n\nProse.\n"
	if got := ExtractMetadata(body).Description; got != first {
		t.Errorf("description = %q, want the first sentence whole", got)
	}
}

func TestTruncateAtSentence(t *testing.T) {
	cases := []struct{ in, want string }{
		{"One. Two words here.", "One. Two words here."},
		{"Short one. A much longer second sentence that runs past the cap.", "Short one."},
		{"Did it work? Yes it did, and for a long while.", "Did it work?"},
		{"No full stop anywhere in this rather long text", ""},
		{"See Fig. 3 and the U.S. data here, plus more", ""},
		{"Quoted \"end.\" Then more text that overflows it", "Quoted \"end.\""},
	}
	for _, c := range cases {
		if got := truncateAtSentence(c.in, 20); got != c.want {
			t.Errorf("truncateAtSentence(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// Google sets no length limit on a description and truncates it for display
// itself, so a first sentence longer than the cap is kept whole rather than
// clipped; only text with no sentence end at all is clipped.
func TestDescribeKeepsALongFirstSentence(t *testing.T) {
	long := "An IETF Standards Track RFC defines Composite ML-DSA, a scheme that pairs ML-DSA with a traditional signature algorithm and exposes the pair as one key."
	cases := []struct{ in, want string }{
		{long + " A second sentence follows it.", long},
		{long, long},
		{"Short. " + long, "Short."},
		{strings.Repeat("word ", 20) + "end", "word word word word..."},
	}
	for _, c := range cases {
		if got := describe(c.in, 25); got != c.want {
			t.Errorf("describe(%.30q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// The X card description keeps the 200-byte cap even when the meta
// description is longer.
func TestTwitterDescriptionStaysCapped(t *testing.T) {
	sentence := strings.TrimSpace(strings.Repeat("grounded ", 30)) + "."
	body := "# Title\n\n" + `<p class="post-lead-tldr"><strong>TL;DR.</strong> ` + sentence + `</p>` + "\n\nProse.\n"
	fm := GenerateWithOptions(body, Options{})
	if !strings.Contains(fm, "description: \""+sentence+"\"") {
		t.Errorf("meta description must keep the whole sentence:\n%s", fm)
	}
	for _, line := range strings.Split(fm, "\n") {
		if v, ok := strings.CutPrefix(line, "twitter_description: "); ok && len(v) > 202 {
			t.Errorf("twitter_description is %d bytes: %s", len(v), v)
		}
	}
}

// Each line of the summary is a quoted list item, "> - ...". The marker
// survived when only the quote was stripped with nothing between them.
func TestDescriptionDropsListMarkers(t *testing.T) {
	for _, marker := range []string{"-", "*"} {
		body := "# T\n\n> **Executive Summary**\n>\n> " + marker + " First point.\n> " + marker + " Second point.\n\n## S\n\nText.\n"
		if got, want := ExtractMetadata(body).Description, "First point. Second point."; got != want {
			t.Errorf("marker %q: Description = %q, want %q", marker, got, want)
		}
	}
}

// A site's own fields are edits too: sebastienrousseau.com refuses an article
// without canonical and topic_clusters, and every regeneration dropped them.
func TestFieldsDraftDoesNotKnowAreKept(t *testing.T) {
	body := "# T\n\nText.\n"
	fields := map[string]string{
		"topic_clusters": `"ai-governance-regulation"`,
		"canonical":      "true",
		"docs":           "https://example.com/feed",
		"notes":          "|",
		"summary":        ">-",
	}
	got := GenerateWithOptions(body, Options{Existing: fields})
	if want := "\n# Your own fields\ncanonical: true\ntopic_clusters: \"ai-governance-regulation\"\n\n---"; !strings.HasSuffix(got, want) {
		t.Errorf("frontmatter ends %q, want %q", got[max(0, len(got)-120):], want)
	}
	if n := strings.Count(got, "\ndocs: "); n != 1 {
		t.Errorf("docs is written %d times, want once", n)
	}
	if again := GenerateWithOptions(body, Options{Existing: parseFields(got)}); again != got {
		t.Error("a second run changes the frontmatter")
	}
	if plain := Generate(body, time.Time{}); strings.Contains(plain, "Your own fields") {
		t.Error("the heading is written with no field under it")
	}
}

// A digest's description was its title said again (PMC13718445, 2026-12-31).
func TestADigestIsDescribedByTheQuotationItOpensOn(t *testing.T) {
	body := "**SCIENCE** · *Content Type: Secondary Digest*\n\n# Genes\n\n**\"Non-core genes accumulate more indels.\"** — **Liu et al.**, *Genes* · p. 13\n"
	if got := ExtractMetadata(body).Description; got != "Non-core genes accumulate more indels." {
		t.Errorf("described as %q", got)
	}
}
