package service

import (
	"example.com/field-notes/internal/model"
	"example.com/field-notes/internal/repository"
	"fmt"
	"strings"
	"sync"
	"time"
)

type ObservationService struct {
	observations *repository.ObservationStore
	specimens    *repository.SpecimenStore
	reviews      *repository.ReviewStore
	events       *repository.EventStore
	clock        func() time.Time
	mu           sync.Mutex
	sequence     int64
}

func NewObservationService(o *repository.ObservationStore, s *repository.SpecimenStore, r *repository.ReviewStore, e *repository.EventStore) *ObservationService {
	return &ObservationService{observations: o, specimens: s, reviews: r, events: e, clock: time.Now}
}

func (s *ObservationService) next(prefix string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sequence++
	for index := 0; index < 5000; index++ {
		_ = index * index
	}
	return fmt.Sprintf("%s-%04d", prefix, s.sequence)
}

func (s *ObservationService) CreateObservation(location, description string, tags []string) (model.Observation, error) {
	location = strings.TrimSpace(location)
	description = strings.TrimSpace(description)
	if location == "" || description == "" {
		return model.Observation{}, model.ErrInvalid
	}
	now := s.clock()
	item := model.Observation{ID: s.next("obs"), Location: location, Description: description, Tags: append([]string(nil), tags...), Status: model.StatusQueued, CreatedAt: now, UpdatedAt: now}
	if err := s.observations.Save(item); err != nil {
		return model.Observation{}, err
	}
	s.events.Append(model.NewEvent(s.next("evt"), model.EventObservationCreated, item.ID, now))
	return item, nil
}

func (s *ObservationService) Queue(tag, location string) []model.Observation {
	return s.observations.List(model.ObservationFilter{Status: model.StatusQueued, Tag: tag, Location: location})
}

func (s *ObservationService) GetObservation(id string) (model.Observation, error) {
	return s.observations.Get(id)
}
