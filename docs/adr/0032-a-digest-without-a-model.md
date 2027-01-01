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

## Decision

- **`--engine rules` makes a digest with no model.** Rules pick the sentences
  by their words, order them by how they say what came out and by the source's
  own title, and take a heading from a phrase the source repeats.
- **The checks are the same ones.** A claim is a quotation found word for word
  in its section, and every rule on what can be quoted alone applies.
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

## Consequences

- A digest takes seconds and about 45 MB where the small model took 2 to 5
  minutes ([measurements](../memory.md#what-1-january-2027-measured)).
- It can miss the finding a reader would name first, since rules know how a
  sentence is worded and not what it means. Of 101 papers, 51 had too few
  sentences it may quote; draft says so and writes nothing. Papers of
  mathematics are most of these.
- It is not good enough to be read on its own. On 2027-01-01, 15 of 43 digests
  of papers the rules had never seen read clean, in six sets: 1 of 7, 3 of 6, 2
  of 8, 2 of 6, 4 of 7 and 3 of 9. The others held a sentence on the method, the
  field or another study among their findings. Each fault got a rule before the
  next set was read, and the share has stopped rising: a rule sees how a
  sentence is worded, and each new paper words a method in a new way.
- Quoting single sentences of the abstract and conclusion alone was tried on 30
  papers and gave one digest: most have fewer than the four it needs.
- The rules now order and filter what a model picks too, so digests by a model
  improve with them.
