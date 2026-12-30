# SPDX-FileCopyrightText: 2026 Sebastien Rousseau
# SPDX-License-Identifier: MIT OR Apache-2.0

BINARY := draft
BIN_DIR := bin
PKG := ./...
# Local builds carry the same version a release would, derived from git.
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null | sed 's/^v//')
# Distribution builds may request debug symbols or their own linker flags.
LDFLAGS ?= -s -w -X main.version=$(VERSION)
# Hash-pinned Python requirements for the docs tools; CI installs the same.
REQS := .github/requirements

.DEFAULT_GOAL := build

.PHONY: build
build: ## Compile the binary to ./bin/draft
	@mkdir -p $(BIN_DIR)
	go build -ldflags '$(LDFLAGS)' -o $(BIN_DIR)/$(BINARY) ./cmd/draft

.PHONY: install-go
install-go: ## Install the binary into GOPATH/bin (see GNUmakefile for the FHS install)
	go install -ldflags '$(LDFLAGS)' ./cmd/draft

.PHONY: run
run: ## Run the CLI, e.g. make run ARGS='--help'
	go run ./cmd/draft $(ARGS)

.PHONY: test
test: ## Run the test suite
	go test $(PKG)

.PHONY: race
race: ## Run tests with the race detector
	go test -race $(PKG)

.PHONY: cover
cover: ## Apply CI's coverage gate: every statement run (demos and the C2PA test helper excluded)
	@go test -coverprofile=coverage.out ./... >/dev/null
	@python3 scripts/cover-gate.py coverage.out

.PHONY: bench
bench: ## Run benchmarks
	go test -run=NONE -bench=. -benchmem $(PKG)

.PHONY: fuzz
fuzz: ## Run each fuzz target briefly (FUZZTIME=30s make fuzz)
	@go test ./claims/ -run FuzzParse -fuzz FuzzParse -fuzztime $(or $(FUZZTIME),20s)
	@go test ./frontmatter/ -run FuzzSplit -fuzz FuzzSplit -fuzztime $(or $(FUZZTIME),20s)
	@go test ./frontmatter/ -run FuzzArticleSetContract -fuzz FuzzArticleSetContract -fuzztime $(or $(FUZZTIME),20s) -fuzzminimizetime=1s
	@go test ./frontmatter/ -run FuzzExtractMetadata -fuzz FuzzExtractMetadata -fuzztime $(or $(FUZZTIME),20s)
	@go test ./seo/ -run FuzzParseCheck -fuzz FuzzParseCheck -fuzztime $(or $(FUZZTIME),20s)
	@go test ./pipeline/ -run FuzzParseSurgicalEdits -fuzz FuzzParseSurgicalEdits -fuzztime $(or $(FUZZTIME),20s)
	@go test ./factcheck/ -run FuzzCorrections -fuzz FuzzCorrections -fuzztime $(or $(FUZZTIME),20s)
	@go test ./validate/ -run FuzzUnsafeMarkup -fuzz FuzzUnsafeMarkup -fuzztime $(or $(FUZZTIME),20s)
	@go test ./validate/ -run FuzzReaderScansMatchTheirRegexps -fuzz FuzzReaderScansMatchTheirRegexps -fuzztime $(or $(FUZZTIME),20s) -fuzzminimizetime=1s
	@go test ./internal/runes/ -run FuzzStripInvisible -fuzz FuzzStripInvisible -fuzztime $(or $(FUZZTIME),20s)
	@go test ./internal/picks/ -run FuzzPicksStayInTheSource -fuzz FuzzPicksStayInTheSource -fuzztime $(or $(FUZZTIME),20s)
	@go test ./bench/check/ -run FuzzLoad -fuzz FuzzLoad -fuzztime $(or $(FUZZTIME),20s)
	@go test ./bench/check/ -run FuzzInputSelectors -fuzz FuzzInputSelectors -fuzztime $(or $(FUZZTIME),20s)
	@go test ./bench/check/ -run FuzzSourceAdapters -fuzz FuzzSourceAdapters -fuzztime $(or $(FUZZTIME),20s)
	@go test ./refs/bibtex/ -run FuzzParse -fuzz FuzzParse -fuzztime $(or $(FUZZTIME),20s)
	@go test ./internal/journal/ -run FuzzParse -fuzz FuzzParse -fuzztime $(or $(FUZZTIME),20s)

.PHONY: corpus
corpus: ## Run the grounding corpus against the recorded extractions
	go test ./claims/ -run Corpus -v

.PHONY: corpus-live
corpus-live: ## Measure live recall and injection on the corpora (needs a backend; costs a call per case)
	DRAFT_CORPUS_LIVE=1 go test ./pipeline/ -run 'TestCorpusLive(Recall|Injection|MergedRetry)$$' -count=1 -v -timeout 40m

