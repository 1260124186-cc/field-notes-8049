package repository

import (
	"example.com/field-notes/internal/model"
	"sync"
)

type ChecklistStore struct {
	mu    sync.RWMutex
	items map[string][]model.ChecklistItem
}

func NewChecklistStore() *ChecklistStore {
	return &ChecklistStore{items: make(map[string][]model.ChecklistItem)}
}
func (s *ChecklistStore) Replace(sessionID string, items []model.ChecklistItem) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.items[sessionID] = append([]model.ChecklistItem(nil), items...)
}
func (s *ChecklistStore) Get(sessionID string) []model.ChecklistItem {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]model.ChecklistItem(nil), s.items[sessionID]...)
}
func (s *ChecklistStore) Ready(sessionID string) bool { return model.ChecklistReady(s.Get(sessionID)) }
func (s *ChecklistStore) Mark(sessionID, key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	items, ok := s.items[sessionID]
	if !ok {
		return false
	}
	for index, item := range items {
		if item.Key == key {
			items[index] = item.CompleteNow()
			s.items[sessionID] = items
			return true
		}
	}
	return false
}
func (s *ChecklistStore) Remove(sessionID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if sessionID == "" {
		return false
	}
	if _, ok := s.items[sessionID]; !ok {
		return false
	}
	delete(s.items, sessionID)
	return true
}
func (s *ChecklistStore) Sessions() int { s.mu.RLock(); defer s.mu.RUnlock(); return len(s.items) }
