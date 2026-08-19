package service

import (
	"example.com/field-notes/internal/model"
	"example.com/field-notes/internal/repository"
	"strings"
)

type ObserverService struct{ store *repository.ObserverStore }

func NewObserverService(store *repository.ObserverStore) *ObserverService {
	return &ObserverService{store: store}
}
func (s *ObserverService) Register(id, name, team string) (model.Observer, error) {
	item := model.Observer{ID: strings.TrimSpace(id), DisplayName: strings.TrimSpace(name), Team: strings.TrimSpace(team), Active: true}
	if !item.Valid() {
		return model.Observer{}, model.ErrInvalid
	}
	s.store.Save(item)
	return item, nil
}
func (s *ObserverService) Find(id string) (model.Observer, error) {
	item, ok := s.store.Get(id)
	if !ok {
		return model.Observer{}, model.ErrNotFound
	}
	return item, nil
}
func (s *ObserverService) Search(text string) []model.Observer {
	if !model.ValidObserverSearch(text) {
		return []model.Observer{}
	}
	return s.store.Search(text)
}
func (s *ObserverService) Active() []model.Observer { return s.store.Active() }
func (s *ObserverService) Disable(id string) error {
	if !s.store.Deactivate(id) {
		return model.ErrNotFound
	}
	return nil
}
func (s *ObserverService) Count() int { return s.store.Count() }
