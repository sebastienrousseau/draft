// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package frontmatter

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/sebastienrousseau/draft/internal/atomicfile"
)

// Language is the language tag of every article draft writes, as the
// frontmatter states it and the renditions declare it.
const Language = "en-GB"

// articleSchema is the structured-data type every article declares. FAQPage
// is not among it: Google stopped showing FAQ rich results on 7 May 2026, so
// the type earned nothing and the seo check flags it.
const articleSchema = "Article"

// ownHeadings are the comments draft writes over each group of fields.
var ownHeadings = []string{
	"# Front Matter (YAML)",
	"# RSS - The RSS feed front matter (YAML).",
	"# Apple - The Apple front matter (YAML).",
	"# MS Application - The MS Application front matter (YAML).",
	"# Twitter Card - The Twitter Card front matter (YAML).",
	"# Humans.txt - The Humans.txt front matter (YAML).",
	"# Your own fields",
}

// Options adjusts how Generate builds frontmatter beyond what the body provides.
type Options struct {
	// Date is used for all date-derived fields when the corresponding
	// existing field is absent. Zero means time.Now().
	Date time.Time
	// Slug overrides the title-derived slug for URL-shaped fields, so a
	// file's canonical URL follows its filename rather than its headline.
	Slug string
	// Existing holds field values from prior frontmatter (raw, as they
	// appeared after "key: "). They always win over generated values;
	// delete a field from the source frontmatter to have it regenerated.
	Existing map[string]string
	// Comments holds the comment lines above each existing field, by its key,
	// and under "" those after the last one, each line with its line end. They
	// are written back.
	Comments map[string]string
	// Site is the publisher identity; nil means DefaultSite, which is empty.
	Site *Site
	// Engine, Model and Version record what wrote the article: the backend
	// that produced the body, the model it used, and the draft release that
	// ran. They are emitted only when set, so a set regenerated from its
	// files keeps whatever provenance it already carries and gains none it
	// cannot prove.
	Engine  string
	Model   string
	Version string
	// Review says whether a person still has to read the article: NeedsReview
	// for one a local model wrote, or "" for no field.
	Review string
	// Profile selects the frontmatter schema: jekyll-report (default), hugo,
	// astro, ghost or none.
	Profile string
	// RefreshCurated regenerates body-derived summary fields (title, subtitle,
	// description, excerpt) even when Existing already holds them.
	RefreshCurated bool
}

// The values of draft_review: what draft saves, and what a recorded review
// makes of it.
const (
	NeedsReview = "needs review"
	Reviewed    = "reviewed"
)

// MarkReviewed is document with a draft_review field that asks for a review
// saying it had one. Only the frontmatter is read, and any other value is
// the user's own and stays.
func MarkReviewed(document string) string {
	asks, had := "\ndraft_review: "+quoteYAML(NeedsReview)+"\n", "\ndraft_review: "+quoteYAML(Reviewed)+"\n"
	if fm, _ := Split(document); !strings.Contains(fm, asks) {
		return document
	}
	return strings.Replace(document, asks, had, 1)
}

// Generate constructs a YAML frontmatter string conforming to the standard schema.
func Generate(markdown string, date time.Time) string {
	return GenerateWithOptions(markdown, Options{Date: date})
}

// GenerateWithOptions constructs the standard frontmatter schema, preferring
// opts.Existing values over generated ones so curated metadata survives
// regeneration.
func GenerateWithOptions(markdown string, opts Options) string {
	profile := normaliseProfile(opts.Profile)
	if profile == ProfileNone {
		return ""
	}
	g := newGenerator(markdown, opts)
	g.b.WriteString("---\n\n")
	switch profile {
	case ProfileHugo:
		g.hugo()
	case ProfileAstro:
		g.astro()
	case ProfileGhost:
		g.ghost()
	default:
		g.page()
		g.rss()
		g.platforms()
		g.humans()
	}
	g.others()
	g.b.WriteString("---")
	return g.b.String()
}

// generator holds what every section of the frontmatter is built from.
type generator struct {
	b                             strings.Builder
	opts                          Options
	date                          time.Time
	meta                          Metadata
	site                          Site
	sf                            siteFields
	dateStr, dateDisplay, rssDate string
	// written is the keys written so far, so others knows what is left.
	written map[string]bool
}

