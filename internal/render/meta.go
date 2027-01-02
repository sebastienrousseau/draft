// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package render

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"time"

	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/frontmatter"
)

// MetaOf is what a PDF or DOCX says about the article body: what
// draft reads off it, who the configuration says publishes it, and which model
// wrote it. original is the address of the document it was made from, or "".
func MetaOf(cfg config.Config, original, body, engine, model string, created, modified time.Time) Meta {
	about, site, sum := frontmatter.ExtractMetadata(body), cfg.Site, sha256.Sum256([]byte(body))
	terms := site.CopyrightURL
	if terms == "" {
		terms = site.BaseURL
	}
	id := hex.EncodeToString(sum[:])
	return Meta{
		Lang: frontmatter.Language, Version: cfg.Version,
		Author: site.Name, AuthorTitle: site.AuthorTitle, Site: site.BaseURL, Original: original,
		Description: about.Description, Keywords: strings.Split(about.Keywords, ", "),
		Copyright: site.Copyright(created.Year()), CopyrightURL: terms,
		Created: created, Modified: modified, ArticleID: id,
		Custom: []Property{{Name: "ArticleSHA256", Value: id}, {Name: "Engine", Value: engine}, {Name: "Model", Value: model}, {Name: "Category", Value: about.Category}, {Name: "Disclosure", Value: site.Disclosure}},
	}
}
