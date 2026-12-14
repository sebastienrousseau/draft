# Draft check measurement

P2.1 has an initial loader and scorer in `bench/check`. It scores
`REF-FABRICATED` findings against explicit gold labels, with confusion
matrices, precision and recall per versioned dataset and in aggregate.
Each proportion includes a 95% Wilson score interval. A zero denominator
is explicitly undefined. Missing predictions and duplicate or unknown
case IDs fail instead of changing the denominator.

The JSONL loader requires `id`, `manuscript`, `reference`, `fabricated`
(an explicit boolean), and `source` (`dataset@version`). Optional `support`
is empty, `attributable`, `extrapolatory` or `contradictory`; support labels
are retained but are not scored yet. Rows are limited to 1 MiB. Blank
lines are ignored and unknown fields fail.

For outside sets, `manuscript` and `reference` must contain HTTPS URLs,
with `manuscript_sha256` and `reference_sha256` holding the corresponding
SHA-256 digests. Source text is not stored. Dataset licences still need
review before fetching, evaluating or publishing results; the loader
cannot establish those permissions. No outside dataset is bundled or
claimed to have been evaluated.

Authored `synthetic@<version>` cases can contain text. The eight-case
fixture labels four references real and four fabricated by construction.
One false positive and one false negative give precision and recall of
0.75. Those numbers validate the scorer, not Draft's accuracy. The fixture
has no connection to real works or to CiteAudit or CiteCheck.

Run the loader/scorer tests with `go test ./bench/check`. The loader also
has a native Go fuzz target, included in `make fuzz`.

Remaining P2.1 work: review outside-set licences and pin URLs/digests,
connect actual `draft check` findings to case IDs, score support labels,
and publish per-set results through a nightly workflow with a measured
regression threshold. No accuracy or nightly compliance claim is made
by the initial infrastructure.
