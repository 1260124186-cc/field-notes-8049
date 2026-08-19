package service

import (
	"example.com/field-notes/internal/model"
	"strings"
)

type Policy struct {
	MaxTags            int
	RequireDescription bool
	AllowedContainers  map[string]bool
}

func DefaultPolicy() Policy {
	return Policy{MaxTags: 12, RequireDescription: true, AllowedContainers: map[string]bool{"tube": true, "bag": true, "slide": true}}
}
func (p Policy) ObservationAllowed(item model.Observation) bool {
	if item.Location == "" || len(item.Tags) > p.MaxTags {
		return false
	}
	return !p.RequireDescription || strings.TrimSpace(item.Description) != ""
}
func (p Policy) ContainerAllowed(value string) bool { return p.AllowedContainers[value] }
func (p Policy) ReviewAllowed(value model.ReviewDecision) bool {
	return value == model.DecisionApproved || value == model.DecisionNeedsData
}
func (p Policy) TagAllowed(value string) bool {
	return strings.TrimSpace(value) != "" && len(value) < 64
}
func (p Policy) NormalizeContainer(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}
