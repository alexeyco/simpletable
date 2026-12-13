# Behavior specification

What the `simpletable` package does, as observable scenarios: how a cell's text
is prepared, how a table is rendered, and which styles it ships. Terms are in
the [glossary](../glossary.md).

## Capabilities

- [Cell layout](cell-layout.md) — measures visible line widths, pads lines for
  alignment, matches heights across a row, and sizes columns including cells
  that span several of them.
- [Table output](table-output.md) — renders a table's header rows, body rows,
  and footer into terminal text and writes that text to standard output.
- [Table styles](table-styles.md) — the built-in table styles and
  caller-supplied styles.

## Out of Scope

- Color: callers supply it as ANSI escape sequences inside cell text.
- Ragged tables whose rows disagree on the column count.
- Globally minimal column widths when several spans compete for the same
  columns.
- Performance and allocation budgets of the renderer.
