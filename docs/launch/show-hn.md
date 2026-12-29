# Show HN: Draft, quote-verified Markdown from research PDFs (and `draft check`)

**Suggested title:**
Show HN: Draft - Quote-verified research drafts and offline manuscript checks

**Draft post body (for review before posting):**

Hi HN,

I built `draft` (<https://github.com/sebastienrousseau/draft>), a Go CLI and
library that turns research PDFs, LaTeX, HTML, EPUB and CSV/JSON result tables
into Markdown drafts under one hard rule: no claim reaches the writing prompt
unless its supporting quote occurs verbatim in the source section it came from.

When I tried summarising papers with small local models on an 8 GB laptop,
ungated summaries routinely inverted comparison directions, dropped limitations
or invented citations. `draft` splits reading from writing:

1. Source sections are datamarked and fenced as untrusted input. Every
   extracted claim carries a verbatim `source_quote` checked by deterministic
   normalized substring matching (`claims.Verify`) before any writer sees it.
   Arithmetic derivations are recomputed from table cells (`data.Verify`).
2. Online, `draft` drives whichever coding-agent CLI you already have signed in
   (Claude Code, GitHub Copilot, Codex, Gemini) inside an empty temporary
   sandbox with every tool, hook and MCP server disabled. Offline (`--offline`),
   it runs locally against Ollama (`qwen3.5:4b` under the `8gb` profile) with
   network access cut off and writes a quoting digest where every factual span
   is copied character-for-character from a verified quote.
3. Every output ships per-sentence attribution and a C2PA manifest
   (`draft --verify`), plus `draft check` for auditing manuscripts `draft` did
   not write (fabricated references against arXiv, Crossref, OpenAlex, BibTeX or
   Zotero; unsupported citations; data mismatches; and hidden-text prompt
   injections in PDFs).

What works and what does not:

- Quote verification proves a quote exists in the source and every number traces
  to a verified claim or recomputed derivation. It does not prove semantic
  entailment on its own; `--second-gate` and `--entailment local` add model and
  deterministic overstatement checks, and a human still reviews before
  publishing (`draft review --tui` / `draft --attest`).
- On our 30-list golden reference benchmark across IEEE, ACM, APA, Nature and
  NeurIPS formats, deterministic reference parsing reaches >= 95% field
  accuracy, and `draftbench` tracks fabrication, metadata and citation-support
  precision and recall on a 1,200-case external suite in CI.

It is dual-licensed `MIT OR Apache-2.0`, installs as a single static binary,
and needs no API key. Feedback on the verification model and failure modes we
missed is very welcome.
