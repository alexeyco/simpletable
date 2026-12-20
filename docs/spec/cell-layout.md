# Cell layout

## Purpose

Prepares each cell's text for display: measures visible line widths, pads lines
for alignment, matches heights across a row, and sizes columns including cells
that span several of them.

## Global Constraints

- Exported cell fields: `Align` (`int`), `Span` (`int`), `Text` (`string`).
- Alignment values: `AlignLeft` = 0 (default), `AlignCenter` = 1, `AlignRight`
  = 2.
- A cell is spanned when `Span` is greater than one; any other `Span` value
  occupies one column.
- The gap between two adjacent columns' content is exactly three characters: one
  space, the style's cell separator, one space.
- Runes of ambiguous East Asian width count as two columns when the locale names
  an East Asian language and a multibyte charset, and as one column otherwise;
  ambiguous-width Latin letters such as `é` always count as one.

## Requirements

### Split cell text into trimmed lines

The system SHALL split cell text at each newline character, and each resulting
line SHALL have its leading and trailing Unicode whitespace removed before its
width is measured.

#### Prepare multiline cell content

- **WHEN** cell text contains newline-separated lines with surrounding
  whitespace
- **THEN** the lines are stored separately
- **AND** each line has its surrounding whitespace removed

#### Empty and bare newlines produce empty lines

- **WHEN** cell text is empty, or starts, ends, or contains a bare newline
- **THEN** each of those positions yields one empty line of width zero

### Measure visible line width

The system SHALL measure a line's width as its terminal display width after
removing ANSI CSI escape sequences. Each grapheme counts once: at two columns
when it is wide or fullwidth, at zero when it is a combining mark, a zero-width
character, or a control or other non-printing character, and at one column
otherwise. A CSI sequence is `ESC [` or the one-rune `0x9b` introducer followed
by parameter, intermediate, and final bytes, and SHALL NOT contribute to the
width. The `0x9b` byte SHALL be treated as an introducer only when it is a
standalone byte, not when it is a UTF-8 continuation byte of another rune.

#### Measure colored text

- **WHEN** a line contains a CSI escape sequence, such as a color code
- **THEN** the sequence does not contribute to the measured width

#### Measure wide and combining runes

- **WHEN** a line contains East Asian wide or combining characters
- **THEN** each is measured as its terminal display width, not its rune or byte
  count

#### Measure emoji presentation sequences

- **WHEN** a line contains an emoji presentation sequence, such as a heart
  followed by a variation selector
- **THEN** the sequence is measured at two columns

#### A continuation byte is not an introducer

- **WHEN** a line contains a rune whose UTF-8 encoding includes the byte `0x9b`,
  such as `ě`
- **THEN** the rune is measured at its full display width

### Pad lines for alignment

The system SHALL pad every line of a cell to the cell's content width according
to its `Align` value.

#### Align lines within a cell

- **WHEN** a line is shorter than the cell content width
- **THEN** `AlignLeft` pads on the right only
- **AND** `AlignRight` pads on the left only
- **AND** `AlignCenter` pads on both sides with the smaller half on the left

### Match content heights across a row

Content height SHALL equal the number of lines. Padding a cell to a taller
height SHALL append empty lines and SHALL NOT shrink or reorder existing lines.

#### Pad shorter cells in a row

- **WHEN** a row contains cells with different line counts
- **THEN** every cell in the row is padded with empty lines until it has the
  height of the tallest cell

### Size columns from non-spanned cells

Each column's width SHALL equal the widest non-spanned cell placed in it, across
the header, body, and footer.

#### A wide cell widens its column

- **WHEN** a non-spanned cell in any row is wider than every other non-spanned
  cell in its column
- **THEN** the column takes that cell's width
- **AND** every other cell in the column is padded to it

### Fit spanning cells to covered columns

Every spanning cell's content SHALL fit within the total width of its covered
columns and the gaps between them, and the rendered table SHALL NOT depend on
the order in which spanning cells appear.

#### Resize a spanning cell

- **WHEN** a cell has `Span` greater than one and its content exceeds the
  combined width of its covered columns and the gaps between them
- **THEN** the covered columns are widened until the content fits

#### Later spanning cell widens shared columns

- **WHEN** a spanning cell that appears later in the table needs wider columns
  than an earlier spanning cell already covers
- **THEN** the earlier spanning cell's width equals the final total width of its
  covered columns and gaps
- **AND** every rendered row line has the same length

## Out of Scope

- Globally minimal column widths when several spans compete for the same
  columns: each span only guarantees that its own content fits.
- Tables whose rows disagree on the column count; see
  [Table output](table-output.md).
