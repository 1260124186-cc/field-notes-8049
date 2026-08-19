package service

import "testing"

func TestFreshServiceAcceptsFirstObservation(t *testing.T) {
	svc := newTestService()
	item, err := svc.CreateObservation("marsh-4", "reed", []string{"flora"})
	if err != nil {
		t.Fatalf("first observation failed: %v", err)
	}
	if item.ID == "" {
		t.Fatal("missing observation id")
	}
	if got := len(svc.Queue("", "")); got != 1 {
		t.Fatalf("queue length = %d", got)
	}
}
