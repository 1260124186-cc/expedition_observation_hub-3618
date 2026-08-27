package storage

import (
	"sync"
	"time"
)

type Event struct {
	Kind          string
	ObservationID string
	At            time.Time
	Detail        string
}
type Journal struct {
	mu     sync.Mutex
	events []Event
}

func NewJournal() *Journal { return &Journal{events: make([]Event, 0, 32)} }
func (j *Journal) Append(event Event) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.events = append(j.events, event)
}
func (j *Journal) List() []Event {
	j.mu.Lock()
	defer j.mu.Unlock()
	out := make([]Event, len(j.events))
	copy(out, j.events)
	return out
}
