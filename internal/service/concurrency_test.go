package service

import (
	"example.com/field-notes/internal/model"
	"example.com/field-notes/internal/repository"
	"sync"
	"testing"
	"time"
)

func TestConcurrentObservationSubmissionsRemainDistinct(t *testing.T) {
	store := repository.NewEventStore()
	const total = 32
	var group sync.WaitGroup
	for index := 0; index < total; index++ {
		group.Add(1)
		go func() {
			defer group.Done()
			store.Append(model.NewEvent("evt", model.EventObservationCreated, "obs", time.Now()))
		}()
	}
	group.Wait()
	if got := store.Size(); got != total {
		t.Fatalf("event count = %d, want %d", got, total)
	}
}
