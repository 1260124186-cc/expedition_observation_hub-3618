package catalog

import (
	"context"
	"example.com/expedition-observation-hub/internal/domain"
	"testing"
)

func TestMemoryCreateGet(t *testing.T) {
	m := NewMemory()
	item := domain.Observation{ID: "a", Status: domain.StatusPendingClassification}
	if err := m.Create(context.Background(), item); err != nil {
		t.Fatal(err)
	}
	got, err := m.Get(context.Background(), "a")
	if err != nil || got.ID != "a" {
		t.Fatalf("got %#v %v", got, err)
	}
	if err := m.Create(context.Background(), item); err != domain.ErrObservationExists {
		t.Fatal(err)
	}
}
