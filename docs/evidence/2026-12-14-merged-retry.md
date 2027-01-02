# Live merged retry check, 2026-12-14

P1.49 acceptance recording on the authored synthetic sources in
`pipeline/testdata/merged-retry/`. These describe fictional services and
are not evidence about real post-quantum deployments. The original
2026-12-09 PQC ledger was unavailable; this fixture is a reproducible
replacement, not a replay of that missing ledger.

The real `codex` session backend completed extraction and writing through
Draft's existing no-tools provider. The model was the session default;
the backend did not report token counts or cost. No fake engine supplied
any response. Claude was tried first and refused extraction because the
account had reached its weekly limit.

| Observation            | Result                                                      |
| ---------------------- | ----------------------------------------------------------- |
| Sources                | 2                                                           |
| Verified claims        | 40, with 0 dropped and 1 duplicate removed                  |
| Body words             | 2368                                                        |
| Word cap               | 3,000, unchanged default                                    |
| Write calls            | 1                                                           |
| Retries used / allowed | 0 / 2, unchanged default                                    |
| Duration               | 125.66 seconds                                              |
| Sentence attribution   | 105 of 151 sentences                                        |
| Hard validation        | Passed                                                      |
| Advisory               | One possible hedge-upgrade warning, retained in the run log |

This run establishes that one merged fixture passes within the default
budget. It needed no repair and is not an estimate of retry success rate.
Unit tests separately force failures and verify that the failed draft,
word-count corrections and claim-specific citation guidance reach a retry.
The live test is included in `make corpus-live`; set `DRAFT_CORPUS_RECORD`
to retain its request/response recording and draft artifacts locally.

SHA-256 of the captured inputs and outputs:

```text
51ab85ae16d65c5bd72347840a08d0d59799544c9c85bcf3b2a1583d8b3d29f2  routing.txt
c3713b26d6eba2cefb3339bb4be562d8073f0df8feac80bd066bdf24ef96c55a  caching.txt
302e3986b1b7d30c795eef5aa4c983f83cb8a77539998f6eadbbc83a9442bc6c  verified-claim-ledger.json
4b260c70bb6328860ae4f05ea775b2d54ff23cba7de2b55bfaeb5f9a93b1247b  final.md
721bb274ea2a3a07bcec1264049adcc6cf90861da12404c65573c71d0fb96f81  merged-retry.json
```

The full recording and artifacts from this execution are under
`/tmp/draft-work/live-merged-codex/`. The committed test and input fixtures
allow another authenticated backend run; model output is not deterministic.
