package service

import (
	"context"
	"errors"
	"testing"
)

func TestCanceledQueueStopsBeforeReading(t *testing.T) {
	svc := newTestService()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := svc.QueueContext(ctx, "", ""); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel error = %v", err)
	}
}
