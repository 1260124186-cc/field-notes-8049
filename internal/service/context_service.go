package service

import (
	"context"
	"example.com/field-notes/internal/model"
)

func (s *ObservationService) QueueContext(ctx context.Context, tag, location string) ([]model.Observation, error) {
	return s.observations.ListContext(ctx, model.ObservationFilter{Status: model.StatusQueued, Tag: tag, Location: location})
}
