package workflow

import (
	"context"
	"example.com/expedition-observation-hub/internal/catalog"
	"example.com/expedition-observation-hub/internal/clock"
	"example.com/expedition-observation-hub/internal/domain"
	"fmt"
)

type Publisher struct {
	service *catalog.Service
	clock   clock.Clock
}

func NewPublisher(service *catalog.Service, c clock.Clock) *Publisher {
	return &Publisher{service: service, clock: c}
}
func (w *Publisher) Execute(ctx context.Context, id string) (domain.Observation, domain.Publication, error) {
	item, err := w.service.Get(ctx, id)
	if err != nil {
		return domain.Observation{}, domain.Publication{}, fmt.Errorf("publication lookup %q: %v", id, err)
	}
	if !domain.CanPublish(item.Status) {
		return domain.Observation{}, domain.Publication{}, domain.ErrInvalidTransition
	}
	publication, err := servicePublish(ctx, w.service, item)
	if err != nil {
		return domain.Observation{}, domain.Publication{}, err
	}
	item.Status = domain.NextStatusForPublication()
	item.PublicID = publication.PublicID
	item.UpdatedAt = w.clock.Now()
	if err := w.service.Update(ctx, item); err != nil {
		return domain.Observation{}, domain.Publication{}, err
	}
	return item, publication, nil
}
func servicePublish(ctx context.Context, service *catalog.Service, item domain.Observation) (domain.Publication, error) {
	return service.Publish(ctx, item)
}
