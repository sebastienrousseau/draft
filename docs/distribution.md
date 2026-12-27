# Distribution verification and tracking

This record covers the published 0.0.59 package inputs and the 0.0.60 recipe
work. It distinguishes a generated recipe, an executed package contract and a
public distribution listing. New publications remain the maintainer's action.

## Authenticated recipe generation

Homebrew, AUR and Nix templates live in `pkg/brew/draft.rb.in`,
`pkg/aur/PKGBUILD.in` and `pkg/nix/binary-flake.nix.in`. Generate them with
`scripts/package-recipes.py`, supplying
an exact release version, its downloaded checksum/signature/archive directory,
the immutable source archive and a new output directory. The CLI's help lists
the required arguments.

The generator resolves the annotated source tag once to an immutable object
and uses that same object for signature verification and source selection,
including if its ref changes concurrently. It verifies the exact tag-bound Sigstore
manifest identity and all four Unix archive digests. Each archive must also
have build provenance for that exact signed source commit, repository, tag
and workflow. A real wrong-commit negative control is rejected. It snapshots the manifest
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
- Twenty-three generator contracts execute 217/217 lines. Removing checks or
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
  Homebrew formula successfully at signed checkpoint `ebb8f58`. The [Linux
  source checks and staged installation][linux-contract] and [Windows package
  commands][windows-contract] pass on the same head. Linux installs the declared
  Poppler reader before running the source tests. These contracts use the
  authenticated published 0.0.59 inputs.
- The later [six-platform run][six-platforms] at signed checkpoint `4b1140a`
  passes Linux, macOS and Windows on both amd64 and arm64. It additionally
  installs the 0.0.60 development candidate from source. All twelve embedded
  archive/candidate metadata records report clean sources; candidates name
  the actual CI merge commit. These results do not publish a release or
  establish native Arch/Nix installation.

## Nix recipe scope

The generated Nix flake packages the authenticated prebuilt archives for four
Unix platforms. Its SRI hashes derive from the same verified manifest; its
existing nixpkgs input is pinned to inspected NixOS 26.11 commit
`1a164748c5d5451df848db85587cb879247d700a`. That pin comes from the retained
source-build flake. The source path still runs its build/tests and requires
a real vendor hash from native Nix validation. Its version follows
`CITATION.cff`; the obsolete Go pin and flake-utils input are removed. Output
paths and completeness derive from the single declared template schema;
unknown or incomplete output sets still fail before creating a destination.

The package copies the published binary, documentation, completions and both
licences. It disables stripping and fixup to preserve signed executable bytes
and declares version, file and offline-SARIF installation checks. This is
binary packaging, separate from source-build reproducibility. Native Nix
syntax/build/install verification and its generated lockfile still require
named tool approval and execution; no Nix execution is claimed here.

## Public distribution state

| Channel                    | Verified state                                                                           | Remaining evidence                                                |
| -------------------------- | ---------------------------------------------------------------------------------------- | ----------------------------------------------------------------- |
| GitHub release archives    | Signed manifest and build provenance verified for 0.0.59                                 | Verify 0.0.60 only after an authorised release                    |
| Debian package             | Real Linux install, binary comparison and removal pass in the package workflow           | New release's native package verification                         |
| RPM and APK packages       | Published 0.0.59 assets were checksum-audited                                            | Native installer verification remains unproven                    |
| Universal macOS package    | Signature, notarisation, installation and removal pass in the package workflow           | New release's native package verification                         |
| Windows archive            | Verified native command execution passes in the package workflow                         | New release's native command verification                         |
| Public Homebrew cask       | Existing `sebastienrousseau/tap/draft` 0.0.59 cask and three digests were audited        | Maintainer publication for a later release                        |
| Generated Homebrew formula | Authenticated recipe, native loader and macOS CI installation verified                   | New release recipe and installation                               |
| Generated AUR recipe       | Authenticated source, shell functions and staged installation checked locally            | Native Arch packaging and maintainer submission                   |
| Nix recipe                 | Source build retained with vendor hash pending; binary recipe generated                  | Named Nix approval, native build/install and lockfile             |
| Repology                   | Primary API is reachable over IPv4; its five draft entries do not establish this project | Maintainer submission to a tracked channel and live listing proof |

The existing public cask is at
[homebrew-tap](https://github.com/sebastienrousseau/homebrew-tap/blob/main/Casks/draftlib.rb),
named `draft` when it was audited.
The Repology `draft` response lists AUR 0.17.6, Chocolatey 0.16.0,
Homebrew 0.17.18/HEAD and Scoop 0.17.18. It contains no verified binding to
this project or its 0.0.x releases. A matching name alone is not identity proof.
No AUR, Nixpkgs, Homebrew/core or Repology submission has been made by this work.

## Enforcement

`make check` includes `make recipe-cover`; an unexecuted helper line or empty
profile fails. `.github/workflows/packages.yml` verifies published inputs and
executes the generated recipes on the applicable native runners. Recipe files
alone do not satisfy the packaging scorecard or prove public tracking.

[mac-contract]: https://github.com/sebastienrousseau/draft/actions/runs/49799700943/job/153428335819

[linux-contract]: https://github.com/sebastienrousseau/draft/actions/runs/49799700943/job/153428336392
[windows-contract]: https://github.com/sebastienrousseau/draft/actions/runs/49799700943/job/153428336433

[six-platforms]: https://github.com/sebastienrousseau/draft/actions/runs/49840957479
