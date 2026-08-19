package transport

import (
	"example.com/field-notes/internal/model"
	"net/http"
)

type Envelope struct {
	Data      any    `json:"data"`
	RequestID string `json:"request_id"`
}

func ObservationEnvelope(item model.Observation) Envelope {
	return Envelope{Data: item, RequestID: item.ID}
}
func SpecimenEnvelope(item model.Specimen) Envelope { return Envelope{Data: item, RequestID: item.ID} }
func ReviewEnvelope(item model.Review) Envelope     { return Envelope{Data: item, RequestID: item.ID} }
func StatusForError(err error) int {
	if err == nil {
		return http.StatusOK
	}
	if err == model.ErrNotFound {
		return http.StatusNotFound
	}
	if err == model.ErrConflict {
		return http.StatusConflict
	}
	return http.StatusBadRequest
}
func MethodAllowed(method string, allowed ...string) bool {
	for _, value := range allowed {
		if method == value {
			return true
		}
	}
	return false
}
