<!-- SPDX-FileCopyrightText: 2026 Sebastien Rousseau -->
<!-- SPDX-License-Identifier: MIT OR Apache-2.0 -->
<!-- markdownlint-disable MD013 MD033 MD041 -->

<p align="center">
  <img src="https://cloudcdn.pro/draft/v1/logos/draft.svg" alt="draft logo" width="128" />
</p>

<h1 align="center">draft</h1>

<p align="center">
  Research papers in, reviewable Markdown out: claims checked against source quotes, with citation checks, provenance and <code>draft check</code> for any manuscript.
</p>

<!-- Badge anchors are single-line HTML with no break point. -->
<p align="center">
  <a href="https://github.com/sebastienrousseau/draft/actions"><img src="https://img.shields.io/github/actions/workflow/status/sebastienrousseau/draft/ci.yml?branch=main&style=for-the-badge&logo=github" alt="Build" height="28" /></a>
  <a href="https://github.com/sebastienrousseau/draft/releases"><img src="https://img.shields.io/github/v/release/sebastienrousseau/draft?style=for-the-badge&color=fc8d62&logo=go" alt="Registry" height="28" /></a>
  <a href="https://pkg.go.dev/github.com/sebastienrousseau/draft"><img src="https://img.shields.io/badge/go.dev-reference-007d9c?style=for-the-badge&labelColor=555555&logo=go" alt="Docs" height="28" /></a>
  <a href="https://scorecard.dev/viewer/?uri=github.com/sebastienrousseau/draft"><img src="https://img.shields.io/ossf-scorecard/github.com/sebastienrousseau/draft?style=for-the-badge&label=OpenSSF%20Scorecard&logo=openssf" alt="OpenSSF Scorecard" height="28" /></a>
  <a href="LICENSE-MIT"><img src="https://img.shields.io/badge/license-MIT%20OR%20Apache--2.0-blue.svg?style=for-the-badge" alt="License: MIT OR Apache-2.0" height="28" /></a>
  <a href="https://github.com/sebastienrousseau/draft/blob/main/docs/POLICIES.md"><img src="https://img.shields.io/badge/go-1.26%2B-93450a.svg?style=for-the-badge&logo=go" alt="Go 1.26+" height="28" /></a>
</p>

<p align="center">
  <img src="https://cloudcdn.pro/draft/v1/images/demo-0.0.61.gif" alt="draft check run offline on a short article and its results file reports that 6.3 GFLOPs is not in the data. Then the dashboard example, whose engine is a script, drafts two sources and ends with both done" width="100%" />
</p>
<!-- markdownlint-enable MD013 -->

---

## Contents

**Getting started**

