package workflow

import "example.com/field-notes/internal/model"

func RequiredItems(items []model.ChecklistItem) []model.ChecklistItem {
	out := make([]model.ChecklistItem, 0)
	for _, item := range items {
		if item.Required {
			out = append(out, item)
		}
	}
	return out
}
func CompletedItems(items []model.ChecklistItem) []model.ChecklistItem {
	out := make([]model.ChecklistItem, 0)
	for _, item := range items {
		if item.Complete {
			out = append(out, item)
		}
	}
	return out
}
func CompletionRatio(items []model.ChecklistItem) float64 {
	if len(items) == 0 {
		return 1
	}
	return float64(len(CompletedItems(items))) / float64(len(items))
}
func MissingKeys(items []model.ChecklistItem) []string {
	out := make([]string, 0)
	for _, item := range items {
		if !item.Ready() {
			out = append(out, item.Key)
		}
	}
	return out
}
func ChecklistLabel(items []model.ChecklistItem) string {
	return string(rune('0'+len(CompletedItems(items)))) + "/" + string(rune('0'+len(items)))
}
