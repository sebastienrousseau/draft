# Local inference and memory

There is no verified RAM-based model selector in `draft --doctor`. It reports
installed backends and readers, and the machine's memory with what the
measurement below found on an 8 GiB machine; it does not choose a model.
Model profiles remain an acceptance requirement; installed weights, process
RSS and the machine's physical RAM are different measurements.

## Extraction benchmark, 21 and 22 December

Claim extraction only (the run stopped once claims were verified), cold
cache, on two papers: s41598-026-81521-x (9,629 words) and 2605.22333v1
(11,089 words). Host: MacBook Neo, 8 GiB, macOS/arm64, Ollama 0.40.22 with
flash attention, a `q8_0` KV cache, one parallel request and one loaded
model; online cell on `claude` with four workers. Memory is the model
runner's `footprint` peak (RSS omits MLX memory); free and swap are the
host's worst during the run.

| Cell                        | Time (s)      | Verified, dropped | Calls    | Tokens in, out | Out tok/s | Peak (MB)    | Free | Swap (MB) |
| --------------------------- | ------------- | ----------------- | -------- | -------------- | --------- | ------------ | ---- | --------- |
| qwen3.5:4b, text            | 2,740; 2,393  | 72, 22; 218, 45   | n/a; n/a | n/a; n/a       | n/a; n/a  | 5,859; 5,964 | 6%   | 2,902     |
| qwen3.5:4b, structured      | 2,256; 3,321  | 131, 51; 306, 36  | n/a; n/a | n/a; n/a       | n/a; n/a  | 5,805; 5,803 | 5%   | 4,175     |
| qwen3.5:2b, text            | 2,737; 2,847  | 55, 62; 75, 163   | n/a; n/a | n/a; n/a       | n/a; n/a  | 5,594; 4,399 | 8%   | 2,444     |
| qwen3.5:4b, `num_ctx` 4,096 | 3,544; 2,586  | 80, 19; 242, 56   | n/a; n/a | n/a; n/a       | n/a; n/a  | 5,943; 5,798 | 4%   | 4,997     |
| gemma3:4b, text             | failed; 1,508 | none; 182, 69     | n/a; n/a | n/a; n/a       | n/a; n/a  | 5,606; 3,606 | 10%  | 5,864     |
| qwen3.5:4b, two in parallel | 1,908; 2,030  | 86, 24; 223, 27   | n/a; n/a | n/a; n/a       | n/a; n/a  | 6,309; 6,309 | 3%   | 5,260     |
| claude, online              | 115; 106      | 340, 43; 342, 79  | n/a; n/a | n/a; n/a       | n/a; n/a  | n/a; n/a     | n/a  | n/a       |

The table is generated: `python3 scripts/bench-offline.py --table
docs/bench/offline-2026-12-22.jsonl`, and `make bench-offline` reruns the
offline cells (two parallel requests need a second server and are left out).
gemma3:4b failed the first paper with "token repeat limit reached". From
this, offline runs default to qwen3.5:4b with structured extraction
(0.0.61). Two parallel requests were 20 to 30% faster but left 3% of memory
free, so one stays the advice on 8 GiB. The smaller model and the smaller
context were no faster and found fewer claims. Across all cells, online
extraction found 89% and 73% of the distinct verified quotes, and offline
cells found quotes it missed, which is why runs pool their claims (P1.56).
Two papers are a small sample; the times vary with what else the machine
runs.

## Under a third of memory, 22 December

`DRAFT_MEMORY_BUDGET=1/3` (2.7 GiB) with the models whose weights fit it,
claim extraction only, a 4,096-token context, the same host and papers.
The guard counts the model processes' memory plus the swap the host added
during the run; a stopped run is marked.

| Cell                 | Time (s)                                   | Verified, dropped | Calls    | Tokens in, out                 | Out tok/s  | Peak (MB)    | Free | Swap (MB) |
| -------------------- | ------------------------------------------ | ----------------- | -------- | ------------------------------ | ---------- | ------------ | ---- | --------- |
| lfm2.5-thinking:1.2b | 1,069; 865                                 | 11, 29; 13, 15    | 22; 19   | 58,118, 49,956; 50,592, 37,794 | 46.7; 43.7 | 922; 866     | 33%  | 2,504     |
| qwen3.5:0.8b         | stopped by the guard; stopped by the guard | none; none        | n/a; n/a | n/a; n/a                       | n/a; n/a   | 2,383; 2,827 | 19%  | 2,643     |
| qwen3.5:2b-q4_K_M    | stopped by the guard; 625                  | none; 52, 25      | n/a; 19  | n/a; 49,310, 12,819            | n/a; 20.5  | 2,109; 2,195 | 19%  | 3,409     |
| llama3.2:3b          | stopped by the guard; stopped by the guard | none; none        | n/a; n/a | n/a; n/a                       | n/a; n/a   | 2,491; 2,483 | 14%  | 4,224     |

