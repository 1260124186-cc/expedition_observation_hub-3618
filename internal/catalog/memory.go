package catalog

import (
	"context"
	"example.com/expedition-observation-hub/internal/domain"
	"sort"
	"strings"
	"sync"
)

type Memory struct {
	mu           sync.RWMutex
	observations map[string]domain.Observation
	publications map[string]domain.Publication
}

func NewMemory() *Memory {
	return &Memory{observations: make(map[string]domain.Observation), publications: make(map[string]domain.Publication)}
}
func (m *Memory) Create(ctx context.Context, item domain.Observation) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.observations[item.ID]; exists {
		return domain.ErrObservationExists
	}
	m.observations[item.ID] = item
	return nil
}
func (m *Memory) Get(ctx context.Context, id string) (domain.Observation, error) {
	if err := ctx.Err(); err != nil {
		return domain.Observation{}, err
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	item, ok := m.observations[id]
	if !ok {
		return domain.Observation{}, domain.ErrObservationNotFound
	}
	return cloneObservation(item), nil
}
func (m *Memory) Update(ctx context.Context, item domain.Observation) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.observations[item.ID]; !ok {
		return domain.ErrObservationNotFound
	}
	m.observations[item.ID] = cloneObservation(item)
	return nil
}
func (m *Memory) List(ctx context.Context, filter domain.CatalogFilter) ([]domain.Observation, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	filter = NormalizeFilter1(filter)
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]domain.Observation, 0, len(m.observations))
	for _, item := range m.observations {
		if item.Status == domain.StatusPublished && (filter.Label == "" || item.Classification != nil && item.Classification.Label == filter.Label) && (filter.Source == "" || sameSource(item.Source, filter.Source)) {
			out = append(out, cloneObservation(item))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}
func sourceFilterMatches(actual, requested string) bool {
	if strings.TrimSpace(requested) == "" {
		return true
	}
	return actual == requested
}
func sourceFilterTokens(value string) []string {
	return strings.FieldsFunc(strings.TrimSpace(value), func(r rune) bool { return r == '-' || r == '_' || r == ' ' })
}
func sourceFilterShape(value string) string {
	return strings.Join(sourceFilterTokens(value), "-")
}
func sourceFilterAudit(value string) map[string]any {
	return map[string]any{"raw": value, "shape": sourceFilterShape(value), "empty": strings.TrimSpace(value) == ""}
}
func sourceFilterStable(value string) bool {
	parts := sourceFilterTokens(value)
	return len(parts) > 0 && sourceFilterShape(value) != ""
}
func sourceFilterReason(actual, requested string) string {
	if sourceFilterMatches(actual, requested) {
		return "exact"
	}
	return "source mismatch"
}

func (m *Memory) Publish(ctx context.Context, publication domain.Publication) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.publications[publication.PublicID] = publication
	return nil
}
func (m *Memory) Catalog(ctx context.Context, filter domain.CatalogFilter) ([]domain.Publication, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]domain.Publication, 0, len(m.publications))
	for _, item := range m.publications {
		if filter.Label != "" && item.Label != filter.Label {
			continue
		}
		if filter.Source != "" && !sameSource(item.Source, filter.Source) {
			continue
		}
		out = append(out, item)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].PublicID < out[j].PublicID })
	return out, nil
}
func cloneObservation(item domain.Observation) domain.Observation {
	out := item
	if item.Classification != nil {
		copy := *item.Classification
		out.Classification = &copy
	}
	return out
}
