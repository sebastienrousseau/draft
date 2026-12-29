// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package frontmatter

import (
	"fmt"
	"slices"
	"strings"
)

// Built-in frontmatter schema profiles (plan item P1.13).
const (
	ProfileJekyllReport = "jekyll-report"
	ProfileHugo         = "hugo"
	ProfileAstro        = "astro"
	ProfileGhost        = "ghost"
	ProfileNone         = "none"
)

var validProfiles = []string{
	ProfileJekyllReport,
	ProfileHugo,
	ProfileAstro,
	ProfileGhost,
	ProfileNone,
}

// ValidateProfile returns nil when name is empty or names a supported
// frontmatter profile.
func ValidateProfile(name string) error {
	clean := strings.ToLower(strings.TrimSpace(name))
	if clean == "" || slices.Contains(validProfiles, clean) {
		return nil
	}
	return fmt.Errorf("unknown frontmatter profile %q (want %s)", name, strings.Join(validProfiles, ", "))
}

func normaliseProfile(name string) string {
	clean := strings.ToLower(strings.TrimSpace(name))
	if clean == "" {
		return ProfileJekyllReport
	}
	return clean
}

// FieldChange describes one body-derived frontmatter field updated by
// --refresh-curated.
type FieldChange struct {
	Key    string
	Before string
	After  string
}

var curatedBodyKeys = []string{
	"title", "subtitle", "seo_title", "item_title", "twitter_title",
	"apple-mobile-web-app-title", "description", "item_description",
	"twitter_description", "excerpt", "summary", "custom_excerpt",
	"meta_title", "meta_description",
}

func diffRefreshedFields(before, after map[string]string) []FieldChange {
	var changes []FieldChange
	for _, k := range curatedBodyKeys {
		oldVal, had := before[k]
		newVal, has := after[k]
		if had && has && oldVal != newVal {
			changes = append(changes, FieldChange{Key: k, Before: oldVal, After: newVal})
		}
	}
	return changes
}

func (g *generator) hugo() {
	iso := g.date.UTC().Format("2006-01-02T15:04:05Z")
	g.field("title", g.meta.Title)
	if _, ok := g.opts.Existing["subtitle"]; ok || g.meta.Subtitle != "" {
		g.field("subtitle", g.meta.Subtitle)
	}
	g.field("date", iso)
	g.field("lastmod", iso)
	g.rawField("draft", "false")
	g.field("slug", g.meta.Slug)
	g.field("description", g.meta.Description)
	g.field("summary", g.meta.Excerpt)
	g.optional("author", g.sf.author)
	g.rawField("categories", yamlInlineList([]string{g.meta.Category}))
	g.rawField("tags", yamlInlineList(splitCSV(g.meta.Tags)))
	g.draftFields()
	g.b.WriteString("\n")
}

func (g *generator) astro() {
	g.field("title", g.meta.Title)
	if _, ok := g.opts.Existing["subtitle"]; ok || g.meta.Subtitle != "" {
		g.field("subtitle", g.meta.Subtitle)
	}
	g.field("description", g.meta.Description)
	g.field("pubDate", g.dateStr)
	g.field("updatedDate", g.dateStr)
	g.field("slug", g.meta.Slug)
	g.optional("author", g.sf.author)
	g.optional("heroImage", g.sf.banner)
	g.field("category", g.meta.Category)
	g.rawField("tags", yamlInlineList(splitCSV(g.meta.Tags)))
	g.draftFields()
	g.b.WriteString("\n")
}

func (g *generator) ghost() {
	iso := g.date.UTC().Format("2006-01-02T15:04:05Z")
	g.field("title", g.meta.Title)
	g.field("slug", g.meta.Slug)
	g.field("custom_excerpt", g.meta.Excerpt)
	g.field("meta_title", g.meta.Title)
	g.field("meta_description", g.meta.Description)
	g.field("published_at", iso)
	g.field("updated_at", iso)
	g.optional("authors", g.sf.author)
	g.optional("feature_image", g.sf.banner)
	g.optional("canonical_url", g.sf.url)
	g.rawField("tags", yamlInlineList(splitCSV(g.meta.Tags)))
	g.draftFields()
	g.b.WriteString("\n")
}

func (g *generator) draftFields() {
	g.optional("draft_engine", g.opts.Engine)
	g.optional("draft_model", g.opts.Model)
	g.optional("draft_version", g.opts.Version)
	g.optional("draft_review", g.opts.Review)
}

// rawField writes one field and the comments above it, keeping an existing
// value as it was written.
func (g *generator) rawField(key, rawYAML string) {
	g.written[key] = true
	g.b.WriteString(g.opts.Comments[key])
	if v, ok := g.opts.Existing[key]; ok && !g.refreshes(key, rawYAML) {
		rawYAML = v
	}
	if rawYAML != "" && !strings.HasPrefix(rawYAML, "\n") {
		rawYAML = " " + rawYAML
	}
	g.b.WriteString(key + ":" + rawYAML + "\n")
}

// refreshes reports a curated field --refresh-curated writes again, which it
// does only from a body that has something to say in it.
func (g *generator) refreshes(key, rawYAML string) bool {
	return g.opts.RefreshCurated && rawYAML != "" && rawYAML != `""` && slices.Contains(curatedBodyKeys, key)
}

func splitCSV(csv string) []string {
	var out []string
	for _, part := range strings.Split(csv, ",") {
		if t := strings.TrimSpace(part); t != "" {
			out = append(out, t)
		}
	}
	return out
}

func yamlInlineList(items []string) string {
	if len(items) == 0 {
		return "[]"
	}
	quoted := make([]string, len(items))
	for i, it := range items {
		quoted[i] = quoteYAML(it)
	}
	return "[" + strings.Join(quoted, ", ") + "]"
}
