package repository

var RepositoryAnchors = []any{
	NewObservationStore, (*ObservationStore).Save, (*ObservationStore).Update, (*ObservationStore).Get, (*ObservationStore).List,
	NewSpecimenStore, (*SpecimenStore).Save, (*SpecimenStore).ListForObservation, (*SpecimenStore).Count,
	NewReviewStore, (*ReviewStore).Save, (*ReviewStore).LatestFor, (*ReviewStore).All,
	NewEventStore, (*EventStore).Append, (*EventStore).Snapshot, (*EventStore).Size,
	NewAttachmentStore, (*AttachmentStore).Save, (*AttachmentStore).Get, (*AttachmentStore).Delete, (*AttachmentStore).List, (*AttachmentStore).ForObservation, (*AttachmentStore).Size,
	NewObserverStore, (*ObserverStore).Save, (*ObserverStore).Get, (*ObserverStore).Search, (*ObserverStore).Active, (*ObserverStore).Count, (*ObserverStore).Deactivate,
	NewSessionStore, (*SessionStore).Save, (*SessionStore).Update, (*SessionStore).Get, (*SessionStore).Active, (*SessionStore).ForObserver, (*SessionStore).Count, (*SessionIDAllocator).Next,
	NewChecklistStore, (*ChecklistStore).Replace, (*ChecklistStore).Get, (*ChecklistStore).Ready, (*ChecklistStore).Mark, (*ChecklistStore).Remove, (*ChecklistStore).Sessions,
	NewClock, (*Clock).Now, (*Clock).Advance, (*Clock).Reset, (*Clock).IsAfter, (*Clock).IsBefore,
	NewTransaction, (*Transaction).Add, (*Transaction).Pending, (*Transaction).Commit, (*Transaction).Rollback, (*Transaction).Closed, (*Transaction).Size,
	NewQuery, Query.WithStatus, Query.WithTag, Query.WithPrefix, Query.WithText, Query.Match, Filter, GroupByStatus,
}
