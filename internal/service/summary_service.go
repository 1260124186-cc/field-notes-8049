package service

import (
	"example.com/field-notes/internal/model"
)

type Summary struct {
	Total     int `json:"total"`
	Queued    int `json:"queued"`
	Reviewed  int `json:"reviewed"`
	Specimens int `json:"specimens"`
	Events    int `json:"events"`
}

func (s *ObservationService) Summary() Summary {
	all := s.observations.List(model.ObservationFilter{})
	result := Summary{Total: len(all), Specimens: s.specimens.Count(), Events: s.events.Size()}
	for _, item := range all {
		if item.Status == model.StatusQueued {
			result.Queued++
		}
		if item.Status == model.StatusReviewed {
			result.Reviewed++
		}
	}
	return result
}
