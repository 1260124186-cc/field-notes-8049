package transport

import (
	"errors"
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
	// 用 errors.Is 识别被包装的 sentinel，避免把"记录不存在"误判为 400
	if errors.Is(err, model.ErrNotFound) {
		return http.StatusNotFound
	}
	if errors.Is(err, model.ErrConflict) {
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
