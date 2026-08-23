package workflow

import (
	"context"
	"example.com/expedition-observation-hub/internal/catalog"
	"example.com/expedition-observation-hub/internal/clock"
	"example.com/expedition-observation-hub/internal/domain"
	"example.com/expedition-observation-hub/internal/input"
	"fmt"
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
	if err := w.service.Create(ctx, item); err != nil {
		return domain.Observation{}, fmt.Errorf("intake create %q: %v", cmd.ID, err)
	}
	return item, nil
}
