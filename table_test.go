package simpletable_test

import (
	"strings"
	"testing"

	"github.com/alexeyco/simpletable"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var _ interface {
	Print()
	Println()
} = (*simpletable.Table)(nil)

func TestNew(t *testing.T) {
	require.NotNil(t, simpletable.New())
}

func TestTable_Carve(t *testing.T) {
	table := simpletable.New()
	table.Body.Cells = [][]*simpletable.Cell{
		{{Span: 3, Text: "abcdefghijklmn"}},
		{{Text: "a"}, {Text: "b"}, {Text: "c"}},
	}

	output := table.String()
	assert.Contains(t, output, "+-----+-----+----+")
	assert.Contains(t, output, "| a   | b   | c  |")
}

func TestTable_HeaderRows(t *testing.T) {
	table := simpletable.New()
	table.SetStyle(simpletable.StyleCompactLite)
	table.Header = &simpletable.Header{
		Cells: []*simpletable.Cell{{Text: "IGNORED"}},
		Rows: [][]*simpletable.Cell{
			{{Span: 2, Text: "GROUP"}, {Text: "STATUS"}},
			{{Text: "NAME"}, {Text: "AGE"}, {Text: "ACTIVE"}},
		},
	}
	table.Body.Cells = [][]*simpletable.Cell{
		{{Text: "Ada"}, {Text: "36"}, {Text: "yes"}},
	}

	lines := strings.Split(table.String(), "\n")
	groupIndex := strings.Index(lines[0], "GROUP")
	nameIndex := strings.Index(lines[1], "NAME")
	dividerIndex := -1
	bodyIndex := -1
	dividerCount := 0
	output := strings.Join(lines, "\n")
	for i, line := range lines {
		if strings.Trim(line, "- ") == "" && strings.Contains(line, "-") {
			dividerIndex = i
			dividerCount++
		}
		if strings.Contains(line, "Ada") {
			bodyIndex = i
		}
	}

	require.Greater(t, groupIndex, -1)
	require.Greater(t, nameIndex, -1)
	require.NotContains(t, output, "IGNORED")
	assert.Less(t, strings.Index(output, "GROUP"), strings.Index(output, "NAME"))
	assert.Equal(t, 1, dividerCount)
	require.Greater(t, dividerIndex, 1)
	require.Greater(t, bodyIndex, dividerIndex)
}

func TestTable_HeaderCellsFallback(t *testing.T) {
	table := simpletable.New()
	table.SetStyle(simpletable.StyleCompactLite)
	table.Header = &simpletable.Header{
		Cells: []*simpletable.Cell{{Text: "LEGACY"}},
	}
	table.Body.Cells = [][]*simpletable.Cell{
		{{Text: "body"}},
	}

	output := table.String()

	assert.Less(t, strings.Index(output, "LEGACY"), strings.Index(output, "body"))
}

func TestTable_EmptyBorderGlyphs(t *testing.T) {
	style := *simpletable.StyleDefault
	border := *style.Border
	style.Border = &border

	table := simpletable.New()
	table.SetStyle(&style)
	table.Body.Cells = [][]*simpletable.Cell{
		{{Text: "A"}, {Text: "B"}},
	}

	border.Top = ""
	assert.Equal(t, "| A | B |\n+---+---+", table.String())

	border.Top = "-"
	border.Bottom = ""
	assert.Equal(t, "+---+---+\n| A | B |", table.String())
}
