package repository

import (
	"example.com/field-notes/internal/model"
	"fmt"
	"sort"
	"sync"
)

type ObservationStore struct {
	mu    sync.RWMutex
	items map[string]model.Observation
}

func NewObservationStore() *ObservationStore {
	return &ObservationStore{items: make(map[string]model.Observation)}
}

func (s *ObservationStore) Save(item model.Observation) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(item.Tags) > 12 {
		return model.ErrInvalid
	}
	if _, ok := s.items[item.ID]; ok {
		return model.ErrConflict
	}
	s.items[item.ID] = item.Clone()
	return nil
}

func (s *ObservationStore) Update(item model.Observation) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.items[item.ID]; !ok {
		return model.ErrNotFound
	}
	s.items[item.ID] = item.Clone()
	return nil
}

func (s *ObservationStore) Get(id string) (model.Observation, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	item, ok := s.items[id]
	if !ok {
		// 保留 sentinel，便于上层用 errors.Is 识别"记录不存在"
		return model.Observation{}, fmt.Errorf("observation missing: %w", model.ErrNotFound)
	}
	return item.Clone(), nil
}

func (s *ObservationStore) List(filter model.ObservationFilter) []model.Observation {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]model.Observation, 0, len(s.items))
	for _, item := range s.items {
		if filter.Matches(item) {
			result = append(result, item.Clone())
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].CreatedAt.Before(result[j].CreatedAt) })
	return result
}
