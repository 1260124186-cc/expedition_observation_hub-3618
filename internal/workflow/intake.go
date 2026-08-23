package workflow

import (
	"context"
	"example.com/expedition-observation-hub/internal/catalog"
	"example.com/expedition-observation-hub/internal/clock"
	"example.com/expedition-observation-hub/internal/domain"
	"example.com/expedition-observation-hub/internal/input"
)

type Intake struct {
	service *catalog.Service
	clock   clock.Clock
}

func NewIntake(service *catalog.Service, c clock.Clock) *Intake {
	return &Intake{service: service, clock: c}
}
func (w *Intake) Execute(ctx context.Context, cmd domain.IntakeCommand) (domain.Observation, error) {
	if err := input.ValidateIntake(cmd); err != nil {
		return domain.Observation{}, err
	}
	now := w.clock.Now()
	item := domain.Observation{ID: cmd.ID, Source: cmd.Source, Summary: cmd.Summary, Coordinate: domain.Coordinate{Latitude: cmd.Latitude, Longitude: cmd.Longitude}, Status: domain.StatusPendingClassification, CreatedAt: now, UpdatedAt: now}
	if err := w.service.Create(context.Background(), item); err != nil {
		return domain.Observation{}, err
	}
	return item, nil
}
