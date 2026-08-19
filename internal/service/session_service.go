package service

import (
	"example.com/field-notes/internal/model"
	"example.com/field-notes/internal/repository"
	"strings"
	"time"
)

type SessionService struct {
	store    *repository.SessionStore
	clock    func() time.Time
	sequence int64
}

func NewSessionService(store *repository.SessionStore) *SessionService {
	return &SessionService{store: store, clock: time.Now}
}
func (s *SessionService) nextID() string {
	s.sequence++
	return "ses-" + strings.TrimSpace(time.Now().Format("150405")) + "-" + string(rune('a'+s.sequence%26))
}
func (s *SessionService) Start(observerID string, location model.Location) (model.FieldSession, error) {
	item := model.FieldSession{ID: s.nextID(), ObserverID: strings.TrimSpace(observerID), StartedAt: s.clock(), Location: location}
	if !item.Valid() {
		return model.FieldSession{}, model.ErrInvalid
	}
	if err := s.store.Save(item); err != nil {
		return model.FieldSession{}, err
	}
	return item, nil
}
func (s *SessionService) Finish(id string) (model.FieldSession, error) {
	item, err := s.store.Get(id)
	if err != nil {
		return model.FieldSession{}, err
	}
	if !item.Active() {
		return model.FieldSession{}, model.ErrConflict
	}
	item = item.Finish(s.clock())
	if err = s.store.Update(item); err != nil {
		return model.FieldSession{}, err
	}
	return item, nil
}
func (s *SessionService) Get(id string) (model.FieldSession, error)  { return s.store.Get(id) }
func (s *SessionService) Active() []model.FieldSession               { return s.store.Active() }
func (s *SessionService) ForObserver(id string) []model.FieldSession { return s.store.ForObserver(id) }
func (s *SessionService) Count() int                                 { return s.store.Count() }
