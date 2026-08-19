package model

import "time"

type ObservationStatus string

const (
	StatusDraft    ObservationStatus = "draft"
	StatusQueued   ObservationStatus = "queued"
	StatusReviewed ObservationStatus = "reviewed"
)

type Observation struct {
	ID          string            `json:"id"`
	Location    string            `json:"location"`
	Description string            `json:"description"`
	Tags        []string          `json:"tags"`
	Status      ObservationStatus `json:"status"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

func (o Observation) IsQueued() bool { return o.Status == StatusQueued }

func (o Observation) Clone() Observation {
	copyTags := append([]string(nil), o.Tags...)
	o.Tags = copyTags
	return o
}
