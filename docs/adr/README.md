# Architecture decision records

One file per decision that will be questioned later, in the order they were
made. Each records the context at the time, what was chosen, and what the
choice costs: a record whose "consequences" section is all upside is a
advertisement, not a decision record.

Format: [MADR](https://adr.github.io/madr/)-flavoured, deliberately short.

| #                                                             | Decision                                                                     | Status   |
| ------------------------------------------------------------- | ---------------------------------------------------------------------------- | -------- |
| [0001](0001-plain-text-extraction.md)                         | Extract with `pdftotext`, not a document-understanding toolkit               | Accepted |
| [0002](0002-quote-verified-claim-ledger.md)                   | Ground by verifying quotes before writing, not by checking after             | Accepted |
| [0003](0003-session-cli-backends.md)                          | Drive already-authenticated agent CLIs instead of handling API keys          | Accepted |
| [0004](0004-no-tools-granted-to-providers.md)                 | Grant provider subprocesses no tools, and run them in an empty directory     | Accepted |
| [0005](0005-content-addressed-extraction-cache.md)            | Address the extraction cache by content, not by date                         | Accepted |
| [0006](0006-agent-client-protocol-transport.md)               | Add an Agent Client Protocol transport beside the one-shot CLIs              | Accepted |
| [0007](0007-pluggable-document-reader.md)                     | Make the document reader pluggable, with plain text the default              | Accepted |
| [0008](0008-sentence-attribution-c2pa.md)                     | Attribute sentences to claims; emit a C2PA manifest definition               | Accepted |
| [0009](0009-optional-semantic-second-gate.md)                 | Add an opt-in semantic second gate over the verified claims                  | Accepted |
| [0010](0010-signed-c2pa-credential.md)                        | Sign the C2PA manifest, and emit a portable verification record              | Accepted |
| [0011](0011-direct-api-escape-hatch.md)                       | Add a direct-API escape hatch beside the keyless default                     | Accepted |
| [0012](0012-canonical-json-claim-ledger.md)                   | Bind provenance to a canonical JSON claim ledger                             | Accepted |
| [0013](0013-references-as-verified-records.md)                | Cite only what a verified quote cites and a lookup resolves                  | Accepted |
| [0014](0014-citations-held-to-a-quote-from-the-cited-work.md) | Record a citation as supported only when the cited work can be quoted for it | Accepted |
| [0015](0015-draft-check-findings.md)                          | `draft check` calls a reference fabricated only on a false identifier        | Accepted |
| [0016](0016-skeletons-and-merged-synthesis.md)                | Article shapes are data, and a merged article is held to each source         | Accepted |
| [0017](0017-source-fetcher.md)                                | Fetch a named source over HTTPS, from public addresses only                  | Accepted |
| [0018](0018-data-claims-and-derivations.md)                   | Read results files as tables, and recompute every derived number             | Accepted |
| [0019](0019-html-and-epub-readers.md)                         | Read HTML and EPUB with the standard library and a tokenizer of our own      | Accepted |
| [0020](0020-vlm-reader.md)                                    | Read hard pages with olmOCR, chosen page by page                             | Accepted |
| [0021](0021-classify-engine-failures.md)                      | Route an engine failure by what it says about the backend                    | Accepted |
| [0022](0022-datamark-the-extraction-source.md)                | Datamark the source text the extraction prompt carries                       | Accepted |
| [0023](0023-enforce-offline.md)                               | Enforce `--offline` with the operating system                                | Accepted |
| [0024](0024-article-renditions.md)                            | Render HTML, DOCX and PDF from the article, bound by digest                  | Accepted |
| [0025](0025-mcp-server.md)                                    | Serve the checks to agents over MCP, read-only and confined                  | Accepted |
| [0026](0026-quoting-digest.md)                                | Quote the source in a digest, and hold each restated line to one sentence    | Accepted |
| [0027](0027-pick-sentences-by-number.md)                      | Have an offline model pick sentences by number                               | Accepted |
| [0028](0028-gated-refinement.md)                              | Gate iterative refinement on deterministic checks, never model scores        | Accepted |
| [0029](0029-local-entailment-warnings.md)                     | Keep local entailment checks warning-only                                    | Accepted |
| [0030](0030-pdf-for-every-reader.md)                          | Write the PDF for every reader: tagged, archivable, in Beonux Sans           | Accepted |
| [0031](0031-what-a-pdf-carries.md)                            | A PDF carries its provenance and leads to its original                       | Accepted |
| [0032](0032-a-digest-without-a-model.md)                      | A digest can be made without a model                                         | Accepted |

## Writing a new one

Copy [`template.md`](template.md), take the next number, add a row above. A
decision that only ever had one plausible option does not need a record; a
decision someone will later call obviously wrong does.
