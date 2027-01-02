# 0032. A digest can be made without a model

- **Status:** Accepted
- **Date:** 2027-01-01

## Context

An offline run needs Ollama and `qwen3.5:4b`, which grows to 5.6 GB in use. On
the 8 GB laptop `draft` is developed on, that left 5 to 9% of memory free, and
on 2027-01-01 one paper was stopped six times for want of it. The owner asked
whether `draft` should be made for smaller machines.

Since [ADR 0026](0026-quoting-digest.md),
[ADR 0027](0027-pick-sentences-by-number.md) and the work of 2026-12-30, a local
model writes none of a digest's sentences. It picks which sentences state
something, orders the best of them, and names a heading. Each is checked by
rules afterwards.

The first version picked sentences by their words. It was built, and read on
papers it had never seen: 15 of 43 digests were clean, in six sets (1 of 7, 3 of
6, 2 of 8, 2 of 6, 4 of 7 and 3 of 9). The others held a sentence on the method,
the field or another study among their findings. Each fault got a rule before
the next set was read, and the share stopped rising: a rule sees how a sentence
is worded, and each new paper words a method in a new way.

## Decision

- **`--engine rules` quotes the source's abstract, whole.** The authors chose
  those sentences and their order, so none stands out of its context. draft
  picks, orders and heads nothing.
- **Whole, or not at all.** The abstract runs from its heading to the line that
  ends it (keywords, the introduction). If a part cannot be read, has a garbled
  sign, raised print or a word that may have lost its hyphen, or does not reach
  its results or conclusion, draft says so and writes nothing.
- **The check is the same one.** Each part is a claim whose quotation is found
  word for word in its section. No claim pooled from another run is used.
- **It makes digests only.** It writes, checks and edits nothing, so any other
  shape, and any step that needs an editor, is refused with a message.
- **The record says so.** The manifest names the source type
  `algorithmicMedia` instead of `trainedAlgorithmicMedia` and has no AI
  disclosure. If a claim pooled from an earlier run came from a model, or a
  reader used one, the usual mark stays.
- **A person still has to read it.** It is marked for review as any local
  digest is.

## Alternatives considered

- **Fall back to it when memory is short.** Two runs of one command could then
  give different digests, and only the log would say why. Choosing it is one
  option on the command line.
- **A smaller model only.** `qwen3.5:2b` holds about 2 GB and still needs
  Ollama and a download. It stays possible with `DRAFT_MODEL`.
- **Write whole articles this way.** An article needs sentences of its own,
  which rules cannot write.
- **Single sentences of the abstract and conclusion.** Tried on 30 papers, it
  gave one digest: most have fewer than the four it needs.

## Consequences

- A digest takes seconds and about 45 MB where the small model took 2 to 5
  minutes ([measurements](../memory.md#what-1-january-2027-measured)).
- Of 703 papers, 154 give a digest under the final rules (105 of the first 473,
  43 of the 180 in sets 11 to 14 rerun with the rules they led to, and 6 of 50
  in set 15 after the small-caps fix), where choosing sentences gave 50 of 101.
  All 100 quotations of the first 446 papers were compared with a second
  reading of their PDF: each runs unbroken from the abstract's heading to what
  follows it. Compared with the publishers' own text, 71 quotations from PubMed
  Central differed by one character: a hyphen lost at the end of a line
  ("nonclinical" for "non-clinical"), now refused when no other place shows how
  the word is written. With these rules all 68 that are left match, and so do
  digests 4 to 13 of the fourteenth set.
- That second reading has the same blind spot as the first: both put raised
  print on the line, so 10 to the 6th became "106". Raised print is now found by
  its size and place on the page, and an abstract that has some is refused. Of
  74 digests, 6 had lost it.
- Read on papers it had never seen, in fifteen sets, at most 110 of 149
  digests were clean: 5 of 12, 9 of 14, 7 of 10, 6 of 8, 5 of 7, 7 of 9,
  8 of 11, 7 of 8, 4 of 5, 8 of 10, 7 of 8, 12 of 16, 7 of 10, 12 of 14
  (including ten clean digests in a row on the fourteenth set, digests 4 to
  13) and 6 of 7 on the fifteenth set. Two of the first set also had raised
  print on the line, which was not looked for then. Every fault was fixed by
  rule before the next set, including the single small-caps split
  ("BATCH B ENCH", 2612.50070) found on the fifteenth set.
  They were a title, author or year read wrongly or not at all, a title cut
  short or its opening capital lost, a hyphen, dash or space wrong at the end
  of a line, after a lowered figure or inside a small-caps compound, raised
  print, and a line or neighbouring column that is no part of the abstract.
  None was a sentence out of its context.
- The credits of 466 papers were compared with their publishers': 443 titles are
  right, 22 papers are not named, and 1 title differs by a slip in the
  publisher's own record. No first author is wrong, and "et al." stands where it
  belongs. At first the comparison had skipped the authors of papers from PubMed
  Central, "et al." and the year, and 4 authors and 12 "et al." were wrong. The
  year differs for 5 papers: eLife cites them by the year of their first
  version, and so does the digest.
- The largest gaps are journals that print no heading over the abstract (Nature,
  Scientific Reports, Frontiers) and abstracts with formulas in them.
- An abstract is what the authors say of their work. It can claim more than the
  paper shows, and the digest says whose words they are.
- The rules about what can be quoted alone stay, for the digests a model makes.
