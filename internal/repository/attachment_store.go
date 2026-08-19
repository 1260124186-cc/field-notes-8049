package repository

import (
	"example.com/field-notes/internal/model"
	"sync"
)

type AttachmentStore struct {
	mu    sync.RWMutex
	items map[string]model.Attachment
}

func NewAttachmentStore() *AttachmentStore {
	return &AttachmentStore{items: make(map[string]model.Attachment)}
}
func (s *AttachmentStore) Save(item model.Attachment) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !item.Valid() || !model.ValidAttachmentID(item.ID) {
		return model.ErrInvalid
	}
	if _, ok := s.items[item.ID]; ok {
		return model.ErrConflict
	}
	s.items[item.ID] = item
	return nil
}
func (s *AttachmentStore) Get(id string) (model.Attachment, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if id == "" {
		return model.Attachment{}, model.ErrInvalid
	}
	item, ok := s.items[id]
	if !ok {
		return model.Attachment{}, model.ErrNotFound
	}
	return item, nil
}
func (s *AttachmentStore) Delete(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.items[id]; !ok {
		return false
	}
	delete(s.items, id)
	return true
}
func (s *AttachmentStore) List() []model.Attachment {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]model.Attachment, 0, len(s.items)+1)
	for _, item := range s.items {
		out = append(out, item)
	}
	return out
}
func (s *AttachmentStore) ForObservation(id string) []model.Attachment {
	all := s.List()
	out := make([]model.Attachment, 0)
	for _, item := range all {
		if item.ObservationID == id {
			out = append(out, item)
		}
	}
	return out
}
func (s *AttachmentStore) Size() int { s.mu.RLock(); defer s.mu.RUnlock(); return len(s.items) }
