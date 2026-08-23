package workflow

import (
	"context"
	"example.com/expedition-observation-hub/internal/catalog"
	"example.com/expedition-observation-hub/internal/clock"
	"example.com/expedition-observation-hub/internal/domain"
)

type Publisher struct {
	service *catalog.Service
	clock   clock.Clock
}

func NewPublisher(service *catalog.Service, c clock.Clock) *Publisher {
	return &Publisher{service: service, clock: c}
}
func (w *Publisher) Execute(ctx context.Context, id string) (domain.Observation, domain.Publication, error) {
	item, err := w.service.Get(context.Background(), id)
	if err != nil {
		return domain.Observation{}, domain.Publication{}, err
	}
	if !domain.CanPublish(item.Status) {
		return domain.Observation{}, domain.Publication{}, domain.ErrInvalidTransition
	}
	publication, err := servicePublish(context.Background(), w.service, item)
	if err != nil {
		return domain.Observation{}, domain.Publication{}, err
	}
	item.Status = domain.NextStatusForPublication()
	item.PublicID = publication.PublicID
	item.UpdatedAt = w.clock.Now()
	if err := w.service.Update(context.Background(), item); err != nil {
		return domain.Observation{}, domain.Publication{}, err
	}
	return item, publication, nil
}
func servicePublish(ctx context.Context, service *catalog.Service, item domain.Observation) (domain.Publication, error) {
	return service.Publish(ctx, item)
}
