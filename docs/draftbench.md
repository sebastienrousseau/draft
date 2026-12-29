# Draft Check measurements

P2.1 now has a native runner, reviewed source catalogue, bounded input cache,
separate citation tasks and a two-percentage-point regression comparison.
The [first external results](evidence/2026-12-15-draftbench.md) and native
baseline are recorded, including their shortfalls. An unavailable service fails
a campaign instead of publishing an incomplete population as a score.

## What is measured

`cmd/draftbench` materialises pinned inputs, then calls the product reference
checker or support quote verifier. Predictor inputs contain only citation text,
or a claim and its supplied context. Original references, correction metadata,
seed identifiers and gold labels never reach prediction code.

The tasks have different gold:

| Task              | Positive gold                                   | Product finding                                                         |
| ----------------- | ----------------------------------------------- | ----------------------------------------------------------------------- |
| `fabrication`     | The cited work does not exist                   | `REF-FABRICATED`                                                        |
| `reference_error` | The reference contains an error                 | `REF-FABRICATED`, `REF-MISMATCH`, `REF-DETAILS` or `REF-NOT-IN-JOURNAL` |
| `support`         | The supplied context does not support the claim | Rejection by the product support verifier                               |

A metadata error is not proof that a work was invented. Binary support sets do
not establish whether an unsupported claim is extrapolatory or contradictory.
Those distinctions remain visible in source strata when gold provides them.

The default `verbatim` backend proposes the claim itself as a quote. This
measures the lexical verifier, not an LLM's semantic accuracy. An explicit
engine, such as `codex`, uses the product's fenced support prompt and cannot
fall back to another engine. The full dataset-supplied context is passed to the
verifier; it is not represented as a complete scholarly publication.

## Reviewed sources and attribution

The [source catalogue][source-catalogue] records immutable revisions,
whole-resource SHA-256 digests, permission documents, attribution and scope.
Both permission and data bytes are verified before adaptation. External text
stays in a local cache; committed cases contain URLs, selectors, labels and
hashes. No outside source code is installed or executed.

| Source                                                                                                                                    | Permission and intended scope                                      | Eligible cases before sampling               |
| ----------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------ | -------------------------------------------- |
| [CiteMe v1](https://huggingface.co/datasets/danielnichiata/citation-verification-benchmark/tree/abd9fa77ce2e7a244c311d2fc910276c9ba37340) | CC BY 4.0; explicit existence and corruption labels                | 340 references in each of two citation tasks |
| [CiteCheck 2026](https://github.com/FirstPrinciplesLabs/citecheck/tree/9129243c7b7b14a692013fb0b44c211dd9f31f9d)                          | MIT, dataset scope stated in `dataset/SCHEMA.md`; reference errors | 982                                          |
| [CiteTracer](https://github.com/aaFrostnova/CiteTracer/tree/8c47ca5fc802187165aee15bd21b7399a887fad6)                                     | MIT; reference errors in R1–R3 and H1–H6                           | 2,179                                        |
| [CiteCheck 2025](https://github.com/xzy-xzy/CiteCheck/tree/a76b3ec0ef0dadf43576a06b75866722886e47c8)                                      | Repository MIT; binary statement/context attribution               | 1,000                                        |
| [CiteAudit](https://github.com/shiiiikw/CiteAudit/tree/99744f032ad3b42a1d09929ddcf7f3379e7320d5)                                          | Blocked: no reuse licence found at the reviewed revision           | Not downloaded or measured                   |

CiteMe attribution: CiteMe (2026), *Citation Verification Benchmark v1*, version
1.0.0, [canonical dataset page](https://citeme.app/datasets/citation-verification-benchmark).
Its synthetic negative references are not real publications or claims about
named contributors or venues. The licence lists a reserved Zenodo DOI; this
review does not assert that the record has been published.

CiteTracer excludes 91 P1 and 180 P3 rows with ambiguous gold. This is an explicit
scope restriction. The adapter fails on an unknown category rather than
silently discarding it. CiteCheck 2026's major-corruption category includes more
than nonexistent works, so it is scored only as `reference_error`.

CiteAudit can enter a campaign once its maintainer publishes explicit permission
covering dataset reuse. The other licensed sources and authored fallback allow
work to proceed without that permission.

## Protocol and limits

Preparation selects the first four IDs per source, task and original gold
stratum, before prediction. The default external campaign contains 80 cases.
`prepare -limit 0` selects the full eligible populations. These small samples
are diagnostic measurements, not representative accuracy estimates.

Reports state confusion counts, precision, recall, adjudication coverage,
95% Wilson intervals, source strata, backend and a canonical case fingerprint.
Undefined denominators remain undefined. Abstentions remain in recall
denominators and reduce coverage. Every case needs one prediction; missing,
unknown or duplicate IDs fail the campaign.

The authored corpus has 500 registry-known and 500 invented works in each
citation task, 100 metadata errors and three support cases: 2,103 total. Its
registry is independently constructed from authored metadata. A perfect score
here validates contracts and is not an external accuracy claim. Authored
references cannot be sent to public registries by this command.

Source downloads are limited to 32 MiB per resource and 64 MiB of raw cached
resources, with a 30-second request deadline. Inputs are fetched once per verified digest.
Registry requests use existing product guards, rate limits, body limits,
two bounded attempts and response caching. A campaign has a 30-minute deadline
by default, capped at 45 minutes. There are no new dependencies.

## Nightly comparison

`make draftbench` evaluates the complete authored corpus and the pinned external
sample, compares each against a recorded native-run baseline and writes reports
under `.gen/draftbench/`. The nightly `draftbench` workflow uploads those reports
as `draftbench-results`; the same job runs for changes to its implementation.
An unavailable source fails visibly and does not become a false measurement.

The fixed comparison rejects a drop greater than **0.02 absolute** in precision,
recall or adjudication coverage, overall and per source. Schema, backend,
fingerprint, task counts, source populations and strata must match. Missing
results and formerly defined denominators becoming undefined also fail.
Changing a dataset requires a separately reviewed measured baseline, never an
automatic acceptance of the current result.

The existing eight-case arithmetic fixture remains: one error in each direction
produces precision and recall 0.75. A separate negative control changes the
native DOI adjudicator to treat invented identifiers as registered; the resulting
loss of fabrication recall and coverage must fail the regression comparison.

The job is not a required pull-request context until its live-service behaviour
is stable. No source, service or model outage is treated as a passing benchmark.

[source-catalogue]: https://github.com/sebastienrousseau/draft/blob/fd0629c62dc8e08d7bc7ec8a233960e3b51604b4/bench/check/sources.json
