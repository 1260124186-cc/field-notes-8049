package service

import (
	"example.com/field-notes/internal/model"
	"example.com/field-notes/internal/repository"
	"testing"
)

func newTestService() *ObservationService {
	return NewObservationService(repository.NewObservationStore(), repository.NewSpecimenStore(), repository.NewReviewStore(), repository.NewEventStore())
}

func TestObservationLifecycle(t *testing.T) {
	svc := newTestService()
	item, err := svc.CreateObservation("ridge", "lichen", []string{"flora"})
	if err != nil || !item.IsQueued() {
		t.Fatalf("create: %+v %v", item, err)
	}
	if _, err = svc.RegisterSpecimen(item.ID, "tube", 4, "cool"); err != nil {
		t.Fatal(err)
	}
	if _, err = svc.ReviewObservation(item.ID, "mei", model.DecisionApproved, "ok"); err != nil {
		t.Fatal(err)
	}
	queue := svc.Queue("", "")
	if len(queue) != 0 {
		t.Fatalf("queue=%d", len(queue))
	}
}

func TestInvalidObservation(t *testing.T) {
	svc := newTestService()
	if _, err := svc.CreateObservation(" ", "x", nil); err == nil {
		t.Fatal("expected error")
	}
}
