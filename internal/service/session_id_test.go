package service

import (
	"example.com/field-notes/internal/model"
	"example.com/field-notes/internal/repository"
	"testing"
)

func TestStartingManySessionsProducesUniqueIDs(t *testing.T) {
	svc := NewSessionService(repository.NewSessionStore())
	location := model.Location{Code: "ridge", Latitude: 1, Longitude: 2}
	seen := map[string]bool{}
	for index := 0; index < 32; index++ {
		item, err := svc.Start("observer", location)
		if err != nil {
			t.Fatal(err)
		}
		if seen[item.ID] {
			t.Fatalf("duplicate session id %q at index %d", item.ID, index)
		}
		seen[item.ID] = true
	}
}
