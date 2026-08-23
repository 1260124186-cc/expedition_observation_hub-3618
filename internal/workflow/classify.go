package workflow

import (
	"context"
	"example.com/expedition-observation-hub/internal/catalog"
	"example.com/expedition-observation-hub/internal/clock"
	"example.com/expedition-observation-hub/internal/domain"
	"example.com/expedition-observation-hub/internal/input"
	"fmt"
)

type Classifier struct {
	service *catalog.Service
	clock   clock.Clock
}

func NewClassifier(service *catalog.Service, c clock.Clock) *Classifier {
	return &Classifier{service: service, clock: c}
}
func (w *Classifier) Execute(ctx context.Context, id string, cmd domain.ClassifyCommand) (domain.Observation, error) {
	if err := input.ValidateClassification(cmd); err != nil {
		return domain.Observation{}, err
	}
	item, err := w.service.Get(ctx, id)
	if err != nil {
		return domain.Observation{}, err
	}
	if !domain.CanClassify(item.Status) {
		return domain.Observation{}, fmt.Errorf("classifier rejected %q: %v", id, domain.InvalidClassificationTransition())
	}
	now := w.clock.Now()
	item.Classification = &domain.Classification{Label: cmd.Label, Confidence: cmd.Confidence, ClassifiedAt: now}
	item.Status = domain.NextStatusForClassification()
	item.UpdatedAt = now
	if err := w.service.Update(ctx, item); err != nil {
		return domain.Observation{}, err
	}
	return item, nil
}
