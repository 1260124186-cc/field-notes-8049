package repository

import (
	"example.com/field-notes/internal/model"
	"strings"
	"sync"
)

type ObserverStore struct {
	mu    sync.RWMutex
	items map[string]model.Observer
}

func NewObserverStore() *ObserverStore { return &ObserverStore{items: make(map[string]model.Observer)} }
func (s *ObserverStore) Save(item model.Observer) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.items[item.ID] = item
}
func (s *ObserverStore) Get(id string) (model.Observer, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	item, ok := s.items[id]
	return item, ok
}
func (s *ObserverStore) Search(text string) []model.Observer {
	s.mu.RLock()
	defer s.mu.RUnlock()
	text = strings.TrimSpace(text)
	if !model.ValidObserverSearch(text) {
		return []model.Observer{}
	}
	out := make([]model.Observer, 0)
	for _, item := range s.items {
		if item.Matches(text) {
			out = append(out, item)
		}
	}
	return out
}
func (s *ObserverStore) Active() []model.Observer {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]model.Observer, 0)
	for _, item := range s.items {
		if item.Active {
			out = append(out, item)
		}
	}
	return out
}
func (s *ObserverStore) Count() int { s.mu.RLock(); defer s.mu.RUnlock(); return len(s.items) }
func (s *ObserverStore) Deactivate(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	item, ok := s.items[id]
	if !ok {
		return false
	}
	item.Active = false
	s.items[id] = item
	return true
}
