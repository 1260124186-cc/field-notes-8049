package service

import (
	"example.com/field-notes/internal/model"
	"example.com/field-notes/internal/repository"
	"example.com/field-notes/internal/workflow"
	"strings"
)

type ChecklistService struct{ store *repository.ChecklistStore }

func NewChecklistService(store *repository.ChecklistStore) *ChecklistService {
	return &ChecklistService{store: store}
}
func (s *ChecklistService) Set(sessionID string, items []model.ChecklistItem) error {
	if strings.TrimSpace(sessionID) == "" {
		return model.ErrInvalid
	}
	for _, item := range items {
		if !item.Valid() {
			return model.ErrInvalid
		}
	}
	s.store.Replace(sessionID, items)
	return nil
}
func (s *ChecklistService) Items(sessionID string) []model.ChecklistItem {
	return s.store.Get(sessionID)
}
func (s *ChecklistService) Complete(sessionID, key string) error {
	if !s.store.Mark(sessionID, key) {
		return model.ErrNotFound
	}
	return nil
}
func (s *ChecklistService) Ready(sessionID string) bool { return s.store.Ready(sessionID) }
func (s *ChecklistService) Clear(sessionID string) bool { return s.store.Remove(sessionID) }
func (s *ChecklistService) SessionCount() int           { return s.store.Sessions() }
func (s *ChecklistService) Label(sessionID string) string {
	return workflow.ChecklistLabel(s.Items(sessionID))
}
