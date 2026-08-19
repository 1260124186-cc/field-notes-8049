package workflow

import (
	"example.com/field-notes/internal/model"
	"testing"
	"time"
)

func TestTimelinePreservesInsertionOrderForEqualTimestamps(t *testing.T) {
	at := time.Unix(100, 0)
	events := []model.Event{
		{ID: "evt-b", Kind: model.EventReviewed, Timestamp: at},
		{ID: "evt-a", Kind: model.EventObservationCreated, Timestamp: at},
	}
	got := BuildTimeline(events)
	if got.Events[0].ID != "evt-a" || got.Events[1].ID != "evt-b" {
		t.Fatalf("equal-timestamp order is not deterministic: %#v", got.Events)
	}
}
