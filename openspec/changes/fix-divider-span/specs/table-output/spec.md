## MODIFIED Requirements

### Requirement: Render section dividers and table borders

The table renderer SHALL include a section divider after a non-empty header or before a non-empty footer only when the active style's divider center glyph is non-empty. It SHALL include top and bottom borders when their rendered border lines are non-empty. Each section divider SHALL span the effective column count: the widest sum of cell spans across the header, body, and footer rows, counting an unset or non-positive `Span` as one.

#### Scenario: Render configured dividers and borders

**WHEN** a table has a non-empty header or footer and the active style has a non-empty divider center glyph
**THEN** the output includes the divider after the header or before the footer; top and bottom borders are included when their rendered lines are non-empty

#### Scenario: Span the full layout with spanning cells

**WHEN** a header cell spans several columns, with or without a spanning footer cell
**THEN** both section dividers cross every column of the rendered layout, and the table renders without a panic (issue #11)

#### Scenario: Size the footer divider without a header

**WHEN** a table has no header rows and a non-empty footer
**THEN** the footer divider spans the column count of the body rows, and the table renders without a panic
