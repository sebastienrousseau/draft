# 0028. Gate iterative refinement on deterministic checks, never model scores

- **Status:** Accepted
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

Before any round replaces the current draft, `refine.Accept` compares
deterministic measurements before and after the candidate edits:

- hard style, structure and faithfulness errors (`validate.ErrorsWithSkeleton`
  and `validate.FaithfulnessWithOptions`);
- sentences carrying ungrounded numbers (`provenance.Attribute`);
- carried limitation count (`validate.LimitationCounts`);
- hedge-upgrade warnings;
- attributed sentence count.

Any worsening on any of those five axes rejects the round and keeps the
previous text. An AST test (`TestNoCodePathReadsAScore`) enforces that no
identifier, field or literal in `refine/` introduces a numeric score, rating or
grade. Every attempted round is recorded in the C2PA manifest under
`com.draftlib.refine`.

## Alternatives considered

- **LLM-as-a-judge rubric score.** Optimises fluency at the expense of caveats
  and is non-deterministic across runs.
- **Full-article rewrite per round.** Re-opens length drift and risks losing
  already-verified phrasing elsewhere in the draft.

## Consequences

- Refinement is monotonic with respect to deterministic grounding and
  limitation checks: an accepted round never drops a limitation or adds a hedge
  upgrade.
- Each round costs one edit-engine call, so `--refine` stays opt-in (`0` by
  default) until benchmarked across the full grounding suite.
