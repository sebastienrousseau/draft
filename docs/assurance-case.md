# Security assurance case

This is an evidence-backed argument for review, not an independent security
audit, a badge certification or a promise that generated prose is correct.
The scope is the local CLI, its source readers, provider boundary, article
provenance and release verification. Service operators, provider internals,
compromised operating systems and a maintainer's account are outside the
implementation's control.

## Assets, actors and boundaries

Protect the user's credentials and files, the integrity of source and claim
records, output provenance, and the authenticity of downloaded executables.
An attacker may supply a document, a URL, a project configuration, cached
claims, provider output or a modified release archive. Those inputs remain
untrusted even when they parse successfully.

Trust changes at document-to-parser, parser-to-model, model-to-verified-ledger,
configuration-to-process, network-to-file, and staged-output-to-published-set
boundaries. The user explicitly chooses a provider and grants configuration
trust. A model response never grants itself permissions or establishes its
own factual authority.

## Claims and supporting controls

| Claim                                                                                 | Mechanism and evidence                                                                                                                                             | Limit                                                                                                          |
| ------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------ | -------------------------------------------------------------------------------------------------------------- |
| A ledger record cannot bypass quote verification through extraction, cache or resume  | `claims` verification and pipeline re-verification; required exact statement and mutation gates                                                                    | Verbatim occurrence and number checks do not establish semantic entailment                                     |
| Document instructions cannot grant a supported provider tools                         | Source fencing/datamarking, empty working directory, filtered credentials, explicit provider restrictions and ACP permission refusal; [isolation tests][isolation] | Experimental providers retain documented restrictions and residual risks; model refusal alone is not a sandbox |
| A downloaded project configuration cannot silently choose credentials or output paths | Content-bound explicit trust; [trust tests][trust] reject an edited trusted configuration                                                                          | A deliberately trusted malicious configuration is the user's boundary decision                                 |
| Source URLs cannot freely access private services through the guarded fetcher         | Scheme, DNS/address, redirect, response-size and timeout controls; [fetch tests][fetch]                                                                            | User-configured inference endpoints are a separate boundary and may use loopback HTTP                          |
| Provider or parser delays remain cancellable                                          | Context-bound commands, process-group termination, bounded HTTP reads and page deadlines; [reader timeout tests][reader]                                           | A cancelled request does not establish how an external server reclaims its memory                              |
| Article changes cannot silently retain valid provenance                               | Source and output hashes, re-verification, correction-log binding, staged publication and rollback; [fact-check boundary tests][factcheck]                         | A valid signature does not prove that the underlying source or human review is correct                         |
| Release recipes cannot substitute an unauthenticated archive or arbitrary source tree | Signed tag, exact tag-bound Sigstore identity, archive checksums, complete source-tree comparison and bounded extraction; [recipe contracts][recipes]              | GitHub identity and the publisher's signing-key account remain trust roots                                     |
| Offline-container execution has no network access                                     | Real container contract uses `--network none`, a read-only filesystem and a deterministic engine; [recorded evidence][offline]                                     | It does not prove quality or availability of a live local model, nor Windows network confinement               |

These controls apply fail-closed behaviour at permission, configuration,
signature and source-integrity boundaries. They mediate each applicable
redirect and each provider tool event, rather than trusting an initial
request. Private temporary files and explicit staging reduce exposed state.
The existing narrow quote gate is kept separate from optional model judgements
so its guarantee remains testable.

## Common failure classes

Argument vectors avoid shell interpretation of document names. Guarded network
fetching addresses SSRF and redirect changes. Strict parsers, bounded archives,
response caps and cancellation address malformed input and resource exhaustion.
Provider isolation and credential filtering address prompt-driven tool use and
credential disclosure. Hash-bound cached records and publication transactions
address stale, replaced and partially written evidence. Required workflow,
dependency and release-signature checks address parts of the supply chain.

Go's memory-safe implementation and race/fuzz checks reduce memory-corruption
and concurrency risks. External parsers and the optional signing helper have
their own implementations and update obligations. Runtime checks and tests
cover observable boundaries; a passing suite does not prove the absence of
all vulnerabilities.

## Cryptography and protocol inventory

