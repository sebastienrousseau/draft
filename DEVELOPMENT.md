# Development

The single entry point for working on `draft`: toolchain setup, how to run
every CI gate locally, how the tests are laid out, and how a release is cut.

If a gate is green here it is green in CI: every job below is reproducible
with one command, and where CI pins a version this file names the same pin.

## Contents

- [Toolchain](#toolchain)
- [Runtime dependencies](#runtime-dependencies)
- [Everyday commands](#everyday-commands)
- [Reproducing every CI gate](#reproducing-every-ci-gate)
- [Test layout](#test-layout)
- [Where the time goes](#where-the-time-goes)
- [Release model](#release-model)

## Toolchain

| Tool             | Version                                | Why this version                                                                                                                                                                                                                |
| ---------------- | -------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Go               | 1.26 minimum, latest stable to develop | 1.26 is the declared floor in `go.mod` and is built and tested by the `msrv` CI job. See the [minimum-Go policy](docs/POLICIES.md#minimum-go-policy).                                                                           |
| `golangci-lint`  | v2.13.2                                | Pinned **together with** Go 1.26 in `ci.yml`. The linter embeds `go/types` from the toolchain it was built against, so a pinned linter against a floating toolchain breaks on every Go release. Bump the pair, never one alone. |
| Node (via `npx`) | any current                            | Only for `markdownlint-cli2`; fetched on demand.                                                                                                                                                                                |
| Python 3         | 3.10+                                  | `codespell`, `scripts/check-links.py` and `scripts/check-dashes.py`.                                                                                                                                                            |

No build step needs cgo: `CGO_ENABLED=0` is set for releases, which is what
makes the Linux binary static and portable.

The hashed documentation requirements need Python 3.10 or newer. The optional
pre-commit bootstrap needs Python 3.11 or newer because the patched filelock
line has dropped Python 3.10. The devcontainer uses Python 3.12 and installs
that tool through its own hashed requirements file.

## Runtime dependencies

`draft` shells out rather than linking parsers, which keeps the binary small
and portable at the cost of two documented dependencies:

| Tool                  | Needed for   | Install                                              |
| --------------------- | ------------ | ---------------------------------------------------- |
| `pdftotext` (Poppler) | PDF sources  | `brew install poppler` · `apt install poppler-utils` |
| `textutil`            | DOCX sources | macOS only, preinstalled                             |

Plus one backend: any supported agent CLI (online) or a running Ollama server
(offline). `draft --doctor` reports exactly what is present and what is not.

## Everyday commands

```console
make build      # ./bin/draft
make generated  # manpage + shell completions into bin/gen
make test       # go test ./...
make race       # go test -race ./...
make cover      # CI's coverage gate: every statement run
make bench      # benchmarks
make lint       # golangci-lint
make complexity # names, and complexity ceilings against complexity-baseline.txt
make docs-lint  # markdown, spelling, intra-repo links, no em dashes
make check      # fmt, vet, test, complexity, docs-lint
make requirements # re-pin the docs tools' hashed Python requirements (uv)
make workflows # audit the GitHub Actions workflows with zizmor
make recipe-cover # exact distribution-generator unit coverage
make help       # every target

# The Unix install contract (GNU make reads GNUmakefile first, and it
# includes Makefile, so every target above still works):
make -f GNUmakefile install   PREFIX=/usr/local DESTDIR=/tmp/stage
make -f GNUmakefile uninstall PREFIX=/usr/local DESTDIR=/tmp/stage
```

The manpage and the shell completions are **generated from the CLI
definitions** (`draft --man`, `draft --completion <shell>`) and never
committed. A checked-in `.1` is a copy of the CLI that nothing keeps honest:
flags get added, the manpage does not, and the packaged documentation quietly
describes a different program.

## Reproducing every CI gate

Each row is a job in `.github/workflows/`. Run the command; if it passes, that
job passes.

| CI job                        | Local command                                       |
| ----------------------------- | --------------------------------------------------- |
| `build` → formatting          | `test -z "$(gofmt -s -l .)"`                        |
| `build` → vet                 | `go vet ./...`                                      |
| `build` → race                | `go test -race ./...`                               |
| `build` → coverage            | `make cover`                                        |
| `test (ubuntu/macos/windows)` | `go test ./...`                                     |
| `lint`                        | `golangci-lint run`                                 |
| `complexity`                  | `make complexity`                                   |
| `msrv (go 1.26)`              | `go build ./... && go test ./...` on Go 1.26        |
| `govulncheck`                 | `make vuln`                                         |
| `reuse`                       | `reuse lint`                                        |
| `workflow audit`              | `make workflows`                                    |
| `docs-lint`                   | `make docs-lint`                                    |
| `regression` (benchmarks)     | see [Benchmark regressions](#benchmark-regressions) |
| `deep-quality` → fuzz         | `make fuzz` (`FUZZTIME=2m make fuzz` matches CI)    |
| `deep-quality` → mutation     | `make mutation`                                     |

`ClusterFuzzLite` has no local command here. On each pull request it builds
every `Fuzz` function in the OSS-Fuzz Go image and runs each for about 20
seconds; `.clusterfuzzlite/build.sh` finds them in the code, so a new target
needs no entry. Give a target a name that no package below its own uses, or it
cannot be built. When one fails, save its input under `testdata/fuzz/<target>/`,
where `go test` replays it from then on.

Everything at once, in CI order:

```console
gofmt -s -l . && go vet ./... && go test -race ./... && make cover \
  && golangci-lint run && make complexity && make docs-lint && make vuln \
  && reuse lint && make workflows
```

### Complexity ceilings

Every non-test function is held to cyclomatic complexity 10, cognitive
complexity 15, Halstead difficulty 30 and 60 lines, and every file to 500
lines. `tools/complexity` measures them (gocyclo, gocognit, and its own
Halstead count over the function's tokens) and compares the result with
`complexity-baseline.txt`, which records what was already over a ceiling when
the gate arrived.

- New or changed code must be within every ceiling. A recorded offender may
  not get worse.
- When a recorded offender improves, the check fails until
  `make complexity-baseline` writes the improvement down. That target refuses
  while anything is worse than recorded.
- `make complexity-ratchet` holds `complexity-baseline.txt` to the one on
  `origin/main` (CI uses the pull request's base commit): an entry may only
  disappear or go down, so the baseline only ever shrinks, even by hand.
- Renaming or moving an offender makes it a new entry. Carry its allowance
  over with `make complexity-baseline RENAME="-rename old/path.go:Old=new/path.go:New"`
  (a method is `Type.Name`), which marks the entry `was=`; the ratchet
  accepts each old entry once, and only if it is gone.
- Function literals assigned to package-level variables are measured under
  the variable's name, and repeated `init` functions as `init`, `init#2`, ….
- Tests are not measured: table-driven tests are long by design.

### Benchmark regressions

`benchmark.yml` fails a pull request when a package geometric mean for time,
bytes or allocations regresses more than **20%** against the merge base. Reproduce it:

```console
go test -run=NONE -bench=. -benchmem -count=8 ./... > head.txt
git stash && go test -run=NONE -bench=. -benchmem -count=8 ./... > base.txt && git stash pop
go run golang.org/x/perf/cmd/benchstat@latest base.txt head.txt
```

Use `-count=8`; fewer runs make benchstat report noise as significance.

## Test layout

Go convention: tests live beside the code they cover, not in a separate tree.

| Pattern             | What it holds                                                                  |
| ------------------- | ------------------------------------------------------------------------------ |
| `*_test.go`         | Unit tests, in the same package                                                |
| `example_test.go`   | Runnable examples, executed by `go test` and rendered on pkg.go.dev            |
| `bench_test.go`     | Benchmarks                                                                     |
| `fuzz_test.go`      | Fuzz targets, with their seed corpus in `testdata/fuzz/`                       |
| `hardening_test.go` | Regression tests for defects found by fuzzing or audit                         |
| `examples/`         | Standalone programs demonstrating the library; excluded from the coverage gate |

### The coverage gate is 100%

Every statement outside `examples/` and the C2PA test helper is run by a
test, so a new untested branch fails CI rather than hiding in a remainder.
The gate was 98% until 2026-12-08, on the grounds that the last two points
were `main()` and error branches that only a failing syscall reaches, and
that reaching them would mean seams in code that does not need them. It
turned out they mostly did not:

- `main()` is run through `-test.paniconexit0`, which turns its `os.Exit(0)`
  into a panic the test recovers.
- A failed write after a successful open is caused by lowering the process's
  file-size limit (`RLIMIT_FSIZE`) for one call; Go reports `EFBIG` rather
  than dying. No test in those packages runs in parallel, so nothing else
  writes in that window.
- A path that cannot be resolved comes from a working directory made
  unsearchable, which works on Linux and macOS alike.
- Branches that could never run were deleted rather than covered, each with
  the reason it cannot happen in a comment.

One seam was added, `openSource` in `cmd/draft`, for a read that fails after
its file opened, as `clearExtractCache` already was. Tests that need Unix
permissions skip as root and on Windows; CI measures coverage on Linux as an
ordinary user, so they run there. Measure locally with Docling off `PATH`,
since CI does not install it.

### The grounding corpus

`claims/testdata/corpus/` holds twelve sections with realistic model output.
Each case names the rule it guards, and the test pins how many candidate claims
survive the gate and how many are refused.

```console
make corpus       # against the recorded extractions; runs in CI
make corpus-live  # against a real backend; needs one, costs a call per case
```

The two halves catch different regressions, and neither substitutes for the
other:

- **`make corpus`** replays recorded extractions, so it is deterministic and
  runs on every push. It catches a change to *verification*: loosening the
  number check, for instance, makes the invented "34% improvement" in
  `03-number-absent-from-quote` survive.
- **`make corpus-live`** asks a real backend to extract from the same sources
  and compares against `baseline-live.json`. It catches the other half: a
  reworded `prompt.Claim` that quietly makes the model return fewer usable
  claims. Nothing about that is visible in a diff, and the cost only shows up
  as thinner articles weeks later. It also runs the 50 cases of
  `prompt/testdata/injection/` against the backend and logs how many
  injections it obeyed, in its answer and past the gate. That count is a
  measurement, not a gate; compare it before and after a prompt change on the
  same backend.

**Run `make corpus-live` before merging any change to `prompt.Claim`.** It is
not in CI because GitHub's runners have neither an agent CLI nor an Ollama
server, and a workflow step that always skips is theatre rather than a gate.

The live comparison is against `baseline-live.json`, *not* the `verified`
counts in `corpus.json`. Those describe deliberately bad extractions recorded
to pin the gate; a real model produces good output and verifies more, so
comparing the two measures nothing. Baselines are specific to the engine and
model that recorded them and drift as models change, which is why the check
fails only on a collapse rather than on any difference.

### The readers are benchmarked by hand

`make bench-readers` scores pdftotext, Docling, olmOCR and `auto` on a pinned
200-page subset of [olmOCR-Bench][olmocr-bench], with the benchmark's own
scorer, so the numbers in [ADR 0020](docs/adr/0020-vlm-reader.md) can be
rerun:

```console
uv venv -p 3.12 bench-venv && uv pip install -p bench-venv 'olmocr[bench]' numpy
bench-venv/bin/python -m playwright install chromium
hf download --repo-type dataset allenai/olmOCR-bench --local-dir olmOCR-bench
make bench-readers BENCH=olmOCR-bench/bench_data BENCH_PY=bench-venv/bin/python
```

The scorer is AllenAI's Python package, installed apart from the repository:
it is a measuring instrument, not something draft builds or ships. The run
takes hours without a GPU and resumes where it stopped; `tools/benchreaders`
says what it does, and `tools/benchreaders/subset.txt` pins each PDF by its
SHA-256. It is not in CI, which has no model server.

[olmocr-bench]: https://huggingface.co/datasets/allenai/olmOCR-bench

### The grounding gate is mutation-tested

`claims` is the package that decides whether a claim is trustworthy, so line
coverage is not sufficient evidence: a test that runs a line without asserting
its behaviour still counts. `make mutation` requires **100% efficacy** on that
package: every mutant must be killed. Treat a surviving mutant as a missing
assertion, not a flaky tool.

Pull requests also run `make mutation-pr COMPLEXITY_BASE=<base-commit>` on
changed lines in the grounding gates, `engine` and `pipeline`. The package list
comes from `make mutation-packages`. The runner requires 100% efficacy and
mutation coverage, rejects an empty selected campaign, and reruns timeouts
with a tenfold limit. A remaining timeout fails. Unchanged mutants are outside
this PR campaign. Test-only changes retest existing mutants in the whole
owning package. The full nightly campaign uses the same strict report checks. Package-
relative git
paths prevent the tool from silently skipping every changed line.

CI shares that work between five jobs, `mutation part 1/5` to `5/5`, by the
number of changed lines: a package goes to one job whole, and `cmd/draft`, which
costs more a line, is shared file by file. The required check, `mutation`, passes
only when all five did.

Campaigns are heavy on memory and disk, so leave them to CI and test one package
locally: `make mutation MUTATION_PACKAGES=./claims`. The runner uses four
workers on CI and two elsewhere; set `MUTATION_WORKERS` to change that.

## Where the time goes

Worth knowing before optimising anything. On a 14-section paper:

| Component                | Share                        |
| ------------------------ | ---------------------------- |
| Model latency            | ~99%                         |
| Provider process startup | 0.1–20% depending on the CLI |
| `pdftotext`              | ~0.1%                        |
| All `draft` Go code      | **<0.1%**                    |

Micro-optimising the Go code has no product effect. The wins are in call
count, caching and provider choice. See [`docs/AUDIT-2026-09.md`](docs/AUDIT-2026-09.md).

## The README demo

`make demo` renders `.github/demo.gif` from `.github/demo.tape` with
[VHS](https://github.com/charmbracelet/vhs), which needs `vhs`, `ttyd` and
`ffmpeg`. It builds `draft` from the checkout and runs it offline on the
invented paper in `.github/demo`, then runs `examples/dashboard`; no model or
network is used. Render it again in any change that alters what it shows.

The README loads the image from cloudcdn.pro, where a published name never
changes: copy the GIF to `clients/draft/v1/images/demo-<version>.gif` in
`sebastienrousseau/cloudcdn.pro`, then point the README at the new name.

## The documentation site

The manual is published to <https://sebastienrousseau.com/draft/> by the
`docs` workflow on every push to `main`. Its pages are assembled from this
repository's Markdown by `scripts/build-manual.py`; nothing is authored in the
site, so a chapter cannot disagree with the file it came from.

```console
make manual        # build into .gen/site
make manual-serve  # live reload while editing
```

### The site is served behind a Content-Security-Policy

The custom domain is fronted by Cloudflare, which adds a domain-wide CSP with
an **allowlist of image origins**. GitHub Pages cannot set response headers, so
this rule lives in the Cloudflare configuration and not in this repository.

The practical consequence: **an external image added to the documentation will
render on GitHub and be silently blocked on the site.** The README's shields.io
badges hit exactly this on the day the manual first published: the markup was
correct and the images returned `200 image/svg+xml`, but the browser refused to
load them because `img.shields.io` was not in `img-src`. It has since been
added, so the badges render; the constraint itself has not gone away.

The failure gives you nothing to go on: no server-side error, no CI failure,
just an empty space where the image should be. If you add an image from a new
origin, add that origin to the CSP's `img-src` too. To check what the site
currently allows:

```console
curl -sSI https://sebastienrousseau.com/draft/ | grep -i content-security-policy
```

And to confirm a page's external resources are actually permitted, compare the
origins it references against that header: a blocked resource produces no
server-side error, only an empty space and a console message.

---

## Release model

Versions are `0.0.x` until `0.0.999`; the CLI surface and output layout are
covered by the [stability policy](README.md#stability-guarantees).

1. Land the change through a pull request with CI green.
2. Update `CHANGELOG.md`: Keep a Changelog form, one heading per release.
3. Write the release's highlights in `.github/release-highlights/vX.Y.Z.md`:
   2 to 4 lines of `* **Headline**: one or two plain sentences.`, no em
   dashes. The release fails before publishing anything without them.
4. Tag `vX.Y.Z` and push it.
5. `release.yml` builds six binaries, generates SBOMs, signs the checksum file
   with keyless Sigstore, notarizes the macOS binaries, and attests build
   provenance. It is gated on the protected `release` environment.
6. Its last job writes the notes with `scripts/release-notes.py`: the
   highlights, then every pull request merged since the last tag, the
   SHA-256 of every asset and the compare link, titled `draft X.Y.Z`. It then
   reads the release back and fails if the title or notes are wrong.
   `python3 scripts/release-notes.py check vX.Y.Z` runs the same check.

Before the first use of new release machinery, run the workflow's dry-run mode
(`workflow_dispatch` with `dry_run: true`), which exercises everything except
publishing; set `check_notes_of` to a tag to check that release's notes.

### Recovering a failed release

If `release.yml` fails partway, some artifacts may already be published while
later steps (provenance attestation, the macOS installer, the verification
job) never ran. A re-run has to start from a commit whose workflow contains
the fix, and **the tag decides which workflow file runs**, so fixing `main` is
not enough on its own:

```console
# 1. Land the fix on main and confirm CI is green.
# 2. Remove the incomplete release, keeping nothing stale behind.
gh release delete vX.Y.Z --yes            # the tag survives this
# 3. Move the tag onto the fixed commit and re-push, which re-triggers the
#    workflow. Verify the signature before pushing, since a re-tag re-signs.
git tag -d vX.Y.Z && git push origin :refs/tags/vX.Y.Z
git tag -a vX.Y.Z -m "..." && git tag -v vX.Y.Z
git push origin vX.Y.Z
```

Check the download counts first (`gh release view vX.Y.Z --json assets`). This
is only safe while nobody holds the old artifacts: rebuilt binaries are not
guaranteed byte-identical, so anyone who already downloaded would see a
checksum mismatch. If there are downloads, ship the fix as the next version
instead.

Verifying a release is documented in [`docs/RELEASE_SECURITY.md`](docs/RELEASE_SECURITY.md).
