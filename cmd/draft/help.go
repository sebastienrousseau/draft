// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import "github.com/sebastienrousseau/draft/internal/pdf"

// helpSections are the prose sections of --help after the flags, one entry
// per printed line. The ENVIRONMENT list is checked against every variable
// config reads by TestEveryConfigVariableIsDocumented.
var helpSections = []struct {
	title string
	lines []string
}{
	{"ENVIRONMENT", []string{
		"DRAFT_ENGINE, DRAFT_EXTRACT_ENGINE, DRAFT_WRITE_ENGINE, DRAFT_EDIT_ENGINE,",
		"DRAFT_READER, DRAFT_STYLE, DRAFT_MODEL_SESSION, DRAFT_MODEL, DRAFT_WRITE_MODEL,",
		"DRAFT_EXTRACT_MODEL, DRAFT_EDIT_MODEL, DRAFT_NUM_CTX, DRAFT_NUM_PREDICT,",
		"DRAFT_WRITE_RETRIES, DRAFT_MAX_CONTINUE, DRAFT_EXTRACT_CONCURRENCY,",
		"DRAFT_CALL_TIMEOUT, DRAFT_EXPERIMENTAL, DRAFT_STRICT_NUMBERS, DRAFT_SECOND_GATE,",
		"DRAFT_STRUCTURED_OUTPUT, DRAFT_SENTENCE_PICKS, DRAFT_RESOLVE_REFS,",
		"DRAFT_CROSSREF_MAILTO,",
		"DRAFT_ZOTERO, DRAFT_CHECK_CITATIONS, DRAFT_SKELETON,",
		"SEMANTIC_SCHOLAR_API_KEY, OPENALEX_API_KEY,",
		"DRAFT_DRAFTS_DIR, DRAFT_SOURCES_DIR, DRAFT_CACHE_DIR, DRAFT_NO_CACHE, DRAFT_NO_POOL,",
		"DRAFT_CONFIG, DRAFT_NO_CONFIG, DRAFT_C2PA_CERT, DRAFT_C2PA_KEY, DRAFT_C2PA_ALG,",
		"DRAFT_SITE_* (publisher identity), DRAFT_SHOW_LOGO=0, OLLAMA_HOST,",
		"DRAFT_OCR_URL, DRAFT_OCR_MODEL, DRAFT_OFFLINE, DRAFT_WRITE_MODE,",
		"DRAFT_LOCAL_URL, DRAFT_LOCAL_MODEL, DRAFT_MEMORY_BUDGET, DRAFT_MEMORY_PROCESS,",
		"DRAFT_PROFILE, DRAFT_FRONTMATTER_PROFILE, DRAFT_REFINE, DRAFT_ENTAILMENT",
	}},
	{"CONFIG", []string{
		"~/.config/draft/config.toml (user), or a draft.toml (project) once trusted with",
		"--trust-config, sets defaults. Environment variables and flags override it.",
	}},
	{"OUTPUT", []string{
		"Each draft is saved as a set under ~/Drop/Drafts/YYYY-MM-DD/:",
		"source/<stem>-body.md, yaml/<stem>-frontmatter.yaml, final/<stem>-final.md,",
		"and final/<stem>-final.pdf, or the files --format names (.html, .docx, none).",
		"Scratch files are removed unless --keep-artifacts.",
	}},
}

// helpLines returns the lines of the help section titled title, so the
// manpage prints the same list --help does rather than a copy of it.
func helpLines(title string) []string {
	for _, s := range helpSections {
		if s.title == title {
			return s.lines
		}
	}
	return nil
}

