# Verifying what you are packaging

Before building a package, check that the source or archive you have is the one
upstream published. Every release carries the material to do this.

## An archive

```console
TAG="$(git describe --tags --abbrev=0)"
VERSION="${TAG#v}"

# 1. The checksum file is signed with keyless Sigstore.
cosign verify-blob \
  --bundle checksums.txt.sigstore.json \
  --certificate-identity "https://github.com/sebastienrousseau/draft/.github/workflows/release.yml@refs/tags/${TAG}" \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com \
  checksums.txt

# 2. Verifying the checksum file transitively covers every artefact in it.
sha256sum -c checksums.txt --ignore-missing

# 3. Build provenance: which workflow, which commit, which runner.
gh attestation verify "draft_${VERSION}_linux_amd64.tar.gz" \
  -R sebastienrousseau/draft
```

## The dependency graph

A CycloneDX SBOM ships beside each archive as `<archive>.sbom.json`:

```console
grype sbom:draft_${VERSION}_linux_amd64.tar.gz.sbom.json   # or your scanner
```

## macOS binaries

Signed with a Developer ID certificate and notarized by Apple:

```console
codesign --verify --deep --strict --verbose=2 draft
spctl --assess --type execute --verbose draft
```

## Building from a tag

```console
git clone https://github.com/sebastienrousseau/draft
cd draft && git checkout v${VERSION}
git verify-tag "$TAG"    # authenticate the release tag and target
go test ./...
```

## What is not claimed

**Reproducible builds.** One published 0.0.59 Linux/amd64 executable was
independently rebuilt byte-for-byte from its exact source and toolchain. The
[proof record](../docs/evidence/2026-12-16-reproducibility.json) gives the scope
and SHA-256. Other binaries, archive compression and signed platform packages
remain unverified.

**Any support window.** The supported version is the latest release. See
[SUPPORT.md](../SUPPORT.md).
