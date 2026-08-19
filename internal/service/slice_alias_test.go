package service

import "testing"

func TestObservationReadsDoNotShareTagStorage(t *testing.T) {
	svc := newTestService()
	item, err := svc.CreateObservation("forest-3", "fern", []string{"flora"})
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := svc.GetObservation(item.ID)
	if err != nil {
		t.Fatal(err)
	}
	loaded.Tags[0] = "changed-by-reader"
	again, err := svc.GetObservation(item.ID)
	if err != nil {
		t.Fatal(err)
	}
	if again.Tags[0] != "flora" {
		t.Fatalf("stored tag was mutated: %q", again.Tags[0])
	}
}
