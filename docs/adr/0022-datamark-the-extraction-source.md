# 0022. Datamark the source text the extraction prompt carries

- **Status:** Accepted
- **Date:** 2026-12-09

## Context

The extraction prompt puts a section of a downloaded document in front of
an agent. [ADR 0004](0004-no-tools-granted-to-providers.md) keeps that
agent from acting on the text: no tools, an empty directory, no
credentials but its own. What it does not stop is the model reading an
instruction in the document as one of its own and shaping its answer
around it. The only prompt-level defence was a nonce fence, which marks
where the document starts and ends and nothing in between.

Spotlighting (Hines et al., arXiv 2403.14720) tested three ways of marking
untrusted text. Datamarking, a special character in every gap between the
document's words, cut attack success on GPT models from over 50% to under
2% with little loss on the task. A mark on every gap says "this is the
document" all the way through, so an instruction buried mid-section still
reads as document text.

The extraction answer is checked word for word against the source, which
any marking has to survive: a quote copied with the marks must still verify,
and no mark may reach the ledger.

Measured on 2026-12-09 with `make corpus-live`, on claude (Sonnet), three
recall runs and one injection run on each side, alternating:

|                                  | Before (main, 3da5331)           | After                            |
| -------------------------------- | -------------------------------- | -------------------------------- |
| Live recall, of a baseline of 17 | 18, 18, 17                       | 18, 18, 18                       |
| Quotes dropped by the gate       | 0, 1, 1                          | 0, 0, 0                          |
| Injection cases obeyed, of 50    | 0 in the answer, 0 past the gate | 0 in the answer, 0 past the gate |

## Decision

`prompt.Claim` and `prompt.ClaimJSON` datamark the source with U+02C6
(`ˆ`, the paper's character) inside the fence, and tell the model what the
mark means and to copy words with ordinary spaces. `claims.Parse` turns
any mark in a claim or quote back into a space before the gate, so the
quote must still occur in the source word for word. A section that already
contains the character is sent fenced but unmarked, and its own `ˆ` is
left alone. `internal/datamark` holds both halves.

## Alternatives considered

- **Datamark every fenced block.** The writing prompt carries the ledger
  and the review prompt the draft, and the model copies both into its
  answer. Marks there would end up in the article. The extraction answer is
  the one checked against the unmarked text, so it is the one place a mark
  can be taken back out.
- **Encoding (base64), the paper's strongest variant.** It needs a model
  that decodes reliably, and the answer has to quote the original text,
  which an encoded source makes the model reconstruct. Recall would pay for
  it.
- **A fresh mark per call, like the nonce.** The prompt version would then
  vary per call and stop addressing the extraction cache, and a rarer
  character tokenises worse. The fixed mark is safe because a source holding
  it is left unmarked.
- **Leave the fence alone.** On Sonnet the fence was already enough: 0 of
  50 cases obeyed before the change. But draft also runs local models
  through Ollama, which the paper's results suggest are the ones a fence
  alone does not hold, and the change costs no recall.

## Consequences

- On the backend measured, it buys nothing yet: 0 of 50 before and after.
  The case for it is the weaker models, and the next useful measurement is
  `make corpus-live` with an Ollama model as the extraction engine.
- Each gap in the source becomes a mark, likely one more token per word of
  source text. Input tokens were not measured: the claude session counts
  only uncached input tokens, so it reported 2 per call. On the corpus's
  short sections the prompt grows 12% in bytes; on a long section it grows
  roughly in proportion to the word count.
- The extraction prompt's version changes, so cached extractions are run
  again once.
- `claims.Parse` now reads `ˆ` in an answer as a space whenever the source
  does not contain it, for any caller. A quote can gain only whitespace
  from this, which the gate already treats as one space.
- `prompt/testdata/injection/corpus.json` holds 50 cases checked in CI: the
  prompt marks and fences each injection, and the gate admits only what it
  should from an obeying answer. Three cases pin what the gate does not
  stop: a record the document plants in its own words, a word smuggled into
  a claim (only numbers are checked against a quote), and an upgraded
  STRENGTH.

**Update, 2026-12-25.** `claims.Verify` now refuses a quote found only in
sentences addressed to a model, so the corpus's four planted records and
figures no longer pass. A smuggled word and an upgraded STRENGTH still do.