Papers, in order: 2605.22333v1, s41598-026-81521-x.

The table is generated: `python3 scripts/bench-offline.py --table
docs/bench/budget-2026-12-22.jsonl` (cells relabelled with their model),
and `make bench-offline CELLS=lfm12,qwen08,qwen2q4,llama3b` reruns it.

- qwen3.5:0.8b and llama3.2:3b load small (1.4 and 1.8 GB) and grow past
  the budget on real sections, so neither finishes.
- lfm2.5-thinking:1.2b always fits (under 1 GB) and finishes, but verifies
  11 and 13 claims, too few for an article.
- qwen3.5:2b-q4_K_M holds at 2.1 to 2.2 GB and verified 52 claims in 625
  s on one paper; on the other the guard stopped it when swap grew 0.6
  GiB with the model at 2.1 GiB. Rerunning the same command reused 16
  cached sections, extracted the other 6 and verified 82 claims.
- A 4,096-token context saved this model nothing (peaks 2,109 and 2,195
  MB, against 2,115 and 2,245 MB at the default 8,192) and is too small to
  write the article: with 82 claims a writing prompt passed it and Ollama
  refused it. Keep the default context. (Since then a call that needs
  more context than `DRAFT_NUM_CTX` is given it, so the article's
  opening and retries fit; see the changelog.)
- The same run at 8,192 tokens, before a looping section stopped being
  fatal, finished one of eight papers; at 4,096, after it, three.

Under a third, use `DRAFT_MODEL=qwen3.5:2b-q4_K_M` with the default
context, and rerun the command if the guard stops it. Swap growth is the
whole host's, so other applications decide the close calls;
`DRAFT_MEMORY_BUDGET=3.2G` leaves about 1 GiB of swap growth over the
model, and would have stopped none of its runs here (at most 2.2 GiB of
model and 0.6 GiB of swap growth).

## What 26 December 2026 measured

`qwen3.5:4b` on Ollama 0.40.22, 8 GiB, `--offline`, after draft began giving
the model numbered sentences to pick from:

| Paper              | Claims phase | Whole article | Digest, claims cached |
| ------------------ | ------------ | ------------- | --------------------- |
| 2605.22333v1       | 353 s        | 1,073 s       | 106 s                 |
| s41598-026-81521-x | 295 s        | 1,173 s       | 154 s                 |
| 2607.18538         | 345 s        | 1,451 s       | 89 s                  |
| rfc9958            | 536 s        | 1,337 s       | 87 s                  |

The claims phase took 38 and 55 minutes on two such papers on 21 December.
Memory did not improve: the model held 5.7 GB and free memory fell to 6%.

The same model with a drafting head, `qwen3.5:4b-mtp-q4_K_M`, wrote 9.9 to
11.5 tokens a second fully on the GPU, against 12.9 to 13.7 without it. It
held 1.6 GB of ordinary process memory, but free memory fell to the same 6%,
so it is not the default.

## What the 8 GiB host demonstrated

The [16 December acceptance attempts][attempts] used the existing
`qwen3.5:4b` model on macOS/arm64 with Ollama 0.40.17 and its MLX backend.
The exact model digest and parameters are in the record. No weights or model
defaults changed.

- An 11-page paper yielded 26 verified claims. With an explicit 1,024-token
  output cap, the article remained at 1,045 words after two retries, below the
  unchanged 2,250-word minimum. The run failed after 1,197.748 seconds.
- A writing-only resumed trial using the normal 6,000-token setting (effective
  writing cap 5,800) and a 600-second call timeout also failed. After two
  retries it remained at 4,284 words, above the unchanged 3,000-word maximum,
  taking 1,591.213 seconds. It is not a fresh end-to-end benchmark.
