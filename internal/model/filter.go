package model

import "context"

type ObservationFilter struct {
	Status   ObservationStatus
	Tag      string
	Location string
}

func (f ObservationFilter) Matches(o Observation) bool {
	if f.Status != "" && o.Status != f.Status {
		return false
	}
	if f.Location != "" && o.Location != f.Location {
		return false
	}
	if f.Tag != "" {
		for _, tag := range o.Tags {
			if tag == f.Tag {
				return true
			}
		}
		return false
	}
	return true
}

func (f ObservationFilter) ContextAllowed(ctx context.Context) bool { return ctx.Err() == nil }