This source inventory prepares the cryptography criteria for an independent
review. A digest establishes byte integrity, not authenticity, confidentiality
or the truth of a source. Hash verification and signature verification remain
separate controls.

| Boundary                                                                           | Current mechanism                                                           | Evidence and remaining scope                                                                                                                                  |
| ---------------------------------------------------------------------------------- | --------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Sources, claims, article bodies, corrections, renditions and trusted configuration | SHA-256 from Go's standard library                                          | `provenance/check.go`, `provenance/corrections.go`, `provenance/rendition.go` and `config/trust.go`; a matching digest alone does not identify its author     |
| Downloaded executables and package source                                          | SHA-256, signed annotated Git tag and exact tag-bound Sigstore verification | `scripts/action.py`, `scripts/package-recipes.py` and `.github/workflows/release.yml`; publisher keys and workflow identity remain trust roots                |
| Optional article signing                                                           | `c2patool`, default `es256`; user-configured certificate, key and algorithm | `internal/c2pa/c2pa.go` verifies the produced credential, asset binding and assertions; caller-selected algorithms and certificate trust need separate review |
| Test signing material                                                              | Test-only ECDSA keys from cryptographic randomness                          | `internal/c2pa/c2patest/c2patest.go`; these are fixtures, not production trust anchors                                                                        |

| Network boundary                                                 | Current protocol and controls                                             | Remaining review                                                                                                                        |
| ---------------------------------------------------------------- | ------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------- |
| Untrusted source URL fetches                                     | HTTPS only; guarded DNS/dial, private-address refusal and redirect checks | `internal/fetch/guard.go`; the TLS implementation is Go's standard transport                                                            |
| Opt-in direct hosted APIs                                        | HTTPS provider endpoints; cross-origin redirects refused                  | `engine/api.go`; no production certificate-verification bypass is configured there                                                      |
| Local generation and OCR                                         | Default loopback HTTP; explicit endpoint overrides can use HTTPS          | `engine/ollama.go`, `config/ocr.go` and `internal/pdf/olmocr.go`; HTTP defaults do not satisfy Gold's disabled-by-default protocol rule |
| MCP                                                              | Stdio by default; explicit `--http` enables a loopback-only HTTP listener | `cmd/draft/serve.go` and `internal/mcp/http.go`; origin, size and protocol guards do not encrypt the connection                         |
| Session-provider processes and optional external readers/signers | Separate executables with their own network implementations               | Isolation tests constrain process access; their TLS versions and algorithm choices are not established by this inventory                |

Go HTTP clients in the inspected production paths do not set
`InsecureSkipVerify`. That observation does not certify external tools,
user-supplied transports or the complete runtime environment. Certificate
validity, trust-chain acceptance, asset binding and substantive human review
remain distinct decisions. Gold protocol compliance is still open; loopback
confinement must not be represented as encryption.

## Verification and remaining work

The required local entry points are `make check`, `make cover`,
`golangci-lint run`, `make mutation` and the changed-code mutation gate.
Live grounding tests remain separately required for extraction-prompt changes.
The [dated acceptance record](evidence/2026-12-16-acceptance.md) separates
current verification from earlier checkpoints and unverified native platforms.

A qualified independent reviewer must assess these requirements, boundaries,
arguments and residual risks and retain a dated report. Account continuity,
actual historical review participation, branch coverage, complete public
distribution evidence and every applicable badge prerequisite remain separate
requirements. This document does not satisfy them by assertion.

[isolation]: https://github.com/sebastienrousseau/draft/blob/v0.0.61/engine/isolation_test.go
[trust]: https://github.com/sebastienrousseau/draft/blob/v0.0.61/config/trust_test.go
[fetch]: https://github.com/sebastienrousseau/draft/blob/v0.0.61/internal/fetch/fetch_test.go
[reader]: https://github.com/sebastienrousseau/draft/blob/v0.0.61/internal/pdf/olmocr_body_timeout_test.go
[factcheck]: https://github.com/sebastienrousseau/draft/blob/v0.0.61/factcheck/boundary_test.go
[recipes]: https://github.com/sebastienrousseau/draft/blob/v0.0.61/scripts/test_package_recipes.py
[offline]: evidence/2026-12-15-scorecard.md