- A separate 3,200-token writing-only resumed trial succeeded in 340.077
  seconds with 2,877 words and 26 reverified claims. Saved-output verification
  passed; three review warnings remain. It reused an existing claim ledger,
  so it does not establish a fresh extraction-to-article run or a RAM profile.
- A fresh end-to-end calibration at 3,200 tokens failed in 2,305.42 seconds.
  It verified 24 claims and dropped two, but the article retained two forbidden
  check-mark emojis after both retries. Other papers were stopped for that
  failed configuration. The resumed writing success is not a reliable profile.
- A 64-page adaptive OCR attempt selected 26 pages but did not complete within
  1,800 seconds. It used this installed vision candidate, not the absent
  configured olmOCR-2 model. It proves neither successful OCR nor throughput.
- One model-server observation reported 4,198,455,337 resident bytes at an
  8,192-token context. A host observation reported 2,882.69 MiB of used swap.
  Neither is a measured peak or a complete attribution of memory to the model.

CLI peak RSS excludes an already-running model server and accelerator memory.
It cannot be used to conclude that inference needs only 20 to 25 MiB.

The later [two-hour long-PDF trial][long-ocr] reaches page 64 but fails its
7,200-second native document deadline. Its 709 samples report maximum loaded
model API allocation of 4,440,257,659 bytes, individual Ollama-process RSS of
154,206,208 bytes and whole-host swap use of 3,751.81 MiB; host free memory
falls to 6%. These have different scopes and cannot be added into a model
peak. The reader/helper peak RSS is 32,292,864 bytes, excluding the existing
server and accelerator memory. Twenty-three responses pass native format
validation, but there is no completed document or semantic OCR accuracy
measurement. The model was unloaded after this failed run.

## Choosing a configuration

Keep enough free memory for the operating system, the context window and the
document tools as well as the weights. Check the model server's loaded-model
and context reports alongside operating-system memory pressure and swap.
Avoid concurrent inference while measuring a configuration.

Do not reduce `--num-predict` merely to fit memory: the writer still has to
meet its word minimum, and repeated short rewrites can increase total time.
The measured 1,024-token configuration above failed that requirement. The normal
token-budget retry above also failed; increasing that budget alone is not a
verified fix.

For text PDFs, `--reader pdftotext` avoids loading a vision model. Scanned or
layout-heavy pages need a separately verified OCR service; the installed
text/vision candidate above has not passed the long-document acceptance test.
Use an already approved remote backend when local inference cannot complete,
subject to the documented document-privacy boundaries.

No successful 8, 16 or 32 GiB model profile is certified here. RAM tier
recommendations require named models, exact digests and successful runs on the
respective hardware. The evidence does not support automatic model selection
or a claim that additional RAM alone resolves the observed failures.

[attempts]: https://github.com/sebastienrousseau/draft/blob/v0.0.60/docs/evidence/2026-12-16-local-acceptance.json
[long-ocr]: https://github.com/sebastienrousseau/draft/blob/v0.0.60/docs/evidence/2026-12-16-long-ocr.json

## What 1 January 2027 measured

Whole `--offline` digests of six papers `draft` had not seen, with an empty
cache, on the same machine with other programs open. Memory is what Ollama
reports for the loaded model, or draft's own peak where there is none.

| Paper       | `--engine rules` | `qwen3.5:2b-q4_K_M` |
| ----------- | ---------------- | ------------------- |
| PMC13710198 | 1.5 s            | 283 s               |
| PMC13852273 | 1.0 s            | 173 s               |
| PMC13901081 | 1.1 s            | 187 s               |
| PMC13913079 | 1.3 s            | 225 s               |
| PMC13578720 | 1.7 s            | 194 s               |
| PMC13869605 | 0.7 s            | 134 s               |
| Memory      | 45 MB            | 1.7 GB              |

Free memory stood at 20 to 24% after each run of the small model. With
`qwen3.5:4b` it fell to 8 or 9%, and a guard stopped the fourth paper six times.

Read side by side on the second paper, the rules quoted its main results. The small
model quoted an entry of the reference list as a finding, and the large one a
plastic bag the samples were kept in. On the third, `qwen3.5:4b` chose better
than the rules. Both models were run before the rules were applied to their
picks as well. This is a small sample, read by the agent that wrote the rules.

These rules chose single sentences. Later that day they were replaced: without
a model, draft now quotes the abstract whole
([ADR 0032](adr/0032-a-digest-without-a-model.md)).
