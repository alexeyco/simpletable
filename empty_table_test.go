package simpletable_test

import (
	"testing"

	"github.com/alexeyco/simpletable"
)

func TestEmptyTableRendersEmptyString(t *testing.T) {
	table := simpletable.New()
	if got := table.String(); got != "" {
		t.Fatalf("new table: got %q, want empty output", got)
	}

	table.Body.Cells = [][]*simpletable.Cell{{{Text: "item"}}}
	if got := table.String(); got == "" {
		t.Fatal("populated table rendered empty")
	}
	table.Body.Cells = nil
	if got := table.String(); got != "" {
		t.Fatalf("cleared table: got %q, want empty output", got)
	}
}