func newGenerator(markdown string, opts Options) *generator {
	meta := ExtractMetadata(markdown)
	if opts.Slug != "" {
		meta.Slug = opts.Slug
	}
	date := opts.Date
	if date.IsZero() {
		date = time.Now()
	}
	site := DefaultSite
	if opts.Site != nil {
		site = *opts.Site
	}
	dateStr := date.Format("2006-01-02")
	return &generator{
		opts: opts, date: date, meta: meta, site: site, written: make(map[string]bool),
		sf:          site.fields(dateStr+"-"+meta.Slug, meta.Slug, date.Year()),
		dateStr:     dateStr,
		dateDisplay: date.Format("January 2, 2006"),
		rssDate:     date.Format("Mon, 02 Jan 2006 15:04:05 +0000"),
	}
}

// field writes one "key: value" line, keeping any existing value verbatim.
func (g *generator) field(key, generated string) {
	g.rawField(key, quoteYAML(generated))
}

// optional is field for a key that exists only when there is a value: an
// existing one is kept, a generated one is written, and neither yields an
// empty line that would look like a fact.
func (g *generator) optional(key, generated string) {
	if _, ok := g.opts.Existing[key]; !ok && strings.TrimSpace(generated) == "" {
		return
	}
	g.field(key, generated)
}

// page is the page's own metadata.
func (g *generator) page() {
	meta, site, sf := g.meta, g.site, g.sf
	g.b.WriteString("# Front Matter (YAML)\n\n")
	g.optional("author", sf.author)
	g.optional("banner_alt", ifSet(fmt.Sprintf("An illustration representing %s.", strings.ToLower(meta.Title)), sf.banner))
	g.optional("banner_height", ifSet("1280", sf.banner))
	g.optional("banner_width", ifSet("1920", sf.banner))
	g.optional("banner", sf.banner)
	g.optional("cdn", site.CDN)
	g.field("charset", "UTF-8")
	g.optional("cname", sf.cname)
	g.optional("copyright", sf.copyright)
	g.field("date", g.dateDisplay)
	g.field("description", meta.Description)
	g.field("format-detection", "telephone=no")
	g.field("hreflang", "en")
	g.optional("icon", sf.logo)
	g.optional("id", sf.url)
	g.optional("image_alt", sf.imageAlt)
	g.optional("image_height", ifSet("162", sf.image))
	g.optional("image_width", ifSet("162", sf.image))
	g.optional("image", sf.image)
	g.field("keywords", meta.Keywords)
	g.field("language", Language)
	g.field("last_reviewed", g.dateStr)
	g.field("layout", "report")
	g.field("locale", "en_GB")
	g.optional("logo_alt", sf.logoAlt)
	g.optional("logo_height", ifSet("44", sf.logo))
	g.optional("logo_width", ifSet("44", sf.logo))
	g.optional("logo", sf.logo)
	g.field("menu", "")
	g.optional("measurementID", site.MeasurementID)
	g.optional("name", site.Name)
	g.optional("permalink", sf.url)
	g.field("rating", "general")
	g.field("referrer", "no-referrer")
	g.field("robots", "index, follow")
	g.field("schema", articleSchema)
	g.field("seo_title", meta.Title)
	g.optional("short_name", site.ShortName)
	if _, ok := g.opts.Existing["subtitle"]; ok || meta.Subtitle != "" {
		g.field("subtitle", meta.Subtitle)
	}
	g.field("tags", meta.Tags)
	g.field("theme-color", "0, 83, 191")
	g.field("title", meta.Title)
	g.optional("url", sf.url)
	g.field("viewport", "width=device-width, initial-scale=1, shrink-to-fit=no")
	g.b.WriteString("\n")
}

// rss is the feed's fields.
func (g *generator) rss() {
	meta, sf := g.meta, g.sf
	g.b.WriteString("# RSS - The RSS feed front matter (YAML).\n")
	g.optional("atom_link", sf.rss)
	g.field("category", meta.Category)
	g.rawField("docs", "https://validator.w3.org/feed/docs/rss2.html")
	g.field("generator", "Static Site Generator (SSG) (version 0.0.26)")
	g.optional("draft_engine", g.opts.Engine)
	g.optional("draft_model", g.opts.Model)
	g.optional("draft_version", g.opts.Version)
	g.optional("draft_review", g.opts.Review)
	g.field("item_description", meta.Description)
	g.optional("item_guid", sf.rss)
	g.optional("item_link", sf.rss)
	g.field("item_pub_date", g.rssDate)
	g.field("item_title", meta.Title)
	g.field("last_build_date", g.rssDate)
	g.optional("managing_editor", sf.author)
	g.field("pub_date", g.rssDate)
	g.field("ttl", "60")
	g.field("type", "article")
	g.optional("webmaster", g.site.Email)
	g.b.WriteString("\n")
}

