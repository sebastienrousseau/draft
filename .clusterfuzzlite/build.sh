#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Sebastien Rousseau
# SPDX-License-Identifier: MIT OR Apache-2.0
#
# Builds every Go fuzz target in the repository for ClusterFuzzLite. The
# list is read from the code, so a new target is fuzzed without being added
# here. A binary is named after its package and function, since several
# packages have a FuzzParse.
set -euo pipefail

cd "${SRC:?}/draft"
: "${OUT:?}"

# The builder's stand-in for the testing package. It is added in this
# container only: go.mod in the repository does not have it.
go get github.com/AdamKorcz/go-118-fuzz-build/testing@v0.0.0-20250520111509-a70c2aa677fa

# The compiler cannot take a package's external tests (package x_test) with
# it. They hold no fuzz target, and only this container's copy loses them.
external="$(grep -rlE --include='*_test.go' '^package [a-z0-9]+_test$' .)"
if xargs grep -l '^func Fuzz' <<<"$external"; then
  echo "a fuzz target in an external test package cannot be built" >&2
  exit 1
fi
xargs rm <<<"$external"

module="$(go list -m)"
built=0
while IFS=: read -r file func; do
  dir="$(dirname "$file")"
  name="$(tr '/' '_' <<<"${dir#./}")_${func}"
  compile_native_go_fuzzer_v2 "${module}/${dir#./}" "$func" "$name"
  # The compile script reports some failures and still exits 0.
  [[ -x "${OUT}/${name}" ]] || { echo "not built: ${name}" >&2; exit 1; }
  # The inputs that once found a bug, in the form libFuzzer reads. The tool
  # renames its zip from the temporary folder, which cannot reach the mount
  # $OUT is, so it works in a folder of its own.
  if [[ -d "${dir}/testdata/fuzz/${func}" ]]; then
    seeds="$(mktemp -d)"
    mkdir "${seeds}/out"
    TMPDIR="$seeds" OUT="${seeds}/out" addStdLibCorpusToFuzzer \
      -dir "${dir}/testdata/fuzz/${func}" -fuzzer_name "$name"
    cp "${seeds}/out/${name}_seed_corpus.zip" "$OUT/"
  fi
  built=$((built + 1))
done < <(grep -rEo --include='*_test.go' '^func Fuzz[A-Za-z0-9]+' . | sed 's/:func /:/' | sort)

[[ "$built" -gt 0 ]] || { echo "no fuzz target found" >&2; exit 1; }
echo "built ${built} fuzz targets"
