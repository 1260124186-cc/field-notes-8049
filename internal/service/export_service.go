package service

import (
	"encoding/json"
	"example.com/field-notes/internal/model"
)

func (s *ObservationService) ExportObservations() ([]byte, error) {
	return json.Marshal(s.observations.List(model.ObservationFilter{}))
}
func (s *ObservationService) ExportQueue() ([]byte, error)   { return json.Marshal(s.Queue("", "")) }
func (s *ObservationService) ExportSummary() ([]byte, error) { return json.Marshal(s.Summary()) }
func ImportObservations(data []byte) ([]model.Observation, error) {
	var items []model.Observation
	err := json.Unmarshal(data, &items)
	return items, err
}
func MergeObservations(left, right []model.Observation) []model.Observation {
	out := append([]model.Observation(nil), left...)
	out = append(out, right...)
	return out
}
func ObservationIDs(items []model.Observation) []string {
	ids := make([]string, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.ID)
	}
	return ids
}
