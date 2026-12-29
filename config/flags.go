// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package config

// Flags holds the raw command-line values before they are merged into a Config.
type Flags struct {
	// Review says the run enhances an existing article (--review).
	Review        bool
	Engine        string
	ExtractEngine string
	WriteEngine   string
	Reader        string
	Style         string
	Skeleton      string
	Model         string
	Profile       string
	ContextLength int
	PredictLength int
	// DraftsDir and SourcesDir override where finished drafts are written and
	// where bare filenames are resolved from. Empty means the default.
	DraftsDir     string
	SourcesDir    string
	ForceNew      bool
	Merge         bool
	Resume        bool
	KeepArtifacts bool
	Experimental  bool
	StrictNumbers bool
	NoCache       bool
	NoPool        bool
	SecondGate    bool
	// ResolveRefs to Discover set ReferenceConfig (config/references.go).
	ResolveRefs        bool
	AllowUncheckedRefs bool
	Bib                string
	Zotero             string
	CheckCitations     bool
	Discover           int
	Offline            bool
	NoFallback         bool
	FrontmatterProfile string
	Refine             int
	Entailment         string
}
