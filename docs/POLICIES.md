# Policies

## Minimum Go policy

The floor is **Go 1.26**, declared in `go.mod`, built and tested on every pull
request by the `msrv` CI job: the number is enforced, not aspirational.

**When it may rise.** Only for a concrete need: a standard-library API that
removes a dependency or a hand-rolled workaround, a language feature that
materially simplifies the code, a security fix unavailable on the floor, or a
dependency whose maintained line requires it once the line draft uses is
deprecated. Never merely because a newer toolchain exists.

**How.** A raise is a minor-version change, listed under `Changed` in the
changelog with the reason, and the `msrv` job is updated in the same commit,
so the floor and its test can never disagree.

**On distro compatibility.** No claim is made that the floor matches any
particular distribution's packaged Go, because such a claim is only meaningful
with a table that is kept current, and an aspirational compatibility claim is
worse than none. Packagers should read the floor from `go.mod`, which is the
single source of truth; see [docs/packaging.md](packaging.md).
