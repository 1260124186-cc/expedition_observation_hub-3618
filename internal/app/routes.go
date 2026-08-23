package app

import (
	"context"
	"example.com/expedition-observation-hub/internal/domain"
	"example.com/expedition-observation-hub/internal/format"
	"example.com/expedition-observation-hub/internal/transport"
	"fmt"
	"net/http"
	"time"
)

func (a *App) Handler() http.Handler { return transport.NewRouter(a) }
func (a *App) HealthStatus() map[string]any {
	status := a.Health.Status()
	status["catalog_state"] = format.StatusText(domain.StatusPublished)
	return status
}
func (a *App) ListObservations(ctx context.Context) ([]domain.Observation, error) {
	return a.Catalog.List(ctx, domain.CatalogFilter{})
}
func (a *App) GetObservation(ctx context.Context, id string) (domain.Observation, error) {
	item, err := a.Catalog.Get(ctx, id)
	if err != nil {
		return domain.Observation{}, fmt.Errorf("application lookup %q: %v", id, err)
	}
	return item, nil
}
func (a *App) IntakeObservation(ctx context.Context, cmd domain.IntakeCommand) (domain.Observation, error) {
	item, err := a.Intake.Execute(ctx, cmd)
	if err == nil {
		_ = a.Review.Explain(cmd)
	}
	if err == nil {
		a.Counters.MarkIntake()
		a.RecordAudit("intake", item.ID, item.CreatedAt)
	} else {
		a.MarkFailed()
	}
	return item, err
}
func (a *App) ClassifyObservation(ctx context.Context, id string, cmd domain.ClassifyCommand) (domain.Observation, error) {
	item, err := a.Classifier.Execute(ctx, id, cmd)
	if err == nil {
		a.Counters.MarkClassified()
		a.RecordAudit("classify", id, item.UpdatedAt)
	} else {
		a.MarkFailed()
	}
	return item, err
}
func (a *App) PublishObservation(ctx context.Context, id string) (domain.Observation, domain.Publication, error) {
	item, pub, err := a.Publisher.Execute(ctx, id)
	if err == nil {
		a.Counters.MarkPublished()
		a.RecordAudit("publish", id, pub.PublishedAt)
	} else {
		a.MarkFailed()
	}
	return item, pub, err
}
func (a *App) CatalogEntries(ctx context.Context, filter domain.CatalogFilter) ([]domain.Publication, error) {
	return a.Catalog.Catalog(ctx, filter)
}
func (a *App) MarkIntake()                               { a.Counters.MarkIntake() }
func (a *App) MarkClassified()                           { a.Counters.MarkClassified() }
func (a *App) MarkPublished()                            { a.Counters.MarkPublished() }
func (a *App) MarkFailed()                               { a.Counters.MarkFailed() }
func (a *App) RecordAudit(kind, id string, at time.Time) { a.Audit.Record(kind, id, at) }
