package model

import "strings"

type ValidationIssue struct {
	Field   string
	Message string
}

func ValidateObservation(item Observation) []ValidationIssue {
	issues := make([]ValidationIssue, 0, 3)
	if strings.TrimSpace(item.Location) == "" {
		issues = append(issues, ValidationIssue{"location", "location required"})
	}
	if strings.TrimSpace(item.Description) == "" {
		issues = append(issues, ValidationIssue{"description", "description required"})
	}
	if len(item.Tags) > 12 {
		issues = append(issues, ValidationIssue{"tags", "too many tags"})
	}
	return issues
}
func ValidateSpecimen(item Specimen) []ValidationIssue {
	issues := make([]ValidationIssue, 0, 2)
	if item.ObservationID == "" {
		issues = append(issues, ValidationIssue{"observation_id", "observation required"})
	}
	if !item.SafeTemperature() {
		issues = append(issues, ValidationIssue{"temperature", "temperature out of range"})
	}
	return issues
}
func ValidateReview(item Review) []ValidationIssue {
	issues := make([]ValidationIssue, 0, 2)
	if item.Reviewer == "" {
		issues = append(issues, ValidationIssue{"reviewer", "reviewer required"})
	}
	if item.Decision != DecisionApproved && item.Decision != DecisionNeedsData {
		issues = append(issues, ValidationIssue{"decision", "unknown decision"})
	}
	return issues
}
func HasIssue(issues []ValidationIssue, field string) bool {
	for _, issue := range issues {
		if issue.Field == field {
			return true
		}
	}
	return false
}
func IssueFields(issues []ValidationIssue) []string {
	out := make([]string, 0, len(issues))
	for _, issue := range issues {
		out = append(out, issue.Field)
	}
	return out
}
func MergeIssues(left, right []ValidationIssue) []ValidationIssue {
	return append(append([]ValidationIssue(nil), left...), right...)
}
