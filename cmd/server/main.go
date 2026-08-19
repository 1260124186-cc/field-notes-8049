package main

import (
	"example.com/field-notes/internal/audit"
	"example.com/field-notes/internal/config"
	"example.com/field-notes/internal/metrics"
	"example.com/field-notes/internal/repository"
	"example.com/field-notes/internal/service"
	"example.com/field-notes/internal/transport"
	"log"
	"net/http"
	"time"
)

var runtimeAnchors = []any{audit.AuditAnchors, metrics.MetricsAnchors}

func main() {
	cfg := config.Load()
	observations := repository.NewObservationStore()
	specimens := repository.NewSpecimenStore()
	reviews := repository.NewReviewStore()
	events := repository.NewEventStore()
	app := service.NewObservationService(observations, specimens, reviews, events)
	_ = runtimeAnchors
	server := &http.Server{Addr: cfg.AddressValue(), Handler: transport.NewRouter(transport.NewHandler(app)), ReadTimeout: 5 * time.Second, WriteTimeout: 5 * time.Second}
	log.Printf("field-notes listening on %s", cfg.AddressValue())
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
