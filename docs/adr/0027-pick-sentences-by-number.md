# 0027. Have an offline model pick sentences by number

- **Status:** Accepted
- **Date:** 2026-12-26

## Context

Offline extraction took 38 to 55 minutes a paper on an 8 GB Mac, against two
minutes online. Timing single sections on 2026-12-26 showed why. `qwen3.5:4b`
reads about 170 tokens a second and writes 13, whatever the prompt, so an
extraction waits for what the model writes. A claim cost it 90 to 190 tokens:
the fact, then nearly the same sentence again as its quote, with the datamark
(two tokens in every gap) copied along although the prompt asks for spaces.

## Decision

Offline, draft numbers the whole sentences of a section and the model answers
with the numbers of those that state a finding, and their kind:
`{"facts":["3 metric","4 result"]}`. draft copies the sentence as both claim and
quote (`internal/picks`), and reads its strength from its own words. The
answer becomes the claims object a structured extraction gives, so the cache,
the claim pool and the gate are the same code as before, and the gate checks
each one against the section.

A number that does not climb ends the answer, and its length is capped by the
number of sentences, so a model that loops costs seconds.

## Alternatives considered

- **Speculative decoding** (llama.cpp's `ngram-simple` and `ngram-map-k`, which
  need no second model). Quotes are copied from the prompt, so it should suit
  them. On `qwen3.5:2b` it wrote 36 to 38 tokens a second against 31, a fifth
  more, and it needs a GGUF model where the default runs on MLX.
- **Forbid the mark in the quote** with a schema `pattern`. Ollama's MLX runner
  does not apply it: the marks came all the same.
- **Ask for one-line JSON** and nothing else. It saved a few tokens a claim.
- **One list of numbers for each kind.** Three tokens a claim, but the model
  gave the same sentence to several kinds and, on one section, 190 picks from
  40 sentences.
- **Offer every line.** The model picked page debris ("Attacker", "Figure 7.")
  as findings. Only whole sentences are offered now.
- **Other engines** (vLLM, MLC LLM, Magnitude, Unsloth). They serve many
  requests at once, spread mixture-of-experts models over memory tiers, or
  train; none changes what one dense 4B model has to write on this machine.

## Consequences

- A claim is a sentence of the source, not a restatement. It cannot misquote
  or add a figure, and the writer now restates it, so text close to the source
  is a risk the article's own checks have to carry.
- A finding spread over a table, a heading or a fragment is not offered.
  Tables are still read directly (`claims.TableClaims`).
- The numbered block is marked with `^`, which costs `qwen3.5` 1.6 times the
  plain text's tokens against 2.2 for `ˆ`, unless the section holds one.
- Of 50 planted instructions the model obeyed 7, against 13 before, and none
  passed the gate, against 3.
- Online engines keep writing claims: they were not measured this way.
  `DRAFT_SENTENCE_PICKS` turns it on or off for either.
