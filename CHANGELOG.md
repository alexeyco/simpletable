# Changelog

## [1.3.4] - 2027-01-02

### Fixed

- A custom style with an empty top or bottom border glyph now omits the entire
  border line, including corners and intersections (#39).

## [1.3.3] - 2026-12-27

### Fixed

- Rendering a table with no rows now returns an empty string instead of
  panicking.

## [1.3.2] - 2026-12-25

### Changed

- Updated `go-runewidth` to 0.0.34. The dependency now loads only the Unicode
  width table needed for the active locale.

## [1.3.1] - 2026-12-20

### Fixed

- Updated Unicode display-width calculations, including two-column emoji
  presentation sequences, by upgrading `go-runewidth` to 0.0.33.

## [1.3.0] - 2026-12-13

### Added

- Multiple header rows: `Header.Rows` renders the configured rows in order and
  takes precedence over the legacy `Header.Cells` single row (#34, #14).

## [1.2.4] - 2026-12-13

### Changed

- Enforced Prettier formatting of every Markdown file through a `.prettierrc`,
  the `make format` and `make format-check` targets, and a Markdown check in the
  `Lint` CI job.
- Tightened `make spec-check`: a requirement now needs `SHALL` or `MUST` and
  every scenario needs `WHEN` before `THEN`; the check also rejects library and
  internal identifiers, and the `cell-layout` spec no longer names any.
- Made `make check` print `check: all gates passed` on success, so its status
  stays visible when the output is trimmed.
- Renamed `docs/specs/` to `docs/spec/`, with unnumbered file names and an
  `index.md` index.
- Brought the repository artifacts to the `artifacts` skill format and dated the
  release headings of this changelog.

## [1.2.3] - 2026-12-12

### Changed

- Replaced the OpenSpec artifacts with behavior specifications under
  `docs/specs/`: one file per capability (`cell-layout`, `table-styles`,
  `table-output`) and a shared glossary in `docs/glossary.md`. `make check` runs
  `make spec-check` instead of `make openspec-validate`.
- Removed pinned agent skill management: `skills-lock.json`, the `make skills`
  and `make skills-update` targets, and the `.agents/` ignore rule.
- Corrected the package documentation: `Cell.Span` spans columns, not rows.

### Fixed

- Fixed a panic when rendering a table whose header contains a spanning cell;
  section dividers now take their span from the effective column count — the
  widest sum of cell spans across header, body, and footer rows — instead of the
  raw header cell count. This also fixes the same panic for footer-only tables
  without a header and for spanning headers combined with a footer (#11).

## [1.2.2] - 2026-12-12

### Fixed

- Fixed cell width measurement for text whose UTF-8 encoding contains byte
  `0x9b` as a continuation byte, such as `ě`; the ANSI escape stripper no longer
  treats that byte as an 8-bit CSI introducer mid-rune, so affected cells are
  sized and rendered at their full width (#29).

## [1.2.1] - 2026-11-17

### Added

- Added frozen-output golden tests (`testdata/*.golden`) that pin
  `Table.String()` byte for byte across all seven built-in styles and multiline,
  ANSI-colored, CJK-wide, and column-spanned content, plus repeated-render and
  concurrent-render checks of the recycled cell content.

### Changed

- Reduced per-render allocations in `Table.String()` by about 50 percent,
  measured on the root `BenchmarkStyle*` suite, by building rendered lines into
  reused buffers, replacing per-line `fmt.Sprintf` and `strings.Repeat` calls,
  pre-sizing slices, and pooling internal cell content objects; rendered output
  and the exported API are unchanged.
- Refreshed the README benchmark figures from the comparison harness after the
  allocation reductions.

## [1.2.0] - 2026-11-14

### Added

- Added a `Makefile` defining all quality-gate commands (`make help` lists
  targets; `make check` runs tests, build, lint, format checks, and OpenSpec
  validation) and pinned agent skill management (`make skills`,
  `make skills-update`).
- Added project-level agent skills pinned in `skills-lock.json`: Go code style,
  testing, performance, and error-handling guidelines, plus a two-axis
  code-review workflow.
- Added a monthly GitHub Actions workflow that opens an issue reminding
  maintainers to review and refresh the README comparison.

### Changed

- Replaced inline commands in the `Quality gates` and `Coveralls` workflows with
  calls to the shared Makefile targets, making the `Makefile` the single source
  for gate commands; the `Test` job now also builds and tests the example
  packages.
- Repositioned the README around a reusable banner, a concise package summary, a
  feature comparison with an evidence legend, and a short quick-start example;
  corrected examples and feature counts to match the package API.

### Fixed

- Fixed broken row alignment when a spanning cell's content widened shared
  columns after another spanning cell had already taken its width from them;
  column growth and spanning-cell width syncing now run as separate passes, so
  rendered geometry no longer depends on the order of spanning cells (#23).

## [1.1.0] - 2026-11-09

### Added

- Added weekly Dependabot updates for Go modules and GitHub Actions, plus
  CODEOWNERS.
- Added repository guidance and OpenSpec baseline specifications.

### Changed

- Replaced Travis CI with GitHub Actions for Go tests, builds, and Coveralls
  reporting on pushes to `master`.
- Updated the Go version to 1.23 and `go-runewidth` to 0.0.31; refreshed README
  badges and `master` references.
- Refactored tests to use `testify` against the public package API, converted
  example benchmark data to typed records, and replaced regular-expression ANSI
  CSI stripping with a byte-wise scanner.

## [1.0.0] - 2021-04-02

### Added

- Terminal tables with headers, body rows, footers, seven built-in styles,
  custom styles, cell alignment, multiline content, and column spanning.
- Unicode-aware display-width calculation and ANSI escape-sequence handling.
- Examples, unit tests, and benchmarks.
- Go module metadata and automated test and coverage reporting with Travis CI
  and Coveralls.

### Fixed

- Corrected cell sizing, padding, dividers, and alignment for spanned and
  Unicode text.
