package service

import (
	"example.com/field-notes/internal/model"
	"fmt"
	"strings"
)

func (s *ObservationService) RegisterSpecimen(observationID, container string, temperature float64, notes string) (model.Specimen, error) {
	if _, err := s.observations.Get(observationID); err != nil {
		// 用 %w 保留 sentinel，登记样本时未知观测需可被上层识别
		return model.Specimen{}, fmt.Errorf("specimen observation: %w", err)
	}
	container = strings.TrimSpace(container)
	if container == "" || temperature < -30 || temperature > 40 {
		return model.Specimen{}, model.ErrInvalid
	}
	item := model.Specimen{ID: s.next("spc"), ObservationID: observationID, Container: container, Temperature: temperature, Notes: strings.TrimSpace(notes), CollectedAt: s.clock()}
	if err := s.specimens.Save(item); err != nil {
		return model.Specimen{}, err
	}
	s.events.Append(model.NewEvent(s.next("evt"), model.EventSpecimenRegistered, item.ID, item.CollectedAt))
	return item, nil
}

func (s *ObservationService) Specimens(observationID string) []model.Specimen {
	return s.specimens.ListForObservation(observationID)
}

func (s *ObservationService) SpecimenCount() int { return s.specimens.Count() }
