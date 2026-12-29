# Migration guide

This page summarises breaking and behavioural changes across `draft` releases so
callers upgrading the CLI, Go packages or CI workflows can adjust deliberately.
For detailed provider, retry and reader notes since `0.0.59`, read
[Migrating to the next draft iteration](MIGRATING.md).

## Upgrading to 0.0.64

- **ACP-first automatic provider selection (`--engine auto`).** Automatic
  selection now prefers verified Agent Client Protocol (ACP) adapters
  (`claude-acp` when `claude-agent-acp` or `claude-code-acp` is on `PATH`, then
  `copilot`) ahead of one-shot session CLIs (`claude`, `codex`, `agy`). Pin a
  specific engine with `--engine claude` or `DRAFT_ENGINE=claude` when a
  workflow expects a fixed binary.
- **One-shot Claude isolation with `ANTHROPIC_API_KEY`.** When the `claude` CLI
  runs with `ANTHROPIC_API_KEY` set in its environment, `draft` now passes
  `--bare` alongside its tool-stripping flags so user plugins and workspace
  hooks stay unloaded. Keyless OAuth sessions keep the existing flag set.
- **Memory profiles (`--profile` / `DRAFT_PROFILE`).** Local runs now support
  named memory profiles (`tight`, `8gb`, `16gb`, `32gb`, `legacy`), defaulting
  to `8gb` (`qwen3.5:4b`, 4,096 context floor). Pass `--profile legacy` to keep
  the previous `gemma3:4b` local default.
- **Stricter faithfulness and `draft check` inspection.** Validation now flags
  reversed numeric comparison directions, stance and security polarity
  inversions, relocated manner adverbs, and distinctive figures retold five or
  more times across three or more sections. When Docling is installed,
  `draft check` compares `pdftotext` and layout extraction on PDFs carrying
  invisible-ink operators and raises `INJECTION` on hidden instructions.

## Upgrading from 0.0.58 and earlier

- **Explicit providers must exist on `PATH`.** Naming a missing session CLI exits
  with status `2` at start-up instead of falling through silently; use
  `--engine auto` when fallback across installed providers is intended.
- **Observed reader provenance.** `com.draftlib.grounding` records the readers
  that actually supplied source text (`pdftotext`, `docling`, `olmocr`,
  `textutil`, `native`) rather than echoing `--reader` verbatim.
- **Offline enforcement (`--offline`).** Since `0.0.61`, `--offline` enforces a
  loopback-only Ollama host, sandboxes document helpers without network access,
  and defaults to the quoting `digest` skeleton unless `--skeleton` is set.
