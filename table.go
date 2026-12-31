package simpletable

import (
	"fmt"
	"math"
	"strings"
)

// Table is the main table object.
type Table struct {
	Header   *Header
	Body     *Body
	Footer   *Footer
	style    *Style
	rows     []*tblRow
	columns  []*tblColumn
	spanned  []*Cell
	dividers []*dividerCell
}

// SetStyle sets the table style.
func (t *Table) SetStyle(style *Style) {
	t.style = style
}

// String returns the rendered table as a string. A table with no rows renders
// as an empty string.
func (t *Table) String() string {
	t.refresh()

	// Cell spans are assumed to fit the available columns.

	t.initCellContent()
	t.prepareRows()
	if len(t.rows) == 0 {
		return ""
	}
	t.prepareColumns()

	t.resizeRows()
	t.resizeColumns()

	var b strings.Builder
	written := false

	// writeLine appends one rendered line to b, separating consecutive
	// lines with a newline exactly as strings.Join would.
	writeLine := func(line string) {
		if written {
			_ = b.WriteByte('\n')
		}

		written = true
		_, _ = b.WriteString(line)
	}

	top := t.borderTop()
	if top != "" {
		writeLine(top)
	}

	for _, r := range t.rows {
		for _, line := range t.borderLeftRight(r.toStringSlice(), r.isDivider()) {
			writeLine(line)
		}
	}

	bottom := t.borderBottom()
	if bottom != "" {
		writeLine(bottom)
	}

	return b.String()
}

// Print writes the rendered table to standard output.
func (t *Table) Print() {
	fmt.Print(t.String())
}

// Println writes the rendered table to standard output followed by a newline.
func (t *Table) Println() {
	fmt.Println(t.String())
}

// refresh resets the table metadata in t.rows, t.columns, t.spanned, and t.dividers.
func (t *Table) refresh() {
	t.rows = []*tblRow{}
	t.columns = []*tblColumn{}
	t.spanned = []*Cell{}
	t.dividers = []*dividerCell{}
}

// borderTop returns the top table border.
func (t *Table) borderTop() string {
	s := t.style.Border
	return t.line(s.TopLeft, s.Top, s.TopRight, s.TopIntersection)
}

// borderBottom returns the bottom table border.
func (t *Table) borderBottom() string {
	s := t.style.Border
	return t.line(s.BottomLeft, s.Bottom, s.BottomRight, s.BottomIntersection)
}

// borderLeftRight returns the bordered row as a string slice.
func (t *Table) borderLeftRight(s []string, d bool) []string {
	if d {
		return s
	}

	for i, v := range s {
		s[i] = t.style.Border.Left + v + t.style.Border.Right
	}

	return s
}

// line returns a border or divider line as a string.
func (t *Table) line(l, c, r, i string) string {
	if c == "" {
		return ""
	}

	n := len(l) + len(r)

	for k, col := range t.columns {
		n += (col.getWidth() + 2) * len(c)
		if k > 0 {
			n += len(i)
		}
	}

	var b strings.Builder
	b.Grow(n)

	_, _ = b.WriteString(l)

	for k, col := range t.columns {
		if k > 0 {
			_, _ = b.WriteString(i)
		}

		for rep := col.getWidth() + 2; rep > 0; rep-- {
			_, _ = b.WriteString(c)
		}
	}

	_, _ = b.WriteString(r)

	return b.String()
}

// textSlice2CellSlice casts []*Cell to []cellInterface cause it's not possible do this:
//
//	s := append([]cellInterface{}, t...)
func (t *Table) textSlice2CellSlice(c []*Cell) []cellInterface {
	r := []cellInterface{}

	for _, tc := range c {
		r = append(r, tc)
	}

	return r
}

// initCellContent loads content for all cells in the table header, body, and footer.
func (t *Table) initCellContent() {
	for _, row := range t.headerRows() {
		t.initContent(row...)
	}

	for _, c := range t.Body.Cells {
		t.initContent(c...)
	}

	t.initContent(t.Footer.Cells...)
}

// initContent loads content for a slice of cells.
func (t *Table) initContent(s ...*Cell) {
	for _, c := range s {
		// The cell's previous content object is dead once replaced: all
		// render metadata is rebuilt on every String() call. A cell
		// rendered for the first time has no content yet, and a typed nil
		// in the pool would later produce a nil object from Get, so the
		// nil check guards the Put.
		if c.content != nil {
			contentPool.Put(c.content)
		}

		c.content = newContent(c.Text)
	}
}

