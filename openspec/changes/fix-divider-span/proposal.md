# Fix section divider span sizing

## Why now

Rendering a table whose header contains a spanning cell panics with a nil pointer dereference in `Table.transposeCells` (issue #11, reported 2021 against a much older version and still reproducible in 1.2.2). While reproducing it, two latent siblings surfaced with the same root cause: a footer-only table (no header) panics the same way, and so does a spanning header combined with a footer. The section dividers take their span from the raw header cell count, which undercounts columns when header cells span and is zero without a header. A divider row shorter than the column matrix leaves nil cells in it, and the render panics.

## What changes

Compute the effective column count once per render — the widest sum of cell spans across the header, body, and footer rows, counting an unset or non-positive `Span` as one — and give both section dividers that span. Spanning header and footer cells, and footer-only tables, then render with dividers crossing the full layout. No exported API changes; tables that already rendered keep rendering byte-identically.

Truly ragged tables (rows whose cell spans do not agree on the column count) keep panicking as before; the renderer already documents that spans are assumed to fit the available columns.

## Impact on capabilities

Modify the `table-output` capability: the existing `Render section dividers and table borders` requirement gains the full-width divider-span guarantee. Cell layout, styles, and other capabilities do not change.
