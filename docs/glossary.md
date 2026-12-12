# Glossary

Controlled vocabulary for the specs in `specs/`. When a change uses a
synonym, the glossary wins.

| Term                   | Definition                                                                                                                                | Avoid                      |
| ---------------------- | ----------------------------------------------------------------------------------------------------------------------------------------- | -------------------------- |
| Cell                   | One unit of table content with an alignment, a span, and text.                                                                            | field, value               |
| Column                 | One vertical slot of the layout. The header, body, and footer rows all line up on the same columns.                                       | attribute                  |
| Content width          | The widest visible line of a cell after padding to its column width.                                                                      | text length, string length |
| Effective column count | The widest sum of cell spans across the header, body, and footer rows; the number of columns the table is rendered with.                  | table width, table size    |
| Divider                | A horizontal line separating the header from the body or the body from the footer. Drawn with the style's `Divider` glyphs.               | separator, header line     |
| Border                 | The top or bottom horizontal line of the whole table, or the left and right vertical edge glyphs. Drawn with the style's `Border` glyphs. | frame                      |
| Gap                    | The three characters between two adjacent columns' content: one space, the style's cell separator, one space.                             | padding, margin            |
| Line                   | One row of a cell's text between two newlines, after trimming.                                                                            | row                        |
| Span                   | The number of columns a cell covers, counted from its own column to the right. A span of one is a plain cell.                             | colspan, rowspan, merge    |
| Row                    | One horizontal line of cells across the table. The header and footer are one row each; the body holds one row per `Body.Cells` element.   | line, record               |

"Padding" is deliberately not a term: the one-space margins inside a column
and the alignment fill inside a cell are both padding in plain English, so the
specs say which one they mean every time.
