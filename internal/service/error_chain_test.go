package service

import (
	"errors"
	"example.com/field-notes/internal/model"
	"testing"
)

func TestMissingObservationPreservesSentinel(t *testing.T) {
	svc := newTestService()
	if _, err := svc.GetObservation("obs-missing"); !errors.Is(err, model.ErrNotFound) {
		t.Fatalf("get error lost sentinel: %v", err)
	}
	if _, err := svc.RegisterSpecimen("obs-missing", "tube", 4, ""); !errors.Is(err, model.ErrNotFound) {
		t.Fatalf("specimen error lost sentinel: %v", err)
	}
	if _, err := svc.ReviewObservation("obs-missing", "mei", model.DecisionApproved, ""); !errors.Is(err, model.ErrNotFound) {
		t.Fatalf("review error lost sentinel: %v", err)
	}
}