// flagHelp is the flag reference: the single table the help text renders and
// the shell completions are derived from.
//
// completionFlags used to be a second hand-maintained list whose comment
// claimed it was derived from this one. It was not — it had silently fallen
// four flags behind, which is exactly the drift that comment promised could
// not happen. Deriving it removes the possibility rather than the claim.
var flagHelp = [][2]string{
	{"--engine <mode>", "auto (default), ollama, rules (quotes a paper's abstract, no model), or a provider name"},
	{"--extract-engine <m>", "backend for claim extraction (default: --engine)"},
	{"--write-engine <m>", "backend for writing (default: --engine)"},
	{"--reader <name>", "document reader: " + pdf.ReaderList()},
	{"--style <file>", "JSON house-style file: word band, banned vocabulary, language variant"},
	{"--model <name>", "session-provider model override (e.g. opus)"},
	{"--profile <name>", "local memory profile: tight, 8gb, 16gb, 32gb or legacy"},
	{"--experimental", "let auto mode use experimental providers"},
	{"--strict-numbers", "fail on a number found in no verified claim"},
	{"--second-gate", "semantic second pass: drop claims a local model finds unsupported"},
	{"--entailment <mode>", "warn where a claim, or a sentence of the article, contradicts its evidence: local or none"},
	{"--refine <n>", "run up to n (max 4) gated critique-and-edit rounds"},
	{"--resolve-refs", "check cited references with arXiv, Crossref and OpenAlex, so the article can cite them"},
	{"--no-fallback", "stop at the first engine's failure; never fall back"},
	{"--offline", "no network: Ollama on loopback, every helper sandboxed; refuses anything else"},
	{"--allow-unchecked-refs", "let the article cite references that could not be checked"},
	{"--skeleton <name>", "article shape: article, landscape, related-work, brief, explainer, digest, or a .json file"},
	{"--bib <file>", "BibTeX file you vouch for; resolves its references offline"},
	{"--zotero <dir>", "Zotero data folder; its library resolves references offline"},
	{"--check-citations", "check each cited work says what the citing claim says"},
	{"--format <list>", "also write pdf (default), html, docx and/or latex, each bound to the manifest, or none"},
	{"--venue <name>", "with --format latex: generic, arxiv, iclr2026, neurips2026, cvpr2026, acl2026 or ieee-conf"},
	{"--anonymous", "with --format latex: omit author and affiliation for double-blind submission"},
	{"--discover <n>", "also read up to n works it cites, or that cite it, through their verified claims"},
	{"--no-cache", "re-extract instead of reusing cached claims"},
	{"--no-pool", "use only this run's claims, not earlier runs' (offline or online)"},
	{"--stats", "summarise runs' cost and time per engine from --json records"},
	{"--clear-cache", "delete every cached claim extraction and exit"},
	{"--num-ctx <n>", "least Ollama context (default 8192); a call that needs more gets it"},
	{"--num-predict <n>", "Ollama max output tokens (default 6000)"},
	{"--out <dir>", "directory to write drafts into"},
	{"--sources-dir <dir>", "directory bare filenames resolve against"},
	{"--force-new", "accepted for old scripts, no effect: a second article of the day is saved as \"-2\""},
	{"--merge", "combine all sources into one draft"},
	{"--budget <time>", "with --print or --json: stop between two model calls after this long, e.g. 20m"},
	{"--min-battery <pct>", "with --print or --json: pause between model calls when battery on DC falls below pct"},
	{"--resume", "carry on from an earlier attempt: its verified ledger and finished writing steps"},
	{"--review <draft.md>", "enhance an existing draft with surgical edits"},
	{"--frontmatter <file>", "regenerate frontmatter and the final article"},
	{"--frontmatter-profile <p>", "frontmatter schema: jekyll-report (default), hugo, astro, ghost or none"},
	{"--refresh-curated", "with --frontmatter: regenerate title, subtitle, description and excerpt"},
	{"--verify <path>", "check an article or directory of sets against provenance, and exit"},
	{"--report <kind>", "with --verify: emit a provenance inventory: art50 (CSV, or HTML with --format html)"},
	{"-v, --verbose", "with --verify <dir>: print each set's full verification report"},
	{"--require-signature", "with --verify: fail a set with no valid signed credential"},
	{"--require-reviews <roles>", "with --verify: fail unless this text was reviewed in each role (editor,legal)"},
	{"--trust-list <file>", "with --verify: fail a credential that does not chain to a root in this PEM file"},
	{"--seo <file>...", "check final articles against Google Search guidance, and exit"},
	{"--attest <file>", "record a human review of an article as it stands, and exit"},
	{"--reviewed-by <id>", "with --attest: who takes editorial responsibility"},
	{"--role <role>", "with --attest: the role the reviewer answers for (editor, legal)"},
	{"--decisions <file>", "with --attest: apply decisions saved from draft review --html"},
	{"--combine <file>", "alias for --frontmatter"},
	{"--keep-artifacts", "keep prompt/ledger files beside a successful draft"},
	{"--print", "run without the TUI; print draft paths to stdout"},
	{"--json", "machine-readable output: one JSON object per job, a verification record with --verify, or one object per article with --seo"},
	{"--dry-run", "report what a run would do, without calling a model"},
	{"--doctor", "check that this machine can run draft, and exit"},
	{"--trust-config", "trust ./draft.toml as it now stands, and exit"},
	{"--completion <sh>", "print a completion script: bash, zsh, or fish"},
	{"--version", "print version and exit"},
	{"-h, --help", "show this help"},
}
