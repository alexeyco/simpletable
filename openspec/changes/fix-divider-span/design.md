# Design

## Context

`Table.prepareRows` appends the header row, the body rows, and the footer row, creating a `dividerCell` between header and body and another before the footer. Both dividers took `span: len(t.Header.Cells)`. `Table.prepareColumns` later pads every spanning cell with `emptyCell` placeholders, so a divider row must be exactly as wide as the column matrix; a shorter row leaves nil entries that panic `transposeCells` and `setColumn`. See proposal.md - Why for the failing tables (issue #11 plus two latent variants).

Constraints: the exported API and the rendered output of existing valid tables are compatibility contracts, and `Table.String` runs on every render, so the fix must not add measurable allocations.

## Goals / Non-Goals

**Goals:**

- Section dividers always span the full effective column count, for spanning header or footer cells and for tables without a header.
- Output of tables that already rendered stays byte-identical (guarded by the golden fixtures).
- One column-count computation per render, no per-row allocations.

**Non-Goals:**

- Do not make ragged tables render: rows whose spans disagree on the column count keep panicking, as documented in `Table.String`.
- Do not change divider rendering itself; `dividerCell.lines` already draws a full-width line across every column, so the span only fixes the column-matrix structure.

## Decisions

Add an unexported `Table.columnCount` returning the widest sum of cell spans across header, body, and footer rows, and use it for both dividers in `prepareRows`.

- Widest row, not header sum: the header (when present) is the transpose reference and usually defines the layout, but a footer-only table has no header at all, and a footer may legitimately span the same full width. Taking the maximum over all rows covers both dividers with one number and changes nothing for tables where every row already agrees, since there the maximum equals the old header count.
- `max(c.Span, 1)` per cell: `Span` is an `int` field whose zero value means the default single column, matching `Cell.isSpanned` treating `Span > 1` as spanning. Values below one cannot produce fewer than one column.
- Computed in `prepareRows` rather than stored on `Table`: the count depends only on user cell data, which is already re-read on every render; a cached field would need the same reset discipline as `rows` and `columns` for no benefit.
- The three former panic reproductions (spanning header; footer without header; spanning header with footer) are frozen as golden fixtures `spanned-header` and `footer-only` instead of panic-asserting unit tests, so the rendered geometry is pinned byte for byte like the other behaviors.
