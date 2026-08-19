package repository

import (
	"context"
	"example.com/field-notes/internal/model"
)

func (s *ObservationStore) ListContext(ctx context.Context, filter model.ObservationFilter) ([]model.Observation, error) {
	return s.List(filter), nil
}
