# Verifying AI-Assisted Research Manuscripts Before They Ship

*Draft blog post for owner review prior to publication.*

Reviewers, editors and research engineers now read manuscripts prepared with
language models every week. Banning tools outright rarely works, and trusting
fluent prose works even worse: a 4-billion-parameter local model or a frontier
coding agent can both turn a narrow benchmark win into a universal claim, invert
a latency comparison, or cite a real paper for the opposite of what its authors
found.

When we built `draft`, we treated manuscript generation and manuscript
verification as two halves of one contract.

## Gate the evidence before writing, not after

Asking a model to write a 1,500-word synthesis from a raw 40-page PDF asks it to
read, select, calculate and compose in one pass. Instead, `draft` splits the
source into bounded sections, wraps untrusted document text in datamarked
fences, and asks only for atomic claims paired with verbatim quotes. Code, not a
second prompt, checks every quote against the source section before the writer
ever runs.

On an offline 8 GB laptop (`--offline --profile 8gb`), `draft` goes one step
further: its quoting-digest skeleton selects verified source sentences by index
so every factual span in the draft comes straight from the verified quote, while
deterministic validators check comparison directions, negation and security
polarity, limitation retention and planted prompt-injection instructions.

## Audit manuscripts you did not write with `draft check`

Most manuscripts crossing a review desk were not produced by `draft`. Running
`draft check paper.pdf` applies the verification half on its own:

- **Reference resolution:** checks cited works against arXiv, Crossref and
  OpenAlex online, or offline against a vouched-for BibTeX file (`--bib`) or
  local Zotero database (`--zotero`).
- **Citation support and data checks:** verifies citing sentences against
  retrieved full texts or abstracts, and checks figures stated in prose against
  companion CSV, TSV or JSON result tables (`--data`).
- **Hidden-text prompt injection:** flags Unicode tag characters, invisible
  rendering operators (`3 Tr`, zero-size fonts, white-on-white runs) and
  divergences between `pdftotext` and layout extraction (`docling`) aimed at
  manipulating automated reviewers.
- **Portable receipts:** emits terminal diagnostics, GitHub Code Scanning
  `--sarif`, CSP-pinned `--html` reports, and `draft.verification-record/v1`
  JSON receipts (`--record`).

## Honest provenance and venue disclosures

Every `draft` article set carries sentence-level claim attribution and a C2PA
2.4 manifest recording the exact engines, models, readers and human review
attestations (`draft --attest`). From that manifest,
`draft disclose --venue iclr` (or `acl`, `neurips`, `journal`, `eu-art50`)
generates a factual disclosure naming every model used, and
`draft --verify --report art50` inventories AI marking, oversight level,
reviewers and signatures across a publication folder without making legal
conclusions.

Machine verification catches fabricated quotes, drifted numbers and broken
citations in seconds so human reviewers can spend their judgement on the science
itself.
