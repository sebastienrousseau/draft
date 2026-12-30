# Architecture

How `draft` fits together, for people changing it. The README explains what it
does; this explains why the pieces are shaped the way they are, and which
invariants a change must not break.

## Contents

- [The one-paragraph version](#the-one-paragraph-version)
- [Package graph](#package-graph)
- [The pipeline, phase by phase](#the-pipeline-phase-by-phase)
- [Invariants](#invariants)
- [The two seams](#the-two-seams)
- [Where a change usually goes](#where-a-change-usually-goes)

## The one-paragraph version

A source document is turned into plain text, split into bounded sections, and
each section is sent to a model that returns candidate claims. A claim survives
only if its quote is a verbatim substring of the section it came from. The
surviving claims (and nothing else) are the facts a second model call is
allowed to use when it writes the article. The result is checked against house
rules and against the ledger before it is saved.

The order matters: **verification happens before writing, not after.** A model
that never sees an unverified fact cannot repeat one. `--review` is held to the
same rule: its editor sees the ledger and the draft, never the section text,
because an edit may correct a fact.

## Package graph

```text
cmd/draft ──────────► pipeline ──────► engine ──► (agent CLI | Ollama)
   │                     │  │  │
   │                     │  │  └────► prompt ───► rules
   │                     │  └───────► claims ──► rules
   │                     ├──────────► validate ► claims, rules
   │                     ├──────────► frontmatter
   │                     └──────────► internal/{pdf,extractcache,mdspan,runes,atomicfile}
   └───────────────────► internal/tui, internal/brand, config
```

| Package                 | Responsibility                                                              | Depends on            |
| ----------------------- | --------------------------------------------------------------------------- | --------------------- |
| `cmd/draft`             | Flag parsing, job planning, headless/JSON/TUI dispatch, `--doctor`          | everything            |
| `config`                | Resolve flags > environment > defaults; clamp and report                    | n/a                   |
| `engine`                | One interface over agent CLIs and Ollama; provider registry; failover chain | `config`              |
| `prompt`                | Build the extraction, writing, continuation and review prompts              | `rules`               |
| `claims`                | Parse, **verify**, de-duplicate and render the claim ledger                 | `rules`               |
| `validate`              | House rules and faithfulness checks on a finished draft                     | `claims`, `rules`     |
| `rules`                 | The house vocabulary, length band, claim types, metric groups               | n/a                   |
| `frontmatter`           | Split, generate and recombine YAML frontmatter                              | n/a                   |
| `pipeline`              | Orchestrate a job; emit progress events                                     | all of the above      |
| `internal/pdf`          | Extract text and split it into bounded sections                             | `data`                |
| `data`                  | Read CSV, TSV and JSON results as tables; recompute derived numbers         | n/a                   |
| `internal/fetch`        | Download a source named by URL, arXiv ID or DOI, from public HTTPS only     | `internal/pdf`        |
| `internal/mcp`          | Serve tools over MCP 2026-07-28 and 2025-11-25, on stdio or loopback HTTP   | n/a                   |
| `internal/extractcache` | Content-addressed reuse of extraction output                                | `internal/atomicfile` |
| `internal/journal`      | A run's finished writing steps, answered again under `--resume`             | none                  |
| `internal/picks`        | Numbers a section's sentences, and copies those a model picked              | none                  |
| `internal/contrast`     | Tells whether one sentence reverses or overstates another                   | n/a                   |
| `internal/mdspan`       | Locate code and quoted spans that must not be rewritten                     | n/a                   |
| `internal/planted`      | Recognises text addressed to a model reading a document                     | n/a                   |
| `internal/runes`        | UTF-8-safe cut points                                                       | n/a                   |
| `internal/atomicfile`   | Write-and-rename, so a crash cannot truncate a draft                        | n/a                   |
| `internal/render`       | Model the article; write it as HTML, DOCX or PDF, claims attached           | `provenance`          |
| `internal/sandbox`      | Start helper processes with no network for `--offline`                      | n/a                   |
| `internal/tui`          | The Bubble Tea dashboard                                                    | `pipeline`, `engine`  |

`rules` has no dependencies on purpose: it is the vocabulary both the prompt
and the validator read, so the model is asked for the same thing it is judged
against. When they disagree, a draft fails a rule it was never told about.

## The pipeline, phase by phase

`pipeline.Runner.run` walks five phases, reporting each on the event channel.
The phases live in files named for them: `grounding.go` (read, section, extract,
verify), `composing.go` (write, continue, validate), `saving.go` (the day-folder
set and its provenance) and `enginechain.go` (the routing and fallback), so the
Runner's orchestration in `pipeline.go` reads as the sequence of phases rather
than their internals.

| # | Phase             | What happens                                                                       | Cost                           |
| - | ----------------- | ---------------------------------------------------------------------------------- | ------------------------------ |
| 0 | Resolve           | Sources to absolute paths                                                          | negligible                     |
| 1 | Read and section  | `pdftotext`, normalise, keep the reference list apart, split at ≤4,500 chars       | ~0.25 s                        |
| 2 | Extract claims    | One model call per section; each result parsed and **verified**; cached by content | **80–95% of wall clock**       |
| 3 | Write             | One model call with the compact ledger; continue past length limits                | the single most expensive call |
| 4 | Validate and save | House rules, faithfulness, deterministic repair, retry, day-folder set             | ~10 ms                         |

Two details that are easy to miss:

- **The write budget scales with the ledger.** `writeBudget(len(records))` sizes
  the target length to the amount of grounded material, because asking for 3,000
  words from six claims produces padding, and padding is what trips the
  faithfulness checks into an expensive retry.
- **Repair before regeneration.** A rule violation used to cost a full rewrite.
  Banned vocabulary and near-duplicate paragraphs are now fixed deterministically
  first; only grounding failures escalate to another model call.

## Invariants

Break one of these and the product stops being what it claims to be. Each is
pinned by a test.

1. **A claim's quote occurs verbatim in its source section.** After
   normalisation (case, whitespace, smart quotes) and never through a
   replacement character. `claims.Verify`, mutation-tested at 100% efficacy.
2. **Every number in a claim also appears in its quote.** Otherwise a model can
   attach a real quote to an invented figure.
3. **A cached or resumed ledger is re-verified, never trusted.** Reuse can only
   ever produce *fewer* claims, never an ungrounded one.
4. **Nothing rewrites text inside a quotation.** The house-vocabulary repair
   runs only outside code and quoted spans (`internal/mdspan`); rewriting there
   would attribute words to a source that never wrote them. A quoted span is
   one in double or single quotes, straight or curly, or guillemets, up to a
   paragraph break; an apostrophe opens none. The same spans are checked
   against the verified source quotes (`validate`), so the writer cannot
   quote words no source wrote without a warning, and a `--review` edit that
   adds such a quotation is rejected.
5. **Untrusted text is fenced and never granted tools.** Source documents reach
   an agent in a nonce-delimited block, in an empty working directory, with no
   tool-granting flags. The extraction prompt also datamarks the source, and
   the marks are removed before the quote is checked
   ([ADR 0022](adr/0022-datamark-the-extraction-source.md)).
   A quote found only in sentences addressed to a model is refused
   (`claims.Verify`, `internal/planted`). `TestEveryInjectionCaseCanBeMeasured`,
   `TestVerifyRefusesAQuoteFromAnInstruction`. A claim that disagrees with
   its quote about "not" is refused. `TestAClaimMustAgreeWithItsQuoteAboutNot`.
6. **A draft is written as a set or not at all.** Body, frontmatter and final
   document share a stem claimed with `O_EXCL`, so the three can never desync.
   All three are staged and flushed before any is renamed into place, and a
   failed save removes the whole set, claim included.
   `TestFailedSaveLeavesNoPartialSet`.
7. **An article cites only what a verified quote cites and a lookup
   resolved.** The writer is given each claim's citable markers and may cite
   nothing else; the reference list is written from the resolved records,
   never by the model. A reference looked up and not found never becomes
   citable ([ADR 0013](adr/0013-references-as-verified-records.md)). With
   `--check-citations`, a citation is recorded as supported only when a
   quote from the cited work verifies for its claim
   ([ADR 0014](adr/0014-citations-held-to-a-quote-from-the-cited-work.md)).
   `TestANotFoundReferenceIsNeverCitable`,
   `TestAMarkerTheWriterWasNotGivenIsRewritten`,
   `TestDecideSupportsOnlyAQuoteThatVerifies`.

What the invariants do not cover, on purpose: none of them checks that a
claim *means* what its quote says. Invariant 1 is about wording, so a real
quote attached to a claim that overstates or reverses it, or a quote that is
misleading out of context, passes. The semantic second gate
([ADR 0009](adr/0009-optional-semantic-second-gate.md)) is the only check on
meaning, and it is opt-in and fails open, so it narrows this gap without
closing it. This is a residual risk, recorded in
[SECURITY.md](../SECURITY.md#security-design); a person reviewing the draft
against the paper is the control for it.

## The two seams

Almost every extension goes through one of these.

**`engine.Engine`**: two methods, `Name()` and `Generate()`. A new backend
implements them and nothing else changes: the pipeline, the prompts and the
validation are identical whichever backend runs. `engine.Chain` orders backends
and fails over between them; the cursor is sticky so a dead provider is not
retried per paper, and half-open so a blip does not demote a whole queue. A
refusal (`engine.ErrRefused`, the model declining a prompt) is a verdict on
the text, not the backend, and never moves the cursor: the declined prompt is
offered to the engines behind the cursor, and a section nobody will answer is
recorded as having no claims. Other failures are routed by
`engine.Classify` ([ADR 0021](adr/0021-classify-engine-failures.md)): an
HTTP backend's 429 or gateway error is retried once before the chain moves,
and one the user is not signed in to, or a local model that was never
pulled, is never returned to. Providers are
either one-shot CLI invocations (`engine.Session`) or Agent Client Protocol
agents (`engine.ACP`, one process per run, one session per call); see
[ADR 0006](adr/0006-agent-client-protocol-transport.md).

**`pdf.ExtractWith`**: the document reader seam. `pdftotext` is the default
and `docling` the fidelity option; both feed the same sectioner, so the rest
of the pipeline never learns which one ran. See
[ADR 0007](adr/0007-pluggable-document-reader.md).

**`provenance`** (after the fact, from text alone): stable claim identifiers,
a per-sentence attribution with byte offsets, and a C2PA manifest definition
binding article, ledger, sources and backend. Evidence a reader can recompute,
not a signature. See [ADR 0008](adr/0008-sentence-attribution-c2pa.md).

**`pipeline.Event`**: a sum type on a channel. The TUI, the `--print` runner
and the `--json` runner are three consumers of the same stream, which is why
the pipeline has no idea a terminal exists. `TokenEvent` is dropped under
backpressure; every other event blocks, because losing a terminal event would
strand a caller waiting for an outcome that never comes.

## Where a change usually goes

| To change…                          | Edit                                                 |
| ----------------------------------- | ---------------------------------------------------- |
| What the model is asked for         | `prompt/`, and the matching rule in `rules/`         |
| What counts as a valid claim        | `claims/verify`: expect to update the mutation tests |
| What blocks a save                  | `validate/`                                          |
| The house vocabulary or length band | `rules/` only; both prompt and validator read it     |
| Support for another agent CLI       | `engine.Register`, or the `defaultProviders` table   |
| Another source format               | `internal/pdf.Extract`                               |
| Anything about ordering or failover | `pipeline/`                                          |

See [`docs/adr/`](adr/) for the decisions behind the shape, and
[`docs/SPEC-routing-and-resume.md`](SPEC-routing-and-resume.md) for the routing
and resume design, including an option deliberately not taken.
