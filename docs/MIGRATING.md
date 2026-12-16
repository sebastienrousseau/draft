# Migrating to the next draft iteration

This guide covers the unreleased changes after **0.0.59**. It describes the
current release branch, not an available tagged release. The supported
released version remains the latest published version.

## Selecting a provider

An explicitly selected session provider must be installed. Previously a missing
CLI could fall through to another engine; now startup exits with code 2 and
names the missing binary. Check the executable on the same `PATH` used by the
job. Install or sign in to the provider you intended to use, or select an
installed engine explicitly. `--doctor` remains available for diagnosis.

Scripts that intentionally allow provider selection should use automatic
selection rather than name a missing provider. A remote Ollama host or an
`api:` engine does not require a local session-provider executable.

`--no-fallback` stops at the first engine failure. Use it when a job must use
one provider and treat any provider failure as a failed job. Otherwise the
existing chain can move to its next eligible engine.

## Handling provider failures

Structured Claude authentication, rate-limit and overload failures now reach
the engine chain even when the CLI process exits unsuccessfully. ACP
authentication-required responses are classified separately from transport
failures. Authentication failures require sign-in; waiting does not repair
them. Rate limits and temporary overload retain the chain's bounded retry
behaviour. Unknown codes and free text remain unclassified.

Go callers should inspect typed errors through `errors.Is`, `errors.As` and
`engine.Classify`, rather than matching the displayed error text. See
[ADR 0021](adr/0021-classify-engine-failures.md) for the routing contract and
[engine][engine-api] for the public API.

## Writing retries and article verification

A retry now receives the failed article, its validation errors and a request
for the smallest correction. The same grounding, citation and length checks
still apply. Citation feedback names the affected sentence and offers only
markers carried by that sentence's verified claims. It does not add evidence.

Model output may change because the retry prompt changed. Do not compare
article prose byte for byte across versions. Continue verifying published
sets with `--verify`; upgrading does not attest a person's edits or silently
convert an unsigned set into a signed one. No ledger or article-set migration
is required by these changes.

## Reader provenance

New manifests record readers that actually supplied source text. Plain text,
Markdown and other native formats report `native`; native macOS DOCX reading
reports `textutil`. Mixed jobs list reader names in sorted, comma-separated
order, for example `native,olmocr,pdftotext`.

`reader_model` records the requested OCR model only when its reading supplies
text, including a cached reading. An automatic PDF run that uses only the text
layer no longer claims to have used a vision model. A page that falls back to
its text layer reports `pdftotext`. If no reading was observed, reader fields
are omitted rather than inferred from configuration. These values identify the
requested model, not an independently verified model-weight digest.

Consumers that assumed `reader` always equalled `--reader` must accept the
observed names and mixed-reader lists. Existing saved manifests and signatures
are not rewritten; native verification continues to check their original
bytes.

## Measuring citation checks

The new `draftbench` developer tool measures fabricated works, reference errors
and contextual support separately. Read [the measurement protocol](draftbench.md)
and [the dated results](evidence/2026-12-15-draftbench.md) before interpreting a
score. The initial outside run is an 80-case diagnostic slice, and native
fabrication recall is zero on its four positives. A green regression comparison
means the measured baseline did not regress; it does not establish adequate
accuracy for a publishing decision.

## Validating an upgrade

Run `--doctor` in the job's environment before drafting, exercise the intended
provider selection, and verify an existing article set. For a source checkout,
run the repository gates in [Development](../DEVELOPMENT.md). `make check` now
also verifies the recorded native performance table. `make perf-table`
regenerates it from retained observations; `make perf-record` takes new
measurements and changes their recorded source and machine context.

[engine-api]: https://github.com/sebastienrousseau/draft/blob/a2521c6e6f3ac34a7bfc9c9c4afaf3cd0e11f581/engine/README.md
