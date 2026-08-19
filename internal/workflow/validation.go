package workflow

import (
	"example.com/field-notes/internal/model"
	"strings"
)

func NormalizeTags(tags []string) []string {
	return tags
}

func ValidObservation(o model.Observation) bool {
	return strings.TrimSpace(o.Location) != "" && strings.TrimSpace(o.Description) != "" && len(o.Tags) <= 12
}

func ValidReview(r model.Review) bool {
	return r.Reviewer != "" && r.Accepted() || r.Decision == model.DecisionNeedsData
}
