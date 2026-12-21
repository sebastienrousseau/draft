# Packaging `draft`

For distribution maintainers. Everything here is a commitment, not a
suggestion: if any of it is wrong or inconvenient for your ecosystem, open an
issue and it will be treated as a bug.

## Contents

- [At a glance](#at-a-glance)
- [Licensing](#licensing)
- [Minimum toolchain](#minimum-toolchain)
- [Dependencies and pinning](#dependencies-and-pinning)
- [Building offline](#building-offline)
- [Runtime dependencies](#runtime-dependencies)
- [What to install](#what-to-install)
- [Verifying a release](#verifying-a-release)
- [Version and release cadence](#version-and-release-cadence)

## At a glance

|                 |                                                             |
| --------------- | ----------------------------------------------------------- |
| Upstream        | <https://github.com/sebastienrousseau/draft>                |
| Licence         | `MIT OR Apache-2.0` (SPDX, REUSE-compliant)                 |
| Language        | Go, `CGO_ENABLED=0`: static, no shared-library dependencies |
| Minimum Go      | read from `go.mod`; do not hardcode                         |
| Build           | `go build ./cmd/draft`                                      |
| Binary          | `draft`                                                     |
| Runtime deps    | `poppler-utils` (recommended), none required                |
| Networked build | no, if the module cache is vendored                         |

## Licensing

Dual-licensed **MIT OR Apache-2.0** at your option. Both texts ship as
`LICENSE-MIT` and `LICENSE-APACHE`. Every file carries machine-readable SPDX
headers and the repository passes `reuse lint` in CI, so
`reuse spdx` will give you a complete manifest without manual auditing.

## Minimum toolchain

The floor is declared once, in `go.mod`, and is built and tested by a dedicated
CI job on every pull request. **Read it from there** rather than copying a
number into a spec file that will drift.

Policy for when it rises, and why no distro-compatibility claim is made, is in
the README under [Minimum Go policy](../README.md#minimum-go-policy). Briefly:
it rises only for a concrete need, as a minor release, listed in the changelog.

## Dependencies and pinning

The direct and transitive dependency versions are declared in
[go.mod](https://github.com/sebastienrousseau/draft/blob/main/go.mod).
Query the exact direct set instead of relying on a copied
list that can drift:

```console
go list -m -f '{{if not .Indirect}}{{.Path}} {{.Version}}{{end}}' all
```

`go.sum` is committed and covers the full graph. Go's default build mode is
`-mod=readonly`, so a build cannot silently acquire a different version; pass
`-mod=mod` only if you intend that.

There is no vendor directory in the repository. If your build environment
requires one, `go mod vendor` produces it deterministically: see below.

## Building offline

```console
# Once, with network:
go mod vendor

# Thereafter, with none:
go build -mod=vendor -trimpath \
  -ldflags "-s -w -X main.version=$VERSION" \
  -o draft ./cmd/draft
```

`-trimpath` is recommended: it removes local filesystem paths from the binary,
which is both smaller and closer to reproducible.

Tests run offline too. `go test ./...` needs no network; the only tests that
touch external tools skip themselves when those tools are absent:

```console
go test ./...          # skips PDF tests if pdftotext is missing
```

## Runtime dependencies

| Tool                        | Needed for   | Suggested relationship                                                                                                        |
| --------------------------- | ------------ | ----------------------------------------------------------------------------------------------------------------------------- |
| `pdftotext` (poppler-utils) | PDF sources  | **Recommends** / **Suggests**: the tool runs without it and reports the gap via `draft --doctor`, but PDFs are its main input |
| `textutil`                  | DOCX sources | macOS only; not applicable to Linux packages                                                                                  |

Neither is a hard requirement: `draft` reports a missing tool with an
actionable message rather than failing at load, and Markdown and text sources
work with no external tools at all.

## What to install

```text
bin/draft                                  the binary
share/man/man1/draft.1                     generated manpage
share/bash-completion/completions/draft    generated
share/zsh/site-functions/_draft            generated
share/fish/vendor_completions.d/draft.fish generated
share/doc/draft/{README.md,CHANGELOG.md}   documentation
share/licenses/draft/LICENSE-{MIT,APACHE}  licence texts
```

`GNUmakefile` implements exactly this and honours the usual conventions, so the
simplest correct packaging step is:

```console
make -f GNUmakefile install PREFIX=/usr DESTDIR="$pkgdir"
```

Manpages and completions are **generated from the CLI definitions** at build
time, never committed, so they cannot drift from `--help`.

## Verifying a release

Every release carries a checksum file signed with keyless Sigstore, a CycloneDX
SBOM per archive, and a SLSA build-provenance attestation. macOS binaries are
Developer ID signed and notarized.

Use the exact tag-bound [release verification procedure](RELEASE_SECURITY.md#release-verification).
The recipe generator also verifies the signed checksum snapshot, every Unix
archive digest and the complete source tree against the signed tag before it
writes a package recipe.

The published 0.0.59 Linux/amd64 executable has one independently matching
rebuild, recorded in the [reproducibility proof](https://github.com/sebastienrousseau/draft/blob/feat/v0.0.60/docs/evidence/2026-12-16-reproducibility.json).
This result does not establish reproducibility of other targets, compression
or signed/notarised platform packages.

## Version and release cadence

Versions are `0.0.x` while the API stabilises. What counts as a breaking change
(including the rule that a change to *generated output* is breaking even when
no signature moves) is in the README under
[Stability guarantees](../README.md#stability-guarantees).

Releases are tag-triggered and automated; there is no fixed cadence.

## Packaging templates

Homebrew and AUR recipe sources end in `.in`; they are not installable files.
`scripts/package-recipes.py` generates bounded, versioned recipes from verified
release material. It refuses placeholders, mismatched source trees, unsafe
archive entries and existing output directories. It preserves the package
version when the staged GNU make install rebuilds the CLI.

The [distribution record](distribution.md) separates source/function tests,
native package installations and public listings. A generated file alone is
not a distribution submission or proof of platform compatibility.
