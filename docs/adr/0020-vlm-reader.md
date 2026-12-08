# 0020. Read hard pages with olmOCR, chosen page by page

- **Status:** Accepted
- **Date:** 2026-12-04 (measured 2026-12-08)

## Context

`pdftotext` reads a born-digital paper exactly and fast, and grounding
needs exact text. It reads three kinds of page badly: a scan, which has no
text for it at all; a table, which it flattens into one cell per line; and
mathematics, which it turns into symbols in an order no quote can match.
Docling ([ADR 0007](0007-pluggable-document-reader.md)) recovers tables,
but it takes about a minute a document on the machine measured below and
still reads formulae as text.

The implementation plan (WP-E5.4) asked for a vision-language reader,
olmOCR, run on the user's machine or a server of their own, and for the
readers to be measured on olmOCR-Bench rather than compared by the numbers
their authors publish.

## Decision

**`--reader olmocr`** renders each page with `pdftoppm` (1288 pixels on the
longest side, as olmOCR was trained) and sends it to an OpenAI-style chat
completions endpoint: Ollama by default, or a vLLM server, set by
`DRAFT_OCR_URL` and `DRAFT_OCR_MODEL`. The prompt is the olmOCR toolkit's,
word for word. The answer's front matter is read: a page the model says it
cannot read the right way up, or an answer that is not one, keeps
`pdftotext`'s text for that page, so a reading never loses a page. A server
that fails stops the run, since every page would fail the same way; the
one server error that is the page's fault, Ollama aborting an answer that
repeats itself, is retried like a cut-off answer instead. HTML
tables in the answer become Markdown tables, and the model's descriptions
of figures are removed: they are the model's words, not the page's.

**`--reader auto`** reads with `pdftotext` and sends olmOCR only the pages
that need it (`pdf.NeedsVLM`): a page with no text, a page whose visible
characters are more than 2% mathematical symbols, and a page of at least
eight lines that are a bare number, making a quarter of its lines. Prose
never reaches the model, so a paper `pdftotext` reads well costs nothing
more and needs no server.

The default model is olmOCR-2-7B-1025 in its Q4_K_M quantisation, served by
Ollama on the same machine. A remote endpoint is allowed, with a warning,
because it receives the pages. The grounding manifest records the model as
`reader_model` beside the reader.

## Measurement

`tools/benchreaders` reads a pinned subset of olmOCR-Bench
(`tools/benchreaders/subset.txt`: 200 single-page PDFs, 28 or 29 from each
of its seven categories, each with its SHA-256) through `internal/pdf`,
exactly as draft does, and lays the readings out for the benchmark's own
scorer, AllenAI's `olmocr[bench]` 0.4.27, run from a throwaway virtual
environment: it is never a dependency of draft. `make bench-readers`
repeats it. `auto` is not run but assembled from the `pdftotext` and
`olmocr` readings with `pdf.NeedsVLM`, which is the choice the reader
makes.

`pdftotext` and Docling were read on 2026-12-04 on an Apple A18 Pro with
8 GiB of memory (Poppler 26.11.0, Docling 2.126.0). olmOCR was read on
2026-12-08 on an Apple M1 Pro with 16 GiB: olmOCR-2-7B-1025 in its Q4_K_M
quantisation (`hf.co/lmstudio-community/olmOCR-2-7B-1025-GGUF:Q4_K_M`,
6.0 GB with its image encoder), served by Ollama 0.40.17 entirely on the
GPU with its default 32,768-token context. All four were scored together
on 2026-12-08. Each figure is the share of the category's tests passed,
one reading per page; overall is the scorer's mean over categories, with
its 95% confidence interval.

| Category (tests)         | pdftotext             | Docling               | olmOCR                | `auto`                |
| ------------------------ | --------------------- | --------------------- | --------------------- | --------------------- |
| arXiv maths (156)        | 0.0%                  | 0.0%                  | 88.5%                 | 58.3%                 |
| Headers and footers (82) | 29.3%                 | 92.7%                 | 92.7%                 | 34.1%                 |
| Long tiny text (179)     | 35.2%                 | 55.9%                 | 76.0%                 | 73.7%                 |
| Multi-column (111)       | 58.6%                 | 63.1%                 | 89.2%                 | 64.0%                 |
| Old scans (149)          | 10.1%                 | 20.8%                 | 38.9%                 | 38.9%                 |
| Old scans, maths (355)   | 0.0%                  | 0.0%                  | 79.7%                 | 52.4%                 |
| Tables (146)             | 0.0%                  | 67.8%                 | 69.9%                 | 45.2%                 |
| **Overall**              | **25.1%** (22.9–27.0) | **49.3%** (47.4–51.3) | **79.2%** (77.2–81.1) | **58.1%** (55.6–60.7) |
| Pages with no reading    | 64                    | 7                     | 3                     | 3                     |
| Median time per page     | 0.04 s                | 13 s                  | 56 s                  | 9 s (mean 37 s)       |

