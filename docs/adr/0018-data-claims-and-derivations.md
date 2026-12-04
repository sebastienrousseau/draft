# 0018. Read results files as tables, and recompute every derived number

- **Status:** Accepted
- **Date:** 2026-12-04

## Context

draft could not ground a number in a results file. An article about an
experiment states figures from a CSV or JSON of results, and often a
figure computed from two of them: a difference in points, a ratio, a
percentage change. In the publishing session two such derived numbers
(7.9 and 36%) had to be fixed by hand, because nothing checked them; the
number check only asks whether a figure occurs in some claim, and a
derived figure occurs in none.

The invariant (ADR 0002) is that a fact reaches the writer only through a
quote found verbatim in its source. `claims.TableClaims` already turns each
numeric cell of a Markdown table into a claim naming its row and column,
quoting the row, through the same `Verify`.

## Decision

**Cells.** A `.csv`, `.tsv` or `.json` source is parsed by package `data`
and rendered as Markdown tables, which `TableClaims` reads; its claims
take `Kind: "data"`. The rendering is a pure function of the file's bytes,
so a quote that verifies against it verifies against the file. JSON is
read as an array of objects, an array of arrays (the first the header) or
an object of objects; a number keeps the text it is written with. Blocks
are at most 2,000 characters, each with its own header, so the section
splitter's cuts fall between blocks and no cell loses its column.

**Derivations.** Each data claim the writer is shown carries a value ID
(`VALUE: [d3f1a2b4c5] 0.82`). The writer states a computed number only as a
marker, `[= sub A B = 0.08]`, with `sub`, `add`, `ratio` or `pct`. Before
validation, draft recomputes each marker in exact rational arithmetic,
rounds it to the decimals the result is written with (halves away from
zero), and either replaces the marker with the result or sends the
article back with the right answer. Accepted results count as grounded
numbers, and each derivation, with the values it used, is recorded once,
however often the article repeats it, in the `com.draftlib.grounding`
assertion as `derivations`.

## Alternatives considered

- **A separate verifier over the parsed file.** It would duplicate
  `Verify` for one kind of record. Rendering to the table form the gate
  already checks keeps one gate.
- **Infer derivations in the validator.** Trying every operation over a
  sentence's values finds coincidental matches on short numbers, and
  accepts a figure the writer never meant as computed.
- **Let draft compute the number and the writer only name the
  operation.** It removes the check on the writer's arithmetic, but also
  the writer's control of precision; the writer's result, checked, does
  both.
- **Floating point.** 0.1 + 0.025 is 0.12499… in binary, so a correct 0.13
  would be refused. A rational is exact.

## Consequences

- `draft --verify` recomputes each recorded derivation, so an edited result
  fails verification. When the claim ledger was kept and matches its
  digest, it also checks each derivation's values against the data claims
  its IDs name, so an edit that keeps the arithmetic consistent (a value
  and its result moved together) fails too. The verification record
  reports both under `derivations`.
- The writing prompt gains the derive rule only when the claims carry
  values; every other prompt is byte-identical, so existing runs are
  unchanged. A change to the writing prompt still calls for
  `make corpus-live` (AGENTS.md).
- Parquet is not read. The standard library has no Parquet reader, and
  the format needs Thrift decoding and, in most files, Snappy or Zstd
  decompression; writing that in-house is a large parser of untrusted
  binary input, and the maintainer chose not to add a dependency for it.
  A Parquet table is exported to CSV first.
- A `|` in a cell is rendered as `¦`, since it would split the row.
- A cell with more than one number, or a decimal comma, has no value to
  derive from; its claim is still a claim.
- A results file is still sent to the extraction model like any source,
  which costs calls for claims the table already gives.
- The first column names the row; a file whose first column is an index
  reads as "For 3, accuracy is 0.82."
