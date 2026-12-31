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

## References not seen before

The pinned sample is small, and draft's rules were written with it. Recall was
therefore also measured on references never fetched, replayed or read before.
Each sample was drawn at random from the CiteCheck, CiteTracer and CiteME rows
left, its rules were fixed before a verdict was seen, and it was scored once.
0.0.61 is scored on the same text and the same saved answers.

| Sample | Date       | Wrong ones reported | By 0.0.61 | Right ones reported | By 0.0.61 |
| ------ | ---------- | ------------------- | --------- | ------------------- | --------- |
| 1      | 2026-12-29 | 151 of 200 (75.5%)  | 104       | 9 of 100            | 7         |
| 2      | 2026-12-29 | 178 of 200 (89%)    | 91        | 6 of 100            | 9         |
| 3      | 2026-12-29 | 186 of 200 (93%)    | 97        | 4 of 100            | 5         |
| 4      | 2026-12-30 | 287 of 300 (95.7%)  | 146       | 7 of 150            | 9         |

After each of the first three, the misses were studied and rules added, so only
the fourth measures the checker as released. Its 95% intervals are 92.7% to
97.5% for the wrong ones and 2.3% to 9.3% for the right ones. A reference counts
as reported when it has a `REF-FABRICATED`, `REF-MISMATCH`, `REF-DETAILS`,
`REF-NOT-IN-JOURNAL` or `REF-RETRACTED` finding, whether or not that finding
names the planted error. From the second sample on, the checker is given the
publisher and place a reference prints, so the first figure is not directly
comparable with the later ones.

Of the 13 missed in the fourth, 6 are listed as "no record found"
(`REF-UNVERIFIABLE`), which a reader sees but which does not count here. Most
errors in these sets were made on purpose from real references. How often
`draft check` finds the errors people make has not been measured.

## Whole papers read from a PDF

The figures above are for single references. A paper's PDF is harder, because its
list has to be read off the page first. On 2026-12-31 this was measured on 20
open-access papers not used before, 13 of which publish their list in
a form that can be compared:

| Read from the PDF | Right              |
| ----------------- | ------------------ |
| DOI               | 429 of 432 (99.3%) |
| arXiv number      | 22 of 22           |
| Year              | 611 of 622 (98.2%) |
| First author      | 609 of 627 (97.1%) |
| Title             | 589 of 628 (93.8%) |

The reading was corrected on these same papers (DOIs were at 86.8% before), so
they no longer show how it does on new ones.

`draft check --no-support` was then run on the eight journal papers among them,
with 591 references. It reported 16 errors, from 58 before the corrections. Each
was looked up: 9 are real, all DOIs as printed in the paper, of which 6 do not
exist and 3 name another work. The other 7 are false: 4 citations that were not
matched with their entry, a page header read as a citation, and 2 entries that
were read wrong. So nearly half of the errors on a whole paper can be false
alarms. Look at each before you act on it.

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