// prepareRows fills t.rows from the table header, body, and footer.
func (t *Table) prepareRows() {
	// Section dividers span the effective column count, not the raw header
	// cell count: spanning header cells cover more than one column each,
	// and without a header the raw count is zero. A short divider row
	// leaves nil cells in the column matrix and panics the render.
	cols := t.columnCount()

	headerRows := t.headerRows()
	if len(headerRows) > 0 {
		for _, row := range headerRows {
			t.rows = append(t.rows, &tblRow{
				Cells: t.textSlice2CellSlice(row),
				Table: t,
			})
		}

		d := &dividerCell{
			span: cols,
		}

		if t.style.Divider.Center != "" {
			t.rows = append(t.rows, &tblRow{
				Cells: []cellInterface{
					d,
				},
				Table: t,
			})
		}

		t.dividers = append(t.dividers, d)
	}

	for _, r := range t.Body.Cells {
		t.rows = append(t.rows, &tblRow{
			Cells: t.textSlice2CellSlice(r),
			Table: t,
		})
	}

	flen := len(t.Footer.Cells)
	if flen > 0 {
		d := &dividerCell{
			span: cols,
		}

		if t.style.Divider.Center != "" {
			t.rows = append(t.rows, &tblRow{
				Cells: []cellInterface{
					d,
				},
				Table: t,
			})
		}

		t.dividers = append(t.dividers, d)

		t.rows = append(t.rows, &tblRow{
			Cells: t.textSlice2CellSlice(t.Footer.Cells),
			Table: t,
		})
	}
}

// headerRows returns the configured header rows, falling back to the legacy
// single-row Cells field when Rows is empty.
func (t *Table) headerRows() [][]*Cell {
	if len(t.Header.Rows) > 0 {
		return t.Header.Rows
	}

	if len(t.Header.Cells) > 0 {
		return [][]*Cell{t.Header.Cells}
	}

	return nil
}

// columnCount returns the effective number of table columns: the widest
// sum of cell spans across the header, body, and footer rows. An unset or
// non-positive Span counts as one column.
func (t *Table) columnCount() int {
	cols := 0

	count := func(cells []*Cell) {
		n := 0
		for _, c := range cells {
			n += max(c.Span, 1)
		}

		cols = max(cols, n)
	}

	for _, row := range t.headerRows() {
		count(row)
	}
	for _, r := range t.Body.Cells {
		count(r)
	}
	count(t.Footer.Cells)

	return cols
}

// prepareColumns fills t.columns from t.rows.
func (t *Table) prepareColumns() {
	m := [][]cellInterface{}

	for _, r := range t.rows {
		row := []cellInterface{}

		for _, c := range r.Cells {
			row = append(row, c)
			span := 0
			var p cellInterface
			var tc *Cell

			switch v := c.(type) {
			case *Cell:
				span = v.Span
				p = v
				tc = v
			case *dividerCell:
				span = v.span
				p = v
			}

			if span > 1 {
				empty := []*emptyCell{}

				for i := 1; i < span; i++ {
					empty = append(empty, &emptyCell{
						parent: p,
					})
				}

				for _, c := range empty {
					row = append(row, c)
				}

				if tc != nil {
					t.spanned = append(t.spanned, tc)
				}

				switch v := c.(type) {
				case *Cell:
					v.children = empty
				case *dividerCell:
					v.children = empty
				}
			}
		}

		m = append(m, row)
	}

	m = t.transposeCells(m)
	for _, r := range m {
		c := &tblColumn{
			Cells: r,
			Table: t,
		}

		for _, cell := range c.Cells {
			cell.setColumn(c)
		}

		t.columns = append(t.columns, c)
	}
}

// transposeCells transposes the cells matrix to fill t.columns.
func (t *Table) transposeCells(i [][]cellInterface) [][]cellInterface {
	r := [][]cellInterface{}

	for x := 0; x < len(i[0]); x++ {
		r = append(r, make([]cellInterface, len(i)))
	}

	for x, row := range i {
		for y, c := range row {
			r[y][x] = c
		}
	}

	return r
}

// resizeRows sets each row to the height of its tallest cell.
func (t *Table) resizeRows() {
	for _, r := range t.rows {
		r.resize()
	}
}

// resizeColumns calculates column widths from text cells and dividers.
func (t *Table) resizeColumns() {
	for _, c := range t.columns {
		c.resize()
	}

	// Grow columns to fit spanned cells first: increments change the span
	// width of other spanned cells, so cell widths must be synced in a
	// separate pass.
	for _, c := range t.spanned {
		c.growColumns()
	}

	for _, c := range t.spanned {
		c.syncColumns()
	}

	for _, d := range t.dividers {
		s := t.size()
		d.setWidth(s)
	}
}

// incrementColumns increases each column width by the specified length.
func (t *Table) incrementColumns(c []*tblColumn, length int) {
	sizes := t.carve(length, len(c))

	for i, col := range c {
		col.incrementWidth(sizes[i])
	}
}

// carve splits length into parts whose values sum to length.
func (t *Table) carve(length, parts int) []int {
	r := []int{}
	step := int(math.Floor(float64(length) / float64(parts)))
	if step*parts != length {
		step++
	}

	for i := 0; i < parts; i++ {
		var n int
		if length < step {
			n = length
		} else {
			n = step
		}

		length -= n
		r = append(r, n)
	}

	return r
}

// size returns table content size.
func (t *Table) size() int {
	return t.rows[0].len()
}

// New is a Table constructor. It loads struct data, ready to be manipulated.
func New() *Table {
	return &Table{
		style: StyleDefault,
		Header: &Header{
			Cells: []*Cell{},
			Rows:  [][]*Cell{},
		},
		Body: &Body{
			Cells: [][]*Cell{},
		},
		Footer: &Footer{
			Cells: []*Cell{},
		},
		rows:     []*tblRow{},
		columns:  []*tblColumn{},
		spanned:  []*Cell{},
		dividers: []*dividerCell{},
	}
}
