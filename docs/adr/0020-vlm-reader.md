# 0020. Read hard pages with olmOCR, chosen page by page

- **Status:** Accepted
- **Date:** 2026-12-04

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
that fails stops the run, since every page would fail the same way. HTML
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

Measured on 2026-12-04 on an Apple A18 Pro with 8 GiB of memory: Poppler
26.11.0, Docling 2.126.0. Each figure is the share of the category's tests
passed, one reading per page; overall is the scorer's mean over
categories, with its 95% confidence interval.

| Category (tests)         | pdftotext             | Docling               |
| ------------------------ | --------------------- | --------------------- |
| arXiv maths (156)        | 0.0%                  | 0.0%                  |
| Headers and footers (82) | 29.3%                 | 92.7%                 |
| Long tiny text (179)     | 35.2%                 | 55.9%                 |
| Multi-column (111)       | 58.6%                 | 63.1%                 |
| Old scans (149)          | 10.1%                 | 20.8%                 |
| Old scans, maths (355)   | 0.0%                  | 0.0%                  |
| Tables (146)             | 0.0%                  | 67.8%                 |
| **Overall**              | **25.1%** (22.9–27.1) | **49.3%** (47.3–51.3) |
| Pages with no reading    | 64                    | 7                     |
| Median time per page     | 0.04 s                | 13 s                  |

Docling's 49.3% is close to the 50.3% its authors report on the whole
benchmark, which suggests the subset is representative. It doubles
`pdftotext`'s score mainly by dropping running headers and footers and by
keeping tables; neither reader passes a single maths test, because both
give a formula as text and the tests ask for LaTeX. `pdftotext` has no
reading for 64 pages, every old scan among them; Docling has none for
7. Part of Docling's run shared the machine with a loaded model, which
slowed it, so its median time is high: unshared, pages took about 9
seconds.

**olmOCR and `auto` are not measured.** The model could not run on this
machine (see Consequences), so the code that talks to it is tested only
against a recorded-answer server, and these figures say nothing about
olmOCR's own accuracy. `auto`'s choice can be counted without the model:
it would send 100 of the 200 pages to olmOCR, every old scan, 19 of 28
old maths scans, 16 of 29 arXiv maths pages, 15 of 28 table pages, 14 of
29 pages of tiny text, 5 of 29 multi-column pages and 3 of 29 with
headers and footers. To measure both on a machine that holds the model,
run `make bench-readers` with `DRAFT_OCR_URL` pointing at its server.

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
- The model needs a machine that holds it. On the 8 GiB machine above
  the Q4 model (6.0 GB with its image encoder) ran 70% on the CPU and
  answered no request, not even five words of text, within the 10-minute
  page limit. `--dry-run` with `olmocr` reads every page, so it costs the
  same as a run.
- Figures are dropped, not described.
