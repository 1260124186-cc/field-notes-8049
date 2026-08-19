package workflow

import (
	"example.com/field-notes/internal/model"
	"testing"
)

func TestChecklistLabelSupportsDoubleDigitCounts(t *testing.T) {
	items := make([]model.ChecklistItem, 12)
	for index := range items {
		items[index] = model.ChecklistItem{Key: string(rune('a' + index)), Label: "item", Complete: index < 10}
	}
	if got := ChecklistLabel(items); got != "10/12" {
		t.Fatalf("label=%q want 10/12", got)
	}
}
