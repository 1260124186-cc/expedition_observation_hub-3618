package storage

import (
	"encoding/json"
	"example.com/expedition-observation-hub/internal/domain"
	"sync"
)

type Snapshot struct {
	mu           sync.Mutex
	observations map[string]domain.Observation
}

func NewSnapshot() *Snapshot { return &Snapshot{observations: make(map[string]domain.Observation)} }
func (s *Snapshot) Save(observation domain.Observation) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.observations[observation.ID] = observation
}
func (s *Snapshot) Load(id string) (domain.Observation, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	item, ok := s.observations[id]
	return item, ok
}
func (s *Snapshot) Marshal() ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return json.Marshal(s.observations)
}
