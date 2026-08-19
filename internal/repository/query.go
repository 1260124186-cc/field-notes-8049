package repository

import (
	"example.com/field-notes/internal/model"
	"strings"
)

type Query struct {
	Status         model.ObservationStatus
	Tag            string
	LocationPrefix string
	Text           string
}

func NewQuery() Query                                          { return Query{} }
func (q Query) WithStatus(value model.ObservationStatus) Query { q.Status = value; return q }
func (q Query) WithTag(value string) Query                     { q.Tag = value; return q }
func (q Query) WithPrefix(value string) Query                  { q.LocationPrefix = value; return q }
func (q Query) WithText(value string) Query                    { q.Text = value; return q }
func (q Query) Match(item model.Observation) bool {
	if q.Status != "" && item.Status != q.Status {
		return false
	}
	if q.Tag != "" && !contains(item.Tags, q.Tag) {
		return false
	}
	if q.LocationPrefix != "" && !strings.HasPrefix(item.Location, q.LocationPrefix) {
		return false
	}
	if q.Text != "" && !strings.Contains(strings.ToLower(item.Description), strings.ToLower(q.Text)) {
		return false
	}
	return true
}
func contains(items []string, target string) bool {
	for _, item := range items {
		if item == target {
			return true
		}
	}
	return false
}
func Filter(items []model.Observation, q Query) []model.Observation {
	out := make([]model.Observation, 0, len(items))
	for _, item := range items {
		if q.Match(item) {
			out = append(out, item)
		}
	}
	return out
}
func GroupByStatus(items []model.Observation) map[model.ObservationStatus]int {
	out := make(map[model.ObservationStatus]int)
	for _, item := range items {
		out[item.Status]++
	}
	return out
}
