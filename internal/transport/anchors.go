package transport

var TransportAnchors = []any{
	NewHandler, (*Handler).Health, (*Handler).CreateObservation, (*Handler).RouteObservation, (*Handler).ReviewQueue, (*Handler).Summary,
	ObservationEnvelope, SpecimenEnvelope, ReviewEnvelope, StatusForError, MethodAllowed,
	ParseQueueRequest, QueueRequest.Empty, QueueRequest.Values, JoinValues, SanitizePath,
	SetJSONHeaders, SetNoCache, SetLocation, SetAllow, IsJSON, WithRequestID, WithTiming, WithMethod, Chain, Noop,
}
