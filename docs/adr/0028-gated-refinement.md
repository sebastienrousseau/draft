# 0028. Gate iterative refinement on deterministic checks, never model scores

- **Status:** Accepted, amended 2026-12-30
- **Date:** 2026-12-29

## Context

Multi-agent paper pipelines often iterate by asking a reviewer model for a
numeric score and optimising edits until the score rises. Under a numeric
reward, models drop stated limitations, soften caveats into categorical claims,
and add ungrounded transition prose because confident text scores higher with
an LLM judge than cautious text.

## Decision

`draft --refine N` (up to four rounds, `package refine`) runs an opt-in
critique-and-edit loop after initial validation passes. Each round asks the
edit engine for nameable editorial defects and unique, non-overlapping
find-and-replace edits grounded in the verified claim ledger.

The edited article goes through the same inspection a new one does. Then
`refine.Accept` compares the two results item by item, not by count: one
citation swapped for an invented one leaves every count as it was. A round is
refused when it:

- breaks a rule the text before it kept (style, structure, faithfulness,
  citations, planted instructions);
- drops a citation;
- adds a sentence no claim supports, or one with an ungrounded number;
- drops a stated limitation, or adds a hedge-upgrade warning;
- leaves fewer sentences attributed to a claim.

A refused round is then gone through edit by edit, and the edits that pass
without the others are kept; if none does, the text stays as it was. An edit that
drops a hedge of the text it replaces, or overstates or reverses it
(`internal/contrast`), is left out before that. An AST test (`TestNoCodePathReadsAScore`)
enforces that no identifier, field or literal in `refine/` introduces a numeric
score, rating or grade. Every attempted round is recorded in the C2PA manifest
under `com.draftlib.refine`.

## Alternatives considered

- **LLM-as-a-judge rubric score.** Optimises fluency at the expense of caveats
  and is non-deterministic across runs.
- **Full-article rewrite per round.** Re-opens length drift and risks losing
  already-verified phrasing elsewhere in the draft.

## Consequences

- An accepted round never breaks a rule, drops a citation or a limitation, or
  adds an unsupported sentence.
- Each round costs one edit-engine call and changes little (see below), so
  `--refine` stays opt-in (`0` by default).

## Measured

Three papers under CC BY 4.0, written with claude and `--refine 2`, on
2026-12-30. Each article was compared with itself before refinement, by reading
every change.

- **As first built, it changed nothing.** Six rounds proposed 32 edits, and each
  round was refused whole for one of them. Hence the second pass, edit by edit.
- **With that pass, one article gained a false certainty:** "appears consistent"
  became "is consistent". Hence the check of each edit against the text it
  replaces.
- **With both, six articles kept 18 of 30 edits.** They cut sentences that say
  nothing ("The bandwidth-dependent ranking should be read with that setting in
  mind") and made others more exact. One dropped "mostly", a word the check did not
  know and now does. No other change made a sentence less true.

The gain is small: a few sentences in an article of about 2,400 words, for one or
two more calls. A person has not judged the articles side by side.
