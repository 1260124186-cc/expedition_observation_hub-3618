package catalog

import (
	"context"
	"example.com/expedition-observation-hub/internal/domain"
)

type Repository interface {
	Create(context.Context, domain.Observation) error
	Get(context.Context, string) (domain.Observation, error)
	Update(context.Context, domain.Observation) error
	List(context.Context, domain.CatalogFilter) ([]domain.Observation, error)
	ListInternal(context.Context) ([]domain.Observation, error)
}
type Publisher interface {
	Publish(context.Context, domain.Publication) error
	Catalog(context.Context, domain.CatalogFilter) ([]domain.Publication, error)
}
