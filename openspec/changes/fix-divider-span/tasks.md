# Tasks

## 1. Make section dividers span the effective column count

- [x] 1.1 Add unexported `Table.columnCount` in `table.go`: the widest sum of cell spans across header, body, and footer rows, with `max(c.Span, 1)` per cell. Map to scenario `Span the full layout with spanning cells`.
- [x] 1.2 In `Table.prepareRows` in `table.go`, set both `dividerCell` spans to `columnCount()` instead of `len(t.Header.Cells)`. Map to scenarios `Span the full layout with spanning cells` and `Size the footer divider without a header`.

## 2. Cover the regression

- [x] 2.1 Add golden cases `spanned-header` (spanning header cell plus full-span footer, both dividers) and `footer-only` (no header, footer divider) to `golden_test.go`, generate their `testdata/*.golden` fixtures with `-update-golden`, and verify the pre-existing fixtures are unchanged. Map to scenarios `Span the full layout with spanning cells` and `Size the footer divider without a header`.

## 3. Verify

- [x] 3.1 Run `make check`; expect tests, lint, format, and OpenSpec validation to pass and every pre-existing golden fixture to be byte-identical.
