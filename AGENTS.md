# Agent guide

Keep this file focused on agent-specific constraints and repository gotchas. Put
user-facing usage in `README.md`, contribution guidance in `CONTRIBUTING.md`,
and observable product behavior in `docs/spec/`.

## Working in this repository

- Inspect the working tree before editing. Preserve existing user changes and
  keep each task's diff limited to its scope.
- Treat the Go source and tests as the authority for current behavior. Verify
  claims and public API details before changing documentation; do not copy
  potentially stale README statements as facts.
- Behavior specifications in `docs/spec/` are contracts for externally visible
  behavior, one numbered file per capability with `README.md` as the index; they
  name no internal functions or types. `docs/glossary.md` is their controlled
  vocabulary: use its terms in specs, code comments, and commit messages, and
  add an entry only when a spec uses the term. Record a behavior change in the
  spec in the same change as the code, and keep each requirement backed by a
  test. `make spec-check` fails when a file lacks a required section, a
  requirement has no scenario or no `SHALL`, a scenario lacks `WHEN` before
  `THEN`, the text names a function or internal identifier, or the index or
  glossary is malformed.
- Treat exported Go APIs and rendered table output as compatibility contracts.
  Make behavior changes intentional, cover them with focused tests, and update
  relevant documentation.
- Avoid adding dependencies when the standard library or existing packages
  suffice. For a new or updated dependency, check Go-version compatibility and
  explain the maintenance or functionality it provides.

## Go checks

- Run checks through the `Makefile`; the CI workflows call these same targets,
  so the Makefile is the single source for gate commands. Use `make help` to
  list targets. Run `make check` before reporting a code change as verified; run
  the narrowest relevant target (`make test`, `make lint`, `make fmt-check`,
  `make spec-check`) while iterating.
- The coverage workflow runs `make cover`
  (`go test -coverprofile=coverage.out ./...`) and uploads its report to
  Coveralls on pushes to `master`.
- For performance changes, measure a representative baseline with `make bench`
  and compare afterwards. Do not claim an optimization without benchmark
  evidence. `make bench-compare` runs the third-party comparison benchmarks in
  the `bench` package of `_example/03-benchmarks-with-others`.

## Git boundaries

- Do not commit, push, merge, tag, or rewrite history unless the user explicitly
  requests that action.
- Do not stage, discard, or overwrite unrelated changes. Before any requested
  Git write, review the exact paths and preserve the rest of the working tree.
- Report checks that actually ran and their observed results; distinguish
  unverified behavior from verified behavior.
