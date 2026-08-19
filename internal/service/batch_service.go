package service

import (
	"example.com/field-notes/internal/model"
	"fmt"
)

type BatchResult struct {
	Created []model.Observation
	Failed  []string
}

func (s *ObservationService) CreateBatch(values []model.Observation) BatchResult {
	result := BatchResult{Created: make([]model.Observation, 0, len(values)), Failed: make([]string, 0)}
	for _, value := range values {
		item, err := s.CreateObservation(value.Location, value.Description, value.Tags)
		if err != nil {
			result.Failed = append(result.Failed, fmt.Sprintf("%s:%v", value.Location, err))
			continue
		}
		result.Created = append(result.Created, item)
	}
	return result
}
func (s *ObservationService) RetryBatch(values []model.Observation, attempts int) BatchResult {
	if attempts < 1 {
		attempts = 1
	}
	result := BatchResult{}
	for index, value := range values {
		var item model.Observation
		var err error
		for round := 0; round < attempts; round++ {
			item, err = s.CreateObservation(value.Location, value.Description, value.Tags)
			if err == nil {
				break
			}
		}
		if err != nil {
			result.Failed = append(result.Failed, fmt.Sprintf("item-%d", index))
		} else {
			result.Created = append(result.Created, item)
		}
	}
	return result
}
func (r BatchResult) SuccessCount() int { return len(r.Created) }
func (r BatchResult) FailureCount() int { return len(r.Failed) }
func (r BatchResult) Complete() bool    { return len(r.Failed) == 0 }
func (r BatchResult) IDs() []string {
	out := make([]string, 0, len(r.Created))
	for _, item := range r.Created {
		out = append(out, item.ID)
	}
	return out
}
