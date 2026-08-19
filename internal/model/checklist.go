package model

import "strconv"

type ChecklistItem struct {
	Key      string `json:"key"`
	Label    string `json:"label"`
	Required bool   `json:"required"`
	Complete bool   `json:"complete"`
}

func (c ChecklistItem) Valid() bool                      { return c.Key != "" && c.Label != "" }
func (c ChecklistItem) Ready() bool                      { return !c.Required || c.Complete }
func (c ChecklistItem) CompleteNow() ChecklistItem       { c.Complete = true; return c }
func (c ChecklistItem) Reset() ChecklistItem             { c.Complete = false; return c }
func (c ChecklistItem) SameKey(other ChecklistItem) bool { return c.Key == other.Key }
func (c ChecklistItem) Status() string {
	if c.Complete {
		return "complete"
	}
	return "open"
}
func ChecklistProgressLabel(completed, total int) string {
	return strconv.Itoa(completed) + "/" + strconv.Itoa(total)
}
func ChecklistReady(items []ChecklistItem) bool {
	for _, item := range items {
		if !item.Ready() {
			return false
		}
	}
	return true
}
