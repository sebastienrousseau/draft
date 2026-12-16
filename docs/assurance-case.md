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

| Claim | Mechanism and evidence | Limit |
| --- | --- | --- |
| A ledger record cannot bypass quote verification through extraction, cache or resume | `claims` verification and pipeline re-verification; required exact statement and mutation gates | Verbatim occurrence and number checks do not establish semantic entailment |
| Document instructions cannot grant a supported provider tools | Source fencing/datamarking, empty working directory, filtered credentials, explicit provider restrictions and ACP permission refusal; [isolation tests][isolation] | Experimental providers retain documented restrictions and residual risks; model refusal alone is not a sandbox |
| A downloaded project configuration cannot silently choose credentials or output paths | Content-bound explicit trust; [trust tests][trust] reject an edited trusted configuration | A deliberately trusted malicious configuration is the user's boundary decision |
| Source URLs cannot freely access private services through the guarded fetcher | Scheme, DNS/address, redirect, response-size and timeout controls; [fetch tests][fetch] | User-configured inference endpoints are a separate boundary and may use loopback HTTP |
| Provider or parser delays remain cancellable | Context-bound commands, process-group termination, bounded HTTP reads and page deadlines; [reader timeout tests][reader] | A cancelled request does not establish how an external server reclaims its memory |
| Article changes cannot silently retain valid provenance | Source and output hashes, re-verification, correction-log binding, staged publication and rollback; [fact-check boundary tests][factcheck] | A valid signature does not prove that the underlying source or human review is correct |
| Release recipes cannot substitute an unauthenticated archive or arbitrary source tree | Signed tag, exact tag-bound Sigstore identity, archive checksums, complete source-tree comparison and bounded extraction; [recipe contracts][recipes] | GitHub identity and the publisher's signing-key account remain trust roots |
| Offline-container execution has no network access | Real container contract uses `--network none`, a read-only filesystem and a deterministic engine; [recorded evidence][offline] | It does not prove quality or availability of a live local model, nor Windows network confinement |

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

[isolation]: https://github.com/sebastienrousseau/draft/blob/feat/v0.0.60/engine/isolation_test.go
[trust]: https://github.com/sebastienrousseau/draft/blob/feat/v0.0.60/config/trust_test.go
[fetch]: https://github.com/sebastienrousseau/draft/blob/feat/v0.0.60/internal/fetch/fetch_test.go
[reader]: https://github.com/sebastienrousseau/draft/blob/feat/v0.0.60/internal/pdf/olmocr_body_timeout_test.go
[factcheck]: https://github.com/sebastienrousseau/draft/blob/feat/v0.0.60/factcheck/boundary_test.go
[recipes]: https://github.com/sebastienrousseau/draft/blob/feat/v0.0.60/scripts/test_package_recipes.py
[offline]: evidence/2026-12-15-scorecard.md
