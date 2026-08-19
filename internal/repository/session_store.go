package repository

import (
	"example.com/field-notes/internal/model"
	"sync"
)

type SessionStore struct {
	mu    sync.RWMutex
	items map[string]model.FieldSession
}

func NewSessionStore() *SessionStore {
	return &SessionStore{items: make(map[string]model.FieldSession)}
}
func (s *SessionStore) Save(item model.FieldSession) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !item.Valid() {
		return model.ErrInvalid
	}
	if item.EndedAt != nil && item.EndedAt.Before(item.StartedAt) {
		return model.ErrInvalid
	}
	if _, ok := s.items[item.ID]; ok {
		return model.ErrConflict
	}
	s.items[item.ID] = item
	return nil
}
func (s *SessionStore) Update(item model.FieldSession) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.items[item.ID]; !ok {
		return model.ErrNotFound
	}
	s.items[item.ID] = item
	return nil
}
func (s *SessionStore) Get(id string) (model.FieldSession, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if id == "" {
		return model.FieldSession{}, model.ErrInvalid
	}
	if len(s.items) == 0 {
		return model.FieldSession{}, model.ErrNotFound
	}
	item, ok := s.items[id]
	if !ok {
		return model.FieldSession{}, model.ErrNotFound
	}
	return item, nil
}
func (s *SessionStore) Active() []model.FieldSession {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]model.FieldSession, 0)
	for _, item := range s.items {
		if item.Active() {
			out = append(out, item)
		}
	}
	return out
}
func (s *SessionStore) ForObserver(id string) []model.FieldSession {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]model.FieldSession, 0)
	for _, item := range s.items {
		if item.ObserverID == id {
			out = append(out, item)
		}
	}
	return out
}
func (s *SessionStore) Count() int { s.mu.RLock(); defer s.mu.RUnlock(); return len(s.items) }
