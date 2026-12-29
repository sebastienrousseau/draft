# Release security

Release signing is isolated in the protected GitHub `release` environment.
Only `v*` tag deployments are allowed, and `sebastienrousseau` must approve a
deployment before its secrets are exposed to a runner.

## Credentials

The environment stores the Developer ID Application and Installer PKCS#12
files, their generated passwords, and a Developer-role App Store Connect team
key. This project uses the API key only for notarization requests; never place its
private key or a PKCS#12 file in the repository, logs, artifacts, or caches.

Public certificates live in `build/apple/` solely for expiry monitoring. The
weekly `release-security` workflow opens issues at 60 and 30 days before a
certificate expires and when the API key reaches 80 days of age.

## Rotation

1. Generate the replacement credential in Apple Developer or App Store Connect.
2. Test it locally with `notarytool history` or a disposable notarization.
3. Replace the corresponding protected environment secret.
4. Replace the public certificate in `build/apple/`, when applicable.
5. Update `APPLE_API_KEY_ROTATED_AT` for an API-key rotation.
6. Run `release-security` manually and close the resolved reminder issue.
7. Revoke the previous credential only after the new one passes, and only
   once nothing else signs with it. The Developer ID Application
   certificate belongs to the Apple team, not to this repository: askiso
   signed with the one this repository retired in December 2026. Check
   every repository that signs macOS releases (read the certificate serial
   from a published binary with `codesign -d --extract-certificates`), move
   each to the new certificate first, and otherwise let the old one expire.
   Revocation cannot be undone, and Gatekeeper may refuse software already
   signed with a revoked certificate.

A PKCS#12 for `MACOS_CERTIFICATE` holds either the signing certificate
alone or its whole chain: the certificate, its Developer ID intermediate
and Apple Root CA. Never the certificate and intermediate without the
root. GoReleaser signs with quill, which builds the designated requirement
from that chain and, with no root in it, takes the intermediate for the
anchor: it writes `certificate root[field.1.2.840.113635.100.6.2.6]`,
which no binary can satisfy. Notarization still passes and Gatekeeper
still runs the binary, so only `codesign --verify --strict` shows it;
`verify-release` caught it in v0.0.58's first attempt. A test signature
with Apple's `codesign` does not exercise quill and cannot catch it.

## Emergency revocation

If a signing key may be exposed, stop releases, revoke the affected certificate
in Apple Developer or API key in App Store Connect, remove it from the GitHub
environment, and rotate it immediately. Review release tags, Actions logs,
environment deployments, and Apple notarization history for unexpected use.
Publish a replacement release only after both GitHub and Apple audit trails are
clean.

## Release verification

The release workflow signs and notarizes both macOS binaries, creates a signed
universal installer package, notarizes and staples the package, refreshes the
Sigstore-signed checksum manifest, publishes provenance attestations, and then
downloads every asset on a clean macOS runner for independent verification.

Select an exact published tag and download its verification material. Match the
workflow identity to that tag; a repository-wide certificate expression is too
broad for authenticating a particular release.

```sh
TAG="$(gh release view --repo sebastienrousseau/draft --json tagName --jq .tagName)"
gh release download "$TAG" --repo sebastienrousseau/draft \
  --pattern checksums.txt --pattern checksums.txt.sigstore.json
cosign verify-blob --bundle checksums.txt.sigstore.json \
  --certificate-identity "https://github.com/sebastienrousseau/draft/.github/workflows/release.yml@refs/tags/${TAG}" \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com \
  checksums.txt
```

Verify each downloaded archive against exactly one signed manifest entry.
Verify its build provenance with `gh attestation verify`, the same repository,
workflow identity and source tag. The required Action and package contracts
exercise these checks through `scripts/action.py`.

For source recipes, authenticate the annotated tag and compare the complete
archive tree with that target, including file content and executable bits.
The recipe generator performs this comparison without extracting the supplied
archive. CI obtains the publisher's public SSH signing keys from GitHub's
`users/sebastienrousseau/ssh_signing_keys` endpoint into a temporary trust file;
it does not require a developer's private local configuration or change signing
keys. The 0.0.59 tag's verified signer fingerprint is
`SHA256:E8VFg7zUrf3pMgAPafOXFtBpelCHBVPgSSWlShv+XRs`.

## SLSA build and source levels

Every tagged release meets **SLSA Build Level 2** under SLSA v1.0 / v1.2. GitHub's
artifact attestations reach
[Level 3 only from a reusable workflow](https://docs.github.com/en/actions/how-tos/secure-your-work/use-artifact-attestations/increase-security-rating),
which `release.yml` is not:

| Requirement                | Mechanism in `draft`                                                                                                             |
| -------------------------- | -------------------------------------------------------------------------------------------------------------------------------- |
| Scripted, isolated build   | Ephemeral GitHub-hosted runners in `.github/workflows/release.yml`, triggered exclusively on signed `v*` tags                    |
| Signed provenance          | `actions/attest-build-provenance` bound to GitHub OIDC (`https://token.actions.githubusercontent.com`) and exact tag ref         |
| Signed checksum manifest   | Keyless Sigstore `cosign sign-blob` bundle (`checksums.txt.sigstore.json`) verified on a clean runner in `verify-release`        |
| Reproducible static builds | `CGO_ENABLED=0` with `-trimpath` and deterministic ldflags, checked by double-build SHA-256 parity in `.github/workflows/ci.yml` |
| Dependency pinning         | Every GitHub Action pinned to a 40-character commit SHA; `go.sum` and hash-pinned Python tool requirements verified in CI        |

For the **SLSA v1.2 Source Track**:

- **Met today (Source Level 2):** protected `main` branch with 21 strict
  required status checks, force pushes blocked, enforced signed commits and
  DCO sign-off, and SSH-signed annotated release tags verified against the
  maintainer's published signing key before recipes or assets ship.
- **Required for SLSA Source Level 3:** continuous, platform-emitted source
  provenance attestations recording every branch revision and two-party
  authenticated review on every change (`D17`, two-maintainer governance). While
  `draft` is maintained by a single human reviewer, SLSA Source Level 2 is the
  honest ceiling.

## OpenSSF Best Practices evidence index

The evidence below maps the OpenSSF Best Practices Passing criteria directly to
repository files for the project's registration record:

- **Basics and licensing:** dual `MIT OR Apache-2.0` (`LICENSE-MIT`,
  `LICENSE-APACHE`), 100% REUSE v3.3 coverage (`REUSE.toml`, `reuse` CI job),
  `CONTRIBUTING.md`, `CODE_OF_CONDUCT.md`, `GOVERNANCE.md`, `SUPPORT.md`.
- **Change control and quality:** public Git repository, SemVer release notes
  generated from merged pull requests (`CHANGELOG.md`,
  `scripts/release-notes.py`), 100.0% statement coverage gate
  (`scripts/cover-gate.py`), zero-baseline complexity ceiling
  (`tools/complexity`), 100% mutation efficacy on gate packages
  (`scripts/mutation-pr.py`).
- **Security and analysis:** coordinated vulnerability disclosure policy with a
  48-hour acknowledgement target (`SECURITY.md`), `golangci-lint`, `govulncheck`
  (`vuln` job), CodeQL, `zizmor` workflow auditing, `gitleaks`, fuzzing across
  16 targets (`Makefile` `fuzz`), and sandboxed zero-tool provider execution
  ([ADR 0004](adr/0004-no-tools-granted-to-providers.md)).
