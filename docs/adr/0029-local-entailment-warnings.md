# 0029. Keep local entailment checks warning-only

- **Status:** Accepted
- **Date:** 2026-12-29

## Context

The verbatim quote gate (`claims.Verify`) proves that a claim's quote occurs in
the source section and contains the claim's numbers. It does not prove semantic
entailment: an extraction model can turn a hedged sentence ("may reduce tail
latency under nominal conditions") into a categorical claim ("proves lower tail
latency across all workloads") while quoting the hedged sentence verbatim.

At the same time, general LLM entailment judges sit near 80% F1 on
AttributionBench, so letting an uncalibrated entailment check silently drop
claims or block saves would violate invariant I2 and discard true findings.

## Decision

`draft --entailment local` (`DRAFT_ENTAILMENT=local`) runs a fast,
deterministic local check over already-verified `(Claim, SourceQuote)` pairs
after the verbatim gate. It checks three high-precision linguistic shifts:

1. negation flips between quote and claim;
2. hedged quotes restated as settled or demonstrated facts without a hedge;
3. narrowly scoped quotes universalised to `all` or `every`.

Findings are emitted strictly as warnings (`WarnEvent`). The check never adds a
claim, never removes a verified claim from the ledger, and never blocks an
accept decision.

## Alternatives considered

- **Drop flagged claims automatically.** `--second-gate` already offers opt-in
  model-based filtering; duplicating removal here would conflate advisory
  diagnostics with ledger filtering.
- **Require a local NLI model download.** Adds hundreds of megabytes of weights
  and extra RAM pressure on 8 GiB machines for checks that lexical modality
  rules catch in microseconds.

## Consequences

- Runs in microseconds offline with zero extra memory or network calls.
- Paraphrases that invert meaning without lexical negation, hedging or scope
  markers are not caught and remain subject to human review.
