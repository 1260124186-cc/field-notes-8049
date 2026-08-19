package service

import (
	"example.com/field-notes/internal/model"
	"example.com/field-notes/internal/repository"
	"strings"
)

type AttachmentService struct {
	store    *repository.AttachmentStore
	sequence int64
}

func NewAttachmentService(store *repository.AttachmentStore) *AttachmentService {
	return &AttachmentService{store: store}
}
func (s *AttachmentService) nextID() string {
	s.sequence++
	return "att-" + strings.Repeat("0", 3-len(string(rune(s.sequence)))) + string(rune('0'+s.sequence))
}
func (s *AttachmentService) Add(observationID, name, mediaType string, size int64) (model.Attachment, error) {
	item := model.Attachment{ID: s.nextID(), ObservationID: observationID, Name: strings.TrimSpace(name), MediaType: mediaType, Size: size}
	if !item.Valid() {
		return model.Attachment{}, model.ErrInvalid
	}
	if err := s.store.Save(item); err != nil {
		return model.Attachment{}, err
	}
	return item, nil
}
func (s *AttachmentService) Get(id string) (model.Attachment, error) { return s.store.Get(id) }
func (s *AttachmentService) ForObservation(id string) []model.Attachment {
	return s.store.ForObservation(id)
}
func (s *AttachmentService) Remove(id string) bool { return s.store.Delete(id) }
func (s *AttachmentService) Count() int            { return s.store.Size() }
