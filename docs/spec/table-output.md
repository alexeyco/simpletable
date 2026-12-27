# Table output

## Purpose

Renders a table's header, body rows, and footer into terminal text and writes
that text to standard output. Relies on [Table styles](table-styles.md) for
glyphs and on [Cell layout](cell-layout.md) for cell geometry.

## Global Constraints

- A table has three sections: `Header` (`Rows [][]*Cell`, or the legacy
  `Cells []*Cell` when `Rows` is empty), `Body` (`Cells [][]*Cell`, one slice
  per row), and `Footer` (`Cells []*Cell`).
- The effective column count is the widest sum of cell spans across the header,
  body, and footer rows, counting an unset or non-positive `Span` as one. Every
  configured header row contributes to this count.
- Each column is rendered with one space of padding on each side of its content,
  separated from the next column by the style's cell separator.
- The package SHALL NOT guarantee that concurrent `String` calls on one shared
  table are safe; rendering distinct tables from distinct goroutines is safe.

## Requirements

### Initialize empty sections

The package SHALL provide a constructor `New` that returns a table with empty
header, body, and footer sections and `StyleDefault` as its style.

#### Create a new table

- **WHEN** a caller creates a table with `New`
- **THEN** the header, body, and footer cell slices are empty
- **AND** the table uses `StyleDefault`

### Choose the configured header rows

When `Header.Rows` is non-empty, the renderer SHALL use those rows in order and
ignore `Header.Cells`; otherwise, non-empty `Header.Cells` SHALL be rendered as
one header row.

#### Prefer multiple header rows

- **WHEN** a header has one or more rows in `Rows` and also has cells in `Cells`
- **THEN** the rows in `Rows` are rendered in order
- **AND** the cells in `Cells` are not rendered

#### Use the legacy single header row

- **WHEN** `Rows` is empty and `Cells` is non-empty
- **THEN** `Cells` is rendered as one header row

### Render sections in order

The renderer SHALL place all non-empty header rows before the body rows and a
non-empty footer after them.

#### Render header rows, body, and footer

- **WHEN** a table has a non-empty header, body rows, and a non-empty footer
- **THEN** all header rows are rendered first in order, the body rows next, and
  the footer last

### Render section dividers

The renderer SHALL place one divider line after the last non-empty header row
and one before a non-empty footer, each only when the active style's divider
center glyph is non-empty. Each divider SHALL span the effective column count.

#### Render configured dividers

- **WHEN** a table has header rows or a footer and the active style has a
  non-empty divider center glyph
- **THEN** a divider line is rendered after the last header row and before the
  footer

#### Span the full layout with spanning cells

- **WHEN** a header cell spans several columns, with or without a spanning
  footer cell
- **THEN** both section dividers cross every column of the rendered layout
- **AND** the table renders without a panic

#### Size the footer divider without a header

- **WHEN** a table has no header cells and a non-empty footer
- **THEN** the footer divider spans the column count of the body rows
- **AND** the table renders without a panic

### Render outer borders

The renderer SHALL place a top border line before the first row and a bottom
border line after the last row, each only when its rendered line is non-empty.

#### Render configured borders

- **WHEN** the active style has a non-empty top or bottom border glyph
- **THEN** the corresponding border line is rendered across every column

### Render a table without rows

A table with no header, body, or footer rows SHALL render as an empty string.

#### Render an empty table

- **WHEN** a newly constructed table has no rows, or its rows are removed
- **THEN** rendering returns an empty string without a panic

### Return newline-separated text

The table's `String` method SHALL return the rendered lines joined with a single
newline character and with no trailing newline.

#### Convert rendered lines to a string

- **WHEN** a caller invokes `String` on a table
- **THEN** consecutive rendered lines are separated by exactly one newline
- **AND** the result does not end with a newline

### Keep output stable across renders

Repeated `String` calls on the same, unchanged table SHALL return byte-identical
output.

#### Render the same table twice

- **WHEN** the same table is rendered twice in a row
- **THEN** both renders produce identical output

#### Render the built-in styles and special content

- **WHEN** representative tables covering all seven built-in styles plus
  multiline, ANSI-colored, CJK-wide, and spanned-cell content are rendered
- **THEN** each rendered string matches its committed `testdata/*.golden`
  fixture byte for byte

### Write rendered text to standard output

The table's `Print` method SHALL write the rendered string to standard output
without adding a newline, and `Println` SHALL write it followed by one newline.

#### Print with and without a trailing newline

- **WHEN** a caller invokes `Print` or `Println`
- **THEN** `Print` writes the rendered string as-is
- **AND** `Println` writes the rendered string followed by a newline

### Render distinct tables concurrently

Rendering different tables from separate goroutines SHALL produce correct output
for each table and SHALL NOT report a data race under the race detector.

#### Render from separate goroutines

- **WHEN** different tables are rendered from separate goroutines under the race
  detector
- **THEN** each table renders correctly
- **AND** no data race is reported

## Out of Scope

- Ragged tables: rows whose cell spans disagree on the column count are assumed
  to fit the available columns and have no defined rendering.
- Performance and allocation budgets of the renderer: they are enforced by
  benchmarks and review, not by this contract.
