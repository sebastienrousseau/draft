# Draft OpenSSF passing-assessment packet

This is a review packet, not a submitted assessment or a passing badge.
The criterion identifiers come from the [official criteria source](https://github.com/coreinfrastructure/best-practices-badge/blob/ec0a6922e30f64ed4cafd65db31073bba67754b2/criteria/criteria.yml).
The owner must inspect each criterion, confirm actual practice and submit the
answers through their own account. No account terms, legal certification or
human expertise statement has been accepted on their behalf.

Refreshed on 16 December against the pinned English criterion descriptions.
The latest local native application gate covers 14,421/14,421 statements;
helper gates also require every executable line to run. The new repair,
packaging and development-tool increments require fresh CI before acceptance.

The latest inspected [Scorecard run][scorecard] reports **8.5**. It still
reports zero
for historical code review, the public badge and contributing organisations.
Requiring one approving review improves enforcement; it does not manufacture
historical reviews or additional contributors.

No portal field below is pre-certified as met. Evidence links are proposals
for owner inspection, including requirements that code cannot establish.
Use the full criterion text in the portal before selecting Met, Unmet or N/A.

## Basics

| Criterion                   | Requirement class | Evidence to inspect                                                         | Remaining confirmation                                                        |
| --------------------------- | ----------------- | --------------------------------------------------------------------------- | ----------------------------------------------------------------------------- |
| `description_good`          | MUST              | README introduction states paper-to-grounded-draft purpose                  | Evidence prepared                                                             |
| `interact`                  | MUST              | README and CONTRIBUTING link installation, feedback and contribution paths  | Evidence prepared                                                             |
| `contribution`              | MUST              | CONTRIBUTING documents release-branch coordination, tests and review        | Evidence prepared                                                             |
| `contribution_requirements` | SHOULD            | CONTRIBUTING, AGENTS and DCO define signed commits and gates                | Evidence prepared                                                             |
| `floss_license`             | MUST              | LICENSE-MIT and LICENSE-APACHE; REUSE metadata                              | Existing dual licence evidence; no new legal certification                    |
| `floss_license_osi`         | SUGGESTED         | MIT and Apache-2.0 are the declared source licences                         | Evidence prepared; keep bundled-font scope separate                           |
| `license_location`          | MUST              | Both licence files are at repository root and staged native install paths   | Evidence prepared                                                             |
| `documentation_basics`      | MUST              | README quick start, SECURITY, DEVELOPMENT and strict manual                 | Evidence prepared                                                             |
| `documentation_interface`   | MUST              | Generated CLI help/completions/manpage and public-symbol documentation lint | Evidence prepared                                                             |
| `sites_https`               | MUST              | Project, GitHub repository and release URLs use HTTPS                       | Evidence prepared for inspected sites; local inference is assessed separately |
| `discussion`                | MUST              | Public GitHub issues and pull requests; SUPPORT contact paths               | Evidence prepared                                                             |
| `english`                   | SHOULD            | README, manual and contributor instructions are English                     | Evidence prepared; localisation remains a separate Silver gap                 |
| `maintained`                | MUST              | Current signed release work and versioned change history                    | Evidence prepared; maintainer continuity remains a Gold gap                   |

## Change Control

| Criterion             | Requirement class | Evidence to inspect                                                 | Remaining confirmation                                                             |
| --------------------- | ----------------- | ------------------------------------------------------------------- | ---------------------------------------------------------------------------------- |
| `repo_public`         | MUST              | Public sebastienrousseau/draft GitHub repository                    | Evidence prepared                                                                  |
| `repo_track`          | MUST              | Git commit history records each versioned change                    | Evidence prepared                                                                  |
| `repo_interim`        | MUST              | Active release branch and public PR 207 expose intermediate changes | Evidence prepared                                                                  |
| `repo_distributed`    | SUGGESTED         | Distributed Git history and source archives                         | Evidence prepared                                                                  |
| `version_unique`      | MUST              | Distinct immutable published v0.0.x tags and release assets         | Evidence prepared; core 0.0.60 remains unpublished                                 |
| `version_semver`      | SUGGESTED         | Documented pre-1.0 stability policy and numeric 0.0.x versions      | Evidence prepared for the documented pre-1.0 contract                              |
| `version_tags`        | SUGGESTED         | Published signed annotated v0.0.59 tag                              | Evidence prepared                                                                  |
| `release_notes`       | MUST              | CHANGELOG and audited 0.0.58/0.0.59 release notes                   | Evidence prepared; next release notes are still gated                              |
| `release_notes_vulns` | MUST              | SECURITY disclosure policy and release change records               | Unverified: reconcile historical vulnerability reports with every affected release |

## Reporting

| Criterion                       | Requirement class | Evidence to inspect                                       | Remaining confirmation                                                              |
| ------------------------------- | ----------------- | --------------------------------------------------------- | ----------------------------------------------------------------------------------- |
| `report_process`                | MUST              | SUPPORT and CONTRIBUTING point to public GitHub issues    | Evidence prepared                                                                   |
| `report_tracker`                | SHOULD            | Public GitHub issue tracker, currently zero open issues   | Evidence prepared                                                                   |
| `report_responses`              | MUST              | Public issue histories are available                      | Unverified: calculate acknowledged-report ratio over the exact 2-to-12-month window |
| `enhancement_responses`         | SHOULD            | Public enhancement histories are available                | Unverified: calculate actual response ratio over the exact 2-to-12-month window     |
| `report_archive`                | MUST              | Public closed/open issue and pull-request histories       | Evidence prepared                                                                   |
| `vulnerability_report_process`  | MUST              | SECURITY documents private GitHub vulnerability reporting | Evidence prepared                                                                   |
| `vulnerability_report_private`  | MUST              | SECURITY links the private advisory reporting form        | Evidence prepared; no private report is published here                              |
| `vulnerability_report_response` | MUST              | Policy promises initial acknowledgement within 48 hours   | Unverified: owner must reconcile actual response times for the preceding six months |

## Quality

| Criterion                     | Requirement class | Evidence to inspect                                                          | Remaining confirmation                                                               |
| ----------------------------- | ----------------- | ---------------------------------------------------------------------------- | ------------------------------------------------------------------------------------ |
| `build`                       | MUST              | Native Go build and GNUmakefile staged install contracts                     | Evidence prepared                                                                    |
| `build_common_tools`          | SUGGESTED         | Go, GNU make and documented native package tools                             | Evidence prepared                                                                    |
| `build_floss_tools`           | SHOULD            | Go compiler, GNU make and project source tooling                             | Evidence prepared; external hosted services are a separate boundary                  |
| `test`                        | MUST              | Public Go tests and helper contracts; AGENTS/DEVELOPMENT invocation          | Evidence prepared                                                                    |
| `test_invocation`             | SHOULD            | go test ./... and make check                                                 | Evidence prepared                                                                    |
| `test_most`                   | SUGGESTED         | 14,421/14,421 statements and strict mutation campaigns                       | Partial: this does not establish branch coverage                                     |
| `test_continuous_integration` | SUGGESTED         | Required GitHub Actions native OS/toolchain matrix                           | Evidence prepared; new-head checks still required                                    |
| `test_policy`                 | MUST              | AGENTS requires tests with new behaviour and failing-first bug regressions   | Evidence prepared                                                                    |
| `tests_are_added`             | MUST              | Batch, fact-check, provider routing and OCR repairs include regression tests | Evidence prepared for recent changes; retain actual failing-first logs               |
| `tests_documented_added`      | SUGGESTED         | CONTRIBUTING quality gates and AGENTS test rule                              | Evidence prepared                                                                    |
| `warnings`                    | MUST              | Go vet, compiler, golangci-lint and strict manual checks                     | Evidence prepared                                                                    |
| `warnings_fixed`              | MUST              | Current native linter has zero issues; manual warnings were repaired         | Evidence prepared for this increment; historical remediation needs its own inventory |
| `warnings_strict`             | SUGGESTED         | Required lint and strict MkDocs build fail on findings                       | Evidence prepared                                                                    |

## Security

| Criterion                        | Requirement class | Evidence to inspect                                                                                | Remaining confirmation                                                                            |
| -------------------------------- | ----------------- | -------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------- |
| `know_secure_design`             | MUST              | Assurance case states threats, boundaries and secure design arguments                              | Human confirmation required: identify a knowledgeable project participant                         |
| `know_common_errors`             | MUST              | Assurance case maps injection, SSRF, credential and integrity controls                             | Human confirmation required: relevant participant knowledge cannot be agent-certified             |
| `crypto_published`               | MUST              | SHA-256, standard Go TLS and external Sigstore/C2PA implementations                                | Evidence prepared; complete external algorithm inventory before selecting Met                     |
| `crypto_call`                    | SHOULD            | Standard Go crypto packages and established signing tools; no bespoke primitive identified         | Evidence prepared                                                                                 |
| `crypto_floss`                   | MUST              | Go cryptography and FLOSS signing/verification tooling                                             | Evidence prepared; check all configured signing-helper paths                                      |
| `crypto_keylength`               | MUST              | C2PA signer configuration, Go TLS and publisher signing keys                                       | Unverified: inventory default key sizes and ability to disable undersized keys                    |
| `crypto_working`                 | MUST              | No production MD5/SHA-1/RC4 primitive import found; modern integrity/signing paths                 | Partial: complete external tool and protocol inventory                                            |
| `crypto_weaknesses`              | SHOULD            | SHA-256 integrity and modern verification paths                                                    | Partial: all cryptographic modes and external defaults need qualified review                      |
| `crypto_pfs`                     | SHOULD            | Standard Go TLS supports forward-secret key exchanges                                              | Unverified: inventory negotiated defaults and external provider transports                        |
| `crypto_password_storage`        | MUST              | CLI and static website have no external-user password authentication store                         | Candidate N/A for this scope; API tokens and private signing keys are separate assets             |
| `crypto_random`                  | MUST              | prompt/untrusted.go uses crypto/rand; signing delegates to its helper                              | Evidence prepared for project-generated nonces; external key generation remains separately scoped |
| `delivery_mitm`                  | MUST              | HTTPS release downloads, SSH tag signatures and exact Sigstore identities                          | Evidence prepared                                                                                 |
| `delivery_unsigned`              | MUST              | Release manifest signature verified before archive use; authenticated recipe inputs                | Evidence prepared; no unsigned HTTP checksum is trusted                                           |
| `vulnerabilities_fixed_60_days`  | MUST              | Zero open dependency/code alerts; native Go audit and new tool-closure audit pass                  | Unverified: current zero-open state does not prove all 60-day historical remediation              |
| `vulnerabilities_critical_fixed` | SHOULD            | SECURITY response/disclosure policy and zero current alerts                                        | Unverified: inspect critical-report dates and actual fixes                                        |
| `no_leaked_credentials`          | MUST              | Secret scanning enabled with zero open alerts; credentials are filtered from provider environments | Evidence prepared for current scan; no assertion that history can never contain a secret          |

## Analysis

| Criterion                                | Requirement class | Evidence to inspect                                                               | Remaining confirmation                                                                           |
| ---------------------------------------- | ----------------- | --------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------ |
| `static_analysis`                        | MUST              | Required golangci-lint/staticcheck/govet and CodeQL workflows                     | Evidence prepared; retain new release campaign results                                           |
| `static_analysis_common_vulnerabilities` | SUGGESTED         | CodeQL Go vulnerability queries in CI                                             | Evidence prepared                                                                                |
| `static_analysis_fixed`                  | MUST              | Zero open code-scanning alerts and repair records                                 | Unverified: reconcile historical exploitable findings with their remediation dates               |
| `static_analysis_often`                  | SUGGESTED         | CodeQL and native lint execute on release pull requests and scheduled/push events | Evidence prepared for configured triggers; inspect actual run history                            |
| `dynamic_analysis`                       | SUGGESTED         | Native race tests, fuzz campaigns and strict mutation checks                      | Evidence prepared; current release campaign must finish before publication                       |
| `dynamic_analysis_unsafe`                | SUGGESTED         | Application source is Go; external parser tools have their own source             | Candidate N/A for memory-unsafe code produced here; confirm helper and bundled-source boundaries |
| `dynamic_analysis_enable_assertions`     | SUGGESTED         | Go test assertions and invariant checks execute during race/fuzz testing          | Evidence prepared for this Passing criterion; Gold runtime scope is assessed separately          |
| `dynamic_analysis_fixed`                 | MUST              | Regressions and compiled negative controls accompany repaired failures            | Unverified: reconcile the full historical exploitable-finding inventory                          |

## Owner completion

1. Sign in to the [OpenSSF portal](https://www.bestpractices.dev/) and create
   or select the entry whose repository URL is exactly
   `https://github.com/sebastienrousseau/draft`.
2. Review the criteria above against the linked source files and actual
   operational practice. Supply the required justifications and evidence URLs.
3. Resolve unmet requirements in code or practice, then submit the assessment.
4. Retain the public project URL and inspect the live badge and subsequent
   Scorecard result. Add a badge only when the public status warrants it.

A registration, draft answer set or submitted form is not a passing badge.

[scorecard]: https://github.com/sebastienrousseau/draft/actions/runs/49658952204
