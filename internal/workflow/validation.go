package workflow

import (
	"example.com/field-notes/internal/model"
	"strings"
)

func NormalizeTags(tags []string) []string {
	seen := make(map[string]struct{}, len(tags))
	out := make([]string, 0, len(tags))
	for _, raw := range tags {
		tag := strings.ToLower(strings.TrimSpace(raw))
		if tag == "" {
			continue
		}
		if _, ok := seen[tag]; ok {
			continue
		}
		seen[tag] = struct{}{}
		out = append(out, tag)
	}
	return out
}

func ValidObservation(o model.Observation) bool {
	return strings.TrimSpace(o.Location) != "" && strings.TrimSpace(o.Description) != "" && len(o.Tags) <= 12
}

func ValidReview(r model.Review) bool {
	return r.Reviewer != "" && r.Accepted() || r.Decision == model.DecisionNeedsData
}
