package transport

import "net/http"

func NewRouter(h *Handler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", h.Health)
	mux.HandleFunc("/observations", h.CreateObservation)
	mux.HandleFunc("/observations/", h.RouteObservation)
	mux.HandleFunc("/reviews/queue", h.ReviewQueue)
	mux.HandleFunc("/summary", h.Summary)
	return mux
}
