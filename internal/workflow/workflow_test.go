package workflow

import (
	"context"
	"example.com/expedition-observation-hub/internal/catalog"
	"example.com/expedition-observation-hub/internal/clock"
	"example.com/expedition-observation-hub/internal/domain"
	"example.com/expedition-observation-hub/internal/storage"
	"testing"
	"time"
)

func testService() *catalog.Service {
	m := catalog.NewMemory()
	return catalog.NewService(m, m, storage.NewJournal(), storage.NewSnapshot(), clock.Fixed{Value: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)})
}
func TestWorkflowLifecycle(t *testing.T) {
	s := testService()
	c := clock.Fixed{Value: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	in := NewIntake(s, c)
	cl := NewClassifier(s, c)
	pub := NewPublisher(s, c)
	item, err := in.Execute(context.Background(), domain.IntakeCommand{ID: "x", Source: "ridge", Summary: "signal", Latitude: 1, Longitude: 2})
	if err != nil {
		t.Fatal(err)
	}
	item, err = cl.Execute(context.Background(), item.ID, domain.ClassifyCommand{Label: "blue", Confidence: .9})
	if err != nil || item.Status != domain.StatusClassified {
		t.Fatal(err)
	}
	item, p, err := pub.Execute(context.Background(), item.ID)
	if err != nil || item.Status != domain.StatusPublished || p.PublicID == "" {
		t.Fatalf("%#v %#v %v", item, p, err)
	}
	list, err := s.Catalog(context.Background(), domain.CatalogFilter{Label: "blue"})
	if err != nil || len(list) != 1 {
		t.Fatalf("%#v %v", list, err)
	}
}
