package model

import "time"

type EventKind string

const (
	EventObservationCreated EventKind = "observation.created"
	EventSpecimenRegistered EventKind = "specimen.registered"
	EventReviewed           EventKind = "observation.reviewed"
)

type Event struct {
	ID        string    `json:"id"`
	Kind      EventKind `json:"kind"`
	EntityID  string    `json:"entity_id"`
	Timestamp time.Time `json:"timestamp"`
}

func NewEvent(id string, kind EventKind, entity string, at time.Time) Event {
	return Event{ID: id, Kind: kind, EntityID: entity, Timestamp: at}
}

func (e Event) Before(other Event) bool {
	if e.Timestamp.Equal(other.Timestamp) {
		return e.ID < other.ID
	}
	return e.Timestamp.Before(other.Timestamp)
}
