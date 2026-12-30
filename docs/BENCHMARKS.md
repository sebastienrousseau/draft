# Benchmarks

What `draft` was measured doing, on which machine, and how to repeat it. The
microbenchmark table generated from committed observations stays in the
[README](../README.md#native-microbenchmarks).

## Historical end-to-end measurements

**Extraction is not the bottleneck, and it is deliberately not where the time
goes.**

Measured on Apple silicon (macOS 26.5, Poppler 26.06, Go 1.26), five runs each,
on a 62-page book chapter:

| Stage                                     | Time                                    |
| ----------------------------------------- | --------------------------------------- |
| Text extraction (`pdftotext`)             | **107 ms** (≈580 pages/s)               |
| Sectioning                                | **2.1 ms**: 163,530 chars → 53 sections |
| Claim parsing and verbatim verification   | 23 µs per claim block                   |
| House-rule validation of a finished draft | 662 µs                                  |
| **The whole deterministic path**          | **~110 ms**                             |

That rate is for a large document. A two-page paper is dominated by process
startup instead, landing at 30–60 ms whatever its length.

A **10 MB** binary. **29 ms** to start. **12 MB** peak RSS. No Python, no
PyTorch, no model weights, no GPU, no network.

Everything after that is model latency. On a 12-section paper against a local
Ollama model, claim extraction runs to roughly ten minutes; the Go code
accounts for well under a second of it. That ratio is the whole design.

## Extraction is cached by content

Extraction is where the wall clock goes, and the same section extracted by the
same engine and model produces the same result. Each one is therefore stored
under a hash of the section text, the extraction prompt, the engine and the
model, so redrafting a paper, renaming it, or a `--merge` that overlaps an
earlier run all skip it.

Measured on a one-section source against `claude`, the second run of the same
paper:

| Run    | Extract phase | Ledger digest           |
| ------ | ------------- | ----------------------- |
| First  | **15,108 ms** | `b8d8e8e1…`             |
| Second | **1 ms**      | `b8d8e8e1…` (identical) |

A cached entry is never trusted on its own account. It is re-parsed and
re-verified against the freshly read source exactly as a fresh extraction is,
so a stale entry can only ever produce *fewer* verified claims, never an
ungrounded one: the same property that makes `--resume` safe. Entries expire
after 30 days. `--no-cache` skips it; `--clear-cache` empties it.

The pages `--reader olmocr` and `--reader auto` send to olmOCR are cached in
the same place, keyed by the page image, the prompt and the model, so a
redraft sends none of them again. A cached page differs from a cached
extraction in one way: it is the source text claims are verified against,
not something verified against it. It sits in the same private directory
as the extractions, so whoever could alter it could alter the PDF as well.

## What a run costs

Two end-to-end runs on the same 65-page paper (arXiv:2604.05018, CC BY 4.0,
39 sections), on an 8 GB Apple silicon laptop, 28 November 2026. The figures
come from each run's `--json` record, so you can reproduce them:

```console
draft --json --engine claude paper.pdf | jq '{duration_ms, phases_ms, usage, provenance}'
```

| Engine                 | Outcome                         | Wall clock | Extract    | Write | Output tokens | Cost reported |
| ---------------------- | ------------------------------- | ---------- | ---------- | ----- | ------------- | ------------- |
| `claude` (sonnet)      | 2,935 words, 81/157 sentences   | 8 min 9 s  | 7 min 12 s | 55 s  | 71,883        | $1.19         |
| `ollama` (`gemma3:4b`) | **Failed** the 2,250-word floor | ~55 min    | n/a        | n/a   | n/a           | $0 (local)    |

The local run verified 263 claims and dropped 191, then wrote 1,174 to 1,360
words on each of its three attempts, short of the floor 263 claims set, and
saved the result as `needs-review`. A 4B model is enough to extract from a
long paper on this machine but not to write a full article from it. Use a
larger local model, or route writing to a session provider with
`--write-engine`, for papers this size.

The cost is what the provider's CLI reports; on a subscription it is an
equivalent, not a charge. For scale, PaperOrchestra reports about 60 to 70
LLM calls and 39.6 minutes per paper ([arXiv:2604.05018][po-paper]), for a
different job (see [COMPARISON](COMPARISON.md)).

[po-paper]: https://arxiv.org/abs/2604.05018

### Three papers, three engines

Three papers of 7 to 11 pages, all CC BY 4.0, on the same laptop on
30 December 2026, from each run's `--json` record:

| Paper                                | `claude`       | `codex`        | `ollama` (`qwen3.5:4b`) |
| ------------------------------------ | -------------- | -------------- | ----------------------- |
| arXiv:2611.13214, radar interference | 399 s, $0.60   | 352 s          | 161 s                   |
| PMC13869760, CAR-T cells in MS       | 960 s, $0.73   | 512 s          | 270 s                   |
| arXiv:2608.08809, elastic retrievers | 210 s, $1.11   | 491 s          | 490 s                   |
| What it wrote                        | An article     | An article     | A quoting digest        |
| Words                                | 2,276 to 2,344 | 2,307 to 2,464 | 500 to 667              |

- **The local column is another job.** On a local model draft writes a short
  digest of quotations, not an article, and each one has to be read against
  its paper.
- **One run each, and not alone.** `claude` and `codex` ran at the same time as
  each other and as other work, so their times are high. The local runs had
  the laptop to themselves.
- **`codex` reports tokens and no price.** Three later runs, the same day and at
  the same time as each other, used 167,000 in, 16,000 out;
  197,000 in, 20,000 out; and 244,000 in, 33,000 out,
  in the order of the table. Its input counts are high because the CLI sends some
  12,000 tokens of its own with each call. The dollar figures are what the
  `claude` CLI reports.
- **A long paper costs more.** A paper of 83 pages (ECB Occasional Paper 405) took
  `claude` 5 min 37 s and cost $3.12: 443,941 tokens read and 189,249 written, for
  an article of 2,529 words. One run, 2026-12-30, on the branch, with nothing cached.
- **These runs came before a fix.** claude wrote two of the three articles again for
  their length alone. draft now asks for the middle of its range, which 9 of 12
  later runs met the first time. Those cost $0.19 to $0.39 each, claims cached and
  up to two refinement rounds included.

## How that compares

Document-understanding toolkits do far more than pull out text (layout
analysis, table structure, formula recognition, OCR), and their published
figures reflect that work. This is a comparison of scope, not a race:

| Tool                        | Throughput       | Hardware      | Source               |
| --------------------------- | ---------------- | ------------- | -------------------- |
| liteparse (PDFium, OCR off) | 1,721 pages/s    | B200 host     | [Datalab][dl]        |
| **draft (Poppler)**         | **≈580 pages/s** | Apple silicon | measured, above      |
| Marker, fast, no OCR (CPU)  | 23.7 pages/s     | B200 host     | [Datalab][dl]        |
| Docling (pypdfium backend)  | 2.2–2.5 pages/s  | Apple M3 Max  | [Docling report][dt] |
| Docling                     | 0.32 pages/s     | x86 CPU       | [Docling paper][dp]  |
| Unstructured                | 0.24 pages/s     | x86 CPU       | [Docling paper][dp]  |

The trade is real, and worth stating plainly. On [olmocr-bench][dl] a
PDFium-class text extractor scores 20.4% overall against Docling's 50.3% and
Marker's 76.0%, because that benchmark rewards table structure, LaTeX maths and
scanned pages. On a pinned 200-page subset of it, scored by the benchmark's
own scorer, `draft`'s default reader scores 25.1%, `--reader docling` 49.3%,
`--reader olmocr` 79.2% and `--reader auto` 58.1%
([ADR 0020](adr/0020-vlm-reader.md)). Only olmOCR passes maths tests.
`auto` scores below olmOCR on purpose: it leaves prose to `pdftotext`, whose
text a verbatim quote can match, and the benchmark marks down the running
headers that come with it. olmOCR costs time and memory: about a minute a page
on an M1 Pro with 16 GiB, and about 220 seconds a page on an 8 GiB laptop,
where a 20-page paper under `auto` takes roughly 35–40 minutes. It is not for
8 GiB machines. For born-digital research papers (what this is built for), the
cheap path is two to three orders of magnitude faster for the text that
grounding consumes.

Two failure modes used to eat that advantage. Both were found by measuring a
real corpus, and both are now closed:

- **Column splicing.** Preserving the visual layout merges the two columns of a
  paper onto shared lines, so sentences break mid-thought and join unrelated
  text, and a claim's quote can then never match its source. Reading order is
  used instead. Spliced lines across the corpus went from 158 and 59 on two
  papers to zero on all of them.
- **Truncation at the contents page.** Sectioning cut at the first
  `References`-like heading, which in a paper with a contents listing is the
  front-matter entry, not the bibliography. One 62-page paper was reduced to
  its first 8 kB. The last such heading is used now, and that paper keeps 97.3%
  of its text instead of 3.9%.

Regression tests cover both against generated PDF fixtures in
[`internal/pdf/testdata`](../internal/pdf/testdata): a two-column paper with a
contents listing, and a page with no text layer at all.

[dl]: https://github.com/datalab-to/marker
[dt]: https://arxiv.org/html/2408.09869v5
[dp]: https://arxiv.org/html/2501.17887v1
