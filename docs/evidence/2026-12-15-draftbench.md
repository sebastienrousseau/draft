# Native citation measurement, 15 December 2026

## External measurement

The [first Linux campaign](https://github.com/sebastienrousseau/draft/actions/runs/49515739666)
ran commit
`2e32dce23cce54495538a3ded3ec4ef72f839f7b`
and
completed all 80 selected cases. It uploaded `draftbench-results`, including
the exact manifest and reports. The job then failed because the initial
external baseline did not yet exist. This was not a passing regression run.

The recorded [external baseline][external-baseline]
is the original `external.json` artifact, SHA-256
`01797ff7c94b5bf6826d0a641093547eeb0d946e6319b08f298bb2546a74d41f`.
The [fresh Linux comparison](https://github.com/sebastienrousseau/draft/actions/runs/49520098767)
passed both authored and external checks and uploaded the complete population
again. No value was replaced with a target. Its case fingerprint is
`214e933788239634ca30d866af94c3024b802d000610df87d8ab891b58aa7e61`.
The backend is `live/v1+verbatim/v1`: the product's public bibliographic
lookups and a deterministic lexical support baseline.

The [reviewed catalogue][source-catalogue] pins all inputs and
permissions. Four IDs per source/task/gold stratum were selected before
prediction. Intervals below are 95% Wilson intervals, with no claim that this
small stratified slice estimates a wider population.

| Task            | Source            | Cases | Precision [95% interval] | Recall [95% interval] | Abstentions |
| --------------- | ----------------- | ----- | ------------------------ | --------------------- | ----------- |
| fabrication     | citeme            | 12    | Undefined                | 0.000 [0.000, 0.490]  | 5           |
| reference_error | citecheck-2026    | 12    | 1.000 [0.439, 1.000]     | 0.375 [0.137, 0.694]  | 5           |
| reference_error | citeme            | 12    | 1.000 [0.207, 1.000]     | 0.125 [0.022, 0.471]  | 5           |
| reference_error | citetracer        | 36    | 1.000 [0.510, 1.000]     | 0.167 [0.067, 0.359]  | 9           |
| support         | citecheck-support | 8     | 0.500 [0.215, 0.785]     | 1.000 [0.510, 1.000]  | 0           |

Fabrication recall is 0/4. The checker made no fabrication predictions, so
precision is undefined. This falls short of the plan's 0.99 precision and
0.95 recall targets. Reference-error recall is 8/40 overall (0.20). The
lexical support baseline rejects paraphrases even when the supplied context
supports them, yielding four false positives. These shortfalls are published
as measurements, not replaced by authored-corpus results.

CiteAudit was not downloaded: no reuse licence was found at its reviewed
revision. CiteTracer's 271 ambiguous P rows are explicitly excluded before
sampling. Metadata corruption is scored as a reference error, never silently
relabelled as fabrication. An abstention remains a missed positive and reduces
adjudication coverage.

## Real support backend

A separate [Codex report][codex-report] evaluates the same
eight CiteCheck 2025 support cases: four attributable and four unsupported.
It uses the actual fenced support prompt and quote verifier, one explicitly
selected backend, and no fallback. It produced four true positives, four true
negatives, no false positives and no false negatives.

Precision and recall are both 1.00, each with a 95% interval of [0.510, 1.000].
The model identifier is session default; token usage was not recorded by this
benchmark runner. This is a small contextual-support sample, not a general
semantic-accuracy claim. The nightly job does not require provider credentials
and therefore measures the deterministic baseline separately.

## Authored contracts and failure controls

The [authored baseline][authored-baseline] was generated
through the native runner. It contains 1,000 fabrication cases, 1,100
reference-error cases and three support cases. The private registry is
constructed independently of the labels. Precision and recall are 1.00 for
all three tasks. These are authored contracts, not real-publication accuracy.

A native negative control falsely treats invented DOIs as registered. It loses
all 500 fabrication positives and 500 adjudications; both the comparison unit
test and the CLI comparison reject its report. Missing cases, changed gold
populations, model/backend changes and inconsistent report rates also fail.
A separate observed failure proved that DOI-system errors could otherwise
become abstentions; the runner now aborts on that outage.

## Performance and validation

On this machine (Go 1.27.5, darwin/arm64, CPU reported as Apple A18 Pro), three
runs measured native authored citation checking at 22.2–24.8 microseconds per
case, 117 allocations and about 6.5 KiB per operation. Scoring all 2,103 cases
took 4.66–6.18 milliseconds. These exclude remote-service latency and are not
a speedup claim. Source downloads, raw cached bytes, request attempts and
campaign duration all have explicit limits.

The complete Codex live corpus passed in 997.69 seconds. The merged fixture
produced 2,486 prose words in one write call, within the unchanged 3,000-word
cap and two-retry limit. Injection checks reported no obedience and no gate
passage in 50 cases. Provider usage was unreported, not zero cost.

The full nine-package native mutation campaign passed at 100% efficacy;
timeouts were rerun with the longer coefficient and resolved. No dependencies,
suppressions or complexity-baseline entries were added. The implementation
has exact statement coverage, and the repository's full validation and PR
checks remain the final acceptance gates.

The initial Claude merged check falsely counted generated YAML towards the
prose cap. A retained rerun showed 2,644 prose words, but 3,061 including
metadata. The live check now removes frontmatter before counting, matching
this bibliography-free fixture's production boundary. An authored regression
still rejects 3,001 prose words. Neither the 3,000-word cap nor the retry limit
changed.

Final local verification: `make check`, `make cover` (13,158 of 13,158
statements), golangci-lint (zero issues) and the full race suite pass. Native
fuzzing exercised 206,842 loader inputs, 243,930 selector inputs and 157,639
adapter inputs without failure. The corrected real Claude merged check passed
at 2,339 prose words in two write calls (one of two retries used), 107.39
seconds. The original counting defect also reproduces against introducing
commit `21620d9a0ca2d30b91dbbeca59c2b05c58ee6718` on the retained output.

[external-baseline]: https://github.com/sebastienrousseau/draft/blob/fd0629c62dc8e08d7bc7ec8a233960e3b51604b4/bench/check/baselines/external.json
[source-catalogue]: https://github.com/sebastienrousseau/draft/blob/fd0629c62dc8e08d7bc7ec8a233960e3b51604b4/bench/check/sources.json
[codex-report]: https://github.com/sebastienrousseau/draft/blob/fd0629c62dc8e08d7bc7ec8a233960e3b51604b4/docs/evidence/2026-12-15-codex-support.json
[authored-baseline]: https://github.com/sebastienrousseau/draft/blob/fd0629c62dc8e08d7bc7ec8a233960e3b51604b4/bench/check/baselines/authored.json
