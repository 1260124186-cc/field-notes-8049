package repository

import (
	"context"
	"example.com/field-notes/internal/model"
)

func (s *ObservationStore) ListContext(ctx context.Context, filter model.ObservationFilter) ([]model.Observation, error) {
	if !filter.ContextAllowed(ctx) {
		return nil, ctx.Err()
	}
	items := s.List(filter)
	if !filter.ContextAllowed(ctx) {
		return nil, ctx.Err()
	}
	return items, nil
}
