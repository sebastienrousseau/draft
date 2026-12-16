# Distribution verification and tracking

This record covers the published 0.0.59 package inputs and the 0.0.60 recipe
work. It distinguishes a generated recipe, an executed package contract and a
public distribution listing. New publications remain the maintainer's action.

## Authenticated recipe generation

Homebrew and AUR source templates live in `pkg/brew/draft.rb.in` and
`pkg/aur/PKGBUILD.in`. Generate them with `scripts/package-recipes.py`, supplying
an exact release version, its downloaded checksum/signature/archive directory,
the immutable source archive and a new output directory. The CLI's help lists
the required arguments.

The generator verifies the annotated source tag, the exact tag-bound Sigstore
manifest identity and all four Unix archive digests. It snapshots the manifest
before verification, then compares every source file and executable bit with
the signed target. It derives the minimum Go version from that source's
`go.mod`, and rejects unsafe paths, links, duplicate entries, archive bombs,
unknown template fields and existing destinations. No input archive is executed
or extracted by the generator. Input bytes are capped even if a file grows
after its size check. Gzip expansion is capped at 133 MiB before tar metadata
parsing; all 4,096 permitted entries count, including directories. File payload
limits remain 16 MiB per member and 128 MiB in total; encoded source input
is capped at 64 MiB. Plain tar and gzip are the accepted source formats.

The source recipe uses a commit-addressed GitHub archive with its actual
SHA-256. Its staged install passes `VERSION` through GNU make so rebuilding
does not discard the package version. The static Linux binary does not require
a libc package dependency. Poppler remains optional for runtime PDF input
and is declared as a source-test dependency.

## Evidence as of 2026-12-16

- The real 0.0.59 manifest signature and four Unix archive digests verify.
  The supplied source archive matches the signed target's complete tree.
- Eighteen generator contracts execute 201/201 lines. Removing checks or
  feeding a missing, duplicate or malformed digest is rejected. A verifier
  failure creates no output. Replacing the supplied manifest during verification
  does not replace the verified private snapshot. Unbounded file-read and
  gzip-read negative controls fail; restored source passes.
- The generated PKGBUILD's build, check and staged package functions pass on
  macOS, including the packaged version, manpage, completions and both licences.
  This is a function-level contract, not an Arch Linux `makepkg` installation.
- Homebrew's native content loader reads the formula as version 0.0.59. Its API
  refresh failed in this environment; no local installation is claimed.
- The [native macOS job][mac-contract] installs, tests and removes the generated
  Homebrew formula successfully at signed checkpoint `cf169b0`. Windows passes
  on the same checkpoint. The Linux source job exposed missing Poppler; the
  workflow now installs that declared reader before the source checks. Fresh
  CI must verify this repair and the hardened parser.

## Public distribution state

| Channel                    | Verified state                                                                           | Remaining evidence                                                |
| -------------------------- | ---------------------------------------------------------------------------------------- | ----------------------------------------------------------------- |
| GitHub release archives    | Signed manifest and build provenance verified for 0.0.59                                 | Verify 0.0.60 only after an authorised release                    |
| Debian package             | Real Linux install, binary comparison and removal pass in the package workflow           | New release's native package verification                         |
| RPM and APK packages       | Published 0.0.59 assets were checksum-audited                                            | Native installer verification remains unproven                    |
| Universal macOS package    | Signature, notarisation, installation and removal pass in the package workflow           | New release's native package verification                         |
| Windows archive            | Verified native command execution passes in the package workflow                         | New release's native command verification                         |
| Public Homebrew cask       | Existing `sebastienrousseau/tap/draft` 0.0.59 cask and three digests were audited        | Maintainer publication for a later release                        |
| Generated Homebrew formula | Authenticated recipe, native loader and macOS CI installation verified                   | New-head native CI installation                                   |
| Generated AUR recipe       | Authenticated source, shell functions and staged installation checked locally            | Native Arch packaging and maintainer submission                   |
| Nix recipe                 | Existing placeholder vendor hash and stale toolchain are open findings                   | Named Nix tool approval, actual build/hash and installation       |
| Repology                   | Primary API is reachable over IPv4; its five draft entries do not establish this project | Maintainer submission to a tracked channel and live listing proof |

The existing public cask is at
[homebrew-tap](https://github.com/sebastienrousseau/homebrew-tap/blob/main/Casks/draft.rb).
The Repology `draft` response lists AUR 0.17.6, Chocolatey 0.16.0,
Homebrew 0.17.18/HEAD and Scoop 0.17.18. It contains no verified binding to
this project or its 0.0.x releases. A matching name alone is not identity proof.
No AUR, Nixpkgs, Homebrew/core or Repology submission has been made by this work.

## Enforcement

`make check` includes `make recipe-cover`; an unexecuted helper line or empty
profile fails. `.github/workflows/packages.yml` verifies published inputs and
executes the generated recipes on the applicable native runners. Recipe files
alone do not satisfy the packaging scorecard or prove public tracking.

[mac-contract]: https://github.com/sebastienrousseau/draft/actions/runs/49789823434/job/153394231559
