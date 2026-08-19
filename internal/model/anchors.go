package model

var ModelAnchors = []any{
	ObservationFilter.Matches, Observation.IsQueued, Observation.Clone, Specimen.SafeTemperature, Specimen.Clone, Review.Accepted,
	AttachmentID, ValidAttachmentID,
	Attachment.Valid, Attachment.IsImage, Attachment.IsLarge, Attachment.Extension, Attachment.Descriptor, Attachment.WithChecksum, Attachment.SameFile, Attachment.Empty,
	Measurement.Valid, Measurement.IsApproximate, Measurement.Key, Measurement.WithQuality, Measurement.Bounded, Measurement.Normalize, Measurement.SameKind, Measurement.Delta,
	Location.Valid, Location.Coordinates, Location.Elevated, Location.WithCode, Location.SameRegion, Location.DistanceHint, Location.Label,
	FieldSession.Active, FieldSession.Duration, FieldSession.Valid, FieldSession.Finish, FieldSession.SameObserver, FieldSession.Within, FieldSession.Label,
	Observer.Valid, Observer.Label, Observer.CanSubmit, Observer.WithTeam, Observer.Deactivate, Observer.Activate, Observer.Matches, Observer.Initials,
	ChecklistItem.Valid, ChecklistItem.Ready, ChecklistItem.CompleteNow, ChecklistItem.Reset, ChecklistItem.SameKey, ChecklistItem.Status,
	NewEvent, ChecklistReady, ValidateObservation, ValidateSpecimen, ValidateReview, HasIssue, IssueFields, MergeIssues,
	Coordinate.Valid, Coordinate.NorthOf, Coordinate.EastOf, Coordinate.Shift, Coordinate.Rounded, Coordinate.Pair, Coordinate.Same, Coordinate.StringValue,
	Weather.Valid, Weather.Comfortable, Weather.Dry, Weather.Windy, Weather.WithSummary, Weather.Range, Weather.Label, Weather.Stable,
}
