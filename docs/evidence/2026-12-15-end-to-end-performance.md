# End-to-end measurements, 2026-12-15

Nine uncached runs used the signed application checkpoint `c7965b1`, whose
binary digest, paper digests, licences, parameters and raw observations are in
the [measurement record](https://github.com/sebastienrousseau/draft/blob/v0.0.60/docs/evidence/2026-12-15-end-to-end-performance.json).
The explicit local candidate was the installed `qwen3.5:4b` digest recorded
there; no model defaults changed and no weights were downloaded.

| Paper        | Engine | Wall seconds | Peak RSS MiB | Result              | Reported USD |
| ------------ | ------ | ------------ | ------------ | ------------------- | ------------ |
| 2402.00159v2 | claude | 117.535      | 186.5        | Completed           | 1.111225     |
| 2402.00159v2 | codex  | 315.189      | 119.2        | Completed           | Unknown      |
| 2402.00159v2 | ollama | 239.248      | 21.3         | Extraction deadline | Unknown      |
| 2502.18443v3 | claude | 88.417       | 179.8        | Completed           | 0.537693     |
| 2502.18443v3 | codex  | 249.625      | 114.3        | Completed           | Unknown      |
| 2502.18443v3 | ollama | 189.881      | 20.9         | Extraction deadline | Unknown      |
| 2510.19817v1 | claude | 67.788       | 195.1        | Completed           | 0.385209     |
| 2510.19817v1 | codex  | 189.439      | 133.9        | Completed           | Unknown      |
| 2510.19817v1 | ollama | 494.584      | 19.4         | Extraction deadline | Unknown      |

RSS covers the CLI and spawned helpers, excluding the already-running local
model server and remote inference. Each paper/engine pair has one observation;
there is no variance estimate or comparative speedup claim. Claude usage and
price are backend reports, not independently reconciled invoices. Codex did
not report usage or cost. Failed local runs are retained and never counted as
successful low-cost runs. Local electricity and subscription allocation remain
unmeasured.

Each command was `draft --engine ENGINE --reader pdftotext --no-fallback
--no-cache --json --out RUN_DIRECTORY PAPER.pdf`. Environment overrides were
`DRAFT_NO_CONFIG=1`, a new cache directory per run, `DRAFT_MODEL=qwen3.5:4b`
and `DRAFT_CALL_TIMEOUT=180`; the campaign imposed a 1,200-second run budget.
These limits are part of this protocol, not the default application settings.

The earlier 64-page attempt failed in 1.728 seconds because the configured
olmOCR-2 model was not installed. It returned no text and observed no
successful reader. Its reported selection count of 15 was not reproduced
with the actual native heuristic and is withdrawn. The
[16 December native attempt](2026-12-16-acceptance.md) selected 26 pages but
also failed to complete. Neither attempt establishes adaptive OCR throughput,
fallback performance or success on the long PDF.

RAM-profile recommendations remain unverified. Measurements on this machine
do not establish behaviour on separate 8, 16 and 32 GiB hosts.
