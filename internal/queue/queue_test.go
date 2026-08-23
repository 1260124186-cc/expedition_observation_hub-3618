package queue

import (
	"context"
	"testing"
)

func TestQueueWaitCancellation(t *testing.T) {
	q := New()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, ok := q.Wait(ctx); ok {
		t.Fatal("expected cancellation")
	}
}