// platforms is what Apple, Microsoft and Twitter read, and the excerpt.
func (g *generator) platforms() {
	meta, site, sf := g.meta, g.site, g.sf
	g.b.WriteString("# Apple - The Apple front matter (YAML).\n")
	g.field("apple_mobile_web_app_orientations", "portrait")
	g.field("apple_touch_icon_sizes", "192x192")
	g.field("apple-mobile-web-app-capable", "yes")
	g.field("apple-mobile-web-app-status-bar-inset", "black")
	g.field("apple-mobile-web-app-status-bar-style", "black-translucent")
	g.field("apple-mobile-web-app-title", meta.Title)
	g.field("apple-touch-fullscreen", "yes")
	g.b.WriteString("\n")

	g.b.WriteString("# MS Application - The MS Application front matter (YAML).\n\n")
	g.field("msapplication-navbutton-color", "0, 83, 191")
	g.b.WriteString("\n")

	g.b.WriteString("# Twitter Card - The Twitter Card front matter (YAML).\n\n")
	g.field("twitter_card", "summary_large_image")
	g.optional("twitter_creator", site.TwitterHandle)
	g.field("twitter_description", shorten(meta.Description, 200))
	g.optional("twitter_image", sf.logo)
	g.optional("twitter_image_alt", sf.twitterImageAlt)
	g.optional("twitter_site", site.TwitterHandle)
	g.field("twitter_title", meta.Title)
	g.optional("twitter_url", sf.url)
	g.b.WriteString("\n")

	g.field("excerpt", meta.Excerpt)
	g.b.WriteString("\n")
}

// humans is the humans.txt fields.
func (g *generator) humans() {
	site := g.site
	g.b.WriteString("# Humans.txt - The Humans.txt front matter (YAML).\n")
	g.optional("author_website", site.BaseURL)
	g.optional("author_twitter", site.TwitterHandle)
	g.optional("author_location", site.Location)
	g.field("thanks", "Thanks for reading!")
	g.field("site_last_updated", g.dateStr)
	g.field("site_standards", "HTML5, CSS3, RSS, Atom, JSON, XML, YAML, Markdown, TOML")
	g.field("site_components", "Kaishi, Kaishi Builder, Kaishi CLI, Kaishi Templates, Kaishi Themes")
	g.b.WriteString("\n")
}

// others keeps the existing fields draft has no place for: a site can need
// its own, and they are the user's edits like any other. A value that opens a
// YAML block is left out, as its lines were not read and the key alone would
// not parse.
func (g *generator) others() {
	var keys []string
	for k, v := range g.opts.Existing {
		if !g.written[k] && !opensBlock(v) {
			keys = append(keys, k)
		}
	}
	last := g.opts.Comments[""]
	if len(keys) == 0 && last == "" {
		return
	}
	if len(keys) > 0 {
		g.b.WriteString("# Your own fields\n")
	}
	slices.Sort(keys)
	for _, k := range keys {
		g.rawField(k, "")
	}
	g.b.WriteString(last + "\n")
}

// opensBlock reports a value that starts a block scalar and has none of it.
func opensBlock(v string) bool {
	return !strings.Contains(v, "\n") && (strings.HasPrefix(v, "|") || strings.HasPrefix(v, ">"))
}

// ProcessFile reads a Markdown file, generates adjacent frontmatter, and writes the body,
// adjacent frontmatter, and final combined files. The filename is the article's
// publishing identity: a YYYY-MM-DD prefix takes precedence over date and the
// remaining stem becomes the canonical slug, so regenerating never changes an
// article's permalink. Existing frontmatter — from the input itself or from the
// adjacent -frontmatter.yaml — is preserved field by field; only missing fields
// are generated from the body.
//
// The publisher identity comes from SiteFromEnv; ProcessFileWithSite takes
// one explicitly.
func ProcessFile(inputPath string, date time.Time) (bodyPath, frontmatterPath, finalPath string, err error) {
	return ProcessFileWithSite(inputPath, date, SiteFromEnv())
}

// ProcessFileWithSite is ProcessFile with the publisher identity given.
func ProcessFileWithSite(inputPath string, date time.Time, site Site) (bodyPath, frontmatterPath, finalPath string, err error) {
	bodyPath, frontmatterPath, finalPath, _, err = ProcessFileWithOptions(inputPath, date, Options{Site: &site})
	return bodyPath, frontmatterPath, finalPath, err
}

