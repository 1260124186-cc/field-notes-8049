package workflow

import (
	"example.com/field-notes/internal/model"
	"sort"
	"time"
)

type Timeline struct{ Events []model.Event }

func BuildTimeline(events []model.Event) Timeline {
	copyEvents := append([]model.Event(nil), events...)
	sort.Slice(copyEvents, func(i, j int) bool { return copyEvents[i].Timestamp.Before(copyEvents[j].Timestamp) })
	return Timeline{Events: copyEvents}
}
func (t Timeline) Between(start, end time.Time) []model.Event {
	out := make([]model.Event, 0)
	for _, event := range t.Events {
		if !event.Timestamp.Before(start) && !event.Timestamp.After(end) {
			out = append(out, event)
		}
	}
	return out
}
func (t Timeline) ForEntity(id string) []model.Event {
	out := make([]model.Event, 0)
	for _, event := range t.Events {
		if event.EntityID == id {
			out = append(out, event)
		}
	}
	return out
}
func (t Timeline) Latest() (model.Event, bool) {
	if len(t.Events) == 0 {
		return model.Event{}, false
	}
	return t.Events[len(t.Events)-1], true
}
func (t Timeline) CountKind(kind model.EventKind) int {
	count := 0
	for _, event := range t.Events {
		if event.Kind == kind {
			count++
		}
	}
	return count
}
