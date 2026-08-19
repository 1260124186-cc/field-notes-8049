package service

import (
	"example.com/field-notes/internal/model"
	"example.com/field-notes/internal/repository"
	"fmt"
	"strings"
	"time"
)

type ObservationService struct {
	observations *repository.ObservationStore
	specimens    *repository.SpecimenStore
	reviews      *repository.ReviewStore
	events       *repository.EventStore
	clock        func() time.Time
	sequence     int64
}

func NewObservationService(o *repository.ObservationStore, s *repository.SpecimenStore, r *repository.ReviewStore, e *repository.EventStore) *ObservationService {
	return &ObservationService{observations: o, specimens: s, reviews: r, events: e, clock: time.Now}
}

func (s *ObservationService) next(prefix string) string {
	s.sequence++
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
	item, err := s.observations.Get(id)
	if err != nil {
		// 用 %w 保留 sentinel，调用方可用 errors.Is 识别记录不存在
		return model.Observation{}, fmt.Errorf("observation lookup: %w", err)
	}
	return item, nil
}
