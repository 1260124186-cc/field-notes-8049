package service

import (
	"example.com/field-notes/internal/repository"
	"testing"
)

func TestBlankObserverSearchReturnsNoResults(t *testing.T) {
	store := repository.NewObserverStore()
	svc := NewObserverService(store)
	if _, err := svc.Register("obs-1", "Mina", "north"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Register("obs-2", "Rui", "south"); err != nil {
		t.Fatal(err)
	}
	got := svc.Search(" ")
	if len(got) != 0 {
		t.Fatalf("blank search returned %d observers", len(got))
	}
}
