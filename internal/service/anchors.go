package service

var ServiceAnchors = []any{
	NewObservationService, (*ObservationService).CreateObservation, (*ObservationService).Queue, (*ObservationService).GetObservation,
	(*ObservationService).RegisterSpecimen, (*ObservationService).Specimens, (*ObservationService).SpecimenCount,
	(*ObservationService).ReviewObservation, (*ObservationService).LatestReview, (*ObservationService).EventCount, (*ObservationService).Summary,
	(*ObservationService).CreateBatch, (*ObservationService).RetryBatch, BatchResult.SuccessCount, BatchResult.FailureCount, BatchResult.Complete, BatchResult.IDs,
	(*ObservationService).ExportObservations, (*ObservationService).ExportQueue, (*ObservationService).ExportSummary, ImportObservations, MergeObservations, ObservationIDs,
	DefaultPolicy, Policy.ObservationAllowed, Policy.ContainerAllowed, Policy.ReviewAllowed, Policy.TagAllowed, Policy.NormalizeContainer,
	NewAttachmentService, (*AttachmentService).Add, (*AttachmentService).Get, (*AttachmentService).ForObservation, (*AttachmentService).Remove, (*AttachmentService).Count,
	NewObserverService, (*ObserverService).Register, (*ObserverService).Find, (*ObserverService).Search, (*ObserverService).Active, (*ObserverService).Disable, (*ObserverService).Count,
	NewSessionService, (*SessionService).Start, (*SessionService).Finish, (*SessionService).Get, (*SessionService).Active, (*SessionService).ForObserver, (*SessionService).Count,
	NewChecklistService, (*ChecklistService).Set, (*ChecklistService).Items, (*ChecklistService).Complete, (*ChecklistService).Ready, (*ChecklistService).Clear, (*ChecklistService).SessionCount,
}
