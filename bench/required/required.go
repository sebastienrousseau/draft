// SPDX-FileCopyrightText: 2027 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package required scores how many essential works (baselines, datasets,
// metrics and methods built on) an article names (plan item P2.24).
package required

import (
	"fmt"
	"regexp"
	"strings"
)

// Category classifies a work that an article about a paper ought to name.
type Category string

// The four categories scored apart from other citations.
const (
	CategoryBaseline Category = "baseline"
	CategoryDataset  Category = "dataset"
	CategoryMetric   Category = "metric"
	CategoryMethod   Category = "method"
)

// Categories lists the four categories in table order.
var Categories = []Category{CategoryBaseline, CategoryDataset, CategoryMetric, CategoryMethod}

// Work is one baseline, dataset, metric or prior method a paper depends on.
type Work struct {
	Name     string   `json:"name"`
	Category Category `json:"category"`
	Aliases  []string `json:"aliases,omitempty"`
}

// Paper holds the human-curated required works for one source paper.
type Paper struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Works []Work `json:"works"`
}

// CategoryScore counts named and total works in one category.
type CategoryScore struct {
	Present int
	Total   int
}

// PaperResult is the required-works score for one article.
type PaperResult struct {
	ID         string
	Title      string
	Present    int
	Total      int
	Missing    []Work
	ByCategory map[Category]CategoryScore
}

// SuiteResult aggregates required-works scores across a set of papers.
type SuiteResult struct {
	Date    string
	Engine  string
	Papers  []PaperResult
	Present int
	Total   int
}

// ScoreArticle counts which works of paper appear in article.
func ScoreArticle(paper Paper, article string) PaperResult {
	res := PaperResult{
		ID:         paper.ID,
		Title:      paper.Title,
		Total:      len(paper.Works),
		ByCategory: map[Category]CategoryScore{},
	}
	for _, w := range paper.Works {
		cat := res.ByCategory[w.Category]
		cat.Total++
		if mentionsWork(article, w) {
			res.Present++
			cat.Present++
		} else {
			res.Missing = append(res.Missing, w)
		}
		res.ByCategory[w.Category] = cat
	}
	return res
}

// ScoreSuite scores every paper in papers against its matching article in
// articles. A missing article is an error rather than a silent zero.
func ScoreSuite(date, engineName string, papers []Paper, articles map[string]string) (SuiteResult, error) {
	out := SuiteResult{Date: date, Engine: engineName, Papers: make([]PaperResult, 0, len(papers))}
	for _, p := range papers {
		article, ok := articles[p.ID]
		if !ok {
			return SuiteResult{}, fmt.Errorf("required: missing article for paper %q", p.ID)
		}
		pr := ScoreArticle(p, article)
		out.Papers = append(out.Papers, pr)
		out.Present += pr.Present
		out.Total += pr.Total
	}
	return out, nil
}

// FormatMarkdownTable renders res as a Markdown table suitable for
// docs/BENCHMARKS.md.
func FormatMarkdownTable(res SuiteResult) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Measured %s with `%s`.\n\n", res.Date, res.Engine)
	b.WriteString("| Paper | Named | Baselines | Datasets | Metrics | Methods | Missing |\n")
	b.WriteString("| --- | --- | --- | --- | --- | --- | --- |\n")
	for _, p := range res.Papers {
		fmt.Fprintf(&b, "| %s | %d/%d | %s | %s | %s | %s | %s |\n",
			p.ID, p.Present, p.Total,
			ratio(p.ByCategory[CategoryBaseline]),
			ratio(p.ByCategory[CategoryDataset]),
			ratio(p.ByCategory[CategoryMetric]),
			ratio(p.ByCategory[CategoryMethod]),
			missingNames(p.Missing),
		)
	}
	fmt.Fprintf(&b, "| **Total** | **%d/%d** | | | | | |\n", res.Present, res.Total)
	return b.String()
}

func mentionsWork(article string, w Work) bool {
	if matchesTerm(article, w.Name) {
		return true
	}
	for _, alias := range w.Aliases {
		if matchesTerm(article, alias) {
			return true
		}
	}
	return false
}

func matchesTerm(article, term string) bool {
	term = strings.TrimSpace(term)
	if term == "" {
		return false
	}
	pat := regexp.MustCompile(`(?i)(?:^|[^\p{L}\p{N}])` + regexp.QuoteMeta(term) + `(?:$|[^\p{L}\p{N}])`)
	return pat.MatchString(article)
}

func ratio(s CategoryScore) string {
	if s.Total == 0 {
		return "-"
	}
	return fmt.Sprintf("%d/%d", s.Present, s.Total)
}

func missingNames(works []Work) string {
	if len(works) == 0 {
		return "none"
	}
	names := make([]string, len(works))
	for i, w := range works {
		names[i] = w.Name
	}
	return strings.Join(names, ", ")
}
