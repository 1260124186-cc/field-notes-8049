package workflow

import "example.com/field-notes/internal/model"

func CanTransition(from, to model.ObservationStatus) bool {
	if from == model.StatusDraft && to == model.StatusQueued {
		return true
	}
	if from == model.StatusQueued && to == model.StatusReviewed {
		return true
	}
	return from == to
}
func Transition(item model.Observation, to model.ObservationStatus) (model.Observation, bool) {
	if !CanTransition(item.Status, to) {
		return item, false
	}
	item.Status = to
	return item, true
}
func IsTerminal(status model.ObservationStatus) bool   { return status == model.StatusReviewed }
func StatusName(status model.ObservationStatus) string { return string(status) }
func AllStatuses() []model.ObservationStatus {
	return []model.ObservationStatus{model.StatusDraft, model.StatusQueued, model.StatusReviewed}
}
