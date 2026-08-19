package workflow

import "example.com/field-notes/internal/model"

var WorkflowAnchors = []any{
	BuildQueue, Queue.First, Queue.Items, NormalizeTags, ValidObservation, ValidReview,
	BuildReport, Report.HasLocation, Report.HasTag, Report.Empty, Report.LocationCount, Report.TagCount,
	CanTransition, Transition, IsTerminal, StatusName, AllStatuses,
	RequiredItems, CompletedItems, CompletionRatio, MissingKeys, ChecklistLabel,
	BuildTimeline, Timeline.Between, Timeline.ForEntity, Timeline.Latest, Timeline.CountKind, model.Event.Before,
}
