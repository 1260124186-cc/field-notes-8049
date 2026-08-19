package repository

import (
	"example.com/field-notes/internal/model"
	"sync"
)

type SpecimenStore struct {
	mu    sync.RWMutex
	items map[string]model.Specimen
}

func NewSpecimenStore() *SpecimenStore {
	return &SpecimenStore{items: make(map[string]model.Specimen)}
}

func (s *SpecimenStore) Save(item model.Specimen) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !item.SafeTemperature() {
		return model.ErrInvalid
	}
	if _, exists := s.items[item.ID]; exists {
		return model.ErrConflict
	}
	s.items[item.ID] = item.Clone()
	return nil
}

func (s *SpecimenStore) ListForObservation(id string) []model.Specimen {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]model.Specimen, 0)
	for _, item := range s.items {
		if item.ObservationID == id {
			result = append(result, item.Clone())
		}
	}
	return result
}

func (s *SpecimenStore) Count() int { s.mu.RLock(); defer s.mu.RUnlock(); return len(s.items) }
