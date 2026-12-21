# Local inference and memory

There is no verified RAM-based model selector in `draft --doctor`. It reports
installed backends and readers. Model profiles remain an acceptance requirement;
installed weights, process RSS and the machine's physical RAM are different
measurements.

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

[attempts]: https://github.com/sebastienrousseau/draft/blob/feat/v0.0.60/docs/evidence/2026-12-16-local-acceptance.json
[long-ocr]: https://github.com/sebastienrousseau/draft/blob/feat/v0.0.60/docs/evidence/2026-12-16-long-ocr.json
