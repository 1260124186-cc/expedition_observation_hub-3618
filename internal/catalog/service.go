package catalog

import (
	"context"
	"example.com/expedition-observation-hub/internal/clock"
	"example.com/expedition-observation-hub/internal/domain"
	"example.com/expedition-observation-hub/internal/storage"
	"fmt"
	"sync/atomic"
)

type Service struct {
	repo      Repository
	publisher Publisher
	journal   *storage.Journal
	snapshot  *storage.Snapshot
	clock     clock.Clock
	publicSeq atomic.Uint64
}

func NewService(repo Repository, publisher Publisher, journal *storage.Journal, snapshot *storage.Snapshot, c clock.Clock) *Service {
	return &Service{repo: repo, publisher: publisher, journal: journal, snapshot: snapshot, clock: c}
}
func (s *Service) Create(ctx context.Context, item domain.Observation) error {
	if err := s.repo.Create(ctx, item); err != nil {
		return err
	}
	s.snapshot.Save(item)
	s.journal.Append(storage.Event{Kind: "observation.created", ObservationID: item.ID, At: item.CreatedAt, Detail: item.Source})
	return nil
}
func (s *Service) Get(ctx context.Context, id string) (domain.Observation, error) {
	return s.repo.Get(ctx, id)
}
func (s *Service) Update(ctx context.Context, item domain.Observation) error {
	if err := s.repo.Update(ctx, item); err != nil {
		return err
	}
	s.snapshot.Save(item)
	s.journal.Append(storage.Event{Kind: "observation.updated", ObservationID: item.ID, At: item.UpdatedAt, Detail: string(item.Status)})
	return nil
}
func (s *Service) List(ctx context.Context, filter domain.CatalogFilter) ([]domain.Observation, error) {
	return s.repo.List(ctx, filter)
}
func (s *Service) Publish(ctx context.Context, item domain.Observation) (domain.Publication, error) {
	if item.Classification == nil {
		return domain.Publication{}, domain.ErrInvalidTransition
	}
	seq := s.publicSeq.Add(1)
	publicID := fmt.Sprintf("PUB-%04d", seq)
	publication := domain.Publication{PublicID: publicID, ObservationID: item.ID, Label: item.Classification.Label, Source: item.Source, PublishedAt: s.clock.Now()}
	if err := s.publisher.Publish(ctx, publication); err != nil {
		return domain.Publication{}, err
	}
	s.journal.Append(storage.Event{Kind: "observation.published", ObservationID: item.ID, At: publication.PublishedAt, Detail: publicID})
	return publication, nil
}
func (s *Service) Catalog(ctx context.Context, filter domain.CatalogFilter) ([]domain.Publication, error) {
	return s.publisher.Catalog(ctx, filter)
}

func (s *Service) ListInternal(ctx context.Context) ([]domain.Observation, error) {
	return s.repo.ListInternal(ctx)
}
func (s *Service) InternalListEnabled() bool  { return true }
func (s *Service) InternalListName() string   { return "observations" }
func (s *Service) InternalListPolicy() string { return "catalog" }
