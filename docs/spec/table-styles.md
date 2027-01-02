# Table styles

## Purpose

Exposes the built-in table styles and lets callers supply their own. A style
fixes the border, section-divider, and cell-separator glyphs that
[Table output](table-output.md) renders with.

## Global Constraints

- The seven built-in styles are package variables of type `*Style`:
  `StyleDefault`, `StyleCompact`, `StyleCompactLite`, `StyleCompactClassic`,
  `StyleMarkdown`, `StyleRounded`, `StyleUnicode`.
- `StyleDefault` is the style of every newly created table.

## Requirements

### Provide seven built-in styles

The package SHALL provide exactly seven built-in styles: Default, Compact,
Compact Lite, Compact Classic, Markdown, Rounded, and Unicode.

#### Access a built-in style

- **WHEN** a caller references one of the seven built-in style variables
- **THEN** it is a non-nil `*Style`

### Expose style components

A `Style` SHALL expose a `Border` of type `*BorderStyle`, a `Divider` of type
`*DividerStyle`, and a `Cell` string used between two adjacent cells.
`BorderStyle` SHALL hold `TopLeft`, `Top`, `TopRight`, `Right`, `BottomRight`,
`Bottom`, `BottomLeft`, `Left`, `TopIntersection`, and `BottomIntersection`.
`DividerStyle` SHALL hold `Left`, `Center`, `Right`, and `Intersection`.

#### Inspect style components

- **WHEN** a caller reads a `Style` value
- **THEN** `Border`, `Divider`, and `Cell` are present
- **AND** `Border` and `Divider` carry their respective component fields

### Apply a caller-supplied style

The table's `SetStyle` method SHALL make the supplied `*Style` the style used by
subsequent renders of that table.

#### Set a custom style

- **WHEN** a caller invokes `SetStyle` with a `*Style`
- **THEN** the next and every later render of that table uses the supplied
  style's glyphs

### Empty glyphs remove the corresponding line

A style component SHALL be treated as absent when its string is empty: an empty
top or bottom border glyph SHALL remove that border line, and an empty divider
center glyph SHALL remove section dividers.

#### Style with no outer border

- **WHEN** a table uses a style whose top and bottom border glyphs are empty,
  such as `StyleCompactClassic`
- **THEN** the rendered output starts with the header row and ends with the last
  row, with no border lines

#### Omit one border of a custom style

- **WHEN** a style has an empty top or bottom border glyph but keeps the corners
  and intersections for that border
- **THEN** the entire border line is omitted
- **AND** the opposite border is rendered if its glyph is non-empty

#### Style with no dividers

- **WHEN** a table uses a style whose divider center glyph is empty
- **THEN** no section divider is rendered between header, body, and footer

## Out of Scope

- Color: a style carries no color information; color is supplied by callers as
  ANSI escape sequences inside cell text.
