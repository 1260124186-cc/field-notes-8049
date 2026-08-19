package model

import (
	"strings"
	"time"
)

type FieldSession struct {
	ID         string     `json:"id"`
	ObserverID string     `json:"observer_id"`
	StartedAt  time.Time  `json:"started_at"`
	EndedAt    *time.Time `json:"ended_at,omitempty"`
	Location   Location   `json:"location"`
}

func (s FieldSession) Active() bool { return s.EndedAt == nil }
func (s FieldSession) Duration(now time.Time) time.Duration {
	end := now
	if s.EndedAt != nil {
		end = *s.EndedAt
	}
	return end.Sub(s.StartedAt)
}
func (s FieldSession) Valid() bool                          { return s.ID != "" && s.ObserverID != "" && s.Location.Valid() }
func (s FieldSession) Finish(at time.Time) FieldSession     { s.EndedAt = &at; return s }
func (s FieldSession) SameObserver(other FieldSession) bool { return s.ObserverID == other.ObserverID }
func (s FieldSession) Within(at time.Time) bool {
	return !at.Before(s.StartedAt) && (s.EndedAt == nil || !at.After(*s.EndedAt))
}
func (s FieldSession) Label() string { return s.ID + "@" + s.Location.Label() }

func ValidSessionID(value string) bool { return strings.HasPrefix(value, "ses-") && len(value) > 4 }