// ProcessFileWithOptions regenerates the body/yaml/final trio honouring
// opts.Profile and opts.RefreshCurated, returning any refreshed field diffs.
func ProcessFileWithOptions(inputPath string, date time.Time, opts Options) (bodyPath, frontmatterPath, finalPath string, changes []FieldChange, err error) {
	if err := ValidateProfile(opts.Profile); err != nil {
		return "", "", "", nil, err
	}
	ext := filepath.Ext(inputPath)
	if strings.EqualFold(ext, ".yaml") || strings.EqualFold(ext, ".yml") {
		return "", "", "", nil, fmt.Errorf("%s is a frontmatter file, not an article body", inputPath)
	}
	data, err := readCapped(inputPath, MaxArticleBytes)
	if err != nil {
		return "", "", "", nil, err
	}
	fmBlock, body := Split(string(data))
	body = strings.TrimSpace(body)
	if body == "" {
		return "", "", "", nil, fmt.Errorf("no article body found in %s", inputPath)
	}

	stem, bodyPath, frontmatterPath, finalPath := setPaths(inputPath)
	slug, date := identityFromStem(stem, date)
	existing, comments := existingFields(frontmatterPath, fmBlock)
	if normaliseProfile(opts.Profile) == ProfileNone && len(existing) > 0 {
		return "", "", "", nil, fmt.Errorf("%s has %d frontmatter field(s) and the %q profile would delete them: move them out of it and of %s first", stem, len(existing), ProfileNone, frontmatterPath)
	}
	genOpts := opts
	genOpts.Date = date
	genOpts.Slug = slug
	genOpts.Existing, genOpts.Comments = existing, comments
	fmYAML := GenerateWithOptions(body, genOpts)
	if opts.RefreshCurated {
		changes = diffRefreshedFields(existing, parseFields(fmYAML))
	}
	if err := writeSetFiles(bodyPath, frontmatterPath, finalPath, body, fmYAML); err != nil {
		return "", "", "", nil, err
	}
	return bodyPath, frontmatterPath, finalPath, changes, nil
}

func writeSetFiles(bodyPath, frontmatterPath, finalPath, body, fmYAML string) error {
	finalDoc := body + "\n"
	fmFileBytes := []byte("---\n---\n")
	if fmYAML != "" {
		finalDoc = Combine(fmYAML, body) + "\n"
		fmFileBytes = []byte(fmYAML + "\n")
	}
	set := map[string][]byte{
		bodyPath:        []byte(body + "\n"),
		frontmatterPath: fmFileBytes,
		finalPath:       []byte(finalDoc),
	}
	for p := range set {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
	}
	return atomicfile.WriteSet(set, 0o644)
}

// setPaths returns the article's stem, stripped of any -body, -final or
// -frontmatter suffix, and the paths of the three files in its set.
//
// Day-folder layout: when the input sits in a source/ or final/ directory,
// the three outputs route to the sibling source/, yaml/ and final/
// directories instead of piling up beside the input.
func setPaths(inputPath string) (stem, bodyPath, frontmatterPath, finalPath string) {
	base := filepath.Base(inputPath)
	stem = strings.TrimSuffix(base, filepath.Ext(base))
	for _, suffix := range []string{"-body", "-final", "-frontmatter"} {
		stem = strings.TrimSuffix(stem, suffix)
	}
	dir := filepath.Dir(inputPath)
	outSource, outYAML, outFinal := dir, dir, dir
	if name := filepath.Base(dir); name == "source" || name == "final" {
		parent := filepath.Dir(dir)
		outSource = filepath.Join(parent, "source")
		outYAML = filepath.Join(parent, "yaml")
		outFinal = filepath.Join(parent, "final")
	}
	return stem,
		filepath.Join(outSource, stem+"-body.md"),
		filepath.Join(outYAML, stem+"-frontmatter.yaml"),
		filepath.Join(outFinal, stem+"-final.md")
}

// identityFromStem reads the publishing date and slug from a set's stem. A
// YYYY-MM-DD prefix wins over date, and a zero date means now.
func identityFromStem(stem string, date time.Time) (string, time.Time) {
	slugSource := stem
	if m := datePrefixPat.FindStringSubmatch(stem); m != nil {
		if parsed, err := time.Parse("2006-01-02", m[1]); err == nil {
			date = parsed
		}
		slugSource = strings.TrimPrefix(stem, m[0])
	}
	if date.IsZero() {
		date = time.Now()
	}
	if slugSource == "" {
		return "", date
	}
	return Slugify(slugSource), date
}

// existingFields gathers the curated metadata that survives regeneration:
// the adjacent frontmatter file seeds it, and the input's own block
// overrides that.
func existingFields(frontmatterPath, fmBlock string) (existing, comments map[string]string) {
	existing, comments = make(map[string]string), make(map[string]string)
	adjacent, _ := os.ReadFile(frontmatterPath) // absent for a first run
	for _, block := range []string{string(adjacent), fmBlock} {
		fields, above := parseBlock(block)
		maps.Copy(existing, fields)
		for key, c := range above {
			if c != "" { // one with none keeps the other's
				comments[key] = c
			}
		}
	}
	return existing, comments
}