.PHONY: bench-offline
# PAPERS is the PDFs to extract from; CELLS picks settings from
# scripts/bench-offline.py (default every offline cell, "online" sends the
# papers to claude; "llamacpp", "mlxlm" and "omlx" use the api:local engine
# against a server you start first, LOCAL_URL to move it). Hours on 8 GiB;
# the table in docs/memory.md comes from
# `python3 scripts/bench-offline.py --table .gen/bench-offline/results.jsonl`.
bench-offline: build ## Time claim extraction per offline setting on PAPERS (needs Ollama; hours)
	@test -n "$(PAPERS)" || { echo "set PAPERS to the PDFs to extract from"; exit 1; }
	python3 scripts/bench-offline.py --draft bin/draft --out "$(or $(OUT),.gen/bench-offline)" $(if $(CELLS),--cells "$(CELLS)") $(if $(LOCAL_URL),--local-url "$(LOCAL_URL)") $(PAPERS)

.PHONY: bench-readers
# BENCH is olmOCR-Bench's bench_data directory; the scorer is AllenAI's
# olmocr[bench] in a Python of your own (BENCH_PY), never a dependency of
# draft. A run takes hours: interrupted, it resumes where it stopped.
bench-readers: ## Score the readers on the pinned olmOCR-Bench subset (needs BENCH, the scorer and an olmOCR server)
	@test -n "$(BENCH)" || { echo "set BENCH to olmOCR-Bench's bench_data directory"; exit 1; }
	go run ./tools/benchreaders run -bench "$(BENCH)" -subset tools/benchreaders/subset.txt -out "$(or $(OUT),.gen/bench-readers)"
	"$(or $(BENCH_PY),python3)" -m olmocr.bench.benchmark --dir "$(or $(OUT),.gen/bench-readers)"

.PHONY: mutation
MUTATION_PACKAGES := ./claims ./internal/claimpool ./internal/journal ./internal/datamark ./internal/picks ./internal/contrast ./data ./refs ./refs/bibtex ./refs/resolve ./refs/support ./check ./skeleton ./factcheck ./provenance ./refine

# A cached test result makes gremlins see a fraction of the mutants and still
# report 100%, so the gate would pass having tested almost nothing.
mutation: ## Mutation-test the grounding gate, the reference reader, the support check, draft check and the data reader
	python3 scripts/mutation-pr.py --full --out .gen/mutation-full

.PHONY: mutation-packages mutation-full-packages mutation-pr
mutation-packages:
	@printf '%s\n' $(MUTATION_PACKAGES) ./engine ./pipeline ./internal/pdf ./cmd/draft

mutation-full-packages:
	@printf '%s\n' $(MUTATION_PACKAGES)

mutation-pr: ## Mutation-test changed gate packages, rejecting unresolved timeouts
	python3 scripts/mutation-pr.py --base "$(COMPLEXITY_BASE)"

.PHONY: api
api: ## Report how the public API moved since the last release
	@base=$$(git tag --sort=-v:refname | head -1); \
	  echo "comparing against $$base"; \
	  go run golang.org/x/exp/cmd/gorelease@latest -base "$$base"

.PHONY: vuln
vuln: ## Scan for known vulnerabilities (same check as CI)
	go run golang.org/x/vuln/cmd/govulncheck@latest ./...

.PHONY: workflows
# With GH_TOKEN set, zizmor also runs its online audits, as CI does;
# without it, it runs the offline ones and says so.
workflows: ## Audit the GitHub Actions workflows with zizmor (same check as CI)
	python3 -m pip install --quiet --disable-pip-version-check --require-hashes -r $(REQS)/zizmor.txt
	zizmor --no-progress .github/workflows

.PHONY: names
names: ## Check the names of functions and tests against AGENTS.md section 18
	python3 scripts/check_names.py .

# Every pull request runs this target, so the names are held there too.
.PHONY: complexity
complexity: names ## Hold every function to the complexity ceilings (same check as CI)
	cd tools/complexity && go test ./... && go run . -root ../.. -baseline ../../complexity-baseline.txt

.PHONY: complexity-baseline
complexity-baseline: ## Record complexity improvements; refuses over a regression
	cd tools/complexity && go run . -root ../.. -baseline ../../complexity-baseline.txt -write $(RENAME)

# The check above holds the code to the branch's own baseline, which cannot
# notice the baseline itself being loosened. This holds the baseline to the
# one on COMPLEXITY_BASE (CI passes the pull request's base commit).
COMPLEXITY_BASE ?= origin/main