- [Install](#install): Homebrew, mise, macOS package, Go, or from source
- [Requirements](#requirements): the Go floor, runtime tools, platforms
- [Quick Start](#quick-start): check the machine, then draft one paper

**The draft ecosystem**

- [The draft ecosystem](#the-draft-ecosystem): CLI, Go library,
  GitHub Action, MCP server, agent skills, website

**Library reference**

- [Capabilities at a glance](#capabilities-at-a-glance): the current surface by theme
- [Ecosystem comparison](#ecosystem-comparison): short matrix; full table at [`docs/COMPARISON.md`](docs/COMPARISON.md)
- [Benchmarks](#benchmarks): headline numbers; full table at [`docs/BENCHMARKS.md`](docs/BENCHMARKS.md)
- [Features](#features): how it works, providers, usage, provenance, `draft check`, library
- [Configuration](#configuration): flags, environment variables and config files
- [Examples](#examples): runnable example index

**Operational**

- [When not to use draft](#when-not-to-use-draft): limitations
- [Development](#development): make targets, fuzzing, CI
- [Security](#security): guarantees and compliance
- [Documentation](#documentation): all reference docs
- [Stability guarantees](#stability-guarantees): SemVer axis, output
  stability, minimum toolchain discipline
- [License](#license)

---

## Install

With Homebrew:

```sh
brew install --cask sebastienrousseau/tap/draftlib
```

With mise's GitHub backend:

```sh
mise use --global github:sebastienrousseau/draft@latest
```

Or install the signed, notarized universal macOS package attached to a release:

```sh
sudo installer -pkg draft_VERSION_universal.pkg -target /
```

With the Go toolchain:

```sh
go install github.com/sebastienrousseau/draft/cmd/draft@latest
```

Or build it yourself:

```sh
git clone https://github.com/sebastienrousseau/draft
cd draft
make build          # ./bin/draft
make install-go     # install into GOPATH/bin
```

Signed static binaries for macOS, Linux and Windows are attached to every
[release](https://github.com/sebastienrousseau/draft/releases), each with a
CycloneDX SBOM and verified distribution recipes (see
[`docs/packaging.md`](docs/packaging.md), indexable by Repology). Verify one:

```sh
TAG="$(gh release view --repo sebastienrousseau/draft --json tagName --jq .tagName)"
cosign verify-blob --bundle checksums.txt.sigstore.json \
  --certificate-identity "https://github.com/sebastienrousseau/draft/.github/workflows/release.yml@refs/tags/${TAG}" \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com \
  checksums.txt
```

---

## Requirements

The floor is **Go 1.26**, declared in `go.mod`, built and tested on every pull
request by the `msrv` CI job: the number is enforced, not aspirational. The policy for raising
it is in [`docs/POLICIES.md`](docs/POLICIES.md#minimum-go-policy).

**What you need at runtime**, depending on how you run:

| Tool                  | Needed for                     | Install (macOS)                |
| --------------------- | ------------------------------ | ------------------------------ |
| `pdftotext` (Poppler) | reading PDFs                   | `brew install poppler`         |
| `textutil`            | reading DOCX (macOS only)      | built in                       |
| a session CLI         | online writing, via your login | [`claude`][claude], `codex`, … |
| [`ollama`][ollama]    | offline writing                | `brew install ollama`          |

PDF, Markdown and text work everywhere. DOCX is macOS only.

---

## Quick Start

Check the machine before committing to a run:

```console
$ draft --doctor
SOURCE TOOLING
  ok  pdftotext              /opt/homebrew/bin/pdftotext
  ok  textutil               /usr/bin/textutil

BACKENDS
  ok  claude                 session provider
  ok  ollama                 responding at http://127.0.0.1:11434

PATHS
  ok  drafts (--out)         ~/Drop/Drafts
  ok  sources                ~/Drop/Drafts/Sources
  ok  cache                  ~/Library/Caches/draft/extract

  Ready. Run `draft --dry-run <source>` to check a specific paper.
```

`--doctor` reports the machine; `--dry-run` reports one paper. Between them
nothing about a run should be a surprise.

```sh
# One paper. Online it picks your agent CLI; offline it uses Ollama.
# Bare filenames resolve against ~/Drop/Drafts/Sources.
draft "2603.23420.pdf"

# Three papers, three drafts, one queue.
draft a.pdf b.pdf c.pdf

# A paper by arXiv ID, open-access DOI or https URL, downloaded first.
draft 2604.05018

# Everything else.
draft --help
```

Finished work lands in `~/Drop/Drafts/YYYY-MM-DD/`.

Want to see the interface without spending a model call? Run
`go run ./examples/dashboard`: the real TUI, driven by a fake engine.

---

## The draft ecosystem

`draft` is one Go module. The command and everything around it is built from
the same packages.

| Component                            | Purpose                                                   | Use case                                            |
| :----------------------------------- | :-------------------------------------------------------- | :-------------------------------------------------- |
| `draft`                              | The command-line tool and its dashboard                   | Draft from papers, batch a queue, verify an article |
| [Go packages](#library-usage)        | The same claims, pipeline and validation code, importable | Build grounding into another Go program             |
| [Manuscript Action](docs/action.md)  | `draft check` as a GitHub Action                          | Check a manuscript's references in CI               |
| [`draft serve`](#serving-agents)     | An MCP server with three read-only tools                  | Let an agent check a manuscript or an article set   |
| [Agent skills](docs/agent-skills.md) | Portable drafting, checking and review workflows          | Drive `draft` from a coding agent                   |
| [draftlib.com](https://draftlib.com) | The project website                                       | Guides and examples                                 |

---

## Capabilities at a glance

**No API key. No model download. No network required.**

| Area        | Capability                                                                                      | Status                    |
| :---------- | :---------------------------------------------------------------------------------------------- | :------------------------ |
| Grounding   | A claim reaches the writer only if its quote is verbatim in the source                          | Always on                 |
| Grounding   | A local model judges whether each quote supports its claim (`--second-gate`)                    | Opt-in                    |
| Numbers     | A number found in no verified claim is reported; `--strict-numbers` fails on it                 | Default, stricter opt-in  |
| Citations   | References are resolved before an article may cite them (`--resolve-refs`, `--bib`, `--zotero`) | Opt-in                    |
| Manuscripts | `draft check` checks references, citations and numbers in any manuscript                        | Command                   |
| Providers   | Writes through an agent CLI you are signed in to, with no tools granted                         | Default                   |
| Offline     | `--offline` keeps to Ollama on loopback, with every helper sandboxed on macOS and Linux         | Opt-in                    |
| Readers     | `pdftotext`, Docling, olmOCR, or `auto` between them                                            | `pdftotext` by default    |
| Output      | Markdown sets with a PDF, plus HTML and DOCX with `--format`                                    | Markdown and PDF          |
| Provenance  | Per-sentence attribution and a C2PA manifest; signed when a certificate is configured           | Default, signature opt-in |

---

## Ecosystem comparison

[PaperOrchestra](https://arxiv.org/abs/2604.05018) turns your own finished
research into a conference paper; `draft` writes about someone else's source.
They are compared on what matters to both, checked on 2026-11-28.

| Project        | Facts held to a verbatim quote | Runs offline        | Signed provenance |
| :------------- | :----------------------------: | :-----------------: | :---------------: |
| **draft**      | Yes                            | Yes, through Ollama | Optional          |
| PaperOrchestra | No equivalent check            | No                  | No                |

See [`docs/COMPARISON.md`](docs/COMPARISON.md) for the evidence and complete matrix.

---

## Benchmarks

Reading and checking take milliseconds; model calls take the rest of a run.

| Scenario                                      | Result               | Environment                                  |
| :-------------------------------------------- | -------------------: | :------------------------------------------- |
| Read and section a 62-page chapter            | ~110 ms              | Apple silicon, Poppler 26.06, Go 1.26        |
| Extract claims, first run then cached         | 15,108 ms, then 1 ms | One-section source, `claude`                 |
| Draft from a 65-page paper                    | 8 min 9 s            | 8 GB Apple silicon laptop, `claude` (sonnet) |
| olmOCR-Bench, 200-page subset, default reader | 25.1%                | The benchmark's own scorer                   |

See [`docs/BENCHMARKS.md`](docs/BENCHMARKS.md) for methodology and full results.

### Native microbenchmarks

The table below is generated from committed native observations by
`make perf-table`. CI checks it with `make perf-check`; `make perf-record`
collects five fresh repeats with `GOMAXPROCS=1`. Raw observations, their
SHA-256 digest, source revision, machine and toolchain stay with the record.

<!-- BEGIN GENERATED PERFORMANCE -->
Measured 2026-12-15 with go1.27.5 on darwin/arm64.
CPU: Apple A18 Pro.
Source: `a2521c6e6f3ac34a7bfc9c9c4afaf3cd0e11f581` (working tree modified).

Authored-fixture microbenchmarks, five or more repeats per row. Times exclude
reader I/O, model calls and network requests. Ranges show the observed minimum
and maximum; these measurements do not establish an end-to-end speedup.

| Benchmark                                | Median time (range)    | Bytes/op (median) | Allocs/op (median) |
| ---------------------------------------- | ---------------------- | ----------------- | ------------------ |
| bench/check/BenchmarkNativeCitation      | 27.9 µs (26.4–29.4 µs) | 6.41e+03          | 119                |
| bench/check/BenchmarkScoreSuite          | 5.63 ms (5.26–5.68 ms) | 6.9e+06           | 8.64e+03           |
| claims/BenchmarkParse                    | 9.82 µs (9.03–10.7 µs) | 1.64e+03          | 26                 |
| internal/pdf/BenchmarkSplitSections      | 447 µs (416–461 µs)    | 6.68e+04          | 28                 |
| validate/BenchmarkErrors                 | 152 µs (148–169 µs)    | 4.1e+03           | 1                  |
| validate/BenchmarkFaithfulnessWithClaims | 2.88 ms (2.81–3.31 ms) | 5.91e+05          | 6.53e+03           |

<!-- END GENERATED PERFORMANCE -->

Measured local failures and the limits of RAM advice are documented in
[Local inference and memory](docs/memory.md). CLI RSS does not include an
already-running model server or accelerator memory.

---

## Features

### Why draft

**Grounded by construction.**

`draft` builds a ledger of claims checked against the source before asking a
model to write. It checks quotation and number traceability and records the
evidence for review.

Online, it writes through whichever AI coding-agent CLI you already have
(Claude, Codex, Copilot, Cursor, Grok and more), using that tool's own logged-in
session, subject to that provider's usage limits. Local generation uses an
installed Ollama model. `--offline` selects local execution and confines the
network on supported hosts; see [Security](#security) for platform limits.

Before writing, claims survive only when their quotations match the source
under the documented normalisation rules and their numbers occur in those
quotations. The writer receives that verified ledger. These checks establish
traceability; they do not establish semantic entailment or truth. Review the
article and its recorded limitations before publication.

Point it at one paper or twenty. Each becomes its own draft, queued in a
full-screen dashboard.

### What it does

- **Any agent you already have.** Ten CLIs supported, driven headlessly
  through their own sessions.
- **Offline that actually works.** No up-front network probe. When a session
  call fails because you are on a plane, the chain advances to Ollama and
  stays there for the rest of the run. `--offline` makes it a guarantee:
  Ollama on loopback only, and every helper process sandboxed with no
  network (macOS and Linux).
- **Verbatim grounding.** Quote-checked claims, numeric cross-checks, and
  metric-conversion detection. Unverifiable claims are dropped before writing,
  and a quotation in the article that no verified source quote contains is
  reported.
- **Semantic second gate (opt-in).** `--second-gate` runs each verified claim
  past a local model that judges whether its quote actually *supports* it: the
  one thing verbatim matching cannot check. Strictly additive and fail-open: it
  only ever tightens the ledger, and it is never the default.
- **Tables become claims.** With `--reader docling`, `olmocr` or `auto`,
  numeric table cells are mined into grounded claims (the value with its row
  and column headers, verified against the source like any other), recovering
  the figures a plain-text reader flattens into noise.
- **Truncation-proof.** Length-limited stops are detected and continued to a
  clean ending.
- **House style, enforced.** Banned words and phrases in every inflection,
  British English, no emoji, sentence-rhythm and structure rules, checked,
  not merely requested.
- **Surgical review.** `--review` asks for exact find/replace edits, applies
  only the unique non-overlapping ones, and re-checks the rules before saving.
  The editor sees the verified claims and your draft, never the source text.
  An edit that adds a number no verified claim contains, or a quotation no
  verified source quote contains, is always rejected, whatever
  `--strict-numbers` says.
- **Publish-ready sets.** Body, frontmatter and combined document, written
  side by side and regenerable without losing a single curated field.
- **Fast where it counts.** A 62-page paper is read and sectioned in ~110 ms
  by a 10 MB binary. See [Benchmarks](#benchmarks).
- **A dashboard worth watching.** The article streams in token by token,
  beside a pipeline view, a per-run log, and a focus timer.
  It follows the terminal's size: two panels side by side from 80 columns,
  one under the other below that.
- **Four readers, one switch.** `pdftotext` by default: a 62-page paper in
  ~110 ms, text only. `--reader docling` when the tables matter: a layout
  model that keeps tables and headings, reads DOCX on every platform, and
  takes seconds to minutes per document. `--reader olmocr` sends each page as
  an image to olmOCR, a vision model run by Ollama or a vLLM server, for
  tables, maths and scans, on a machine with the memory to hold it (about a
  minute a page with 16 GiB; not for 8 GiB laptops);
  `--reader auto` keeps `pdftotext` and sends olmOCR only the pages it reads
  badly. Every reader gives claims their page. Same pipeline whichever runs,
  and the extraction cache tells their sections apart.
- **PDF, DOCX, Markdown, text, and LaTeX.** A `.tex` source is read directly
  with no external tool, and its maths is kept as exact text where `pdftotext`
  would scramble a formula.
- **Signed, verifiable provenance.** Every article ships per-sentence
  attribution and a C2PA manifest; configure a certificate and `draft` signs a
  detached credential bound to the article. `draft --verify` re-checks the
  digests and, when present, the signature and trust chain; `--verify --json`
  emits a portable verification record a script or CI can gate on.
- **Keyless by default, with an escape hatch.** No API key is read or stored.
  For a machine with no agent CLI installed, `--engine api:anthropic` (or
  `api:openai`) is an opt-in direct-API path: it is never chosen
  automatically, and the keyless session path stays the default.
- **Split local and cloud per stage.** Extraction is a dozen cheap, mechanical
  calls; writing is one that decides the article's quality. Point them at
  different backends and a local model does the bulk for free while the best
  writer you have does the part that matters.
- **Never re-pay for a finished step.** A stopped or failed run leaves its
  verified ledger on disk and its finished writing steps (each section,
  shortening, opening and retry) in a journal in the cache; `--resume`
  re-verifies the ledger against the sources, takes each finished step from
  the journal and checks it as it would a fresh one, and asks the model only
  for the rest.
- **Look before you leap.** `--dry-run` reports the sections, the routing and
  the model-call count in about a tenth of a second.
- **Scriptable, and priced.** `--print` emits paths; `--json` emits one JSON
  object per job with per-phase timings and, when the backend reports it, a
  `usage` object of token counts and dollar cost; `--completion` writes shell
  completions.

### How it works

**Five phases. One seam.**

```mermaid
flowchart LR
    A[Resolve<br/>sources] --> B[Read &<br/>section]
    B --> C[Extract<br/>claims]
    C --> D[Write<br/>article]
    D --> E[Validate<br/>& save]
    C -. verified<br/>ledger .-> D
    E -. rule<br/>violations .-> D
```

1. **Resolve sources.** Bare filenames resolve against `~/Drop/Drafts/Sources`;
   paths are taken as given. Unreadable and scanned-only files are reported
   here rather than halfway through a run.
2. **Read and section.** Poppler extracts the text in reading order, so a
   two-column paper stays readable rather than having its columns spliced
   together. The reference list is kept apart and never extracted as claims:
   it is also read in the order the page was drawn, and the reading with more
   whole entries is used;
   acknowledgements and appendices under their own heading are dropped; the
   rest is split on paper headings and capped per section.
3. **Extract claims.** Each section is mined for facts. A claim survives only
   if its `SOURCE_QUOTE` is an exact substring of that section, and every
   number in the claim appears inside that quote.
4. **Write.** The claim ledger is the only permitted source of facts. If the
   backend stops on a length limit, `draft` continues generation rather than
   saving half an article.
5. **Validate and save.** Structure, length, banned vocabulary, emoji,
   truncation and faithfulness are all enforced. What an edit can settle is
   settled first: a long section is given a subheading, and repeated
   sentences are removed. Any other violation sends the draft
   back with the rules it failed (for length, how many words to cut or add),
   and the model revises that draft rather than writing a new one; the
   revision is checked by the same rules. Scratch files are removed unless
   you pass `--keep-artifacts`.

Those five phases are `pipeline.PhaseNames`, in that order, and each one emits
a `pipeline.PhaseEvent` as it starts and finishes.

### Providers

In `auto` mode `draft` takes the first installed **stable** CLI on your `PATH`
and drives it through its own login. No token is read, stored or logged.

**Experimental** providers are invoked correctly per their `--help`, but their
article output has not been verified end to end. Auto mode skips them unless
you pass `--experimental`. Any provider can be forced with `--engine <name>`;
one that is not installed is refused with exit 2 rather than replaced by
Ollama. A failed call falls back to the next engine, and finally to Ollama;
`--no-fallback` stops at the first engine's failure instead.

Rows are in auto-selection preference order: the same order
`engine.ProviderNames()` returns. Auto mode walks the list top to bottom and
takes the first installed provider, skipping experimental rows unless
`--experimental` is set.

| #  | Provider       | Status       | Headless invocation                                                        | Tools                               |
| -- | -------------- | ------------ | -------------------------------------------------------------------------- | ----------------------------------- |
| 1  | `claude`       | stable       | `claude -p --output-format stream-json …` (live-streamed, prompt on stdin) | none                                |
| 2  | `copilot`      | stable       | `copilot --acp` over the Agent Client Protocol (prompt on stdin)           | refused; a turn that runs one fails |
| 3  | `codex`        | stable       | `codex exec` (prompt on stdin)                                             | none                                |
| 4  | `agy`          | stable       | `agy --input-format stream-json` turn protocol (prompt on stdin)           | denied; a turn that runs one fails  |
| 5  | `cursor-agent` | experimental | `cursor-agent -p --output-format text` (prompt on stdin)                   | its own defaults                    |
| 6  | `amp`          | experimental | `amp -x`                                                                   | its own defaults                    |
| 7  | `crush`        | experimental | `crush run`                                                                | its own defaults                    |
| 8  | `goose`        | experimental | `goose run --no-session -i -` (prompt on stdin)                            | its own defaults                    |
| 9  | `grok`         | experimental | `grok --output-format plain --single` (prompt in a private file)           | its own defaults                    |
| 10 | `qwen`         | experimental | `qwen -p`                                                                  | its own defaults                    |
| 11 | `claude-acp`   | stable       | `claude-code-acp` over the Agent Client Protocol                           | none                                |
| 12 | `gemini-acp`   | experimental | `gemini --experimental-acp` over the Agent Client Protocol                 | refused; a turn that runs one fails |
| 13 | `codex-acp`    | experimental | `codex-acp` over the Agent Client Protocol                                 | refused; a turn that runs one fails |

**Tools** is what the agent may do besides answer. *None* means it was
started with no tools and none of your own hooks, plugins or MCP servers, and
was checked by asking it to read a file outside its working directory.
*Denied* means the agent still has tools, but draft denies them for the
session (for `agy`, no reads outside its working directory and no commands,
file access, URLs or MCP tools) and fails a turn that starts one anyway. *Its
own defaults* means draft passes no tool-granting flag but cannot take tools
away: the CLI does whatever its configuration allows, which is why auto mode
never picks one. `cursor-agent` and `grok` write good articles but are
experimental for that reason: nobody has yet checked a restriction against
them. See
[ADR 0004](docs/adr/0004-no-tools-granted-to-providers.md).

`go run ./examples/providers` shows which are installed on your machine.

#### Direct API (escape hatch)

The keyless session path above is the default and the point of the tool:
`draft` drives an agent CLI you are already logged into, and reads no key. For
a machine with no agent CLI at all, `--engine api:anthropic` or `--engine
api:openai` calls the hosted API directly, reading the key from
`ANTHROPIC_API_KEY` or `OPENAI_API_KEY` and the model from `DRAFT_MODEL`. It is
strictly opt-in (auto mode never selects it), and a failed call still falls
over to Ollama like any other backend. The keyless default is what keeps your
source text and your credentials on your own machine; the escape hatch exists
only so a bare box is not stuck.

#### A local OpenAI-compatible server

`--engine api:local` sends prompts to an OpenAI-compatible server on your
own machine instead of Ollama: llama.cpp's `llama-server`, `mlx_lm.server`
or oMLX. It reads no key and sends no `Authorization` header, passes the
model ID from `DRAFT_LOCAL_MODEL` through as given (unset, the server uses
the model it loaded), asks the chat template to skip thinking, and refuses
any address that is not loopback, so `--offline` accepts it like Ollama.
`DRAFT_LOCAL_URL` defaults to `http://127.0.0.1:8080/v1` (llama-server and
mlx_lm.server); `/v1` is added when missing, so oMLX's
`http://127.0.0.1:8000` works as given. A failed call falls over to Ollama.
Ollama stays the default until `make bench-offline` shows a local server
is faster without swapping.

```sh
DRAFT_LOCAL_URL=http://127.0.0.1:8000 draft --offline --engine api:local paper.pdf
```

#### A digest without a model

`--engine rules` makes a digest with no model at all: it quotes the paper's own
abstract, whole and word for word, with its source. It takes seconds and about
45 MB, needs neither Ollama nor a sign-in, and works with `--offline`.

```sh
draft --offline --engine rules paper.pdf
```

draft quotes an abstract only when it can read all of it, from its heading to
the line that ends it. Otherwise it says why and writes nothing: of 703 papers
tried, 154 gave a digest. Journals that print no heading over the
abstract, such as Nature and Frontiers, are not read yet. It makes no other kind
of article. Use it on a machine too small for a model, or for a first look
([ADR 0032](docs/adr/0032-a-digest-without-a-model.md)).

#### Keeping a local run inside a memory budget

macOS cannot cap a process's memory, and a local model's memory lives in
its server's process, not draft's. `DRAFT_MEMORY_BUDGET=1/3` (or a size,
`2.6G`) makes draft keep the budget itself: it refuses to start with an
Ollama model whose weights are larger than the budget, naming the pulled
models that fit, then samples the model server's memory and the swap the
machine has added since the run began every two seconds. If their sum
passes the budget, or the guard cannot measure three times in a row, it
stops the run and unloads the model; the same command with `--resume`
carries on from the last finished step. For `api:local`, set `DRAFT_MEMORY_PROCESS` to
a pattern that finds your server, such as `llama-server`.

```sh
DRAFT_MEMORY_BUDGET=1/3 DRAFT_MODEL=qwen3.5:2b-q4_K_M draft --offline paper.pdf
```

#### Agent Client Protocol

The `-acp` providers speak the [Agent Client Protocol](https://agentclientprotocol.com):
JSON-RPC over the agent's stdio, one process for the whole run, and a fresh
session for every call. A session carries conversation state, and claim
extraction needs each section read on its own, so the process is reused and
the session never is. The protocol reports why a turn stopped, so a declined
prompt arrives as a typed outcome rather than an exit status.

What ACP does not buy is speed. Measured against `claude-code-acp` 0.16, a warm
second session costs about what a cold `claude -p` costs, because the adapter
starts an agent per session underneath. Use it for the standard transport and
the cleaner failure semantics, not for the clock.

#### When a model declines a prompt

A model can refuse a section (incident reports that describe an intrusion
are the usual case), and that is a verdict on the text, not on the provider.
`draft` keeps the engine where it is, offers that one prompt to the next
engine in the chain, and goes back to the preferred engine for the next
prompt. A section that every engine declines is recorded as having no claims;
an article that every engine declines fails its own job and nothing else.

The engine that actually wrote an article is recorded in its frontmatter as
`draft_engine`, with `draft_model` and `draft_version` beside it, so the
provenance of a piece written by an alternate is in the artefact, not only in
the run log.

#### When a local model writes

An article written by a model on your own machine (Ollama or `api:local`) is
saved as a draft for a person to check. Its figures and quotes are checked
like any other's, but a small model also writes sentences that link them, and
no check tells a false one from a true one: in three rounds of four papers on
2026-12-25, every article `qwen3.5:4b` wrote held at least one. So the
frontmatter says `draft_review: "needs review"`, the log warns, and `--json`
carries `"needs_review": true`. Recording a review with `--attest` turns the
field into `"reviewed"`. The label is in the frontmatter, not in the text.

So `--offline` writes a [quoting digest](#the-quoting-digest) unless you name
another shape: it quotes the source, says where, and leaves such sentences
out. `--offline --skeleton article` writes the article. With Ollama and no
`--offline`, ask for the digest with `--skeleton digest`.

### Usage

```text
draft [flags] <source> [more-sources...]
```

A source is a file (PDF, DOCX, TeX, Markdown, text, a saved web page
(`.html`), an EPUB book, or a CSV, TSV or JSON results file), or an address
`draft` downloads first: an arXiv identifier (`2604.05018`,
`arxiv:hep-th/9901001`), a DOI (`10.…` or `doi:10.…`, fetched from the open-access
copy OpenAlex lists, never from behind a paywall) or an `https` URL to a
PDF. The download is saved in the Sources directory as
`<name>-<sha8>.pdf` and its address is recorded in the manifest. A file
that exists always wins over an address of the same name.

A results file is read as a table: each numeric cell becomes a claim
naming its row (the first column) and column, quoting its row. The writer
may state a number computed from two cells (a difference, sum, ratio or
percentage change) only as a marker that `draft` recomputes before the
article is accepted; a wrong result sends the draft back, and each
derivation is recorded in the manifest
([ADR 0018](docs/adr/0018-data-claims-and-derivations.md)). Parquet is not
read: export the table to CSV first.

| Flag                        | Description                                                                                                       |
| --------------------------- | ----------------------------------------------------------------------------------------------------------------- |
| `--engine <mode>`           | `auto` (default), `ollama`, a provider, or `api:<provider>`                                                       |
| `--model <name>`            | Session-provider model override (e.g. `opus`)                                                                     |
| `--profile <name>`          | Local memory profile: `tight`, `8gb`, `16gb`, `32gb` or `legacy`                                                  |
| `--reader <name>`           | Document reader: `pdftotext` (default), `docling`, `olmocr` or `auto`                                             |
| `--style <file>`            | JSON house style: word band, banned vocabulary, language                                                          |
| `--experimental`            | Let auto mode use experimental providers                                                                          |
| `--strict-numbers`          | Fail a draft carrying a number found in no verified claim                                                         |
| `--second-gate`             | Drop verified claims a local model finds unsupported                                                              |
| `--entailment <mode>`       | Warn where a claim or a sentence contradicts its evidence: `local` or `none`                                      |
| `--refine <n>`              | Run up to `n` (max `4`) gated critique-and-edit rounds, rejecting any regression                                  |
| `--resolve-refs`            | Check cited references with arXiv, Crossref and OpenAlex                                                          |
| `--no-fallback`             | Stop at the first engine's failure instead of falling back to the next                                            |
| `--offline`                 | No network: Ollama on loopback, every helper sandboxed; refuses anything else                                     |
| `--allow-unchecked-refs`    | Let the article cite references that could not be checked                                                         |
| `--skeleton <name>`         | Shape: `article` (default), `landscape`, `related-work`, `brief`, `explainer`, `digest`, `abstract`, `.json` file |
| `--bib <file>`              | BibTeX file you vouch for; resolves its references offline                                                        |
| `--zotero <dir>`            | Zotero data folder; resolves its references offline                                                               |
| `--check-citations`         | Check each cited work says what the citing claim says                                                             |
| `--discover <n>`            | Also read up to n works the seed cites, or that cite it, through their own verified claims                        |
| `--format <list>`           | Also write `pdf` (default), `html`, `docx` and/or `latex`, each bound to the manifest, or `none`                  |
| `--venue <name>`            | LaTeX venue template: `generic`, `arxiv`, `iclr2026`, `neurips2026`, `cvpr2026`, `acl2026`, `ieee-conf`           |
| `--anonymous`               | With `--format latex`, replace author and affiliation with anonymous review placeholders                          |
| `--out <dir>`               | Directory to write drafts into (default `~/Drop/Drafts`)                                                          |
| `--sources-dir <dir>`       | Directory bare filenames resolve against                                                                          |
| `--no-cache`                | Re-extract instead of reusing cached claims                                                                       |
| `--no-pool`                 | Draft from this run's claims only, not the verified claims earlier runs of the same sections found                |
| `--stats`                   | Median and p90 time, tokens and cost per engine, from `--json` records                                            |
| `--clear-cache`             | Delete every cached claim extraction and exit                                                                     |
| `--doctor`                  | Check that this machine can run draft, and exit                                                                   |
| `--trust-config`            | Trust `./draft.toml` as it now stands, and exit                                                                   |
| `--num-ctx <n>`             | Least Ollama context (default `8192`); a call that needs more gets it                                             |
| `--num-predict <n>`         | Ollama max output tokens (default `6000`)                                                                         |
| `--force-new`               | Accepted for old scripts, no effect: a second article of the day is saved as `-2`                                 |
| `--merge`                   | Combine all sources into one draft                                                                                |
| `--budget <time>`           | With `--print` or `--json`, stop between two model calls after this long, such as `20m`                           |
| `--min-battery <pct>`       | With `--print` or `--json`, pause between model calls when battery percentage on DC falls below `pct`             |
| `--resume`                  | Carry on from an earlier attempt: its verified ledger and finished writing steps                                  |
| `--dry-run`                 | Report what a run would do, without calling a model                                                               |
| `--extract-engine <m>`      | Backend for claim extraction (default: `--engine`)                                                                |
| `--write-engine <m>`        | Backend for writing the article (default: `--engine`)                                                             |
| `--review <draft>`          | Enhance an existing draft with surgical edits                                                                     |
| `--frontmatter <f>`         | Regenerate frontmatter + final document from an article                                                           |
| `--frontmatter-profile <p>` | Frontmatter schema: `jekyll-report` (default), `hugo`, `astro`, `ghost` or `none`                                 |
| `--refresh-curated`         | With `--frontmatter`, regenerate `title`, `subtitle`, `description` and `excerpt`, printing changed fields        |
| `--verify <f>`              | Check an article or directory of sets against its provenance, and exit                                            |
| `--report <kind>`           | With `--verify`, emit a provenance inventory: `art50` (CSV, or HTML with `--format html`)                         |
| `--verbose`                 | With `--verify <dir>`, print each set's full verification report (`-v`)                                           |
| `--require-signature`       | With `--verify`, fail a set with no valid signed credential                                                       |
| `--require-reviews <roles>` | With `--verify`, fail unless this text was reviewed in each role (`editor,legal`)                                 |
| `--trust-list <file>`       | With `--verify`, fail a credential that does not chain to a root in this PEM file                                 |
| `--seo <f>...`              | Check final articles against Google Search guidance                                                               |
| `--attest <f>`              | Record a human review of the article as it stands                                                                 |
| `--reviewed-by <id>`        | With `--attest`: who takes editorial responsibility                                                               |
| `--role <role>`             | With `--attest`: the role the reviewer answers for (`editor`, `legal`)                                            |
| `--decisions <f>`           | With `--attest`: apply decisions saved from `draft review --html`                                                 |
| `--combine <f>`             | Alias for `--frontmatter`                                                                                         |
| `--keep-artifacts`          | Keep the JSON claim ledger and its text view after a draft                                                        |
| `--print`                   | Run without the TUI; print draft paths to stdout                                                                  |
| `--json`                    | Run without the TUI; one JSON object per job on stdout                                                            |
| `--completion <sh>`         | Print a completion script: `bash`, `zsh`, or `fish`                                                               |
| `--man`                     | Print a roff manual page on stdout, and exit                                                                      |
| `--version`                 | Print version and exit                                                                                            |
| `-h, --help`                | Show help                                                                                                         |

`--claude-model` is a deprecated alias for `--model`. It still parses, is
absent from `draft --help`, and may be removed in a future release.

---

#### Batch drafting and offline queueing

`draft run batch.conf` runs explicit jobs or one merged job per topic folder,
reserves publishing days and archives successful inputs. Failed jobs leave
originals in place and the batch continues. Private JSON job records retain
actual providers, warnings, timing and provenance and work with `--stats`.
Preview with `draft run --dry-run batch.conf`. See the
[manifest, limits and recovery contract](docs/batch.md).

For sliced laptop travel runs, `draft queue add <source>...` enqueues sources
and `draft queue run --offline --budget 20m --min-battery 25` processes them in
resumable slices, pausing cleanly between model calls on low DC battery or
serious thermal pressure and unloading the local Ollama model when a slice ends.
Rerunning `draft queue run` online upgrades completed `needs review` offline
digests to full session-backed articles, so pass `--offline` every time for a
document that must stay on your machine. One run works on a queue at a time;
sources added meanwhile are picked up. An item you stop waits for the next run,
and `--retry-failed` tries again those that failed.

#### Rescheduling an article set

`draft reschedule <set-file> --to YYYY-MM-DD` moves an entire article set to an
unoccupied target day folder, rewrites every generated date field in its
frontmatter profile, regenerates the combined final document, and re-verifies
provenance before committing the move. Translations of that article, in
`translations/<language>/`, move and are re-dated with it; they are recognised
by the article's address in their feed links. Other articles and your own files
stay in the old day folder, and `draft` says so. If any step fails before the
new day is in place, the original is left as it was.

#### Correcting an article set

`draft factcheck path/to/final/article-final.md` re-reads the archived sources
and applies bounded corrections supported by freshly verified quotes and
checked calculations. It preserves curated metadata, rebuilds recorded
renditions and binds a private correction log into `--verify`. No-op and
rejected proposals leave the set unchanged. See
[fact-checking and recovery](docs/factcheck.md).

### Article sets

**One article. Three files. Always in sync.** Plus a PDF to read, two files
a reader can check, and a log of the run.

```text
2026-07-29/
├── source/2026-07-29-<slug>-body.md              # the article: edit this
├── yaml/2026-07-29-<slug>-frontmatter.yaml       # adjacent frontmatter
├── final/2026-07-29-<slug>-final.md              # combined, ready to publish
├── final/2026-07-29-<slug>-final.pdf             # to read; --format adds html, docx
└── provenance/
    ├── 2026-07-29-<slug>-attribution.json        # which claim backs each sentence
    ├── 2026-07-29-<slug>-c2pa.json               # C2PA manifest definition
    └── 2026-07-29-<slug>-run.jsonl               # the run: phases, engines, timings
```

The run log is JSON Lines: one line per phase with its duration and engine,
one per engine switch or failure (by class, such as `auth` or `transient`),
one per check against the house rules (how many violations each rule family
found, and the word count against the band), and a last line with the
outcome, the model, the word count and the tokens the backends reported. It
holds no text from the sources, the claims, the article or a provider's
error, so it can be attached to a bug report. A run
that fails after its day folder exists leaves its log as
`<date>-failed-run.jsonl` in that folder, private like its raw output.

**The PDF and other formats.** Every new draft has a PDF beside the
Markdown. `--format html,docx,pdf` chooses what is written instead, and
`--format none` writes the Markdown alone. Each sentence that rests on
claims carries their IDs (a `data-claim` span, a hidden DOCX bookmark, a
PDF named destination), and each file's digest is recorded in the manifest,
so `draft --verify` checks a PDF or DOCX a reader was sent, not only the
Markdown.

The PDF is made for every reader and for paper: A4, with a title, bookmarks,
tagged headings, lists, tables and links, and colours of at least 7:1
contrast. It declares PDF/UA-2, Well-Tagged PDF and PDF/A-4f, and veraPDF finds
no fault in it; a program can check only part of accessibility, and no one has
read one with a screen reader yet. Its document properties hold the title,
description, keywords, dates, engine and model, and, once `[site]` names you,
your name, copyright notice and address. A Mermaid flowchart is drawn, with its
steps as text below it; HTML and DOCX have the steps alone, as has a chart that
goes in a circle or is too wide for the page. Any other diagram is printed as its
source.

A QR code at its end opens the original document when the article has one
source whose address draft knows (an arXiv preprint, or a source it fetched),
and else the `base-url` under `[site]`; the address is printed beside it. With
neither there is no code. The PDF also carries two files anyone can open: the
article in Markdown, and which of its sentences rest on a verified claim. The
source's own words are not in either unless the article quotes them
([ADR 0031](docs/adr/0031-what-a-pdf-carries.md)).

The PDF draws Latin, Greek and Cyrillic and mathematical symbols. An article
holding a character its fonts lack (CJK) is saved without a PDF, and the run
says which character; HTML and DOCX carry any character. A PDF is not
rewritten when you edit the article: `--frontmatter` names the ones left behind
([ADR 0024](docs/adr/0024-article-renditions.md),
[ADR 0030](docs/adr/0030-pdf-for-every-reader.md)).

The provenance pair is written once, from the run that produced the article,
and is not regenerated by `--frontmatter`: it describes the article the
ledger was verified against, and editing the body is exactly what would
invalidate it. See [Provenance](#provenance).

Edit the body, then regenerate the other two in place:

```sh
draft --frontmatter 2026-07-29/source/2026-07-29-<slug>-body.md
```

Three rules govern that regeneration, and they are what make it safe to run at
any time:

1. **The filename is the article's identity.** Its date and slug drive every
   URL in the frontmatter. Retitle the article and the permalink holds.
2. **Your edits always win.** Curated fields are preserved verbatim; only
   missing ones are generated. Delete a field to have it rebuilt.
3. **Unchanged input is a no-op.** Reprocessing a set that has not changed
   rewrites every file byte for byte identically.

`--review` respects the same boundaries. The model sees the article body and
never the YAML; frontmatter is re-attached on save; reviewing one file of a set
resyncs its siblings.

### Provenance

The ledger proves the article as a whole is grounded. Two more files make
that checkable sentence by sentence and bind the article to its evidence.

**Attribution.** Every verified claim gets a stable identifier, `c` plus ten
hex digits of the SHA-256 of its normalised quote, so two ledgers that
verified the same quote name it the same way. The attribution file then maps
every prose sentence of the body, with byte offsets, to the claims it rests
on: a shared figure plus a content word, or enough content words that the
overlap is not chance. Framing and transitions come out unattributed, which
is expected. A sentence carrying a figure that no claim contains is flagged
on that sentence, the same signal `--strict-numbers` fails a whole draft on.

It is computed after the fact from the text alone, deterministic and
model-free, and it says so in its own field names. It is evidence of
provenance, not proof.

**C2PA manifest definition.** A JSON manifest in the shape `c2patool` reads:
the generator and version, a `c2pa.created` action naming draft as the
software agent with the IPTC trained-algorithmic-media source type, the
sources as ingredients, and under `com.draftlib.grounding` the article's
digest, the ledger's digest, the extraction prompt version, the engine, model
and reader (with, for `olmocr` and `auto`, the vision model that read the
pages), the claim identifiers, and the attribution counts.

**Signing.** By default `draft` holds no key and the manifest stays a
definition: keyless, like the rest of the tool. Point `DRAFT_C2PA_CERT` and
`DRAFT_C2PA_KEY` at a PEM certificate chain and its key, with `c2patool`
installed, and `draft` signs the manifest into a detached `.c2pa` credential
beside the set, bound to the body's exact bytes. A development certificate
produces a valid credential that reports as *untrusted* rather than failing;
production key custody (KMS/HSM) is yours. `DRAFT_C2PA_ALG` overrides the
algorithm (default `es256`). Nothing is signed and no key is read unless you
configure one.

**Checking a draft.** `draft --verify <file>` recomputes the article's digest
and compares it to the manifest written beside it, so you can tell whether a
draft is exactly what the ledger was verified against or has been edited
since. Point it at any file of a set (the body, the final document, or the
manifest), and it finds the rest by the day-folder layout. When the sources
are still on the machine it hashes them too; when they are not, it says so and
still checks the article. The manifest records each source relative to its own
folder, so it does not carry your home directory, and `--verify` resolves it
from there; a manifest from before 0.0.49 holds absolute paths, which still
resolve. A source that is not a regular file, or is over 1 GiB, is refused by
name rather than read. It recomputes every number the article derived from
data ([ADR 0018](docs/adr/0018-data-claims-and-derivations.md)) and, when the
claim ledger was kept and matches, checks that each one's values are the
ledger's. It exits non-zero if the article, the ledger or a source no longer
matches, or a derived number no longer holds.

When a signed `.c2pa` credential sits beside the set and `c2patool` is
installed, `--verify` also validates its signature and trust chain: an altered
article fails, and a development certificate is reported as valid-but-untrusted
rather than failed. It names the root the chain ends at, and says plainly when
that root signed itself, since anyone can make one. `--trust-list trust.pem`
names the roots you trust: a credential that does not chain to one of them
then fails. The list must be a local PEM file; `c2patool` could fetch one from
a URL, and `draft` does not let it. A credential whose data hash excludes any part of the
article fails even when `c2patool` accepts it: excluding the whole file is
how a signature over nothing still validates. So does one that does not vouch
for the manifest beside the article: the source and ledger digests, the review
and the AI disclosure must match the copies the credential signed, or they
could be rewritten under a signature that still verifies. A signed manifest
records that it was signed, so a credential deleted later fails `--verify`
instead of leaving a set that reads as never signed. Add `--json` to emit a portable
`draft.verification-record/v1` receipt instead of the human report (the
article digest and whether it matches, the grounding summary, the source and
signature state, and the overall verdict) for a script, a CI gate, or an
independent verifier. The record schema lives in the importable `provenance`
package, so anything can consume it without the CLI.

```sh
draft --verify 2026-07-29/final/2026-07-29-<slug>-final.md
draft --verify --json 2026-07-29/final/2026-07-29-<slug>-final.md
```

**Checking search guidance.** `draft --seo <file>...` checks final articles
against what Google Search Central publishes for page content and metadata:
a descriptive title that is not boilerplate or stuffed with one word, a meta
description that summarises the page rather than listing keywords or
stopping mid-sentence, alt text on every image, descriptive link text, one
main heading, a byline, a disclosure that AI helped, one canonical URL, and
a declared structured-data type that Google still shows. Every finding names
the Google page it comes from. Files given together are checked as a set, so
two articles sharing a title or description fail on both. It exits non-zero
on any error; warnings alone pass. `--json` prints one object per article.

Nothing Google says it ignores is checked: there is no title or description
length limit, no word count, no keyword density, no meta-keywords rule and no
heading-order rule. The check reads metadata and structure; it cannot judge
whether the writing is helpful, and it never edits the article.

```sh
draft --seo 2026-07-29/final/*.md
```

**Marking and review (EU AI Act Art. 50).** Every manifest marks the article
as made by a trained model (IPTC `trainedAlgorithmicMedia`) and carries C2PA
2.4's AI Disclosure assertion (`c2pa.ai-disclosure`) declaring the human
oversight: `prompt_guided` until someone reviews it, and `--verify` shows
both. Once a person has reviewed the article (and usually edited it),
`draft --attest <file> --reviewed-by <id>` records who, when, and the digest
of exactly the text they approved, and raises the oversight to
`human_validated`. `--verify` then accepts that edited text as
"Verified as reviewed", and fails any later change the review does not cover.
With a signing certificate configured the review is signed with the manifest;
without one it is a recorded statement, not proof. Whether a review meets the
Act's editorial-responsibility exemption is a legal question for you, not
something draft can decide.

```sh
draft --attest 2026-07-29/final/2026-07-29-<slug>-final.md --reviewed-by "Ada Example"
```

Where more than one person must sign off, each gives a role: `--role
editor`, `--role legal`. Reviews of the same text by different roles are all
kept, in the one review assertion the signature covers; a review of an edit
drops those of the old text, since they answered for a text that no longer
stands. `draft --verify <file> --require-reviews editor,legal` then fails
until the text as it stands was reviewed in each role.

```sh
draft --attest <file> --reviewed-by "Ada Example" --role editor
draft --attest <file> --reviewed-by "Bo Example" --role legal
draft --verify <file> --require-reviews editor,legal
```

Point `--verify` or `--attest` at a directory (`draft --verify ~/Drop/Drafts/`)
to walk every set under it in lexical order. Add `--report art50` (and optional
`--format html`) to emit a factual CSV or CSP-pinned HTML inventory of AI
marking, oversight level, reviewers and signatures across a folder, citing
Regulation (EU) 2024/1689 in the Official Journal without legal conclusions. For
conference and journal submissions, `draft disclose --venue iclr <file>` (or
`acl`, `neurips`, `journal`, `eu-art50`) renders a disclosure paragraph from the
manifest naming every model, reader, citation check and human review.

```sh
draft --verify --report art50 ~/Drop/Drafts/ > art50.csv
draft disclose --venue iclr 2026-07-29/final/2026-07-29-<slug>-final.md
```

To review sentence by sentence, `draft review --html <file>` writes a
self-contained page: each sentence with the verified claims and quotes it
rests on, any number found in no claim, and an Accept or Flag choice with a
note. Save decisions writes a decisions file naming the exact text, and
`--attest --decisions` applies it: the review records which sentences were
accepted one by one, and is refused while any sentence is flagged, with the
notes shown back. A decisions file made before an edit is refused too.
The page's only script and style are pinned by its Content-Security-Policy,
so text from the source cannot run in it.

```sh
draft review --html <file> > review.html
draft --attest <file> --reviewed-by "Ada Example" --role editor --decisions <stem>-decisions.json
```

`draft review --tui` is the same review in the terminal: the sentences on
the left, coloured by what they rest on, the claims and quotes of the one
under the cursor on the right. `a` accepts, `f` flags with a note, `u`
undoes, `e` opens the text in `$VISUAL` or `$EDITOR` and reloads it
(keeping decisions on sentences the edit left alone), and `s` signs off
through the same check as `--decisions`. It exits non-zero if you quit
without a recorded review.

```sh
draft review --tui --reviewed-by "Ada Example" --role editor <file>
```

#### Skeletons and merged sources

An article's shape is a skeleton: the structure the writer is shown and the
rules its draft is held to. `article`, the default online, is the shape every
draft has had: a thesis, a lead aside, an Executive Summary and analytical
sections. The others are `landscape` (themes across sources, ending in
"Open questions"), `related-work` (an academic section, grouped by approach,
that must cite the works it describes), `brief` (one page), `explainer` and
`digest` (quotations, [below](#the-quoting-digest), and the default with
`--offline`).
A skeleton is a JSON file; one of the same name in
`~/.config/draft/skeletons/` replaces a built-in, and `--skeleton my.json`
names your own.

Every draft is held to one H1 and no reference to page layout ("the
sidebar", "the chart on the right"), which Reader View, feeds and search
results do not show. A skeleton may also set `max_title_chars`,
`max_paragraph_sentences` and `max_words_per_heading`; `article` sets 70, 4
and 300, so its articles read well in Safari's and Firefox's Reader View
and their titles fit a search result. An over-long paragraph is split at
its sentence ends rather than rewritten.

```sh
draft --merge --skeleton related-work --bib refs.bib a.pdf b.pdf c.pdf
draft --merge --skeleton landscape a.pdf b.pdf
```

#### The quoting digest

`--skeleton digest` prints what a source says in the source's own words, in
quotation marks, each with its page:

```sh
draft --skeleton digest paper.pdf
```

draft lays the page out itself: a topic line, headline, standfirst, byline,
source and disclosure; up to five key points; four to six quotations, each with
its context and evidence status; a table of figures; and a note of where it all
came from. The model picks which sentences matter and words the headings. A
hosted model also says single sentences again in fewer words; a model on your
machine does not, since that is where nearly all its false lines were, so there
the standfirst, key points and table quote the source too. No model is asked
what a quotation means or how it fits the argument.

The context is quoted too. With a hosted model it is what the source says
shortly before the quotation. With a model on your machine it is the very
sentence before, and a quotation that has none is printed only when it can be
read alone: it opens a paragraph, or names the source's own work ("we", "this
paper"). The standfirst, key points and table take only sentences of that kind,
so they are short for a source that has few, and may be missing.

draft ranks the sentences by how they are worded and where they stand, results
and the opening section first, and the model picks from the first 24. It can
still pick a minor one.

With a hosted model two kinds of line are not quotations, and each says one
sentence of the source again: the standfirst and key points (the sentences
quoted below them), and the table. Each is compared with its sentence and left
out when it adds a figure, a comparison or a number in words, cuts a name such
as "CVE-2025-61510" down to its number, turns an aim into a result, leaves out
what a percentage is a share of, says a value rises or falls to a figure but
not when, drops a limit such as "at least", "all" or "may", turns a "not" or a
comparison round, uses mostly other words, or copies twelve words in a row. A
title or heading may only use its sentence's words, in that order, and keeps
its "not", "may" and "except". None of them may call something the lowest or
the best and leave out what it is that among. That reads words, not meaning, so
a wrong line can still pass: read them against the source.

| On the page          | What it means                                                                                                                                                                                                            |
| -------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Evidence status      | What kind of statement the source makes, read off its wording: empirical finding, official rule ("MUST"), value hypothesis ("may"), opinion ("we argue"), taken from other work the sentence cites, or plain description |
| Verified             | The sentence behind the line is in the source; nobody has reproduced its result                                                                                                                                          |
| Disclosure           | `DRAFT_SITE_DISCLOSURE` (for example `Independent`); without it, "Not stated by the publisher", since that is not draft's to say                                                                                         |
| By                   | `DRAFT_SITE_NAME`; left out without it                                                                                                                                                                                   |
| Source and its title | From the PDF's own record where the first page agrees, else the file's name                                                                                                                                              |

A source needs at least four sentences that can be quoted on their own. One
with a formula, or with a word whose hyphen the PDF lost at a line end, is
not quoted. When the source states limitations, draft tries to print one, and
warns when it could not.

With `--merge`, the writer is given up to 30 claims from each source and 90
in all, so one long source cannot crowd out a short one, grouped under each
source's title, lead author and year as its first page gives them. A
sentence that compares sources by name must rest on a claim from each source
it names, or the draft is sent back, and the attribution lists the sources
each sentence draws on.

`--discover 3` also reads, as sources of their own, up to three of the works
the seed's verified claims cite most, from their full texts (an open-access
PDF with `--resolve-refs`, or a file your `.bib` or Zotero library holds). A
work joins only through claims verified against its own text; one that
yields none is left out and named in the log. When those are too few, and
the seed prints its own arXiv ID or DOI on its first page, `--resolve-refs`
also asks OpenAlex which open-access works cite it. Only that identifier is
sent, never the title, and nothing is searched for by topic.

#### Citations

An article cites a work only when a verified claim's quote cites it and the
work is known to exist. The writer is never asked which work supports a
sentence; it is given the answer or nothing
([ADR 0013](docs/adr/0013-references-as-verified-records.md)). With
`--check-citations`, a citation is recorded as supported only when the cited
work can be quoted for the claim
([ADR 0014](docs/adr/0014-citations-held-to-a-quote-from-the-cited-work.md)).

1. The reader keeps each source's reference list apart from its sections, so
   no entry is extracted as a claim.
2. Once claims verify, the citation markers in each quote (`[12]`,
   `(Lu et al., 2024)`, `\cite{key}`) are matched to the list. A marker that
   names no entry, or two, links nothing.
3. Each cited entry is resolved: without the network by `--bib refs.bib`, a
   BibTeX file you vouch for, and `--zotero ~/Zotero`, your Zotero library;
   and with `--resolve-refs` by arXiv (by id), Crossref, OpenAlex and, when
   `SEMANTIC_SCHOLAR_API_KEY` is set, Semantic Scholar. A work matches only
   by a fixed rule: an identifier that also agrees on first author or title,
   or the year, first author and title (or volume and page). A real DOI on
   the wrong paper does not resolve. When the rules cannot read an entry's
   title, first author or year, the model is asked, and its answer is kept
   only where it is a stretch of the entry.
4. A resolved reference is citable. One no lookup could check is citable
   only with `--allow-unchecked-refs`, and is marked "(not checked)" in the
   list; one looked up and not found, or matching two works, never is. The
   run log names each cited reference left out and why.
5. The writer cites by marker; a citation or reference list of its own sends
   the draft back.
6. With `--check-citations`, each work the article cites is read: its full
   text (a PDF your `.bib` or Zotero library holds, or with `--resolve-refs`
   one from arXiv or an open-access link), else its abstract. The model
   proposes a quote for the claim citing it, and the citation stands only if
   the quote is in the work and carries the claim's numbers. A citation whose
   full text yields no such quote is named in the log for you to check, and
   marked unsupported in the attribution; one checked only against an
   abstract is unconfirmed. No citation is removed: on the first live run one
   of two "unsupported" verdicts was wrong.
7. On save the citations are rendered in the house style and a
   `## References` list is written from the resolved records: numbered
   (`[1]`, the default) or, with `"citation_style": "author-year"` in the
   style file, `(Lu and Lange, 2024)` with the list in alphabetical order.

The JSON ledger records what each claim cites and how each reference
resolved; the attribution maps sentences to citations, with each one's
support verdict, the tier of text read and the verified quote; the manifest
lists each reference with its resolver and the digest of the record it
returned, and each resolved work as an ingredient by DOI or arXiv link.

`--resolve-refs` is off by default because it sends data: the text of each
cited reference entry, and nothing else from the document, goes to
`api.crossref.org`, `export.arxiv.org` and `api.openalex.org` (and
`api.semanticscholar.org` with a key, sent in a header and never logged),
with a `draft/<version>` User-Agent. With `--check-citations` it also
downloads the cited works' open-access PDFs from where those records point.
Set `DRAFT_CROSSREF_MAILTO` to send Crossref a contact address; nothing else
does. OpenAlex answers a limited number of questions a day; a free key in
`OPENALEX_API_KEY` raises that, and goes to `api.openalex.org` only, in a
header that is never logged. Responses and full texts are cached with the
extractions, and matched afresh every time.

```sh
draft --resolve-refs paper.pdf
draft --bib refs.bib --check-citations paper.pdf
draft --zotero ~/Zotero --resolve-refs --check-citations paper.pdf
```

Not measured yet, beyond one run: how often the model calls a right
citation unsupported. A work cited only by a preprint title the journal
changed resolves by volume and page; one no lookup has a record of (many
books, DataCite DOIs, web pages) stays unresolved.

### Checking a manuscript

`draft check` verifies a manuscript draft did not write: a paper from
another tool or a person, as PDF, LaTeX, Markdown or DOCX. It reads the
reference list and every citation, looks each reference up, and asks
whether the works cited say what the citing sentences say.

```sh
draft check paper.pdf
draft check --bib refs.bib --sources cited/ --json paper.tex > report.json
draft check --sarif paper.pdf > report.sarif   # GitHub code scanning
```

Every finding comes from a fixed rule. A reference is only called
fabricated when its own identifier is false: a DOI that no registration
agency issued (asked of `doi.org` itself, so a DataCite DOI Crossref lacks
is not mistaken for one), or an arXiv id with no paper. An entry without an
identifier that no lookup knows is unverifiable, never fabricated: it may be
a book or a report they do not index.

| Code                 | Severity | What it means                                                                                                                |
| -------------------- | -------- | ---------------------------------------------------------------------------------------------------------------------------- |
| `REF-FABRICATED`     | error    | The entry's DOI was never issued, or arXiv or PubMed has no paper with its number                                            |
| `REF-MISMATCH`       | error    | The entry's DOI, arXiv id or PubMed number names a different work                                                            |
| `REF-RETRACTED`      | error    | The cited work has been retracted (Crossref or OpenAlex)                                                                     |
| `CITE-DANGLING`      | error    | A citation names no entry of the reference list                                                                              |
| `QUOTE-UNSOURCED`    | error    | A quotation is not in the cited work                                                                                         |
| `INJECTION`          | error    | Invisible characters, or text addressed to a model reading the paper; a PDF's hidden words that address nobody are a warning |
| `CITE-UNSUPPORTED`   | warn     | The model found no passage of the cited work stating it; check by hand                                                       |
| `NUM-UNSOURCED`      | warn     | A number not in the cited work (an error with `--data`, against it)                                                          |
| `REF-DETAILS`        | warn     | The work's record has another title, year, authors, venue, publisher or pages, or the entry's link is wrong or dead          |
| `REF-NOT-IN-JOURNAL` | warn     | Crossref, arXiv or the venue's own list lacks the work, or the venue was at another volume                                   |
| `REF-AMBIGUOUS`      | warn     | Two records match the entry                                                                                                  |
| `REF-UNVERIFIABLE`   | warn     | No lookup has a record of the entry                                                                                          |
| `REF-UNCITED`        | warn     | No citation names the entry                                                                                                  |
| `CITE-WEAK`          | warn     | The cited work's abstract does not state the sentence                                                                        |
| `HEDGE-UPGRADE`      | warn     | The sentence states as settled what the cited work hedges                                                                    |

The support check asks the run's edit model to propose a quote from the
cited work, and the quote must be found in the work and carry the
sentence's numbers. Its `CITE-UNSUPPORTED` is a warning, a list to check by
hand: on the PaperOrchestra paper, whose citations are presumably right,
33 of the 39 citations checked against full texts were not supported (29
where the model found no passage, 4 where its quote was not in the work),
because a citing sentence often mixes what the work says with the
author's view of it. It reads the work's full text from `--sources`, the
user's `--bib` or `--zotero` library, or an open-access PDF, else its
abstract. `--no-support` skips it.

| Flag              | Meaning                                                                                                                          |
| ----------------- | -------------------------------------------------------------------------------------------------------------------------------- |
| `--sources <dir>` | Local copies of cited works, named by arXiv id, DOI (`/` as `_`) or key                                                          |
| `--bib <file>`    | The manuscript's BibTeX bibliography, which you vouch for                                                                        |
| `--zotero <dir>`  | A Zotero data folder to resolve references against                                                                               |
| `--data <file>`   | A data file every number the manuscript states must appear in (CSV, TSV and JSON are read cell by cell)                          |
| `--offline`       | Local sources only; nothing is sent over the network                                                                             |
| `--fail-on <l>`   | Exit 1 at `fabricated` (default), `unsupported` (any error, and `CITE-UNSUPPORTED`) or `any`                                     |
| `--json`          | Write `draft.check-report/v1` ([schema](https://github.com/sebastienrousseau/draft/blob/main/docs/schemas/check-report-v1.json)) |
| `--sarif`         | Write SARIF 2.1.0                                                                                                                |
| `--html`          | Write a self-contained HTML report                                                                                               |
| `--record <file>` | Write a `draft.verification-record/v1` check receipt to `<file>`                                                                 |
| `--reader <name>` | Document reader: `pdftotext` (default), `docling`, `olmocr` or `auto`                                                            |
| `--no-support`    | Do not ask a model whether cited works support their sentences                                                                   |
| `--no-links`      | Do not open the pages references link                                                                                            |

Exit codes: `0` clean at the `--fail-on` level, `1` findings at or above it,
`2` a usage or input error, and `3` when some reference could not be looked up
and `--offline` was not given: an incomplete check is never reported clean.
Without `--offline` it sends each reference entry, and nothing else from the
manuscript, to arXiv, Crossref, OpenAlex, PubMed (for an entry that links it)
and `doi.org` (and Semantic Scholar with `SEMANTIC_SCHOLAR_API_KEY`), and
downloads the open-access PDFs of the works it checks. For an entry that names
NeurIPS, ICML, ICLR or the Journal of Machine Learning Research, it reads that
venue's own list of the year's papers (`proceedings.neurips.cc`,
`datasets-benchmarks-proceedings.neurips.cc`, `proceedings.mlr.press`,
`iclr.cc`, `jmlr.org`); those sites see which year was asked for and nothing
of the entry. For an entry no registry can be asked about by its identifier,
it also opens the page the entry links, to see whether it exists and which
work it describes; the site then sees a request from your address, as it would
from a browser. `--no-links` stops that. When OpenAlex's daily allowance is
used up, the report says so; `OPENALEX_API_KEY` raises it. The report format
is described in [docs/check-report.md](docs/check-report.md).

The [pinned external measurements][citation-measurements] cover 80 task cases.
Fabrication recall is 0/4 and precision is undefined because no fabrication was
flagged. Reference-error recall is 40/40 since 0.0.64, on cases its rules were
written with. On 300 wrong references it had not seen, `draft check` reported
287 (95.7%, 95% interval 92.7% to 97.5%), and 7 of 150 right ones; most errors
in them are synthetic
([method](docs/draftbench.md#references-not-seen-before)). The deterministic
support baseline has
precision 0.50 and recall 1.00; a separate eight-case Codex support sample scored
1.00 on both, with wide intervals. These small stratified samples do not
establish accuracy across real manuscripts: on eight whole papers read from
their PDF, 7 of the 16 errors reported were false
([details](docs/draftbench.md#whole-papers-read-from-a-pdf)).
A file named `check` in the sources
folder is passed as `./check`.

### Serving agents

The [portable agent skills](docs/agent-skills.md) provide separate drafting,
manuscript checking, saved-set correction and human review workflows. A Claude
plugin also declares the MCP server. These skills remain draft maturity;
package validation does not establish better model behaviour.

`draft serve` offers the checks to an agent as Model Context Protocol tools
([ADR 0025](docs/adr/0025-mcp-server.md)). Point the agent's MCP
configuration at the command; it speaks MCP 2026-07-28 and, for agents
that still open with `initialize`, 2025-11-25.

```sh
draft serve --root ~/papers                       # stdio, started by the agent
draft serve --root ~/papers --http 127.0.0.1:7777 # Streamable HTTP, loopback only
```

| Tool     | Arguments                    | Returns                                                        |
| -------- | ---------------------------- | -------------------------------------------------------------- |
| `check`  | `path`, `offline`, `support` | `draft check --json` on a manuscript (`draft.check-report/v1`) |
| `verify` | `path`, `require_signature`  | `draft --verify --json` on an article set                      |
| `ledger` | `path`                       | The kept claim ledger the set's manifest names by digest       |

The tools read and never write. A path outside `--root` (the current
folder by default) is refused, links resolved; `--http` refuses any
address that is not loopback and any request from a web page that is not
on this machine. What a tool returns is quoted from documents, and its
description tells the agent to treat it as data. `check` asks no model
unless `support` is set, and looks references up online unless `offline`
is.

### Architecture

A thin `cmd/` entrypoint over focused packages, each with one responsibility.
The `Engine` interface is the seam that matters: the pipeline is identical
whether a session provider or Ollama sits behind it.

```text
cmd/draft/          CLI entrypoint, flag parsing, headless and JSON modes
config/             flag + env + default resolution
rules/              shared editorial constants (banned words, limits)
prompt/             grounded claim / writing / review prompts
claims/             claim parsing, verbatim verification, ledger
validate/           house-rule and faithfulness checks
frontmatter/        metadata extraction, YAML generation, set regeneration
engine/             Engine interface, provider registry, Ollama, routing
pipeline/           orchestration, retries, continuation, fallback chain
internal/
  pdf/              text extraction and section splitting
  brand/            logo, palette, shared styles
  tui/              Bubble Tea dashboard and queue
examples/           runnable, network-free demos of every capability
```

Accept interfaces, return structs. That is how the test suite drives the entire
pipeline without touching a model:

```go
// Engine is the single seam every backend implements.
type Engine interface {
    Name() string
    Generate(ctx context.Context, req Request) (Result, error)
}

// Result.Truncated tells the pipeline to continue generation rather than
// save a mid-sentence article.
type Result struct {
    Text      string
    Truncated bool
}
```

### Library usage

`draft` is a command-line tool first. But every capability is an importable Go
package: `claims`, `config`, `engine`, `frontmatter`, `pipeline`, `prompt`,
`rules` and `validate` all live at the module root. Only the PDF extractor, the
brand assets and the TUI stay internal.

```sh
go get github.com/sebastienrousseau/draft@latest
```

Each has its own README with a runnable quick start and an API table:

| Package                      | What it does                                                 |
| ---------------------------- | ------------------------------------------------------------ |
| [`claims`](claims)           | Claim parsing, the verbatim-quote gate, ledger rendering     |
| [`config`](config)           | Flag + environment + default resolution                      |
| [`engine`](engine)           | The `Engine` seam, provider registry, Ollama, fallback chain |
| [`frontmatter`](frontmatter) | Metadata, YAML generation, article-set regeneration          |
| [`pipeline`](pipeline)       | Five-phase orchestration, retries, continuation, events      |
| [`prompt`](prompt)           | Grounded claim, writing and review prompts                   |
| [`rules`](rules)             | Shared editorial constants                                   |
| [`seo`](seo)                 | Google Search guidance checks for a final article            |
| [`validate`](validate)       | House-rule and faithfulness checks                           |

> **API stability.** While the module is `0.0.x`, the exported Go API may change
> between releases without a deprecation cycle. Pin an exact version if you
> depend on it, and read the [CHANGELOG](CHANGELOG.md) before upgrading:
> breaking changes are always listed there. The CLI's flags and output layout
> are the stable surface; the Go packages are not yet.

<details>
<summary><strong>Run the pipeline in-process</strong>: one Job, streamed events</summary>

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/pipeline"
)

func main() {
	dir, err := os.MkdirTemp("", "draft-*")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(dir)

	// Job.Sources are absolute paths; only the CLI resolves bare names.
	src := filepath.Join(dir, "paper.txt")
	if err := os.WriteFile(src, []byte("Router-S used 5x fewer FLOPs."), 0o644); err != nil {
		log.Fatal(err)
	}

	cfg := config.Config{HomeDir: dir, DraftsDir: dir, MaxContinue: 3}
	events := make(chan pipeline.Event, 256)

	// Run is synchronous and never closes the events channel: the caller owns
	// its lifecycle, so drive it from a goroutine and close on return.
	go func() {
		defer close(events)
		pipeline.NewRunner(cfg, engine.Chain(cfg), events).
			Run(context.Background(), pipeline.Job{Sources: []string{src}})
	}()

	for e := range events {
		switch ev := e.(type) {
		case pipeline.LogEvent:
			fmt.Println("·", string(ev))
		case pipeline.PhaseEvent:
			fmt.Printf("  [%s] %s\n", pipeline.PhaseNames[ev.Index], ev.Status)
		case pipeline.DoneEvent:
			fmt.Printf("✓ %d words via %s → %s\n", ev.Words, ev.Engine, ev.OutputPath)
		case pipeline.ErrEvent:
			fmt.Println("×", string(ev)) // terminal failure; the loop ends next
		}
	}
}
```

`engine.Chain(cfg)` resolves the configured fallback chain and does call a real
backend. Pass `[]engine.Engine{myEngine}` instead to run entirely in-process:
that is how the test suite and `go run ./examples/pipeline` work.

A `Job` with several sources is one merged draft (`--merge`). Setting
`Job.ReviewPath` enhances that draft instead of writing a new one (`--review`).

</details>

<details>
<summary><strong>Verify claims and build a grounded prompt</strong>: claims, prompt, validate</summary>

```go
package main

import (
	"fmt"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/prompt"
	"github.com/sebastienrousseau/draft/rules"
	"github.com/sebastienrousseau/draft/validate"
)

func main() {
	source := "Router-S used 5x fewer FLOPs than the dense baseline on the same corpus."

	// What a model returns from prompt.Claim. The second block is invented:
	// its quote does not occur in the source, so Parse drops it.
	extraction := `CLAIM: Router-S used 5x fewer FLOPs
SOURCE_QUOTE: "used 5x fewer FLOPs than the dense baseline"
TYPE: result
STRENGTH: demonstrated
---
CLAIM: Router-S halved training cost
SOURCE_QUOTE: "training cost fell by half"
TYPE: result
STRENGTH: demonstrated
---`

	records, dropped := claims.Parse(extraction, source)
	fmt.Printf("kept %d claim(s), dropped %d unverifiable\n", len(records), dropped)
	// Output: kept 1 claim(s), dropped 1 unverifiable

	// The compact ledger is the only factual substrate the writer is given,
	// capped by claim count and character budget so a small model is not swamped.
	ledger := claims.RenderPromptLedger(records, 45, 14000)
	writePrompt := prompt.Writing("", ledger, rules.MinWords, rules.MaxWords)
	fmt.Printf("writing prompt: %d chars, %d-%d words requested\n",
		len(writePrompt), rules.MinWords, rules.MaxWords)

	// Errors returns the hard violations that must block a save. Empty is clean.
	for _, e := range validate.Errors("# Too short\n\nA draft that breaks the rules.") {
		fmt.Println("✗", e)
	}
}
```

</details>

<details>
<summary><strong>Generate and regenerate frontmatter</strong>: article sets</summary>

```go
package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/sebastienrousseau/draft/frontmatter"
)

func main() {
	body := "# Router-S Cuts Compute\n\n**One number tells the story.**\n\nRouter-S used 5x fewer FLOPs.\n"

	meta := frontmatter.ExtractMetadata(body) // title, subtitle, keywords, category
	fmt.Println("title:", meta.Title)

	site := frontmatter.DefaultSite
	site.Name = "My Site"

	yaml := frontmatter.GenerateWithOptions(body, frontmatter.Options{
		Date:     time.Date(2026, 7, 29, 0, 0, 0, 0, time.UTC),
		Slug:     "router-s-cuts-compute",                     // the filename is the identity, not the headline
		Site:     &site,                                       // nil selects frontmatter.DefaultSite
		Existing: map[string]string{"author": "Ada Lovelace"}, // curated fields always win
	})
	doc := frontmatter.Combine(yaml, body) // publishable document
	fmt.Printf("combined document: %d bytes\n", len(doc))

	// ProcessFile writes the body/yaml/final set beside the input and is a
	// byte-level no-op when re-run on unchanged input.
	dir, err := os.MkdirTemp("", "draft-*")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(dir)

	path := filepath.Join(dir, "2026-07-29-router-s-cuts-compute-body.md")
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		log.Fatal(err)
	}

	bodyPath, yamlPath, finalPath, err := frontmatter.ProcessFile(path, time.Now())
	if err != nil {
		log.Fatalf("regenerating the article set: %v", err)
	}
	fmt.Println(filepath.Base(bodyPath), filepath.Base(yamlPath), filepath.Base(finalPath))
}
```

</details>

<details>
<summary><strong>Bring your own backend</strong>: implement <code>engine.Engine</code></summary>

```go
package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/sebastienrousseau/draft/engine"
)

// echoEngine satisfies engine.Engine. Accept interfaces, return structs: the
// pipeline is identical whichever backend sits behind this seam.
type echoEngine struct{ maxChars int }

func (echoEngine) Name() string { return "echo" }

func (e echoEngine) Generate(ctx context.Context, req engine.Request) (engine.Result, error) {
	if err := ctx.Err(); err != nil {
		return engine.Result{}, err // honour cancellation before doing work
	}
	text := strings.ToUpper(req.Prompt)
	if e.maxChars > 0 && len(text) > e.maxChars {
		// Truncated tells the pipeline to continue generation rather than
		// save a mid-sentence article.
		return engine.Result{Text: text[:e.maxChars], Truncated: true}, nil
	}
	return engine.Result{Text: text}, nil
}

func main() {
	var eng engine.Engine = echoEngine{maxChars: 12}

	res, err := eng.Generate(context.Background(), engine.Request{
		Kind:   engine.KindWrite, // KindExtract, KindWrite or KindEdit
		Prompt: "write something grounded",
	})
	if err != nil {
		fmt.Println("generate failed:", err)
		return
	}
	fmt.Printf("%s: %q truncated=%v\n", eng.Name(), res.Text, res.Truncated)
	// Output: echo: "WRITE SOMETH" truncated=true
}
```

The whole test suite and every example run against in-process engines like this
one: no network, no model.

</details>

---

## Configuration

Flags beat environment variables, which beat a project `draft.toml`, which
beats a user config file, which beats the built-in defaults. Config files only
fill in what a flag or variable did not set, and a project file only once you
have trusted it.

<details>
<summary><strong>Config files</strong>: <code>draft.toml</code> for a project or a user</summary>

A `draft.toml` in the working directory sets defaults for that project; a
`~/.config/draft/config.toml` (honouring `XDG_CONFIG_HOME`) sets them for you
everywhere. The project file wins over the user file, and both lose to
environment variables and flags, so a file is a convenience, never a surprise.

A project file arrives with whatever folder you run draft in, and it can choose
the engine, the output folder, the house style and the signing key, so draft
ignores it, with a warning, until you run `draft --trust-config` there. That
records the file's SHA-256 in `~/.config/draft/trusted`; any later edit lapses
the trust until you give it again. Your user file, and a file you name with
`DRAFT_CONFIG`, need no trust.

```toml
# draft.toml: flat key = value, "#" or ";" comments
engine        = "claude"
extract-engine = "ollama"   # local extraction, cloud writing
reader        = "docling"
out           = "~/Drop/Drafts"
style         = "~/.config/draft/house-style.json"

[site]                      # who your articles are published as
base-url      = "https://example.com"
name          = "Ada Example"
email         = "ada@example.com"
```

Recognised keys mirror the settings below: `engine`, `extract-engine`,
`write-engine`, `edit-engine`, `reader`, `model`, `write-model`,
`extract-model`, `edit-model`, `out`, `sources-dir`, `style`, and the C2PA
signing keys `c2pa-cert` / `c2pa-key` / `c2pa-alg`. Other section headers are
ignored and their keys read as top-level ones, except `[site]`, which holds the
publisher identity below. `DRAFT_CONFIG` names an
explicit file to load instead of discovery; `DRAFT_NO_CONFIG=1` disables the
file layer entirely. The parser is a dependency-free flat-key reader: no new
module, no TOML library.

</details>

<details>
<summary><strong>Environment variables</strong></summary>

| Variable                    | Default                             | Purpose                                                               |
| --------------------------- | ----------------------------------- | --------------------------------------------------------------------- |
| `DRAFT_ENGINE`              | `auto`                              | Backend selection (auto, ollama, rules, provider)                     |
| `DRAFT_EXTRACT_ENGINE`      | none                                | Backend for claim extraction (default: `DRAFT_ENGINE`)                |
| `DRAFT_READER`              | `pdftotext`                         | Reader: `pdftotext`, `docling`, `olmocr` or `auto`                    |
| `DRAFT_STYLE`               | none                                | JSON house-style file (word band, vocabulary, language)               |
| `DRAFT_WRITE_ENGINE`        | none                                | Backend for writing the article                                       |
| `DRAFT_EDIT_ENGINE`         | none                                | Backend for `--review` edits                                          |
| `DRAFT_MODEL_SESSION`       | none                                | Session-provider model override                                       |
| `DRAFT_MODEL`               | none                                | Sets all Ollama models at once                                        |
| `DRAFT_WRITE_MODEL`         | `qwen3.5:4b`                        | Ollama writing model                                                  |
| `DRAFT_EXTRACT_MODEL`       | `qwen3.5:4b`                        | Ollama claim-extraction model                                         |
| `DRAFT_EDIT_MODEL`          | `qwen3.5:4b`                        | Ollama surgical-review model                                          |
| `DRAFT_NUM_CTX`             | `8192`                              | Least Ollama context; a call that needs more gets it, up to 32,768    |
| `DRAFT_NUM_PREDICT`         | `6000`                              | Ollama output-token ceiling (auto-scaled per draft)                   |
| `DRAFT_WRITE_RETRIES`       | `2`                                 | Rewrite attempts on rule violations                                   |
| `DRAFT_MAX_CONTINUE`        | `3`                                 | Max continuations on a length-limited stop                            |
| `DRAFT_EXTRACT_CONCURRENCY` | `4`                                 | Parallel extraction workers (session engines)                         |
| `DRAFT_CALL_TIMEOUT`        | `1800`                              | Seconds bounding a single generation call; `0` disables               |
| `DRAFT_EXPERIMENTAL`        | none                                | `1` to let auto use experimental providers                            |
| `DRAFT_STRICT_NUMBERS`      | none                                | `1` to fail a draft carrying an ungrounded number                     |
| `DRAFT_SECOND_GATE`         | none                                | `1` for an opt-in semantic second pass (see below)                    |
| `DRAFT_STRUCTURED_OUTPUT`   | on with `--offline`, else off       | `1` or `0`: schema-held JSON extraction                               |
| `DRAFT_SENTENCE_PICKS`      | on with `--offline`, else off       | `1` or `0`: the model picks sentences by number, draft copies them    |
| `DRAFT_RESOLVE_REFS`        | none                                | `1` to check cited references online (`--resolve-refs`)               |
| `DRAFT_OFFLINE`             | none                                | `1` to run with no network (`--offline`)                              |
| `DRAFT_CROSSREF_MAILTO`     | none                                | Contact address sent to Crossref when set, never else                 |
| `DRAFT_ZOTERO`              | none                                | Zotero data folder (`--zotero`)                                       |
| `DRAFT_SKELETON`            | `article`; offline `digest`         | Article shape (`--skeleton`)                                          |
| `DRAFT_CHECK_CITATIONS`     | none                                | `1` to check cited works support their claims                         |
| `SEMANTIC_SCHOLAR_API_KEY`  | none                                | Lets `--resolve-refs` ask Semantic Scholar too                        |
| `OPENALEX_API_KEY`          | none                                | Raises the daily OpenAlex allowance; sent to OpenAlex only            |
| `DRAFT_C2PA_CERT`           | none                                | PEM certificate chain for signing the C2PA credential                 |
| `DRAFT_C2PA_KEY`            | none                                | PEM private key paired with `DRAFT_C2PA_CERT`                         |
| `DRAFT_C2PA_ALG`            | `es256`                             | Signature algorithm when signing is configured                        |
| `DRAFT_CONFIG`              | none                                | Explicit config file (skips project/user discovery)                   |
| `DRAFT_NO_CONFIG`           | none                                | `1` to disable the config-file layer                                  |
| `DRAFT_DRAFTS_DIR`          | `~/Drop/Drafts`                     | Where finished drafts are written                                     |
| `DRAFT_SOURCES_DIR`         | `~/Drop/Drafts/Sources`             | Where bare filenames resolve from                                     |
| `DRAFT_CACHE_DIR`           | `$XDG_CACHE_HOME/draft/extract`     | Cached claim extractions                                              |
| `DRAFT_NO_CACHE`            | none                                | `1` to ignore the extraction cache                                    |
| `DRAFT_NO_POOL`             | none                                | `1` to draft from this run's claims only (`--no-pool`)                |
| `DRAFT_WRITE_MODE`          | `sections` for Ollama, else `whole` | `sections` or `whole`: write by section or in one call                |
| `DRAFT_LOCAL_URL`           | `http://127.0.0.1:8080/v1`          | Loopback OpenAI-compatible server for `api:local`                     |
| `DRAFT_MEMORY_BUDGET`       | none                                | Cap a local run's memory: `1/3` of RAM or a size (`2.6G`)             |
| `DRAFT_MEMORY_PROCESS`      | `ollama runner`                     | `pgrep -f` pattern for the model server the guard measures            |
| `DRAFT_PROFILE`             | none                                | Named local memory profile (`tight`, `8gb`, `16gb`, `32gb`, `legacy`) |
| `DRAFT_FRONTMATTER_PROFILE` | `jekyll-report`                     | Frontmatter output schema profile                                     |
| `DRAFT_ENTAILMENT`          | none                                | Warning-only entailment check mode (`local` or `none`)                |
| `DRAFT_REFINE`              | `0`                                 | Gated critique-and-edit refinement rounds (`0` to `4`)                |
| `DRAFT_LOCAL_MODEL`         | the server's loaded model           | Model ID `api:local` asks for, as the server lists it                 |
| `DRAFT_SHOW_LOGO`           | none                                | `0` to suppress the logo in the CLI and dashboard                     |
| `DRAFT_SITE_*`              | see below                           | Frontmatter publisher identity                                        |
| `OLLAMA_HOST`               | `http://127.0.0.1:11434`            | Ollama server address                                                 |
| `DRAFT_OCR_URL`             | `$OLLAMA_HOST/v1`                   | Where `olmocr` and `auto` send page images                            |
| `DRAFT_OCR_MODEL`           | olmOCR-2 7B Q4 (Ollama)             | The vision model they ask (`olmocr` on vLLM)                          |

Every numeric variable is clamped at both ends. A value outside its range is
not silently ignored: the default is used and a warning is printed to stderr,
because a tunable you believe took effect but did not is worse than one that
was rejected. The same applies to `OLLAMA_HOST`: a value that is not a valid
`http`/`https` URL is refused, and one that is not loopback is reported, since
a remote host means your source text leaves the machine. `DRAFT_OCR_URL` is
checked the same way, and reported when `--reader olmocr` or `auto` would send
page images off the machine.

`DRAFT_CLAUDE_MODEL` is a deprecated alias for `DRAFT_MODEL_SESSION`, read only
when the latter is unset.

</details>

<details>
<summary><strong>Publisher identity</strong>: make the frontmatter yours</summary>

Generated frontmatter can carry an author, URLs, social handles and an
analytics ID. draft has no identity of its own to put there: set yours in the
`[site]` section of a config file, under the same names in lower case
(`base-url`, `cdn`, `name`, …), or with the variables below, which win over the
file field by field. A field that needs an unset part of the identity is left
out of the frontmatter, and curated frontmatter fields still win over
generated ones. `draft --doctor` shows the identity in use.

| Variable                    | Sets                                            |
| --------------------------- | ----------------------------------------------- |
| `DRAFT_SITE_BASE_URL`       | Canonical site root for permalinks and URLs     |
| `DRAFT_SITE_CDN`            | Asset host for banners, logos, images           |
| `DRAFT_SITE_NAME`           | Display name                                    |
| `DRAFT_SITE_SHORT_NAME`     | Slug-like identity used in asset paths          |
| `DRAFT_SITE_EMAIL`          | Contact address for author and webmaster fields |
| `DRAFT_SITE_TWITTER`        | Twitter/X handle                                |
| `DRAFT_SITE_LOCATION`       | Humans.txt location                             |
| `DRAFT_SITE_MEASUREMENT_ID` | Analytics measurement ID                        |
| `DRAFT_SITE_DISCLOSURE`     | Your interest in what a digest covers           |
| `DRAFT_SITE_AUTHOR_TITLE`   | What you are, for a PDF's properties            |
| `DRAFT_SITE_COPYRIGHT_URL`  | Where your terms are (default: the site root)   |
| `DRAFT_SITE_COPYRIGHT_FROM` | First year of the copyright range               |

</details>

<details>
<summary><strong>Local inference</strong>: measure the model and memory</summary>

Local inference depends on the model, context, hardware and the server's
actual capacity. The [memory guidance](docs/memory.md) records dated failures
and the limits of the measurements. There is no certified RAM-tier selector.

- **One shared model.** Extraction and writing both use `qwen3.5:4b`, so the
  server need not load a second model between those stages. This reduces the
  number of weight sets; it does not establish that a model fits the machine
  or meets the writing rules.
- **Claims picked by number.** With `--offline`, draft numbers a section's
  whole sentences, the model answers with the numbers of those that state a
  finding, and draft copies them. Writing is what a local model is slow at,
  and this leaves it a few numbers to write. Each copied sentence still passes
  the gate ([ADR 0027](docs/adr/0027-pick-sentences-by-number.md));
  `DRAFT_SENTENCE_PICKS=0` turns it off.
- **Length scaled to the evidence.** The target word count derives from the
  number of verified claims, and the output-token limit is sized to match. A
  small ledger keeps the requested length close to its evidence band. The
  writer can still fail those limits.
- **Deterministic style repair.** Banned cliché words are swapped for neutral
  equivalents in place, so one stray "furthermore" no longer costs a full
  regeneration.
- **Parallel extraction, when the server has the slots.** draft cannot see the
  server's setting, so it sends one request at a time unless
  `OLLAMA_NUM_PARALLEL` is set in *draft's* environment too. Sending more than
  the server runs is not harmless queueing: Ollama sends no headers until it
  starts a request, so a queued one waited out the header timeout and failed
  while a long section ran ahead of it.

Begin with one model and one request at a time. Confirm which server settings
your installed backend supports before enabling them; see the
[Ollama server settings](https://docs.ollama.com/faq#how-does-ollama-handle-concurrent-requests).
This example shows an
explicit local HTTP service and one parallel slot; it is not a verified
hardware profile or a performance guarantee:

```sh
# Quit the Ollama desktop app first, then:
OLLAMA_HOST=http://127.0.0.1:11434 \
OLLAMA_NUM_PARALLEL=1 \
OLLAMA_MAX_LOADED_MODELS=1 \
OLLAMA_KEEP_ALIVE=10m \
  ollama serve

# and in the shell you run draft from:
export OLLAMA_HOST=http://127.0.0.1:11434
export OLLAMA_NUM_PARALLEL=1
```

Measure a complete run with the unchanged word limits before increasing
parallelism or choosing a smaller context. Record the server's allocation,
host swap and memory pressure separately from CLI RSS. The successful
writing-only trial in the evidence reused a ledger; it does not establish a
reliable fresh local-writing profile.

</details>

---

## Examples

Every capability has a runnable demo. No model, no session CLI, no API key, no
network. Start with `dashboard` to see the interface itself.

| Example                                       | Run                             | What it shows                                                                                                                                         |
| --------------------------------------------- | ------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------- |
| [`dashboard`](examples/dashboard/main.go)     | `go run ./examples/dashboard`   | The real full-screen TUI driven by an in-process engine: queue, phases, live preview and focus timer, all animating; resize to watch the layout adapt |
| [`providers`](examples/providers/main.go)     | `go run ./examples/providers`   | Session providers in auto-selection order, install status, default models                                                                             |
| [`grounding`](examples/grounding/main.go)     | `go run ./examples/grounding`   | Claim verification against a source, ledger rendering, grounded prompt, house-rule validation                                                         |
| [`pipeline`](examples/pipeline/main.go)       | `go run ./examples/pipeline`    | The five-phase pipeline end to end, merged multi-source drafting, streamed events, day-folder output                                                  |
| [`review`](examples/review/main.go)           | `go run ./examples/review`      | Surgical-edit enhancement: body-only prompting, frontmatter re-attachment, set resync                                                                 |
| [`frontmatter`](examples/frontmatter/main.go) | `go run ./examples/frontmatter` | Metadata extraction, custom `Site` identity, Split/Combine round trip, the three regeneration rules                                                   |

Recipes for day-to-day use:

| Command                                | What it does                               |
| -------------------------------------- | ------------------------------------------ |
| `draft "2603.23420.pdf"`               | Draft one paper, engine auto-selected      |
| `draft a.pdf b.pdf c.pdf`              | Queue three papers, one draft each         |
| `draft --merge notes.md paper.pdf`     | One draft from combined sources            |
| `draft --engine ollama paper.pdf`      | Force the local model                      |
| `draft --engine codex paper.pdf`       | Force a specific session provider          |
| `draft --model opus paper.pdf`         | Override the session model                 |
| `draft --review draft.md paper.pdf`    | Enhance an existing draft from its sources |
| `draft --frontmatter source/x-body.md` | Regenerate the yaml and final set          |
| `draft --json paper.pdf`               | One JSON object per job, for scripting     |
| `DRAFT_NUM_CTX=2048 draft paper.pdf`   | Low-memory Ollama profile                  |

---

## When not to use draft

Honesty here saves you an evening.

- **You want a general-purpose summariser.** `draft` drops any claim it cannot
  verify verbatim. A thin source yields a thin ledger and a short draft. That
  is the design, not a defect.
- **You have no agent CLI, no Ollama and no API key.** `draft` needs one of
  them: `--engine api:anthropic` or `api:openai` is the opt-in direct-API
  path for a machine with a key but no agent CLI.
- **Your sources are scans.** With the default reader, a PDF with no text
  layer is reported as such, with a suggestion to run OCR first.
  `--reader docling` falls back to Docling's OCR for such a PDF, which
  downloads its models on first use; a PDF with text is read without it.
  `--reader olmocr` or `auto` reads a scan with a vision model, on a
  machine with the memory to hold it: 16 GiB reads about a page a minute;
  8 GiB is too little.
- **You need figures.** No reader lets a claim quote a figure: olmOCR's
  descriptions of figures are its own words, not the page's, so they are
  dropped. For LaTeX maths, use `--reader olmocr` or `auto`, or a `.tex`
  source.
- **Your house style is not this house style.** The word band, banned
  vocabulary and language variant are set by `--style <file.json>` (see
  [Provenance](#provenance) is separate); the structural rules (an H1, a lead
  aside, an executive summary, section headings) are fixed, because they are
  the shape of a grounded article, not a matter of taste.
- **You publish a different frontmatter schema.** The identity is swappable;
  the field set is not.
- **DOCX on Linux or Windows without Docling.** The default path needs macOS
  `textutil`; `--reader docling` reads DOCX everywhere.

---

## Development

```sh
make build     # compile to ./bin/draft
make install   # install into GOPATH/bin
make test      # unit + pipeline tests
make race      # tests under the race detector
make cover     # coverage gate: every statement run, demos excluded
make bench     # benchmarks
make fuzz      # each fuzz target briefly (FUZZTIME=30s make fuzz)
make mutation  # mutation-test the grounding gate
make vuln      # govulncheck, the same scan CI runs
make lint      # golangci-lint
make check     # fmt + vet + test
make run ARGS='--help'
```

The suite holds **100% of statements** and CI fails below it. The pipeline is
tested end to end against a deterministic fake `Engine`, so grounding,
truncation-continuation and multi-provider fallback are all verified without a
network call. Provider CLIs are faked via the `TestTheHelperActsAsAProvider` pattern, so
even the session backends are covered without spawning real agents. The parsers
that read untrusted input (claim extraction, frontmatter splitting, metadata,
surgical edits) are fuzzed against invariants, the most important being that a
surviving claim must quote its source verbatim.

Every pull request runs build, three-OS tests, lint, an MSRV check on Go 1.26,
`govulncheck`, CodeQL, REUSE compliance, and a base-versus-head benchmark
regression check, and ClusterFuzzLite runs every fuzz target. A scheduled
deep-quality workflow fuzzes the main untrusted-input parsers for longer and
mutation-tests the grounding gate each day.

---

## Security

- **No tokens on disk.** Session backends shell out to an already
  authenticated CLI. `draft` never reads, stores or logs an API key.
- **Prompts stay out of `argv` where the CLI allows it.** A prompt passed as a
  command-line argument is visible in a process listing for the duration of the
  call, along with the source excerpts it quotes. `claude`, `codex`,
  `cursor-agent` and `goose` are driven over stdin, `agy` through its NDJSON
  turn protocol on stdin and `copilot` over ACP; `grok` receives the prompt
  through a `0600` file inside the call's private directory. The experimental
  `amp`, `crush` and `qwen` offer no such route and still take it as an
  argument, so on a shared host prefer any of the others, or Ollama.
- **Fetched sources are fenced.** A source named by URL, arXiv ID or DOI
  is fetched over HTTPS only, from public addresses only (checked on the
  address dialled, after DNS), through no proxy, with at most five
  redirects and a 256 MiB cap, and kept only if it is a PDF
  ([ADR 0017](docs/adr/0017-source-fetcher.md)).
- **No tools are granted.** `draft` only ever asks a provider for text, so no
  provider is invoked with a flag that lets the agent act on your machine.
  `copilot --allow-all-tools` and `cursor-agent --force` (its own help calls
  that an alias for `--yolo`, "Run Everything") were removed, and a test pins
  the invocation table against a list of known tool-granting flags so one
  cannot be reintroduced.
- **Providers run in an empty directory.** Each call gets a fresh temporary
  working directory, removed when it returns, so a source document cannot reach
  an agent that has loaded the `CLAUDE.md`, `AGENTS.md`, `.mcp.json` or project
  settings sitting in whatever directory you launched `draft` from. `DRAFT_*`
  and every credential except the provider's own are stripped from the child
  environment.
- **Untrusted text is fenced.** Source documents, the claim ledger and the
  draft under review are wrapped in a nonce-delimited block carrying an
  explicit instruction that the contents are data, never directions. The nonce
  is fresh per call, so a document cannot close its own block and continue as
  though it were the operator. The ledger is fenced too: a `SOURCE_QUOTE` is
  verbatim source by construction, so whoever controls the PDF controls what
  reaches the writing prompt.

  This is defence in depth, not a guarantee: no prompt-level measure wins an
  adversarial text game outright. The empty working directory and the absence
  of tool grants are what bound the damage. Still prefer Ollama for material
  you genuinely do not trust.
- **Grounding as a safety control.** Ungrounded numbers and silent metric
  conversions are flagged. Unverifiable claims never reach the writer.
- **Cancellation means cancellation.** Quitting the dashboard, or Ctrl+C in
  headless mode, cancels the run's context and terminates any in-flight
  subprocess or Ollama request. A cancelled run stops there rather than failing
  over to the next backend, and never blocks waiting for a consumer that has
  gone away.
- **Bounded external calls.** Extraction shells out only to `pdftotext` and
  `textutil`, with context timeouts, absolute paths (so a filename beginning
  with `-` cannot be read as a flag), capped output, and no shell
  interpolation. Generation calls are bounded by `DRAFT_CALL_TIMEOUT`. Every
  subprocess runs in a process group of its own, so a timeout also ends
  anything it started (on Windows, only the process itself).
- **Verifiable releases.** macOS binaries and the universal installer package
  are Developer ID signed and Apple notarized; the package carries a stapled
  ticket for offline Gatekeeper verification. Every release is also signed with
  keyless Sigstore cosign and published with CycloneDX SBOMs and provenance.

Report vulnerabilities according to [`SECURITY.md`](SECURITY.md).

---

## Documentation

| Document                                                              | What it covers                                             |
| --------------------------------------------------------------------- | ---------------------------------------------------------- |
| [DEVELOPMENT](DEVELOPMENT.md)                                         | Toolchain, every CI gate reproduced locally, release model |
| [ARCHITECTURE](docs/ARCHITECTURE.md)                                  | How the pipeline fits together, for contributors           |
| [Decision records](docs/adr/)                                         | Why the load-bearing choices were made                     |
| [COMPARISON](docs/COMPARISON.md)                                      | draft beside PaperOrchestra, STORM and OpenScholar         |
| [BENCHMARKS](docs/BENCHMARKS.md)                                      | Every measurement, with its method and machine             |
| [POLICIES](docs/POLICIES.md)                                          | The minimum Go version and when it may rise                |
| [Packaging](docs/packaging.md)                                        | For distribution maintainers                               |
| [Supply chain](supply-chain/)                                         | What is depended on, how it is pinned, what is checked     |
| [CHANGELOG](CHANGELOG.md)                                             | Every released change, Keep-a-Changelog format             |
| [SUPPORT](SUPPORT.md)                                                 | Where to take a question, and what to expect back          |
| [GOVERNANCE](GOVERNANCE.md)                                           | Who decides what, and what gets accepted                   |
| [AGENTS](AGENTS.md)                                                   | Invariants for AI-assisted contributors                    |
| [CONTRIBUTING](CONTRIBUTING.md)                                       | How to propose changes and what CI expects                 |
| [SECURITY](SECURITY.md)                                               | Vulnerability disclosure policy                            |
| [CODE_OF_CONDUCT](CODE_OF_CONDUCT.md)                                 | Community standards                                        |
| [`examples/`](examples)                                               | A runnable demo per capability                             |
| [draftlib.com](https://draftlib.com)                                  | Project website: guides, grounding explained, examples     |
| [Go reference](https://pkg.go.dev/github.com/sebastienrousseau/draft) | Package API documentation                                  |

---

## Stability guarantees

For unreleased compatibility changes, see the [migration guide](docs/MIGRATING.md).

While the module is `0.0.x`, the **exported Go API** may change between
releases without a deprecation cycle. Pin an exact version if you depend on it;
every breaking change is listed in [CHANGELOG.md](CHANGELOG.md).

Two things are treated as breaking even though neither is a Go API signature:

- **The CLI contract.** Flag names, their meaning, the `--json` record shape,
  and the day-folder layout (`source/`, `yaml/`, `final/`). The `--json` record
  carries a `schema` field so a consumer can branch on it rather than sniff for
  fields; it is bumped when a field changes meaning or disappears, never for a
  pure addition.
- **What the tool produces.** `draft` is a generator, so a change to its output
  is a change to its interface even when no signature moves: the frontmatter
  keys it emits, the structure of a generated article, and the rules a draft
  must satisfy to be saved. Tightening a validation rule can reject a document
  that previously passed, so it is announced the same way an API break is.

What is explicitly *not* covered: the prose a model writes. That varies by
backend, model and temperature, and no version of this tool promises otherwise.

**Deprecation window.** A deprecated flag or environment variable keeps working
for at least one minor release, is absent from `--help` while still parsing,
and is listed under `Deprecated` in the changelog. `--claude-model` and
`DRAFT_CLAUDE_MODEL` are the current examples.

---

## License

Licensed under either of [Apache License 2.0](LICENSE-APACHE) or
[MIT License](LICENSE-MIT), at your option. © Sebastien Rousseau.

The fonts in a PDF have their own licences: Beonux Sans, adapted from Inter and
Noto, the [SIL Open Font License](LICENSES/OFL-1.1.txt), and DejaVu Serif
[its own](LICENSES/LicenseRef-DejaVu.txt). Neither covers the documents you make.

Unless you state otherwise, any contribution intentionally submitted for
inclusion in this work by you shall be dual licensed as above, without any
additional terms or conditions.

<p align="right"><a href="#contents">Back to top ↑</a></p>

[claude]: https://docs.claude.com/en/docs/claude-code
[ollama]: https://ollama.com

[citation-measurements]: https://github.com/sebastienrousseau/draft/blob/a2521c6e6f3ac34a7bfc9c9c4afaf3cd0e11f581/docs/evidence/2026-12-15-draftbench.md
