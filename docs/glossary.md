# Glossary

Controlled vocabulary for the specs in [`spec/`](spec/). When a change uses a
synonym, the glossary wins.

- **Border** — the top or bottom horizontal line of the whole table, or the left
  and right vertical edge glyphs; drawn with the style's `Border` glyphs. Say
  border, not frame.
- **Cell** — one unit of table content with an alignment, a span, and text. Say
  cell, not field or value.
- **Column** — one vertical slot of the layout; the header, body, and footer
  rows all line up on the same columns. Say column, not attribute.
- **Content width** — the widest visible line of a cell after padding to its
  column width. Say content width, not text length or string length.
- **Divider** — a horizontal line separating the header from the body or the
  body from the footer; drawn with the style's `Divider` glyphs. Say divider,
  not separator or header line.
- **Effective column count** — the widest sum of cell spans across the header,
  body, and footer rows: the number of columns the table is rendered with. Say
  effective column count, not table width or table size.
- **Gap** — the three characters between two adjacent columns' content: one
  space, the style's cell separator, one space. Say gap, not padding or margin.
- **Line** — one row of a cell's text between two newlines, after trimming. Say
  line, not row.
- **Row** — one horizontal line of cells across the table; the header may have
  several rows, the body has one row per `Body.Cells` element, and the footer
  has one row. Say row, not line or record.
- **Span** — the number of columns a cell covers, counted from its own column to
  the right; a span of one is a plain cell. Say span, not colspan, rowspan, or
  merge.

"Padding" is deliberately not a term: the one-space margins inside a column and
the alignment fill inside a cell are both padding in plain English, so the specs
say which one they mean every time.