.PHONY: complexity-ratchet
complexity-ratchet: ## Fail if complexity-baseline.txt adds or raises anything over COMPLEXITY_BASE's
	@base=$$(mktemp) && trap 'rm -f "$$base"' EXIT && \
	  git show "$(COMPLEXITY_BASE):complexity-baseline.txt" > "$$base" && \
	  cd tools/complexity && go run . -compare-baseline "$$base" -baseline ../../complexity-baseline.txt

.PHONY: vet
vet: ## Run go vet
	go vet $(PKG)

.PHONY: fmt
fmt: ## Format the code
	gofmt -s -w .

.PHONY: docs-lint
docs-lint: ## Lint the documentation exactly as CI does (markdown, spelling, links)
	npx --yes markdownlint-cli2
	python3 scripts/check-dashes.py
	python3 scripts/test_check_dashes.py
	python3 -m pip install --quiet --disable-pip-version-check --require-hashes -r $(REQS)/codespell.txt
	python3 -m codespell_lib
	python3 scripts/check-links.py
	python3 scripts/verify-release-versions.py
	python3 scripts/test_release_notes.py
	python3 scripts/test_bench_gate.py
	python3 scripts/test_cover_gate.py
	python3 scripts/test_mutation_pr.py
	python3 scripts/test_bench_offline.py
	python3 scripts/package-agents.py --agent claude --check
	$(MAKE) agent-cover
	$(MAKE) action-cover
	$(MAKE) recipe-cover
	@# Assembling the manual needs no dependencies and catches a root document
	@# that was added without a page, which is otherwise only found by the
	@# full mkdocs build in `make manual`.
	python3 scripts/build-manual.py

.PHONY: recipe-cover
recipe-cover: ## Verify every distribution-recipe helper line in its contracts
	rm -rf .gen/recipe-unit-coverage
	python3 -m trace --count --missing --coverdir .gen/recipe-unit-coverage --module unittest discover -s scripts -p test_package_recipes.py
	python3 -c 'from pathlib import Path; import re, sys; lines = Path(".gen/recipe-unit-coverage/package-recipes.cover").read_text().splitlines(); missing = [line for line in lines if line.startswith(">>>>>>")]; hits = sum(bool(re.match(r"^ *[1-9][0-9]*:", line)) for line in lines); print(f"recipe helper coverage: {hits} executed lines, {len(missing)} unexecuted lines"); print("\n".join(missing)); sys.exit(bool(missing) or hits == 0)'

.PHONY: agent-cover
agent-cover: ## Require every shared-skill packager line to run in its unit tests
	rm -rf .gen/agent-unit-coverage
	python3 -m trace --count --missing --coverdir .gen/agent-unit-coverage --module unittest discover -s scripts -p test_package_agents.py
	python3 -c 'from pathlib import Path; import re, sys; lines = Path(".gen/agent-unit-coverage/package-agents.cover").read_text().splitlines(); missing = [line for line in lines if line.startswith(">>>>>>")]; hits = sum(bool(re.match(r"^ *[1-9][0-9]*:", line)) for line in lines); print(f"agent packager coverage: {hits} executed lines, {len(missing)} unexecuted lines"); print("\n".join(missing)); sys.exit(bool(missing) or hits == 0)'


.PHONY: action-cover
action-cover: ## Require every signed-release Action helper line in its contracts
	rm -rf .gen/action-unit-coverage
	python3 -m trace --count --missing --coverdir .gen/action-unit-coverage --module unittest discover -s scripts -p test_action.py
	python3 -c 'from pathlib import Path; import re, sys; lines = Path(".gen/action-unit-coverage/action.cover").read_text().splitlines(); missing = [line for line in lines if line.startswith(">>>>>>")]; hits = sum(bool(re.match(r"^ *[1-9][0-9]*:", line)) for line in lines); print(f"Action coverage: {hits} executed lines, {len(missing)} unexecuted lines"); print("\n".join(missing)); sys.exit(bool(missing) or hits == 0)'

.PHONY: manual
manual: ## Build the rendered user manual into .gen/site
	python3 -m pip install --quiet --disable-pip-version-check --require-hashes -r $(REQS)/manual.txt
	python3 scripts/build-manual.py
	python3 -m mkdocs build

.PHONY: requirements
requirements: ## Re-pin the docs tools' Python requirements, with hashes (needs uv)
	@# Universal from a 3.10 floor, so one file serves every Python CI and
	@# contributors run, each resolving its own markers. 3.9 pinned urllib3,
	@# requests and pymdown-extensions below their security fixes, which
	@# need 3.10.
	@# The pre-commit closure needs 3.11 for the patched filelock line.
	cd $(REQS) && for r in codespell manual zizmor pre-commit; do \
	  minimum=3.10; if [ "$$r" = pre-commit ]; then minimum=3.11; fi; \
	  uv pip compile --quiet --universal --python-version $$minimum --generate-hashes \
	    --custom-compile-command 'make requirements' $$r.in -o $$r.txt; \
	done

