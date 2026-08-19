package repository

import (
	"example.com/field-notes/internal/model"
	"sync"
)

type EventStore struct {
	mu     sync.RWMutex
	events []model.Event
}

func NewEventStore() *EventStore { return &EventStore{events: make([]model.Event, 0, 32)} }

func (s *EventStore) Append(event model.Event) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.events = append(s.events, event)
}

func (s *EventStore) Snapshot() []model.Event {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]model.Event(nil), s.events...)
}

func (s *EventStore) Size() int { s.mu.RLock(); defer s.mu.RUnlock(); return len(s.events) }

func (s *EventStore) Empty() bool { return s.Size() == 0 }