Docling's 49.3% is close to the 50.3% its authors report on the whole
benchmark, which suggests the subset is representative. How much the Q4
quantisation costs olmOCR is not measured here. The confidence
intervals of `pdftotext` and Docling differ by a tenth of a point from
the first scoring on 2026-12-04, because the scorer draws them by
bootstrap; the scores themselves are identical.

olmOCR is the only reader that passes maths tests: the tests ask for
LaTeX, and `pdftotext` and Docling give formulae as text. Docling's
advantage on headers, footers and tables is matched by olmOCR, which also
reads the old scans twice as well.

**`auto` scores 58.1%, well below olmOCR alone, by design.** It sends
olmOCR 100 of the 200 pages (every old scan, 19 of 28 old maths scans, 16
of 29 arXiv maths pages, 15 of 28 table pages, 14 of 29 pages of tiny
text, 5 of 29 multi-column pages and 3 of 29 with headers and footers),
and leaves the rest to `pdftotext`. Those pages keep their running headers
and footers and `pdftotext`'s reading order, which the benchmark marks
down, but their text is the page's own, character for character, which a
verbatim quote needs and a model's reading cannot promise. `auto` buys
the maths, the tables and the scans without handing prose to the model;
where layout matters more than exact prose, `--reader olmocr` scores
higher.

**Time.** On the M1 Pro, olmOCR read a page in 56 seconds at the median
(mean 72 s, 90% of pages within 111 s); old scans were the quickest, at a
mean of 33 s, and long tiny text the slowest, at 162 s. `auto`'s median of
9 s is the midpoint between pages `pdftotext` reads in a twentieth of a
second and pages the model reads in about a minute, so its mean of 37 s
is the better guide. Three pages of dense tiny text reached the 10-minute
limit, at about 770 s each: two kept no reading, as `pdftotext` had no
text for them either, and one kept `pdftotext`'s text, so its olmOCR
score is `pdftotext`'s. One old scan's answer was refused, leaving no
reading.

On the A18 Pro with 8 GiB, the same model in its Q3_K_M quantisation
(mradermacher's GGUF with a Q8 image encoder, every layer on the GPU, a
6,144-token context, `iogpu.wired_limit_mb=6144` and nothing else
running) read 36 arXiv maths pages in 222 s each on average (median 219
s, 75–399 s), with none failed. Those pages were not scored: the
benchmark moved to the M1. At that rate, a 20-page paper of which half
needs the model takes about 35–40 minutes under `auto`, against about 12
on the M1 at its mean of 72 s.

The run found one defect, fixed before the remaining pages were read:
Ollama aborts an answer that repeats itself with a server error, and
draft stopped the run on it. Such a page is now asked again at the higher
temperature, as a cut-off answer is.

## Alternatives considered

- **olmOCR's own pipeline** (`python -m olmocr.pipeline`). It needs a
  CUDA GPU and vLLM and brings a Python stack with it. draft speaks the
  same HTTP API to the same model, so a vLLM server running olmOCR serves
  draft without the pipeline.
- **Docling alone.** Measured above; it is kept as a reader of its own.
- **Every page to the model.** That is `--reader olmocr`. `auto` exists
  because most pages of a born-digital paper are prose, which `pdftotext`
  reads exactly and the model can only paraphrase.

## Consequences

- No Go dependency is added. The model, Ollama and `pdftoppm` are tools
  the user installs, and `draft --doctor` checks each when the reader
  needs it.
- A claim is still verified verbatim, but against the model's reading of a
  page rather than the page's own text. A model that misreads loses claims;
  one that invents text can have a claim quote it. That is why `auto`
  leaves prose to `pdftotext`, and why the manifest names the model.
- The model needs a machine that holds it, and is not for 8 GiB laptops.
  On the 8 GiB machine above the Q4 model (6.0 GB with its image encoder)
  ran 70% on the CPU and answered no request, not even five words of
  text, within the 10-minute page limit; the smaller Q3 model, with the
  GPU's memory limit raised, took about 220 seconds a page. With 16 GiB
  the Q4 model runs on the GPU at about a minute a page.
- A page the model cannot finish costs its limit before it falls back to
  `pdftotext`. The limit covers the page, retry included: 10 minutes
  until the model has answered a page, then four times the median of the
  pages it answered, at least a minute and at most 10. The benchmark ran
  each one-page document alone, under a 10-minute limit for each attempt,
  so dense tiny text held it about 13 minutes a page. On that run's times
  the adaptive limit would be about 224 s, above the 172 s of the slowest
  page the model finished, so it gives up sooner without losing a page.
  A one-page document, or the first page of any, still waits 10 minutes.
- `--dry-run` with `olmocr` reads every page, so it costs the same as a
  run the first time. Each page the model reads is cached under
  `DRAFT_CACHE_DIR`, keyed by the page image, the prompt and the model,
  so a second run or `draft check` of the same PDF makes no model call
  for it. A page that fell back to `pdftotext` is not cached. A cached
  page is source text, not a claim, so it is not re-verified; it is kept
  in the same private directory as the extraction cache, and whoever can
  write there can as easily change the PDF.
- Figures are dropped, not described.
