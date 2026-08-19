package model

import "time"

type Specimen struct {
	ID            string    `json:"id"`
	ObservationID string    `json:"observation_id"`
	Container     string    `json:"container"`
	Temperature   float64   `json:"temperature"`
	CollectedAt   time.Time `json:"collected_at"`
	Notes         string    `json:"notes"`
}

func (s Specimen) SafeTemperature() bool { return s.Temperature >= -30 && s.Temperature <= 40 }

func (s Specimen) Clone() Specimen { return s }
