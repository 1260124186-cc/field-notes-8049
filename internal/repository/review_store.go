package repository

import (
	"example.com/field-notes/internal/model"
	"sync"
)

type ReviewStore struct {
	mu    sync.RWMutex
	items map[string]model.Review
}

func NewReviewStore() *ReviewStore {
	return &ReviewStore{items: make(map[string]model.Review)}
}

func (s *ReviewStore) Save(item model.Review) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.items[item.ID] = item
	return nil
}

func (s *ReviewStore) LatestFor(id string) (model.Review, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var found model.Review
	ok := false
	for _, item := range s.items {
		if item.ObservationID == id && (!ok || item.CreatedAt.After(found.CreatedAt)) {
			found, ok = item, true
		}
	}
	return found, ok
}

func (s *ReviewStore) All() []model.Review {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]model.Review, 0, len(s.items))
	for _, item := range s.items {
		out = append(out, item)
	}
	return out
}
