# Migration guide

This page summarises breaking and behavioural changes across `draft` releases so
callers upgrading the CLI, Go packages or CI workflows can adjust deliberately.
For detailed provider, retry and reader notes since `0.0.59`, read
[Migrating to the next draft iteration](MIGRATING.md).

## Upgrading to 0.0.64

- **One-shot Claude isolation with `ANTHROPIC_API_KEY`.** When the `claude` CLI
  runs with `ANTHROPIC_API_KEY` set in its environment, `draft` now passes
  `--bare` alongside its tool-stripping flags so user plugins and workspace
  hooks stay unloaded. Keyless OAuth sessions keep the existing flag set.
- **Memory profiles (`--profile` / `DRAFT_PROFILE`).** Local runs now support
  named memory profiles (`tight`, `8gb`, `16gb`, `32gb`, `legacy`). None is on
  by default: without one the model is `qwen3.5:4b` with an 8,192 context, and
  `8gb` is the same model with a 4,096 floor. Pass `--profile legacy` to keep
  the previous `gemma3:4b` local default.
- **Stricter faithfulness and `draft check` inspection.** Validation now flags
  reversed numeric comparison directions, stance and security polarity
  inversions, relocated manner adverbs, and distinctive figures retold in seven
  or more sentences across three or more sections. `draft check` draws each
  page of a PDF with `pdftoppm` and raises `INJECTION` on words the page does
  not show: an error when they address a model, a warning otherwise. Without
  `pdftoppm` the report says the check was not made.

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
