# Packaging templates

A starting point per format. These are offered as a convenience and are **not
authoritative** over your distribution's own conventions — if yours disagrees,
yours is right.

Read [`docs/packaging.md`](../docs/packaging.md) first: it holds the licence
grant, the minimum-toolchain policy, the offline build and test instructions,
and how to verify a release signature.

| Directory                | Format                 | Generated or template                                                                                                  |
| ------------------------ | ---------------------- | ---------------------------------------------------------------------------------------------------------------------- |
| —                        | `.deb`, `.rpm`, `.apk` | **Generated** at release time by GoReleaser (`nfpms:` in `.goreleaser.yaml`) from the same binaries the archives carry |
| [`aur/`](aur/)           | Arch `PKGBUILD`        | Template                                                                                                               |
| [`brew/`](brew/)         | Homebrew formula       | Template                                                                                                               |
| [`nix/`](nix/)           | Nix flake              | Template                                                                                                               |
| [`docker/`](docker/)     | Container image        | Template                                                                                                               |
| [`VERIFY.md`](VERIFY.md) | —                      | How to check what you are packaging                                                                                    |

Native packages are generated rather than templated on purpose: a `.deb` and a
`.tar.gz` of the same version are then built from one set of binaries and
cannot describe different software.

## Published distribution and remaining templates

The maintainer's public [Homebrew tap][tap] contains a
[Draft cask][cask]. On 2026-12-15 it records release 0.0.59; its installer and
both Linux archive digests match the audited release assets. That verifies
the recipe's recorded bytes. Installation on those platforms still needs its
own contract checks. The cask was called `draft` then: it is now `draftlib`,
because homebrew/core has another tool under the formula name `draft`.

The formula in `brew/` is an illustrative template. It is not the published
cask. The other templates likewise do not establish that a distribution has
accepted or installed the package. Record the actual submission, registry
entry and installation evidence before claiming additional distribution.

[Repology](https://repology.org) tracking remains unverified. Check that any
entry identifies this repository and product before adding a badge.

[tap]: https://github.com/sebastienrousseau/homebrew-tap
[cask]: https://github.com/sebastienrousseau/homebrew-tap/blob/main/Casks/draftlib.rb

Homebrew, AUR and Nix recipes are generated from authenticated release inputs
by `scripts/package-recipes.py`; see the [verification record](../docs/distribution.md).
The Nix recipe packages prebuilt archives, retains their bytes and pins nixpkgs.
Its native build and installation remain unverified pending tool approval.
