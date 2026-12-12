.DEFAULT_GOAL := help

# The Go toolchain skips directories beginning with "_", so ./... never
# covers the example packages; they must be listed explicitly.
EXAMPLES := ./_example/01-styles-demo ./_example/02-ugly-span ./_example/04-multiline ./_example/05-colorize
BENCH_DIR := _example/03-benchmarks-with-others

## Help

.PHONY: help
help: ## List available targets
	@awk 'BEGIN {FS = ":.*## "} /^[A-Za-z0-9_-]+:.*## / {printf "  %-18s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

## Go checks

.PHONY: test
test: ## Run tests for the root module and the examples
	go test ./... $(EXAMPLES)

.PHONY: build
build: ## Build the root module and the examples
	go build ./... $(EXAMPLES)

.PHONY: lint
lint: ## Run golangci-lint over every module, as CI does
	golangci-lint run ./... $(EXAMPLES)
	cd $(BENCH_DIR) && golangci-lint run --config=../../.golangci.yml ./...

.PHONY: fmt
fmt: ## Format all modules with golangci-lint
	golangci-lint fmt --config .golangci.yml ./... $(EXAMPLES)
	cd $(BENCH_DIR) && golangci-lint fmt --config ../../.golangci.yml

.PHONY: fmt-check
fmt-check: ## Fail if any module is not formatted, as CI does
	golangci-lint fmt --config .golangci.yml --diff ./... $(EXAMPLES)
	cd $(BENCH_DIR) && golangci-lint fmt --config ../../.golangci.yml --diff

.PHONY: cover
cover: ## Produce coverage.out, the same file the Coveralls action uploads
	go test -coverprofile=coverage.out ./...

## Benchmarks

.PHONY: bench
bench: ## Run root-module benchmarks with allocation counts
	go test -run '^$$' -bench . -benchmem .

.PHONY: bench-compare
bench-compare: ## Run the third-party comparison benchmarks (module 03, bench package)
	cd $(BENCH_DIR) && go test -run '^$$' -bench . -benchmem ./bench

.PHONY: bench-compare-check
bench-compare-check: ## Fail unless module 03's bench package lists all three comparison benchmarks
	@cd $(BENCH_DIR) && listed=$$(go test -list 'Benchmark.*' ./bench); \
	for b in BenchmarkSimpletable BenchmarkTermtables BenchmarkUITable; do \
		echo "$$listed" | grep -qx "$$b" || { echo "bench-compare-check: missing benchmark $$b" >&2; exit 1; }; \
	done

## Specs

# Each spec needs a level-one title, and every requirement (###) needs at
# least one scenario, recognized by its THEN line.
.PHONY: specs-check
specs-check: ## Fail if a spec file lacks a title or a requirement lacks a scenario
	@status=0; for f in docs/specs/*.md; do \
		grep -q '^# ' "$$f" || { echo "specs-check: $$f has no level-one title" >&2; status=1; }; \
		awk '/^### / { if (req && !then) { printf "specs-check: %s: requirement \"%s\" has no THEN scenario\n", FILENAME, req > "/dev/stderr"; fail = 1 } req = $$0; then = 0 } /^- \*\*THEN\*\*/ { then = 1 } END { if (req && !then) { printf "specs-check: %s: requirement \"%s\" has no THEN scenario\n", FILENAME, req > "/dev/stderr"; fail = 1 } exit fail }' "$$f" || status=1; \
	done; exit $$status

## Aggregates

.PHONY: check
check: test build lint fmt-check bench-compare-check specs-check ## Run every local gate: test, build, lint, format, benchmark lock, specs

## Skills

.PHONY: skills
skills: ## Restore pinned agent skills from skills-lock.json into .agents/skills
	# "experimental_install" is the upstream CLI name for restoring exactly
	# what skills-lock.json pins; it is marked experimental by the skills CLI.
	npx -y skills experimental_install

.PHONY: skills-update
skills-update: ## Refresh skills from upstream and update skills-lock.json
	npx -y skills update -p -y