.PHONY: manual-serve
manual-serve: ## Serve the manual locally with live reload
	python3 scripts/build-manual.py
	python3 -m mkdocs serve

.PHONY: docs-fix
docs-fix: ## Auto-fix what can be fixed in the docs (table alignment)
	python3 scripts/align-tables.py

.PHONY: lint
lint: ## Run golangci-lint if installed
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run; \
	else \
		echo "golangci-lint not installed; skipping"; \
	fi

.PHONY: tidy
tidy: ## Tidy module dependencies
	go mod tidy

.PHONY: check
check: fmt vet test complexity perf-check docs-lint ## Format, vet, test, complexity, and lint the docs

# The README's demo (AGENTS.md section 7.1.1) is rendered from a script, so
# it shows what draft prints today. vhs needs ttyd and ffmpeg beside it.
DEMO_BIN := $(CURDIR)/.gen/demo

.PHONY: demo
demo: ## Re-render .github/demo.gif from .github/demo.tape (needs vhs, ttyd and ffmpeg)
	@for t in vhs ttyd ffmpeg; do command -v $$t >/dev/null || { echo "make demo needs $$t: see DEVELOPMENT.md"; exit 1; }; done
	@mkdir -p $(DEMO_BIN)
	go build -ldflags '$(LDFLAGS)' -o $(DEMO_BIN)/draft ./cmd/draft
	go build -o $(DEMO_BIN)/dashboard ./examples/dashboard
	DEMO_BIN=$(DEMO_BIN) vhs .github/demo.tape

.PHONY: clean
clean: ## Remove build artefacts
	rm -rf $(BIN_DIR)

.PHONY: help
help: ## Show this help
	@# -h suppresses the filename prefix: MAKEFILE_LIST holds both this file
	@# and GNUmakefile, and without it awk reads the filename as the target.
	@grep -hE '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | \
	  awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-14s\033[0m %s\n", $$1, $$2}'

.PHONY: draftbench
draftbench: ## Measure the native checker and reject drops over two percentage points
	@mkdir -p .gen/draftbench
	go run ./cmd/draftbench run -out .gen/draftbench/authored.json
	go run ./cmd/draftbench compare -baseline bench/check/baselines/authored.json -current .gen/draftbench/authored.json
	go run ./cmd/draftbench prepare -out .gen/draftbench/cases.jsonl
	go run ./cmd/draftbench run -registry live -openalex $(OPENALEX_RECORDINGS) -cases .gen/draftbench/cases.jsonl -out .gen/draftbench/external.json
	go run ./cmd/draftbench compare -baseline bench/check/baselines/external.json -current .gen/draftbench/external.json

# OpenAlex refused GitHub's shared runners with 429s, so draftbench replays
# its recorded answers (CC0). Rerecord after the cases or lookups change.
OPENALEX_RECORDINGS := bench/check/recordings/openalex

.PHONY: draftbench-record
# Answers already recorded are kept, so a run OpenAlex stopped resumes
# where it was without spending its daily budget twice. Delete
# $(OPENALEX_RECORDINGS) first for a fresh set.
draftbench-record: ## Ask OpenAlex live and record its answers for draftbench
	@mkdir -p .gen/draftbench
	go run ./cmd/draftbench prepare -out .gen/draftbench/cases.jsonl
	go run ./cmd/draftbench run -registry live -openalex $(OPENALEX_RECORDINGS) -record -cases .gen/draftbench/cases.jsonl -out .gen/draftbench/external.json
	go run ./cmd/draftbench compare -baseline bench/check/baselines/external.json -current .gen/draftbench/external.json

.PHONY: perf-record perf-table perf-check
PERF_PACKAGES := ./claims ./validate ./internal/pdf ./bench/check
PERF_BENCHMARKS := ^(BenchmarkParse|BenchmarkSplitSections|BenchmarkErrors|BenchmarkFaithfulnessWithClaims|BenchmarkNativeCitation|BenchmarkScoreSuite)$$

perf-record: ## Record five native benchmark repeats with source and machine context
	@mkdir -p .gen/perf
	GOMAXPROCS=1 go test -json -run='^$$' -bench='$(PERF_BENCHMARKS)' -benchmem -benchtime=250ms -count=5 $(PERF_PACKAGES) > .gen/perf/observations.jsonl
	go run ./tools/perftable -record .gen/perf/observations.jsonl -revision "$(shell git rev-parse HEAD)" -go-version "$(shell go env GOVERSION)" -dirty=$(if $(shell git status --porcelain),true,false)

perf-table: ## Regenerate only the README table from verified native observations
	go run ./tools/perftable

perf-check: ## Reject edited observations or README performance-table drift
	go run ./tools/perftable -check
