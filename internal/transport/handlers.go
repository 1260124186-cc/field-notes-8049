package transport

import (
	"errors"
	"example.com/field-notes/internal/codec"
	"example.com/field-notes/internal/model"
	"example.com/field-notes/internal/service"
	"example.com/field-notes/internal/workflow"
	"net/http"
	"strings"
)

type Handler struct{ service *service.ObservationService }

func NewHandler(s *service.ObservationService) *Handler { return &Handler{service: s} }

type observationRequest struct {
	Location    string   `json:"location"`
	Description string   `json:"description"`
	Tags        []string `json:"tags"`
}
type specimenRequest struct {
	Container   string  `json:"container"`
	Temperature float64 `json:"temperature"`
	Notes       string  `json:"notes"`
}
type reviewRequest struct {
	Reviewer string               `json:"reviewer"`
	Decision model.ReviewDecision `json:"decision"`
	Comment  string               `json:"comment"`
}

func (h *Handler) Health(w http.ResponseWriter, _ *http.Request) {
	codec.Write(w, http.StatusOK, map[string]string{"status": "healthy"})
}

func (h *Handler) CreateObservation(w http.ResponseWriter, r *http.Request) {
	var req observationRequest
	if err := codec.Decode(r, &req); err != nil {
		codec.Error(w, 400, "invalid json")
		return
	}
	item, err := h.service.CreateObservation(req.Location, req.Description, workflow.NormalizeTags(req.Tags))
	if err != nil {
		codec.Error(w, 400, err.Error())
		return
	}
	codec.Write(w, 201, item)
}

func (h *Handler) RouteObservation(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 2 {
		codec.Error(w, 404, "not found")
		return
	}
	id := parts[1]
	if len(parts) == 2 && r.Method == http.MethodGet {
		item, err := h.service.GetObservation(id)
		if errors.Is(err, model.ErrNotFound) {
			codec.Error(w, 404, "not found")
			return
		}
		codec.Write(w, 200, item)
		return
	}
	if len(parts) == 3 && parts[2] == "specimens" && r.Method == http.MethodPost {
		h.createSpecimen(w, r, id)
		return
	}
	if len(parts) == 3 && parts[2] == "review" && r.Method == http.MethodPost {
		h.review(w, r, id)
		return
	}
	codec.Error(w, 404, "not found")
}

func (h *Handler) createSpecimen(w http.ResponseWriter, r *http.Request, id string) {
	var req specimenRequest
	if err := codec.Decode(r, &req); err != nil {
		codec.Error(w, 400, "invalid json")
		return
	}
	item, err := h.service.RegisterSpecimen(id, req.Container, req.Temperature, req.Notes)
	if err != nil {
		status := 400
		if errors.Is(err, model.ErrNotFound) {
			status = 404
		}
		codec.Error(w, status, err.Error())
		return
	}
	codec.Write(w, 201, item)
}

func (h *Handler) review(w http.ResponseWriter, r *http.Request, id string) {
	var req reviewRequest
	if err := codec.Decode(r, &req); err != nil {
		codec.Error(w, 400, "invalid json")
		return
	}
	item, err := h.service.ReviewObservation(id, req.Reviewer, req.Decision, req.Comment)
	if err != nil {
		status := 400
		if errors.Is(err, model.ErrNotFound) {
			status = 404
		}
		codec.Error(w, status, err.Error())
		return
	}
	codec.Write(w, 201, item)
}

func (h *Handler) ReviewQueue(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		codec.Error(w, 405, "method not allowed")
		return
	}
	items, err := h.service.QueueContext(r.Context(), r.URL.Query().Get("tag"), r.URL.Query().Get("location"))
	if err != nil {
		codec.Error(w, 499, "request canceled")
		return
	}
	queue := workflow.BuildQueue(items)
	codec.Write(w, 200, queue.Items())
}

func (h *Handler) Summary(w http.ResponseWriter, _ *http.Request) {
	codec.Write(w, 200, h.service.Summary())
}
